package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

const (
	heldHead = "use result\nfn half(n ∈ 0..9) (result.Result(Int, Int)) { if n % 2 == 0 { result.'ok(n / 2) } else { result.'err(n) } }\n" +
		"set P = record { r ∈ result.Result(Int, Int), k ∈ Int }\n"
	heldOwed = "of a relevant type"
)

// A FAILURE THAT IS HELD IS USED (held-failures-2026-12-22, ADR 0262): one put in a `var`, a pair, a record or a table is asked for as one bound to a name is. A `var` is the names of its versions, so what a store wrote is
// read on every path before the next store or the end of the block.
func TestAFailureHeldIsUsed(t *testing.T) {
	planted.Beside(t)
	of := func(pre, body string) string {
		return heldHead + pre + "export fn f(n ∈ 0..9) (Int) {\n    " + body + "\n}\n"
	}
	const (
		look  = "(case r { result.'ok(v) -> v; result.'err(e) -> e })"
		lookP = "(case p.r { result.'ok(v) -> v; result.'err(e) -> e })"
		rec   = "p = record { r : half(n), k : 1 }\n    "
		g3    = "fn g(p ∈ P inout) { p.r := half(3) }\n"
	)
	rounds := func(body string) string {
		return of("", "var r := half(0)\n    loop i = 0 { i >= n -> "+look+"; else -> { "+body+"; again(i + 1) } }")
	}
	overEach := strings.Replace(rounds("r := half(i)"), "loop", "ignore(r)\n    loop", 1) // only the round's own store is lost
	over := of("", "var r := half(n)\n    r := half(3)\n    "+look)
	pair := of("", "p = (half(n), 1)\n    0")
	overridden := of("", rec+"q = p with { r : half(2) }\n    case q.r { result.'ok(v) -> v; result.'err(e) -> e }")
	early := of("", "var r := half(n)\n    g = fn() { "+look+" }\n    r := half(3)\n    g()")
	verdicts(t, []struct{ what, src, why string }{
		{"never read", of("", "var r := half(n)\n    0"), "r holds the result of half, a value " + heldOwed},
		{"written over", over, "line 5: r holds"},
		{"read on one path", of("", "var r := half(n)\n    if n > 3 { "+look+" } else { 0 }"), heldOwed},
		{"written over each round", overEach, heldOwed},
		{"the first kept", rounds("case r { result.'ok(v) -> { r := half(i) }; result.'err(e) -> () }"), ""},
		{"read", of("", "var r := half(n)\n    "+look), ""},
		{"discarded, then written over", of("", "var r := half(n)\n    ignore(r)\n    r := half(3)\n    "+look), ""},
		{"a path that gives up", of("", "var r := half(n)\n    if n > 3 { abandon(\"no\") } else { "+look+" }"), ""},
		{"read out of a `var` and dropped", of("", "var r := half(n)\n    if n > 3 { ignore(r); r := half(2) } else { () }\n    x = r\n    0"), heldOwed},

		{"a pair", pair, heldOwed},
		{"a record", of("", rec+"0"), heldOwed},
		{"a record, the other read", of("", rec+"p.k"), "the binder p.r is not used on every path"},
		{"a record, its failure read", of("", rec+lookP+" + p.k"), ""},
		{"a record overridden", overridden, heldOwed},
		{"a record overridden elsewhere", of("", rec+"q = p with { k : 2 }\n    case q.r { result.'ok(v) -> v; result.'err(e) -> e }"), ""},
		{"a record in a `var`, the other written", of("", "var "+strings.Replace(rec, "=", ":=", 1)+"p.k := 5\n    p.k"), "p.r holds"},
		{"a record in a `var`, looked at first", of("", "var "+strings.Replace(rec, "=", ":=", 1)+"x = "+lookP+"\n    p.r := half(2)\n    x + "+lookP), ""},
		{"a loop's record", of("", "loop i = 0, p = record { r : half(n), k : 1 } { i >= 3 -> p.k; else -> again(i + 1, p) }"), heldOwed},
		{"a table", of("", "t = alloc(array { half(k) : k ∈ 0..9 })\n    0"), heldOwed},
		{"a table, read", of("", "t = alloc(array { half(k) : k ∈ 0..9 })\n    case t[n] { result.'ok(v) -> v; result.'err(e) -> e }"), ""},
		{"a table in a `var`", of("", "var b := array { half(k) : k ∈ 0..9 }\n    b[1] := half(2)\n    0"), "b holds a value " + heldOwed},

		{"lent, and written over there", of(g3, "var "+strings.Replace(rec, "=", ":=", 1)+"g(p)\n    p.k + "+lookP), heldOwed},
		{"lent, and read there first", of("fn g(p ∈ P inout) { case p.r { result.'ok(v) -> { p.r := half(3) }; result.'err(e) -> () } }\n", "var "+strings.Replace(rec, "=", ":=", 1)+"g(p)\n    p.k + "+lookP), ""},
		{"a function writes it over", of("", "var r := half(n)\n    g = fn() { r := half(3) }\n    g()\n    "+look), heldOwed},
		{"read, then a function writes it", of("", "var r := half(n)\n    g = fn() { r := half(3) }\n    a = "+look+"\n    g()\n    a + "+look), ""},
		{"a function reads it, too late", early, heldOwed},
		{"a function reads each", of("", "var r := half(n)\n    g = fn() { "+look+" }\n    a = g()\n    r := half(3)\n    a + g()"), ""},
	})
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name string
		p    *bool
		src  string
	}{{"PlantHeldUnasked", &eval.PlantHeldUnasked, over}, {"PlantProductOwesNothing", &eval.PlantProductOwesNothing, pair}, {"PlantRoundUnasked", &eval.PlantRoundUnasked, overEach},
		{"PlantStoreKeeps", &eval.PlantStoreKeeps, over}, {"PlantOverrideReads", &eval.PlantOverrideReads, overridden}, {"PlantFunctionWhereWritten", &eval.PlantFunctionWhereWritten, early}} {
		*c.p = true
		err := logicGen(t, c.src)
		*c.p = false
		if err != nil {
			t.Errorf("with %s the failure should be dropped in silence: %v", c.name, err)
		}
	}
}
