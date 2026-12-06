package emit_test

import (
	"strings"
	"testing"

	"oroboros/eval"
	"oroboros/ir"
)

// THE OLD REFINEMENT LAYER'S RULES, ASKED OF THE COMPILER THAT SHIPS (assessment-2026-12-06 §5 item 3). Each internal test of
// package emit drove the refinement layer (refineGo, Refine) on a program and judged its verdict; the layer retires with the
// reducer, and its programs are asked here of the compiler that ships (compileOn), each verdict the same unless an ADR since
// changed it, said where it did. A fault of the old layer joins the census of faults the shipping path does not reach, or moves
// to where the shipping compiler keeps its rule (emitstaged-2026-12-06).

// verdictCase is a program and what the compiler must say of it: "" accepted, else a refusal naming says.
type verdictCase struct{ what, src, says string }

func verdicts(t *testing.T, cases []verdictCase) {
	t.Helper()
	for _, c := range cases {
		_, err := compileOn(t, "go", c.src)
		switch {
		case c.says == "" && err != nil:
			t.Errorf("%s: want it accepted, got %v", c.what, err)
		case c.says != "" && (err == nil || !strings.Contains(err.Error(), c.says)):
			t.Errorf("%s: want it refused naming %q, got %v", c.what, c.says, err)
		}
	}
}

// frame_test.go: A FALLING COUNTER IS BOUNDED BY ITS START (natnum-2026-11-10), its template run both ways; a counter rising
// past its start refused either way.
func TestAFallingCounterIsBoundedByItsStartStaged(t *testing.T) {
	verdicts(t, []verdictCase{
		{"falling", "export fn f(t ∈ Array(0..255)) (Int) {\n    n = len(t)\n" +
			"    loop l = n - 1, s = 0 { l < 0 -> s; else -> again(l - 1, s + t[l] % 2) }\n}\n", ""},
		{"rising", "export fn f(t ∈ Array(0..255)) (Int) {\n    n = len(t)\n" +
			"    loop l = n - 1, s = 0 { l < 0 -> s; l > n + 5 -> s; else -> again(l + 1, s + t[l] % 2) }\n}\n", "t[l]"},
	})
}

// peel_test.go: THE FIRST ITERATION PEELED, AND THE GUARDS IT NEEDS (refinements.md §5d): d ≥ 1 once k ≥ 1; t[−1] on the first
// iteration refused; a failed conjunction resolved by a later guard; a peeled candidate in scope (the book's finding 193).
func TestPeelingChecksTheFirstIterationStaged(t *testing.T) {
	verdicts(t, []verdictCase{
		{"d ≥ 1 once k ≥ 1", `export fn f(t ∈ Array(0..255), n ∈ 0..100) (Int) where len(t) == n {
    loop k = 0, d = 0, s = 0 {
        k >= n -> s
        k == 0 -> again(k + 1, d + 1, s)
        else -> again(k + 1, d, s + t[d - 1])
    }
}`, ""},
		{"through a failed or", `export fn f(t ∈ Array(0..255), n ∈ 0..100) (Int) where len(t) == n {
    loop k = 0, d = 0, s = 0 {
        k >= n -> s
        k == 0 || d == 7 -> again(k + 1, d + 1, s)
        else -> again(k + 1, d, s + t[d - 1])
    }
}`, ""},
		{"t[−1] on the first iteration", `export fn f(t ∈ Array(0..255), n ∈ 0..100) (Int) where len(t) == n {
    loop k = 0, d = 0, s = 0 { k >= n -> s; else -> again(k + 1, 1, s + t[d - 1]) }
}`, "t["},
		{"a failed conjunction resolved", `export fn f(t ∈ Array(0..255), j ∈ 0..2^62, b ∈ Bool, c ∈ Bool) (Int) {
    if b && j >= len(t) { 0 } else if b { t[j] } else { 0 }
}`, ""},
		{"c resolves nothing", `export fn f(t ∈ Array(0..255), j ∈ 0..2^62, b ∈ Bool, c ∈ Bool) (Int) {
    if b && j >= len(t) { 0 } else if c { t[j] } else { 0 }
}`, "indexing"},
		{"an index running below 0", `export fn f(n ∈ 0..1000, p ∈ Array(0..100)) (Int) where len(p) == 20 {
    var b := array { 0 : i ∈ 0..19 }
    loop k = 19, s = 0 {
        s > 100 -> s + b[0]
        else -> {
            t = s + 1
            b[k] := p[if t > 9 { 9 } else { t }]
            again(k - 1, t)
        }
    }
}`, "0 <= k"},
		{"a name whose value is linear", `export fn f(t ∈ Array(0..255), n ∈ 0..100) (Int) where len(t) == n {
    loop k = 0, d = 0, s = 0 {
        k >= n -> s
        k == 0 -> { e = d + 1; again(k + 1, e, s + t[e - 1]) }
        else -> again(k + 1, d, s + t[d - 1])
    }
}`, ""},
	})
}

