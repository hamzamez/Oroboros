package main

import (
	"fmt"
	"strings"
	"testing"

	"oroboros/core"
)

// AN EXIT'S COMPONENT IS EVALUATED (the book's finding 227), whether or not what takes the exit apart reads it: a selection of a loop's
// value, or of a scope's, moves to its exits, (σ ∘ loop), and took the component it read and no other, so what the others do was lost.
// `n == i -> { o := 2; ignore(io.print_int(n)); () }` printed nothing on every target.
func TestAnExitsComponentIsEvaluated(t *testing.T) {
	f := func(b string) string { return "use io\nexport fn f(n ∈ 0..9) (Int) {\n" + b + "\n}\n" }
	const pr = "ignore(io.print_int(n))"
	for what, src := range map[string]string{
		"a cell written before":  f("    var o := 1\n    loop i = 0 { i >= 10 -> (); n == i -> { o := 2; " + pr + "; () }; else -> again(i + 1) }\n    o"),
		"in a choice's arm":      f("    var o := 1\n    loop i = 0 { i >= 10 -> (); else -> if n == i { o := 2; " + pr + "; () } else { again(i + 1) } }\n    o"),
		"a tuple's first":        f("    (a, b) = loop i = 0 { i >= 10 -> (4, 1); n == i -> ({ " + pr + "; 7 }, 2); else -> again(i + 1) }\n    b"),
		"a tuple's second":       f("    (a, b) = loop i = 0 { i >= 10 -> (4, 1); n == i -> (2, { " + pr + "; 7 }); else -> again(i + 1) }\n    a"),
		"of three, two read":     f("    (a, b, c) = loop i = 0 { i >= 10 -> (4, 1, 2); n == i -> (2, { " + pr + "; 7 }, 3); else -> again(i + 1) }\n    a * 10 + c"),
		"a tuple inside, once":   f("    var o := 1\n    (a, b) = loop i = 0 { i >= 10 -> (4, 1); n == i -> { o := 2; { " + pr + "; (7, 2) } }; else -> again(i + 1) }\n    a + b + o"),
		"beside a record's":      f("    var r := record { x : 3, y : 4 }\n    (u, v) = loop i = 0 { i >= 10 -> ({ " + pr + "; 7 }, n); else -> { r := record { x : r.y, y : 4 }; again(i + 1) } }\n    u + v + r.x + r.y"),
		"a record's cell beside": f("    var r := record { x : 1, y : 2 }\n    loop i = 0 { i >= 10 -> (); n == i -> { r := record { x : n, y : 3 }; " + pr + "; () }; else -> again(i + 1) }\n    r.x + r.y"),
		"a scope's":              f("    var o := 1\n    k = { var b := array { 0 : _ ∈ 0..3 }\n b[0] := n\n o := b[0]\n " + pr + "\n 5 }\n    o"),
	} {
		for _, tg := range []string{"go", "java", "node"} {
			code, err := surfaceGen(t, tg, map[string]string{"p.oro": src})
			n := strings.Count(code, "Println") + strings.Count(code, "System.out.write") + strings.Count(code, "console.log")
			if err != nil || n != 1 {
				t.Errorf("%s, on %s: it prints in %d places, want one: %v", what, tg, n, err)
			}
		}
	}
	// and after what came before it, though it is a store's value
	order := f("    var t := array { k : k ∈ 0..9 }\n    (u, v) = loop i = 0 { i >= 10 -> { t[7] := { ignore(io.print_int(100)); n }; " +
		"({ ignore(io.print_int(200)); 7 }, { ignore(io.print_int(300)); 8 }) }; else -> again(i + 1) }\n    u + v + t[n]")
	code, err := onGo(t, order)
	if a, b, c := strings.Index(code, "100"), strings.Index(code, "200"), strings.Index(code, "300"); err != nil || a < 0 || a > b || b > c {
		t.Errorf("a store's value prints first: %v\n%s", err, code)
	}
	src := f("    (a, b) = loop i = 0 { i >= 10 -> (4, 1); n == i -> ({ " + pr + "; 7 }, 2); else -> again(i + 1) }\n    b")
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantSelectedEffectDropped = true
	code, _ = onGo(t, src)
	core.PlantSelectedEffectDropped = false
	if strings.Contains(code, "Println") {
		t.Error("with a selection taking what it reads alone the exit still prints: the case cannot fail")
	}
}

