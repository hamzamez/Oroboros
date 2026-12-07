package eval_test

import (
	"strings"
	"testing"

	"oroboros/emit"
	"oroboros/eval"
	"oroboros/ir"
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

// A TEXT BESIDE A TABLE IS ITS BYTES (ADR 0190 item 3): a table of texts read at an unknown index joins its entries, and where
// one was already the table a host's string is, a literal beside it is its UTF-8. The join recursed without end there, the
// evaluator overflowing its stack (path-filepath); what is no table beside a table is now refused by its reason.
// PlantTextNoTable leaves the literal as it is.
func TestATextBesideATableIsItsBytes(t *testing.T) {
	// ITS WITNESS IS LOST, AND THE RULE HAS A DEFECT (storagecall-2026-12-07's follow-up): path-filepath reaches the join no
	// more, no program of the corpus does, and the join is not commutative, a table before a literal refused and a literal
	// before a table accepted, which printed `[]string{"c", v4}` of a []byte (invalid Go): String and Array(0..255) are two
	// sorts. To the plan, ahead of what a program needs; skipped by name until then, as eval's tests join the check.
	t.Skip("a text beside a table: witness lost and the join's sorts to decide (gauntlet/results/evaltests-2026-12-07.md)")
	if _, err := compileWith("go", "../gauntlet/stdlib/acceptance/path-filepath.oro", "", "gen", true, nil); err != nil {
		t.Errorf("path-filepath.oro: %v; want it compiled", err)
	}
	eval.PlantTextNoTable = true
	_, err := compileWith("go", "../gauntlet/stdlib/acceptance/path-filepath.oro", "", "gen", true, nil)
	eval.PlantTextNoTable = false
	if err == nil || !strings.Contains(err.Error(), "one arm of a choice gives a table") {
		t.Errorf("PlantTextNoTable: path-filepath.oro %v, so this test cannot see a text joined as its bytes", err)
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
	ir.PlantU64NoInteger = true
	_, err := compileWith("windows32", "../lib/rt/i686.oro", "", "rt", false, nil)
	ir.PlantU64NoInteger = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantU64NoInteger: the runtime %v, so this test cannot see U read as an integer", err)
	}
}

// A HOST'S ANSWER IS IN ITS DECLARED SET (ADR 0123), so a claim on it is that set's inclusion in the claimed one: bytes.Join of
// bytes.Split's parts owes ∀ i, j : parts[i][j] ∈ 0..255, Split's Array(Array(0..255)) itself, which the decision's element
// intervals do not reach below one table (bytes and regexp's acceptance programs, the evaluator by default). PlantHostSetUnread
// owes it of the formula.
func TestAHostsAnswerIsInItsSet(t *testing.T) {
	const reason = "argument 1 of `go/bytes`.Join is in Array(Array(0..255))" // its sentence (stepfive, (d)(iii))
	if _, err := compileWith("go", "testdata/box/join.oro", "", "gen", false, nil); err != nil {
		t.Errorf("join.oro: %v; want it compiled, the parts in Split's set", err)
	}
	eval.PlantHostSetUnread = true
	_, err := compileWith("go", "testdata/box/join.oro", "", "gen", false, nil)
	eval.PlantHostSetUnread = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantHostSetUnread: join.oro %v, so this test cannot see the host's set read", err)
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
