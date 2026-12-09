package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	micom "github.com/W-Floyd/go-micomd"
)

// Event is one frame the tap saw. Dir is "tx" (SoC to micom, as -record
// has it) or "rx" (micom to SoC); Action is what became of a tx frame: pass,
// block, or nolink (it passed the policy but the car side was down).
type Event struct {
	T      float64 `json:"t"`
	Dir    string  `json:"dir"`
	Hex    string  `json:"hex"`
	Name   string  `json:"name,omitempty"`
	Text   string  `json:"text,omitempty"`
	Action string  `json:"action,omitempty"`
	Why    string  `json:"why,omitempty"`
	Key    string  `json:"key,omitempty"`
	Bad    bool    `json:"bad,omitempty"`
	// ST is the strace timestamp of a frame read from a strace log (the unit's clock), T being when it reached the panel.
	ST float64 `json:"st,omitempty"`
	// Kind and Signal are the table rows this frame updated.
	Kind   *Kind   `json:"kind,omitempty"`
	Signal *Signal `json:"signal,omitempty"`
}

// Signal is the latest frame of one kind from the micom.
type Signal struct {
	Key    string        `json:"key"`
	Name   string        `json:"name"`
	T      float64       `json:"t"`
	Count  int           `json:"count"`
	Hex    string        `json:"hex"`
	Fields []micom.Field `json:"fields,omitempty"`
}

// Kind is a frame the SoC sends, with what happened to it.
type Kind struct {
	Key       string  `json:"key"`
	Name      string  `json:"name"`
	Hdr       string  `json:"hdr"`
	Cmd       string  `json:"cmd"`
	Status    string  `json:"status,omitempty"`
	Dangerous string  `json:"dangerous,omitempty"`
	Known     bool    `json:"known"`
	Empty     bool    `json:"empty,omitempty"` // no payload: a request for data
	Len       int     `json:"len,omitempty"`   // the payload length it declares
	Link      bool    `json:"link,omitempty"`
	Seen      int     `json:"seen"`
	Passed    int     `json:"passed"`
	Blocked   int     `json:"blocked"`
	Last      float64 `json:"last,omitempty"`
	LastHex   string  `json:"last_hex,omitempty"`
}

// Proxy joins the SoC side (stock Android under QEMU) to the car side (the
// relay on the unit), logs both directions and holds back what the policy
// says.
type Proxy struct {
	v    *micom.Variant
	vn   string
	pol  *Policy
	soc  *side
	car  *side
	logf func(string, ...any)
	hub  *Hub
	now  func() time.Time
	// observe: frames are only watched (a strace of the stock link), none can reach a car.
	observe bool
	// inj, when set, is where the panel's sends go: an inject on the unit.
	inj      *injector
	allowRaw bool

	mu      sync.Mutex
	signals map[string]*Signal
	kinds   map[string]*Kind
	log     *bufio.Writer
	logFile *os.File

	txFrames, rxFrames, txBlocked, txNoLink, badFrames atomic.Uint64
	rxDropped                                          atomic.Uint64 // car bytes with no SoC to take them
}

func NewProxy(v *micom.Variant, variant string, pol *Policy, soc, car *side, logf func(string, ...any)) *Proxy {
	p := &Proxy{v: v, vn: variant, pol: pol, soc: soc, car: car, logf: logf, hub: NewHub(), now: time.Now,
		signals: map[string]*Signal{}, kinds: map[string]*Kind{}}
	for _, k := range v.WriteKinds() {
		var hdr [4]byte
		b, _ := hex.DecodeString(k.Hdr)
		copy(hdr[:], b)
		p.kinds[k.Name] = &Kind{Key: k.Name, Name: k.Name, Hdr: k.Hdr, Cmd: fmt.Sprintf("%02x", k.Cmd), Status: k.Status, Dangerous: k.Dangerous, Known: true, Empty: k.Empty, Len: k.Len, Link: isLinkCmd(hdr, k.Cmd)}
	}
	return p
}

// OpenLog starts a JSON-lines log in -record's format ("tx" and "rx" seen
// from the SoC), with "blocked" or "nolink" on a tx frame that did not reach
// the car and "name" on a frame the variant knows.
func (p *Proxy) OpenLog(path string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	p.logFile, p.log = f, bufio.NewWriter(f)
	b, _ := json.Marshal(map[string]any{"t": tsec(p.now()), "start": true, "tool": "micom-tap", "variant": p.vn})
	p.log.Write(append(b, '\n'))
	p.log.Flush()
	return nil
}

