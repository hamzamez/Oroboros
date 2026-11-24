package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"oroboros/core"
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
