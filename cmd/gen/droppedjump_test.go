package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// A FAILURE DROPPED BEFORE A JUMP (errors.md §7.1, ADR 0043; specj-2026-12-12). A relevant value is used on every path, and a path that
// goes round ends, for a variable bound inside the round, at the jump. Both halves had been lost: every jump counted as a use, and a
// loop's tail checked its binders nowhere, so a program that wrote a file each round and looked at none of the results compiled.
func TestAFailureDroppedBeforeAJump(t *testing.T) {
	const head = "use os\nuse result\nuse io\nexport fn f(p ∈ String, c ∈ Bool, n ∈ 0..9) (Int) { "
	const write = "os.WriteFile(p, array { i })"
	const look = "case r { result.'ok(u) -> 1; result.'err(e) -> 2 }"
	tail, jump, loop := &eval.PlantTailBindsUnread, &eval.PlantAgainUses, &eval.PlantLoopVariableUnowed
	for _, c := range []struct {
		name, body, want string
		plants           []*bool
	}{
		{"a statement", "loop i = 0 { i >= n -> 0; else -> { " + write + "; again(i + 1) } }", "it is discarded", []*bool{tail, jump}},
		{"a binder", "loop i = 0 { i >= n -> 0; else -> { r = " + write + "; again(i + 1) } }", "the binder r is not used on every path",
			[]*bool{tail, jump}},
		{"used on the other path", "loop i = 0 { i >= n -> 0; else -> { r = " + write + "; if c { again(i + 1) } else { " + look + " } } }",
			"the binder r is not used on every path", []*bool{tail, jump}},
		{"ignored", "loop i = 0 { i >= n -> 0; else -> { ignore(" + write + "); again(i + 1) } }", "", nil},
		{"bound outside, used at the exit", "r = os.WriteFile(p, array { 1 }); loop i = 0 { i >= n -> " + look + "; else -> again(i + 1) }", "", nil},
		{"bound outside, not used at the exit", "r = os.WriteFile(p, array { 1 }); loop i = 0 { i >= n -> 0; else -> again(i + 1) }",
			"the binder r is not used on every path", nil},
		{"a function", "loop i = 0 { i >= n -> 0; else -> { io.print_line; again(i + 1) } }", "a statement's value is a function", []*bool{tail}},
		{"a loop variable", "loop r = os.WriteFile(p, array { 1 }), i = 0 { i >= n -> 0; else -> again(" + write + ", i + 1) }",
			"the binder r is not used on every path", []*bool{loop}},
		{"a loop variable at a jump", "loop r = result.'ok(()), i = 0 { i >= n -> " + look + "; else -> again(" + write + ", i + 1) }",
			"the binder r is not used on every path", []*bool{loop}},
		{"a loop variable looked at each round", "loop r = " + "os.WriteFile(p, array { 1 }), i = 0 { i >= n -> " + look +
			"; else -> case r { result.'ok(u) -> again(" + write + ", i + 1); result.'err(e) -> 3 } }", "", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			gen := func() error {
				_, err := surfaceGen(t, "go", map[string]string{"p.oro": head + c.body + " }\n"})
				return err
			}
			if err := gen(); c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
				t.Fatalf("want %q, got %v", c.want, err)
			}
			for _, p := range c.plants {
				*p = true
				err := gen()
				*p = false
				if err != nil && strings.Contains(err.Error(), c.want) {
					t.Errorf("with the fault the same refusal: %v", err)
				}
			}
		})
	}
}
