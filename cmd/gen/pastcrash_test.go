package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// A CALL PAST A CRASH IS THE CRASH (ADR 0090, k ∘ h = h; golibrsa-2026-12-13): an argument that never returns is what the call is, and nothing the call asks of it is owed. The choice
// of p is distributed over what follows, so in the arm where p is 1 the exponent stops the program, and pow's `where` was asked of no value.
func TestACallPastACrashIsTheCrash(t *testing.T) {
	const src = "fn pow(x ∈ Int, k ∈ Int, n ∈ Int) (Int) where n > 0 { x * k mod n }\n" +
		"fn positive(n ∈ Int) (1..) { if n > 0 { n } else { abandon(\"not positive\") } }\n" +
		"export fn f(b ∈ Int, t ∈ Array(Int)) (Int) { (p, q) = if len(t) == 2 { (positive(t[0]), positive(t[1])) } else { (1, 1) }; pow(b, b mod positive(p - 1), p) + q }\n"
	if _, err := genGo(t, src); err != nil {
		t.Errorf("a correct program: %v", err)
	}
	eval.PlantCallPastACrash = true
	_, err := genGo(t, src)
	eval.PlantCallPastACrash = false
	if err == nil || !strings.Contains(err.Error(), "is not decided") {
		t.Errorf("planted: the call should be asked of no value: %v", err)
	}
}
