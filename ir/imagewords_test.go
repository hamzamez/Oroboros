package ir

import (
	"github.com/hamzamez/oroboros/planted"
	"strings"
	"testing"
)

// tableSrc makes a table of a computed length, so its storage is `region`'s
// term over HeapAlloc and VirtualAlloc (targets/win32/os.oro).
const tableSrc = "export fn f(n ∈ 1..100000) (Int) {\n" +
	"    b = alloc(array { 7 : _ ∈ 0..n-1 })\n    b[n - 1]\n}\n"

// verifiedOn takes src's export through the compiler that ships on windows, to IR_P, which it verifies (viagen_test.go).
func verifiedOn(t *testing.T, src string) error {
	t.Helper()
	_, err := compiled(t, "windows", src)
	return err
}

// THE UNSIGNED WORD IS CHOSEN ON ι's IMAGE TOO (ADR 0126). On windows a table's
// storage is `region`'s term over HeapAlloc, substituted after
// the decision, and their byte count is a SIZE_T, 0..2^64-1 on LLP64: the
// unsigned word. A count computed in the word flows into it, so the substituted
// call needs its conversion, u64-of, as every flow into the other realization
// does (ADR 0033). Selected only before ι, the count reaches the call as the
// word and W5 refuses the function; the planted fault is that order. And the
// selection on the image keeps every value the first one typed: the factorial
// loop, whose numerals' digits are the unsigned word, still compiles.
func TestTheWordsAreChosenOnTheRealizationsImage(t *testing.T) {
	planted.Beside(t)
	if err := verifiedOn(t, tableSrc); err != nil {
		t.Fatalf("a table of a computed length, its storage realized: %v", err)
	}
	if _, err := callsOn(t, factLoopSrc); err != nil {
		t.Fatalf("the factorial loop, its digits the unsigned word: %v", err)
	}
	// the sieve's tables reach HeapAlloc's SIZE_T through ι's image, a class of the count's (ADR 0244): the fault refuses it
	// there, one of 46 programs of the corpus it refuses on windows (heapone-2026-12-16)
	if planted.Due(t) {
		// a count no run makes is given a range by the second (typeNever), and by the third the term is in the program, whose count it is
		PlantNoWordsOnImage, PlantNoValueUntyped, PlantAllocatorInlined = true, true, true
		_, err := compiledAt(t, "windows", "../examples/table/sieve-win.oro")
		PlantNoWordsOnImage, PlantNoValueUntyped, PlantAllocatorInlined = false, false, false
		if err == nil || !strings.Contains(err.Error(), "W5") || !strings.Contains(err.Error(), "Alloc") {
			t.Errorf("with the words chosen before ι only: want W5 at an allocator's SIZE_T, got %v", err)
		}
	}
}
