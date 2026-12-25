package core

import (
	"fmt"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync"
)

// THE PLANTED FAULTS ARE AN INPUT OF A COMPILE (natmemo-2026-11-28). Each is a
// process-wide switch a test turns on to show that a rule's witness can fail,
// and what the compiler computes depends on which are on. A memo of a
// computation (ir's K(ℕ*) instances) keys on everything the computation reads,
// so on the active switches too: π, the set of switches not at their zero value.
// Each package registers its switches' addresses from a generated file
// (go run ./cmd/plants), and TestEveryPlantIsRegistered fails on a declaration
// with no entry.

var (
	registryMu sync.Mutex
	registry   = map[string]reflect.Value{} // "pkg.Name" → the switch's variable
)

// RegisterPlants records package pkg's switches, each a pointer to its variable.
func RegisterPlants(pkg string, vars map[string]any) {
	registryMu.Lock()
	defer registryMu.Unlock()
	for n, p := range vars {
		registry[pkg+"."+n] = reflect.ValueOf(p).Elem()
	}
}

// ActivePlants is π's canonical name: the switches not at their zero value,
// sorted and joined, "" when none is on. A function-valued switch is active
// when it is set; any other is named with its value.
func ActivePlants() string { return ActivePlantsOf() }

// ActivePlantsOf is ActivePlants of the switches these packages register, of every package where none is named: what is computed by their code alone is a function of these.
func ActivePlantsOf(pkgs ...string) string {
	registryMu.Lock()
	defer registryMu.Unlock()
	var on []string
	for n, v := range registry {
		if pkg, _, _ := strings.Cut(n, "."); v.IsZero() || len(pkgs) > 0 && !slices.Contains(pkgs, pkg) {
			continue
		}
		switch v.Kind() {
		case reflect.Bool, reflect.Func:
			on = append(on, n)
		default:
			on = append(on, n+"="+fmt.Sprint(v.Interface()))
		}
	}
	sort.Strings(on)
	return strings.Join(on, ",")
}

// PlantsFromEnv switches on each registered planted fault ORO_PLANTS names, comma-separated as ActivePlants writes them: a
// test of a process sets the process's switches through its environment (ir's tests run cmd/gen, assessment-2026-12-06 §5
// item 2). A bool by its name, a string by name=value; unset, nothing changes. THE NAMES ARE A SUBSET OF THE REGISTRY, each
// of its kind: a name this process does not register, or a value of the other kind, is refused, not skipped. Skipped, a
// fault named without its package (`PlantSumComponentWhole` for `eval.PlantSumComponentWhole`) was switched on by nothing,
// and five tests that fail under their faults were recorded as passing with them on (readers-2026-12-10).
// PlantUnknownPlantSkipped skips it again.
func PlantsFromEnv() {
	var bad []string
	for _, n := range strings.Split(os.Getenv("ORO_PLANTS"), ",") {
		if n == "" {
			continue
		}
		name, value, valued := strings.Cut(n, "=")
		registryMu.Lock()
		v, ok := registry[name]
		registryMu.Unlock()
		switch {
		case !ok:
			bad = append(bad, name+" (no registry of this process has it)")
		case !valued && v.Kind() == reflect.Bool:
			v.SetBool(true)
		case valued && v.Kind() == reflect.String:
			v.SetString(value) // a set of names, `;`-separated where a switch holds several (ir.PlantNatCalled)
		default:
			bad = append(bad, n+" (of another kind)")
		}
	}
	if len(bad) > 0 && !PlantUnknownPlantSkipped {
		panic("ORO_PLANTS names a fault this process cannot switch on, so a run under it would be no run under the fault: " +
			strings.Join(bad, ", "))
	}
}

// PlantUnknownPlantSkipped skips a name ORO_PLANTS gives that no registry has (PlantsFromEnv).
var PlantUnknownPlantSkipped bool

// PlantNames are the registered switches' names, sorted.
func PlantNames() []string {
	registryMu.Lock()
	defer registryMu.Unlock()
	var out []string
	for n := range registry {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// SetPlant switches the registered planted fault named pkg.name (`ir.plantFuseFault`) and gives what restores it: for a test
// in another package, which cannot name an unexported switch.
func SetPlant(name string, on bool) func() {
	registryMu.Lock()
	v, ok := registry[name]
	registryMu.Unlock()
	if !ok || v.Kind() != reflect.Bool {
		panic("no planted fault " + name)
	}
	was := v.Bool()
	v.SetBool(on)
	return func() { v.SetBool(was) }
}
