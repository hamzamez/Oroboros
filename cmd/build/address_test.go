package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

const addressHead = "use win/print\nuse windows/winnt\nuse windows/winbase\nuse windows/heapapi\nuse windows/fileapi\n" +
	"use windows/processenv\nuse llvm/str\nuse llvm/os as los\nuse llvm\n"

// A PROGRAM HAS NO ADDRESSES (ADR 0084 item 3, core/address.go; finding 213). Each program below compiled, and what
// it did was to crash, to corrupt the heap, or to read memory that is nobody's: the domain of an operation over
// addresses (mapped, this region's, not yet freed) is stated by no header and decided by nothing. Each is refused
// now, naming the operation and where in its header the address is, on both triples.
func TestAProgramHasNoAddresses(t *testing.T) {
	for _, c := range []struct{ name, body, why string }{
		{"RtlZeroMemory of NULL", "ignore(winnt.RtlZeroMemory(llvm.null(), 8))", "`windows/winnt`.RtlZeroMemory has an address (ptr) as its parameter p"},
		{"a byte stored at an integer", "ignore(llvm.store_zero(llvm.pointer(1234567)))", "llvm.store_zero has an address (ptr) as its parameter p"},
		{"a block freed twice", "p = heapapi.HeapAlloc(heapapi.GetProcessHeap(), 8, 64)\n" +
			"ignore(heapapi.HeapFree(heapapi.GetProcessHeap(), 0, p))\nignore(heapapi.HeapFree(heapapi.GetProcessHeap(), 0, p))", "`windows/heapapi`.Heap"},
		{"a region released that is none", "ignore(los.release(llvm.offset(llvm.null(), 64), 64))", "`llvm/os`.release has an address (ptr) as its parameter p"},
		{"a string at an integer", "ignore(print.print_str(str.at(llvm.pointer(1234567))))", "`llvm/str`.at has an address (ptr) as its parameter p"},
		{"a result written at an integer", "expect 'some(out) = processenv.GetStdHandle(1) else \"no output\"\nignore(fileapi.SetFilePointerEx(out, 0, 'some(llvm.pointer(1234567)), 0))", "llvm.pointer has an address (ptr) as its result"},
		{"the name of NULL", "ignore(llvm.null())", "llvm.null has an address (ptr) as its result"},
		// and no value of another set is one
		{"an integer as an optional pointer", "expect 'some(out) = processenv.GetStdHandle(1) else \"no output\"\nignore(fileapi.SetFilePointerEx(out, 0, 'some(1234567), 0))", "an integer literal is Int, but ptr is required here"},
		{"a string as one", "expect 'some(out) = processenv.GetStdHandle(1) else \"no output\"\nignore(fileapi.SetFilePointerEx(out, 0, 'some(\"abc\"), 0))", "a string literal is String, but ptr is required here"},
		{"a handle as one", "expect 'some(h) = processenv.GetStdHandle(1) else \"no output\"\nignore(fileapi.SetFilePointerEx(h, 0, 'some(h), 0))", "HANDLE, but ptr is required here"},
		{"the command line as one", "p = processenv.GetCommandLineA()\nexpect 'some(out) = processenv.GetStdHandle(1) else \"no output\"\nignore(fileapi.SetFilePointerEx(out, 0, 'some(p), 0))", "CommandLine, but ptr is required here"},
		{"an integer as the command line", "print.print_int(winbase.lstrlenA(1234567))", "an integer literal is Int, but `windows/processenv`.CommandLine is required here"},
		{"the address of a copy as the command line", "var b := array { 0 : _ ∈ 0..31 }\np = winbase.lstrcpynA(b, processenv.GetCommandLineA(), 32)\nprint.print_int(winbase.lstrlenA(p))",
			"LPSTR, but `windows/processenv`.CommandLine is required here"},
	} {
		src := addressHead + "export fn main() {\n" + c.body + "\n}\n"
		for _, tg := range []string{"windows", "windows32"} {
			if _, err := buildOnly(t, src, tg); err == nil || !strings.Contains(err.Error(), c.why) {
				t.Errorf("%s on %s: want refused (%s), got %v", c.name, tg, c.why, err)
			}
		}
	}
	// A SET OF THEM IN A HEADER: an entry point's caller would give one
	const use = "expect 'some(out) = processenv.GetStdHandle(1) else \"no output\"\nignore(fileapi.SetFilePointerEx(out, 0, 'some(%), 0))\n0 }\nexport fn main() { () }\n"
	for _, c := range []struct{ name, src string }{
		{"a parameter", "export fn f(p ∈ ptr) (Int) {\n" + strings.Replace(use, "%", "p", 1)},
		{"by a set of the program's", "set P = ptr\nexport fn f(p ∈ P) (Int) {\n" + strings.Replace(use, "%", "p", 1)},
		{"in a record", "export fn f(r ∈ record { p ∈ ptr }) (Int) {\n" + strings.Replace(use, "%", "r.p", 1)},
	} {
		const why = "f: its header has ptr, the set of addresses, and a program has none"
		if _, err := buildOnly(t, addressHead+c.src, "windows"); err == nil || !strings.Contains(err.Error(), why) {
			t.Errorf("%s: want refused (%s), got %v", c.name, why, err)
		}
	}
	// WHAT STAYS: an unwanted pointer is 'none, and the process's command line is read
	const ok = "export fn main() {\n    p = processenv.GetCommandLineA()\n    n = winbase.lstrlenA(p)\n" +
		"    var b := array { 0 : _ ∈ 0..31 }\n    ignore(winbase.lstrcpynA(b, p, 32))\n" +
		"    print.print_int(if n > 0 && b[0] != 0 { 1 } else { 0 })\n" +
		"    s = seek('none)\n    print.print_int(if s >= -1 { 0 } else { 2 })\n}\n" +
		"fn seek(np ∈ Option(ptr)) (Int) {\n    expect 'some(out) = processenv.GetStdHandle(4294967285) else \"no output\"\n    fileapi.SetFilePointerEx(out, 0, np, 1)\n}\n"
	for _, tg := range []string{"windows", "windows32"} {
		if got, err := runOnMayFail(t, addressHead+ok, tg); err != nil || got != "1 0" {
			t.Errorf("what stays, on %s: want 1 0, got %q, %v", tg, got, err)
		}
	}
	// THE FAULTS, each shown by a program that compiles under it: the names unread, the headers' sets unread
	named := addressHead + "export fn main() { ignore(print.print_str(str.at(llvm.pointer(1234567)))) }\n"
	core.PlantAddressesNamed = true
	_, err := buildOnly(t, named, "windows")
	core.PlantAddressesNamed = false
	if err != nil {
		t.Errorf("planted, the names unread: %v; want it to compile", err)
	}
	head := addressHead + "export fn f(p ∈ ptr) (Int) {\n" + strings.Replace(use, "%", "p", 1)
	core.PlantAddressSetFree = true
	_, err = buildOnly(t, head, "windows")
	core.PlantAddressSetFree = false
	if err != nil {
		t.Errorf("planted, the headers' sets unread: %v; want it to compile", err)
	}
}

