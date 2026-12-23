package build

import (
	"encoding/binary"
	"github.com/hamzamez/oroboros/planted"
	"os"
	"path/filepath"
	"testing"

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
