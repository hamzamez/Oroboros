package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT NOTHING ASKED OF IS SAID (the raylib session's wall 13): a function that is not called and claims nothing is named by its line, and what only it calls too. One called from an entry point, or from one that claims, or
// that is named in a claim, is not; nor is a constant. A `where` alone promises nothing of what the function gives, so one that has only that and is not called is said.
func TestWhatNothingAskedOfIsSaid(t *testing.T) {
	const src = `cap = 7
fn wrong(t, i) { t[i] + "a" }
fn deep(x) { wrong(x, 1) }
fn twice(n) { 2 * n }
fn small(n) { n < 100 }
fn claims(n ∈ 0..9) (0..18) { twice(n) }
fn guarded(n ∈ Int) (Int) where small(n) { n }
fn free(n) { n }
fn unused(n) { n }
export fn g(n ∈ 1..9) (Int) { free(n) + guarded(n) }
`
	const says = ": not called, and its header claims nothing, so it is not checked"
	got := provenSaid(t, src)
	for _, want := range []string{"wrong, line 2", "deep, line 3", "unused, line 9"} {
		if strings.Count(got, "  "+want+says+"\n") != 1 {
			t.Errorf("want a line of %s, got\n%s", want, got)
		}
	}
	if n := strings.Count(got, says); n != 3 {
		t.Errorf("%d said, want 3:\n%s", n, got)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantUnaskedUnsaid = true
	defer func() { eval.PlantUnaskedUnsaid = false }()
	if got := provenSaid(t, src); strings.Contains(got, says) {
		t.Errorf("PlantUnaskedUnsaid: they are said still:\n%s", got)
	}
}
