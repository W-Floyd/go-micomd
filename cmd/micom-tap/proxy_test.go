package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	micom "github.com/W-Floyd/go-micomd"
)

type sink struct {
	mu sync.Mutex
	b  []byte
}

func (s *sink) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.b = append(s.b, p...)
	return len(p), nil
}

func (s *sink) bytes() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]byte(nil), s.b...)
}

// eventually waits for the sink to hold want, or for what it holds to be
// settled that it never will: the far end of a pipe is read by another goroutine.
func (s *sink) is(t *testing.T, what string, want []byte) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if bytes.Equal(s.bytes(), want) {
			time.Sleep(20 * time.Millisecond) // and nothing more arrives
			if bytes.Equal(s.bytes(), want) {
				return
			}
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Errorf("%s: got %x, want %x", what, s.bytes(), want)
}

// rig is a proxy whose two sides are pipes; the test holds the far ends.
type rig struct {
	t              *testing.T
	p              *Proxy
	v              *micom.Variant
	socGot, carGot *sink // what the stock and the car are sent
	sh, ch         func([]byte)
}

func newRig(t *testing.T, preset string) *rig {
	t.Helper()
	v, err := micom.LoadVariant(micom.DefaultVariantName)
	if err != nil {
		t.Fatal(err)
	}
	pol, err := NewPolicy("", preset)
	if err != nil {
		t.Fatal(err)
	}
	soc, car := &side{name: "soc", logf: t.Logf}, &side{name: "car", logf: t.Logf}
	r := &rig{t: t, v: v, socGot: &sink{}, carGot: &sink{}}
	socNear, socFar := net.Pipe()
	carNear, carFar := net.Pipe()
	soc.conn, car.conn = socNear, carNear
	t.Cleanup(func() { socFar.Close(); carFar.Close(); socNear.Close(); carNear.Close() })
	go io.Copy(r.socGot, socFar)
	go io.Copy(r.carGot, carFar)
	r.p = NewProxy(v, micom.DefaultVariantName, pol, soc, car, t.Logf)
	r.sh, r.ch = r.p.SocHandler(), r.p.CarHandler()
	return r
}

// frame is the frame the variant names (or any entry of a send), with payload.
func (r *rig) frame(name string, payload []byte) micom.Frame {
	r.t.Helper()
	if f, ok := r.v.SendNamed(name); ok && payload == nil {
		return f
	}
	for _, k := range r.v.WriteKinds() {
		if k.Name == name {
			h, _ := hex.DecodeString(k.Hdr)
			f := micom.Frame{Cmd: k.Cmd, Payload: payload}
			copy(f.Hdr[:], h)
			return f
		}
	}
	r.t.Fatalf("no entry %q", name)
	return micom.Frame{}
}

var unknown = micom.Frame{Hdr: [4]byte{0x88, 0x0c, 0x0c, 0x7e}, Cmd: 0x7e, Payload: []byte{1}}

func TestWritePolicy(t *testing.T) {
	for _, tc := range []struct {
		preset string
		frame  func(*rig) micom.Frame
		pass   bool
		why    string
	}{
		{"monitor", func(r *rig) micom.Frame { return r.frame("cpu-alive-start", nil) }, true, "the link's frames always pass"},
		{"monitor", func(r *rig) micom.Frame { return r.frame("ev-utility-mode", []byte{2}) }, false, "dangerous"},
		{"monitor", func(r *rig) micom.Frame { return r.frame("hu-day-night", []byte{1}) }, false, "known writes blocked"},
		{"monitor", func(*rig) micom.Frame { return unknown }, false, "unknown frames blocked"},
		{"monitor", func(*rig) micom.Frame { return micom.Frame{Hdr: unknown.Hdr, Cmd: 0x53} }, true, "an unnamed request passes"},
		{"monitor", func(r *rig) micom.Frame { return r.frame("hev-status-request", nil) }, true, "a named request passes"},
		{"normal", func(r *rig) micom.Frame { return r.frame("ev-utility-mode", []byte{2}) }, false, "dangerous"},
		{"normal", func(r *rig) micom.Frame { return r.frame("hu-day-night", []byte{1}) }, true, ""},
		{"normal", func(*rig) micom.Frame { return unknown }, true, ""},
		{"passthrough", func(r *rig) micom.Frame { return r.frame("ev-utility-mode", []byte{2}) }, true, ""},
	} {
		r := newRig(t, tc.preset)
		f := tc.frame(r)
		r.sh(f.Encode())
		want := []byte(nil)
		if tc.pass {
			want = f.Encode()
		}
		r.carGot.is(t, tc.preset+" "+tc.why, want)
		recent := r.p.hub.Recent()
		if len(recent) != 1 || recent[0].Action != map[bool]string{true: "pass", false: "block"}[tc.pass] {
			t.Errorf("%s %s: events %+v", tc.preset, tc.why, recent)
		}
		if !tc.pass && !bytes.Contains([]byte(recent[0].Why), []byte(tc.why)) {
			t.Errorf("%s: why %q, want %q", tc.preset, recent[0].Why, tc.why)
		}
	}
}