// A LIBRARY'S FRAGMENT IS NO TARGET: `provides windows M` in a library file writes the module's definitions for the
// target, and their terms are a program's, checked as one, so they have no addresses either. Planted: the fragment
// trusted as the target's own files are, and it compiles.
func TestAFragmentHasNoAddresses(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	write("mem/windows.oro", "provides windows mem/host {\n    use llvm\n    use llvm/str\n"+
		"    pub fn peek(a ∈ 0..2^40) (String) { str.at(llvm.pointer(a)) }\n}\n")
	p := write("p.oro", "use win/print\nuse mem/host\nexport fn main() { ignore(print.print_str(host.peek(1234567))) }\n")
	build := func() error {
		return run("../../targets", p, "windows", filepath.Join(dir, "p.exe"), "../../lib", false, false, "")
	}
	if err := build(); err == nil || !strings.Contains(err.Error(), "peek") || !strings.Contains(err.Error(), "has an address (ptr)") {
		t.Errorf("a fragment's definition naming an operation over addresses: %v", err)
	}
	core.PlantFragmentIsTarget = true
	defer func() { core.PlantFragmentIsTarget = false }()
	if err := build(); err != nil {
		t.Errorf("planted, a fragment trusted as the target is: %v; want it to compile", err)
	}
}
