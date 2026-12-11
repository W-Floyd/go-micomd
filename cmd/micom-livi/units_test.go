package main

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	micom "github.com/W-Floyd/go-micomd"
)

var usmHdr = [4]byte{0x11, 0x92, 0x01, 0x91}

// unitsFrame is a Units (USM) frame (usm_rx, cmd 0x11) from its hex payload.
func unitsFrame(t *testing.T, p string) micom.Frame {
	t.Helper()
	b, err := hex.DecodeString(p)
	if err != nil {
		t.Fatal(err)
	}
	return micom.Frame{Hdr: usmHdr, Cmd: 0x11, Payload: b}
}

// The car's reply to a units change, as micom-tap saw on the car: the distance
// code in byte 1 after a 01, the temperature code in byte 2 after a 02.
func unitsReply(field string, code uint64) string {
	if field == fDistanceUnit {
		return hex.EncodeToString([]byte{1, byte(code), 0, 0, 0, 0, 0, 0})
	}
	return hex.EncodeToString([]byte{2, 0, byte(code), 0, 0, 0, 0, 0})
}

// LIVI's units change goes to the car one usm-unit-set per unit, speed first,
// and counts once the car replies with it; the car's replies, and only they
// (not the full report, unproven), reach LIVI as its units.
func TestUnitsEdits(t *testing.T) {
	v, err := micom.DefaultVariant()
	if err != nil {
		t.Fatal(err)
	}
	kmh, celsius, fahrenheit := unitsReply(fDistanceUnit, 2), unitsReply(fTemperatureUnit, 0), unitsReply(fTemperatureUnit, 1)
	set := func(item string, value int) string {
		return fmt.Sprintf(`{"msg":"usm-unit-set","item":%q,"value":%d}`, item, value)
	}
	for _, tc := range []struct {
		name   string
		held   []string
		writes bool
		set    string
		car    bool
		lines  []string
		states []string // carUnitsWrite's state: why
		// telemetry is what LIVI then hears of the car's units.
		telemetry map[string]any
	}{
		{"miles", nil, true, `{"speedUnit":"mph"}`, true,
			[]string{set("distance_speed_unit", 1)}, []string{"sending", "confirmed"},
			map[string]any{"carSpeedUnit": "mph", "carTemperatureUnit": nil}},
		{"kilometres", nil, true, `{"speedUnit":"kmh"}`, true,
			[]string{set("distance_speed_unit", 2)}, []string{"sending", "confirmed"},
			map[string]any{"carSpeedUnit": "kmh", "carTemperatureUnit": nil}},
		{"Celsius: value 1, the reply's code 0", nil, true, `{"temperatureUnit":"celsius"}`, true,
			[]string{set("temperature_unit", 1)}, []string{"sending", "confirmed"},
			map[string]any{"carSpeedUnit": nil, "carTemperatureUnit": "celsius"}},
		{"Fahrenheit: value 2, the reply's code 1", nil, true, `{"temperatureUnit":"fahrenheit"}`, true,
			[]string{set("temperature_unit", 2)}, []string{"sending", "confirmed"},
			map[string]any{"carSpeedUnit": nil, "carTemperatureUnit": "fahrenheit"}},
		{"both: speed first", nil, true, `{"temperatureUnit":"fahrenheit","speedUnit":"mph"}`, true,
			[]string{set("distance_speed_unit", 1), set("temperature_unit", 2)}, []string{"sending", "confirmed"},
			map[string]any{"carSpeedUnit": "mph", "carTemperatureUnit": "fahrenheit"}},
		{"what the car replied it holds: nothing sent", []string{kmh, fahrenheit}, true, `{"speedUnit":"kmh","temperatureUnit":"fahrenheit"}`, true,
			nil, []string{"confirmed"},
			map[string]any{"carSpeedUnit": "kmh", "carTemperatureUnit": "fahrenheit"}},
		{"one held: only the change", []string{celsius}, true, `{"speedUnit":"mph","temperatureUnit":"celsius"}`, true,
			[]string{set("distance_speed_unit", 1)}, []string{"sending", "confirmed"},
			map[string]any{"carSpeedUnit": "mph", "carTemperatureUnit": "celsius"}},
		{"the full report is not taken", []string{"fa0100000003fafa"}, true, `{"speedUnit":"mph"}`, true,
			[]string{set("distance_speed_unit", 1)}, []string{"sending", "confirmed"},
			map[string]any{"carSpeedUnit": "mph", "carTemperatureUnit": nil}},
		{"the car does not reply", nil, true, `{"speedUnit":"mph"}`, false,
			[]string{set("distance_speed_unit", 1)}, []string{"sending", "failed: the car did not report it back within 10s (Distance unit code)"},
			map[string]any{"carSpeedUnit": nil, "carTemperatureUnit": nil}},
		{"writes off", nil, false, `{"speedUnit":"mph"}`, true,
			nil, []string{"failed: writes are off: micom-livi runs without -usm-unit-writes"},
			map[string]any{"carSpeedUnit": nil, "carTemperatureUnit": nil}},
		{"a unit the car has not", nil, true, `{"speedUnit":"knots"}`, true,
			nil, []string{`failed: distance_speed_unit: "knots" is not a unit the car has`},
			map[string]any{"carSpeedUnit": nil, "carTemperatureUnit": nil}},
		{"nothing", nil, true, `{}`, true,
			nil, []string{"failed: the edit names no unit"},
			map[string]any{"carSpeedUnit": nil, "carTemperatureUnit": nil}},
		{"the efficiency unit is not LIVI's", nil, true, `{"efficiencyUnit":"kmkwh"}`, true,
			nil, []string{`failed: the edit: json: unknown field "efficiencyUnit"`},
			map[string]any{"carSpeedUnit": nil, "carTemperatureUnit": nil}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := newUnits(v)
			for _, p := range tc.held {
				u.take(unitsFrame(t, p))
			}
			clock := time.Unix(1_800_000_000, 0)
			var lines, states []string
			r := &writeRunner{what: "units", flag: "-usm-unit-writes", key: "carUnitsWrite", plan: u.planRequest,
				pick:   func(n *navigation) *writeRequest { return n.CarUnitsRequest },
				writes: tc.writes, confirm: 10 * time.Second, parked: func() (bool, string) { return true, "" },
				logf: t.Logf, now: func() time.Time { return clock }}
			r.post = func(k string, v any) {
				if k != "carUnitsWrite" {
					t.Errorf("posted %s", k)
				}
				w := v.(writeReport)
				states = append(states, strings.TrimSuffix(w.State+": "+w.Why, ": "))
			}
			r.send = func(line string) error {
				lines = append(lines, line)
				if tc.car {
					for name, x := range r.pending[0].want {
						u.take(unitsFrame(t, unitsReply(name, x)))
					}
				}
				return nil
			}
			r.observe(&navigation{CarUnitsRequest: &writeRequest{ID: 1, At: clock.Unix(), Set: json.RawMessage(tc.set)}})
			for range 4 {
				r.step()
				clock = clock.Add(5 * time.Second)
			}
			if !reflect.DeepEqual(lines, tc.lines) {
				t.Errorf("sent %q, want %q", lines, tc.lines)
			}
			if !reflect.DeepEqual(states, tc.states) {
				t.Errorf("reported %q, want %q", states, tc.states)
			}
			if got := u.telemetry(); !reflect.DeepEqual(got, tc.telemetry) {
				t.Errorf("telemetry %v, want %v", got, tc.telemetry)
			}
		})
	}
}