// conjunct_test.go: ADDING A TRUE FACT MUST NEVER LOSE A PROOF: each conjunct of a `where` assumed, in any order and nesting;
// and the rule is narrow, a `where` saying nothing of the divisor refused for it.
func TestAConjunctionAssumesEachConjunctStaged(t *testing.T) {
	var cases []verdictCase
	for _, w := range []string{"b != 0", "b != 0 && 0 <= a", "0 <= a && b != 0", "b != 0 && 0 <= a && a < 100",
		"(0 <= a && a < 100) && b != 0"} {
		cases = append(cases, verdictCase{w, "export fn q(a ∈ -2^62..2^62, b ∈ -1000..1000) (Int) where " + w + " { a / b }\n", ""})
	}
	for _, w := range []string{"0 <= a", "0 <= a && a < 100", "0 <= b && 0 <= a"} {
		cases = append(cases, verdictCase{w, "export fn q(a ∈ -2^62..2^62, b ∈ -1000..1000) (Int) where " + w + " { a / b }\n", "b != 0"})
	}
	verdicts(t, cases)
}

// noprop_test.go: AN OBLIGATION IS DISCHARGED, OR THE PROGRAM IS REFUSED (refinements.md §3a): b's cells reach 9 and t has six,
// refused naming the index; under a guard stating the bounds, accepted. (Its other tests are of the old layer's own functions,
// closedComparison and opaqueKey, and retire with it.)
func TestAnIndexOutsideTheFragmentIsRefusedStaged(t *testing.T) {
	prog := func(read string) string {
		return "export fn f(n ∈ 0..100) (Int) {\n    b = {\n        var b := array { 0 : _ ∈ 0..7 }\n" +
			"        loop i = 0 { i >= 8 -> b; else -> { b[i] := (i + n) % 10; again(i + 1) } }\n    }\n" +
			"    t = { var c := array { 0 : _ ∈ 0..5 }; c }\n    " + read + "\n}"
	}
	verdicts(t, []verdictCase{
		{"an index into six that may be 9", prog("t[b[3]]"), "is an indexing"},
		{"under a guard stating its bounds", prog("v = b[3]\n    if 0 <= v && v < len(t) { t[v] } else { 0 }"), ""},
	})
}

// localtab_test.go: A TABLE'S LENGTH IS ITS SIZE, WHATEVER ITS FILL (refinements.md §5b); A LENGTH NAMES NO BINDER OF ITS VALUE:
// two filled tables' lengths kept apart, `k < len(dst)` no bound of a read of src (on Go it had panicked, index 5 of length 2).
func TestATablesLengthIsItsSizeStaged(t *testing.T) {
	prog := func(fill, idx string) string {
		return "export fn f(n ∈ 1..100) (Int) {\n    src = { var s := array { " + fill + " ∈ 0..n+1-1 }; s }\n    src[" + idx + "]\n}"
	}
	two := func(guard string) string {
		return "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n" +
			"    src = { var s := array { 7 : _ ∈ 0..n+1-1 }; s }\n" +
			"    dst = { var d := array { 7 : _ ∈ 0..n+5-1 }; d }\n" +
			"    if k < len(" + guard + ") { src[k] } else { 0 }\n}"
	}
	var cases []verdictCase
	for _, fill := range []string{"0 : _", "7 : _", "i : i"} {
		cases = append(cases, verdictCase{"fill " + fill + ", at n", prog(fill, "n"), ""},
			verdictCase{"fill " + fill + ", one past the end", prog(fill, "n + 1"), "is an indexing"})
	}
	cases = append(cases, verdictCase{"k < len dst bounds no read of src", two("dst"), "src[k] is an indexing"},
		verdictCase{"k < len src", two("src"), ""})
	verdicts(t, cases)
}

// sumrep_test.go: A SUM AT A JOIN POINT IS ITS TAG AND ITS SLOTS (data.md §5.5.5, Theorem R): a slot provable where its tag
// selects it; EX FALSO IS NOT A LICENCE, a live arm's index still checked.
func TestASlotIsProvableWhereItsTagSelectsItStaged(t *testing.T) {
	verdicts(t, []verdictCase{
		{"a table's graph has its number of elements as its length", `export fn f(n ∈ 0..9) (Int) {
    (k, t) = loop i = 0 { i >= n -> (1, array { n, 100, 7 }); else -> again(i + 1) }
    k + t[2]
}`, ""},
		{"a slot's tails joined", `set Found(R) = 'rows(R) ∪ 'nothing
export fn f(n ∈ 0..9) (Int) {
    case loop i = 0 {
        i >= n -> 'rows(array { n, 100, 7 })
        i == 5 -> 'nothing
        else -> again(i + 1)
    } {
        'rows(t) -> t(2)
        'nothing -> 0
    }
}`, ""},
		{"an arm whose tag no exit carries is dead", `set Found(R) = 'at(Int) ∪ 'rows(R) ∪ 'nothing
export fn f(n ∈ 0..9) (Int) {
    case loop i = 0 {
        i > 9 -> 'nothing
        i == n -> 'at(n)
        else -> again(i + 1)
    } {
        'at(v) -> v
        'rows(t) -> t(2)
        'nothing -> 0
    }
}`, ""},
		{"a live arm's index past a two-element table", `set Found(R) = 'at(Int) ∪ 'rows(R) ∪ 'nothing
export fn f(n ∈ 0..9) (Int) {
    case loop i = 0 {
        i > 9 -> 'nothing
        i == n -> 'rows(array { n, 7 })
        else -> again(i + 1)
    } {
        'at(v) -> v
        'rows(t) -> t(2)
        'nothing -> 0
    }
}`, "indexing"},
	})
}

