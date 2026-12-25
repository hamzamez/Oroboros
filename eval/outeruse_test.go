package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A `use` IS READ INSIDE (theories.md §3.4; hamza, 2026-12-25): `use p as a` says that a is p, and what is said in a module is said in those inside it, a set, a
// function, a claim and what another import of theirs brings. An alias two scopes give as two paths is refused where it is written, and not where it is not.
func TestAUseIsReadInside(t *testing.T) {
	compile := func(inner, more string) error {
		t.Helper()
		dir := t.TempDir()
		for name, text := range map[string]string{
			"go/uq.oro": "module uq {\n    pub set Small = 0..9\n    pub fn twice(x ∈ 0..9) (0..18) { x + x }\n    pub fn least(x ∈ Int) (Bool) { x >= 3 }\n}\n" +
				"module ur {\n    pub set Small = 0..5\n    pub fn twice(x ∈ 0..9) (0..18) { x }\n}\n",
			"go/um.oro": "module um {\n    use uq as w\n    use go/fmt\n    pub fn own(x ∈ 0..9) (0..18) { w.twice(x) }\n" + more + "}\n" +
				"module um/k {\n" + inner + "}\n",
			"main.oro": "use um/k\nuse go/fmt\nexport fn main() {\n    fmt.Println(k.f(5))\n}\n",
		} {
			p := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		_, err := compileWith("go", filepath.Join(dir, "main.oro"), "", "gen", false, nil)
		return err
	}
	const two = "w, written in um/k, is given by two `use`s on its chain, of ur and of uq"
	function := "    pub fn f(x ∈ 0..9) (0..18) { w.twice(x) }\n"
	for _, c := range []struct{ what, inner, more, refused string }{
		{"a function's", function, "", ""},
		{"a set's", "    pub fn f(x ∈ w.Small) (w.Small) { x }\n", "", ""},
		{"a claim's", "    pub fn f(x ∈ 0..9) (Int) where w.least(x) { x }\n", "", ""},
		{"a host's declaration's claim", "    pub fn f(x ∈ 0..9) (Int) pure where w.least(x) { host expr \"${x}\" }\n", "", ""},
		{"and its module's own, bare", "    fn most(x ∈ Int) (Bool) { x <= 8 }\n    pub fn f(x ∈ 0..9) (Int) pure where most(x) { host expr \"${x}\" }\n", "", ""},
		{"a false one", "    pub fn f(x ∈ 0..9) (Int) pure where w.least(x - 3) { host expr \"${x}\" }\n", "", "requires uq.least(x - 3), which is false, with x = 5"},
		{"a host's", "    pub fn f(x ∈ 0..9) (Int) { fmt.Println(x); x }\n", "", ""},
		{"a host's declaration's set", "    pub fn f(x ∈ w.Small) (Int) pure { host expr \"${x}\" }\n", "", ""},
		{"what the inner module binds is its own", "    pub fn f(w ∈ 0..9) (0..9) { w }\n", "", ""},
		{"one path written twice is one", "    use uq as w\n" + function, "", ""},
		{"two paths", "    use ur as w\n" + function, "", two},
		{"two paths, by a set", "    use ur as w\n    pub fn f(x ∈ w.Small) (Int) pure { host expr \"${x}\" }\n", "", two},
		{"two paths and neither written", "    use ur as w\n    pub fn f(x ∈ 0..9) (0..9) { x }\n", "", ""},
		{"it goes in and not out", "    use ur as v\n    pub fn f(x ∈ 0..9) (0..18) { um.own(x) }\n    use um\n", "    pub fn g(x ∈ 0..9) (0..18) { v.twice(x) }\n    pub fn h(x ∈ 0..9) (0..18) { g(x) }\n", "v is not imported"},
	} {
		if err := compile(c.inner, c.more); (err == nil) != (c.refused == "") || err != nil && !strings.Contains(err.Error(), c.refused) {
			t.Errorf("%s: %v; want %q", c.what, err, c.refused)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantUseIsItsModulesOwn = true
	if err := compile(function, ""); err == nil || !strings.Contains(err.Error(), "w is not imported") {
		t.Errorf("PlantUseIsItsModulesOwn: want the function refused, got %v", err)
	}
	emit.PlantUseIsItsModulesOwn = false
	emit.PlantClaimNamesNoDefinition = true
	if err := compile("    pub fn f(x ∈ 0..9) (Int) pure where w.least(x) { host expr \"${x}\" }\n", ""); err == nil || !strings.Contains(err.Error(), "w.least is not bound") {
		t.Errorf("PlantClaimNamesNoDefinition: want the claim's name unbound, got %v", err)
	}
	emit.PlantClaimNamesNoDefinition = false
	emit.PlantNearestUseWins = true
	if err := compile("    use ur as w\n"+function, ""); err != nil {
		t.Errorf("PlantNearestUseWins: want the nearest taken in silence, got %v", err)
	}
	emit.PlantNearestUseWins = false
}
