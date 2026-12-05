package main

import (
	"path/filepath"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/emit"
	"oroboros/eval"
	"oroboros/ir"
	"oroboros/planted"
)

// refusedFor is whether a program is refused, and says why.
func refusedFor(t *testing.T, src, target, why string) bool {
	t.Helper()
	_, err := runOnMayFail(t, src, target)
	return says(err, why) // each compiler's words, `A|B`, while both exist
}

// A SET WHOLE AS THE WORD IS A CLAIM (the book's finding 176): `Int` is ℤ (ADR 0147), so a
// parameter in -2^63..2^63-1 is owed by its call as one in 0..9 is, and `go.Word`, which
// names that range, with it, at a parameter and at a result. Unowed, what the definition
// ensures of a word is assumed of an integer that is none, and a read past a table's end is
// proven by it.
func TestAWholeWordIsAClaimAtTheCall(t *testing.T) {
	prog := func(set, arg string) string {
		return `use io
use go
fn g(v ∈ ` + set + `) (r ∈ Int) ensure r <= 2^63 - 1 { v }
fn h(t ∈ Array(0..9), n ∈ 0..9) (Int) where len(t) >= 10 {
    r = g(` + arg + `)
    if r > 2^62 { t[9 - (2^63 - 1 - r)] } else { 0 }
}
export fn main() { io.print_int(h(array { 0, 1, 2, 3, 4, 5, 6, 7, 8, 9 }, 3)) }
`
	}
	for _, set := range []string{"-2^63..2^63-1", "go.Word"} {
		if out, err := runOn(t, prog(set, "2^63 - 1 - n"), "go"); err != nil || out != "6" {
			t.Errorf("%s: a word in the word's set is accepted: %q, %v", set, out, err)
		}
		if !refusedFor(t, prog(set, "2^63 + n"), "go", "g's parameter v, declared in -2^63..2^63-1, requires|g's parameter v is declared in -2^63..2^63-1, and a call passes|g's parameter v is in -2^63..2^63-1") {
			t.Errorf("%s: 2^63 + n is in no word's set, and the call is refused", set)
		}
	}
	const result = `use io
use go
fn f(n ∈ Int) (go.Word) { n }
export fn main() { io.print_line(decimal(f(2^70))) }
`
	const why = "the body does not establish -9223372036854775808 <= result"
	if !refusedFor(t, result, "go", why) {
		t.Error("a result in go.Word is a claim, and n is any integer")
	}
	if !planted.Due(t) {
		return
	}
	func() { // the evaluator's: a set's name read as written, so go.Word owes nothing at the call or of the result
		defer newPath()()
		eval.PlantSetNameUnfolded = true
		defer func() { eval.PlantSetNameUnfolded = false }()
		if refusedFor(t, result, "go", why) {
			t.Error("eval.PlantSetNameUnfolded: the result in go.Word is still a claim, so this test cannot see it")
		}
	}()
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantWholeWordUnowed = true
	out, err := runOnMayFail(t, prog("-2^63..2^63-1", "2^63 + n"), "go")
	core.PlantWholeWordUnowed = false
	if err == nil || strings.Contains(err.Error(), "requires") {
		t.Errorf("a whole word unowed: the read past the table should compile and fail, got %q, %v", out, err)
	}
	emit.PlantManifestSetOpaque = true
	accepted := !refusedFor(t, result, "go", why)
	emit.PlantManifestSetOpaque = false
	if !accepted {
		t.Error("a manifest set read by its name: the false claim should be accepted")
	}
}