// hexlen_test.go: A PURE CALL'S GUARANTEE HOLDS WHERE ITS TERM IS READ (postconditions.md §5): a buffer sized by EncodedLen holds
// the encoding, by DecodedLen the decoding; half the length is no room to encode into; through a `let`, i < 2·len src indexes
// the buffer and 3·len src does not; DecodedLen is half, not more. In J's buffer form, `hex.Encode` lent the buffer.
// (translation_test.go's merge invariant, i + j − k = mid, is the old layer's internals; on the shipping path the merge is
// examples/logic/merge.oro, proven in the emission baseline.)
func TestAPureCallsGuaranteeHoldsWhereItIsReadStaged(t *testing.T) {
	const head = "use go\nuse go/encoding/hex\n"
	buf := func(size, use string) string {
		return head + "export fn f(src ∈ Array(0..255)) (Array(0..255)) where len(src) <= 1000000 {\n" +
			"    { var b := array { 0 : _ ∈ 0.." + size + "(len(src)) - 1 }; " + use + "; b }\n}\n"
	}
	let := func(size, k string) string {
		return head + "export fn f(src ∈ Array(0..255), i ∈ 0..2^40) (Int) where len(src) <= 1000 && i < " + k + " * len(src) {\n" +
			"    (a, x) = { var b := array { 0 : _ ∈ 0.." + size + "(len(src)) - 1 }; (b, b[i]) }\n    x\n}\n"
	}
	verdicts(t, []verdictCase{
		{"sized by EncodedLen, encoded", buf("hex.EncodedLen", "ignore(hex.Encode(b, src))"), ""},
		{"sized by DecodedLen, decoded", buf("hex.DecodedLen", "{ (n, e) = hex.Decode(b, src); ignore(e) }"), ""},
		{"sized by DecodedLen, encoded", buf("hex.DecodedLen", "ignore(hex.Encode(b, src))"), "Encode"},
		{"i < 2·len src through a let", let("hex.EncodedLen", "2"), ""},
		{"i < 3·len src through a let", let("hex.EncodedLen", "3"), "b[i]"},
		{"DecodedLen is half, not more", let("hex.DecodedLen", "1"), "b[i]"},
	})
}

// variadic_test.go: A HOST PRECONDITION IS DECIDED BY EVALUATION where its goal is closed over literals: strings.NewReplacer's
// even count, of a literal list and of a declared one; a table the prover knows nothing of refused.
func TestAHostPreconditionOnLiteralsIsDecidedStaged(t *testing.T) {
	const head = "use go\nuse go/strings as strings\nexport "
	verdicts(t, []verdictCase{
		{"four", head + "fn f(s ∈ go.bytestring) (`go/strings`.Replacer) { strings.NewReplacer(\"a\", s, \"b\", \"2\") }", ""},
		{"none", head + "fn f() (`go/strings`.Replacer) { strings.NewReplacer() }", ""},
		{"three", head + "fn f(s ∈ go.bytestring) (`go/strings`.Replacer) { strings.NewReplacer(\"a\", s, \"b\") }", "false"},
		{"a table of unknown length", head + "fn f(xs ∈ Array(go.bytestring)) (`go/strings`.Replacer) { strings.NewReplacer(xs...) }", "does not follow"},
		{"a table declared even", head + "fn f(xs ∈ Array(go.bytestring)) (`go/strings`.Replacer) where len(xs) % 2 == 0 {\n    strings.NewReplacer(xs...)\n}", ""},
	})
}

// word_test.go: A TUPLE COMPONENT'S RANGE IS A FACT (mathbits-2026-09-23): Add64's carry chain proven, an unbounded carry-in
// refused; A PRIMITIVE IS APPLIED TO EXACTLY WHAT IT DECLARES, an extra argument refused; A REMAINDER BY A POSITIVE LITERAL BOUNDS
// A PRECONDITION, Div64's hi < y of a high word reduced mod the divisor, and not by a larger one.
func TestATupleComponentsRangeIsAFactStaged(t *testing.T) {
	div := func(h, k string) string {
		return "use go/math/bits as b\nexport fn f(h ∈ 0.." + h + ", l ∈ 0..2^64-1) (0..2^64-1) {\n" +
			"    (q, r) = b.Div64(h % " + k + ", l, 1000000000000000000)\n    q\n}"
	}
	verdicts(t, []verdictCase{
		{"a carry chain", `use go/math/bits as b
export fn f(x ∈ 0..2^64-1, y ∈ 0..2^64-1) (0..1) {
    (s, c) = b.Add64(x, y, 0)
    (s2, c2) = b.Add64(x, y, c)
    c2
}`, ""},
		{"an unbounded carry-in", `use go/math/bits as b
export fn f(x ∈ 0..2^64-1, c ∈ 0..2^64-1) (0..1) {
    (s, o) = b.Add64(x, x, c)
    o
}`, "Add64"},
		{"an extra argument", "use go/strconv\nexport fn t() (go.bytestring) { strconv.Itoa(1, 2) }", "argument"},
		{"exactly applied", "use go\nuse go/strconv\nexport fn t() (go.bytestring) { strconv.Itoa(1) }", ""},
		{"h mod k < k, h in the word", div("1000000", "1000000000000000000"), ""},
		{"h mod k < k, h in U", div("18446744073709551615", "1000000000000000000"), ""},
		{"h mod (k + 1)", div("18446744073709551615", "1000000000000000001"), "Div64"},
	})
}

