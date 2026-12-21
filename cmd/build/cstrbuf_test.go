package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// cbufWindow is the window's text, read by GetWindowTextA, handed back to
// Windows as the name of a file to create and then remove: the buffer itself
// at CreateFileA's and DeleteFileA's C-string parameter (ADR 0168), proven to
// hold its NUL by GetWindowTextA's promise, r > 0 ⇒ b[r] == 0. GUARD is the
// test the promise needs.
const cbufWindow = `use windows/winuser
use windows/windef
use windows/fileapi
use windows/handleapi
use llvm as x
use win/print

fn bit(c ∈ Bool) { if c { 1 } else { 0 } }

fn touch(w ∈ windef.HWND) {
    (b, r) = {
        var t := array { 0 : _ ∈ 0..63 }
        n = winuser.GetWindowTextA(w, t)
        (t, n)
    }
    ignore(print.print_int(r))
    case {
        GUARD -> {
            made = case fileapi.CreateFileA(b, 2^30, 0, 'none, 2, 128, 'none) {
                'some(h) -> {
                    ignore(handleapi.CloseHandle(h))
                    1
                }
                'none -> 0
            }
            ignore(print.print_int(made))
            ignore(print.print_int(bit(fileapi.DeleteFileA(b) != 0)))
        }
        else -> ignore(print.print_int(-1))
    }
}

export fn main() {
    case winuser.CreateWindowExA(0, "STATIC", "trp-cbuf.txt", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(w) -> {
            touch(w)
            ignore(winuser.DestroyWindow(w))
        }
        'none -> ignore(print.print_int(0))
    }
}
`

// A BUFFER HOLDING A C STRING IS ONE (ADR 0168). A C-string parameter's set is
// the bytes before the first NUL, and a byte table holding a NUL reaches it at
// the same address a String does, e_B(b) = b[0, μ(b)). So the window's text
// goes back to Windows as a file's name with no copy and no decode, on both
// triples, where the promise gives its NUL (r > 0); without the guard the
// promise says nothing and the call is refused, saying why. TinyRetroPad's
// LoadStartupFile is the dialog's path at CreateFileA, proven by
// GetOpenFileNameA's promise, an `ensure` about its struct's field.
//
// THE PLANTED FAULTS: no variant (the table refused as no String); the host's
// quantified `where` left to the opaque route; the dialog's promise not read;
// a hypothesis's ∃ kept whole; an ∃ goal without witnesses — each refuses a
// true program. And the soundness fault: the variant owing nothing, under
// which the unguarded program compiles, CreateFileA free to read past a
// buffer with no NUL.
func TestABufferHoldingACStringIsOne(t *testing.T) {
	guarded := strings.Replace(cbufWindow, "GUARD", "r > 0", 1)
	unguarded := strings.Replace(cbufWindow, "GUARD", "r >= 0", 1)
	for _, target := range []string{"windows", "windows32"} {
		out, err := buildAndRun(t, guarded, target, "")
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if got := strings.Join(strings.Fields(out), " "); got != "12 1 1" {
			t.Errorf("%s: printed %q, want 12 1 1: the text's 12 bytes, the file made and removed", target, got)
		}
	}
	_, err := buildAndRunNoExec(t, unguarded, "windows")
	// the old names the argument; the evaluator the variant's claim, `CreateFileA#nul1` requires ∃ i : p(i) == 0
	if !says(err, "argument 1 is a table where a C string is wanted|requires ∃ i ∈ 0..len(p) - 1 : p(i) == 0") || !strings.Contains(err.Error(), "CreateFileA") {
		t.Fatalf("the buffer with no promised NUL: want the refusal naming CreateFileA's argument 1, got %v", err)
	}
	emit.PlantNulUnclaimed = true
	_, err = buildAndRunNoExec(t, unguarded, "windows")
	emit.PlantNulUnclaimed = false
	if err != nil {
		t.Errorf("the variant owing nothing should pass the unguarded program, so the obligation is what refuses it: %v", err)
	}

	const dialog = `use win/print
use windows/fileapi
use windows/handleapi
use llvm as x
use dialogs

export fn main() {
    case dialogs.pick_open('none) {
        'some(p) -> case fileapi.CreateFileA(p, 2^31, 1, 'none, 3, 128, 'none) {
            'some(h) -> ignore(handleapi.CloseHandle(h))
            'none -> ignore(print.print_int(-2))
        }
        'none -> ignore(print.print_int(-1))
    }
}
`
	besideDialogs(t, dialog, "windows32", false)
	func() { // the evaluator's: a schema over the payload sees nothing of the join that made it, and the dialog's 0 is not known.
		// Since a condition on a claim's way is taken whatever it touches (reducerdel-2026-12-06 §4c), the case's tag test sees
		// the join too, so either rule proves the path alone: with the condition's rule planted away, the schema's is what proves
		// it, and planted away too, the path is refused. (And since an existential is tried at its set's ends, specj-2026-12-12, it
		// reads the path's last byte by itself: that is planted away throughout.)
		ir.PlantConditionByTouch, ir.PlantGuardEndsUntried = true, true
		defer func() {
			ir.PlantConditionByTouch, ir.PlantSchemaTableUnseen, ir.PlantGuardEndsUntried = false, false, false
		}()
		if err := besideDialogsErr(t, dialog, "windows32"); err != nil {
			t.Errorf("ir.PlantConditionByTouch alone: the schema's rule should still prove the dialog's path: %v", err)
		}
		ir.PlantSchemaTableUnseen = true
		if err := besideDialogsErr(t, dialog, "windows32"); err == nil {
			t.Error("ir.PlantSchemaTableUnseen: the dialog's path at CreateFileA should be refused with the three faults planted")
		}
	}()
	for _, f := range []struct {
		name  string
		plant *bool
		src   string
	}{
		{"no variant", &emit.PlantNoCStringVariant, guarded},
	} {
		*f.plant = true
		_, err := buildAndRunNoExec(t, f.src, "windows")
		*f.plant = false
		if err == nil {
			t.Errorf("%s: the window's text at CreateFileA should be refused with the fault planted", f.name)
		}
	}
}

