package emit

import (
	"testing"
)

// The conditional belongs to the language now, so a target declaring one is an
// error rather than a redundancy.
func TestTargetCannotDeclareTheConditional(t *testing.T) {
	t.Parallel()
	tg, err := LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	if p, ok := tg.Prims.Get("if"); !ok || p.Kind != "cond" {
		t.Errorf("every target should be given `if`, got %+v", p)
	}
	if !coreNames["if"] {
		t.Errorf("if should belong to the language")
	}
	// THE CONNECTIVES ARE NO NAMES (ADR 0160): `&&`, `||` and `!` are D's `if`,
	// so `and`, `or`, `not` and `cond` are a target's or a program's to define
	for _, n := range []string{"and", "or", "not", "cond"} {
		if coreNames[n] {
			t.Errorf("%s should be no name of the language's: J writes the connectives as `if`", n)
		}
	}
	// And no target file declares booleans any more.
	for _, dir := range []string{"go", "js", "java", "windows"} {
		tg, err := LoadTarget("../targets/" + dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		for _, gone := range []string{"true", "false", "logic.and"} {
			if _, ok := tg.Prims.Get(gone); ok {
				t.Errorf("%s still declares %s", dir, gone)
			}
		}
	}
}
