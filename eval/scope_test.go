package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A TARGET MODULE'S OWN NAME THE ROOT GIVES AS ANOTHER SYMBOL IS REFUSED BARE (ADR 0218): a target's module and its
// root are open, glued from fragments and layers, so a bare `decimal` in a module that defines one, beside the root's
// `decimal` (an operator ρ chooses), would be rebound in silence by either declaration a fragment adds or drops. Written by
// a `use` of the module it is that module's. A program's module is one file and its outer scope the language's, so there the
// nearest binder wins (the book's own-decimal.oro, ADR 0161), and LLVM's `lang` names its `release` bare because the root's
// is realized as `lang.release`, one symbol. THE PLANTED FAULT: nearest-wins, under which the bare use is the module's.
func TestATargetModulesOwnNameTheRootGivesIsRefused(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go/tq.oro", `module tq {
    pub fn decimal(x ∈ 0..9) (String) { "digit" }
    pub fn f(x ∈ 0..9) (String) { decimal(x) }
}
`)
	write("main.oro", `use tq
use go/fmt

export fn main() {
    fmt.Println(tq.f(5))
}
`)
	src, reason := filepath.Join(dir, "main.oro"), "a bare decimal in tq is given by two scopes on its chain, tq.decimal and the target's own decimal"
	if _, err := compileWith("go", src, "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("%v; want %q", err, reason)
	}
	core.PlantNearestWins = true
	_, err := compileWith("go", src, "", "gen", false, nil)
	core.PlantNearestWins = false
	if err != nil {
		t.Errorf("PlantNearestWins: %v, so this test cannot see it", err)
	}
	if _, err := compileWith("windows", "../examples/big/limbs.oro", "", "limb", false, nil); err != nil {
		t.Errorf("limbs on windows, whose lang names its release bare, the root's realized as lang.release: %v", err)
	}
}
