// SPDX-License-Identifier: Apache-2.0
// Copyright (C) 2026 SukramJ.

package hamapping

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"

	"thingfabric.dev/go-fabric/eligibility"
)

// trace is the set of row lines the test run exercised (traceLine).
var trace = struct {
	sync.Mutex
	hit map[string]bool
}{hit: map[string]bool{}}

func traceKey(row string, ci, k int) string { return fmt.Sprintf("%s %d %d", row, ci, k) }

// TestMain runs the package's tests with the trace on and, on a run of
// every test (no -run, -skip or fuzzing), holds TestEveryLineIsExercised:
// every row with an Apply line was patched by some test, and every
// delivering command line (a handle, write or change that is neither
// discarded nor refused) reached OnChange in some test. A new row or line
// without a round trip is then red.
func TestMain(m *testing.M) {
	flag.Parse()
	traceLine = func(row string, ci, k int) {
		trace.Lock()
		trace.hit[traceKey(row, ci, k)] = true
		trace.Unlock()
	}
	code := m.Run()
	full := true
	for _, name := range []string{"test.run", "test.skip", "test.fuzz", "test.list"} {
		if f := flag.Lookup(name); f != nil && f.Value.String() != "" {
			full = false
		}
	}
	if code == 0 && full {
		if missing := unexercised(); len(missing) > 0 {
			fmt.Println("--- FAIL: TestEveryLineIsExercised")
			for _, l := range missing {
				fmt.Println("    " + l)
			}
			code = 1
		}
	}
	os.Exit(code)
}

// neverDelivers are the command lines ("<row> <cluster> <index>") that
// deliver nothing by design, each with its reason; unexercised skips them, and an entry that names no
// line, or a line a test delivers, is red.
var neverDelivers = map[string]string{
	"climate/air_conditioner Thermostat 6": "an hvac mode the enum has no name for: the payload never renders, the write is refused",
	"climate/thermostat Thermostat 6":      "an hvac mode the enum has no name for: the payload never renders, the write is refused",
	"water_heater/thermostat Thermostat 1": "a SystemMode the water heater has no operation mode for: the payload never renders, the write is refused",
	"fan/fan FanControl 18":                "a RockSetting outside RockSupport: the payload never renders, the write is refused",
	"fan/fan FanControl 3":                 "a PercentSetting change from a command: the row declares no FanControl command (no Step feature), so none makes one",
}

// unexercised lists the row lines no test exercised.
func unexercised() []string {
	trace.Lock()
	defer trace.Unlock()
	var out []string
	seen := map[string]bool{}
	for i := range rows {
		r := &rows[i]
		if r.State == eligibility.StateUnmappable {
			continue
		}
		applies, patched := r.RideMeasurement != nil, trace.hit[traceKey(r.ID, -1, -1)]
		for ci := range r.Clusters {
			c := &r.Clusters[ci]
			if c.apply != nil {
				applies = true
				patched = patched || trace.hit[traceKey(r.ID, ci, -1)]
			}
			for k := range c.Commands {
				cmd := &c.Commands[k]
				if cmd.Discard || cmd.Refuse != 0 {
					continue
				}
				key := traceKey(r.ID, ci, k)
				if name := fmt.Sprintf("%s %s %d", r.ID, c.Name, k); neverDelivers[name] != "" {
					seen[name] = true
					if trace.hit[key] {
						out = append(out, fmt.Sprintf("%s: %s command line %d is in neverDelivers but was delivered", r.ID, c.Name, k))
					}
					continue
				}
				if !trace.hit[key] {
					out = append(out, fmt.Sprintf("%s: %s command line %d (%s %v) never delivered", r.ID, c.Name, k, cmd.Kind, cmd.On))
				}
			}
		}
		if applies && !patched {
			out = append(out, fmt.Sprintf("%s: Apply never patched it", r.ID))
		}
	}
	for key := range neverDelivers {
		if !seen[key] {
			out = append(out, fmt.Sprintf("neverDelivers names %q, which is no delivering command line", key))
		}
	}
	slices.Sort(out)
	return out
}
