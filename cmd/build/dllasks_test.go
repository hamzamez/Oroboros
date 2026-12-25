package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A DLL IS ASKED FOR WHAT IS CALLED IN IT: a name it does not have, or has in other letters, is refused where the program is built, and so is a DLL of the other processor. One it has is called, by its bare name and by
// stdcall's, and a DLL that is not there is not asked.
func TestADLLIsAskedForWhatIsCalledInIt(t *testing.T) {
	planted.Beside(t)
	const c = "int Twice(int n) { return 2 * n; }\nint __stdcall Thrice(int n) { return 3 * n; }\n"
	dll := func(dir, triple string) {
		if err := os.WriteFile(filepath.Join(dir, "own.c"), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, x := range [][]string{
			{"clang", "--target=" + triple, "-O2", "-ffreestanding", "-c", "own.c", "-o", "own.obj"},
			{"lld-link", "/dll", "/noentry", "/nodefaultlib", "/export:Twice", "/export:Thrice", "/out:ownlib.dll", "own.obj"},
		} {
			cmd := exec.Command(filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", x[0]+".exe"), x[1:]...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %v\n%s", x, err, out)
			}
		}
	}
	says := func(target, triple, name string) string {
		dir := t.TempDir()
		if triple != "" {
			dll(dir, triple)
		}
		if err := os.MkdirAll(filepath.Join(dir, "own"), 0o755); err != nil {
			t.Fatal(err)
		}
		for p, text := range map[string]string{
			"own/" + target + ".oro": "provides " + target + " own {\n    pub fn twice(n ∈ -2^31..2^31-1) (-2^31..2^31-1) { host expr call " + name + "(n) lib \"ownlib\" }\n" +
				"    pub fn thrice(n ∈ -2^31..2^31-1) (-2^31..2^31-1) { host expr call Thrice(n) stdcall lib \"ownlib\" }\n}\n",
			"p.oro": "use own\nuse io\nexport fn main() () { ignore(io.print_int(own.twice(4) + own.thrice(5))) }\n",
		} {
			if err := os.WriteFile(filepath.Join(dir, p), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		exe := filepath.Join(dir, "p.exe")
		if err := run("../../targets", filepath.Join(dir, "p.oro"), target, exe, "../../lib", false, false, ""); err != nil {
			return "refused: " + err.Error()
		}
		if triple == "" {
			return "built"
		}
		cmd := exec.Command(exe)
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			return "stopped"
		}
		return strings.TrimSpace(string(out))
	}
	const x64, x86 = "x86_64-pc-windows-msvc", "i686-pc-windows-msvc"
	const near = "ownlib.dll has no function twice, and has Twice"
	for _, c := range []struct{ target, triple, name, want string }{
		{"windows", x64, "Twice", "23"},
		{"windows32", x86, "Twice", "23"},
		{"windows", x64, "twice", near},
		{"windows", x64, "Double", "ownlib.dll has no function Double: Windows would not start the program"},
		{"windows", x86, "Twice", "is for another processor than windows's programs"},
		{"windows", "", "Double", "built"},
	} {
		if got := says(c.target, c.triple, c.name); !strings.Contains(got, c.want) {
			t.Errorf("%s of %q on %s: %q, want %q", c.name, c.triple, c.target, got, c.want)
		}
	}
	// the names of a DLL with thousands of them
	if names, _, err := dllExports(filepath.Join(os.Getenv("SystemRoot"), "System32", "kernel32.dll")); err != nil || !slices.Contains(names, "CreateFileW") || len(names) < 1000 {
		t.Errorf("kernel32's exports: %d of them, %v", len(names), err)
	}
	if !planted.Due(t) {
		return
	}
	PlantDLLNotAsked = true
	defer func() { PlantDLLNotAsked = false }()
	if got := says("windows", x64, "twice"); got != "stopped" {
		t.Errorf("PlantDLLNotAsked: the program is built and does not start, and it says %q", got)
	}
}
