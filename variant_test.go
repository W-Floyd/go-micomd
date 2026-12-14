package micom

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Every embedded variant loads, and no two could match one command line
// equally well.
func TestVariantsResolve(t *testing.T) {
	names := VariantNames()
	if len(names) == 0 {
		t.Fatal("no embedded variants")
	}
	for _, n := range names {
		v, err := LoadVariant(n)
		if err != nil {
			t.Errorf("%s: %v", n, err)
			continue
		}
		if v.Name != n || v.Source != "embedded" {
			t.Errorf("%s: loaded as %q from %q", n, v.Name, v.Source)
		}
		if _, err := v.YAML(); err != nil {
			t.Errorf("%s: YAML: %v", n, err)
		}
	}
	if amb := ambiguousMatches(); len(amb) > 0 {
		t.Errorf("ambiguous matches: %v", amb)
	}
}

// Each file is refused, with the reason in the error.
func TestLoadVariantRefuses(t *testing.T) {
	const head = "schema: 1\nname: t\nextends: hkmc-gen5w\n"
	// A to_micom message m (audio_tx, cmd 0x40, 2 bytes) and a from_micom
	// one; extra is more keys of the message, or more messages after it.
	tx := func(fields, extra string) string {
		return head + "messages: [{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 2, status: code, ref: r, fields: [" + fields + "]" + extra + "]\n"
	}
	rx := func(fields, extra string) string {
		return head + "messages: [{name: M, dir: from_micom, hdr: system_rx, cmd: 0x40, fields: [" + fields + "]" + extra + "]\n"
	}
	const f0 = "{name: a, off: 0}"
	const fs = "{name: s, off: 1, enum: setting_off_on}"
	const prof = "profile: [{name: q, every: 1s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: captured, ref: r}]\n"
	for _, tc := range []struct {
		name, yaml, want string
	}{
		{"unknown key", head + "colour: red\n", "field colour not found"},
		{"repeated key", head + "title: a\ntitle: b\n", "already defined"},
		{"schema", "schema: 2\nname: t\n", "schema: is 2"},
		{"name", "schema: 1\nname: T_1\n", "not [a-z0-9-]"},
		{"unknown parent", "schema: 1\nname: t\nextends: nope\n", "no such embedded variant"},
		{"cycle", "schema: 1\nname: hkmc-gen5w\nextends: hkmc-gen5w\n", "a cycle"},
		{"schema differs from the parent's", "schema: 2\nname: t\nextends: hkmc-gen5w\n", "schema 1 does not match t's 2"},
		{"bad header", head + "headers: {x: {hdr: \"8a 01 01\", dir: to_micom}}\n", "not 4 hex bytes"},
		{"header dir", head + "headers: {x: {hdr: \"8a 01 01 02\", dir: up}}\n", "dir is from_micom or to_micom"},
		{"bad checksum", head + "send: [{name: s, frame: \"ff 85 02 01 02 0b 00 03 02 01 71\", status: captured, ref: r}]\n", "bad checksum"},
		{"range over the header", head + "send: [{name: s, pattern: \"ff 85 02 01 [02-03] 03 00 02 [00-23] ..\", status: captured, ref: r}]\n", "only payload bytes"},
		{"frame and pattern", head + "send: [{name: s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", pattern: \"ff 85 02 01 02 03 00 02 [00-23] ..\", status: captured, ref: r}]\n", "exactly one of frame, pattern"},
		{"send msg unknown", tx(f0, "}") + "send: [{name: s, msg: nope, set: {a: 1}, status: captured, ref: r}]\n", "is not a to_micom message"},
		{"send msg bad field", tx(f0, "}") + "send: [{name: s, msg: m, set: {b: 1}, status: captured, ref: r}]\n", "no such field"},
		{"send msg without set", tx(f0, "}") + "send: [{name: s, msg: m, status: captured, ref: r}]\n", "exactly one of frame, pattern"},
		{"send frame and msg", tx(f0, "}") + "send: [{name: s, msg: m, set: {a: 1}, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: captured, ref: r}]\n", "exactly one of frame, pattern"},
		{"send msg persistent", tx(f0, ", persistent: true, min_interval: 1s}") + "send: [{name: s, msg: m, set: {a: 1}, status: captured, ref: r}]\n", `"m" is persistent: a send entry is one static frame`},
		{"send msg requires", tx(f0, ", requires: [{field: Navigation, in: [1]}]}") + "send: [{name: s, msg: m, set: {a: 1}, status: captured, ref: r}]\n", `"m" has requires: a send entry is encoded once at load`},
		{"send msg computed (option-gated ranges)", tx("{name: a, off: 0, ranges: [{field: Navigation, in: [1], max: 2}]}", "}") + "send: [{name: s, msg: m, set: {a: 1}, status: captured, ref: r}]\n", `"m" is computed (ranges, remap or a from: field`},
		{"alive reply", head + "send: [{name: s, frame: \"ff 8a 01 01 01 0f 00 02 00 79\", status: captured, ref: r}]\n", "CPU-alive"},
		{"dangerous in profile", head + "profile: [{name: p, every: 1s, frame: \"ff 8a 01 01 01 07 00 01 72\", status: captured, ref: r}]\n", "a profile frame is sent unasked"},
		{"undeclared header", head + "send: [{name: s, frame: \"ff 88 0c 01 0c 5c 00 01 2b\", status: captured, ref: r}]\n", "not a to_micom header"},
		{"from_micom header", head + "send: [{name: s, frame: \"ff 01 8a 01 81 01 00 01 f4\", status: captured, ref: r}]\n", "not a to_micom header"},
		{"send status", head + "send: [{name: s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", ref: r}]\n", "status is required"},
		{"send status value", head + "send: [{name: s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: seen, ref: r}]\n", "is not captured, code or inferred"},
		{"send ref", head + "send: [{name: s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: captured}]\n", "ref is required"},
		{"send twice", head + "send: [{name: s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: captured, ref: r}, {name: s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: captured, ref: r}]\n", "once"},
		{"profile inferred", head + "profile: [{name: p, every: 1s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: inferred, ref: r}]\n", "must be captured"},
		{"profile code", head + "profile: [{name: p, every: 1s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: code, ref: r}]\n", "must be captured"},
		{"opt_in code captured", head + "profile: [{name: p, every: 1s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", opt_in: code, replaces: q, status: captured, ref: r}]\n", "opt_in code is for status code"},
		{"opt_in code alone", head + "profile: [{name: p, every: 1s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", opt_in: code, status: code, ref: r}]\n", "needs replaces"},
		{"replaces nothing", head + "profile: [{name: p, every: 1s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", opt_in: code, replaces: q, status: code, ref: r}]\n", "no routine entry"},
		{"replaces another frame", head + "profile: [{name: q, every: 1s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: captured, ref: r}, {name: p, every: 1s, frame: \"ff 85 02 01 02 0c 00 03 02 01 77\", opt_in: code, replaces: q, status: code, ref: r}]\n", "a different frame"},
		{"replaces without code", head + "profile: [{name: q, every: 1s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: captured, ref: r}, {name: p, every: 1s, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", replaces: q, status: captured, ref: r}]\n", "only for opt_in code"},
		{"profile every", head + "profile: [{name: p, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: captured, ref: r}]\n", "every must be positive"},
		{"profile placeholder", head + "profile: [{name: p, every: 1s, template: \"ff 85 02 01 02 0b 00 03 {weekday} 01 ..\", status: captured, ref: r}]\n", "unknown placeholder"},
		{"profile placeholder in the header", head + "profile: [{name: p, every: 1s, template: \"ff 85 02 {hour} 02 0b 00 03 02 01 ..\", status: captured, ref: r}]\n", "must be hex bytes"},
		{"profile template length", head + "profile: [{name: p, every: 1s, template: \"ff 85 02 01 02 0b 00 04 02 {second} ..\", status: captured, ref: r}]\n", "length field"},
		{"profile opt-in", head + "profile: [{name: p, every: 1s, opt_in: always, frame: \"ff 85 02 01 02 0b 00 03 02 01 70\", status: captured, ref: r}]\n", "opt_in is clock"},
		{"match ref", head + "match: {cmdline: {vehicle_info: 1}, status: captured}\n", "ref is required"},
		{"match key", head + "match: {cmdline: {vin: 1}, status: captured, ref: r}\n", "unknown key \"vin\""},
		{"expect key", head + "expect: {colour: 1}\n", "unknown key \"colour\""},
		{"key name", head + "keys: {push: [{type: 0, code: 1, key: KEY_NOPE}]}\n", "unknown key name"},
		{"push type", head + "keys: {push: [{type: 9, code: 1}]}\n", "type 0-7"},
		{"knob type", head + "keys: {knobs: [{type: 2, code: 1}]}\n", "type 8-11"},
		{"key frame header", head + "keys: {frame: {hdr: nowhere, cmd: 1}}\n", "neither a header name"},
		{"two kinds", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L, flag: {on: 1, off: 0}, enum: {1: a}}]\n", "exactly one of"},
		{"no kind", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L}]\n", "exactly one of"},
		{"unknown state", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L, flag: {on: 1, off: 0}, state: colour}]\n", "not a CarClimate field"},
		{"state kind", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L, flag: {on: 1, off: 0}, state: driver_set_f}]\n", "needs another kind"},
		{"value state", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L, flag: {on: 1, off: 0}, values: {2: {text: x, state: 1}}}]\n", "only a number's values"},
		{"format verb", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L, number: {format: \"%s\"}}]\n", "only %d or %#02x"},
		{"two verbs", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L, number: {format: \"%d %d\"}}]\n", "at most one verb"},
		{"unknown format", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L, enum: {1: a}, unknown: \"%x\"}]\n", "only %d or %#02x"},
		{"signal label", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, enum: {1: a}}]\n", "label is required"},
		{"signal cmd taken", head + "messages: [{name: a, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L, enum: {1: a}}, {name: b, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: [2, 1], label: L, enum: {1: a}}]\n", "already signal a"},
		{"signals key", head + "signals: [{name: s, hdr: \"43 c2 00 c3\", cmd: 1, label: L, enum: {1: a}}]\n", "signals: moved to messages:"},
		{"signal to_micom", head + "messages: [{name: s, dir: to_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L, enum: {1: a}}]\n", "a signal (flag, enum, number, fan, bits, burst) is from_micom"},
		{"signal fields", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 1, label: L, enum: {1: a}, fields: [{name: f, off: 0}]}]\n", "a signal has no fields"},
		{"message cmd list", head + "messages: [{name: M, dir: from_micom, hdr: system_rx, cmd: [0x40, 0x41], length: 1, fields: [" + f0 + "]}]\n", "cmd is one command"},
		{"signal and message", head + "messages: [{name: s, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 0x60, label: L, enum: {1: a}}, {name: m, dir: from_micom, hdr: \"43 c2 00 c3\", cmd: 0x60, length: 1, fields: [{name: f, off: 0}]}]\n", "signal s already reads"},
		{"decode", head + "decode: [{name: d, hdr: \"0c 88 01 8c\", cmd: 0x5c, min_len: 2, fields: [{name: f, off: 1}]}]\n", "decode: moved to messages:"},
		{"from_micom guard", rx(f0, ", min_length: 2, when: [{eq: 1}]}"), "a guard is {off"},
		{"from_micom shadowed", rx(f0, ", min_length: 2}, {name: N, dir: from_micom, hdr: system_rx, cmd: 0x40, min_length: 3, fields: [{name: b, off: 2}]}"), `never decodes: "M", earlier`},
		{"from_micom shadowed, open header", head + "messages: [{name: M, dir: from_micom, hdr: \"01 8a ?? 81\", cmd: 0x40, length: 3, fields: [" + f0 + "]}, " +
			"{name: N, dir: from_micom, hdr: system_rx, cmd: 0x40, length: 3, when: [{off: 1, eq: 2}], fields: [{name: b, off: 2}]}]\n", "never decodes"},
		{"from_micom str unit", rx("{name: a, off: 0, type: str, size: 2, unit: \" W\"}", ", min_length: 2}"), "a str field has only"},
		{"from_micom field twice", rx("{name: a, off: 0}, {name: a, off: 1}", ", min_length: 2}"), "a field name is used once"},
		{"message dir", head + "messages: [{name: m, dir: up, cmd: 1, fields: [" + f0 + "]}]\n", "dir is from_micom or to_micom"},
		{"from_micom message hdr dir", head + "messages: [{name: M, dir: from_micom, hdr: system_tx, cmd: 0x40, length: 1, fields: [" + f0 + "]}]\n", "system_tx is a to_micom header"},
		{"message twice", tx(f0, "}, {name: m, dir: to_micom, hdr: audio_tx, cmd: 0x41, length: 1, status: code, ref: r, fields: ["+f0+"]}"), "once"},
		{"message remove nothing", head + "messages: [{name: m, remove: true}]\n", "nothing inherited"},
		{"to_micom name", head + "messages: [{name: M m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 1, status: code, ref: r, fields: [" + f0 + "]}]\n", "a to_micom name is"},
		{"to_micom status", head + "messages: [{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 1, ref: r, fields: [" + f0 + "]}]\n", "status is required"},
		{"to_micom ref", head + "messages: [{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 1, status: code, fields: [" + f0 + "]}]\n", "ref is required"},
		{"to_micom length", head + "messages: [{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, status: code, ref: r, fields: [" + f0 + "]}]\n", "length is required"},
		{"to_micom fields", head + "messages: [{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 1, on_change: false, status: code, ref: r}]\n", "fields are required"},
		{"to_micom empty with fields", head + "messages: [{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 0, on_change: false, status: code, ref: r, fields: [" + f0 + "]}]\n", "length 0 has no fields"},
		{"to_micom empty on change", head + "messages: [{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 0, status: code, ref: r}]\n", "on_change: false"},
		{"to_micom open header", head + "messages: [{name: m, dir: to_micom, hdr: \"85 02 ?? 02\", cmd: 0x40, length: 1, status: code, ref: r, fields: [" + f0 + "]}]\n", "neither a header name"},
		{"to_micom from_micom header", head + "messages: [{name: m, dir: to_micom, hdr: system_rx, cmd: 0x40, length: 1, status: code, ref: r, fields: [" + f0 + "]}]\n", "not a to_micom header"},
		{"to_micom alive", head + "messages: [{name: m, dir: to_micom, hdr: system_tx, cmd: 0x0f, length: 1, status: code, ref: r, fields: [" + f0 + "]}]\n", "CPU-alive"},
		{"dangerous on from_micom", head + "messages: [{name: m, dir: from_micom, hdr: system_rx, cmd: 0x40, dangerous: x, status: code, ref: r, fields: [" + f0 + "]}]\n", "dangerous and requires are for to_micom"},
		{"to_micom guard", tx(f0, ", when: [{off: 0, eq: 1}]}"), "are for from_micom"},
		{"two messages, one frame", tx(f0, "}, {name: n, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 1, status: code, ref: r, fields: ["+f0+"]}"), "already sends"},
		{"chunked", tx(f0, ", transport: {kind: chunked, prefix: 0xf0}}"), "needs the captured TP function byte"},
		{"transport kind", tx(f0, ", transport: double}"), "transport is single or chunked"},
		{"min_interval", tx(f0, ", min_interval: -1s}"), "are positive"},
		{"persistent every", tx(f0, ", persistent: true, min_interval: 1s, every: 1s, timeout: 5s}"), "persistent: no every, owns or end"},
		{"persistent owns", prof + tx(f0, ", persistent: true, min_interval: 1s, owns: q, timeout: 5s}"), "persistent: no every, owns or end"},
		{"persistent end", tx(f0, ", persistent: true, min_interval: 1s, end: [{msg: m, set: {a: 0}}]}"), "persistent: no every, owns or end"},
		{"persistent on every input", tx(f0, ", persistent: true, min_interval: 1s, on_change: false}"), "persistent: on_change only"},
		{"persistent unspaced", tx(f0, ", persistent: true}"), "persistent: min_interval of at least 1s"},
		{"persistent too often", tx(f0, ", persistent: true, min_interval: 500ms}"), "persistent: min_interval of at least 1s"},
		{"persistent in an end", tx(f0, ", end: [{msg: n, set: {a: 0}}]}, {name: n, dir: to_micom, hdr: audio_tx, cmd: 0x41, length: 1, status: code, ref: r, fields: ["+f0+"], persistent: true, min_interval: 1s}"), "n is persistent: an end"},
		{"from_micom persistent", rx(f0, ", min_length: 2, persistent: true}"), "are for to_micom"},
		{"persistent and persistent_when", tx(f0+", "+fs, ", persistent: true, min_interval: 1s, persistent_when: {s: \"on\"}}"), "persistent or persistent_when, not both"},
		{"persistent_when empty", tx(f0+", "+fs, ", persistent_when: {}}"), "persistent_when names at least one field"},
		{"persistent_when every", tx(f0+", "+fs, ", persistent_when: {s: \"on\"}, every: 1s, timeout: 5s}"), "persistent_when: no every or owns"},
		{"persistent_when on every input", tx(f0+", "+fs, ", persistent_when: {s: \"on\"}, on_change: false}"), "persistent_when: on_change only"},
		{"persistent_when unknown field", tx(f0+", "+fs, ", persistent_when: {b: \"on\"}}"), "b: no such field"},
		{"persistent_when not an enum", tx(f0+", "+fs, ", persistent_when: {a: 1}}"), "a: an enum field"},
		{"persistent_when not a name", tx(f0+", "+fs, ", persistent_when: {s: maybe}}"), "s: maybe is not in enum setting_off_on"},
		{"persistent_when by default", tx(f0+", {name: s, off: 1, enum: setting_off_on, default: \"on\"}", ", persistent_when: {s: \"on\"}}"), "the defaults match"},
		{"persistent_when in an end", tx(f0+", "+fs, ", persistent_when: {s: \"on\"}, end: [{msg: m, set: {a: 0, s: \"on\"}}]}"), "its frame is persistent (persistent_when): an end"},
		{"send msg persistent_when", tx(f0+", "+fs, ", persistent_when: {s: \"on\"}}") + "send: [{name: s, msg: m, set: {a: 1, s: \"on\"}, status: code, ref: r}]\n", "this frame is persistent (persistent_when): a send entry"},
		{"from_micom persistent_when", rx(f0, ", min_length: 2, persistent_when: {a: 1}}"), "are for to_micom"},
		{"requires on from_micom", rx(f0, ", min_length: 2, requires: [{field: Navigation, in: [1]}]}"), "are for to_micom"},
		{"requires an unknown field", tx(f0, ", requires: [{field: Nope, in: [1]}]}"), `no from_micom field "Nope"`},
		{"requires a to_micom field", tx(f0, ", requires: [{field: a, in: [1]}]}"), `no from_micom field "a"`},
		{"requires a name not in the enum", tx(f0, ", requires: [{field: Vehicle, in: [ev9]}]}"), "ev9 is not a value of Vehicle"},
		{"requires a code of an enum", tx(f0, ", requires: [{field: Vehicle, in: [204]}]}"), "204 is not a value of Vehicle"},
		{"requires a name of a number", tx(f0, ", requires: [{field: Navigation, in: [on]}]}"), "on is not a value of Navigation"},
		{"requires nothing", tx(f0, ", requires: [{field: Navigation, in: []}]}"), "in lists the values"},
		{"requires a str", tx(f0, ", requires: [{field: Language, in: [en]}]}"), "a str field cannot be required"},
		{"requires, if an unknown field", tx(f0, ", requires: [{if: {b: 1}, field: Navigation, in: [1]}]}"), "if: b: no such field"},
		{"reflects on from_micom", rx("{name: a, off: 0, reflects: {msg: M, field: a}}", ", min_length: 2}"), "reflects is for to_micom"},
		{"reflects an unknown message", tx("{name: a, off: 0, reflects: {msg: Nope, field: a}}", "}"), `reflects "Nope": no from_micom message`},
		{"reflects an unknown field", tx("{name: a, off: 0, reflects: {msg: \"Variant code\", field: Nope}}", "}"), `has no field "Nope"`},
		{"role on to_micom", tx("{name: a, off: 0, role: index}", "}"), "role is for from_micom"},
		{"role unknown", rx("{name: a, off: 0, role: selector}", ", min_length: 2}"), `role is one of index, counter, summary, not "selector"`},
		{"of without index", rx("{name: a, off: 0, role: counter, of: b}, {name: b, off: 1}", ", min_length: 2}"), "of is for a field with role index"},
		{"of nothing", rx("{name: a, off: 0, of: b}, {name: b, off: 1}", ", min_length: 2}"), "of is for a field with role index"},
		{"of itself", rx("{name: a, off: 0, role: index, of: a}", ", min_length: 2}"), "an index is not of itself"},
		{"of an unknown field", rx("{name: a, off: 0, role: index, of: b}", ", min_length: 2}"), `of "b": no such field`},
		{"from on from_micom", rx("{name: a, off: 0, from: {clock: hour}}", ", min_length: 2}"), "from is for to_micom"},
		{"from neither", tx("{name: a, off: 0, from: {}}", "}"), "from is {clock: NAME} or {field: NAME}"},
		{"from both", tx("{name: a, off: 0, from: {clock: hour, field: Vehicle}}", "}"), "from is {clock: NAME} or {field: NAME}"},
		{"from an unknown clock", tx("{name: a, off: 0, from: {clock: fortnight}}", "}"), `"fortnight" is not one of`},
		{"from clock weekday, a number", tx("{name: a, off: 0, from: {clock: weekday}}", "}"), "an enum field whose table names sunday"},
		{"from clock hour, a bool", tx("{name: a, off: 0, type: bool, from: {clock: hour}}", "}"), "from clock hour: a number field"},
		{"from an unknown field", tx("{name: a, off: 0, from: {field: Nope}}", "}"), `from: no from_micom field "Nope"`},
		{"from a field of another kind", tx("{name: a, off: 0, from: {field: Vehicle}}", "}"), `from "Vehicle": its values are enum, this field takes int`},
		{"end sets a computed field", tx("{name: a, off: 0, from: {clock: hour}}", ", end: [{msg: m, set: {a: 1}}]}"), "a: computed from clock hour, not set"},
		{"end with nothing received", tx("{name: a, off: 0, enum: vehicle, from: {field: Vehicle}}", ", end: [{msg: m}]}"), `a: from "Vehicle": no value`},
		{"requires, if a bad value", tx("{name: a, off: 0, max: 3}", ", requires: [{if: {a: 9}, field: Navigation, in: [1]}]}"), "if: a: 9 is above the maximum 3"},
		{"requires fields that differ", head + "enums: {e: {x: 1}}\nmessages: [{name: A, dir: from_micom, hdr: system_rx, cmd: 0x41, length: 1, fields: [{name: X, off: 0}]}, " +
			"{name: B, dir: from_micom, hdr: system_rx, cmd: 0x42, length: 1, fields: [{name: X, off: 0, enum: e}]}, " +
			"{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 1, status: code, ref: r, fields: [" + f0 + "], requires: [{field: X, in: [1]}]}]\n", "differ in type or enum"},
		{"every without timeout", tx(f0, ", every: 1s}"), "need timeout"},
		{"owns without timeout", tx(f0, ", owns: q}"), "need timeout"},
		{"owns nothing", tx(f0, ", owns: q, timeout: 1s}"), "no routine profile entry"},
		{"owns another frame", prof + tx(f0, ", owns: q, timeout: 1s}"), "a different frame"},
		{"end message", tx(f0, ", end: [{msg: n}]}"), "not a to_micom message"},
		{"end field", tx(f0, ", end: [{msg: m, set: {b: 1}}]}"), "b: no such field"},
		{"end required", tx(f0, ", end: [{msg: m}]}"), "a: required"},
		{"end value", tx("{name: a, off: 0, max: 9, default: 0}", ", end: [{msg: m, set: {a: 10}}]}"), "above the maximum"},
		{"field type", tx("{name: a, off: 0, type: u64}", "}"), "type is u8"},
		{"field beyond", tx("{name: a, off: 1, type: u16}", "}"), "must lie within"},
		{"field overlap", tx("{name: a, off: 0, bits: \"7:4\"}, {name: b, off: 0, bits: \"5:0\"}", "}"), "overlaps"},
		{"field twice", tx(f0+", {name: a, off: 1}", "}"), "used once"},
		{"field name", tx("{name: Speed, off: 0}", "}"), "[a-z][a-z0-9_]*"},
		{"field name msg", tx("{name: msg, off: 0}", "}"), "not msg or end"},
		{"bits on u16", tx("{name: a, off: 0, type: u16, bits: \"3:0\"}", "}"), "bits are within one byte"},
		{"bits order", tx("{name: a, off: 0, bits: \"4:7\"}", "}"), "is not \"hi:lo\""},
		{"invalid too wide", tx("{name: a, off: 0, bits: \"3:0\", invalid: 0x1f}", "}"), "does not fit the field's 4 bits"},
		{"endian", tx("{name: a, off: 0, type: u16, endian: middle}", "}"), "endian is big or little"},
		{"no enum", tx("{name: a, off: 0, enum: nope}", "}"), "no enum"},
		{"enum code too big", "enums: {e: {x: 16}}\n" + tx("{name: a, off: 0, bits: \"3:0\", enum: e}", "}"), "does not fit the field"},
		{"enum code is invalid", "enums: {e: {x: 15}}\n" + tx("{name: a, off: 0, bits: \"3:0\", enum: e, invalid: 15}", "}"), "its invalid marker"},
		{"enum code twice", "enums: {e: {x: 1, y: 1}}\n" + tx(f0, "}"), "are both 1"},
		{"enum name", "enums: {e: {X: 1}}\n" + tx(f0, "}"), "name \"X\""},
		{"enum bool", "enums: {e: {x: 1}}\n" + tx("{name: a, off: 0, type: bool, enum: e}", "}"), "an enum is an integer field"},
		{"scale zero", tx("{name: a, off: 0, scale: 0}", "}"), "scale is a finite number"},
		{"scale on enum", "enums: {e: {x: 1}}\n" + tx("{name: a, off: 0, enum: e, scale: 2}", "}"), "are for numbers"},
		{"min above max", tx("{name: a, off: 0, min: 5, max: 4}", "}"), "min is above max"},
		{"ranges on from_micom", rx("{name: a, off: 0, ranges: [{when: {b: 1}, max: 2}]}", ", min_length: 1}"), "ranges are for to_micom"},
		{"ranges on an enum", "enums: {e: {x: 1}}\n" + tx("{name: a, off: 0, enum: e, ranges: [{when: {b: 1}, max: 2}]}, {name: b, off: 1}", "}"), "ranges are for number fields"},
		{"ranges when unknown field", tx("{name: a, off: 0, ranges: [{when: {c: 1}, max: 2}]}, {name: b, off: 1}", "}"), "c is not another field"},
		{"ranges when itself", tx("{name: a, off: 0, ranges: [{when: {a: 1}, max: 2}]}", "}"), "a is not another field"},
		{"ranges when bad enum name", "enums: {e: {x: 1}}\n" + tx("{name: a, off: 0, ranges: [{when: {b: y}, max: 2}]}, {name: b, off: 1, enum: e}", "}"), "not in enum e"},
		{"ranges when a computed field", tx("{name: a, off: 0, ranges: [{when: {b: 5}, max: 2}]}, {name: b, off: 1, from: {clock: hour}}", "}"), "when: b: computed from clock hour, not an input"},
		{"ranges without when", tx("{name: a, off: 0, ranges: [{max: 2}]}", "}"), "when is required"},
		{"ranges without bound", tx("{name: a, off: 0, ranges: [{when: {b: 1}}]}, {name: b, off: 1}", "}"), "min or max is required"},
		{"ranges min above max", tx("{name: a, off: 0, ranges: [{when: {b: 1}, min: 5, max: 4}]}, {name: b, off: 1}", "}"), "min is above max"},
		{"ranges on a received field, unknown", tx("{name: a, off: 0, ranges: [{field: Nope, in: [1], max: 2}]}", "}"), `no from_micom field "Nope"`},
		{"ranges on a received field without in", tx("{name: a, off: 0, ranges: [{field: Navigation, max: 2}]}", "}"), "field and in go together"},
		{"ranges on a received field, a name of a number", tx("{name: a, off: 0, ranges: [{field: Navigation, in: [on], max: 2}]}", "}"), "on is not a value of Navigation"},
		{"ranges on a received str", tx("{name: a, off: 0, ranges: [{field: Language, in: [en], max: 2}]}", "}"), "a str field cannot be a condition"},
		{"ranges on a received field that is scaled", head + "messages: [{name: S, dir: from_micom, hdr: system_rx, cmd: 0x43, length: 1, fields: [{name: Sc, off: 0, scale: 0.1}]}, " +
			"{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 1, status: code, ref: r, fields: [{name: a, off: 0, ranges: [{field: Sc, in: [3], max: 2}]}]}]\n", "Sc is scaled"},
		{"ranges on a received field scaled only in another message", head + "messages: [{name: S, dir: from_micom, hdr: system_rx, cmd: 0x43, length: 1, fields: [{name: Sc, off: 0}]}, " +
			"{name: T, dir: from_micom, hdr: system_rx, cmd: 0x44, length: 1, fields: [{name: Sc, off: 0, scale: 0.1}]}, " +
			"{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 1, status: code, ref: r, fields: [{name: a, off: 0, ranges: [{field: Sc, in: [3], max: 2}]}]}]\n", "Sc is scaled"},
		{"remap a number", tx("{name: a, off: 0, remap: [{field: Navigation, in: [1], to: {x: y}}]}", "}"), "remap is for enum fields"},
		{"remap on from_micom", "enums: {e: {x: 1, y: 2}}\n" + rx("{name: a, off: 0, enum: e, remap: [{field: Navigation, in: [1], to: {x: y}}]}", ", min_length: 1}"), "remap is for to_micom"},
		{"remap to a name not in the enum", "enums: {e: {x: 1, y: 2}}\n" + tx("{name: a, off: 0, enum: e, remap: [{field: Navigation, in: [1], to: {x: z}}]}", "}"), `"z" is not in enum e`},
		{"remap without in", "enums: {e: {x: 1, y: 2}}\n" + tx("{name: a, off: 0, enum: e, remap: [{field: Navigation, to: {x: y}}]}", "}"), "field, in and to are required"},
		{"remap an unknown field", "enums: {e: {x: 1, y: 2}}\n" + tx("{name: a, off: 0, enum: e, remap: [{field: Nope, in: [1], to: {x: y}}]}", "}"), `no from_micom field "Nope"`},
		{"default range", tx("{name: a, off: 0, max: 9, default: 12}", "}"), "default: a: 12 is above the maximum 9"},
		{"default marker", tx("{name: a, off: 0, invalid: 0xff, default: 255}", "}"), "encodes to the invalid marker"},
		{"default fraction", tx("{name: a, off: 0, default: 1.5}", "}"), "is not an integer"},
		{"no placement", tx("{name: a}", "}"), "placed by off, or by start_bit"},
		{"bit_length", tx("{name: a, start_bit: 0, bit_length: 33}", "}"), "bit_length is 1 to 32"},
		{"start_bit and off", tx("{name: a, off: 0, start_bit: 0, bit_length: 4}", "}"), "without off or bits"},
		{"start_bit type", tx("{name: a, start_bit: 0, bit_length: 4, type: u8}", "}"), "type is bool or absent"},
		{"signed byte field", tx("{name: a, off: 0, signed: true}", "}"), "are for start_bit fields"},
		{"intel beyond", tx("{name: a, start_bit: 15, bit_length: 2, endian: little}", "}"), "must lie within"},
		{"motorola beyond", tx("{name: a, start_bit: 7, bit_length: 17}", "}"), "must lie within"},
		{"bit overlap", tx("{name: a, off: 0, bits: \"7:4\"}, {name: b, start_bit: 4, bit_length: 2}", "}"), "overlaps another field at byte 0 bit 4"},
		{"str size", tx("{name: a, off: 0, type: str}", "}"), "needs a size"},
		{"str start_bit", tx("{name: a, start_bit: 0, type: str, size: 1}", "}"), "placed by off"},
		{"str bits", tx("{name: a, off: 0, type: str, size: 2, bits: \"3:0\"}", "}"), "a str field has only"},
		{"str encoding", tx("{name: a, off: 0, type: str, size: 2, encoding: latin1}", "}"), "encoding is ASCII, UTF-16LE or hex"},
		{"utf16 size", tx("{name: a, off: 0, type: str, size: 1, encoding: UTF-16LE}", "}"), "size is even"},
		{"size on a number", tx("{name: a, off: 0, size: 2}", "}"), "are for str"},
		{"from_micom u32", rx("{name: a, off: 0, type: u32}", ", min_length: 4}"), "must fit 32 bits"},
		{"from_micom negated i32", rx("{name: a, off: 0, type: i32, scale: -1}", ", min_length: 4}"), "must fit 32 bits"},
		{"from_micom scaled past 32 bits", rx("{name: a, off: 0, type: i32, scale: 2}", ", min_length: 4}"), "must fit 32 bits"},
		{"from_micom default", rx("{name: a, off: 0, default: 1}", ", min_length: 2}"), "are for to_micom"},
		{"from_micom every", rx(f0, ", min_length: 2, every: 1s}"), "are for to_micom"},
		{"from_micom both lengths", rx(f0, ", min_length: 2, length: 2}"), "not both"},
		{"from_micom len guard", rx(f0, ", min_length: 2, when: [{len: 2}]}"), "a guard is {off"},
		{"from_micom guard beyond", rx(f0, ", min_length: 2, when: [{off: 2, eq: 1}]}"), "beyond the 2 bytes"},
		{"from_micom beyond", rx("{name: a, off: 0, type: u16}", ", min_length: 1}"), "must lie within"},
		{"from_micom fields", head + "messages: [{name: M, dir: from_micom, hdr: system_rx, cmd: 0x40}]\n", "fields are required"},
		{"identify pattern", head + "identify: {request: {name: r, pattern: \"ff 8a 01 01 01 17 00 02 [00-01] ..\", status: inferred, ref: r}}\n", "not a pattern"},
		{"reply identity key", head + "identify: {reply: {name: V, hdr: system_rx, cmd: 0x17, status: code, identity: {vin: Vehicle}}}\n", "\"vin\" is not an identity key"},
		{"reply identity field", head + "identify: {reply: {name: V, hdr: system_rx, cmd: 0x17, status: code, identity: {vehicle_info: Colour}}}\n", "no from_micom field \"Colour\""},
	} {
		_, err := loadVariantData([]byte(tc.yaml), "test")
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %v, want %q", tc.name, err, tc.want)
		}
	}
}

