package core

import (
	"strings"
	"testing"
)

// EACH MEMBER'S CLAIMS ARE NUMBERED APART, from its family's and from another member's, and are as many: one asked of push(0..9) is not then taken for push(Int)'s (eval/ledger.go). And a member's
// module is its family's, whatever dots its set has.
func TestAMembersClaimIsItsOwn(t *testing.T) {
	t.Parallel()
	fs, err := ReadEntry("fn f(S, t ∈ Array(S), x ∈ S) (r ∈ S) where len(t) > 0 ensure r == x { assert x == x; x }\nexport fn g(n ∈ 0..9) (Int) { n }\n", "p.oro")
	if err != nil {
		t.Fatal(err)
	}
	r, err := LoadResolved(fs, func(string) ([]Form, bool, error) { return nil, false, nil }, nil)
	if err != nil {
		t.Fatal(err)
	}
	named := func(ty string) []string { return strings.Fields(ty) }
	at := FamilyAt(r.Sigs["f"], named)
	if len(at) != 1 || at[0] != 0 {
		t.Fatalf("the sets of f's header are its parameters %v, want the first", at)
	}
	seen := map[int64]string{}
	for _, w := range r.Written["f"] {
		seen[w.No] = "f"
	}
	for _, s := range []string{"int 0 9", "go/strings.Replacer"} {
		n := AtSets("f", []string{s})
		r.AddMember("f", n, at, map[string]string{"S": s}, func(ty string) string { return strings.ReplaceAll(ty, "S", s) }, func(t *Term) *Term { return t })
		if len(r.Written[n]) != len(r.Written["f"]) || len(r.Written[n]) < 5 {
			t.Errorf("%s has %d claims and f %d", n, len(r.Written[n]), len(r.Written["f"]))
		}
		for _, w := range r.Written[n] {
			if seen[w.No] != "" {
				t.Errorf("%s's claim %d is %s's too", n, w.No, seen[w.No])
			}
			seen[w.No] = n
		}
		if len(r.Sigs[n].Params) != 2 || r.Sigs[n].Params[0].Type != "array "+s || strings.LastIndexByte(n, '.') >= 0 {
			t.Errorf("%s: %v", n, r.Sigs[n].Params)
		}
	}
	if got := ShowName(AtSets("f", []string{"go/strings.Replacer"})); !strings.HasPrefix(got, "f(") || !strings.HasSuffix(got, ".Replacer)") {
		t.Errorf("shown as %s", got)
	}
}