// AN ∃ IS DECIDED BY A WITNESS (ADR 0168): an ∃ in Γ in positive position is a
// fresh constant, and an ∃ goal holds where some t of the index set is in its
// set and satisfies its body. The two dialogs' paths each hold a 0, by their
// promises, and a 0 common to both is promised nowhere: refused, as is a 0
// known only past the claim's set. THE PLANTED FAULTS, each a false claim
// accepted: the Skolem constants named alike, and a witness taken without its
// membership.
func TestAnExistentialIsDecidedByAWitness(t *testing.T) {
	const common = `use win/print
use dialogs

export fn main() {
    case dialogs.pick_open('none) {
        'some(p) -> case dialogs.pick_save('none, p) {
            'some(q) -> {
                assert ∃ i ∈ 0..len(p) - 1 : p[i] == 0 && q[i] == 0
                ignore(print.print_int(len(q)))
            }
            'none -> ignore(print.print_int(0))
        }
        'none -> ignore(print.print_int(-1))
    }
}
`
	const each = `use win/print
use dialogs

export fn main() {
    case dialogs.pick_open('none) {
        'some(p) -> case dialogs.pick_save('none, p) {
            'some(q) -> {
                assert (∃ i ∈ 0..len(p) - 1 : p[i] == 0) && (∃ j ∈ 0..len(q) - 1 : q[j] == 0)
                ignore(print.print_int(len(q)))
            }
            'none -> ignore(print.print_int(0))
        }
        'none -> ignore(print.print_int(-1))
    }
}
`
	const past = `use io

fn f(t ∈ Array(0..255)) (Int) where len(t) == 3 {
    case {
        t[2] == 0 -> {
            assert ∃ i ∈ 0..1 : t[i] == 0
            1
        }
        else -> 0
    }
}

export fn main() { io.print_int(f(array { 7, 8, 0 })) }
`
	if err := besideDialogsErr(t, each, "windows32"); err != nil {
		t.Fatalf("each path's own 0: %v", err)
	}
	for _, c := range []struct {
		name  string
		build func() error
	}{
		{"a common 0", func() error { return besideDialogsErr(t, common, "windows32") }},
		{"a 0 past the claim's set", func() error { _, err := buildAndRunNoExec(t, past, "go"); return err }},
	} {
		err := c.build()
		if err == nil || !strings.Contains(err.Error(), "assert") {
			t.Errorf("%s: want the assert refused, got %v", c.name, err)
		}
	}
}

