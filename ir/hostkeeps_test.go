package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A TABLE THE HOST MAY KEEP IS NOT RELEASED (ADR 0261 item 1). `keep` says nothing of the table it is given, so it may hold its address after the call, and storage given back
// would be the next table's; `look` says it leaves the table as it was and keeps no part of it, so the table dies at its last use. Two calls that differ by the claim alone.
// Planted: a host's call that answers no table keeps none, which is what release said before.
func TestATableTheHostMayKeepIsNotReleased(t *testing.T) {
	lib := map[string]string{"held/windows.oro": `provides windows held {
    pub fn keep(p ∈ Array(0..255)) (r ∈ -2^31..2^31-1) { host expr call lstrlenA stdcall lib "kernel32" }
    pub fn look(p ∈ Array(0..255)) (r ∈ -2^31..2^31-1) ensure p' == p && p' ↦ _ { host expr call lstrlenA stdcall lib "kernel32" }
}
`}
	frees := func(f string) int {
		c, err := compiled(t, "windows", "use held\nexport fn f(n ∈ 0..100) (Int) {\n    var a := array { n : _ ∈ 0..9 }\n    a[9] := 0\n    held."+f+"(a)\n}\n", lib)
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