// recfact_test.go: RECORD FACTS AND READS AS ATOMS (refinements.md §5e): a pair stored as (w + 1, w), or its component 0
// overwritten in the loop, makes src[end − beg] a read of src[−1], refused; a guard on t[0] says nothing of t[1]. (Its sibling
// test is of the old layer's readFacts.) A table of pairs is its columns on the compiler that ships (ADR 0189).
//
// WHAT THIS FOUND (emitstaged-2026-12-06): the (w + 1, w) program compiled, src[−1] and all. A loop's table candidate may speak
// only of what is made before the loop (ir/invariant.go's headed); it was let speak of anything in a region on the way, a later
// loop's results among them, and two such candidates kept beside each other were ⊥, from which every later candidate was kept
// and anything followed: the wrong program proven, and the right one, stored (w, w + 1), refuted. PLANTED:
// ir.PlantHeadedLoopResult lets them in again, and the read of src[−1] compiles.
//
// OWED: the (w, w + 1) program is correct, end − beg = 1, and is refused "does not follow": the old layer's record facts related a
// table of pairs' two components at one index, a candidate over two columns the shipping prover does not make. It had been
// "proven" only by the ⊥ above.
func TestRecordFactsStaged(t *testing.T) {
	spans := func(store, extra string) string {
		return "use go\nexport fn f(n ∈ 1..100, src ∈ Array(0..255)) (Int) where len(src) == n + 1 {\n    sp = {\n" +
			"        var sp := array { (0, 0) : _ ∈ 0..n-1 }\n" +
			"        loop w = 0 { w >= n -> sp; else -> { sp[w] := " + store + extra + "; again(w + 1) } }\n    }\n" +
			"    src[sp[0][1] - sp[0][0]]\n}"
	}
	verdicts(t, []verdictCase{
		{"stored as (w, w + 1), owed", spans("(w, w + 1)", ""), "does not follow"},
		{"stored as (w + 1, w)", spans("(w + 1, w)", ""), "indexing"},
		{"component 0 overwritten", spans("(w, w + 1)", "; sp[0][0] := 9"), "indexing"},
		{"a guard on t[0] bounds no read of t[1]", `use go
export fn f(t ∈ Array(0..2^40), u ∈ Array(0..255)) (Int) where len(u) == 5 {
    if 2 <= len(t) && 0 <= t[0] && t[0] < 5 { u[t[1]] } else { 0 }
}`, "indexing"},
	})
	ir.PlantHeadedLoopResult = true
	defer func() { ir.PlantHeadedLoopResult = false }()
	if _, err := compileOn(t, "go", spans("(w + 1, w)", "")); err != nil {
		t.Errorf("with a later loop's results let into a candidate the read of src[−1] should compile again, so the test sees the rule: %v", err)
	}
}

// length_test.go: A TABLE MADE OF A COUNT IS THAT LONG, the sieve's proof; A STORE KEEPS ITS TABLE'S LENGTH, the threaded sieve's;
// A TABLE WHOSE LENGTH NOTHING STATES PROVES NOTHING, a file's bytes read under a bound of 1000 refused; A READ OF A HOST MAP STAYS
// BEFORE A STORE INTO IT. The host's per-type tables (`go.make_bool`, `go.at_bool`, `go.set_bool`) are gone, their programs the
// language's tables; the `length` declarations the old layer read (lengthContract) are its own and retire with it.
func TestALengthIsWhatMakesItStaged(t *testing.T) {
	verdicts(t, []verdictCase{
		{"a table of a count", "export fn f(n ∈ 0..999) (Bool) {\n    c = { var c := array { false : _ ∈ 0..n-1 }; c }\n" +
			"    loop i = 0 {\n        i >= n -> false\n        c[i] -> true\n        else -> again(i + 1)\n    }\n}", ""},
		{"a store keeps its length", "export fn f(n ∈ 1..999) (Bool) {\n    var c := array { false : _ ∈ 0..n-1 }\n" +
			"    loop i = 0 {\n        i >= n -> c[0]\n        else -> { c[i] := !c[i]; again(i + 1) }\n    }\n}", ""},
		{"a file's bytes under a bound of 1000", "use os\nuse result\nexport fn f(n ∈ 0..999) (Int) {\n    case os.ReadFile(\"f\") {\n" +
			"        result.'ok(c) ->\n            loop i = 0 {\n                i >= n -> 0\n                c[i] != 0 -> 1\n" +
			"                else -> again(i + 1)\n            }\n        result.'err(e) -> 0\n    }\n}", "is an indexing"},
	})
	code, err := compiledCode(t, "go", "use go\nexport fn t(k ∈ go.bytestring) (Int) {\n    m = go.make_map()\n    x = go.at_map(m, k)\n"+
		"    go.set_map(m, k, 5)\n    x\n}")
	if err != nil {
		t.Fatal(err)
	}
	if read, store := strings.Index(code, "v1[v0])"), strings.Index(code, "v1[v0] = 5"); read < 0 || store < 0 || read > store {
		t.Errorf("the read must stay before the store:\n%s", code)
	}
}

