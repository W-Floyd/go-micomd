package main

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"math"
	"net"
	"slices"
	"sync"
	"time"
)

// preconditionPrefs are LIVI's battery preconditioning settings: mode
// "auto" or "off", the user's request to precondition now, and the power a
// route's charger must be above (nil: -precondition-min-kw).
type preconditionPrefs struct {
	Mode        string   `json:"mode"`
	Manual      bool     `json:"manual"`
	ManualUntil *int64   `json:"manualUntil"`
	MinKw       *float64 `json:"minKw"`
}

// chargingStop is LIVI's next stop of the route when it is a charger, as
// Android Auto's guidance gives it: power in W, distances in m, times in s,
// energies in Wh.
type chargingStop struct {
	PowerW      int64  `json:"powerW"`
	DistanceM   *int64 `json:"distanceM"`
	TimeS       *int64 `json:"timeS"`
	ChargeS     *int64 `json:"chargeS"`
	DepartureWh *int64 `json:"departureWh"`
	ArrivalWh   *int64 `json:"arrivalWh"`
}

// precondRules are when the car is asked to warm its battery for the next
// charging stop. Android Auto says nothing of DC or AC: a charger's power
// is the only tell.
type precondRules struct {
	minPowerW float64       // DC: chargers above this
	maxTime   time.Duration // start this close to the stop, not before
	minDistM  float64       // closer than this is arrived
	minSoC    float64       // %, the car's displayed charge, now
	// minArrival is the % of capacityWh the forecast must leave on
	// arrival; the BMS would spend it warming.
	minArrival float64
	capacityWh float64 // 0: no arrival check
	maxStarts  int     // per route, so a stop that flaps cannot cycle the heater
}

// precond decides, step by step, whether conditioning should run; it sends
// nothing itself.
type precond struct {
	rules   precondRules
	running bool
	starts  int
	sentAt  time.Time
	why     string // the last reason it is not running, for the log
	manual  bool   // LIVI's request, at the last step
	byMode  bool   // running started with the car's mode, not the route
}

type precondOp int

const (
	opNone    precondOp = iota
	opStart             // the route, then the station event
	opRefresh           // the route again, every precondRefresh
	opStop              // the cancel
	// LIVI's request: sent as opStart, opRefresh and opStop are; the ops
	// differ in what ends the run. Every start also turns the car's battery
	// conditioning mode on (its EV settings toggle) unless it reports it on:
	// the mode alone only allows conditioning (on an EV6, READY at 7 °C, the
	// car took it and did not condition in 4.5 min, and started 68 s after
	// the route and the station event).
	opModeOn
	opModeOff
)

// precondRefresh is how often the route goes again while running, as
// stock's navigation and Launchpad send it.
const precondRefresh = 5 * time.Second

// want is whether conditioning should run for n with the car at soc (nil
// while unknown), and why not.
func (p *precond) want(n *navigation, soc *float64) (bool, string) {
	r := p.rules
	switch {
	case n == nil:
		return false, "LIVI unreadable"
	case n.Precondition != nil && n.Precondition.Mode == "off":
		return false, "off in LIVI's settings"
	case n.Precondition != nil && n.Precondition.Manual:
		// Asked for in LIVI: no route needed, the charge floor still holds.
		if soc == nil {
			return false, "state of charge unknown"
		}
		if *soc < r.minSoC {
			return false, fmt.Sprintf("state of charge %g %% is below %g %%", *soc, r.minSoC)
		}
		return true, ""
	case n.Active == nil || !*n.Active:
		return false, "no route"
	case n.ChargingStop == nil:
		return false, "the next stop is not a charger"
	}
	cs := n.ChargingStop
	minPowerW := r.minPowerW
	if n.Precondition != nil && n.Precondition.MinKw != nil && *n.Precondition.MinKw > 0 {
		minPowerW = *n.Precondition.MinKw * 1000
	}
	switch {
	case float64(cs.PowerW) <= minPowerW:
		return false, fmt.Sprintf("the charger is %d kW, not above %g", cs.PowerW/1000, minPowerW/1000)
	case cs.TimeS == nil || cs.DistanceM == nil:
		return false, "no time or distance to the charger"
	case time.Duration(*cs.TimeS)*time.Second > r.maxTime:
		return false, fmt.Sprintf("the charger is %d min away", *cs.TimeS/60)
	case float64(*cs.DistanceM) <= r.minDistM:
		return false, "at the charger"
	case soc == nil:
		return false, "state of charge unknown"
	case *soc < r.minSoC:
		return false, fmt.Sprintf("state of charge %g %% is below %g %%", *soc, r.minSoC)
	case r.capacityWh > 0 && cs.ArrivalWh != nil && float64(*cs.ArrivalWh) < r.minArrival/100*r.capacityWh:
		return false, fmt.Sprintf("%d Wh forecast on arrival", *cs.ArrivalWh)
	}
	return true, ""
}

