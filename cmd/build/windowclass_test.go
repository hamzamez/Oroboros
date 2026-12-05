package main

import (
	"os"
	"strings"
	"testing"

	"oroboros/emit"
)

// A WINDOW'S CLASS IS A KIND (ADR 0201, finding 216). A message's number from WM_USER up is its class's: 1078 asks a
// rich edit control which line a character is on, and gives a tooltip an address to read. So a class's messages take
// its windows, a host type of their own, which its Create alone makes: CreateWindowExA at the class's name, a C string
// constant among the call's arguments. `window` is its HWND, what every window's function takes, and there is no way back.
func TestAWindowsClassIsAKind(t *testing.T) {
	const right = `use win/print
use windows/winuser
use windows/richedit
use windows/libloaderapi
set S = record { e ∈ Option(richedit.RICHEDIT) }
fn on(e ∈ richedit.RICHEDIT) () {
    ignore(winuser.SetWindowTextA(richedit.window(e), "one two"))
    ignore(richedit.ExSetSel(e, record { cpMin : 1, cpMax : 5 }))
    (cr, r) = richedit.ExGetSel(e)
    ignore(print.print_int(cr.cpMin * 10 + cr.cpMax))
}
fn step(s ∈ S inout) () { case s.e { 'some(e) -> on(e); 'none -> ignore(print.print_str("none")) } }
export fn main() {
    ignore(case libloaderapi.LoadLibraryA("Msftedit.dll") { 'some(m) -> 1; 'none -> 0 })
    var s := record { e : 'none }
    step(s)
    s.e := richedit.Create(0, "", 4, 0, 0, 200, 100, 'none)
    step(s)
    ignore(winuser.RegisterClassA(record { style : 0, lpfnWndProc : fn(h, m, w, l) { step(s); 0 }, cbClsExtra : 0, cbWndExtra : 0,
        hInstance : 'none, hIcon : 'none, hCursor : 'none, hbrBackground : 'none, lpszClassName : "OroKind" }))
}
`
	for _, tg := range []string{"windows", "windows32"} {
		if got, err := runOnMayFail(t, right, tg); err != nil || got != "none 15" {
			t.Errorf("on %s: want none 15, got %q, %v", tg, got, err)
		}
	}
	tip, err := os.ReadFile("../../experiments/lent/class/tip_line.oro")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, src, why string }{
		{"a message of another class's", string(tip), "`windows/richedit`.ExLineFromChar: w is `windows/windef`.HWND, but `windows/richedit`.RICHEDIT is required here"},
		{"a window where a rich edit is", strings.Replace(right, "richedit.Create(0, \"\", 4, 0, 0, 200, 100, 'none)",
			"winuser.CreateWindowExA(0, \"tooltips_class32\", \"\", 2^31, 0, 0, 1, 1, 'none, 'none, 'none, 'none)", 1), "RICHEDIT"},
		{"a rich edit where a window is", strings.Replace(right, "richedit.window(e)", "e", 1), "e is `windows/richedit`.RICHEDIT, but `windows/windef`.HWND is required here"},
	} {
		if _, err := buildOnly(t, c.src, "windows"); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: want refused (%s), got %v", c.name, c.why, err)
		}
	}
	// a C string constant: no NUL in it, and only where the prototype has a C string
	for _, c := range []struct{ args, why string }{
		{`xs, "A", t, 0, `, ""},
		{`xs, "A\u{0}B", t, 0, `, "a C string constant ends at its first NUL"},
		{`"A", "B", t, xs, `, `the string "A" at argument 1 is where CreateWindowExA has `},
	} {
		dir := t.TempDir()
		if err := os.MkdirAll(dir+"/windows", 0o755); err != nil {
			t.Fatal(err)
		}
		mod := "module windows/badclass {\n    use windows/windef\n    use windows/minwindef\n" +
			"    fn Create(xs ∈ minwindef.DWORD, t ∈ String, x ∈ minwindef.INT) (r ∈ Option(windef.HWND)) where nulfree(t) " +
			"{ host expr call CreateWindowExA(" + c.args + "x, 0, 0, 0, NULL, NULL, NULL, NULL) stdcall lib \"user32\" niche NULL }\n}\n"
		if err := os.WriteFile(dir+"/windows/badclass.oro", []byte(mod), 0o644); err != nil {
			t.Fatal(err)
		}
		_, err := emit.LoadTargetLayers("windows", []string{dir, "../../targets"})
		if c.why == "" && err != nil || c.why != "" && (err == nil || !strings.Contains(err.Error(), c.why)) {
			t.Errorf("%s: want %q, got %v", c.args, c.why, err)
		}
	}
	// planted: a kind no struct holds an Option of has none, and the program's own state cannot hold its window
	emit.PlantKindNoOption = true
	_, err = buildOnly(t, right, "windows")
	emit.PlantKindNoOption = false
	if err == nil {
		t.Error("with no Option of the kind the program should be refused, so the witness can fail")
	}
}

// A HANDLE THAT IS AN ADDRESS IN THIS PROCESS IS A KIND OF ITS OWN (ADR 0146, the book's findings 219 and 221): FindNextFileA
// follows a search's, GlobalFree a block's, where every other HANDLE is the kernel's number; and InitOnceExecuteOnce
// follows its block's one field, so a block is one Windows made, block(Ptr) a symbol it alone gives (ADR 0200).
func TestAHandleThatIsAnAddressIsAKind(t *testing.T) {
	const head = "use win/print\nuse windows/fileapi\nuse windows/winbase\nuse windows/processenv\nuse windows/synchapi\nexport fn main() {\n"
	const std = "processenv.GetStdHandle(4294967285)"
	for _, c := range []struct{ name, body, why string }{
		{"a HANDLE for a search", "    (d, r) = fileapi.FindNextFileA(" + std + ")\n    ignore(print.print_int(r))", "HANDLE, but `windows/fileapi`.FIND is required here"},
		{"a HANDLE for a block of memory", "    ignore(winbase.GlobalFree('some(" + std + ")))", "HANDLE, but `windows/minwindef`.HGLOBAL is required here"},
		{"a block the program made", "    var o := record { Ptr : 1234567 }\n    ignore(print.print_int(synchapi.InitOnceExecuteOnce(o, fn(a, c) { 1 })))",
			"InitOnceExecuteOnce requires `windows/synchapi`.block(1234567)"},
		{"a block the program changed", "    var o := synchapi.InitOnceInitialize()\n    o.Ptr := o.Ptr / 2\n    ignore(print.print_int(synchapi.InitOnceExecuteOnce(o, fn(a, c) { 1 })))",
			"InitOnceExecuteOnce requires `windows/synchapi`.block("},
	} {
		for _, tg := range []string{"windows", "windows32"} {
			if _, err := buildOnly(t, head+c.body+"\n}\n", tg); err == nil || !strings.Contains(err.Error(), c.why) {
				t.Errorf("%s on %s: want refused (%s), got %v", c.name, tg, c.why, err)
			}
		}
	}
	once, err := os.ReadFile("../../examples/callbacks/once.oro")
	if err != nil {
		t.Fatal(err)
	}
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	emit.PlantRefFieldOpaque = true
	_, err = buildOnly(t, string(once), "windows")
	emit.PlantRefFieldOpaque = false
	if err == nil {
		t.Error("with a field read through a reference opaque, once should be refused, so the witness can fail")
	}
}