// product_test.go: A PRODUCT IS AN ELEMENT TYPE AND NOTHING ELSE (products.md): a table of a product of products refused, a bare
// product parameter refused by name, a tuple inside a tuple result and a map of products refused; as an element, a type. And
// THE STRIDE IS PROVEN FROM THE GUARD, a table of pairs at an entry point read at 2w and 2w + 1 under w < len(sp). (Its
// prodTable test is of the old layer's own function.)
func TestAProductIsAnElementTypeStaged(t *testing.T) {
	verdicts(t, []verdictCase{
		{"a product of products as an element", "export fn f(x ∈ Array((0..9 × 0..9) × 0..9)) (Int) { 0 }", "is not a type"},
		{"a bare product parameter", "export fn f(p ∈ 0..9 × 0..9) (Int) { 0 }", "ELEMENT type"},
		{"a bare product parameter, inside", "fn g(p ∈ 0..9 × 0..9) (Int) { 0 }\nexport fn f(n ∈ 0..9) (Int) { g((n, n)) }", "ELEMENT type"},
		{"a tuple inside a tuple result", "export fn f(n ∈ 0..9) ((0..9 × 0..9) × 0..9) { ((n, n), n) }", "is not a type"},
		{"a map of products", "export fn f(m ∈ Map(Int, 0..9 × 0..9)) (Int) { 0 }", "is not a type"},
		{"a table of pairs", "export fn f(x ∈ Array(0..9 × 0..9)) (Int) { 0 }", ""},
		{"a table of triples", "export fn f(x ∈ Array(0..255 × 0..9 × 0..9)) (Int) { 0 }", ""},
		{"the stride proven from the guard", `export fn f(sp ∈ Array(0..65535 × 0..65535)) (Int) where len(sp) < 1000 {
    loop acc = 0, w = 0 { w >= len(sp) -> acc; else -> again(acc + (sp[w][1] - sp[w][0]), w + 1) }
}`, ""},
	})
}

// table_test.go: AN UNPROVEN INDEX IS REFUSED, the obligation the form's (tables.md §6); and THE WRITE SIDE (ADR 0018): a buffer
// read after a store hands it on is refused, in the compiler that ships as P3 (ADR 0205, a place's contents read as they were
// before a store); a read does not consume; a loop variable that shadows the outer buffer is its own. (Its tests of the target,
// tg.ty, the injected `len` and findAlloc, are the old layer's own functions.)
func TestATablesObligationsStaged(t *testing.T) {
	verdicts(t, []verdictCase{
		{"an unproven index", "export fn f(a ∈ Array(0..255), i ∈ -2^62..2^62) (Int) { a[i] }", "is an indexing"},
		{"a buffer read after a store", "export fn f(n ∈ 3..99) (Int) {\n    b = build(n, fn(c) { c2 = store(c, 0, 1); store(c, 1, c[0]); c2 })\n    b[0]\n}",
			"as they were before a store"},
		{"a read does not consume", "export fn f(n ∈ 3..99) (Int) {\n    b = build(n, fn(c) {\n        loop c = c, i = 0 {\n" +
			"            i >= n -> c\n            c[i] -> again(c, i + 1)\n            else -> again(store(c, i, true), i + 1)\n" +
			"        }\n    })\n    if b[0] { 1 } else { 0 }\n}", ""},
		{"a shadowing loop variable", "fn inner(c, n) { loop c = c, j = 0 { j >= n -> c; else -> again(store(c, j, true), j + 1) } }\n" +
			"export fn f(n ∈ 3..99) (Int) {\n    b = build(n, fn(c) {\n        loop c = c, i = 0 {\n            i >= n -> c\n" +
			"            else -> again(inner(c, n), i + 1)\n        }\n    })\n    if b[0] { 1 } else { 0 }\n}", ""},
	})
}

// uniqueness_test.go: ADR 0020's rules. A declared buffer parameter is linear, written and handed back (entryback_test.go asks
// what it is handed back as); a second name for it, read after a store, refused (P3 on the compiler that ships, ADR 0205); a
// buffer is no element, of a table or a map, and no set at all (ADR 0135). (Its test of ArrayElem and IsBuffer is of core's own
// functions, which stay.) And postcond_test.go's rule, a host's `ensure` discharging an obligation downstream, is
// TestAPureCallsGuaranteeHoldsWhereItIsReadStaged's on the compiler that ships; its tests are of the old layer on hand targets.
func TestABufferParameterIsLinearStaged(t *testing.T) {
	verdicts(t, []verdictCase{
		{"written", "export fn f(w ∈ Array(0..255) linear) () where 4 < len(w) { w[0] := 1 }", ""},
		{"a second name read after a store", "export fn f(w ∈ Array(0..255) linear) (Int) where 4 < len(w) { x = w; w[0] := 1; x[1] }",
			"as they were before a store"},
		{"a table of buffers", "export fn f(x ∈ Array(buffer(Int))) (Int) { 0 }", "is not a type"},
		{"a buffer of buffers", "export fn f(x ∈ buffer(buffer(Int))) (Int) { 0 }", "a buffer is a place, not a set"},
		{"a map of buffers", "export fn f(x ∈ Map(Int, buffer(Int))) (Int) { 0 }", "is not a type"},
		{"a table of tables", "export fn f(x ∈ Array(Array(0..9))) (Int) { 0 }", ""},
		{"a map", "export fn f(x ∈ Map(Int, Int)) (Int) { 0 }", ""},
	})
}

