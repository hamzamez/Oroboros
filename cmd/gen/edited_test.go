package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// THE STORE CHANGES NO ANSWER ACROSS AN EDIT: a text compiled after another through one store is refused as it is, or emitted byte for byte as it is, with none. Each edit here is one a key that
// forgot too much would not see: another language's store held a function's callees as a set, and half_off(shipping(p)) changed to shipping(half_off(p)) still answered as before the edit
// (the book session's lessons-2026-12-24 §5, hamza: "we should also beware of this").
func TestTheStoreAnswersAsACompileFromNothing(t *testing.T) {
	const text = `fn shipping(p ∈ 0..1000) (0..1012) { p + 12 }
fn half_off(p ∈ 0..1012) (0..1020) { p / 2 }
fn total(p ∈ 0..1000) (r ∈ Int) ensure 2 * r <= p + 12 { half_off(shipping(p)) }
export fn a(p ∈ 0..1000) (Int) { total(p) }
export fn b(p ∈ 0..500) (Int) { total(p) + total(p + 1) }
`
	edit := func(what ...string) string {
		out := strings.NewReplacer(what...).Replace(text)
		if out == text {
			t.Fatalf("no edit: %q", what)
		}
		return out
	}
	edits := map[string]string{
		"two calls swapped":                 edit("half_off(shipping(p)) }", "shipping(half_off(p)) }"),
		"two bodies swapped":                edit("{ p + 12 }", "{ p / 2 }", "{ p / 2 }", "{ p + 12 }"),
		"a constant":                        edit("{ p + 12 }", "{ p + 11 }"),
		"a claim's constant":                edit("ensure 2 * r <= p + 12", "ensure 2 * r <= p + 11"),
		"a parameter's set, said of a call": edit("fn a(p ∈ 0..1000)", "fn a(p ∈ 0..999)"),
		"a line above":                      "// a comment\n\n" + text,
	}
	defer func(was bool) { ir.NoCache = was }(ir.NoCache)
	answer := func(src string, stored bool) string {
		ir.NoCache = !stored
		out, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		if err != nil {
			return "refused: " + err.Error()
		}
		return out
	}
	differ := func() (out []string) {
		for what, src := range edits {
			alone := answer(src, false)
			t.Setenv("ORO_CACHE_DIR", t.TempDir())
			answer(text, true)
			if answer(src, true) != alone {
				out = append(out, what)
			}
			if answer(text, true) != answer(text, false) {
				out = append(out, what+", and back")
			}
		}
		return out
	}
	if answer(edits["two calls swapped"], false) == answer(text, false) || !strings.HasPrefix(answer(edits["two calls swapped"], false), "refused: ") {
		t.Fatal("the swapped calls are to be refused, or this asks nothing")
	}
	if d := differ(); len(d) > 0 {
		t.Errorf("through the store another answer: %s", strings.Join(d, "; "))
	}
	if !planted.Due(t) {
		return
	}
	defer func() { ir.PlantVerdictOfASet = false }()
	ir.PlantVerdictOfASet = true
	if d := strings.Join(differ(), "; "); !strings.Contains(d, "two calls swapped") {
		t.Errorf("planted, a key of what is called in no order, and the store answers right of the swapped calls: %q", d)
	}
}
