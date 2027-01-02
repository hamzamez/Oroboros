package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
)

// A REFUSAL SAYS WHAT THE OLD COMPILER SAID, OR MORE (step 5(d)(iii), lenafter-2026-12-04): the book quotes each refusal, so the
// evaluator's words are the language's. Throwing the switch, 179 of the book's refusals changed, and some lost what the old
// said: a condition that is no truth value reached the IR's verifier, a host's string was taken for the language's, a `where`
// was said by the primitive's own parameters, a binding's claim as a parameter's, an assertion and an invariant by their folded
// values, a result's interval not at all. Each is said again, and each fault takes it away.
func TestARefusalSaysWhatTheOldSaid(t *testing.T) {
	for _, c := range []struct {
		src, target, want string
		plant             *bool
	}{
		{"../docs/book/code/choice/no-truthy.oro", "go", "in a condition: n is 0..9, but Bool is required here", &eval.PlantConditionAnyKind},
		{"../docs/book/code/text/no-host.oro", "go", "`go/strings`.Repeat(\"ab\", 3) is the host's go.bytestring, but String is required here", &eval.PlantHostGivenExempt},
		{"../docs/book/code/text/no-host.oro", "go", "`go/strings`.Repeat(\"ab\", 3) is", &eval.PlantHostAnswerUnnamed},
		{"../docs/book/code/integers/no-zero.oro", "go", "`/` requires people != 0", &eval.PlantWhereByParameters},
		{"../docs/book/code/claims/no-gap-fact.oro", "go", "the claim d ∈ 0..100 is not proven", &eval.PlantClaimSaidAsParameter},
		{"../docs/book/code/claims/no-entry.oro", "go", "a loop's invariant does not hold on entry: 1 <= 0 && 0 <= 2 * 0", &eval.PlantAssertUnwritten},
		{"../docs/book/code/compile/no-claim.oro", "go", "; its result is [0, 200]", &ir.PlantResultIntervalUnsaid},
	} {
		_, err := compileWith(c.target, c.src, "", "gen", false, nil)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v; want it refused saying %q", c.src, err, c.want)
			continue
		}
		*c.plant = true
		_, err = compileWith(c.target, c.src, "", "gen", false, nil)
		*c.plant = false
		if err != nil && strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: under its fault it still says %q, so this test cannot see it", c.src, c.want)
		}
	}
}

// A REFUSAL IS IN THE PROGRAM'S WORDS, found writing the specification's edge cases from the compiler (specj-2026-12-12): a pattern
// of two names over one value was "a value is applied to a function", and a loop's integer guard the IR verifier's "a branch on
// %4, which is big".
func TestARefusalIsInTheProgramsWords(t *testing.T) {
	for _, c := range []struct {
		src, want string
		plant     *bool
	}{
		{"export fn f(a ∈ Int) (Int) { (x, y) = a; x }", "a pattern of 2 names takes apart a product, and a is Int, one value", &eval.PlantPatternShapeUnsaid},
		{"export fn f(a ∈ Int) (Int) { a.size }", "`.size` reads a record's field, and a is Int", &eval.PlantFieldUnsaid},
		{"export fn f(n ∈ 0..9) (Int) { loop i = 0 { n -> i; else -> again(i + 1) } }", "in a condition: n is 0..9, but Bool is required here", &eval.PlantGuardUnchecked},
		{"export fn f(n ∈ 0..9) (Int) { loop i = n { i -> i; else -> again(i + 1) } }", "in a condition: n is 0..9, but Bool is required here", &eval.PlantGuardUnchecked},
	} {
		src := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(src, []byte(c.src+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := compileWith("go", src, "", "gen", false, nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v; want it refused saying %q", c.src, err, c.want)
		}
		*c.plant = true
		_, err := compileWith("go", src, "", "gen", false, nil)
		*c.plant = false
		if err == nil || strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: under its fault: %v; this test cannot see it", c.src, err)
		}
	}
}

// A SET THAT IS A RANGE IS DECLARED AS ITS RANGE (eval/entry.go, flatTable): `go.Word` is -2^63..2^63-1, and an entry point's
// parameter in it, declared by the name, reached the IR's verifier as a host type under -checked (the book's no-add, W5 at
// go.wadd). PlantOtherNameDeclared declares it by the name again.
func TestARangeByNameIsItsRange(t *testing.T) {
	const src = "../docs/book/code/claims/no-add.oro"
	if _, err := compileWith("go", src, "", "gen", true, nil); err != nil {
		t.Errorf("%s -checked: %v; want it compiled, its sum trapped", src, err)
	}
	eval.PlantOtherNameDeclared = true
	_, err := compileWith("go", src, "", "gen", true, nil)
	eval.PlantOtherNameDeclared = false
	if err == nil {
		t.Errorf("PlantOtherNameDeclared: %s compiled, so this test cannot see it", src)
	}
}

// ADR 0150'S REPORT IS PRINTED (hamza, "report is enough"): an operation held in ℤ is said, each kind of note as the old
// path phrased it (ir.Note.Say). The evaluator printed only the notes with a text, and "3 operation(s) in arbitrary
// precision" was lost, past-e's in chapter 7 among them.
func TestTheReportIsPrinted(t *testing.T) {
	var said []string
	if _, err := compileWith("go", "../docs/book/code/integers/past-e.oro", "", "integers", false, func(n string) { said = append(said, n) }); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"2 operation(s) past every word and the double word, held exactly: line 1: a * b; a * b * c",
		"volume: 3 operation(s) in arbitrary precision"} {
		found := false
		for _, s := range said {
			found = found || strings.Contains(s, want)
		}
		if !found {
			t.Errorf("past-e: the notes %q do not say %q", said, want)
		}
	}
	if (ir.Note{Kind: ir.NoteBig, N: 3}).Say("f") != "f: 3 operation(s) in arbitrary precision" {
		t.Error("a note with no text says nothing: the report is lost")
	}
}
