package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// A BUFFER'S EARLIER VERSION KEPT PAST A STORE is refused in the program's words (ADR 0205, P3; specj-2026-12-12). A name bound to a
// buffer holds it as it was then, so `c = b; b[0] := 8; c` is the table before the store, which nothing reads and is gone. Where both are
// wanted the store wrote over the one kept: returned, or a choice's value, it reached the program as the IR verifier's W7. A copy,
// `alloc(b)`, is the other table.
func TestAnOldVersionKeptIsSaid(t *testing.T) {
	prog := func(result, body string) (string, error) {
		return surfaceGen(t, "go", map[string]string{"p.oro": "export fn f(n ∈ 1..99) " + result +
			" {\n    var b := array { 0 : _ ∈ 0..n-1 }\n    b[0] := 7\n" + body + "}\n"})
	}
	const both = "    c = b\n    b[0] := 8\n    (b, c)\n"
	if out, err := prog("(Array(Int))", "    c = b\n    b[0] := 8\n    c\n"); err != nil || strings.Contains(out, "= 8") {
		t.Errorf("the table as it was before a store nothing reads: %v\n%s", err, out)
	}
	if _, err := prog("(Array(Int), Array(Int))", strings.Replace(both, "c = b", "c = alloc(b)", 1)); err != nil {
		t.Errorf("the copy and the buffer: %v", err)
	}
	for _, c := range []struct{ result, body string }{
		{"(Array(Int), Array(Int))", both},
		{"(Array(Int))", "    c = b\n    b[0] := 8\n    if b[0] > 7 { c } else { b }\n"},
	} {
		if _, err := prog(c.result, c.body); err == nil || !strings.Contains(err.Error(), "kept here as it was before a later store") {
			t.Errorf("want it refused naming P3, got %v", err)
		}
	}
	ir.PlantOldVersionUnsaid = true
	_, err := prog("(Array(Int), Array(Int))", both)
	ir.PlantOldVersionUnsaid = false
	if err == nil || !strings.Contains(err.Error(), "W7") {
		t.Errorf("unsaid, the refusal is the verifier's, got %v", err)
	}
	// two names of the version before the store
	if _, err := prog("(Array(Int), Array(Int), Array(Int))", "    c = b\n    d = b\n    b[0] := 8\n    (c, d, b)\n"); err == nil || !strings.Contains(err.Error(), "kept here as it was before a later store") {
		t.Errorf("want two names of the version before the store refused naming P3, got %v", err)
	}
	// and one version twice, nothing written after, is one table (ir/oncefrozen.go; TestAVarIsGivenAsOftenAsItIsNamed runs it)
	twice := "    (p, q) = { var c := array { 0 : _ ∈ 0..3 }; loop i = 0 { i >= 4 -> (c, c); else -> { c[i] := n; again(i + 1) } } }\n    p[0] + q[0]\n"
	if _, err := prog("(Int)", twice); err != nil {
		t.Errorf("one buffer given twice: %v", err)
	}
}
