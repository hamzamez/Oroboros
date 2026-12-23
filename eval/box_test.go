package eval_test

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A HOST'S TABLE ENTERS THE HOST'S EMPTY INTERFACE (ADR 0045, 0190): Σ_T T takes every type whose value is one host value
// (emit.Subsumes), and a table the host gave has its host type, `[][]string` here, recorded where the host gave it and carried
// through a join (the result's payload, joined across its error's test). The evaluator refused every table at `any`, where the
// old compiler took it (step 5(d)'s list, the Go library's acceptance programs). PlantNoHostTableBoxed refuses it again.
func TestAHostTableEntersTheEmptyInterface(t *testing.T) {
	const reason = "go.Value is required here"
	if _, err := compileWith("go", "testdata/box/rows.oro", "", "gen", false, nil); err != nil {
		t.Errorf("rows.oro: %v; want it compiled, its rows a host value", err)
	}
	eval.PlantNoHostTableBoxed = true
	_, err := compileWith("go", "testdata/box/rows.oro", "", "gen", false, nil)
	eval.PlantNoHostTableBoxed = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantNoHostTableBoxed: rows.oro %v, so this test cannot see a host's table boxed", err)
	}
}

// A STRING BESIDE A TABLE IS TWO SORTS (evaltests-2026-12-07): String and Array(0..255) are Σ* and [0, n) → B, related by UTF-8
// only where the program says so (ADR 0187), so a choice between a table and a String literal, and a table literal holding
// both, are refused, whichever comes first: a join is commutative. A literal beside a table had been read as its bytes where
// it came second and refused where it came first, and the literal had printed `[]string{"c", v4}` of a []byte, which Go does
// not compile. A list of the host's empty interface is no choice (`fmt.Println("ok", b)`, path-filepath), and compiles.
// THE PLANTED FAULTS: the literal read as its bytes again (the choices pass), and a table of no kind to W5 (the literals pass).
func TestAStringBesideATableIsTwoSorts(t *testing.T) {
	if _, err := compileWith("go", "../gauntlet/stdlib/acceptance/path-filepath.oro", "", "gen", true, nil); err != nil {
		t.Errorf("path-filepath.oro: %v; want it compiled, its lists of any no choice", err)
	}
	cases := []struct {
		src, reason string
		plant       *bool
	}{
		{"testdata/sorts/choice-table-first.oro", "no set holds both", &eval.PlantTextJoinedAsBytes},
		{"testdata/sorts/choice-string-first.oro", "no set holds both", &eval.PlantTextJoinedAsBytes},
		{"testdata/sorts/entries-table-first.oro", "elements are of one sort", &ir.PlantTableKindless},
		{"testdata/sorts/entries-string-first.oro", "elements are of one sort", &ir.PlantTableKindless},
	}
	for _, c := range cases {
		if _, err := compileWith("go", c.src, "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), c.reason) {
			t.Errorf("%s: %v; want it refused, %s", c.src, err, c.reason)
		}
		if !planted.Due(t) {
			continue
		}
		*c.plant, eval.PlantTwoKindsTogether = true, true // the relation of two sets, asked first since 2026-12-23, refuses each too
		_, err := compileWith("go", c.src, "", "gen", false, nil)
		*c.plant, eval.PlantTwoKindsTogether = false, false
		if err != nil {
			t.Errorf("%s under its fault: %v, so this test cannot see the rule", c.src, err)
		}
	}
}

// AN ALLOC COPIES A HOST'S WINDOW (ADR 0191): a table a host gave is a part of its memory until the next call that may write
// it, a place, and alloc is how a program asks for its value. The evaluator read alloc of any frozen table as the table, so
// tally-java's lines, copied as ADR 0191 asks, was still a window read after the next call. PlantAllocKeepsWindow reads it so.
func TestAnAllocCopiesAHostsWindow(t *testing.T) {
	const reason = "is a window into the host's memory"
	if _, err := compileWith("go", "testdata/box/window.oro", "", "gen", false, nil); err != nil {
		t.Errorf("window.oro: %v; want it compiled, its bytes copied", err)
	}
	eval.PlantAllocKeepsWindow = true
	_, err := compileWith("go", "testdata/box/window.oro", "", "gen", false, nil)
	eval.PlantAllocKeepsWindow = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantAllocKeepsWindow: window.oro %v, so this test cannot see the copy", err)
	}
}

// THE UNSIGNED WORD IS AN INTEGER TO THE LOGIC: U = [0, 2⁶⁴) ⊂ ℤ, its operations ℤ's exact ones while claims are decided, so a
// guard's π bounds it there as it bounds a range. The evaluator types a parameter of 0..2⁶⁴−1 as U at its entry, and the claims'
// prover read U as no integer, so windows32's runtime, __aulldiv dividing by a y below 2³² under `y < 4294967296`, was refused
// (step 5(d)'s item 2). PlantU64NoInteger reads it so again.
func TestTheUnsignedWordIsAnIntegerToTheLogic(t *testing.T) {
	const reason = "udiv_2by1_32 requires"
	if _, err := compileWith("windows32", "../lib/rt/i686.oro", "", "rt", false, nil); err != nil {
		t.Errorf("lib/rt/i686.oro: %v; want it compiled, each divisor bounded by its guard", err)
	}
	// proven at each copy: the runtime's own definitions stand by themselves at integers, and their copies take that (sharedproof-2026-12-23)
	ir.PlantU64NoInteger, eval.PlantProvenEachCopy = true, true
	_, err := compileWith("windows32", "../lib/rt/i686.oro", "", "rt", false, nil)
	ir.PlantU64NoInteger, eval.PlantProvenEachCopy = false, false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantU64NoInteger: the runtime %v, so this test cannot see U read as an integer", err)
	}
}

