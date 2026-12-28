package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A PURE FUNCTION'S TABLE ASKED FOR IN AN ARM IS THE ONE ASKED FOR OUT OF IT (ir/prove.go, twinsOf; laws-2026-12-28). An order by
// a number and then by a text compares the texts in an arm, where the numbers are equal, and the library's sort refused it for no order.
func TestAnOrderByANumberAndThenByAText(t *testing.T) {
	planted.Beside(t)
	over := func(claim string) string {
		return "use order\n" +
			"fn c(s, n) { order.then(order.key(fn(i) { n[i] }), fn(i, j) { order.compare_strings(s[i], s[j]) }) }\n" +
			"export fn f(s ∈ Array(String), n ∈ Array(0..9), u ∈ Nat, v ∈ Nat, w ∈ Nat) (Int) where len(s) == len(n) && u < len(s) && v < len(s) && w < len(s) {\n" +
			"    assert " + claim + "\n    1\n}\n"
	}
	turned := lawCase{"one way is the other turned round", over("c(s, n)(u, v) == -c(s, n)(v, u)"), ""}
	// the bytes of one text are given to a host in two arms, neither on the way to the other
	arm := func(c string) string { return "if " + c + " { bytes.Equal(g, utf8_encode(s)) } else { false }" }
	twoArms := func(set string) string {
		return "use go/bytes\nexport fn f(g ∈ Array(0..255), s ∈ String, p ∈ Bool, q ∈ Bool) (Bool) {\n    a = " + arm("p") + "\n    b = " + arm("q") + "\n" + set + "    a && b\n}\n"
	}
	bytes := lawCase{"the bytes of one text in two arms", twoArms(""), ""}
	for _, c := range []lawCase{
		turned, bytes,
		{"and it follows on", over("c(s, n)(u, v) <= 0 && c(s, n)(v, w) <= 0 ⇒ c(s, n)(u, w) <= 0"), ""},
		{"the whole sort", "use order\nuse sort\nexport fn f(s ∈ Array(String), n ∈ Array(0..9)) (Array(Int)) where len(s) == len(n) {\n" +
			"    sort.by(array { i : i ∈ 0..len(s) - 1 }, order.then(order.key(fn(i) { n[i] }), fn(i, j) { order.compare_strings(s[i], s[j]) }))\n}\n", ""},
		{"both ways are not the same", over("c(s, n)(u, v) == c(s, n)(v, u)"), "does not follow at its point"},
		{"no two are equal", over("u != v ⇒ c(s, n)(u, v) != 0"), "does not follow at its point"},
		{"the text alone does not say it", over("order.compare_strings(s[u], s[v]) <= 0 ⇒ c(s, n)(u, v) <= 0"), "does not follow at its point"},
		{"nor of three with one turned", over("c(s, n)(u, v) <= 0 && c(s, n)(w, v) <= 0 ⇒ c(s, n)(u, w) <= 0"), "does not follow at its point"},
	} {
		if e := c.asked(t); e != "" {
			t.Error(e)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		on   *bool
		what string
		c    lawCase
	}{
		{&ir.PlantAnswerNamedApart, "with the texts of two arms two", turned},
		{&ir.PlantTwinsFactsLost, "with what is known of a twin lost", bytes},
	} {
		*p.on = true
		if p.c.asked(t) == "" {
			t.Errorf("%s, %s is proven all the same", p.what, p.c.name)
		}
		*p.on = false
	}
}
