package micom

import (
	"bytes"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"
)

// The messages: and enums: of a variant file (docs/messages.md).

type rawMessage struct {
	Name      string        `yaml:"name"`
	Dir       string        `yaml:"dir,omitempty"`
	Hdr       string        `yaml:"hdr,omitempty"`
	Cmd       byteList      `yaml:"cmd"` // a list only for a signal
	Length    *int          `yaml:"length,omitempty"`
	MinLength *int          `yaml:"min_length,omitempty"`
	When      []rawGuard    `yaml:"when,omitempty"`
	Fill      *uint8        `yaml:"fill,omitempty"`
	Transport *rawTransport `yaml:"transport,omitempty"`
	Fields    []rawMsgField `yaml:"fields,omitempty"`
	OnChange  *bool         `yaml:"on_change,omitempty"`
	// Merge false: each input starts from the defaults, keeping nothing of
	// the last.
	Merge   *bool         `yaml:"merge,omitempty"`
	Every   time.Duration `yaml:"every,omitempty"`
	Owns    string        `yaml:"owns,omitempty"`
	Timeout time.Duration `yaml:"timeout,omitempty"`
	End     []rawEndStep  `yaml:"end,omitempty"`
	// MinInterval spaces sends; inputs within it are coalesced, the newest
	// sent when it has passed.
	MinInterval time.Duration `yaml:"min_interval,omitempty"`
	// Persistent: the micom writes its EEPROM for every frame.
	Persistent bool `yaml:"persistent,omitempty"`
	// PersistentWhen: only frames whose enum fields have these values are
	// persistent; the others are ordinary.
	PersistentWhen map[string]any `yaml:"persistent_when,omitempty"`
	// Dangerous, when non-empty, marks a frame that resets, rewrites or
	// reconfigures the micom; the string says why (shown in refusals). Defined
	// and documented like any message, but sent only with -allow-dangerous.
	Dangerous string `yaml:"dangerous,omitempty"`
	// Requires gates a frame on the last value received of a from_micom
	// field.
	Requires []rawRequire `yaml:"requires,omitempty"`
	Status   string       `yaml:"status,omitempty"`
	// Examples are payloads with the values a from_micom message must read
	// from them, checked by the tests (TestExamples).
	Examples []rawExample `yaml:"examples,omitempty"`
	Ref      string       `yaml:"ref,omitempty"`
	Note     string       `yaml:"note,omitempty"`
	Remove   bool         `yaml:"remove,omitempty"`
	// A signal's keys, instead of fields (rawSignal).
	rawSignalKeys `yaml:",inline"`
}

// cmd is r's command: its first, the only one a non-signal may have.
func (r rawMessage) cmd() uint8 {
	if len(r.Cmd) == 0 {
		return 0
	}
	return r.Cmd[0]
}

// rawExample is a hex payload and the fields it must decode to: a number
// (the exact Float if the field has one, else Value), a string (Text), or
// "n/a" (the field's invalid marker).
type rawExample struct {
	Payload string         `yaml:"payload"`
	Expect  map[string]any `yaml:"expect"`
}

type rawMsgField struct {
	Name      string   `yaml:"name"`
	Off       *int     `yaml:"off,omitempty"`
	StartBit  *int     `yaml:"start_bit,omitempty"`
	BitLength int      `yaml:"bit_length,omitempty"`
	Signed    bool     `yaml:"signed,omitempty"`
	Type      string   `yaml:"type,omitempty"`
	Endian    string   `yaml:"endian,omitempty"`
	Bits      string   `yaml:"bits,omitempty"`
	Scale     *float64 `yaml:"scale,omitempty"`
	Offset    float64  `yaml:"offset,omitempty"`
	Enum      string   `yaml:"enum,omitempty"`
	Invalid   *uint64  `yaml:"invalid,omitempty"`
	Min       *float64 `yaml:"min,omitempty"`
	Max       *float64 `yaml:"max,omitempty"`
	Default   any      `yaml:"default,omitempty"`
	Unit      string   `yaml:"unit,omitempty"`
	Size      int      `yaml:"size,omitempty"`
	Encoding  string   `yaml:"encoding,omitempty"`
	PadRight  *uint8   `yaml:"pad_right,omitempty"`
	// Role (from_micom only): what the field is besides a value of its own
	// (fieldRoles); Of, for an index, the field whose item it names.
	Role string `yaml:"role,omitempty"`
	Of   string `yaml:"of,omitempty"`
	// Reflects (to_micom only): the from_micom field the micom reports this
	// one's value back in once it has taken it (emulate.go).
	Reflects *rawReflect `yaml:"reflects,omitempty"`
	// From (to_micom only): the field's value is computed, not an input.
	From *rawSource `yaml:"from,omitempty"`
	// Ranges (to_micom numbers): a min and max that apply while other fields have given values.
	Ranges []rawRange `yaml:"ranges,omitempty"`
	// Remap (to_micom enums): other names sent for some of the field's, while a from_micom field has
	// one of the values given (an option the micom reported, such as the variant coding's).
	Remap []rawRemap `yaml:"remap,omitempty"`
}

// rawRemap sends To's name in place of its key's while the from_micom field Field last had a value in In.
type rawRemap struct {
	Field string            `yaml:"field"`
	In    []any             `yaml:"in"`
	To    map[string]string `yaml:"to"`
}

// rawRange is a bound on a field that holds while every field named in When has the value given
// (an enum's name, or a number) and, with Field, while that from_micom field last had a value in In
// (nothing received yet: the bound does not hold). Min and Max are the field's, applied on top of its own.
type rawRange struct {
	When  map[string]any `yaml:"when,omitempty"`
	Field string         `yaml:"field,omitempty"`
	In    []any          `yaml:"in,omitempty"`
	Min   *float64       `yaml:"min,omitempty"`
	Max   *float64       `yaml:"max,omitempty"`
}

// rawSource is where a computed field's value comes from: exactly one of
// the clock or the last value received of a from_micom field.
type rawSource struct {
	Clock string `yaml:"clock,omitempty"`
	Field string `yaml:"field,omitempty"`
}

// fieldSource is a compiled rawSource.
type fieldSource struct{ clock, field string }

func (s fieldSource) String() string {
	if s.clock != "" {
		return "clock " + s.clock
	}
	return strconv.Quote(s.field)
}

