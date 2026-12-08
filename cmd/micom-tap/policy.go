package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	micom "github.com/W-Floyd/go-micomd"
)

// PolicyState is which frames the SoC sends reach the car.
type PolicyState struct {
	// Preset is the last preset applied; "custom" once anything was edited.
	Preset         string `json:"preset"`
	BlockDangerous bool   `json:"block_dangerous"`
	BlockKnown     bool   `json:"block_known"`
	BlockUnknown   bool   `json:"block_unknown"`
	// PassReads lets a frame with no payload through whatever it is named,
	// unless it is dangerous: stock asks the micom for data that way, and a
	// request held back is an answer the stock UI never gets.
	PassReads bool `json:"pass_reads"`
	// Overrides are per-frame decisions ("allow" or "block"), by key: a
	// variant name, or ?HDR/CMD for a frame it does not name.
	Overrides map[string]string `json:"overrides"`
}

var presets = map[string]PolicyState{
	// Nothing the SoC sends reaches the car, bar the link's own frames.
	"monitor": {Preset: "monitor", BlockDangerous: true, BlockKnown: true, BlockUnknown: true, PassReads: true},
	// What the variant names passes, bar what it marks dangerous; frames it does not know pass.
	"normal": {Preset: "normal", BlockDangerous: true, PassReads: true},
	// Everything passes.
	"passthrough": {Preset: "passthrough", PassReads: true},
}

// Policy decides, per SoC frame, pass or block. It is safe for concurrent use.
type Policy struct {
	mu   sync.Mutex
	st   PolicyState
	path string
}

// NewPolicy starts from preset, or from path if that file exists, and saves
// every change to path when one is given.
func NewPolicy(path, preset string) (*Policy, error) {
	p := &Policy{}
	if err := p.Apply(PolicyChange{Preset: preset}); err != nil {
		return nil, err
	}
	p.path = path // after the preset, which must not overwrite the file that wins over it
	if path != "" {
		b, err := os.ReadFile(path)
		switch {
		case err == nil:
			var st PolicyState
			if err := json.Unmarshal(b, &st); err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			if st.Overrides == nil {
				st.Overrides = map[string]string{}
			}
			p.st = st
		case !os.IsNotExist(err):
			return nil, err
		}
	}
	return p, nil
}

// PolicyChange is one edit: a preset, group switches, and per-frame decisions
// ("allow", "block" or "clear" to drop the override).
type PolicyChange struct {
	Preset         string            `json:"preset,omitempty"`
	BlockDangerous *bool             `json:"block_dangerous,omitempty"`
	BlockKnown     *bool             `json:"block_known,omitempty"`
	BlockUnknown   *bool             `json:"block_unknown,omitempty"`
	PassReads      *bool             `json:"pass_reads,omitempty"`
	Overrides      map[string]string `json:"overrides,omitempty"`
}

// Apply edits the policy and saves it.
func (p *Policy) Apply(c PolicyChange) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	st := p.st
	st.Overrides = map[string]string{}
	for k, v := range p.st.Overrides {
		st.Overrides[k] = v
	}
	if c.Preset != "" {
		ps, ok := presets[c.Preset]
		if !ok {
			return fmt.Errorf("unknown preset %q (monitor, normal, passthrough)", c.Preset)
		}
		st = ps
		st.Overrides = map[string]string{}
	}
	edited := false
	for dst, src := range map[*bool]*bool{&st.BlockDangerous: c.BlockDangerous, &st.BlockKnown: c.BlockKnown, &st.BlockUnknown: c.BlockUnknown, &st.PassReads: c.PassReads} {
		if src != nil {
			*dst, edited = *src, true
		}
	}
	for k, v := range c.Overrides {
		switch v {
		case "allow", "block":
			st.Overrides[k] = v
		case "clear":
			delete(st.Overrides, k)
		default:
			return fmt.Errorf("override %q: %q is not allow, block or clear", k, v)
		}
		edited = true
	}
	if edited {
		st.Preset = "custom"
	}
	p.st = st
	return p.save()
}

func (p *Policy) save() error {
	if p.path == "" {
		return nil
	}
	b, _ := json.MarshalIndent(p.st, "", "  ")
	tmp := filepath.Join(filepath.Dir(p.path), "."+filepath.Base(p.path)+".new")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p.path)
}

// State is a copy of the current policy.
func (p *Policy) State() PolicyState {
	p.mu.Lock()
	defer p.mu.Unlock()
	st := p.st
	st.Overrides = map[string]string{}
	for k, v := range p.st.Overrides {
		st.Overrides[k] = v
	}
	return st
}

// isLink is the link's own frames: the SoC's hello, the CPU-alive reply and
// the alive start and stop. Blocking them makes the micom reset the SoC, so
// no policy touches them.
func isLink(f micom.Frame) bool { return isLinkCmd(f.Hdr, f.Cmd) }

func isLinkCmd(hdr [4]byte, cmd byte) bool {
	if hdr != [4]byte{0x8a, 0x01, 0x01, 0x01} {
		return false
	}
	switch cmd {
	case 0x01, 0x0f, 0x10, 0x11:
		return true
	}
	return false
}

// Decide says whether the frame with key is blocked, and why. dangerous is
// the variant's reason, known whether it names the frame, empty whether its
// payload is.
func (p *Policy) Decide(key, dangerous string, known, empty bool) (block bool, why string) {
	st := p.State()
	switch st.Overrides[key] {
	case "allow":
		return false, "override: allow"
	case "block":
		return true, "override: block"
	}
	if dangerous != "" && st.BlockDangerous {
		return true, "dangerous: " + dangerous
	}
	if empty && st.PassReads && dangerous == "" {
		return false, "probable read (no payload)"
	}
	if known && st.BlockKnown {
		return true, "known writes blocked"
	}
	if !known && st.BlockUnknown {
		return true, "unknown frames blocked"
	}
	return false, ""
}
