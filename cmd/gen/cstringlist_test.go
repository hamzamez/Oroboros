package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
	"github.com/hamzamez/Oroboros/eval"
)

// A LIST OF C STRINGS AT A CONSTANT IS A CONSTANT (ADR 0163): E(s₁, …, sₙ) = s₁·0 ⋯ sₙ·0 is a homomorphism of the free monoid,
// so at a literal table it is the literal string and each part's claim is decided on its entry: an empty description is false,
// named by its index and its entry (the book's finding 313, chapter 21, where it said `…` and "does not follow"). A list with an
// entry known only at run time is E's loop, its claim said as the program would write the part, `pFrom[i] != ""`. THE PLANTED
// FAULTS: the constant encoded by the loop again (its claim undecided), and the loop's claim said without its part.
func TestAListOfCStringsAtAConstantIsAConstant(t *testing.T) {
	const filter = "use win/print\nuse windows/commdlg\n\nexport fn main() {\n" +
		"    var o := record { hwndOwner : 'none, lpstrInitialDir : 'none, lpstrTitle : 'none, lpstrDefExt : 'none, " +
		"lpstrFilter : array { (\"All\", \"*.*\"), (\"\", \"*.txt\") },\n" +
		"        nFilterIndex : 0, lpstrFile : alloc(array { 0 : k ∈ 0..259 }),\n" +
		"        Flags : 128, nFileOffset : 0, nFileExtension : 0, FlagsEx : 0 }\n" +
		"    print.print_int(commdlg.GetOpenFileNameA(o))\n}\n"
	const isFalse = `lpstrFilter requires lpstrFilter[1][0] != "", which is false: lpstrFilter[1] is ("", "*.txt")`
	if got := genErr(t, filter, "windows"); !strings.Contains(got, isFalse) {
		t.Errorf("an empty description in a literal filter: want %q, got %q", isFalse, got)
	}
	eval.PlantCStringListUnfolded = true
	got := genErr(t, filter, "windows")
	eval.PlantCStringListUnfolded = false
	if !strings.Contains(got, "does not follow") {
		t.Errorf("under the planted fault the constant list is the loop's, its claim undecided: %q", got)
	}

	const runtime = "use win/print\nuse windows/shellapi\n\nexport fn main() {\n" +
		"    p = if print.print_int(0) { \"\" } else { \"x.txt\" }\n" +
		"    var op := record { hwnd : 'none, wFunc : 3, pFrom : array { \"a.txt\", p }, fFlags : 1556, fAnyOperationsAborted : 0 }\n" +
		"    ignore(print.print_int(shellapi.SHFileOperationA(op)))\n}\n"
	const said = `pFrom requires pFrom[i] != "", which does not follow here`
	if got := genErr(t, runtime, "windows"); !strings.Contains(got, said) {
		t.Errorf("a run-time list's empty part: want %q, got %q", said, got)
	}
	core.PlantPartUnsaid = true
	got = genErr(t, runtime, "windows")
	core.PlantPartUnsaid = false
	if strings.Contains(got, "pFrom[i]") || !strings.Contains(got, "pFrom requires") {
		t.Errorf("under the planted fault the part is unsaid again: %q", got)
	}
}
