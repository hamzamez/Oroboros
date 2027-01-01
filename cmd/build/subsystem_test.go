package build

import (
	"encoding/binary"
	"github.com/hamzamez/oroboros/planted"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir/llvm"
)

// subsystemOf is what a built program asks Windows for, 2 a window's and 3 a console's: IMAGE_OPTIONAL_HEADER's Subsystem, 68 bytes into it for both widths, past the 24 of the signature and the file's header.
func subsystemOf(t *testing.T, target, src string) uint16 {
	t.Helper()
	dir := t.TempDir()
	p, art := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run("../../targets", p, target, art, "../../lib", false, false, ""); err != nil {
		t.Fatalf("%s: %v", target, err)
	}
	return subsystemIn(t, art)
}

func subsystemIn(t *testing.T, art string) uint16 {
	t.Helper()
	b, err := os.ReadFile(art)
	if err != nil {
		t.Fatal(err)
	}
	return binary.LittleEndian.Uint16(b[binary.LittleEndian.Uint32(b[60:])+24+68:])
}

// A WINDOW'S PROGRAM OPENS NO CONSOLE (ADR 0264; hamza, 2026-12-22): one that waits for a window's messages and itself uses no console. The program stores, so its runtime may write to standard error that memory is out, which is not the program's use of it. The same with a line printed is a console's,
// and so is one that waits for nothing. None is run. Planted: PlantConsoleAlways.
func TestAWindowsProgramOpensNoConsole(t *testing.T) {
	planted.Beside(t)
	const loop = `    var b := array { 0 : k ∈ 0..999 }
    s = loop n = 0, s = 0 {
        n < 1000 -> { (msg, r) = winuser.GetMessageA('none, 0, 0); b[n] := 1; again(n + 1, s + r mod 2) }
        else -> s + b[7]
    }
`
	const waits = "use windows/winuser\nexport fn main() {\n" + loop + "    s\n}\n"
	const prints = "use windows/winuser\nuse io\nexport fn main() {\n" + loop + "    io.print_int(s)\n    0\n}\n"
	const neither = "use windows/winuser\nexport fn main() { winuser.PostQuitMessage(0); 0 }\n"
	for _, target := range []string{"windows", "windows32"} {
		for _, c := range []struct {
			name, src string
			want      uint16
		}{{"waits", waits, 2}, {"waits and prints", prints, 3}, {"neither", neither, 3}} {
			if got := subsystemOf(t, target, c.src); got != c.want {
				t.Errorf("%s, a program that %s: subsystem %d, want %d", target, c.name, got, c.want)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	llvm.PlantConsoleAlways = true
	defer func() { llvm.PlantConsoleAlways = false }()
	if got := subsystemOf(t, "windows", waits); got != 3 {
		t.Errorf("PlantConsoleAlways: subsystem %d, so this test cannot fail", got)
	}
}

// A LIBRARY SAYS WHICH OF ITS CALLS WAIT (ADR 0264, item 5; the raylib session's wall 59): raylib waits for a window's messages inside its DLL, and every program of it opened a console. The line is the module's, and what stands outside the braces, which was read and forgotten, is refused. None is run.
// Planted: PlantOutsideForgotten.
func TestALibrarySaysItsCallsWait(t *testing.T) {
	dir := t.TempDir()
	lib := "../../lib" + string(os.PathListSeparator) + dir
	build := func(before, line, body string) (string, error) {
		t.Helper()
		src := before + "provides windows box {\n    " + line + `
    use windows/minwindef
    pub fn wait(ms ∈ minwindef.DWORD) () { host stmt call Sleep(ms) stdcall lib "kernel32" }
    pub fn say(ms ∈ minwindef.DWORD) () { host stmt call SetLastError(ms) stdcall lib "kernel32" }
}
`
		p, art := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
		if err := os.MkdirAll(filepath.Join(dir, "box"), 0o755); err != nil {
			t.Fatal(err)
		}
		for path, text := range map[string]string{filepath.Join(dir, "box", "windows.oro"): src, p: "use box\nexport fn main() { " + body + " }\n"} {
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return art, run("../../targets", p, "windows", art, lib, false, false, "")
	}
	for _, c := range []struct {
		line, body string
		want       uint16
	}{
		{"window wait", "box.wait(0)", 2},
		{"window `box`.wait", "box.wait(0)", 2},
		{"window wait", "box.say(0)", 3},
		{"", "box.wait(0)", 3},
		{"window wait\n    console say", "box.wait(0); box.say(0)", 3},
	} {
		art, err := build("", c.line, c.body)
		if err != nil {
			t.Errorf("%q: %v", c.line, err)
		} else if got := subsystemIn(t, art); got != c.want {
			t.Errorf("%q and %s: subsystem %d, want %d", c.line, c.body, got, c.want)
		}
	}
	for _, c := range []struct{ before, line, want string }{
		{"window `box`.wait\n", "", "`window` stands outside the `provides`"},
		{"link \"raylib\"\n", "", "`link` is a target's"},
		{"", "window nothing", "it declares no box.nothing"},
		{"", "window `windows/winuser`.GetMessageA", "names a call of its own"},
		{"", "triple \"x\"", "`triple` is of a target and of none of its modules"},
	} {
		if _, err := build(c.before, c.line, "box.wait(0)"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q%q: %v; want %q", c.before, c.line, err, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantOutsideForgotten = true
	defer func() { emit.PlantOutsideForgotten = false }()
	if _, err := build("window `nobody`.nothing\n", "", "box.wait(0)"); err != nil {
		t.Errorf("PlantOutsideForgotten: %v, so this test cannot see it", err)
	}
}