// A send entry built with msg: + set: inherits the message's status and
// dangerous reason, never weaker than its own: its own status or dangerous
// reason is kept only when it is at least as strict.
func TestSendMsgInheritsMessageGates(t *testing.T) {
	const head = "schema: 1\nname: t\nextends: hkmc-gen5w\n"
	for _, tc := range []struct {
		name                        string
		msgStatus, msgDangerous     string
		entryStatus, entryDangerous string
		wantStatus, wantDangerous   string
	}{
		{"a weaker entry status inherits the message's", "code", "", "captured", "", "code", ""},
		{"a stricter entry status is kept", "captured", "", "code", "", "code", ""},
		{"an equal entry status is kept", "code", "", "code", "", "code", ""},
		{"the message's dangerous reason is inherited", "captured", "writes an EEPROM", "captured", "", "captured", "writes an EEPROM"},
		{"the entry's own dangerous reason is kept, the message not dangerous", "captured", "", "captured", "careful", "captured", "careful"},
		{"both dangerous: the entry's own reason is kept", "captured", "message reason", "captured", "entry reason", "captured", "entry reason"},
	} {
		dangerLine, entryDangerLine := "", ""
		if tc.msgDangerous != "" {
			dangerLine = fmt.Sprintf(", dangerous: %q", tc.msgDangerous)
		}
		if tc.entryDangerous != "" {
			entryDangerLine = fmt.Sprintf(", dangerous: %q", tc.entryDangerous)
		}
		yaml := fmt.Sprintf(head+"messages: [{name: m, dir: to_micom, hdr: audio_tx, cmd: 0x40, length: 1, status: %s, ref: r%s, fields: [{name: a, off: 0}]}]\n"+
			"send: [{name: s, msg: m, set: {a: 1}, status: %s%s, ref: r}]\n",
			tc.msgStatus, dangerLine, tc.entryStatus, entryDangerLine)
		v, err := loadVariantData([]byte(yaml), "test")
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		i := slices.IndexFunc(v.sends, func(s sendSpec) bool { return s.name == "s" })
		if i < 0 {
			t.Fatalf("%s: no send entry s", tc.name)
		}
		if got := v.sends[i]; got.status != tc.wantStatus || got.dangerous != tc.wantDangerous {
			t.Errorf("%s: status=%q dangerous=%q, want status=%q dangerous=%q", tc.name, got.status, got.dangerous, tc.wantStatus, tc.wantDangerous)
		}
	}
}

