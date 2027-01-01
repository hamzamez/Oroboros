package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A SET OF A MODULE THAT IS NOT USED is refused saying so (the raylib session's wall 58, 2027-01-01). `ms ∈ minwindef.DWORD` in a `provides` whose braces use no such module was "no C type", of a set that is C's own, and who read it looked at the set.
// PLANTED: no more than that is said.
func TestASetOfAModuleNotUsed(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	dir := t.TempDir()
	main := filepath.Join(dir, "p.oro")
	if err := os.MkdirAll(filepath.Join(dir, "zero"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(path, text string) {
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(main, "use zero\nexport fn main() { zero.wait(0) }\n")
	said := func(before, in, set, host string) string {
		t.Helper()
		write(filepath.Join(dir, "zero", "windows.oro"), before+"provides windows zero {\n"+in+"    pub fn wait(ms ∈ "+set+") () { host stmt call "+host+" stdcall lib \"kernel32\" }\n}\n")
		err := Run(Options{Targets: "../../targets", Src: main, Target: "windows", Name: "t", Package: "main", Out: filepath.Join(dir, "p.ll"), Path: dir + string(os.PathListSeparator) + "../../lib"})
		if err == nil {
			return ""
		}
		return err.Error()
	}
	const use = "    use windows/minwindef\n"
	if got := said("", use, "minwindef.DWORD", "Sleep(ms)"); got != "" {
		t.Errorf("with its module used it is refused: %s", got)
	}
	const want = "no module used here as minwindef has a set DWORD, and one is used inside the braces of the `provides`, `use PATH/minwindef`"
	for _, c := range []struct{ before, in, set, host, want string }{
		{"", "", "minwindef.DWORD", "Sleep(ms)", want},
		{"", "", "minwindef.DWORD", "Sleep", want},
		{"use windows/minwindef\n", "", "minwindef.DWORD", "Sleep(ms)", "a `use` stands outside the `provides`"}, // a file's own use is not the braces'
		{"", use, "minwindef.DWORDS", "Sleep(ms)", "no module used here as minwindef has a set DWORDS"},
	} {
		if got := said(c.before, c.in, c.set, c.host); !strings.Contains(got, c.want) {
			t.Errorf("%q, %q, %s, %s: refused as %q", c.before, c.in, c.set, c.host, got)
		}
	}
	emit.PlantUnusedModuleUnsaid = true
	defer func() { emit.PlantUnusedModuleUnsaid = false }()
	if got := said("", "", "minwindef.DWORD", "Sleep(ms)"); got == "" || strings.Contains(got, "no module used here") {
		t.Errorf("PlantUnusedModuleUnsaid: %q", got)
	}
}
