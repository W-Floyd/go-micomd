package main

import (
	"encoding/json"
	"fmt"
	"sync"

	micom "github.com/W-Floyd/go-micomd"
)

// The car's units of speed and distance and of temperature, which its cluster
// and climate show. micom-livi posts them as carSpeedUnit ("kmh", "mph") and
// carTemperatureUnit ("celsius", "fahrenheit"), LIVI's names, from the car's
// reply to a change of one (the Units (USM) deltas), which it also sends for a
// change made elsewhere. Not from the full report that answers the units
// request (Units (USM), byte 0 fa): its codes on this car are unproven. With
// -usm-unit-writes, LIVI's change (carUnitsRequest at GET /navigation) goes to
// the car as stock's settings send it, one usm-unit-set per unit, confirmed by
// that reply (writes.go). LIVI hears how it went as carUnitsWrite.

const (
	mDistanceDelta    = "Units (USM) distance delta"
	mTemperatureDelta = "Units (USM) temperature delta"
	fDistanceUnit     = "Distance unit code"
	fTemperatureUnit  = "Temperature unit code"
)

// unitChoice is one of LIVI's values: what usm-unit-set sends for it, and the
// code the car's reply then carries.
type unitChoice struct {
	value, code uint64
}

var (
	speedUnits       = map[string]unitChoice{"mph": {1, 1}, "kmh": {2, 2}}
	temperatureUnits = map[string]unitChoice{"celsius": {1, 0}, "fahrenheit": {2, 1}}
)

// units is what the car last replied of its units, as raw codes by read field.
type units struct {
	v   *micom.Variant
	mu  sync.Mutex
	raw map[string]uint64
}

func newUnits(v *micom.Variant) *units { return &units{v: v, raw: map[string]uint64{}} }

// take keeps what a units reply in f carries; true when there was one.
func (u *units) take(f micom.Frame) bool {
	got := false
	for msg, fs := range u.v.ReceivedFields(f) {
		var name string
		switch msg {
		case mDistanceDelta:
			name = fDistanceUnit
		case mTemperatureDelta:
			name = fTemperatureUnit
		default:
			continue
		}
		if r, ok := fs[name]; ok && r.Valid {
			u.mu.Lock()
			u.raw[name] = r.Raw
			u.mu.Unlock()
			got = true
		}
	}
	return got
}

func (u *units) get(name string) (uint64, bool) {
	u.mu.Lock()
	defer u.mu.Unlock()
	x, ok := u.raw[name]
	return x, ok
}

// named is LIVI's name for the car's code of name, nil until the car replies
// with a known one.
func (u *units) named(name string, choices map[string]unitChoice) any {
	x, ok := u.get(name)
	if !ok {
		return nil
	}
	for n, c := range choices {
		if c.code == x {
			return n
		}
	}
	return nil
}

func (u *units) telemetry() map[string]any {
	return map[string]any{
		"carSpeedUnit":       u.named(fDistanceUnit, speedUnits),
		"carTemperatureUnit": u.named(fTemperatureUnit, temperatureUnits),
	}
}

// unitsEdit is LIVI's change: each unit it names.
type unitsEdit struct {
	Speed       *string `json:"speedUnit,omitempty"`
	Temperature *string `json:"temperatureUnit,omitempty"`
}

// planRequest is a usm-unit-set per unit LIVI's change names, speed first;
// none for one the car has replied it already holds.
func (u *units) planRequest(set json.RawMessage) ([]carWrite, error) {
	var e unitsEdit
	if err := strictJSON(set, &e); err != nil {
		return nil, err
	}
	if e.Speed == nil && e.Temperature == nil {
		return nil, fmt.Errorf("the edit names no unit")
	}
	var out []carWrite
	for _, x := range []struct {
		want    *string
		item    string
		field   string
		choices map[string]unitChoice
	}{
		{e.Speed, "distance_speed_unit", fDistanceUnit, speedUnits},
		{e.Temperature, "temperature_unit", fTemperatureUnit, temperatureUnits},
	} {
		if x.want == nil {
			continue
		}
		c, ok := x.choices[*x.want]
		if !ok {
			return nil, fmt.Errorf("%s: %q is not a unit the car has", x.item, *x.want)
		}
		if have, ok := u.get(x.field); ok && have == c.code {
			continue
		}
		field, code := x.field, c.code
		out = append(out, carWrite{"usm-unit-set",
			fmt.Sprintf(`{"msg":"usm-unit-set","item":%q,"value":%d}`, x.item, c.value),
			map[string]uint64{field: code},
			func() []string {
				if have, ok := u.get(field); ok && have == code {
					return nil
				}
				return []string{field}
			}})
	}
	return out, nil
}
