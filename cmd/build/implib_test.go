package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A WINDOWS BUILD READS NOTHING INSTALLED BUT LLVM (ADR 0169): the import
// libraries are made from the program's own declarations, one `.def` per DLL,
// so a program calling kernel32 and user32, a struct by value among them
// (PtInRect, eight bytes on i686's stack), builds and runs on both triples
// with no SDK on the link's path. THE PLANTED FAULT decorates every stdcall
// symbol four bytes short: the library then names symbols the module does not
// call, and windows32's link fails.
func TestAWindowsBuildReadsOnlyLLVM(t *testing.T) {
	const src = `use windows/winuser
use windows/windef
use win/print

export fn main() {
    r = record { left : 0, top : 0, right : 10, bottom : 10 }
    print.print_int(winuser.PtInRect(r, record { x : 3, y : 4 }))
    print.print_int(winuser.PtInRect(r, record { x : 30, y : 4 }))
}
`
	for _, target := range []string{"windows", "windows32"} {
		out, err := buildAndRun(t, src, target, "")
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if got := strings.Join(strings.Fields(out), " "); got != "1 0" {
			t.Errorf("%s: printed %q, want 1 0", target, got)
		}
	}
	emit.PlantDecorationShort = true
	_, err := buildAndRunNoExec(t, src, "windows32")
	emit.PlantDecorationShort = false
	if err == nil {
		t.Error("with each decoration four bytes short the link should fail, so the decoration is what resolves it")
	}
}