func TestOverridesAndCounts(t *testing.T) {
	r := newRig(t, "monitor")
	f := r.frame("ev-utility-mode", []byte{2})
	r.sh(f.Encode())
	r.carGot.is(t, "blocked", nil)
	if err := r.p.pol.Apply(PolicyChange{Overrides: map[string]string{"ev-utility-mode": "allow"}}); err != nil {
		t.Fatal(err)
	}
	r.sh(f.Encode())
	r.carGot.is(t, "override allow", f.Encode())
	if st := r.p.pol.State(); st.Preset != "custom" || st.Overrides["ev-utility-mode"] != "allow" {
		t.Errorf("state %+v", st)
	}
	k := r.p.State().Kinds
	for _, x := range k {
		if x.Name == "ev-utility-mode" && (x.Seen != 2 || x.Blocked != 1 || x.Passed != 1 || !x.Known || x.Dangerous == "") {
			t.Errorf("kind %+v", x)
		}
	}
	// A frame the variant does not name gets a row of its own.
	r.sh(unknown.Encode())
	found := false
	for _, x := range r.p.State().Kinds {
		if x.Key == "?880c0c7e/7e" && !x.Known && x.Blocked == 1 {
			found = true
		}
	}
	if !found {
		t.Error("no row for the unknown frame")
	}
}

func TestSocFramingAcrossChunks(t *testing.T) {
	r := newRig(t, "passthrough")
	f := r.frame("hu-day-night", []byte{1})
	g := r.frame("hu-theme", []byte{3})
	wire := append(append([]byte{0x00, 0x13}, f.Encode()...), g.Encode()...) // garbage first
	for i := 0; i < len(wire); i += 3 {                                      // in pieces
		end := min(i+3, len(wire))
		r.sh(wire[i:end])
	}
	r.carGot.is(t, "frames cut out of the stream", append(f.Encode(), g.Encode()...))
	// A frame with a bad checksum is dropped, and logged.
	bad := f.Encode()
	bad[len(bad)-1] ^= 0xff
	r.sh(bad)
	r.carGot.is(t, "bad checksum", append(f.Encode(), g.Encode()...))
	if r.p.badFrames.Load() != 1 {
		t.Errorf("bad frames %d", r.p.badFrames.Load())
	}
}

func TestCarBytesPassUntouched(t *testing.T) {
	r := newRig(t, "monitor")
	f := micom.Frame{Hdr: [4]byte{0x0c, 0x88, 0x01, 0x8c}, Cmd: 0x02, Payload: []byte{0x58, 0x00, 0x02}}
	wire := append([]byte{0xde, 0xad}, f.Encode()...) // garbage and all
	r.ch(wire[:5])
	r.ch(wire[5:])
	r.socGot.is(t, "micom to SoC", wire)
	var s *Signal
	for _, x := range r.p.State().Signals {
		if x.Hex == hex.EncodeToString(f.Encode()) {
			s = x
		}
	}
	if s == nil || s.Count != 1 || len(s.Fields) == 0 {
		t.Fatalf("signal %+v", s)
	}
	if r.p.rxFrames.Load() != 1 {
		t.Errorf("rx frames %d", r.p.rxFrames.Load())
	}
}

func TestNoCarSide(t *testing.T) {
	r := newRig(t, "passthrough")
	r.p.car.mu.Lock()
	r.p.car.conn = nil
	r.p.car.mu.Unlock()
	f := r.frame("hu-day-night", []byte{1})
	r.sh(f.Encode())
	if ev := r.p.hub.Recent(); len(ev) != 1 || ev[0].Action != "nolink" {
		t.Errorf("events %+v", ev)
	}
}

func TestPolicyFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "policy.json")
	p, err := NewPolicy(path, "monitor")
	if err != nil {
		t.Fatal(err)
	}
	f := false
	if err := p.Apply(PolicyChange{BlockKnown: &f, Overrides: map[string]string{"ev-v2l-limit": "allow"}}); err != nil {
		t.Fatal(err)
	}
	q, err := NewPolicy(path, "passthrough") // the file wins over the preset
	if err != nil {
		t.Fatal(err)
	}
	if st := q.State(); st.BlockKnown || !st.BlockUnknown || st.Overrides["ev-v2l-limit"] != "allow" || st.Preset != "custom" {
		t.Errorf("reloaded %+v", st)
	}
	if err := q.Apply(PolicyChange{Preset: "nope"}); err == nil {
		t.Error("unknown preset accepted")
	}
	if err := q.Apply(PolicyChange{Overrides: map[string]string{"x": "maybe"}}); err == nil {
		t.Error("bad override accepted")
	}
	if err := q.Apply(PolicyChange{Overrides: map[string]string{"ev-v2l-limit": "clear"}}); err != nil || len(q.State().Overrides) != 0 {
		t.Errorf("clear: %v %+v", err, q.State())
	}
}