// A HOST'S ANSWER IS IN ITS DECLARED SET (ADR 0123), so a claim on it is that set's inclusion in the claimed one: bytes.Join of
// bytes.Split's parts owes ∀ i, j : parts[i][j] ∈ 0..255, Split's Array(Array(0..255)) itself. A rule of the evaluator's decided it by the two
// sets' construction while the decision's element range stopped at one table; that range is of the innermost integers now (ir/interval.go
// innermost, nested-2026-12-12), and the rule is gone. PlantInnerRangeUnread stops it at one again.
func TestAHostsAnswerIsInItsSet(t *testing.T) {
	const reason = "argument 1 of `go/bytes`.Join is in Array(Array(0..255))" // its sentence (stepfive, (d)(iii))
	if _, err := compileWith("go", "testdata/box/join.oro", "", "gen", false, nil); err != nil {
		t.Errorf("join.oro: %v; want it compiled, the parts in Split's set", err)
	}
	ir.PlantInnerRangeUnread = true
	_, err := compileWith("go", "testdata/box/join.oro", "", "gen", false, nil)
	ir.PlantInnerRangeUnread = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantInnerRangeUnread: join.oro %v, so this test cannot see the host's set read", err)
	}
}

// A LAW OF THE HOST'S IS READ IN A CLAIM (emit/hostlaw.go): string_of_bytes' `ensure bytes_of_string(s) == b` is g ∘ f = id, so
// NewEncoding's `where` over bytes_of_string(encoder) of string_of_bytes(rule) is a claim over the rule (encoding's acceptance
// program, the evaluator by default). emit.PlantHostLawUnread leaves it an opaque term.
func TestAHostsLawIsReadInAClaim(t *testing.T) {
	const reason = "NewEncoding requires"
	if _, err := compileWith("go", "testdata/box/alphabet.oro", "", "gen", false, nil); err != nil {
		t.Errorf("alphabet.oro: %v; want it compiled, the alphabet the rule", err)
	}
	emit.PlantHostLawUnread = true
	_, err := compileWith("go", "testdata/box/alphabet.oro", "", "gen", false, nil)
	emit.PlantHostLawUnread = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("emit.PlantHostLawUnread: alphabet.oro %v, so this test cannot see the law read", err)
	}
}

// THE ZERO OF THE UNSIGNED WORD IS 0 (0 ∈ U): a sum's slot no constructor selected holds its type's zero (Theorem R), and the
// evaluator types ReadUvarint's 'ok payload u64, whose zero stayed an OZero of fact ⊤; joined with the payload the slot was ⊤, kept
// in S and refused (encoding-binary's acceptance program, the evaluator by default). ir.PlantUZeroOpen leaves it open.
func TestTheZeroOfTheUnsignedWordIsZero(t *testing.T) {
	const reason = "held in the UNSIGNED word"
	if _, err := compileWith("go", "testdata/box/uzero.oro", "", "gen", false, nil); err != nil {
		t.Errorf("uzero.oro: %v; want it compiled, the slot in U", err)
	}
	ir.PlantUZeroOpen = true
	_, err := compileWith("go", "testdata/box/uzero.oro", "", "gen", false, nil)
	ir.PlantUZeroOpen = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("ir.PlantUZeroOpen: uzero.oro %v, so this test cannot see U's zero", err)
	}
}

// A TABLE OF HOST VALUES IS ONE HOST VALUE (ADR 0190 item 4): a table whose every element a host gave of one type T is the host's
// []T, and enters the host's empty interface as a table the host gave does. sort-rand's table of str.Clone's strings, sorted by
// sort.Strings and printed, was refused at fmt.Println (the evaluator by default). PlantProgramTableUnboxed refuses it again.
func TestATableOfHostValuesIsBoxed(t *testing.T) {
	const reason = "go.Value is required here"
	if _, err := compileWith("go", "testdata/box/strings.oro", "", "gen", false, nil); err != nil {
		t.Errorf("strings.oro: %v; want it compiled, a []string", err)
	}
	eval.PlantProgramTableUnboxed = true
	_, err := compileWith("go", "testdata/box/strings.oro", "", "gen", false, nil)
	eval.PlantProgramTableUnboxed = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantProgramTableUnboxed: strings.oro %v, so this test cannot see the table boxed", err)
	}
}

// A TABLE OF INTEGERS IS NO BOX (ADR 0190 item 4): a value enters the host's empty interface as one host value, and which of
// Go's integer slices holds a table of integers is the compiler's choice, so it enters by the declaration that names it
// (go.ints). The evaluator let it through to the IR's verifier (W5). PlantBoxTakesAnyTable lets it through again.
func TestATableOfIntegersIsNoBox(t *testing.T) {
	const reason = "go.Value is required here"
	if _, err := compileWith("go", "testdata/box/ints.oro", "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("ints.oro: %v; want it refused, %q", err, reason)
	}
	eval.PlantBoxTakesAnyTable = true
	_, err := compileWith("go", "testdata/box/ints.oro", "", "gen", false, nil)
	eval.PlantBoxTakesAnyTable = false
	if err != nil && strings.Contains(err.Error(), reason) {
		t.Errorf("PlantBoxTakesAnyTable: ints.oro %v, so this test cannot see the box refused", err)
	}
}