func (p *Proxy) CloseLog() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.log != nil {
		p.log.Flush()
		p.logFile.Close()
		p.log = nil
	}
}

func tsec(t time.Time) float64 { return float64(t.UnixNano()) / 1e9 }

// SocHandler is made for each SoC connection: bytes from the SoC are cut
// into frames, and each is passed to the car or held back.
func (p *Proxy) SocHandler() func([]byte) {
	d := &micom.Decoder{}
	d.OnBad = func(raw []byte) {
		p.badFrames.Add(1)
		p.emit(Event{Dir: "tx", Hex: hex.EncodeToString(raw), Action: "block", Why: "bad checksum: dropped", Bad: true})
	}
	return func(b []byte) {
		for _, f := range d.Write(b) {
			p.fromSoc(f)
		}
	}
}

// CarHandler is made for each car connection: the bytes go to the SoC at
// once and untouched; a copy is decoded for the log and the panel.
func (p *Proxy) CarHandler() func([]byte) {
	d := &micom.Decoder{}
	d.OnBad = func(raw []byte) {
		p.badFrames.Add(1)
		p.emit(Event{Dir: "rx", Hex: hex.EncodeToString(raw), Bad: true, Why: "bad checksum"})
	}
	return func(b []byte) {
		if err := p.soc.write(b); err != nil {
			p.rxDropped.Add(uint64(len(b)))
		}
		for _, f := range d.Write(b) {
			p.fromCar(f)
		}
	}
}

var linkNames = map[byte]string{0x01: "link-hello", 0x0f: "link-alive-reply", 0x10: "link-alive-stop", 0x11: "link-alive-start"}

func (p *Proxy) fromSoc(f micom.Frame) { p.fromSocAs(f, 0, "") }

// fromSocAs: st is the strace timestamp, action what an observing tap calls the frame ("seen" by default, "sent" for the panel's own).
func (p *Proxy) fromSocAs(f micom.Frame, st float64, as string) {
	p.txFrames.Add(1)
	name, danger := p.v.ClassifyWrite(f)
	link := isLink(f)
	if name == "" && link {
		name = linkNames[f.Cmd] // the variant may not name the link's own frames
	}
	key := name
	if key == "" {
		key = fmt.Sprintf("?%x/%02x", f.Hdr[:], f.Cmd)
	}
	block, why := false, ""
	if !link && !p.observe {
		block, why = p.pol.Decide(key, danger, name != "", len(f.Payload) == 0)
	}
	action := "pass"
	if block {
		action = "block"
		p.txBlocked.Add(1)
	} else if p.observe {
		action = "seen"
		if as != "" {
			action = as
		}
	} else if err := p.car.write(f.Encode()); err != nil {
		action, why = "nolink", "car side down: "+err.Error()
		p.txNoLink.Add(1)
	}
	text := p.v.DescribeSent(f)
	if text == "" && name != "" {
		text = name
	}
	now := p.now()
	p.mu.Lock()
	k := p.kinds[key]
	if k == nil {
		k = &Kind{Key: key, Hdr: hex.EncodeToString(f.Hdr[:]), Cmd: fmt.Sprintf("%02x", f.Cmd), Dangerous: danger, Known: name != "", Empty: len(f.Payload) == 0}
		p.kinds[key] = k
	}
	k.Name = key
	k.Link = link
	k.Empty = len(f.Payload) == 0
	k.Seen++
	switch action {
	case "block":
		k.Blocked++
	case "pass":
		k.Passed++
	}
	k.Last, k.LastHex = tsec(now), hex.EncodeToString(f.Encode())
	kc := *k
	p.mu.Unlock()
	p.emitAt(now, Event{Dir: "tx", Hex: hex.EncodeToString(f.Encode()), Name: name, Text: text, Action: action, Why: why, Key: key, Kind: &kc, ST: st})
}

func (p *Proxy) fromCar(f micom.Frame) { p.fromCarST(f, 0) }

