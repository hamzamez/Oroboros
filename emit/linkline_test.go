package emit

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A module's imports, as ir/llvm prints them: kernel32's and user32's, a
// struct by value among them.
const importModule64 = `declare dllimport i32 @AppendMenuA(ptr, i32, i64, ptr)
declare dllimport ptr @GetStdHandle(i32)
declare dllimport void @ExitProcess(i32)
declare void @llvm.trap()
`

const importModule32 = `declare dllimport x86_stdcallcc i32 @AppendMenuA(ptr, i32, i32, ptr)
declare dllimport x86_stdcallcc ptr @GetStdHandle(i32)
declare dllimport x86_stdcallcc i32 @PtInRect(ptr, ptr byval([8 x i8]) align 4)
declare dllimport x86_stdcallcc void @ExitProcess(i32)
`

// AN IMPORT LIBRARY IS A FUNCTION OF THE PROGRAM AND ITS TRIPLE (ADR 0169, 0194,
// the triple's being what its code generator leaves free): one `.def` per DLL
// the module's declarations name, each export its symbol, decorated on i686
// with its stack bytes (a struct by value its size rounded to 4) and the
// decoration killed in the DLL's export by llvm-dlltool's -k. The expectations
// are literals, copied, not derived. The script reads nothing installed but
// LLVM: no SDK directory and no compiler environment; a symbol no declaration
// gives a DLL, and a triple whose ISA llvm-dlltool is not told, are refused.
func TestAnImportLibraryIsAFunctionOfTheProgram(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		dir, module string
		want        []ImportDef
		dlltool     string
	}{
		{"../targets/windows", importModule64, []ImportDef{
			{DLL: "kernel32", Exports: []string{"ExitProcess", "GetStdHandle"}},
			{DLL: "ntdll", Exports: []string{"__chkstk", "_fltused"}},
			{DLL: "user32", Exports: []string{"AppendMenuA"}}},
			`"!DLLTOOL!" -m i386:x86-64 -d kernel32.def -l kernel32.lib || exit /b 1`},
		{"../targets/windows32", importModule32, []ImportDef{
			{DLL: "kernel32", Exports: []string{"ExitProcess@4", "GetStdHandle@4"}},
			{DLL: "ntdll", Exports: []string{"_chkstk", "_fltused"}},
			{DLL: "user32", Exports: []string{"AppendMenuA@16", "PtInRect@12"}}},
			`"!DLLTOOL!" -m i386 -k -d user32.def -l user32.lib || exit /b 1`},
	} {
		tg, err := LoadTarget(c.dir)
		if err != nil {
			t.Fatal(err)
		}
		defs, err := tg.ImportDefs(tg.Triple, c.module)
		if err != nil {
			t.Fatal(err)
		}
		if got, want := fmt.Sprint(defs), fmt.Sprint(c.want); got != want {
			t.Errorf("%s: defs %s, want %s", c.dir, got, want)
		}
		got, err := buildScript(tg.Triple, defs, tg.Runtime != "")
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range []string{c.dlltool, "main.obj " + map[bool]string{true: "rt.obj ", false: ""}[tg.Runtime != ""] +
			"kernel32.lib ntdll.lib user32.lib -out:main.exe", "--target=" + tg.Triple + " "} {
			if !strings.Contains(got, w) {
				t.Errorf("%s: want %q in:\n%s", c.dir, w, got)
			}
		}
		for _, w := range []string{"Windows Kits", "-libpath", "vcvars", "Visual Studio", "{{"} {
			if strings.Contains(got, w) {
				t.Errorf("%s: the script reads %q:\n%s", c.dir, w, got)
			}
		}
		if again, _ := buildScript(tg.Triple, defs, tg.Runtime != ""); again != got {
			t.Errorf("%s: two calls with the same input built different scripts", c.dir)
		}
	}
	tg, err := LoadTarget("../targets/windows")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tg.ImportDefs(tg.Triple, "declare dllimport i32 @NoSuchFunction(i32)\n"); err == nil ||
		!strings.Contains(err.Error(), "ADR 0169") {
		t.Errorf("a symbol no declaration names was given a DLL: %v", err)
	}
	if _, err := buildScript("riscv64-unknown-windows", nil, false); err == nil || !strings.Contains(err.Error(), "ADR 0169") {
		t.Errorf("a triple with no known machine was built: %v", err)
	}
}

// `(lib "…")` parses onto the primitive and `(link …)` onto the target, and a
// `lib` with no string is refused rather than silently dropped.
func TestLibAndLinkParse(t *testing.T) {
	t.Parallel()
	parse := func(src string) (*Target, error) {
		forms, err := core.ReadTargetFormsIn(nil, src, "./t.oro", "t")
		if err != nil {
			return nil, err
		}
		return parseTarget("t", forms, "t.oro")
	}
	tg, err := parse(`backend llvm
link "kernel32" "ucrt"
link "vcruntime"
fn f(a ∈ Int) (Int) { host expr "call F" import "F" lib "user32" }`)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(tg.Link, " "); got != "kernel32 ucrt vcruntime" {
		t.Fatalf("link = %q", got)
	}
	if p := tg.Prims.At("f"); p.Lib != "user32" || p.Import != "F" {
		t.Fatalf("prim f: lib %q import %q", p.Lib, p.Import)
	}
	if _, err := parse(`fn f(a ∈ Int) (Int) { host expr "call F" lib user32 }`); err == nil {
		t.Fatal("(lib user32) with a bare name was accepted")
	}
	if _, err := parse(`link`); err == nil {
		t.Fatal("(link) naming nothing was accepted")
	}
}
