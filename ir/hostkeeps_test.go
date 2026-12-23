package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A TABLE THE HOST MAY KEEP IS NOT RELEASED (ADR 0261 item 1). `keep` says nothing of the table it is given, so it may hold its address after the call, and storage given back
// would be the next table's; `look` says it leaves the table as it was and keeps no part of it, so the table dies at its last use. Two calls that differ by the claim alone.
// Planted: a host's call that answers no table keeps none, which is what release said before.
func TestATableTheHostMayKeepIsNotReleased(t *testing.T) {
	planted.Beside(t)
	lib := map[string]string{"held/windows.oro": `provides windows held {
    pub fn keep(p ∈ Array(0..255)) (r ∈ -2^31..2^31-1) { host expr call lstrlenA stdcall lib "kernel32" }
    pub fn look(p ∈ Array(0..255)) (r ∈ -2^31..2^31-1) ensure p' == p && p' ↦ _ { host expr call lstrlenA stdcall lib "kernel32" }
}
`}
	frees := func(f string) int {
		return freesOf(t, "use held\nexport fn f(n ∈ 0..100) (Int) {\n    var a := array { n : _ ∈ 0..9 }\n    a[9] := 0\n    held."+f+"(a)\n}\n", lib)
	}
	if n := frees("look"); n == 0 {
		t.Error("a table given back is freed at its last use, and is not")
	}
	if n := frees("keep"); n != 0 {
		t.Errorf("a table the host may keep is freed, %d times", n)
	}
	if planted.Due(t) {
		PlantHostKeepsNothing = true
		n := frees("keep")
		PlantHostKeepsNothing = false
		if n == 0 {
			t.Error("PlantHostKeepsNothing: the table is still kept, the plant unseen")
		}
	}
}

// freesOf is how many times a program on windows gives storage back.
func freesOf(t *testing.T, src string, lib map[string]string) int {
	t.Helper()
	c, err := compiled(t, "windows", src, lib)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	c.final(t).Walk(func(r *Region) {
		for _, s := range r.Stmts {
			if allocatorCall(&s) == "free" {
				n++
			}
		}
	})
	return n
}

// A TEXT THE HOST MAY KEEP IS NOT RELEASED EITHER: its bytes are storage like a table's. The text is made of two, so one is given back in both programs, and the one the host is given only where
// `s' ↦ _` says it comes back. Planted: a text's row is not asked, as before: the host's address was then the next text's.
func TestATextTheHostMayKeepIsNotReleased(t *testing.T) {
	planted.Beside(t)
	lib := map[string]string{"held/windows.oro": `provides windows held {
    pub fn keep(s ∈ String) (r ∈ -2^31..2^31-1) where nulfree(s) { host expr call lstrlenA stdcall lib "kernel32" }
    pub fn look(s ∈ String) (r ∈ -2^31..2^31-1) where nulfree(s) ensure s' ↦ _ { host expr call lstrlenA stdcall lib "kernel32" }
}
`}
	frees := func(f string) int {
		return freesOf(t, "use held\nexport fn f(n ∈ 65..90) (Int) {\n    t = string_of(n) ++ \"a\"\n    held."+f+"(t)\n}\n", lib)
	}
	look, keep := frees("look"), frees("keep")
	if keep != look-1 {
		t.Errorf("a text given back is freed at its last use, and one the host may keep is not: %d and %d times", look, keep)
	}
	if planted.Due(t) {
		PlantHostKeepsNoText = true
		n := frees("keep")
		PlantHostKeepsNoText = false
		if n != look {
			t.Errorf("PlantHostKeepsNoText: freed %d times, want %d, the plant unseen", n, look)
		}
	}
}