// refine_test.go: a loop's index in bounds for the table that bounds it, the stencil window j + 2 < len a, one past the end and one
// before the start refused, a second table refused unless a `where` relates the lengths, an index under an assumption the
// arithmetic cannot read refused, a loop's guards discharging its bounds and no guard none, a divisor nonzero by a guard or a
// positive bound and refused bare, and strided indices bounded by their guards, one stride past refused. (Its tests of negate and
// scaleTo are the old layer's own functions.) The tables are of bytes, where they were F64 with the host's float addition.
func TestRefinementsVerdictsStaged(t *testing.T) {
	sum := func(guard, read string) string {
		return "export fn f(a ∈ Array(0..255)) (Int) {\n    loop acc = 0, i = 0 { " + guard + " -> acc; else -> again(acc + " + read + ", i + 1) }\n}"
	}
	verdicts(t, []verdictCase{
		{"the loop's own index", sum("i >= len(a)", "a[i]"), ""},
		{"the stencil window", sum("i >= len(a) - 2", "a[i + 2]"), ""},
		{"one past the end", sum("i >= len(a)", "a[i + 1]"), "is an indexing"},
		{"one before the start", sum("i >= len(a)", "a[i - 1]"), "is an indexing"},
		{"a second table", "export fn two(p ∈ Array(0..255), q ∈ Array(0..255)) (Int) {\n" +
			"    loop acc = 0, i = 0 { i >= len(p) -> acc; else -> again(acc + q[i], i + 1) }\n}", "is an indexing"},
		{"a second table under len(p) == len(q)", "export fn two(p ∈ Array(0..255), q ∈ Array(0..255)) (Int) where len(p) == len(q) {\n" +
			"    loop acc = 0, i = 0 { i >= len(p) -> acc; else -> again(acc + q[i], i + 1) }\n}", ""},
		{"an index under len(a) < k · m", "export fn f(a ∈ Array(0..255), k ∈ 0..1000, m ∈ 0..1000) (Int) where len(a) < k * m { a[k] }",
			"is an indexing"},
		{"a loop's guards", "export fn find(a ∈ Array(0..255), k ∈ 0..255) (Int) {\n    loop i = 0 {\n        i >= len(a) -> -1\n" +
			"        a[i] > k -> i\n        else -> again(i + 1)\n    }\n}", ""},
		{"no range guard", "export fn find(a ∈ Array(0..255), k ∈ 0..255) (Int) {\n    loop i = 0 { a[i] > k -> i; else -> again(i + 1) }\n}",
			"is an indexing"},
		{"a guarded divisor", "export fn t(a ∈ -1000..1000, b ∈ -1000..1000) (Int) { if b == 0 { 0 } else { a / b } }", ""},
		{"a positive divisor", "export fn t(a ∈ -1000..1000, b ∈ -1000..1000) (Int) { if b > 0 { a / b } else { 0 } }", ""},
		{"a bare divisor", "export fn t(a ∈ -1000..1000, b ∈ -1000..1000) (Int) { a / b }", "b != 0"},
		// 4k at the guard is past the word for a table near 2^63 long, refused rightly where the old layer did not ask
		{"stride 4", `export fn f(a ∈ Array(0..255)) (Int) where len(a) <= 1000000 {
    loop k = 0, acc = 0 { 4 * k >= len(a) -> acc; else -> again(k + 1, acc + a[4 * k]) }
}`, ""},
		{"stride 4, guard on k", `export fn f(a ∈ Array(0..255), n ∈ 0..1000) (Int) where len(a) == 4 * n {
    loop k = 0, acc = 0 { k >= n -> acc; else -> again(k + 1, acc + a[4 * k]) }
}`, ""},
		{"stride 2, offset 1", `export fn f(a ∈ Array(0..255)) (Int) {
    loop k = 1, acc = 0 { 2 * k + 1 >= len(a) -> acc; else -> again(k + 1, acc + a[2 * k + 1]) }
}`, ""},
		{"one stride past its guard", `export fn f(a ∈ Array(0..255)) (Int) where len(a) <= 1000000 {
    loop k = 0, acc = 0 { 4 * k >= len(a) -> acc; else -> again(k + 1, acc + a[4 * k + 4]) }
}`, "is an indexing"},
	})
}

// check_test.go, the old type checker's programs: "hello" + 1 refused on every target; a conditional's arms of two sorts; a
// definition yielding a table, a buffer or a map where its header says a scalar, or a table where a map; a length where a string.
// (Its tests of CheckSignatures over the blas target and of the old checker's solving are its own.)
func TestTheOldCheckersProgramsStaged(t *testing.T) {
	for _, tg := range []string{"go", "js", "java", "windows"} {
		if _, err := compileOn(t, tg, `export fn t() (Int) { "hello" + 1 }`); err == nil || !strings.Contains(err.Error(), "String, but Int") {
			t.Errorf("%s: \"hello\" + 1: want it refused naming both sorts, got %v", tg, err)
		}
	}
	verdicts(t, []verdictCase{
		{"two arms of two sorts", `export fn t(n ∈ 0..9) (Int) { if n > 4 { 2 } else { "no" } }`, "Int and String"},
		{"a host's bytes where F64", "use go\nexport fn bad(a ∈ Array(F64)) (F64) { go.bytes_of_string(\"x\") }", "yields Array(0..255)"},
		{"a table where F64", "export fn bad(a ∈ Array(F64)) (F64) { array { 1.0, 2.0 } }", "yields Array(F64)"},
		{"a buffer where F64", "export fn bad(a ∈ Array(F64)) (F64) { { var b := array { 0 : _ ∈ 0..2 }; b } }", "yields Array(Int)"},
		{"a map where F64", "export fn bad(a ∈ Array(F64)) (F64) { { var m := map(4); m } }", "yields Map"},
		{"a table where a map", "export fn bad(a ∈ Array(F64)) (Map(Int, F64)) { array { 1.0 } }", "yields Array(F64)"},
		{"a length where a string", "export fn f(a ∈ Array(F64)) (String) { len(a) }", "yields Int"},
		{"a table of doubles", "export fn bad(a ∈ Array(F64)) (Array(F64)) { array { 1.0, 2.0 } }", ""},
		{"a whole number among doubles", "export fn f() (Array(F64)) { array { 1, 2.5 } }", ""},
		{"a double stored into a zero-filled buffer", "export fn f() (Array(F64)) { { var b := array { 0 : _ ∈ 0..2 }; b[0] := 1.5; b } }", ""},
		{"an integer stored into a byte buffer", "export fn f() (Array(0..255)) {\n    var b := array { 0 : _ ∈ 0..1 }\n    b[0] := 104\n    b\n}", ""},
		{"a length of a table", "export fn bad(a ∈ Array(F64)) (Int) { len(array { 1.0, 2.0 }) }", ""},
	})
}

