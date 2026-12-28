package emit

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A MODULE IS SOUGHT ONCE A LOAD (libTexts): what the library's fragments use, `int` by most of them, was looked for along the folders at each `use` that named it. The same texts are read, each once.
func TestAModuleIsSoughtOnceALoad(t *testing.T) {
	d := t.TempDir()
	for name, text := range map[string]string{"one.oro": "use two\nuse three\nuse nowhere\n", "two.oro": "use three\nuse nowhere\n", "three.oro": "use two\nuse nowhere\n"} {
		if err := os.WriteFile(filepath.Join(d, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ask := func() (sought, said int) {
		r := &libTexts{dirs: []string{d}, read: map[string]bool{}}
		was := ModulesSought.Get()
		r.text("use one\nuse two\n")
		return int(ModulesSought.Get() - was), len(r.said)
	}
	if sought, said := ask(); sought != 4 || said != 4 {
		t.Errorf("%d modules sought and %d texts read, want 4 and 4", sought, said)
	}
	if !planted.Due(t) {
		return
	}
	PlantModuleSoughtEach = true
	defer func() { PlantModuleSoughtEach = false }()
	if sought, said := ask(); sought <= 4 || said != 4 {
		t.Errorf("looked for at each `use`: %d sought and %d texts, want more than 4 and the same 4", sought, said)
	}
}

// A TOOL IS SOUGHT ONCE A PATH (ToolPath): the same answer as the system's, another under another PATH, and the one it finds now where the one found before is gone.
func TestAToolIsSoughtOnceAPath(t *testing.T) {
	name := "orotool"
	put := func() (dir, file string) {
		dir = t.TempDir()
		file = filepath.Join(dir, name)
		if runtime.GOOS == "windows" {
			file += ".exe"
		}
		if err := os.WriteFile(file, []byte("x"), 0o755); err != nil {
			t.Fatal(err)
		}
		return dir, file
	}
	dirA, _ := put()
	dirB, fileB := put()
	both := dirB + string(os.PathListSeparator) + dirA
	wrong := func() string {
		for _, path := range []string{dirA, dirB, both, t.TempDir()} {
			t.Setenv("PATH", path)
			for range 2 {
				got, err := ToolPath(name)
				want, werr := exec.LookPath(name)
				if got != want || (err == nil) != (werr == nil) {
					return "under " + path + " found " + got + ", the system " + want
				}
			}
		}
		return ""
	}
	if w := wrong(); w != "" {
		t.Error(w)
	}
	t.Setenv("PATH", both)
	was := ToolsSought.Get()
	ToolPath(name)
	if n := ToolsSought.Get() - was; n != 0 {
		t.Errorf("found before under this PATH and sought %d times more", n)
	}
	if err := os.Remove(fileB); err != nil {
		t.Fatal(err)
	}
	if got, err := ToolPath(name); err != nil || filepath.Dir(got) != dirA {
		t.Errorf("the first is gone: found %q, %v, want the second", got, err)
	}
	if !planted.Due(t) {
		return
	}
	PlantToolSoughtEach = true
	was = ToolsSought.Get()
	ToolPath(name)
	PlantToolSoughtEach = false
	if ToolsSought.Get() == was {
		t.Error("looked for each time it is not looked for: this test sees nothing")
	}
	toolsFound.Clear()
	dirB, _ = put()
	PlantToolOfAnyPath = true
	defer func() { PlantToolOfAnyPath = false }()
	t.Setenv("PATH", dirA)
	ToolPath(name)
	t.Setenv("PATH", dirB)
	if got, _ := ToolPath(name); filepath.Dir(got) != dirA {
		t.Errorf("remembered whatever the PATH, %q is found: this test sees nothing", got)
	}
}
