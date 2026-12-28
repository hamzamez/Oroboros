package ir

import "github.com/hamzamez/oroboros/emit"

// A REGISTRY IS ITS LOAD'S (targetleak-2026-11-28). What ir records of one
// loaded target, the program functions built for it (K(ℕ*)'s instances, ADR
// 0101, and the definitions a program keeps, ADR 0113) and the kept definitions'
// decisions, is a component of that load's state: it is read only with the
// target in hand. So it is held by the target and freed with it. The first form
// held it in global maps keyed by the target, and every target a process loaded
// stayed reachable: a test process loads one per compile.
type registry struct {
	callees map[calleeKey]*Func
	// written is each body of the program (eval/bodies.go) as its claims are asked of it, for a run to go into (hostrun.go); nothing where no run is asked
	written map[string]*Func
	// text is the functions of the program read from its text last (RegisterProgram), whose guards the verifier reads as it does those of one it compiled
	text     map[string]*Func
	calleeEr map[calleeKey]error
	// natStages are the instances of K(ℕ*) decided whose twin is not built yet (natDecided)
	natStages map[[2]string]natStage
	// keptOn are the definitions registered as program functions, so a rebuild
	// unregisters them first
	keptOn []string
	// keptLeg are the kept definitions' decisions, callees first
	keptLeg []KeptCount
	// blocked are the functions Final took whose blocks wait for Outline
	blocked []*Func
	// cells is what each function says of a leaf of the program's state that has a host's object, by the leaf and the function (taken.go)
	cells map[string]map[string]cellSays
}

type registryKey struct{}

// PlantTargetKept keeps every target with a registry reachable, as the global
// maps did (TestATargetIsFreed).
var PlantTargetKept bool

var keptTargets []*emit.Target

// regOf is tg's registry, made at its first use.
func regOf(tg *emit.Target) *registry {
	if r, ok := tg.Cache().Load(registryKey{}); ok {
		return r.(*registry)
	}
	r, _ := tg.Cache().LoadOrStore(registryKey{}, &registry{callees: map[calleeKey]*Func{}, calleeEr: map[calleeKey]error{}})
	if PlantTargetKept {
		keptTargets = append(keptTargets, tg)
	}
	return r.(*registry)
}

// ForgetKeptTargets drops what PlantTargetKept kept, for a test to end with.
func ForgetKeptTargets() { keptTargets = nil }