// besideDialogsErr builds src beside TinyRetroPad's modules and answers the
// build's verdict alone.
func besideDialogsErr(t *testing.T, src, target string) error {
	t.Helper()
	_, err := besideTRP(t, src, target)
	return err
}

// besideTRP builds src for target beside TinyRetroPad's modules
// (examples/trp), answering the program's path and the build's verdict.
func besideTRP(t *testing.T, src, target string) (string, error) {
	return besideTRPWith(t, src, target, "", "")
}

// besideTRPWith is besideTRP with from written to in each module.
func besideTRPWith(t *testing.T, src, target, from, to string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	for _, m := range []string{"dialogs.oro", "file.oro", "find.oro", "title.oro", "document.oro", "status.oro", "font.oro", "printing.oro", "menus.oro", "goto.oro", "window.oro"} {
		mod, err := os.ReadFile(filepath.Join("..", "..", "examples", "trp", m))
		if err != nil {
			t.Fatal(err)
		}
		if from != "" {
			mod = []byte(strings.ReplaceAll(string(mod), from, to))
		}
		if err := os.WriteFile(filepath.Join(dir, m), mod, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "main.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "main.exe")
	return exe, run("../../targets", path, target, exe, "../../lib", false, false, "")
}

// trpLoad writes a file, loads it into a hidden window's text with
// TinyRetroPad's LoadStartupFile, reads the text back, and removes the file:
// the bytes written, whether it loaded, the text's count and bytes, whether
// it was removed. The path is a literal buffer holding its NUL.
const trpLoad = `use windows/winuser
use windows/fileapi
use windows/handleapi
use windows/processenv
use llvm as x
use win/print
use file

fn bit(c ∈ Bool) { if c { 1 } else { 0 } }

export fn main() {
    made = case fileapi.CreateFileA("trp-load.txt", 2^30, 0, 'none, 2, 128, 'none) {
        'some(h) -> {
            (put, ok) = fileapi.WriteFile(h, array { 104, 101, 108, 108, 111 })
            ignore(ok)
            ignore(handleapi.CloseHandle(h))
            put
        }
        'none -> -1
    }
    ignore(print.print_int(made))
    case winuser.CreateWindowExA(0, "STATIC", "", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(w) -> {
            loaded = file.load_file(w, array { 116, 114, 112, 45, 108, 111, 97, 100, 46, 116, 120, 116, 0 })
            ignore(print.print_int(bit(loaded)))
            (b, r) = {
                var t := array { 0 : _ ∈ 0..63 }
                n = winuser.GetWindowTextA(w, t)
                (t, n)
            }
            ignore(print.print_int(r))
            (put, ok) = fileapi.WriteFile(processenv.GetStdHandle(4294967285), b[0:r])
            ignore(put)
            ignore(ok)
            ignore(print.print_str(""))
            ignore(winuser.DestroyWindow(w))
        }
        'none -> ignore(print.print_int(0))
    }
    ignore(print.print_int(bit(fileapi.DeleteFileA("trp-load.txt") != 0)))
}
`

// TINYRETROPAD'S LOADSTARTUPFILE IN J (examples/trp/file.oro): the file a path
// buffer names, opened by CreateFileA with the buffer itself (ADR 0168), its
// size by GetFileSize, read into a table of size + 1 whose NUL the program
// stores, and that table set as the window's text by SetWindowTextA, a C
// string again. On both triples; and TinyRetroPad's own composition, the open
// dialog's path loaded, builds on windows32, the path proven a C string by
// GetOpenFileNameA's promise. THE PLANTED FAULT: a C function's result without
// its type's set, under which GetFileSize's count is no natural and the read's
// segment is refused.
func TestTinyRetroPadLoadsAFile(t *testing.T) {
	for _, target := range []string{"windows", "windows32"} {
		exe, err := besideTRP(t, trpLoad, target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		cmd := program(exe)
		cmd.Dir = filepath.Dir(exe)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: running it: %v\n%s", target, err, out)
		}
		if got := strings.Join(strings.Fields(string(out)), " "); got != "5 1 5 hello 1" {
			t.Errorf("%s: printed %q, want 5 1 5 hello 1", target, got)
		}
	}
	const picked = `use windows/winuser
use llvm as x
use win/print
use dialogs
use file

fn bit(c ∈ Bool) { if c { 1 } else { 0 } }

export fn main() {
    case winuser.CreateWindowExA(0, "STATIC", "", 2^31, 0, 0, 10, 10, 'none, 'none, 'none, 'none) {
        'some(w) -> {
            case dialogs.pick_open('some(w)) {
                'some(p) -> ignore(print.print_int(bit(file.load_file(w, p))))
                'none -> ignore(print.print_int(-1))
            }
            ignore(winuser.DestroyWindow(w))
        }
        'none -> ignore(print.print_int(0))
    }
}
`
	if _, err := besideTRP(t, picked, "windows32"); err != nil {
		t.Errorf("the open dialog's path loaded: %v", err)
	}
}

// A JOIN'S CONSTANT ARM IS READ AT ITS INDICES (reducerdel-2026-12-06 §4c's owed program; assessment-2026-12-06b §5 item 1): the
// dialog's path or a literal, joined, at CreateFileA's C-string parameter owes ∃ i ∈ 0..len(p) − 1 : p(i) == 0. Its negation is
// a ∀ over the join's table, instantiated at the index set, which is the union over the join's arms: the host's ∃ gives the
// first arm's Skolem index, and the literal arm gives each of its indices. The constants were taken before the arms were found,
// and the literal's index 1, where its 0 is, was never an instance. A literal with no 0 is refused. THE PLANTED FAULT takes
// the constants before the arms, and the correct program is refused.
func TestAJoinsConstantArmIsReadAtItsIndices(t *testing.T) {
	src := func(lit string) string {
		return "use win/print\nuse windows/fileapi\nuse windows/handleapi\nuse llvm as x\nuse dialogs\n\nexport fn main() {\n" +
			"    p = case dialogs.pick_open('none) { 'some(q) -> q; 'none -> " + lit + " }\n" +
			"    case fileapi.CreateFileA(p, 2^31, 1, 'none, 3, 128, 'none) {\n" +
			"        'some(h) -> ignore(handleapi.CloseHandle(h))\n        'none -> ignore(print.print_int(-2))\n    }\n}\n"
	}
	const owes = "requires ∃ i ∈ 0..len(p) - 1 : p(i) == 0"
	for _, target := range []string{"windows", "windows32"} {
		if err := besideDialogsErr(t, src("array { 65, 0 }"), target); err != nil {
			t.Errorf("%s: a literal arm holding its 0: %v", target, err)
		}
		if err := besideDialogsErr(t, src("array { 65, 66 }"), target); err == nil || !strings.Contains(err.Error(), owes) {
			t.Errorf("%s: a literal arm with no 0: want it refused naming the ∃, got %v", target, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantArmConstantsUnread, ir.PlantExitsUnasked = true, true // asked at each exit, the claim is of the literal itself
	defer func() { ir.PlantArmConstantsUnread, ir.PlantExitsUnasked = false, false }()
	if err := besideDialogsErr(t, src("array { 65, 0 }"), "windows"); err == nil {
		t.Error("with the constants taken before the join's arms, the literal arm's 0 was still found, so the test cannot see the rule")
	}
}
