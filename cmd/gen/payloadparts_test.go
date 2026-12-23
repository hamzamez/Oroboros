package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A PAYLOAD OF SEVERAL PARTS IS THE VARIANT'S PARAMETER (payloadparts-2026-12-23), as a payload of a range is (ADR 0247): 'at((Int, Int)) is 'at(P) at P = Int × Int, so a
// pair, a record, a table, a map, () and another variant's instance are carried as Option carries one, each decided under its tag. A set that mentions itself in a
// payload is refused still, directly or through another. THE PLANTED FAULT: PlantPayloadPartsRefused, the payload refused as before.
func TestAPayloadOfSeveralPartsIsTheVariantsParameter(t *testing.T) {
	planted.Beside(t)
	in := func(set, made, arm, body string) string {
		return "set M = " + set + "\nfn mk(n ∈ 0..9) (M) { if n > 3 { " + made + " } else { 'no } }\nexport fn f(n ∈ 0..9) (Int) { case mk(n) { " + arm + " -> " + body + "; 'no -> 0 } }"
	}
	pair := in("'at((Int, Int)) ∪ 'no", "'at((n, 2))", "'at(p)", "p[0] + p[1]")
	logicAsk(t, []logicCase{
		{"a pair", pair, ""},
		{"a pair, one part of another set", in("'at((Int, Int)) ∪ 'no", "'at((n, \"a\"))", "'at(p)", "p[0]"), "Int is required here"},
		{"a pair, one part unread", in("'at((Int, Int)) ∪ 'no", "'at((\"a\", n))", "'at(p)", "p[1]"), "Int is required here"},
		{"a pair of ranges", in("'at((0..9, 0..5)) ∪ 'no", "'at((n, 5))", "'at(p)", "p[1]"), ""},
		{"a pair of ranges, one false", in("'at((0..9, 0..5)) ∪ 'no", "'at((n, 6))", "'at(p)", "p[1]"), "does not establish that its result is in M"},
		{"a record", in("'at(record { x ∈ Int, y ∈ String }) ∪ 'no", "'at(record { x : n, y : \"a\" })", "'at(p)", "p.x"), ""},
		{"a record, a field of another set", in("'at(record { x ∈ Int, y ∈ String }) ∪ 'no", "'at(record { x : n, y : 3 })", "'at(p)", "p.x"), "String is required here"},
		{"a table", in("'data(Array(Int)) ∪ 'no", "'data(array { n, 2, 3 })", "'data(t)", "len(t)"), ""},
		{"a table of another set", in("'data(Array(Int)) ∪ 'no", "'data(array { \"a\", \"b\" })", "'data(t)", "t[0]"), "Int"},
		{"a table of bytes", in("'data(Array(0..255)) ∪ 'no", "'data(array { n, 255 })", "'data(t)", "len(t)"), ""},
		{"a table of bytes, one false", in("'data(Array(0..255)) ∪ 'no", "'data(array { n, 256 })", "'data(t)", "len(t)"), "does not establish that its result is in M"},
		{"a map", in("'names(Map(Int, Int)) ∪ 'no", "'names(map { 1 : n })", "'names(m)", "len(m)"), ""},
		{"the unit", in("'done(()) ∪ 'no", "'done(())", "'done(u)", "1"), ""},
		{"another variant", in("'maybe(Option(Int)) ∪ 'no", "'maybe('some(n))", "'maybe(o)", "case o { 'some(x) -> x; 'none -> 1 }"), ""},
		{"another variant, its payload of another set", in("'maybe(Option(Int)) ∪ 'no", "'maybe('some(\"a\"))", "'maybe(o)", "case o { 'some(x) -> 2; 'none -> 1 }"), "Int is required here"},
		{"itself", "set L = 'cons((Int, L)) ∪ 'no\nexport fn f(n ∈ 0..9) (Int) { n }", "itself"},
		{"itself in a table", "set L = 'node(Array(L)) ∪ 'no\nexport fn f(n ∈ 0..9) (Int) { n }", "itself"},
		{"through another", "set A = 'a((Int, B)) ∪ 'x\nset B = 'b((Int, A)) ∪ 'y\nexport fn f(n ∈ 0..9) (Int) { n }", "set"},
	})
	if !planted.Due(t) {
		return
	}
	logicPlanted(t, &core.PlantPayloadPartsRefused, "a payload of several parts refused", pair, "a payload of several parts")
}
