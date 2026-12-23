package gen

import (
	"fmt"
	"strings"
	"testing"
)

// AN EXIT'S COMPONENT IS EVALUATED (the book's finding 227), whether or not what takes the exit apart reads it: a selection of a loop's
// value, or of a scope's, moves to its exits, (σ ∘ loop), and took the component it read and no other, so what the others do was lost.
// `n == i -> { o := 2; ignore(io.print_int(n)); () }` printed nothing on every target.
func TestAnExitsComponentIsEvaluated(t *testing.T) {
	t.Parallel()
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
		for _, tg := range []string{"go", "java", "browser"} {
			code, err := surfaceGen(t, tg, map[string]string{"p.oro": src})
			n := strings.Count(code, "Println") + strings.Count(code, "flush()") /* a JVM print, a write and its flush */ + strings.Count(code, "console.log")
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
}

// WHAT A TUPLE PATTERN TAKES APART IS EVALUATED ONCE (the book's finding 229): a conditional's one arm, a loop's body, a case's arm. Each was
// read as a call, whose arguments are evaluated, so both arms of `(a, b) = if c { o := 2; (7, 2) } else { (1, 2) }` wrote o, and a loop or a case that
// wrote a cell there was refused with no reason.
func TestAPatternsValueIsEvaluatedOnce(t *testing.T) {
	t.Parallel()
	// the evaluator evaluates an arm once by construction: run at n = 3, the arm not taken writes nothing (4), and with the
	// threshold below 3 the arm taken writes o (11)
	f := func(b string) string {
		return "export fn f(n ∈ 0..9) (Int) {\n    var o := 1\n    var p := 'none\n    if n > 100 { p := 'some(n) }\n" + b + "\n}\n"
	}
	pair := f("    (a, b) = if n > 3 { o := 2; (7, 2) } else { (1, 2) }\n    a + b + o")
	for cond, want := range map[string]string{"n > 3": "4", "n > 2": "11"} {
		if got, err := onNode(t, strings.Replace(pair, "n > 3", cond, 1)); err != nil || got != want {
			t.Errorf("a conditional at %s: %q, %v; want %s", cond, got, err, want)
		}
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
	t.Parallel()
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
	}
}

// A φ'S COMPONENTS HAVE THEIR SHAPES (the book's finding 228): a buffer of records written beside another cell, under two conditionals.
func TestAPhisComponentsHaveTheirShapes(t *testing.T) {
	t.Parallel()
	const src = "export fn f(n ∈ 0..9, m ∈ 0..9) (Int) {\n    var r := record { x : 3, y : 4 }\n    var qs := array { record { x : k, y : 2 * k } : k ∈ 0..9 }\n" +
		"    if 3 < 4 { if n < 8 { qs[6].x := 1; r.x := 2 } }\n    qs[n].x + r.x\n}\n"
	if _, err := onGo(t, src); err != nil {
		t.Error(err)
	}
}
