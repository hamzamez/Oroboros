package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// THE WITNESSES, AT THE STEP THAT MAY BLIND THEM (the plan of 2026-12-20, item 1). A planted fault shows that a test can still fail, and what blinds it is
// seldom its own file: a new rule of an analysis gives the program a second way to the fact the fault takes away, and the test that planted it, in
// another package, passes with the fault on. A run from scratch plants the faults of the tests a branch changes and of those naming a fault a changed file
// declares (faults.go); the rest wait for the night. On 2026-12-20 four runs from scratch failed so, each 25 minutes, five witnesses gone blind by one rule of
// ir/interval.go. `check -witnesses` runs the tests that plant, every fault planted, and nothing else: about half the compiler step's tests.

// planting is a test function's body that plants: it asks planted.Due, switches a fault on, or calls a function of its package that does (one level).
var (
	testFunc   = regexp.MustCompile(`(?ms)^func (Test\w+)\(t \*testing\.T\) \{\n(.*?)^\}`)
	helperFunc = regexp.MustCompile(`(?ms)^func ([a-zA-Z_]\w*)\([^)]*\)[^{\n]*\{\n(.*?)^\}`)
	plants     = regexp.MustCompile(`planted\.Due|\bPlant[A-Z]\w*(, [\w.]+)* = true|\bPlant[A-Z]\w*\s*=\s*true`)
	called     = regexp.MustCompile(`\b([a-zA-Z_]\w*)\(`)
)

// witnessTests are the tests of package p that plant a fault.
func witnessTests(root, p string) map[string]bool {
	dir := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(p, "github.com/hamzamez/Oroboros/")))
	files, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	bodies, helpers := map[string]string{}, map[string]bool{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		s := strings.ReplaceAll(string(b), "\r\n", "\n")
		for _, m := range testFunc.FindAllStringSubmatch(s, -1) {
			bodies[m[1]] = m[2]
		}
		for _, m := range helperFunc.FindAllStringSubmatch(s, -1) {
			if !strings.HasPrefix(m[1], "Test") && plants.MatchString(m[2]) {
				helpers[m[1]] = true
			}
		}
	}
	out := map[string]bool{}
	for name, body := range bodies {
		if plants.MatchString(body) && !PlantWitnessesUnread {
			out[name] = true
			continue
		}
		for _, c := range called.FindAllStringSubmatch(body, -1) {
			if helpers[c[1]] {
				out[name] = true
			}
		}
	}
	return out
}

// PlantWitnessesUnread finds a planting test by a helper alone (TestTheWitnessesAreTheTestsThatPlant).
var PlantWitnessesUnread bool

// witnessesOnly keeps of each package's tests those that plant, and the packages that have one.
func witnessesOnly(listed map[string][]string, of func(p string) map[string]bool) {
	for p, ts := range listed {
		w := of(p)
		var keep []string
		for _, t := range ts {
			if w[t] {
				keep = append(keep, t)
			}
		}
		if len(keep) == 0 {
			delete(listed, p)
			continue
		}
		listed[p] = keep
	}
}
