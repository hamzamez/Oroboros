package main

import (
	"strings"
	"testing"

	"oroboros/core"
)

// A SET'S NAME IS ITS SPELLING (j.md §1.5: σ_J is injective and reads nothing from case; specj-2026-12-12). A variant's was lower-cased in
// the core, so a program's `set Reply` and `fn reply` were one name, *its header names reply, a definition, as a set*, and a refusal
// named the program's `Shape` *shape*.
func TestASetsNameIsItsSpelling(t *testing.T) {
	const both = "set Reply = 'fine ∪ 'wrong\nfn reply(a ∈ 0..9) (Reply) { if a > 1 { 'fine } else { 'wrong } }\n" +
		"export fn f(a ∈ 0..9) (Reply) { reply(a) }\n"
	const gap = "set Shape = 'circle(Int) ∪ 'point\nfn area(s ∈ Shape) (Int) { case s { 'circle(r) -> r } }\n" +
		"export fn f(a ∈ 0..9) (Int) { area('circle(a)) }\n"
	gen := func(src string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		return err
	}
	if err := gen(both); err != nil {
		t.Errorf("a set and a function of one spelling but for case: %v", err)
	}
	if err := gen(gap); err == nil || !strings.Contains(err.Error(), "case on Shape") {
		t.Errorf("want the refusal to name Shape as the program does, got %v", err)
	}
	// the program's own sets alone: the library's `result.Result` is written so in every target's declarations
	core.PlantVariantLowered = true
	err := gen(both)
	core.PlantVariantLowered = false
	if err == nil {
		t.Error("with a variant's name lower-cased the two should be one name, the fault seen")
	}
}
