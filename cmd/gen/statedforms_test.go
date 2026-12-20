package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/emit"
	"github.com/hamzamez/Oroboros/ir"
	"github.com/hamzamez/Oroboros/ir/plan"
)

// WHAT A STATING TARGET COMPUTES WITH IS STATED, NOT FOUND BY A NAME (ADR 0226): an operation's default form, a residue's operation,
// and a sort's equality.
func TestAStatingTargetsFormsAreStated(t *testing.T) {
	load := func(target string) *emit.Target {
		tg, err := emit.LoadTargetLayers(target, []string{filepath.Join("..", "..", "targets")}, []string{filepath.Join("..", "..", "lib")})
		if err != nil {
			t.Fatal(err)
		}
		return tg
	}
	// windows' `/` is a term, whose instance the IR puts in its place (ADR 0089), so it has no form; searched, it had `sdiv`, partial,
	// for any `/` a pass left unrealized
	win := load("windows")
	if form := plan.Spellings(win)[ir.ODiv]; form[0] != "" {
		t.Errorf("windows' / has a form, %q, and is stated as a term", form[0])
	}
	plan.PlantFormsSearched = true
	searched := plan.Spellings(win)[ir.ODiv]
	plan.PlantFormsSearched = false
	if !strings.Contains(searched[0], "sdiv") {
		t.Errorf("searched by name, windows' / should be sdiv, got %q", searched[0])
	}
	// a table's equality unstated is the language's term, whatever the target's declarations are called
	g := load("go")
	if name, def := g.Diagonal("table"); name != "go.eq-table" || def {
		t.Errorf("Go's equality of two tables: %s, a definition %v; want its own, stated", name, def)
	}
	delete(g.Realized, "eq-table")
	if name, _ := g.Diagonal("table"); name != "eq.of-table" {
		t.Errorf("with eq_table unstated: %s, want the language's term", name)
	}
	emit.PlantDiagonalSpelled = true
	name, _ := g.Diagonal("table")
	emit.PlantDiagonalSpelled = false
	if name != "go.eq-table" {
		t.Errorf("found by its name: %s, want go.eq_table, the fault seen", name)
	}
}

// The residue of a product is the operation the target states for it: Math.imul on JavaScript, whose `*` rounds past 2^53.
func TestTheResiduesOperationIsStated(t *testing.T) {
	const src = "export fn f(a ∈ 0..2^32-1, b ∈ 0..2^32-1) (Int) { (a * b) mod 2^32 }\n"
	gen := func() string {
		out, err := surfaceGen(t, "browser", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if out := gen(); !strings.Contains(out, "Math.imul(") {
		t.Errorf("a product mod 2^32 is Math.imul's:\n%s", out)
	}
	ir.PlantWrapUnstated = true
	out := gen()
	ir.PlantWrapUnstated = false
	if strings.Contains(out, "Math.imul(") {
		t.Errorf("with the residue's operation unread, the product should be a double's:\n%s", out)
	}
}
