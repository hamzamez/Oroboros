package main

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/ir"
)

// GO STATES ITS REALIZATIONS (ADR 0088; plan item 5, realize-research): every name of the language is read by
// targets/go/realize.oro's statement and none by the search over Go's spellings. Each statement's first declaration is the one
// the search finds (PlantSpellingFault reads by the search again), so the file says what was true; `mod`, which Go does not
// state, is the language's definition over `%` (ADR 0182), and a double's `==` is Go's polymorphic one, over Any.
func TestGoStatesItsRealizations(t *testing.T) {
	load := func() *emit.Target {
		tg, err := emit.LoadTargetLayers("go", []string{filepath.Join("..", "..", "targets")}, []string{filepath.Join("..", "..", "lib")})
		if err != nil {
			t.Fatal(err)
		}
		return tg
	}
	stated := load()
	if !stated.States() {
		t.Fatal("Go states no realization: its names are found by spelling")
	}
	emit.PlantSpellingFault = true
	searched := load()
	emit.PlantSpellingFault = false
	var names []string
	for n := range stated.Realized {
		names = append(names, n)
	}
	sort.Strings(names)
	compared := 0
	for _, n := range names {
		a, ok := stated.Prims[n]
		b, found := searched.Prims[n]
		if !ok || !found || n == "!=" { // ≠ is derived, the search's alone by opAlias (ADR 0224)
			continue
		}
		compared++
		if a.Form != b.Form || a.Checked != b.Checked {
			t.Errorf("Go states %s as %q checked %q, and the search finds %q checked %q", n, a.Form, a.Checked, b.Form, b.Checked)
		}
	}
	if compared < 60 {
		t.Errorf("%d names compared: the test says nothing", compared)
	}
	prog := func(body string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": body})
		return err
	}
	const same = "export fn f(x ∈ F64, y ∈ F64) (Bool) { x == y }\n"
	const rem = "export fn f(a ∈ -9..9) (Int) { a mod 5 }\n"
	if err := prog(same); err != nil {
		t.Errorf("a double's == on Go: %v", err)
	}
	if err := prog(rem); err != nil {
		t.Errorf("a mod on Go, the language's definition: %v", err)
	}
	ir.PlantAnyNoSort = true
	err := prog(same)
	ir.PlantAnyNoSort = false
	if err == nil || !strings.Contains(err.Error(), "takes operands of that sort") {
		t.Errorf("with a parameter over Any for integers alone: want the double refused, got %v", err)
	}
	emit.PlantDerivedUnbound = true
	err = prog(rem)
	emit.PlantDerivedUnbound = false
	if err == nil || !strings.Contains(err.Error(), "mod is not bound") {
		t.Errorf("with a derived operation left unbound: want mod refused, got %v", err)
	}
}