// A TABLE'S ENTRIES AND STORES ARE OF ITS ELEMENT'S KIND (ir/verify.go's W5; emitstaged-2026-12-06, found moving check_test):
// `array { 1.0, "a" }` claimed Array(F64) printed `[]float64{1.0, "a"}`, and `b[0] := "x"` into a buffer of F64 printed
// `v0[0] = "x"`, which Go and javac refuse: a double was of no kind to the verifier, and a literal's entries were not asked.
// PLANTED: ir.PlantDoubleKindless, ir.PlantArrayEntryUnchecked.
func TestATablesEntriesAreOfItsElementsKind(t *testing.T) {
	const entry = "export fn bad(a ∈ Array(F64)) (Array(F64)) { array { 1.0, \"a\" } }"
	const store = "export fn put(b ∈ Array(F64) linear) (b' ∈ Array(F64) linear) where 0 < len(b) { b[0] := \"x\" }"
	verdicts(t, []verdictCase{{"a string among doubles", entry, "W5"}, {"a string stored among doubles", store, "W5"}})
	for _, c := range []struct {
		plant *bool
		src   string
	}{{&ir.PlantArrayEntryUnchecked, entry}, {&ir.PlantDoubleKindless, store}} {
		*c.plant = true
		if _, err := compileOn(t, "go", c.src); err != nil && strings.Contains(err.Error(), "W5") {
			t.Errorf("with its rule planted away the verifier still refuses it, so the test cannot see the rule: %v", err)
		}
		*c.plant = false
	}
}

// prodresult_test.go: A STORE INTO A FROZEN VALUE IS REFUSED, a table's and a map's, and into a live buffer accepted; A MAP BUFFER
// IS LINEAR, named twice refused and threaded accepted; A FROZEN COMPONENT KEEPS ITS LENGTH and ITS CONTENT through a tuple; a
// join point and a scope, a variant out of a scope, accepted, a closure out of one refused; the same buffer twice in a tuple
// refused. Its parameters state their sets (ADR 0206). (Its CheckJoins and the capacity mark's fault are the old layer's.)
func TestAScopesProductStaged(t *testing.T) {
	content := func(g string) string {
		return "export fn f(n ∈ 0..100) (Int) {\n    (b, k) = {\n        var b := array { 0 : _ ∈ 0..7 }\n" +
			"        loop i = 0 { i >= " + g + " -> (b, i); else -> { b[i] := i; again(i + 1) } }\n    }\n" +
			"    t = { var c := array { 0 : _ ∈ 0..5 }; c }\n    t[b[3]] + k\n}"
	}
	length := func(i string) string {
		return "export fn f(n ∈ 0..100) (Int) {\n    (b, k) = {\n        var b := array { 0 : _ ∈ 0..7 }\n" +
			"        loop i = 0 { i >= 8 -> (b, i); else -> { b[i] := n; again(i + 1) } }\n    }\n    b[" + i + "] + k\n}"
	}
	verdicts(t, []verdictCase{
		{"a store into a frozen table", "export fn f(n ∈ 0..100) (Int) {\n    t = { var b := array { 0 : _ ∈ 0..3 }; b[0] := n; b }\n" +
			"    t2 = store(t, 1, n)\n    t2[0] + t[1]\n}", "as they were before a store"},
		{"a store into a live buffer", "export fn f(n ∈ 0..100) (Int) {\n    t = { var b := array { 0 : _ ∈ 0..3 }; b[0] := n; b[1] := n; b }\n    t[1]\n}", ""},
		{"inserts into a live map", "export fn f(n ∈ 0..100) (Int) { len({ var m := map(8); m[1] := n; m[2] := n; m }) }", ""},
		// A PLACE IS A STATIC VALUE (ADR 0205): `m2 = m` is m's value then, the empty map, and len(m2) is 0, where the old layer
		// refused a second name (R1); staged, `case m2[k]` after `m[k] := n` is −1 on every target
		{"a map buffer named twice, its value then", "export fn f(n ∈ 0..100) (Int) { len({ var m := map(8); m2 = m; m[1] := n; m2 }) }", ""},
		{"a threaded map buffer", "export fn f(n ∈ 0..8) (Int) {\n    len({ var m := map(8); loop i = 0 { i >= n -> m; else -> { m[i] := 1; again(i + 1) } } })\n}", ""},
		{"b[7] through a tuple", length("7"), ""},
		{"b[8] through a tuple", length("8"), "is an indexing"},
		{"a join point with a jump", `export fn f(n ∈ 0..10) (Int) {
    loop s = 0, j = 0 {
        j >= n -> s
        else -> {
            (a, b) = loop i = 0 { i >= 3 -> (i, j); else -> again(i + 1) }
            again(s + (a + b), j + 1)
        }
    }
}`, ""},
		{"a variant out of a scope", `export fn f(n ∈ 0..3) (Int) {
    o = { var b := array { 0 : _ ∈ 0..3 }; b[0] := n; 'some(b) }
    case o { 'some(t) -> 7; 'none -> 0 }
}`, ""},
		{"a closure out of a scope", `export fn f(n ∈ 0..3) (Int) {
    g = { var b := array { 0 : _ ∈ 0..3 }; fn(i) { b[i] := n; b } }
    g[0]
}`, "out of its scope"},
		{"the same buffer twice", "export fn f(n ∈ 0..100) (Int) {\n    (p, q) = {\n        var b := array { 0 : _ ∈ 0..3 }\n" +
			"        loop i = 0 { i >= 4 -> (b, b); else -> { b[i] := n; again(i + 1) } }\n    }\n    p[0] + q[0]\n}", "twice"},
		// OWED: b[i] := i makes b[3] = 3 < 6, which the old layer proved by its per-index content facts; the compiler that ships
		// has b's elements' hull, 0..7, and refuses the read (emitstaged-2026-12-06)
		{"content through a tuple, owed", content("8"), "b[3] < 6 does not follow"},
	})
}