// clockSources are the clock values a field may take, in local time.
var clockSources = map[string]func(time.Time) inValue{
	"second":  func(t time.Time) inValue { return inValue{kind: vNum, num: float64(t.Second())} },
	"minute":  func(t time.Time) inValue { return inValue{kind: vNum, num: float64(t.Minute())} },
	"hour":    func(t time.Time) inValue { return inValue{kind: vNum, num: float64(t.Hour())} },
	"day":     func(t time.Time) inValue { return inValue{kind: vNum, num: float64(t.Day())} },
	"month":   func(t time.Time) inValue { return inValue{kind: vNum, num: float64(t.Month())} },
	"year":    func(t time.Time) inValue { return inValue{kind: vNum, num: float64(t.Year())} },
	"weekday": func(t time.Time) inValue { return inValue{kind: vStr, str: weekdays[t.Weekday()]} },
}

// weekdays are clock weekday's names, which its field's enum must all have.
var weekdays = [...]string{"sunday", "monday", "tuesday", "wednesday", "thursday", "friday", "saturday"}

// resolver gives a computed field's value now; false when there is none
// (nothing received yet, or the invalid marker).
type resolver func(*field) (inValue, bool)

// rawReflect names a from_micom message and one of its fields. Unless lists
// raw values that set nothing (a pulse's idle value); the field's invalid
// marker never does.
type rawReflect struct {
	Msg    string   `yaml:"msg"`
	Field  string   `yaml:"field"`
	Unless []uint64 `yaml:"unless,omitempty"`
}

// rawRequire: when the frame's fields match If (all of them; empty: always),
// the from_micom field named Field must last have been received with a
// value in In.
type rawRequire struct {
	If    map[string]any `yaml:"if,omitempty"`
	Field string         `yaml:"field"`
	In    []any          `yaml:"in"`
}

type rawEndStep struct {
	Msg string         `yaml:"msg"`
	Set map[string]any `yaml:"set,omitempty"`
}

// rawTransport is "single", or a map for the kinds that need parameters.
type rawTransport struct {
	Kind   string `yaml:"kind"`
	Func   *uint8 `yaml:"func,omitempty"`
	Prefix *uint8 `yaml:"prefix,omitempty"`
}

func (t *rawTransport) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		*t = rawTransport{Kind: n.Value}
		return nil
	}
	type plain rawTransport
	return n.Load((*plain)(t), yaml.WithKnownFields())
}

// msgSpec is a to_micom message: how an input becomes its frame, and its
// lifecycle.
type msgSpec struct {
	name, status   string
	hdr            [4]byte
	cmd            byte
	length         int
	base           []byte // fill in the bytes no field covers
	fields         []*field
	byName         map[string]*field
	computed       bool // a field has from: re-encoded at every send
	onChange       bool
	merge          bool
	every, timeout time.Duration
	minInterval    time.Duration
	persistent     bool
	persistWhen    map[*field]uint64 // frames whose fields hold these codes are persistent
	dangerous      string            // non-empty = dangerous; the reason
	owns           string
	end            []endStep
	requires       []requirement
	rawRequires    []rawRequire          // resolved by checkMessageRefs
	rawRemaps      map[string][]rawRemap // by field, likewise
}

type requirement struct {
	when  map[string]inValue
	field string
	in    []int64          // raw codes
	names map[int64]string // the field's enum, to say what it is
}

// name is a received code as the field's enum names it.
func (r requirement) name(c int64) string {
	if n, ok := r.names[c]; ok {
		return n
	}
	return strconv.FormatInt(c, 10)
}

// applies is whether r gates a frame with these values (defaults filled in).
func (r requirement) applies(m *msgSpec, vals map[string]inValue) bool {
	for k, want := range r.when {
		got, ok := vals[k]
		if !ok && m.byName[k].def != nil {
			got, ok = *m.byName[k].def, true
		}
		if !ok || got != want {
			return false
		}
	}
	return true
}

// persists is whether frame f of m makes the micom write its EEPROM. Read
// from the bytes, not the input, so a remap or default cannot slip past it.
func (m *msgSpec) persists(f Frame) bool {
	if m.persistent {
		return true
	}
	if m.persistWhen == nil || len(f.Payload) != m.length {
		return false
	}
	for fl, code := range m.persistWhen {
		if fl.load(f.Payload) != code {
			return false
		}
	}
	return true
}

// minPersistentInterval bounds how often an input can make the micom write
// its EEPROM.
const minPersistentInterval = time.Second

type endStep struct {
	msg string
	set map[string]inValue
}

// encode builds the frame from the values given and, for computed fields,
// from src (nil: none available); the rest take their default or invalid
// marker. Every value, computed ones too, passes the field's checks.
func (m *msgSpec) encode(vals map[string]inValue, src resolver) (Frame, error) {
	if err := m.checkRanges(vals, src); err != nil {
		return Frame{}, err
	}
	p := slices.Clone(m.base)
	for _, f := range m.fields {
		v, ok := vals[f.name]
		if f.src != nil {
			ok = false
			if src != nil {
				v, ok = src(f)
			}
		}
		switch {
		case ok:
		case f.src != nil && f.def == nil && !f.hasInvalid:
			return Frame{}, fmt.Errorf("%s: from %s: no value", f.name, f.src)
		case f.def != nil:
			v = *f.def
		case f.hasInvalid:
			v = inValue{}
		default:
			return Frame{}, fmt.Errorf("%s: required", f.name)
		}
		if err := f.put(p, f.remapped(v, src)); err != nil {
			return Frame{}, err
		}
	}
	return Frame{Hdr: m.hdr, Cmd: m.cmd, Payload: p}, nil
}

