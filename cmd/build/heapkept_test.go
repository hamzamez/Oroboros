package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT IS GIVEN BACK STAYS IN THE HEAP (targets/win32/os.oro, heap_keeps; heapkept-2026-12-31): the image says so to the loader. The system counts each page a process is given, a fault: 1,600 regions
// of one size, made, written and given back, take the pages of a few, wherever they stand: beside one more held after each 200. And the largest size of the classes is one the heap keeps.
//
// THE PLANTED FAULTS: a program that does not say it, whose regions are given pages again at every turn; and the class of a mebibyte, which the heap asks the system for at each request.
func TestWhatIsGivenBackStaysInTheHeap(t *testing.T) {
	core.PlantAddressesNamed = true
	defer func() { core.PlantAddressesNamed = false }()
	src := func(size string) string {
		return `use win/print
use llvm/os
use windows/processthreadsapi
use windows/psapi

fn faults() (Nat) {
    (c, r) = psapi.K32GetProcessMemoryInfo_ex(processthreadsapi.GetCurrentProcess())
    c.PageFaultCount
}

export fn main() {
    was = faults()
    loop k = 0 {
        k >= 8 -> ()
        else -> {
            held = os.zero(os.region_raw(300000), 300000)
            loop i = 0 {
                i >= 200 -> ()
                else -> {
                    p = os.region_raw(` + size + `)
                    z = os.zero(p, ` + size + `)
                    r = os.release(p, ` + size + `)
                    again(i + 1)
                }
            }
            again(k + 1)
        }
    }
    print.print_str(if faults() - was < 5000 { "kept" } else { "given back" })
}
`
	}
	for _, target := range []string{"windows", "windows32"} {
		for _, size := range []string{"70000", "250000", "400000", "480000"} {
			if out, err := buildAndRun(t, src(size), target, ""); err != nil || strings.TrimSpace(out) != "kept" {
				t.Errorf("%s, %s bytes: %q, %v; want kept", target, size, out, err)
			}
		}
	}
	for _, size := range []string{"600000", "800000", "1000000"} { // past half a mebibyte, on 64 bits: the class is the heap's largest and no power of two
		if out, err := buildAndRun(t, src(size), "windows", ""); err != nil || strings.TrimSpace(out) != "kept" {
			t.Errorf("windows, %s bytes: %q, %v; want kept", size, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range []struct{ file, old, with, size string }{
		{"win32/os.oro", "        heap_keeps()\n", "", "400000"},
		{"windows/space.oro", "{ 1032192 }", "{ 1048576 }", "800000"},
	} {
		dir := filepath.Join(t.TempDir(), "targets")
		if err := os.CopyFS(dir, os.DirFS("../../targets")); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, filepath.FromSlash(f.file))
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(plantOnce(t, string(text), f.old, f.with)), 0o644); err != nil {
			t.Fatal(err)
		}
		if out := ranWith(t, dir, src(f.size)); strings.TrimSpace(out) != "given back" {
			t.Errorf("%s without %q: %q; want given back: the witness cannot fail", f.file, f.old, out)
		}
	}
}
