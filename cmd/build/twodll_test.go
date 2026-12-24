package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// TWO DLLs EXPORT ONE NAME, and a program calls both: a DLL's function is the DLL and the name (emit's CName). kernel32 and kernelbase each have GetTickCount, one clock. And a template's `lib` is its
// symbol's, where its `import` declares one.
func TestTwoDLLsExportOneName(t *testing.T) {
	planted.Beside(t)
	const held = `HEAD {
    pub fn here() (0..2^32-1) { host expr call GetTickCount() stdcall lib "kernel32" }
    pub fn there() (0..2^32-1) { host expr call GetTickCount() stdcall lib "kernelbase" }
    pub fn mark() () { host stmt "call CCvoid @RtlSetLastWin32Error(i32 77)" import "declare dllimport CCvoid @RtlSetLastWin32Error(i32)" lib "ntdll" }
    pub fn last() (0..2^32-1) { host expr call GetLastError() stdcall lib "kernel32" }
}
`
	const src = `use held
use io
use int
export fn main() () {
    a = held.here()
    b = held.there()
    held.mark()
    c = held.last()
    ignore(io.print_line(if b >= a && b - a < 1000 { "one clock" } else { "two clocks" }))
    ignore(io.print_line(int.decimal(c)))
}
`
	on := func(target string) string {
		cc := ""
		if target == "windows32" {
			cc = "x86_stdcallcc "
		}
		return ownedRun(t, target, src, strings.NewReplacer("HEAD", "provides "+target+" held", "CC", cc).Replace(held))
	}
	const want = "one clock\n77"
	for _, target := range []string{"windows", "windows32"} {
		if got := on(target); got != want {
			t.Errorf("%s: it prints\n%s", target, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantSymbolIsItsName = true
	defer func() { emit.PlantSymbolIsItsName = false }()
	if got := on("windows"); !strings.Contains(got, "is declared in two DLLs") {
		t.Errorf("PlantSymbolIsItsName: a function named by its export alone is one of two, and it prints\n%s", got)
	}
}

// WHAT A HOST SAYS OF A DOUBLE IS KNOWN where it is called: its set's ends, and its `ensure`'s, by constants and by what it was given, of one result and of each of two.
func TestWhatAHostSaysOfADoubleIsKnown(t *testing.T) {
	planted.Beside(t)
	const host = `provides go hx {
    pub set Unit = set { x ∈ F64 : 0 <= x && x <= 1 }
    pub fn said() (r ∈ F64) ensure 0 <= r && r <= 1 { host expr "0.25" }
    pub fn unit() (Unit) { host expr "0.25" }
    pub fn part(x ∈ F64) (r ∈ F64) ensure 0 <= r && r <= 2 * x { host expr "(${x} / 2)" }
    pub fn both() (a ∈ F64, b ∈ F64) ensure 0 <= a && a <= 1 && -1 <= b && b < 2 { host expr "math.Modf(1.25)" import "math" }
    pub fn wide() (r ∈ F64) ensure 0 <= r && r <= 10^307 { host expr "0.25" }
}
`
	prints := func(e string) string {
		out, err := runWith(t, host, "use io\nuse double\nuse hx\nexport fn main() { "+e+" }\n")
		if err != nil {
			return "refused: " + err.Error()
		}
		return out
	}
	cases := []struct{ what, e, want string }{
		{"its ensure", "io.print_line(double.decimal(round(F64, 100 * hx.said())))", "25"},
		{"its set", "io.print_line(double.decimal(round(F64, 100 * hx.unit())))", "25"},
		{"by what it was given", "io.print_line(double.decimal(round(F64, 100 * hx.part(3))))", "150"},
		{"of two results", "(a, b) = hx.both(); io.print_line(double.decimal(round(F64, 100 * a))); io.print_line(double.decimal(round(F64, 100 * b)))", "100 25"},
	}
	for _, c := range cases {
		if got := prints(c.e); got != c.want {
			t.Errorf("%s: %s", c.what, got)
		}
	}
	const wide = "io.print_line(double.decimal(round(F64, 100 * hx.wide())))"
	if got := prints(wide); !strings.Contains(got, "may overflow F64") {
		t.Errorf("a hundred times a number up to 10^307 may pass F64, and it is %s", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantHostDoubleUnbounded = true
	defer func() { ir.PlantHostDoubleUnbounded = false }()
	for _, c := range cases {
		if got := prints(c.e); !strings.Contains(got, "may overflow F64") {
			t.Errorf("PlantHostDoubleUnbounded: %s is known still: %s", c.what, got)
		}
	}
}

// NO TABLE IS NULL: a host's optional table that a program leaves out is C's null pointer, and not the address its bytes would begin at after their length.
func TestNoTableIsNull(t *testing.T) {
	planted.Beside(t)
	const held = `provides windows held {
    pub fn put(k ∈ 0..2^32-1, p ∈ Option(Array(0..255))) (r ∈ -2^31..2^31-1) ensure p' == p { host expr call TlsSetValue stdcall lib "kernel32" }
    pub fn at(k ∈ 0..2^32-1) (r ∈ -2^63..2^63-1) { host expr call TlsGetValue stdcall lib "kernel32" }
}
`
	const src = `use held
use io
use int
export fn main() {
    ignore(held.put(7, 'none))
    ignore(io.print_line(int.decimal(held.at(7))))
    ignore(held.put(7, 'some(array { 65, 66, 0 })))
    ignore(io.print_line(if held.at(7) > 1000 { "an address" } else { "none" }))
}
`
	const want = "0\nan address"
	if got := ownedRun(t, "windows", src, held); got != want {
		t.Errorf("a host that keeps the address has\n%s", got)
	}
	if !planted.Due(t) {
		return
	}
	llvm.PlantNoTableIsEight = true
	defer func() { llvm.PlantNoTableIsEight = false }()
	if got := ownedRun(t, "windows", src, held); got != "8\nan address" {
		t.Errorf("PlantNoTableIsEight: the address of no table is\n%s", got)
	}
}