// step is what to send now.
func (p *precond) step(n *navigation, soc *float64, now time.Time) precondOp {
	if n != nil && (n.Active == nil || !*n.Active) {
		p.starts = 0 // a new route starts afresh
	}
	ok, why := p.want(n, soc)
	p.why = why
	manual := n != nil && n.Precondition != nil && n.Precondition.Manual
	if p.manual && !manual && n != nil && !ok {
		p.why = "the request in LIVI ended"
	}
	p.manual = manual
	switch {
	case p.running && p.byMode && (!ok || !manual):
		// A route that wants it starts its own run at the next step.
		p.running, p.byMode = false, false
		return opModeOff
	case p.running && !ok:
		p.running = false
		return opStop
	case p.running && now.Sub(p.sentAt) >= precondRefresh:
		p.sentAt = now
		return opRefresh
	case !p.running && ok && manual:
		// Asked for: the per-route cap is against flapping, not the user.
		p.running, p.byMode, p.sentAt = true, true, now
		return opModeOn
	case !p.running && ok && p.starts < p.rules.maxStarts:
		p.running, p.sentAt = true, now
		p.starts++
		return opStart
	case !p.running && ok:
		p.why = fmt.Sprintf("%d starts on this route already", p.starts)
	}
	return opNone
}

// state is what LIVI shows after a step for n: "running", "off" in LIVI's
// settings, or "armed" (waiting for a fast charger on the route, or a
// request). p.why says why it is not running.
func (p *precond) state(n *navigation) string {
	switch {
	case p.running:
		return "running"
	case n != nil && n.Precondition != nil && n.Precondition.Mode == "off":
		return "off"
	}
	return "armed"
}

// routeFor is the route to tell the car for n: the next charger's, or with
// none (asked for in LIVI) Launchpad's 9 km and 18 min, which the BMS takes.
func routeFor(n *navigation) []string {
	if cs := n.ChargingStop; cs != nil && cs.DistanceM != nil && cs.TimeS != nil {
		return routeInputs(cs)
	}
	return []string{`{"msg":"batt-cond-route-distance","km":9}`, `{"msg":"batt-cond-remain-time","minutes":18}`}
}

// routeInputs are micomd's batt-cond route lines for the stop: stock's
// fields cap at 2046 km and 1022 min, 2047 and 1023 meaning none.
func routeInputs(cs *chargingStop) []string {
	km := min(math.Round(float64(*cs.DistanceM)/1000), 2046)
	minutes := min(math.Ceil(float64(*cs.TimeS)/60), 1022)
	return []string{
		fmt.Sprintf(`{"msg":"batt-cond-route-distance","km":%d}`, int(km)),
		fmt.Sprintf(`{"msg":"batt-cond-remain-time","minutes":%d}`, int(minutes)),
	}
}

const (
	stationStart   = `{"msg":"batt-cond-ev-station","flag":2,"type":3}`
	stationStop    = `{"msg":"batt-cond-ev-station","flag":0,"type":0}`
	stationInvalid = `{"msg":"batt-cond-ev-station","flag":7,"type":7}`
	// Stock's HEVService sends station 07 07 this long after every station
	// event: the event is a pulse.
	stationPulse = 120 * time.Millisecond
)

// micomd's batt-cond-mode sends stock's 00 ("to default") itself, 120 ms
// after each.
const (
	modeOn  = `{"msg":"batt-cond-mode","mode":"on"}`
	modeOff = `{"msg":"batt-cond-mode","mode":"off"}`
)

var routeNone = []string{`{"msg":"batt-cond-route-distance","km":2047}`, `{"msg":"batt-cond-remain-time","minutes":1023}`}

// precondRunner runs precond against LIVI's latest guidance (observe) and
// the car's state of charge, over its own connection to micomd's -input.
type precondRunner struct {
	p     precond
	input string
	soc   func() *float64
	cond  func() *bool // the car's own conditioning status, nil unknown
	// mode is the car's battery conditioning mode as it last reported it
	// (true on), nil unknown. The car keeps it, as its EV settings' toggle.
	mode func() *bool
	logf func(string, ...any)
	// post tells LIVI's telemetry preconditionState (precond.state) and
	// preconditionWhy, on change.
	post func(key string, v any)

	mu   sync.Mutex
	nav  *navigation
	seen bool
}

