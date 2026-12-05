package main

import (
	"strings"
	"testing"

	"oroboros/core"
)

// A CLAIM READS A RECORD PARAMETER'S FIELD (the book's finding 202): `p.x` in a header is p's projection, as it is in the body (ADR 0128
// item 3), at a call, at an export's boundary, in the body it is assumed in, and in an `ensure`. Each true one is accepted, the false one
// beside it refused.
func TestAClaimReadsARecordsField(t *testing.T) {
	const set = "record { x ∈ 0..9, y ∈ 0..9 }"
	const nest = "record { x ∈ 0..9, q ∈ record { y ∈ 1..9 } }"
	const tab = "record { x ∈ 0..9, t ∈ Array(0..9) }"
	for _, c := range []struct{ what, yes, no string }{
		{"a where at a call",
			"fn f(p ∈ " + set + ") (Int) where p.x < p.y { p.y - p.x }\nexport fn g(n ∈ 0..8) (Int) { f(record { x : n, y : 9 }) }\n",
			"fn f(p ∈ " + set + ") (Int) where p.x < p.y { p.y - p.x }\nexport fn g(n ∈ 0..9) (Int) { f(record { x : n, y : 9 }) }\n"},
		{"a where assumed at a boundary",
			"export fn f(p ∈ " + tab + ") (Int) where len(p.t) > p.x { p.t[p.x] }\n",
			"export fn f(p ∈ " + tab + ") (Int) where len(p.t) >= p.x { p.t[p.x] }\n"},
		{"a where of a nested field, and an ensure",
			"fn f(p ∈ " + nest + ") (r ∈ Int) where p.q.y > p.x ensure r > p.x { p.q.y }\nexport fn g(n ∈ 0..8) (Int) { k = f(record { x : n, q : record { y : 9 } }); assert k > n; k }\n",
			"fn f(p ∈ " + nest + ") (r ∈ Int) where p.q.y > p.x ensure r > p.x { p.q.y }\nexport fn g(n ∈ 0..9) (Int) { f(record { x : n, q : record { y : 9 } }) }\n"},
		{"an ensure decided at its definition",
			"fn f(p ∈ " + nest + ") (r ∈ Int) ensure r > p.x { p.x + p.q.y }\nexport fn g(n ∈ 0..8) (Int) { f(record { x : n, q : record { y : 9 } }) }\n",
			"fn f(p ∈ " + set + ") (r ∈ Int) ensure r > p.x { p.x + p.y }\nexport fn g(n ∈ 0..8) (Int) { f(record { x : n, y : 9 }) }\n"},
		{"a quantified one",
			"fn f(p ∈ " + tab + ") (Int) where ∀ i ∈ 0..len(p.t) - 1 : p.t[i] > p.x { p.x }\nexport fn g(n ∈ 0..2) (Int) { f(record { x : n, t : array { 3, 4 } }) }\n",
			"fn f(p ∈ " + tab + ") (Int) where ∀ i ∈ 0..len(p.t) - 1 : p.t[i] > p.x { p.x }\nexport fn g(n ∈ 0..3) (Int) { f(record { x : n, t : array { 3, 4 } }) }\n"},
		{"the length of a table a record holds",
			"fn mk() { var b := array { 0 : _ ∈ 0..31 }\n b[0] := 7\n b }\nfn f(p ∈ " + tab + ") (Int) where len(p.t) == 32 { p.t[31] }\nexport fn g() (Int) { q = record { x : 1, t : mk() }; f(q) + f(q) }\n",
			"fn mk() { var b := array { 0 : _ ∈ 0..30 }\n b[0] := 7\n b }\nfn f(p ∈ " + tab + ") (Int) where len(p.t) == 32 { p.t[31] }\nexport fn g() (Int) { q = record { x : 1, t : mk() }; f(q) + f(q) }\n"},
	} {
		if _, err := onGo(t, c.yes); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		if _, err := onGo(t, c.no); !says(err, "does not|, which is false") { // open, or refuted
			t.Errorf("%s, false: want it refused, got %v", c.what, err)
		}
		restore := oldPath() // the old reducer's faults: their rules and these witnesses go at step 5(e1)
		core.PlantClaimsFieldName = true
		_, err := onGo(t, c.yes)
		core.PlantClaimsFieldName = false
		if err == nil {
			t.Errorf("%s: with the field a name of its own it is accepted: the case cannot fail", c.what)
		}
		if strings.Contains(c.what, "nested") {
			// and not read again at the end (putorder-2026-12-01), where it is hoisted
			core.PlantClaimsFieldStuck, core.PlantHoistedUnread = true, true
			_, err = onGo(t, c.yes)
			core.PlantClaimsFieldStuck, core.PlantHoistedUnread = false, false
			if err == nil {
				t.Errorf("%s: with the projection left it is accepted: the case cannot fail", c.what)
			}
		}
		restore()
	}
	// a parameter's name is the parameter's, whatever a module is called beside it
	const shadow = "use io\nfn f(io ∈ " + set + ") (Int) where io.x < io.y { io.y - io.x }\nexport fn g(n ∈ 0..8) (Int) { f(record { x : n, y : 9 }) }\n"
	if _, err := onGo(t, shadow); err != nil {
		t.Errorf("a parameter named as an import: %v", err)
	}
}