// The identity is read from the kernel command line, or from the micom's
// variant record (0x8117), whose leading codes are the same.
func TestParseIdentity(t *testing.T) {
	// From the stock /proc/cmdline of the EV6 unit (2026-11-07).
	stock := "console=null androidboot.mode=emmc daudio_hw_ver=526087 daudio_info_id=0 vehicle_info=0xcc country_info=0x01 cabin_camera_type=0 vmalloc=480M"
	v := ev6(t)
	for _, tc := range []struct {
		name, cmdline string
		record        string // a variant record's payload in hex, read in place of cmdline
		want          Identity
		country       string // Country's; "" when it has none
	}{
		{"stock EV6", stock, "", Identity{"vehicle_info": 0xcc, "country_info": 1, "daudio_hw_ver": 526087, "cabin_camera_type": 0}, "US"},
		// From an Ioniq 5's /proc/cmdline in Canada (2026-12-09).
		{"Ioniq 5 Canada", "vehicle_info=0xbd country_info=0x06", "", Identity{"vehicle_info": 0xbd, "country_info": 6}, "CA"},
		{"read failed", "vehicle_info=0xff country_info=0xff", "", Identity{}, ""},
		{"not a number", "vehicle_info=zz country_info=1", "", Identity{"country_info": 1}, "US"},
		{"none", "console=ttyAMA0 root=/dev/sda1", "", Identity{}, ""},
		{"empty", "", "", Identity{}, ""},
		{"record, EV6 US", "", "cc 01 a0 00 00 00 00 65 6e 00 00 00 00", Identity{"vehicle_info": 0xcc, "country_info": 1}, "US"},
		{"record, Ioniq 5 Korea", "", "bd 00 00 00 00 00 00 6b 6f 00 00 00 00", Identity{"vehicle_info": 0xbd, "country_info": 0}, ""},
		{"record unread", "", "ff ff 00 00 00 00 00 65 6e 00 00 00 00", Identity{}, ""},
	} {
		got := ParseIdentity(tc.cmdline)
		if tc.record != "" {
			var ok bool
			got, ok = v.ReplyIdentity(Frame{Hdr: hdrAliveReq, Cmd: 0x17, Payload: unhex(t, tc.record)})
			if !ok {
				t.Errorf("%s: not read as the variant record", tc.name)
			}
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
		if iso, ok := got.Country(); iso != tc.country || ok != (tc.country != "") {
			t.Errorf("%s: country %q %v, want %q", tc.name, iso, ok, tc.country)
		}
	}
	if _, ok := v.ReplyIdentity(Frame{Hdr: hdrAliveReq, Cmd: cmdAlive, Payload: []byte{0}}); ok {
		t.Error("the CPU-alive request read as the variant record")
	}
}

// The record is matched like the command line, and a mismatch asks for a
// restart: the variant is never switched live.
func TestRecordVerdict(t *testing.T) {
	ev6ID := Identity{"vehicle_info": 0xcc, "country_info": 1}
	for _, tc := range []struct {
		name, running string
		id            Identity
		matched, msg  string
	}{
		{"as running", DefaultVariantName, ev6ID, DefaultVariantName, "variant kia-ev6-gen5w, as running"},
		{"another running", "hkmc-gen5w", ev6ID, DefaultVariantName, "running hkmc-gen5w: restart with -variant kia-ev6-gen5w"},
		{"unknown car", DefaultVariantName, Identity{"vehicle_info": 0x12}, "", "vehicle_info=0x12, which no variant matches; running kia-ev6-gen5w"},
		{"nothing read", DefaultVariantName, Identity{}, "", "(no identity keys), which no variant matches"},
	} {
		matched, msg := recordVerdict(tc.running, tc.id)
		if matched != tc.matched || !strings.Contains(msg, tc.msg) {
			t.Errorf("%s: %q %q, want %q and %q", tc.name, matched, msg, tc.matched, tc.msg)
		}
	}
}

// A child replaces its parent's entries by name, removes them with remove:
// true, adds its own, and keeps its own match.
func TestMergeVariant(t *testing.T) {
	parent := rawVariant{Name: "p", Title: "P", Match: &rawMatch{Ref: "p"},
		Headers: map[string]rawHeader{"a": {Hdr: "01 02 03 04"}, "b": {Hdr: "05 06 07 08"}},
		Send:    []rawSend{{Name: "x", Frame: "1"}, {Name: "y", Frame: "2"}, {Name: "z", Frame: "3"}},
	}
	child := rawVariant{Name: "c", Extends: "p",
		Headers: map[string]rawHeader{"b": {Hdr: "0a 0b 0c 0d"}},
		Send:    []rawSend{{Name: "y", Remove: true}, {Name: "x", Frame: "1b"}, {Name: "w", Frame: "4"}},
	}
	got := mergeVariant(parent, child)
	if got.Name != "c" || got.Title != "P" || got.Match != nil {
		t.Errorf("scalars: %+v", got)
	}
	if got.Headers["a"].Hdr != "01 02 03 04" || got.Headers["b"].Hdr != "0a 0b 0c 0d" {
		t.Errorf("headers: %v", got.Headers)
	}
	var sends []string
	for _, s := range got.Send {
		sends = append(sends, s.Name+"="+s.Frame)
	}
	if want := []string{"x=1b", "z=3", "w=4"}; !reflect.DeepEqual(sends, want) {
		t.Errorf("sends %v, want %v", sends, want)
	}
}

// A field's kind, width and enum names, as an editor shows it.
func TestFieldInfo(t *testing.T) {
	v, err := LoadVariant("kia-ev6-gen5w")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		msg, field, kind string
		bits             int
		name             string // one of an enum's names
		ok               bool
	}{
		{"Variant code", "RHD", "bool", 1, "", true},
		{"Variant code", "Country", "enum", 8, "canada", true},
		{"Variant code", "Radio region", "enum", 3, "", true},
		{"Variant code", "Language", "str", 2, "", true},
		{"Variant code", "CPU variant 9", "int", 8, "", true},
		{"Variant code", "Nope", "", 0, "", false},
		{"Nope", "RHD", "", 0, "", false},
	} {
		info, ok := v.FieldInfo(tc.msg, tc.field)
		if ok != tc.ok || info.Kind != tc.kind || info.Bits != tc.bits ||
			tc.name != "" && !slices.Contains(info.Names, tc.name) || len(info.Names) != len(info.Codes) {
			t.Errorf("%s.%s: %+v %v, want %s of %d bits with %q", tc.msg, tc.field, info, ok, tc.kind, tc.bits, tc.name)
		}
	}
}

// A field's role as the variant gives it, and none for a plain value or a
// field it does not have.
func TestFieldRole(t *testing.T) {
	v, err := LoadVariant("kia-ev6-gen5w")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ msg, field, role, of string }{
		{"USM_Driver_Assi_SET_Safety_M_RESP", "Item", "index", ""},
		{"USM_Driver_Assi_SET_Safety_M_RESP", "LANESAFETY", "", ""},
		{"USM_Driver_Assi_SET_Safety_M_RESP", "Nope", "", ""},
		{"Nope", "Item", "", ""},
	} {
		if role, of := v.FieldRole(tc.msg, tc.field); role != tc.role || of != tc.of {
			t.Errorf("%s.%s: role %q of %q, want %q of %q", tc.msg, tc.field, role, of, tc.role, tc.of)
		}
	}
}