func (r *precondRunner) observe(n *navigation) {
	r.mu.Lock()
	r.nav, r.seen = n, true
	r.mu.Unlock()
}

func (r *precondRunner) run(ctx context.Context) {
	var (
		conn    net.Conn
		rd      *bufio.Reader
		said    string
		posted  [2]string // state, why
		carSaid *bool
		askedAt time.Time // the last start
		warned  bool      // that the car has not followed it
		// modeOurs: the car's mode went on for this run and was off
		// before, so it goes off at the end.
		modeOurs bool
	)
	send := func(lines ...string) error {
		for _, l := range lines {
			if conn == nil {
				c, err := net.Dial("unix", r.input)
				if err != nil {
					return err
				}
				conn, rd = c, bufio.NewReader(c)
			}
			if l == "" {
				time.Sleep(stationPulse)
				continue
			}
			if err := sendInput(conn, rd, l); err != nil {
				if _, refused := err.(refusal); !refused {
					conn.Close()
					conn = nil
				}
				return err
			}
		}
		return nil
	}
	exec := func(op precondOp, n *navigation) {
		var err error
		switch op {
		case opStart, opModeOn:
			switch {
			case op == opModeOn:
				r.logf("battery conditioning: start, asked for in LIVI")
			case n.ChargingStop != nil && n.ChargingStop.DistanceM != nil && n.ChargingStop.TimeS != nil:
				cs := n.ChargingStop
				r.logf("battery conditioning: start, the %d kW charger %d m and %d s away", cs.PowerW/1000, *cs.DistanceM, *cs.TimeS)
			default:
				r.logf("battery conditioning: start")
			}
			lines := slices.Concat(routeFor(n), []string{stationStart, "", stationInvalid})
			// The start alone did not condition with the mode off (as far as
			// is known): the mode goes on first unless the car says it is.
			if m := r.mode(); m == nil || !*m {
				lines = append([]string{modeOn}, lines...)
				// Off again at the end only if the car said it was off: an
				// unknown one may be the user's own setting.
				modeOurs = m != nil
			}
			err = send(lines...)
		case opRefresh:
			err = send(routeFor(n)...)
		case opStop, opModeOff:
			r.logf("battery conditioning: stop (%s)", cmp.Or(r.p.why, "the request in LIVI ended"))
			lines := slices.Concat(routeNone, []string{stationStop, "", stationInvalid})
			if modeOurs {
				lines = append([]string{modeOff}, lines...)
				modeOurs = false
			}
			err = send(lines...)
		}
		if err != nil {
			r.logf("battery conditioning: %v", err)
		}
	}
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			if r.p.running {
				r.p.why = "micom-livi stopping"
				op := opStop
				if r.p.byMode {
					op = opModeOff
				}
				exec(op, nil)
			}
			if conn != nil {
				conn.Close()
			}
			return
		case <-tick.C:
		}
		r.mu.Lock()
		n, seen := r.nav, r.seen
		r.mu.Unlock()
		if !seen {
			continue
		}
		op := r.p.step(n, r.soc(), time.Now())
		exec(op, n)
		if st := [2]string{r.p.state(n), r.p.why}; r.post != nil && st != posted {
			r.post("preconditionState", st[0])
			r.post("preconditionWhy", st[1])
			posted = st
		}
		if !r.p.running && r.p.why != said {
			r.logf("battery conditioning: not asked: %s", r.p.why)
			said = r.p.why
		}
		now := time.Now()
		if op == opStart || op == opModeOn {
			askedAt, warned = now, false
		}
		c := r.cond()
		if c != nil && (carSaid == nil || *carSaid != *c) {
			msg := "battery conditioning: the car reports it " + map[bool]string{true: "on", false: "off"}[*c]
			switch {
			case *c && r.p.running:
				msg += fmt.Sprintf(", %d s after the request", int(now.Sub(askedAt).Seconds()))
			case *c:
				msg += ", not asked by micom-livi"
			}
			r.logf("%s", msg)
			carSaid = c
		}
		if r.p.running && !warned && (c == nil || !*c) && now.Sub(askedAt) >= confirmWithin {
			r.logf("battery conditioning: asked %d s ago and the car has not started: the pack warm enough, conditioning off in its EV settings, or not READY", int(now.Sub(askedAt).Seconds()))
			warned = true
		}
	}
}

// confirmWithin is how long the car may take to start conditioning before
// the log says it has not: it took 68 s parked, READY, at 18 °C.
const confirmWithin = 2 * time.Minute