func (p *Proxy) fromCarST(f micom.Frame, st float64) {
	p.rxFrames.Add(1)
	name := p.v.FrameName(f)
	key := name
	if key == "" {
		key = fmt.Sprintf("?%x/%02x", f.Hdr[:], f.Cmd)
	}
	now := p.now()
	raw := hex.EncodeToString(f.Encode())
	p.mu.Lock()
	s := p.signals[key]
	if s == nil {
		s = &Signal{Key: key, Name: key}
		p.signals[key] = s
	}
	s.T, s.Hex, s.Fields = tsec(now), raw, p.v.Decode(f)
	s.Count++
	sc := *s
	p.mu.Unlock()
	p.emitAt(now, Event{Dir: "rx", Hex: raw, Name: name, Text: p.v.Describe(f), Key: key, Signal: &sc, ST: st})
}

func (p *Proxy) emit(e Event) { p.emitAt(p.now(), e) }

func (p *Proxy) emitAt(t time.Time, e Event) {
	e.T = tsec(t)
	p.hub.Publish("frame", e)
	p.mu.Lock()
	if p.log != nil {
		rec := map[string]any{"t": e.T, "dir": e.Dir, "frame": e.Hex}
		if e.Name != "" {
			rec["name"] = e.Name
		}
		switch e.Action {
		case "block":
			rec["blocked"] = true
		case "nolink":
			rec["nolink"] = true
		case "sent":
			rec["sent"] = true
		}
		if e.ST != 0 {
			rec["st"] = e.ST
		}
		if e.Bad {
			rec["bad"] = true
		}
		b, _ := json.Marshal(rec)
		p.log.Write(append(b, '\n'))
		p.log.Flush()
	}
	p.mu.Unlock()
}

// Status is the connection and counters, for the panel.
type Status struct {
	Soc       SideStatus `json:"soc_side"`
	Car       SideStatus `json:"car_side"`
	TxFrames  uint64     `json:"tx_frames"`
	RxFrames  uint64     `json:"rx_frames"`
	TxBlocked uint64     `json:"tx_blocked"`
	TxNoLink  uint64     `json:"tx_nolink"`
	Bad       uint64     `json:"bad"`
	RxDropped uint64     `json:"rx_dropped_bytes"`
	Now       float64    `json:"now"`
}

type SideStatus struct {
	Addr     string  `json:"addr"`
	Up       bool    `json:"up"`
	Since    float64 `json:"since,omitempty"`
	BytesIn  uint64  `json:"bytes_in"`
	BytesOut uint64  `json:"bytes_out"`
	Connects uint64  `json:"connects"`
}

func (s *side) snapshot() SideStatus {
	up, since := s.status()
	st := SideStatus{Addr: s.ep.String(), Up: up, BytesIn: s.bytesIn.Load(), BytesOut: s.bytesOut.Load(), Connects: s.connects.Load()}
	if up {
		st.Since = tsec(since)
	}
	return st
}

func (p *Proxy) Status() Status {
	return Status{Soc: p.soc.snapshot(), Car: p.car.snapshot(), TxFrames: p.txFrames.Load(), RxFrames: p.rxFrames.Load(),
		TxBlocked: p.txBlocked.Load(), TxNoLink: p.txNoLink.Load(), Bad: p.badFrames.Load(), RxDropped: p.rxDropped.Load(), Now: tsec(p.now())}
}

// State is everything the panel shows, for a page that has just opened.
type State struct {
	Variant string      `json:"variant"`
	Status  Status      `json:"status"`
	Policy  PolicyState `json:"policy"`
	Kinds   []*Kind     `json:"kinds"`
	Signals []*Signal   `json:"signals"`
	Recent  []Event     `json:"recent"`
	// Observe: the tap only watches. CanSend: the panel can send (an injector is set); Raw: also any hex frame.
	Observe bool `json:"observe,omitempty"`
	CanSend bool `json:"can_send,omitempty"`
	Raw     bool `json:"raw,omitempty"`
}

func (p *Proxy) State() State {
	p.mu.Lock()
	ks := make([]*Kind, 0, len(p.kinds))
	for _, k := range p.kinds {
		c := *k
		ks = append(ks, &c)
	}
	ss := make([]*Signal, 0, len(p.signals))
	for _, s := range p.signals {
		c := *s
		ss = append(ss, &c)
	}
	p.mu.Unlock()
	sort.Slice(ks, func(i, j int) bool { return ks[i].Name < ks[j].Name })
	sort.Slice(ss, func(i, j int) bool { return ss[i].Name < ss[j].Name })
	return State{Variant: p.vn, Status: p.Status(), Policy: p.pol.State(), Kinds: ks, Signals: ss, Recent: p.hub.Recent(), Observe: p.observe, CanSend: p.inj != nil, Raw: p.inj != nil && p.allowRaw}
}
