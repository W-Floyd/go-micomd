package micom

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"sort"
)

// WriteKind is a frame the SoC may send to the micom, as the variant names
// it: a to_micom message or a send entry.
type WriteKind struct {
	Name   string `json:"name"`
	Hdr    string `json:"hdr"`
	Cmd    byte   `json:"cmd"`
	Status string `json:"status"`
	// Dangerous is why the variant marks it dangerous, "" if it does not.
	Dangerous string `json:"dangerous,omitempty"`
	// Empty is whether the frame carries no payload: a request for data.
	Empty bool `json:"empty,omitempty"`
	// Len is the payload length a to_micom message declares, 0 where it is free or the frame is fixed.
	Len int `json:"len,omitempty"`
}

// WriteKinds lists the frames the variant names for the SoC to send, by name.
func (v *Variant) WriteKinds() []WriteKind {
	var out []WriteKind
	seen := map[string]bool{}
	for _, m := range v.sent {
		if seen[m.name] {
			continue
		}
		seen[m.name] = true
		d := m.dangerous
		if d == "" {
			d = v.dangerousReason(m.hdr, m.cmd)
		}
		out = append(out, WriteKind{m.name, hex.EncodeToString(m.hdr[:]), m.cmd, m.status, d, m.length == 0, m.length})
	}
	for _, s := range v.sends {
		if seen[s.name] {
			continue
		}
		seen[s.name] = true
		var hdr [4]byte
		var cmd byte
		var empty bool
		if s.frame != nil {
			hdr, cmd, empty = s.frame.Hdr, s.frame.Cmd, len(s.frame.Payload) == 0
		} else {
			hdr, cmd, empty = s.pattern.Hdr, s.pattern.Cmd, len(s.pattern.Lo) == 0
		}
		d := s.dangerous
		if d == "" {
			d = v.dangerousReason(hdr, cmd)
		}
		out = append(out, WriteKind{s.name, hex.EncodeToString(hdr[:]), cmd, s.status, d, empty, 0})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ClassifyWrite names a frame the SoC sent and says why it is dangerous: the
// name is "" for a frame the variant does not know, and dangerous "" for one
// it does not mark.
func (v *Variant) ClassifyWrite(f Frame) (name, dangerous string) {
	if m := v.sent[hdrCmd{f.Hdr, f.Cmd}]; m != nil {
		name, dangerous = m.name, m.dangerous
	} else {
		for _, s := range v.sends {
			if s.frame != nil && s.frame.Hdr == f.Hdr && s.frame.Cmd == f.Cmd && bytes.Equal(s.frame.Payload, f.Payload) ||
				s.pattern != nil && s.pattern.Match(f) {
				name, dangerous = s.name, s.dangerous
				break
			}
		}
	}
	if dangerous == "" {
		dangerous = v.dangerousReason(f.Hdr, f.Cmd)
	}
	return name, dangerous
}

// BuildSent is the frame of the to_micom message or whole-frame send entry
// called name. A message takes payload as given, which must be as long as it
// declares; a send entry is fixed and payload is ignored.
func (v *Variant) BuildSent(name string, payload []byte) (Frame, error) {
	for _, m := range v.sent {
		if m.name != name {
			continue
		}
		if m.length != 0 && len(payload) != m.length {
			return Frame{}, fmt.Errorf("%s takes a %d-byte payload, not %d", name, m.length, len(payload))
		}
		return Frame{Hdr: m.hdr, Cmd: m.cmd, Payload: append([]byte(nil), payload...)}, nil
	}
	if f, ok := v.SendNamed(name); ok {
		return f, nil
	}
	return Frame{}, fmt.Errorf("variant %s has no message %q to send", v.Name, name)
}