// parse checks an input's values field by field.
func (m *msgSpec) parse(in map[string]any) (map[string]inValue, error) {
	out := make(map[string]inValue, len(in))
	scratch := make([]byte, m.length)
	for _, k := range slices.Sorted(maps.Keys(in)) {
		f := m.byName[k]
		if f == nil {
			return nil, fmt.Errorf("%s: no such field", k)
		}
		if f.src != nil {
			return nil, fmt.Errorf("%s: computed from %s, not an input", k, f.src)
		}
		v, err := toInValue(in[k])
		if err != nil {
			return nil, fmt.Errorf("%s: %v", k, err)
		}
		if err := f.put(scratch, v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, nil
}

// DecodeInput reads a frame to the micom back into the input that makes
// it: the message's name and its fields, nil where the frame carries the
// invalid marker. False for a frame no to_micom message describes.
func (v *Variant) DecodeInput(f Frame) (string, map[string]any, bool) {
	m := v.sent[hdrCmd{f.Hdr, f.Cmd}]
	if m == nil || len(f.Payload) != m.length {
		return "", nil, false
	}
	out := make(map[string]any, len(m.fields))
	for _, fs := range m.fields {
		out[fs.name] = fs.value(f.Payload)
	}
	return m.name, out, true
}

// validFieldName is [a-z][a-z0-9_]*: an input's JSON key.
func validFieldName(s string) bool {
	for i, r := range s {
		if !(r >= 'a' && r <= 'z' || i > 0 && (r >= '0' && r <= '9' || r == '_')) {
			return false
		}
	}
	return s != "" && s != "msg" && s != "end"
}

func compileEnums(c *checker, raw map[string]map[string]int64) map[string]map[string]int64 {
	for _, t := range sortedKeys(raw) {
		if !validFieldName(t) {
			c.errf("enums["+t+"]", "a table name is [a-z][a-z0-9_]*")
		}
		seen := map[int64]string{}
		for _, n := range sortedKeys(raw[t]) {
			code := raw[t][n]
			if !validFieldName(n) {
				c.errf("enums["+t+"]", "name %q is not [a-z][a-z0-9_]*", n)
			}
			if o, dup := seen[code]; dup {
				c.errf("enums["+t+"]", "%s and %s are both %d", o, n, code)
			}
			seen[code] = n
		}
	}
	return raw
}

// compileMessages builds the decoders of from_micom messages and the
// encoders of to_micom ones. Cross-references (end, owns) are checked by
// checkMessageRefs once the profile is known.
func compileMessages(c *checker, v *Variant, raws []rawMessage, enums map[string]map[string]int64,
	hdrOf func(string, string) ([4]byte, bool), sendable func(string, [4]byte, byte), receivable func(string, string)) {
	names := map[string]bool{}
	for _, r := range raws {
		where := "messages[" + r.Name + "]"
		if r.Name == "" || names[r.Name] {
			c.errf(where, "a name is required, once")
		}
		names[r.Name] = true
		if r.Remove {
			c.errf(where, "remove: nothing inherited by that name")
			continue
		}
		switch r.Dir {
		case "from_micom":
			compileFromMicom(c, v, where, r, enums, hdrOf, receivable)
		case "to_micom":
			compileToMicom(c, v, where, r, enums, hdrOf, sendable)
		default:
			c.errf(where, "dir is from_micom or to_micom, not %q", r.Dir)
		}
	}
	checkShadowed(c, v)
}

// checkShadowed refuses a from_micom message an earlier one matches every
// frame of: a frame decodes as the first match only, so it would never be
// read. A car's file extending its parent's message redefines it by name.
func checkShadowed(c *checker, v *Variant) {
	for _, cmd := range slices.Sorted(maps.Keys(v.decoders)) {
		ds := v.decoders[cmd]
		for j, b := range ds {
			for _, a := range ds[:j] {
				if a.covers(b) {
					c.errf("messages["+b.name+"]", "never decodes: %q, earlier, matches every frame it does (redefine %q instead)", a.name, a.name)
					break
				}
			}
		}
	}
}

// covers is whether every frame b matches, d matches too.
func (d *decoder) covers(b *decoder) bool {
	for i := range d.mask {
		if d.mask[i]&^b.mask[i] != 0 || b.hdr[i]&d.mask[i] != d.hdr[i] {
			return false
		}
	}
	if d.minLen > b.length() {
		return false
	}
	for _, g := range d.guards {
		if !slices.Contains(b.guards, g) {
			return false
		}
	}
	return true
}

func compileFromMicom(c *checker, v *Variant, where string, r rawMessage, enums map[string]map[string]int64, hdrOf func(string, string) ([4]byte, bool), receivable func(string, string)) {
	checkStatus(c, where, r.Status, false)
	if r.Fill != nil || r.Transport != nil || r.OnChange != nil || r.Merge != nil || r.Every != 0 || r.Owns != "" || r.Timeout != 0 || len(r.End) > 0 || r.MinInterval != 0 || r.Persistent || r.PersistentWhen != nil || r.Dangerous != "" || r.Requires != nil {
		c.errf(where, "fill, transport, on_change, merge, every, owns, timeout, end, min_interval, persistent, persistent_when, dangerous and requires are for to_micom")
	}
	d := &decoder{name: r.Name}
	need := 0
	switch {
	case r.Length != nil && r.MinLength != nil:
		c.errf(where, "length or min_length, not both")
	case r.Length != nil:
		d.guards = append(d.guards, guard{length: *r.Length, hasLen: true})
		need = *r.Length
	case r.MinLength != nil:
		d.minLen, need = *r.MinLength, *r.MinLength
	}
	for _, g := range r.When {
		if g.Len != nil || g.Off == nil || g.Eq == nil {
			c.errf(where, "a guard is {off: N, eq: B} (the length is length:)")
			continue
		}
		if *g.Off < 0 || *g.Off >= need {
			c.errf(where, "guard off %d is beyond the %d bytes length or min_length promises", *g.Off, need)
			continue
		}
		d.guards = append(d.guards, guard{off: *g.Off, eq: *g.Eq})
	}
	if len(r.Fields) == 0 {
		c.errf(where, "fields are required")
	}
	seen := map[string]bool{}
	for _, rf := range r.Fields {
		if f, ok := compileField(c, where, rf, enums, need, false); ok {
			if seen[f.name] {
				c.errf(where+"."+f.name, "a field name is used once")
				continue
			}
			seen[f.name] = true
			d.fields = append(d.fields, f)
		}
	}
	for _, f := range d.fields {
		if f.of != "" && !seen[f.of] {
			c.errf(where+"."+f.name, "of %q: no such field", f.of)
		}
	}
	// A decoder may leave header bytes open ("0c 88 ?? 8c"): it only reads.
	if hdr, mask, err := parseHdrMask(r.Hdr); err == nil {
		d.hdr, d.mask = hdr, mask
	} else if hdr, ok := hdrOf(where, r.Hdr); ok {
		receivable(where, r.Hdr)
		d.hdr, d.mask = hdr, [4]byte{0xff, 0xff, 0xff, 0xff}
	} else {
		return
	}
	v.decoders[r.cmd()] = append(v.decoders[r.cmd()], d)
}

func compileToMicom(c *checker, v *Variant, where string, r rawMessage, enums map[string]map[string]int64,
	hdrOf func(string, string) ([4]byte, bool), sendable func(string, [4]byte, byte)) {
	if !validName(r.Name) {
		c.errf(where, "a to_micom name is [a-z0-9-]: it is the input's msg")
	}
	checkStatus(c, where, r.Status, true)
	if r.Ref == "" {
		c.errf(where, "ref is required")
	}
	if r.MinLength != nil || len(r.When) > 0 {
		c.errf(where, "min_length and when are for from_micom")
	}
	if t := r.Transport; t != nil {
		switch t.Kind {
		case "single":
		case "chunked":
			c.errf(where, "transport chunked needs the captured TP function byte: not implemented")
		default:
			c.errf(where, "transport is single or chunked, not %q", t.Kind)
		}
	}
	m := &msgSpec{name: r.Name, status: r.Status, cmd: r.cmd(), byName: map[string]*field{},
		onChange: r.OnChange == nil || *r.OnChange, merge: r.Merge == nil || *r.Merge, every: r.Every, timeout: r.Timeout, owns: r.Owns,
		minInterval: r.MinInterval, persistent: r.Persistent, dangerous: r.Dangerous, rawRequires: r.Requires}
	if r.Length == nil || *r.Length < 0 || *r.Length > MaxPayload {
		c.errf(where, "length is required, 0 to %d", MaxPayload)
		return
	}
	// A request the micom answers carries nothing: no payload, no input but
	// the msg, and so each input sends it.
	if *r.Length == 0 {
		if len(r.Fields) > 0 {
			c.errf(where, "length 0 has no fields")
		}
		if m.onChange {
			c.errf(where, "length 0: on_change: false (the frame never changes)")
		}
	}
	m.length = *r.Length
	switch {
	case r.Every < 0 || r.Timeout < 0 || r.MinInterval < 0:
		c.errf(where, "every, timeout and min_interval are positive")
	case (r.Every > 0 || r.Owns != "") && r.Timeout == 0:
		c.errf(where, "every and owns need timeout, so a client that stops cannot leave them running")
	}
	// Each frame wears the micom's EEPROM: only an input sends one, only
	// when it changes, and not more often than minPersistentInterval.
	switch {
	case !r.Persistent:
	case r.Every != 0 || r.Owns != "" || len(r.End) > 0:
		c.errf(where, "persistent: no every, owns or end (each frame writes the micom's EEPROM)")
	case !m.onChange:
		c.errf(where, "persistent: on_change only (each frame writes the micom's EEPROM)")
	case r.MinInterval < minPersistentInterval:
		c.errf(where, "persistent: min_interval of at least %v (each frame writes the micom's EEPROM)", minPersistentInterval)
	}
	// Some frames wear it: the same, but only for those frames, so the
	// spacing is the engine's, not min_interval's.
	switch {
	case r.PersistentWhen == nil:
	case r.Persistent:
		c.errf(where, "persistent or persistent_when, not both")
	case len(r.PersistentWhen) == 0:
		c.errf(where, "persistent_when names at least one field")
	case r.Every != 0 || r.Owns != "":
		c.errf(where, "persistent_when: no every or owns (a repeat would rewrite the micom's EEPROM)")
	case !m.onChange:
		c.errf(where, "persistent_when: on_change only (each persistent frame writes the micom's EEPROM)")
	}
	if len(r.Fields) == 0 && m.length > 0 {
		c.errf(where, "fields are required")
	}
	used := make([]byte, m.length)
	for _, rf := range r.Fields {
		f, ok := compileField(c, where, rf, enums, m.length, true)
		if !ok {
			continue
		}
		if m.byName[f.name] != nil {
			c.errf(where+"."+f.name, "a field name is used once")
			continue
		}
		for _, k := range f.pos {
			if used[k/8]&(1<<(k%8)) != 0 {
				c.errf(where+"."+f.name, "overlaps another field at byte %d bit %d", k/8, k%8)
				break
			}
			used[k/8] |= 1 << (k % 8)
		}
		m.fields = append(m.fields, f)
		m.byName[f.name] = f
		m.computed = m.computed || f.src != nil
	}
	compilePersistWhen(c, where, m, r.PersistentWhen)
	for _, rf := range r.Fields {
		if len(rf.Ranges) > 0 {
			compileRanges(c, where, m, rf)
		}
		if len(rf.Remap) > 0 {
			if m.rawRemaps == nil {
				m.rawRemaps = map[string][]rawRemap{}
			}
			m.rawRemaps[rf.Name] = rf.Remap
		}
	}
	fill := byte(0)
	if r.Fill != nil {
		fill = *r.Fill
	}
	m.base = make([]byte, m.length)
	for i, u := range used {
		if u == 0 {
			m.base[i] = fill
		}
	}
	hdr, ok := hdrOf(where, r.Hdr)
	if !ok {
		return
	}
	m.hdr = hdr
	sendable(where, hdr, r.cmd())
	hc := hdrCmd{hdr, r.cmd()}
	if o := v.sent[hc]; o != nil {
		c.errf(where, "message %s already sends %x cmd %#02x", o.name, hdr, r.cmd())
		return
	}
	for _, s := range r.End {
		st := endStep{msg: s.Msg, set: map[string]inValue{}}
		for k, x := range s.Set {
			iv, err := toInValue(x)
			if err != nil {
				c.errf(where+".end["+s.Msg+"]", "%s: %v", k, err)
			}
			st.set[k] = iv
		}
		m.end = append(m.end, st)
	}
	v.sent[hc] = m
	v.messages[m.name] = m
	if m.dangerous != "" {
		v.markDangerous(hc, m.name, m.dangerous)
	}
}

// checkMessageRefs checks end steps and owns, once every message and the
// profile are compiled.
func checkMessageRefs(c *checker, v *Variant) {
	for _, n := range sortedKeys(v.messages) {
		m := v.messages[n]
		where := "messages[" + n + "]"
		for _, s := range m.end {
			t := v.messages[s.msg]
			if t == nil {
				c.errf(where+".end", "%q is not a to_micom message", s.msg)
				continue
			}
			if t.persistent {
				c.errf(where+".end", "%s is persistent: an end, sent unasked, may not write the micom's EEPROM", s.msg)
			}

			bad := false
			for _, k := range sortedKeys(s.set) {
				switch {
				case t.byName[k] == nil:
					c.errf(where+".end["+s.msg+"]", "%s: no such field", k)
					bad = true
				case t.byName[k].src != nil:
					c.errf(where+".end["+s.msg+"]", "%s: computed from %s, not set", k, t.byName[k].src)
					bad = true
				}
			}
			// An end runs unasked, perhaps before anything is received:
			// it must encode with the clock alone (any recent date).
			if f, err := t.encode(s.set, clockOnly(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))); err != nil && !bad {
				c.errf(where+".end["+s.msg+"]", "%v", err)
			} else if err == nil && t.persistWhen != nil && t.persists(f) {
				c.errf(where+".end["+s.msg+"]", "its frame is persistent (persistent_when): an end, sent unasked, may not write the micom's EEPROM")
			}
		}
		compileRequires(c, v, m, where+".requires")
		compileOptions(c, v, m, where, m.rawRemaps)
		for _, f := range m.fields {
			if f.src != nil && f.src.field != "" {
				compileSourceField(c, v, f, where+"."+f.name)
			}
			if r := f.reflect; r != nil {
				if d := v.decoderNamed(r.msg); d == nil {
					c.errf(where+"."+f.name, "reflects %q: no from_micom message by that name", r.msg)
				} else if d.field(r.field) == nil {
					c.errf(where+"."+f.name, "reflects %q: %s has no field %q", r.msg, r.msg, r.field)
				}
			}
		}
		if m.owns == "" {
			continue
		}
		i := slices.IndexFunc(v.profile, func(p periodicSpec) bool { return p.name == m.owns })
		switch {
		case i < 0 || v.profile[i].optIn != "":
			c.errf(where, "owns %q: no routine profile entry by that name", m.owns)
		case v.profile[i].hdr != m.hdr || v.profile[i].cmd != m.cmd:
			c.errf(where, "owns %q: a different frame (header and command must match)", m.owns)
		}
	}
}

// compileRequires resolves m's requirements against the from_micom fields.
// A field is named across messages, as telemetry names readings: the two
// shapes of one frame are two messages with one field.
func compileRequires(c *checker, v *Variant, m *msgSpec, where string) {
	for _, r := range m.rawRequires {
		w := where + "[" + r.Field + "]"
		same := fromMicomFields(v, r.Field)
		if len(same) == 0 {
			c.errf(w, "no from_micom field %q", r.Field)
			continue
		}
		f := same[0]
		for _, o := range same[1:] {
			if o.enum != f.enum || o.typ != f.typ {
				c.errf(w, "the from_micom fields named %q differ in type or enum", r.Field)
			}
		}
		if f.typ == "str" {
			c.errf(w, "a str field cannot be required")
			continue
		}
		req := requirement{field: r.Field, when: map[string]inValue{}, names: f.names}
		if len(r.In) == 0 {
			c.errf(w, "in lists the values that let the frame go")
		}
		for _, x := range r.In {
			iv, err := toInValue(x)
			code, ok := int64(0), err == nil
			switch {
			case !ok:
			case f.enum != "" && iv.kind == vStr:
				// Every code with the name: a signal's flag reads many as off.
				code, ok = f.codes[iv.str]
				for _, k := range slices.Sorted(maps.Keys(f.names)) {
					if ok && f.names[k] == iv.str && k != code {
						req.in = append(req.in, k)
					}
				}
			case f.enum == "" && iv.kind == vNum && iv.num == math.Trunc(iv.num):
				code = int64(iv.num)
			default:
				ok = false
			}
			if !ok {
				c.errf(w, "%v is not a value of %s (enum %q)", x, r.Field, f.enum)
				continue
			}
			req.in = append(req.in, code)
		}
		for _, k := range slices.Sorted(maps.Keys(r.If)) {
			mf := m.byName[k]
			iv, err := toInValue(r.If[k])
			if err == nil && mf != nil {
				err = mf.put(make([]byte, m.length), iv)
			}
			switch {
			case mf == nil:
				c.errf(w, "if: %s: no such field", k)
			case mf.src != nil:
				c.errf(w, "if: %s: computed from %s, not an input", k, mf.src)
			case err != nil:
				c.errf(w, "if: %v", err)
			default:
				req.when[k] = iv
			}
		}
		m.requires = append(m.requires, req)
		v.required[r.Field] = true
	}
}

// fromMicomFields are the from_micom fields called name, across messages.
func fromMicomFields(v *Variant, name string) []*field {
	var out []*field
	for _, hc := range slices.SortedFunc(maps.Keys(v.signals), func(a, b hdrCmd) int { return bytes.Compare(append(a.hdr[:], a.cmd), append(b.hdr[:], b.cmd)) }) {
		if s := v.signals[hc]; s.field != nil && s.name == name && !slices.Contains(out, s.field) {
			out = append(out, s.field)
		}
	}
	for _, ds := range v.decoders {
		for _, d := range ds {
			for _, f := range d.fields {
				if f.name == name {
					out = append(out, f)
				}
			}
		}
	}
	return out
}

// compileSourceField checks that a computed field's from_micom source exists
// and reads as the same kind of value (number, name, bool or text), and has
// it watched. Whether each value fits is checked at every send.
func compileSourceField(c *checker, v *Variant, f *field, where string) {
	same := fromMicomFields(v, f.src.field)
	if len(same) == 0 {
		c.errf(where, "from: no from_micom field %q", f.src.field)
		return
	}
	kind := func(x *field) string {
		if x.enum != "" {
			return "enum"
		}
		return x.typ
	}
	for _, s := range same {
		if kind(s) != kind(f) {
			c.errf(where, "from %q: its values are %s, this field takes %s", f.src.field, kind(s), kind(f))
			return
		}
	}
	v.required[f.src.field] = true
}

// clockOnly resolves clock sources at t, and nothing else.
func clockOnly(t time.Time) resolver {
	return func(f *field) (inValue, bool) {
		if f.src.clock == "" {
			return inValue{}, false
		}
		return clockSources[f.src.clock](t), true
	}
}

// owned is the profile entries a message silences while active: the one it
// owns, and any opt_in code entry that stands in for it.
func (v *Variant) owned(m *msgSpec) []string {
	if m.owns == "" {
		return nil
	}
	out := []string{m.owns}
	for _, p := range v.profile {
		if p.replaces == m.owns {
			out = append(out, p.name)
		}
	}
	return out
}

// compileField places a field (off and type, maybe bits; or DBC's
// start_bit and bit_length) within need bytes and checks its codec.
func compileField(c *checker, where string, r rawMsgField, enums map[string]map[string]int64, need int, toMicom bool) (*field, bool) {
	w := where + "." + r.Name
	n := len(c.errs)
	f := &field{name: r.Name, unit: r.Unit, scale: 1, offset: r.Offset, enum: r.Enum, min: r.Min, max: r.Max}
	if len(r.Ranges) > 0 && !toMicom {
		c.errf(w, "ranges are for to_micom fields")
	}
	if len(r.Remap) > 0 && !toMicom {
		c.errf(w, "remap is for to_micom fields")
	}
	switch {
	case r.Role == "":
		if r.Of != "" {
			c.errf(w, "of is for a field with role index")
		}
	case toMicom:
		c.errf(w, "role is for from_micom fields")
	case !slices.Contains(fieldRoles, r.Role):
		c.errf(w, "role is one of %s, not %q", strings.Join(fieldRoles, ", "), r.Role)
	case r.Of != "" && r.Role != "index":
		c.errf(w, "of is for a field with role index")
	case r.Of == r.Name:
		c.errf(w, "an index is not of itself")
	}
	f.role, f.of = r.Role, r.Of
	if r.Reflects != nil {
		if !toMicom {
			c.errf(w, "reflects is for to_micom fields")
		}
		f.reflect = &reflectSpec{msg: r.Reflects.Msg, field: r.Reflects.Field, unless: r.Reflects.Unless}
	}
	switch {
	case r.Name == "":
		c.errf(w, "a field needs a name")
	case toMicom && !validFieldName(r.Name):
		c.errf(w, "a to_micom field name is [a-z][a-z0-9_]* and not msg or end: it is the input's key")
	}
	little := false
	switch r.Endian {
	case "", "big":
	case "little":
		little = true
	default:
		c.errf(w, "endian is big or little, not %q", r.Endian)
	}
	switch {
	case r.Type == "str":
		f.typ = "str"
		if r.Off == nil || r.StartBit != nil {
			c.errf(w, "a str field is placed by off")
			return nil, false
		}
		f.off, f.width = *r.Off, r.Size
		if r.Size < 1 {
			c.errf(w, "a str field needs a size")
		}
		switch r.Encoding {
		case "", "ASCII":
		case "hex":
			f.hex, f.hexLE = true, little
		case "UTF-16LE":
			f.utf16 = true
			if r.Size%2 != 0 {
				c.errf(w, "a UTF-16LE field's size is even")
			}
		default:
			c.errf(w, "encoding is ASCII, UTF-16LE or hex, not %q", r.Encoding)
		}
		if r.PadRight != nil {
			f.hasPad, f.pad = true, *r.PadRight
			if f.hex {
				c.errf(w, "a hex field is exactly size bytes: no pad_right")
			}
		}
		if (r.Endian != "" && !f.hex) || r.Bits != "" || r.BitLength != 0 || r.Signed || r.Scale != nil || r.Offset != 0 || r.Enum != "" || r.Invalid != nil || r.Min != nil || r.Max != nil || r.Unit != "" {
			c.errf(w, "a str field has only off, size, encoding, pad_right and default (endian with hex)")
		}
		f.pos = bytePositions(f.off, f.width, false)
	case r.StartBit != nil:
		if r.Off != nil || r.Bits != "" {
			c.errf(w, "start_bit and bit_length place a field without off or bits")
		}
		switch r.Type {
		case "":
			f.typ, f.signed = "int", r.Signed
		case "bool":
			f.typ = "bool"
		default:
			c.errf(w, "a start_bit field's type is bool or absent (signed: true for a signed one)")
		}
		if r.BitLength < 1 || r.BitLength > 32 {
			c.errf(w, "bit_length is 1 to 32")
			return nil, false
		}
		f.pos = dbcPositions(*r.StartBit, r.BitLength, little)
	default:
		if r.Off == nil {
			c.errf(w, "a field is placed by off, or by start_bit and bit_length")
			return nil, false
		}
		typ := r.Type
		if typ == "" {
			typ = "u8"
		}
		width, ok := typeWidths[typ]
		if !ok {
			c.errf(w, "type is u8, u16, u24, u32, i8, i16, i24, i32, bool or str, not %q", typ)
			return nil, false
		}
		if r.Signed || r.BitLength != 0 {
			c.errf(w, "signed and bit_length are for start_bit fields (i8, i16, i24, i32 are signed)")
		}
		f.typ, f.signed = "int", typ[0] == 'i'
		if typ == "bool" {
			f.typ = "bool"
		}
		if r.Bits != "" {
			hi, lo, err := parseBits(r.Bits)
			switch {
			case err != nil:
				c.errf(w, "%v", err)
			case width != 1:
				c.errf(w, "bits are within one byte: u8, i8 or bool")
			}
			for k := hi; k >= lo; k-- {
				f.pos = append(f.pos, 8**r.Off+k)
			}
		} else {
			f.pos = bytePositions(*r.Off, width, little)
		}
	}
	if f.typ != "str" && (r.Size != 0 || r.Encoding != "" || r.PadRight != nil) {
		c.errf(w, "size, encoding and pad_right are for str")
	}
	for _, k := range f.pos {
		if k < 0 || k/8 >= need {
			c.errf(w, "must lie within the %d bytes the message's length promises", need)
			return nil, false
		}
	}
	if r.Scale != nil {
		f.scale = *r.Scale
	}
	if (f.typ != "int" || f.enum != "") && (r.Scale != nil || r.Offset != 0 || r.Min != nil || r.Max != nil) {
		c.errf(w, "scale, offset, min and max are for numbers, not str, bool or enum")
	}
	if f.scale == 0 || math.IsNaN(f.scale) || math.IsInf(f.scale, 0) {
		c.errf(w, "scale is a finite number, not 0")
	}
	if r.Min != nil && r.Max != nil && *r.Min > *r.Max {
		c.errf(w, "min is above max")
	}
	if r.Invalid != nil && f.typ != "str" {
		if *r.Invalid >= 1<<f.nbits() {
			c.errf(w, "invalid %#x does not fit the field's %d bits", *r.Invalid, f.nbits())
		}
		f.hasInvalid, f.invalid = true, *r.Invalid
	}
	if f.enum != "" {
		t, ok := enums[f.enum]
		if !ok {
			c.errf(w, "no enum %q", f.enum)
		}
		if f.typ != "int" {
			c.errf(w, "an enum is an integer field")
		}
		f.codes, f.names = t, map[int64]string{}
		lo, hi := f.rawRange()
		for _, name := range sortedKeys(t) {
			code := t[name]
			if code < lo || code > hi || f.hasInvalid && uint64(code)&(1<<f.nbits()-1) == f.invalid {
				c.errf(w, "enum %s: %s (%d) does not fit the field or is its invalid marker", f.enum, name, code)
			}
			f.names[code] = name
		}
	}
	if !toMicom {
		// Field.Value is an int: 32 bits on arm.
		lo, hi := f.rawRange()
		a, b := float64(lo)*f.scale+f.offset, float64(hi)*f.scale+f.offset
		if f.typ != "str" && (math.Min(a, b) < math.MinInt32 || math.Max(a, b) > math.MaxInt32) {
			c.errf(w, "a value from the micom must fit 32 bits (Field.Value is an int)")
		}
		if r.Default != nil || r.Min != nil || r.Max != nil {
			c.errf(w, "default, min and max are for to_micom")
		}
		f.fractional = f.scale != math.Trunc(f.scale) || f.offset != math.Trunc(f.offset)
	}
	if s := r.From; s != nil {
		f.src = &fieldSource{clock: s.Clock, field: s.Field}
		switch {
		case !toMicom:
			c.errf(w, "from is for to_micom fields")
		case (s.Clock == "") == (s.Field == ""):
			c.errf(w, "from is {clock: NAME} or {field: NAME}")
		case s.Clock == "weekday":
			for _, d := range weekdays {
				if _, ok := f.codes[d]; !ok || f.enum == "" {
					c.errf(w, "from clock weekday: an enum field whose table names %s", strings.Join(weekdays[:], ", "))
					break
				}
			}
		case s.Clock != "":
			if clockSources[s.Clock] == nil {
				c.errf(w, "from clock: %q is not one of %s", s.Clock, strings.Join(sortedKeys(clockSources), ", "))
			} else if f.typ != "int" || f.enum != "" {
				c.errf(w, "from clock %s: a number field", s.Clock)
			}
		}
	}
	if len(c.errs) > n {
		return nil, false
	}
	if r.Default != nil {
		d, err := toInValue(r.Default)
		if err == nil {
			err = f.put(make([]byte, need), d)
		}
		if err != nil {
			c.errf(w, "default: %v", err)
			return nil, false
		}
		f.def = &d
	}
	return f, true
}

// fieldRange is a bound on a to_micom field that holds while every field in when has that value.
type fieldRange struct {
	when     map[string]inValue
	raw      *rawOpt  // unresolved until the from_micom fields are known (checkMessageRefs)
	opt      *optCond // and from_micom field's value that makes it hold
	min, max *float64
}

// rawOpt is a from_micom field and the values of it that make something hold.
type rawOpt struct {
	field string
	in    []any
}

// optCond holds while the from_micom field last had one of the values in: an option of the car
// the micom reported (the variant coding's), as a name for an enum, a number or a bool.
type optCond struct {
	field string
	in    []inValue
	names []string // as written, to say what held
}

func (o *optCond) String() string { return o.field + " in [" + strings.Join(o.names, ", ") + "]" }

// holds is whether the field's last valid value is one of in; false with nothing received (or no src).
func (o *optCond) holds(src resolver) bool {
	if o == nil || src == nil {
		return false
	}
	v, ok := src(&field{src: &fieldSource{field: o.field}})
	return ok && slices.Contains(o.in, v)
}

// fieldRemap is a rawRemap compiled: the names to send in place of others while opt holds.
type fieldRemap struct {
	opt *optCond
	to  map[string]string
}

// remapped is the value to send: v, or the name a remap that holds gives for it.
func (f *field) remapped(v inValue, src resolver) inValue {
	if v.kind != vStr {
		return v
	}
	for _, r := range f.remap {
		if to, ok := r.to[v.str]; ok && r.opt.holds(src) {
			return inValue{kind: vStr, str: to}
		}
	}
	return v
}

// compileOpt resolves a from_micom field and the values of it that make a condition hold, as
// requires does: the field exists on a from_micom message, and the values are its own.
func compileOpt(c *checker, v *Variant, w string, o rawOpt) *optCond {
	same := fromMicomFields(v, o.field)
	if len(same) == 0 {
		c.errf(w, "no from_micom field %q", o.field)
		return nil
	}
	f := same[0]
	for _, x := range same[1:] {
		if x.enum != f.enum || x.typ != f.typ {
			c.errf(w, "the from_micom fields named %q differ in type or enum", o.field)
			return nil
		}
	}
	if f.typ == "str" {
		c.errf(w, "a str field cannot be a condition")
		return nil
	}
	// Every field named o.field, not just the first found: a same-named
	// field of another message may be scaled even when this one is not.
	for _, x := range same {
		if x.enum == "" && x.typ != "bool" && (x.scale != 1 || x.offset != 0) {
			c.errf(w, "%s is scaled: a condition compares the value, which a scale or offset makes unreachable", o.field)
			return nil
		}
	}
	oc := &optCond{field: o.field}
	for _, x := range o.in {
		iv, err := toInValue(x)
		ok := err == nil
		switch {
		case !ok:
		case f.enum != "":
			_, ok = f.codes[iv.str]
			ok = ok && iv.kind == vStr
		case f.typ == "bool":
			if iv.kind == vNum && (iv.num == 0 || iv.num == 1) {
				iv, ok = inValue{kind: vBool, b: iv.num == 1}, true
			} else {
				ok = iv.kind == vBool
			}
		default:
			ok = iv.kind == vNum
		}
		if !ok {
			c.errf(w, "%v is not a value of %s (enum %q)", x, o.field, f.enum)
			return nil
		}
		oc.in = append(oc.in, iv)
		oc.names = append(oc.names, fmt.Sprint(x))
	}
	v.required[o.field] = true
	return oc
}

// compileOptions resolves what m's fields hold on a from_micom field: ranges' field and remaps.
func compileOptions(c *checker, v *Variant, m *msgSpec, where string, raws map[string][]rawRemap) {
	defer func() {
		// The option may arrive after an input: a repeat or a held frame is built again at every send.
		for _, f := range m.fields {
			if len(f.remap) > 0 || slices.ContainsFunc(f.ranges, func(r fieldRange) bool { return r.opt != nil }) {
				m.computed = true
			}
		}
	}()
	for _, f := range m.fields {
		w := where + "." + f.name
		for i := range f.ranges {
			if r := &f.ranges[i]; r.raw != nil {
				r.opt = compileOpt(c, v, w+".ranges["+strconv.Itoa(i)+"]", *r.raw)
			}
		}
		for i, rr := range raws[f.name] {
			at := w + ".remap[" + strconv.Itoa(i) + "]"
			if f.enum == "" {
				c.errf(at, "remap is for enum fields")
				break
			}
			if len(rr.To) == 0 || len(rr.In) == 0 || rr.Field == "" {
				c.errf(at, "field, in and to are required")
				continue
			}
			opt := compileOpt(c, v, at, rawOpt{field: rr.Field, in: rr.In})
			ok := opt != nil
			for from, to := range rr.To {
				if _, a := f.codes[from]; !a {
					c.errf(at, "to: %q is not in enum %s", from, f.enum)
					ok = false
				}
				if _, a := f.codes[to]; !a {
					c.errf(at, "to: %q is not in enum %s", to, f.enum)
					ok = false
				}
			}
			if ok {
				f.remap = append(f.remap, fieldRemap{opt: opt, to: rr.To})
			}
		}
	}
}

// compileRanges resolves the ranges of rf: each when names another field of m, with one of its enum's
// names or a number.
func compileRanges(c *checker, where string, m *msgSpec, rf rawMsgField) {
	f := m.byName[rf.Name]
	w := where + "." + rf.Name + ".ranges"
	if f == nil {
		return
	}
	if f.typ != "int" || f.enum != "" {
		c.errf(w, "ranges are for number fields")
		return
	}
	for i, rr := range rf.Ranges {
		at := fmt.Sprintf("%s[%d]", w, i)
		if len(rr.When) == 0 && rr.Field == "" {
			c.errf(at, "when is required (or field and in)")
			continue
		}
		if (rr.Field == "") != (len(rr.In) == 0) {
			c.errf(at, "field and in go together")
			continue
		}
		if rr.Min == nil && rr.Max == nil {
			c.errf(at, "min or max is required")
			continue
		}
		if rr.Min != nil && rr.Max != nil && *rr.Min > *rr.Max {
			c.errf(at, "min is above max")
			continue
		}
		fr := fieldRange{when: map[string]inValue{}, min: rr.Min, max: rr.Max}
		if rr.Field != "" {
			fr.raw = &rawOpt{field: rr.Field, in: rr.In}
		}
		for _, k := range slices.Sorted(maps.Keys(rr.When)) {
			o := m.byName[k]
			if o == nil || o == f {
				c.errf(at, "when: %s is not another field of the message", k)
				continue
			}
			if o.src != nil {
				c.errf(at, "when: %s: computed from %s, not an input", k, o.src)
				continue
			}
			v, err := toInValue(rr.When[k])
			if err != nil {
				c.errf(at, "when: %s: %v", k, err)
				continue
			}
			if err := o.put(make([]byte, m.length), v); err != nil {
				c.errf(at, "when: %v", err)
				continue
			}
			fr.when[k] = v
		}
		f.ranges = append(f.ranges, fr)
	}
}

// checkRanges is whether the value of each field with ranges is inside the ones that apply: those whose
// when fields have the values given (a default counts).
func (m *msgSpec) checkRanges(vals map[string]inValue, src resolver) error {
	get := func(name string) (inValue, bool) {
		if v, ok := vals[name]; ok {
			return v, true
		}
		if d := m.byName[name].def; d != nil {
			return *d, true
		}
		return inValue{}, false
	}
	for _, f := range m.fields {
		v, ok := get(f.name)
		if len(f.ranges) == 0 || !ok || v.kind != vNum {
			continue
		}
		for _, r := range f.ranges {
			applies := true
			for k, want := range r.when {
				if got, ok := get(k); !ok || got != want {
					applies = false
					break
				}
			}
			if r.raw != nil && !r.opt.holds(src) {
				applies = false
			}
			var cond []string
			for _, k := range slices.Sorted(maps.Keys(r.when)) {
				cond = append(cond, k+"="+r.when[k].String())
			}
			if r.opt != nil {
				cond = append(cond, r.opt.String())
			}
			switch {
			case !applies:
			case r.min != nil && v.num < *r.min:
				return fmt.Errorf("%s: %s is below the minimum %v when %s", f.name, v, *r.min, strings.Join(cond, ", "))
			case r.max != nil && v.num > *r.max:
				return fmt.Errorf("%s: %s is above the maximum %v when %s", f.name, v, *r.max, strings.Join(cond, ", "))
			}
		}
	}
	return nil
}

// compilePersistWhen resolves persistent_when: enum fields that are inputs,
// each with one of its names, which the defaults must not all have (a frame
// built from them would write the EEPROM unasked).
func compilePersistWhen(c *checker, where string, m *msgSpec, raw map[string]any) {
	if len(raw) == 0 {
		return
	}
	m.persistWhen = map[*field]uint64{}
	defaults := true
	for _, k := range sortedKeys(raw) {
		f := m.byName[k]
		switch {
		case f == nil:
			c.errf(where+".persistent_when", "%s: no such field", k)
			continue
		case f.codes == nil:
			c.errf(where+".persistent_when", "%s: an enum field", k)
			continue
		case f.src != nil:
			c.errf(where+".persistent_when", "%s: computed from %s, not an input", k, f.src)
			continue
		}
		name, ok := raw[k].(string)
		code, known := f.codes[name]
		if !ok || !known {
			c.errf(where+".persistent_when", "%s: %v is not in enum %s", k, raw[k], f.enum)
			continue
		}
		scratch := make([]byte, m.length)
		f.put(scratch, inValue{kind: vStr, str: name})
		m.persistWhen[f] = f.load(scratch)
		if f.def == nil || f.def.kind != vStr || f.codes[f.def.str] != code {
			defaults = false
		}
	}
	if defaults && len(m.persistWhen) == len(raw) {
		c.errf(where+".persistent_when", "the defaults match: a frame built from them would write the micom's EEPROM")
	}
}
