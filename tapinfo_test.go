package micom

import (
	"encoding/hex"
	"testing"
)

func TestClassifyWrite(t *testing.T) {
	v, err := LoadVariant("kia-ev6-gen5w")
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]WriteKind{}
	for _, k := range v.WriteKinds() {
		kinds[k.Name] = k
	}
	for _, tc := range []struct {
		name      string
		payload   []byte
		dangerous bool
	}{
		{"ev-utility-mode", []byte{2}, true},
		{"ev-charge-limits", make([]byte, 7), true},
		{"cpu-alive-start", nil, false},
	} {
		k, ok := kinds[tc.name]
		if !ok {
			t.Errorf("%s: not in WriteKinds", tc.name)
			continue
		}
		hdr, _ := hex.DecodeString(k.Hdr)
		f := Frame{Cmd: k.Cmd, Payload: tc.payload}
		copy(f.Hdr[:], hdr)
		if tc.payload == nil {
			if sf, ok := v.SendNamed(tc.name); ok {
				f = sf
			}
		}
		name, danger := v.ClassifyWrite(f)
		if name != tc.name || (danger != "") != tc.dangerous || (k.Dangerous != "") != tc.dangerous {
			t.Errorf("%s: ClassifyWrite = %q, %q (kind dangerous %q), want dangerous %v", tc.name, name, danger, k.Dangerous, tc.dangerous)
		}
	}
	// A frame no entry names.
	if name, _ := v.ClassifyWrite(Frame{Hdr: [4]byte{1, 2, 3, 4}, Cmd: 0x7e}); name != "" {
		t.Errorf("unknown frame named %q", name)
	}
}