// A TABLE'S SET IS A CLAIM OF A RESULT, f ∈ Π(x ∈ P). Array(S) being ∀ k : f(x)(k) ∈ S, a
// map's of its values, and what a definition leaves in a buffer it is lent is in the
// buffer's set: decided at the definition, whether or not it is exported (the book's finding
// 177).
func TestATablesSetIsClaimedOfAResult(t *testing.T) {
	prog := func(body, use string, n string) string {
		return "use io\n" + strings.ReplaceAll(body, "N", n) + "\nexport fn main() {\n" + use + "\n}\n"
	}
	const at, why = "io.print_int(f(5)[0])", "the body does not establish that"
	for _, c := range []struct{ name, body, use, what string }{
		{"a literal", "fn f(n ∈ 0..N) (Array(0..9)) { array { n, 3 } }", at, "its result is in Array(0..9): its elements are [0, 1000]"},
		{"a buffer", "fn f(n ∈ 0..N) (Array(0..9)) { var t := array { 0 : _ ∈ 0..3 }; t[0] := n; t }", at, "its result is in Array(0..9)"},
		{"a rule", "fn f(n ∈ 0..N) (Array(0..9)) { array { n : _ ∈ 0..3 } }", "t = f(5)\n io.print_int(t[0])", "its result is in Array(0..9)"},
		{"a component", "fn f(n ∈ 0..N) ((Array(0..9) × Int)) { (array { n }, 7) }", "(t, k) = f(5)\n io.print_int(t[0])", "component 1 of its result is in Array(0..9)"},
		{"a lent buffer", "fn f(b ∈ Array(0..9) linear, n ∈ 0..N) { b[0] := n }",
			"var t := array { 0 : _ ∈ 0..3 }\n f(t, 5)\n io.print_int(t[0])", "what it leaves in the buffer it is lent is in Array(0..9)"},
		{"a map", "fn f(n ∈ 0..N) (Map(Int, 0..9)) { var m := map(4); m[1] := n; m }",
			"io.print_int(case f(5)[1] { 'some(x) -> x; 'none -> 0 })", "its result is in Map(Int, 0..9)"},
	} {
		if out, err := runOn(t, prog(c.body, c.use, "9"), "go"); err != nil || out != "5" {
			t.Errorf("%s: a true claim is accepted: %q, %v", c.name, out, err)
		}
		if !refusedFor(t, prog(c.body, c.use, "1000"), "go", c.what) {
			_, err := runOnMayFail(t, prog(c.body, c.use, "1000"), "go")
			t.Errorf("%s: a false claim should be refused with %q, got %v", c.name, c.what, err)
		}
		if planted.Due(t) {
			restore := oldPath() // the old compiler's table claims, which this fault is of: it goes at step 5(e1)
			ir.PlantTableResultUnclaimed = true
			accepted := !refusedFor(t, prog(c.body, c.use, "1000"), "go", why)
			ir.PlantTableResultUnclaimed = false
			restore()
			if !accepted {
				t.Errorf("%s: unclaimed, the false claim should be accepted", c.name)
			}
		}
	}
	func() { // the evaluator's: a claim of a map result's values decided by nothing
		defer newPath()()
		eval.PlantMapResultUnclaimed = true
		defer func() { eval.PlantMapResultUnclaimed = false }()
		m := prog("fn f(n ∈ 0..N) (Map(Int, 0..9)) { var m := map(4); m[1] := n; m }", "io.print_int(case f(5)[1] { 'some(x) -> x; 'none -> 0 })", "1000")
		if refusedFor(t, m, "go", why) {
			t.Error("eval.PlantMapResultUnclaimed: the map's claim still decided, so this test cannot see it")
		}
	}()
	// what the intervals do not bound the logic decides: the elements are k's
	if _, err := runOn(t, prog("fn f(n ∈ 0..N) (Array(0..9)) { array { n + k : k ∈ 0..4 } }", "t = f(5)\n io.print_int(t[0])", "5"), "go"); err != nil {
		t.Errorf("n + k in 0..9 is proven: %v", err)
	}
}

