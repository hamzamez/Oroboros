package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// C's double AT A CALL is the host's set of them, `llvm.double`, read out by num.of_double; a declaration that writes F64 is told so. And msvcrt's `cos` is not ucrtbase's, which the target declares in the text of its own
// cosine and not as a call: two DLLs that export one name, the second said another way, and it was refused.
func TestACFunctionAnswersADouble(t *testing.T) {
	planted.Beside(t)
	const held = `provides windows held {
    use windows/llvm
    pub fn cosine(x ∈ llvm.double) (r ∈ llvm.double) pure { host expr call cos(x) lib "msvcrt" }
}
`
	const src = `use held
use io
use num
export fn main() {
    ignore(io.print_line(case num.of_double(held.cosine(0.0)) { 'some(v) if v == 1.0 -> "one"; 'some(_) -> "another"; 'none -> "no number" }))
}
`
	if got := ownedRun(t, "windows", src, held); got != "one" {
		t.Errorf("it prints\n%s", got)
	}
	for was, want := range map[string]string{"(x ∈ llvm.double)": "argument x's set F64 is no C type", "(r ∈ llvm.double)": "its result's set F64 is no C type it can return"} {
		got := ownedRun(t, "windows", src, strings.Replace(held, was, strings.Replace(was, "llvm.double", "F64", 1), 1))
		if !strings.Contains(got, want) || !strings.Contains(got, "`llvm.double` and `llvm.float`") {
			t.Errorf("%s of F64: %s", was, got)
		}
	}
}