func TestBridge(t *testing.T) {
	ttyNear, ttyFar := net.Pipe() // the micom's tty and the micom
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	ctx, cancel := ctxWithCancel()
	go func() { done <- bridge(ctx, ttyNear, ln, func(string, ...any) {}) }()
	defer cancel()
	got := &sink{}
	go io.Copy(got, ttyFar)

	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.Write([]byte{0xff, 1, 2, 3})
	got.is(t, "client to micom", []byte{0xff, 1, 2, 3})
	ttyFar.Write([]byte{9, 8, 7})
	buf := make([]byte, 3)
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := io.ReadFull(c, buf); err != nil || !bytes.Equal(buf, []byte{9, 8, 7}) {
		t.Errorf("micom to client: %x, %v", buf, err)
	}
	// A newer client takes over; the old one is closed.
	c2, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer c2.Close()
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := c.Read(make([]byte, 1)); err == nil {
		t.Error("the old client still reads")
	}
	c2.Write([]byte{5})
	got.is(t, "second client", []byte{0xff, 1, 2, 3, 5})
}

func ctxWithCancel() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func TestPanel(t *testing.T) {
	r := newRig(t, "monitor")
	srv := httptest.NewServer(r.p.handler())
	defer srv.Close()
	f := r.frame("ev-utility-mode", []byte{2})
	r.sh(f.Encode())

	var st State
	getJSON(t, srv.URL+"/api/state", &st)
	if st.Variant != micom.DefaultVariantName || st.Policy.Preset != "monitor" || len(st.Recent) != 1 {
		t.Errorf("state %+v", st)
	}
	link := false
	for _, k := range st.Kinds {
		if k.Name == "cpu-alive-start" && k.Link {
			link = true
		}
	}
	if !link {
		t.Error("cpu-alive-start is not marked as a link frame")
	}

	post := func(body, origin, ctype string) int {
		req, _ := http.NewRequest("POST", srv.URL+"/api/policy", strings.NewReader(body))
		req.Header.Set("Content-Type", ctype)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if c := post(`{"preset":"passthrough"}`, "http://evil.example", "application/json"); c != 403 {
		t.Errorf("cross-origin POST: %d", c)
	}
	if c := post(`{"preset":"passthrough"}`, "", "text/plain"); c != 403 {
		t.Errorf("simple-form POST: %d", c)
	}
	if r.p.pol.State().Preset != "monitor" {
		t.Error("a refused request changed the policy")
	}
	if c := post(`{"overrides":{"ev-utility-mode":"allow"}}`, srv.URL, "application/json"); c != 200 {
		t.Errorf("same-origin POST: %d", c)
	}
	if c := post(`{"preset":"nope"}`, "", "application/json"); c != 400 {
		t.Errorf("bad preset: %d", c)
	}
	r.sh(f.Encode())
	r.carGot.is(t, "after the panel allowed it", f.Encode())

	// A page addressed by a name, not an IP or localhost, is refused (DNS rebinding).
	req, _ := http.NewRequest("GET", srv.URL+"/api/state", nil)
	req.Host = "rebound.example:8080"
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Errorf("rebound host: %d", resp.StatusCode)
	}

	// The event stream carries the frames that follow.
	resp, err = http.Get(srv.URL + "/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	r.ch((micom.Frame{Hdr: [4]byte{0x0c, 0x88, 0x01, 0x8c}, Cmd: 0x02, Payload: []byte{0x58, 0, 2}}).Encode())
	sc := bufio.NewScanner(resp.Body)
	deadline := time.After(3 * time.Second)
	got := make(chan string, 1)
	go func() {
		for sc.Scan() {
			if strings.HasPrefix(sc.Text(), "data: ") && strings.Contains(sc.Text(), `"dir":"rx"`) {
				got <- sc.Text()
				return
			}
		}
	}()
	select {
	case line := <-got:
		if !strings.Contains(line, "signal") {
			t.Errorf("event %s", line)
		}
	case <-deadline:
		t.Error("no frame event")
	}
}

func getJSON(t *testing.T, url string, v any) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		t.Fatal(err)
	}
}
