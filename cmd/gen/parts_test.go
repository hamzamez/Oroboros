package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CHOICE OF PARTS OF TABLES IS A PART OF THE CHOICE (eval/join.go, segments; arms-2026-12-23): (c ? a[l:h] : b[m:k]) = (c ? a : b)[(c ? l : m) : (c ? h : k)], a table
// whole a part of itself. What is known of its length, its elements and its indices is asked beside what is not true of them.
func TestAChoiceOfSegmentsIsASegmentOfTheChoice(t *testing.T) {
	planted.Beside(t)
	first := func(q, set, where, rest string) string {
		return "export fn f(q ∈ " + q + ", d ∈ Array(0..255)) (" + set + ")" + where + " { t = if q < len(d) { d[0:q] } else { d }; " + rest + " }\n"
	}
	squares := func(part, most string) string {
		return "fn need(t ∈ Array(0.." + most + ")) (Int) { len(t) }\nexport fn f(n ∈ 0..8) (Int) { b = array { i * i : i ∈ 0..8 }; need(" + part + ") }\n"
	}
	atMost := first("0..100", "Int", "", "len(t)")
	fifth := first("0..100", "0..255", " where 10 < len(d)", "t[5]")
	logicAsk(t, []logicCase{
		{"at most the first q", atMost, ""},
		{"no more than q", first("0..100", "r ∈ Int", " ensure r <= q && r <= len(d)", "len(t)"), ""},
		{"no more than 50", first("0..100", "r ∈ Int", " ensure r <= 50", "len(t)"), "does not establish its `ensure`"},
		{"an index of both", first("6..100", "0..255", " where 10 < len(d)", "t[5]"), ""},
		{"an index of one", fifth, "t[5] is an indexing, and 5 < len(t) does not follow"},
		{"two parts", "export fn f(q ∈ 0..100, d ∈ Array(0..255), b ∈ Bool) (Int) where q < len(d) { t = if b { d[0:q] } else { d[q:len(d)] }; len(t) }\n", ""},
		{"parts of two tables", "export fn f(d ∈ Array(0..255), e ∈ Array(0..9), b ∈ Bool) (0..255) where 3 < len(d) && 4 < len(e) { t = if b { d[1:4] } else { e[2:5] }; t[2] }\n", ""},
		{"an index past them", "export fn f(d ∈ Array(0..255), e ∈ Array(0..9), b ∈ Bool) (0..255) where 3 < len(d) && 4 < len(e) { t = if b { d[1:4] } else { e[2:5] }; t[3] }\n", "t[3] is an indexing"},
		{"a part and a number", "export fn f(d ∈ Array(0..255), b ∈ Bool) (Int) where 3 < len(d) { t = if b { d[1:4] } else { 3 }; 1 }\n", "one arm of a choice gives a table and another"},
		{"a part of a table of squares", squares("b[0:n]", "64"), ""},
		{"a choice of its parts", squares("if n > 4 { b[1:n] } else { b }", "64"), ""},
		{"a part with a large one", squares("b[0:n]", "48"), "need's parameter t is in Array(0..48), which is not proven here"},
	})
	logicPlanted(t, &eval.PlantSegmentsUnjoined, "with no part joined", atMost, "one arm of a choice gives a table and another a table: no set holds both")
	logicPlanted(t, &eval.PlantSegmentUnnamed, "with a part said by what it is", fifth, "a segment[5] is an indexing")
	logicPlanted(t, &eval.PlantPartHeldByOffset, "with what a part holds asked by its offset", squares("b[0:n]", "64"), "is not proven here")
}

// A LOOP GOES ON WITH A PART OF ITS TABLE (eval/part.go): its table and two ends are its variables, a part of a part one part, so `again(s[1:len(s)])` changes a number.
func TestALoopGoesOnWithAPartOfItsTable(t *testing.T) {
	planted.Beside(t)
	const sum = "export fn f(t ∈ Array(0..255)) (Int) { loop s = t, n = 0 { len(s) == 0 || n > 999 -> n; else -> again(s[1:len(s)], n + s[0]) } }\n"
	logicAsk(t, []logicCase{
		{"the rest", sum, ""},
		{"the rest of what may be empty", "export fn f(t ∈ Array(0..255)) (Int) { loop s = t, n = 0 { n > 9 -> n; else -> again(s[1:len(s)], n + 1) } }\n", "is a segment, a part of its table"},
		{"another table, whole", "export fn f(t ∈ Array(0..255), u ∈ Array(0..255)) (Int) { loop s = t, n = 0 { len(s) == 0 || n > 99 -> n; else -> again(if n % 2 == 0 { u } else { s[1:len(s)] }, n + 1) } }\n", ""},
		{"both ends", "export fn f(t ∈ Array(0..255)) (Bool) { loop s = t { len(s) <= 1 -> true; s[0] != s[len(s) - 1] -> false; else -> again(s[1:len(s) - 1]) } }\n", ""},
		{"both ends of what may be one", "export fn f(t ∈ Array(0..255)) (Bool) { loop s = t { len(s) == 0 -> true; s[0] != s[len(s) - 1] -> false; else -> again(s[1:len(s) - 1]) } }\n", "is a segment, a part of its table"},
		{"two of them", "export fn f(a ∈ Array(0..255), b ∈ Array(0..255)) (Int) { loop s = a, t = b, n = 0 { len(s) == 0 || len(t) == 0 || n > 999 -> n + len(s) - len(t); else -> if s[0] <= t[0] { again(s[1:len(s)], t, n + 1) } else { again(s, t[1:len(t)], n + 1) } } }\n", ""},
		{"a scan of the rest", "export fn f(t ∈ Array(0..255)) (Int) { loop s = t, n = 0 { len(s) == 0 || n > 999 -> n; else -> { k = loop i = 0 { i >= len(s) -> i; s[i] != s[0] -> i; else -> again(i + 1) }; again(s[k:len(s)], n + 1) } } }\n", ""},
		{"what a loop leaves with", "export fn f(t ∈ Array(0..255)) (Int) { r = loop s = t { len(s) == 0 || s[0] > 9 -> s; else -> again(s[1:len(s)]) }; if len(r) > 0 { r[len(r) - 1] } else { 0 } }\n", ""},
		{"a table of another kind", "export fn f(t ∈ Array(0..255)) (Int) { loop s = t, n = 0 { len(s) == 0 || n > 99 -> n; else -> again(n, n + 1) } }\n", "a loop's"},
	})
	logicPlanted(t, &eval.PlantPartOfPartNested, "with a part of a part one of the other", sum, "a loop's state is")
	logicPlanted(t, &eval.PlantLoopPartsShut, "with a part carried as one value", sum, "a loop's state is")
}
