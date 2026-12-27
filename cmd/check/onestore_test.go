package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// ONE TREE'S PROGRAMS KEEP ONE STORE (compilerCode): a program that holds the command's compiler and is not it reads what the command proved, and what it proves is stored where the command looks.
func TestATestProgramReadsTheCommandsStore(t *testing.T) {
	t.Parallel()
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	oro := filepath.Join(dir, "oro.exe")
	code, err := compilerCode(root, oro)
	if err != nil {
		t.Fatal(err)
	}
	// stores is how many programs' folders are in the store once the command and other each compiled one program
	stores := func(name string, code []string) int {
		t.Helper()
		other := filepath.Join(dir, name+".exe")
		args := append([]string{"build", "-buildvcs=false"}, code...) // with the library, so that it is another program
		build := exec.Command("go", append(args, "-o", other, "./cmd/oro")...)
		build.Dir = root
		if b, err := build.CombinedOutput(); err != nil {
			t.Fatalf("%v: %s", err, b)
		}
		store := filepath.Join(dir, name)
		for _, exe := range []string{oro, other} {
			run := exec.Command(exe, "gen", "-root=.", "-target=go", "-o="+filepath.Join(dir, "p.go"), "examples/logic/sum.oro")
			run.Dir = root
			run.Env = append(os.Environ(), "ORO_CACHE_DIR="+store)
			if b, err := run.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, b)
			}
		}
		n := 0
		ds, _ := os.ReadDir(store)
		for _, d := range ds {
			if d.IsDir() && len(d.Name()) == 16 { // a program's, and no `builds` or `parts`
				n++
			}
		}
		return n
	}
	if n := stores("said", code); n != 1 {
		t.Errorf("%d stores, want one", n)
	}
	if !planted.Due(t) {
		return
	}
	if n := stores("unsaid", nil); n != 2 { // PlantCodeUnsaid's flags
		t.Errorf("PlantCodeUnsaid: %d stores, want 2, or this test cannot see it", n)
	}
}