// A PARAMETER'S SET IS OWED AT THE CALL WHATEVER IT IS OF (the book's finding 178): a lent
// buffer's elements and a map's values, premises of the body as a table's are, were assumed
// and never owed, and `ensure r <= 9` of one was a fact of a caller holding 500.
func TestAParametersSetIsOwedAtTheCall(t *testing.T) {
	const tail = "\n    h = alloc(array { k : k ∈ 0..9 })\n    n = f(t)\n    io.print_int(h[n])\n}\n"
	lent := func(v string) string {
		return "use io\nfn f(b ∈ Array(0..9) linear) (r ∈ Int) ensure r <= 9 && r >= 0 { b[0] }\n" +
			"export fn main() {\n    var t := array { " + v + " : _ ∈ 0..3 }" + tail
	}
	valued := func(v string) string {
		return "use io\nfn f(m ∈ Map(Int, 0..9)) (r ∈ Int) ensure r <= 9 && r >= 0 {\n" +
			"    case m[1] { 'some(x) -> x; 'none -> 0 }\n}\n" +
			"export fn main() {\n    var t := map(4)\n    t[1] := " + v + tail
	}
	for _, c := range []struct {
		name  string
		prog  func(string) string
		why   string
		plant *bool
	}{
		{"a lent buffer", lent, "f takes a table in Array(0..9), and an element of|f's parameter b is in buffer(0..9)|f's parameter b is in Array(0..9)", &emit.PlantLentElementsUnowed},
		{"a map", valued, "f takes a map whose values are in 0..9, and a value of|the body does not establish its `ensure`, result <= 9", &emit.PlantMapValuesUnowed},
	} {
		for _, target := range []string{"go", "node", "java", "windows"} {
			if out, err := runOn(t, c.prog("5"), target); err != nil || out != "5" {
				t.Errorf("%s, %s: in the set, accepted: %q, %v", c.name, target, out, err)
			}
			if !refusedFor(t, c.prog("500"), target, c.why) {
				t.Errorf("%s, %s: 500 is not in 0..9, and the call is refused", c.name, target)
			}
		}
		if planted.Due(t) {
			restore := oldPath() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
			*c.plant = true
			out, err := runOnMayFail(t, c.prog("500"), "go")
			*c.plant = false
			restore()
			if err == nil || strings.Contains(err.Error(), c.why) {
				t.Errorf("%s unowed: the read past h should compile and fail, got %q, %v", c.name, out, err)
			}
		}
	}
	// the evaluator's: a map's values assumed of every call by a definition proven at its unknowns
	defer newPath()()
	eval.PlantMapValuesAssumed = true
	defer func() { eval.PlantMapValuesAssumed = false }()
	if out, err := runOnMayFail(t, valued("500"), "go"); err != nil && strings.Contains(err.Error(), "does not establish") {
		t.Errorf("eval.PlantMapValuesAssumed: refused (%q, %v), so this test cannot see the values assumed", out, err)
	}
}

// A DROPPED VALUE'S RANGE IS DECIDED WHERE THE RANGE WAS, on the IR's interval of it:
// `ignore(os.WriteFile(…))` keeps what its reading owed, three predicates over windows'
// error, 0..2^32-1, which is a loop's result.
func TestADroppedValuesRangeIsDecidedOnTheIR(t *testing.T) {
	src := `use io
use os
export fn main() {
    ignore(os.WriteFile("` + filepath.ToSlash(t.TempDir()) + `/dropped.txt", utf8_encode("a")))
    io.print_int(7)
}
`
	if out, err := runOn(t, src, "windows"); err != nil || out != "7" {
		t.Errorf("accepted: %q, %v", out, err)
	}
	if !planted.Due(t) {
		return
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	core.PlantHoistedRangeByLogic = true
	refused := refusedFor(t, src, "windows", "'s parameter e, declared in 0..2^32-1, requires")
	core.PlantHoistedRangeByLogic = false
	if !refused {
		t.Error("by the logic alone, which has no interval of a loop's result, it should be refused")
	}
}

// A KEPT DEFINITION'S RESULT IS IN ITS HEADER'S SET AND ITS BODY'S HULL, and not in typing's
// type of it, one value's range where that is narrower: readfile's error is 0 of a file that
// was read and 1..2^32-1 of one that was not, and typed the second, the first was no value.
func TestAKeptResultsSetIsTheHeaders(t *testing.T) {
	src := strings.ReplaceAll(`use io
use os
use result
fn size(p) {
    case os.ReadFile(p) { result.'ok(b) -> len(b); result.'err(e) -> 1000 }
}
export fn main() {
    ignore(os.WriteFile("DIR/kept-a.txt", utf8_encode("abc")))
    ignore(os.WriteFile("DIR/kept-b.txt", utf8_encode("de")))
    io.print_int(size("DIR/kept-a.txt") * 100 + size("DIR/kept-b.txt"))
    case os.ReadFile("DIR/kept-a.txt") {
        result.'ok(b) -> { io.print_line(decimal((len(b) + 2^62) * 8)); () }
        result.'err(e) -> ()
    }
}
`, "DIR", filepath.ToSlash(t.TempDir()))
	const want = "302 36893488147419103256"
	if out, err := runOn(t, src, "windows"); err != nil || out != want {
		t.Errorf("accepted: %q, %v", out, err)
	}
	if !planted.Due(t) {
		return
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	ir.PlantKeptTypingResult = true
	out, _ := runOnMayFail(t, src, "windows")
	ir.PlantKeptTypingResult = false
	if out == want {
		t.Error("typed by one value's range, what follows a file that was read should be proven of nothing")
	}
}
