package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/ir"
)

// A DEFINITION TAKES AN OPTION (ADR 0165): a sum at a definition's parameter
// is reduced away with the definition, its set a membership claim at the call,
// so `f(x ∈ Option(Int), d)` runs on four targets, 'some(0), 'some(30) and
// 'none twice: 1 31 1 1. At an entry point the tag would cross to another
// language's caller, and there it is still refused, saying so. The fault
// refuses every definition's, as before.
func TestADefinitionTakesAnOption(t *testing.T) {
	if testing.Short() {
		t.Skip("builds programs on four targets")
	}
	const src = `use io

fn f(x ∈ Option(Int), d ∈ Int) (Int) {
    case x { 'some(v) -> v + d; 'none -> d }
}

fn pick(i ∈ 0..9) { if i < 5 { 'some(i * 10) } else { 'none } }

export fn main() {
    loop i = 0 {
        i < 10 -> { io.print_int(f(pick(i), 1)); again(i + 3) }
        else -> ()
    }
}
`
	onFour(t, src, "1 31 1 1")
	core.PlantSumParamRefused = true
	defer func() { core.PlantSumParamRefused = false }()
	_, err := runOnMayFail(t, src, "go")
	core.PlantSumParamRefused = false
	if err == nil {
		t.Errorf("with every sum parameter refused the program still builds: the case cannot fail")
	}
	const export = "export fn g(x ∈ Option(Int)) (Int) { case x { 'some(v) -> v; 'none -> 0 } }\n"
	if _, err := runOnMayFail(t, export, "go"); err == nil || !strings.Contains(err.Error(), "entry point") {
		t.Errorf("an entry point taking an Option: %v, want it refused at the entry point", err)
	}
}

// besideDialogs builds src for target with TinyRetroPad's dialogs module
// (examples/trp/dialogs.oro) beside it, and runs it unless run is false.
func besideDialogs(t *testing.T, src, target string, exec bool) []int64 {
	t.Helper()
	dir := t.TempDir()
	mod, err := os.ReadFile(filepath.Join("..", "..", "examples", "trp", "dialogs.oro"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "dialogs.oro"), mod, 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "main.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "main.exe")
	if err := run("../../targets", path, target, exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("%s: %v", target, err)
	}
	if !exec {
		return nil
	}
	out, err := program(exe).CombinedOutput()
	if err != nil {
		t.Fatalf("%s: running it: %v\n%s", target, err, out)
	}
	var ns []int64
	for _, f := range strings.Fields(string(out)) {
		n, err := strconv.ParseInt(f, 10, 64)
		if err != nil {
			t.Fatalf("%s printed %q", target, out)
		}
		ns = append(ns, n)
	}
	return ns
}

// TINYRETROPAD'S FILE DIALOGS IN J (examples/trp/dialogs.oro): each dialog is a
// function into 1 + Path, the host's (BOOL, buffer) composed with the
// retraction. Asked for a template it is not given, OFN_ENABLETEMPLATEHANDLE,
// each fails before any window, past its size check (CDERR_LOCKRESFAILURE, 8),
// and answers 'none, on both triples. PickOpenFile and PickSaveFile, at
// TinyRetroPad's flags, build on windows32, the triple TinyRetroPad is for; the
// dialogs themselves need a person.
func TestTinyRetroPadsDialogs(t *testing.T) {
	const fails = `use win/print
use windows/commdlg
use dialogs

export fn main() {
    a = dialogs.open_with('none, 128, alloc(array { 0 : k ∈ 0..dialogs.cap - 1 }))
    ignore(print.print_int(case a { 'some(p) -> len(p); 'none -> -1 }))
    ignore(print.print_int(commdlg.CommDlgExtendedError()))
    b = dialogs.save_with('none, 128, alloc(array { 0 : k ∈ 0..dialogs.cap - 1 }))
    ignore(print.print_int(case b { 'some(p) -> len(p); 'none -> -1 }))
    ignore(print.print_int(commdlg.CommDlgExtendedError()))
}
`
	for _, target := range []string{"windows32", "windows"} {
		if n := besideDialogs(t, fails, target, true); len(n) != 4 || n[0] != -1 || n[1] != 8 || n[2] != -1 || n[3] != 8 {
			t.Errorf("%s: the dialogs answered %v, want 'none and CDERR_LOCKRESFAILURE twice (-1 8 -1 8)", target, n)
		}
	}
	const picks = `use win/print
use dialogs

export fn main() {
    case dialogs.pick_open('none) {
        'some(p) -> case dialogs.pick_save('none, p) {
            'some(q) -> ignore(print.print_int(len(q)))
            'none -> ignore(print.print_int(0))
        }
        'none -> ignore(print.print_int(-1))
    }
}
`
	besideDialogs(t, picks, "windows32", false)
}

// TWO PATHS ARE TWO SYMBOLS (the book's finding 130): `mod-1.oro` and
// `mod_1.oro` in one folder are two modules, their paths the files' names,
// and a program using both aliases each. Their `k`s, big enough that windows
// keeps each as a function (ADR 0113), were printed as one LLVM symbol, σ_J
// spelling the path's `-` as `_`: clang refused the second `define`, and with
// the define fixed alone the call template's own copy of the spelling sent
// every call to one module, a wrong answer. A symbol is the path as written
// and the member in J's spelling, one map for definitions and calls. Windows
// answers Go's on both triples; the fault, the path spelled again, does not.
func TestTwoPathsAreTwoSymbols(t *testing.T) {
	dir := t.TempDir()
	body := func(m string) string {
		return "pub fn k(n ∈ 0..1000) (Int) {\n" +
			"    loop i = 0, s = 0 {\n" +
			"        i < n -> {\n" +
			"            a = (s + i * " + m + ") % 1000003\n" +
			"            b = (a * 7 + i) % 1000003\n" +
			"            c = (b * 11 + a) % 1000003\n" +
			"            d = (c * 13 + b) % 1000003\n" +
			"            again(i + 1, (d * 17 + c) % 1000003)\n" +
			"        }\n" +
			"        else -> s\n" +
			"    }\n" +
			"}\n"
	}
	for name, m := range map[string]string{"mod-1.oro": "3", "mod_1.oro": "5"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body(m)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const src = `use io
use mod-1 as dash
use mod_1 as under

export fn main() {
    io.print_int(dash.k(10) + dash.k(11) + dash.k(12) + dash.k(13))
    io.print_int(under.k(10) + under.k(11) + under.k(12) + under.k(13))
}
`
	path := filepath.Join(dir, "main.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	build := func(target string) (string, error) {
		exe := filepath.Join(dir, target+".exe")
		if err := run("../../targets", path, target, exe, "../../lib", false, false, ""); err != nil {
			return "", err
		}
		out, err := program(exe).CombinedOutput()
		return strings.Join(strings.Fields(string(out)), " "), err
	}
	want, err := build("go")
	if err != nil || len(strings.Fields(want)) != 2 || strings.Fields(want)[0] == strings.Fields(want)[1] {
		t.Fatalf("go: %q, %v: the two modules' answers", want, err)
	}
	for _, target := range []string{"windows", "windows32"} {
		if got, err := build(target); err != nil || got != want {
			t.Errorf("%s: %q, %v, want Go's %q", target, got, err, want)
		}
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	ir.PlantPathSpelled = true
	defer func() { ir.PlantPathSpelled = false }()
	got, err := build("windows")
	ir.PlantPathSpelled = false
	if err == nil && got == want {
		t.Errorf("with the path spelled by σ_J windows still answers Go's %q: the case cannot fail", want)
	}
}