// WHAT A TUPLE PATTERN TAKES APART IS EVALUATED ONCE (the book's finding 229): a conditional's one arm, a loop's body, a case's arm. Each was
// read as a call, whose arguments are evaluated, so both arms of `(a, b) = if c { o := 2; (7, 2) } else { (1, 2) }` wrote o, and a loop or a case that
// wrote a cell there was refused with no reason.
func TestAPatternsValueIsEvaluatedOnce(t *testing.T) {
	// the old reducer's text and fault (finding 229, a term read as a call); the evaluator evaluates an arm once by construction,
	// its code read 2026-12-04: `if v0 > 3 { v4, v5 = 7, 2 } else { v4, v5 = 1, 1 }; return v4 + 2 + v5`, 11 and 4
	defer oldPath()()
	f := func(b string) string {
		return "export fn f(n ∈ 0..9) (Int) {\n    var o := 1\n    var p := 'none\n    if n > 100 { p := 'some(n) }\n" + b + "\n}\n"
	}
	pair := f("    (a, b) = if n > 3 { o := 2; (7, 2) } else { (1, 2) }\n    a + b + o")
	code, err := onGo(t, pair)
	if err != nil || !strings.Contains(code, "return 11") || !strings.Contains(code, "return 4") {
		t.Errorf("a conditional: want 11 and 4, got %v\n%s", err, code)
	}
	core.PlantPatternsValueACall = true
	code, _ = onGo(t, pair)
	core.PlantPatternsValueACall = false
	if strings.Contains(code, "return 4") {
		t.Error("with the conditional read as a call it still answers right: the case cannot fail")
	}
	for what, b := range map[string]string{
		"a loop":        "    (a, b) = loop i = 0 { i >= 10 -> (4, 1); n == i -> { o := 2; (7, 2) }; else -> again(i + 1) }\n    a + b + o",
		"a loop's cell": "    (a, b) = loop i = 0 { i >= 10 -> (o, 1); else -> { o := (o + 1) mod 97; again(i + 1) } }\n    a + b + o",
		"a case":        "    (a, b) = case p { 'some(v) -> { o := 2; (v, 1) }; 'none -> (3, n) }\n    a + b + o",
		"a buffer":      "    var t := array { 0 : _ ∈ 0..9 }\n    (a, b) = if n > 3 { t[n] := 4; (7, 2) } else { (1, 2) }\n    a + b + t[n]",
	} {
		if _, err := onGo(t, f(b)); err != nil {
			t.Errorf("%s: %v", what, err)
		}
	}
}

// A GUARD OF SEVERAL CONDITIONS IS THE JOIN'S (the book's finding 226): a term that reads state and writes none is S⟦t⟧ = (t, σ), so a
// conditional under `a && b` is one φ and not one for each way its guard is decided. Sixteen in a row passed the reduction's step limit.
func TestAGuardOfSeveralConditionsIsTheJoins(t *testing.T) {
	const n = 16
	var stores, cells, values strings.Builder
	for k := 0; k < n; k++ {
		fmt.Fprintf(&stores, "    if m + %d >= 0 && m + %d < len(b) && b[0] >= 0 { b[m + %d] := %d }\n", k, k, k, k)
		fmt.Fprintf(&cells, "    if (c > %d && c < 90) || !(m > 3 && c == 2) { c := (c + m) mod 97 }\n", k)
		fmt.Fprintf(&values, "    r%d = if c > %d && c < 90 { c } else { m }\n    c := (r%d + m) mod 97\n", k, k, k)
	}
	for what, body := range map[string]string{"stores": stores.String(), "cells": cells.String(), "values": values.String()} {
		src := "export fn f(m ∈ 0..50) (Int) {\n    var b := array { 0 : _ ∈ 0..99 }\n    var c := 0\n" + body + "    b[3] + c\n}\n"
		if _, err := onGo(t, src); err != nil {
			t.Errorf("%s: %v", what, err)
		}
		defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
		core.PlantPhiGuardPushed = true
		_, err := onGo(t, src)
		core.PlantPhiGuardPushed = false
		if err == nil || !strings.Contains(err.Error(), "step limit") {
			t.Errorf("%s: with a guard taken apart as a product it should pass the step limit, got %v", what, err)
		}
	}
}

// A φ'S COMPONENTS HAVE THEIR SHAPES (the book's finding 228): a buffer of records written beside another cell, under two conditionals.
func TestAPhisComponentsHaveTheirShapes(t *testing.T) {
	const src = "export fn f(n ∈ 0..9, m ∈ 0..9) (Int) {\n    var r := record { x : 3, y : 4 }\n    var qs := array { record { x : k, y : 2 * k } : k ∈ 0..9 }\n" +
		"    if 3 < 4 { if n < 8 { qs[6].x := 1; r.x := 2 } }\n    qs[n].x + r.x\n}\n"
	if _, err := onGo(t, src); err != nil {
		t.Error(err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantPhiUnshaped = true
	_, err := onGo(t, src)
	core.PlantPhiUnshaped = false
	if err == nil || !strings.Contains(err.Error(), "record labels are not") {
		t.Errorf("with a φ's components unshaped: want it refused, got %v", err)
	}
}
