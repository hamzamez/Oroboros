package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// trpWindow is TinyRetroPad's window, not shown, loaded from its command line and sent commands; no dialog is opened.
const trpWindow = `use win/print
use windows/winuser
use windows/windef
use windows/commdlg
use windows/libloaderapi
use llvm as x
use document
use menus
use window

fn bit(b) { if b { 1 } else { 0 } }
fn say(n ∈ Int) { ignore(print.print_int(n)) }
fn titled(h ∈ windef.HWND) (Int) {
    var t := array { 0 : _ ∈ 0..63 }
    winuser.GetWindowTextA(h, t)
}

export fn main() {
    ignore(case libloaderapi.LoadLibraryA("Msftedit.dll") { 'some(m) -> 1; 'none -> 0 })
    var s := record { edit : 'none, bar : 'none, find : 'none, find_msg : 0, path : array { 0 : _ ∈ 0..127 }, dirty : false,
        wraps : true, shown : false }
    var fr := record { hwndOwner : 'none, Flags : 1, lpstrFindWhat : alloc(array { 0 : _ ∈ 0..127 }),
        lpstrReplaceWith : alloc(array { 0 : _ ∈ 0..127 }) }
    wc = record { style : 0, lpfnWndProc : fn(h, m, w, l) { window.step(s, fr, h, m, w, l) }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroTrp" }
    a = winuser.RegisterClassA(wc)
    case winuser.CreateWindowExA(0, "OroTrp", "", 13565952, 0, 0, 400, 300, 'none, 'none, 'none, x.null()) {
        'some(h) -> {
            case s.edit {
                'some(e) -> {
                    window.load(s, h, e, document.startup_file(window.command_line()))
                    say(titled(h))
                    say(winuser.SendMessageA(e, 14, 0, 0))
                    say(bit(s.dirty))
                    ignore(winuser.SendMessageA(h, 273, menus.cmd_select_all, 0))
                    ignore(winuser.SendMessageA(h, 273, menus.cmd_delete, 0))
                    say(winuser.SendMessageA(e, 14, 0, 0))
                    say(bit(s.dirty))
                    ignore(winuser.SendMessageA(h, 273, menus.cmd_time, 0))
                    say(bit(winuser.SendMessageA(e, 14, 0, 0) > 8))
                    say(bit(s.shown))
                    ignore(winuser.SendMessageA(h, 273, menus.cmd_status, 0))
                    say(bit(s.shown))
                    case s.bar { 'some(b) -> say(bit(titled(b) > 8)); 'none -> say(-1) }
                    ignore(winuser.SendMessageA(h, 273, menus.cmd_wrap, 0))
                    say(bit(s.wraps))
                    ignore(winuser.SendMessageA(h, 273, menus.cmd_wrap, 0))
                    say(bit(s.wraps))
                    (rc, r) = winuser.GetClientRect(h)
                    ignore(r)
                    (er, r2) = winuser.GetClientRect(e)
                    ignore(r2)
                    say(bit(rc.bottom - er.bottom >= 20 && er.bottom > 0))
                    ignore(winuser.SendMessageA(h, 273, menus.cmd_save, 0))
                    say(bit(s.dirty))
                    p = s.path
                    say(p[0])
                    say(window.accelerator(83, true, true) - window.accelerator(83, true, false))
                    say(window.accelerator(83, false, false) + window.accelerator(65, true, false))
                    ignore(winuser.SendMessageA(h, 273, menus.cmd_new, 0))
                    say(titled(h))
                    say(winuser.SendMessageA(e, 14, 0, 0))
                    say(s.path[0])
                    ignore(winuser.SendMessageA(h, 273, menus.cmd_exit, 0))
                    (msg, g) = winuser.GetMessageA('none, 0, 0)
                    say(bit(g == 0 || msg.message == 18 || g > 0))
                }
                'none -> say(-1)
            }
        }
        'none -> say(-2)
    }
}
`

// TINYRETROPAD'S WINDOW IN J (examples/trp/window.oro), on both triples: the file its command line names, its commands, and the whole
// program (trp.oro) run on a file and closed.
func TestTinyRetroPadsWindow(t *testing.T) {
	for _, target := range []string{"windows", "windows32"} {
		exe, err := besideTRP(t, trpWindow, target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		dir := t.TempDir()
		f := filepath.Join(dir, "hello.txt")
		if err := os.WriteFile(f, []byte("one\r\ntwo\r\nthree"), 0o644); err != nil {
			t.Fatal(err)
		}
		cmd := program(exe, "hello.txt")
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		// "hello.txt - Notepad"; 15 bytes; not changed; all deleted; changed; the date; the bar; the wrap; the edit control above the bar;
		// saved; 'h'; Save As is Save's next but one; no key; "Untitled - Notepad", empty, no path; gone
		const want = "19 15 0 0 1 1 0 1 1 0 1 1 0 104 259 0 18 0 0 1"
		if got := strings.Join(strings.Fields(string(out)), " "); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", target, got, err, want)
		}
		if b, err := os.ReadFile(f); err != nil || !strings.Contains(string(b), fmt.Sprint(time.Now().Year())) {
			t.Errorf("%s: the file holds %q, %v", target, b, err)
		}
		// the program, closed by its system menu's message
		exe, err = buildTRP(t, target)
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		run := exec.Command(exe, f)
		if err := run.Start(); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- run.Wait() }()
		closed := false
		for k := 0; k < 100 && !closed; k++ {
			select {
			case err := <-done:
				closed = true
				if err != nil {
					t.Errorf("%s: the program ended with %v", target, err)
				}
			case <-time.After(100 * time.Millisecond):
				_ = exec.Command("taskkill", "/pid", fmt.Sprint(run.Process.Pid)).Run() // WM_CLOSE
			}
		}
		if !closed {
			_ = run.Process.Kill()
			t.Errorf("%s: the program does not close", target)
		}
	}
}

// buildTRP builds examples/trp/trp.oro.
func buildTRP(t *testing.T, target string) (string, error) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "examples", "trp", "trp.oro"))
	if err != nil {
		return "", err
	}
	return besideTRP(t, string(b), target)
}
