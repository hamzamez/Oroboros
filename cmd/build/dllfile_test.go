package build

import (
	"debug/pe"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A LIBRARY'S NAME IS ITS FILE'S as Windows' loader reads it: .dll is added to one with no extension, and the printers' library is winspool.drv.
func TestALibrarysFileIsNamed(t *testing.T) {
	planted.Beside(t)
	for lib, file := range map[string]string{"user32": "user32.dll", "api-ms-win-core-file-l1-1-0": "api-ms-win-core-file-l1-1-0.dll", "winspool.drv": "winspool.drv", "windows.networking.dll": "windows.networking.dll"} {
		if got := emit.DLLFile(lib); got != file {
			t.Errorf("%s is %s, want %s", lib, got, file)
		}
	}
	asks := func(target string) (string, []string) {
		dir := t.TempDir()
		if err := os.MkdirAll(filepath.Join(dir, "own"), 0o755); err != nil {
			t.Fatal(err)
		}
		for p, text := range map[string]string{
			"own/" + target + ".oro": "provides " + target + " own {\n    pub fn closed(h ∈ Option(ptr)) (-2^31..2^31-1) { host expr call ClosePrinter(h) stdcall lib \"winspool.drv\" }\n}\n",
			"p.oro":                  "use own\nuse io\nexport fn main() () { io.print_int(own.closed('none)) }\n",
		} {
			if err := os.WriteFile(filepath.Join(dir, p), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		exe := filepath.Join(dir, "p.exe")
		if err := run("../../targets", filepath.Join(dir, "p.oro"), target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		f, err := pe.Open(exe)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		syms, err := f.ImportedSymbols()
		if err != nil {
			t.Fatal(err)
		}
		var from []string
		for _, s := range syms {
			if n, lib, _ := strings.Cut(s, ":"); n == "ClosePrinter" {
				from = append(from, strings.ToLower(lib))
			}
		}
		out, err := exec.Command(exe).Output()
		if err != nil {
			return "Windows does not start it", from
		}
		return strings.TrimSpace(string(out)), from
	}
	for _, target := range []string{"windows", "windows32"} {
		if out, from := asks(target); out != "0" || !slices.Equal(from, []string{"winspool.drv"}) {
			t.Errorf("%s: ClosePrinter of no printer answers %q, asked of %v; want 0, of winspool.drv", target, out, from)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantEveryLibraryIsDll = true
	defer func() { emit.PlantEveryLibraryIsDll = false }()
	if out, from := asks("windows"); out == "0" || !slices.Equal(from, []string{"winspool.drv.dll"}) {
		t.Errorf("PlantEveryLibraryIsDll: it ran, %q, and asked %v: the test cannot see it", out, from)
	}
}