// setname_test.go: A SET'S NAME DENOTES A SET (ADR 0073, spec/typevalues.md §1a), on every header, called or not, naming the
// position: a parameter, an element, a result, a product's factor, a map's value, a misspelling, another target's type; and the
// names that are sets stay legal. The compiler that ships asked none of it, and all of these compiled (emitstaged-2026-12-06);
// it asks the old checker's headerSets now, before the claims (eval/define.go). PLANTED: eval.PlantSetNamesUnchecked.
func TestASetsNameDenotesASetStaged(t *testing.T) {
	const main = "\nexport fn main() { () }\n"
	const no = "which is no set"
	cases := []verdictCase{
		{"an element", "export fn f(x ∈ Array(Nonesuch)) (Int) { len(x) }\n", "parameter x names Nonesuch, " + no},
		{"a parameter", "export fn g(x ∈ Nonesuch) (Int) { 0 }\n", "parameter x names Nonesuch, " + no},
		{"a result", "export fn h(x ∈ 0..9) (Nonesuch) { x }\n", "result names Nonesuch, " + no},
		{"never called", "fn k(x ∈ Nonesuch) (Int) { 0 }" + main, "parameter x names Nonesuch, " + no},
		{"a map's value", "fn m(x ∈ Map(Int, Nonesuch)) (Int) { 0 }" + main, "names Nonesuch, " + no},
		{"a product's factor", "fn p(x ∈ 0..9) (Int × Nonesuch) { (x, x) }" + main, "result's component 2 names Nonesuch, " + no},
		{"misspelled", "fn q(x ∈ Strng) (Int) { 0 }" + main, "names Strng, " + no},
		{"a table's product", "fn r(x ∈ Array(Int × Nonesuch)) (Int) { 0 }" + main, "parameter x names Nonesuch, " + no},
		{"another target's type", "fn j(x ∈ double_array) (Int) { 0 }" + main, "not declared by target go"},
		{"the base sets", "fn a(x ∈ Int, b ∈ Bool, s ∈ String, f ∈ F64, y ∈ Any) (Int) { 0 }" + main, ""},
		{"ranges", "fn b(x ∈ 0..255, y ∈ -5..5) (0..) { x }" + main, ""},
		{"formers", "fn c(x ∈ Array(0..255), y ∈ Array(F64), m ∈ Map(Int, Int)) (Int) { len(x) }" + main, ""},
		{"a host type", "use go\nuse go/strings\nfn e(s ∈ go.bytestring, r ∈ strings.Replacer) (Int) { 0 }" + main, ""},
		{"a variant", "use result\nfn g(n ∈ 0..10) (result.Result(Int, Int)) { result.'ok(n) }" + main, ""},
	}
	verdicts(t, cases)
	eval.PlantSetNamesUnchecked = true
	defer func() { eval.PlantSetNamesUnchecked = false }()
	if _, err := compileOn(t, "go", cases[1].src); err != nil && strings.Contains(err.Error(), no) {
		t.Errorf("with the names unchecked the header should pass the rule, so the test can see it: %v", err)
	}
}

// hoststring_test.go: AT A HOST BOUNDARY A STRING IS THE HOST'S (ADR 0030): the host's bytes are not ours, refused at `++`; ours is
// the host's for free, at `valid` and `Quote`; the way back is the decode, `go.text`. (Its test of SameHostType and Subsumes is
// the target's own relation, which stays.) And bigrep_test.go's refusal of a target holding ℤ in nothing has no site on the
// compiler that ships: every target holds ℤ, windows with no limb rung by K(ℕ*) (ADR 0099); it joins the census.
func TestAHostsStringIsTheHostsStaged(t *testing.T) {
	const unquote = "use go\nuse go/strconv as sc\nuse result\nexport fn t(q ∈ go.bytestring) (String) { case sc.Unquote(q) { result.'ok(s) -> "
	verdicts(t, []verdictCase{
		{"the host's bytes at ++", unquote + "s ++ \"x\"; result.'err(e) -> \"\" } }", "go.bytestring, but String is required here"},
		{"ours at valid", "use go\nexport fn t(q ∈ String) (Bool) { go.valid(\"a\" ++ q) }", ""},
		{"ours at Quote", "use go\nuse go/strconv as sc\nexport fn t(q ∈ String) (go.bytestring) { sc.Quote(\"a\" ++ q) }", ""},
		{"the way back is the decode", unquote + "go.text(s) ++ \"x\"; result.'err(e) -> \"\" } }", ""},
	})
}

