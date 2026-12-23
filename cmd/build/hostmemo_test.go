package build

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// A HOST BUILD IS KEYED ON WHAT IT READS (hostmemo.go): every file of the work directory by its bytes, the command, each tool by
// what it is, and the environment the toolchain reads; the compiler that wrote the files is none of it. PlantHostKeyMainOnly keys
// on the emitted program alone, and a runtime changed beside it then answers with the old artifact.
func TestAHostBuildIsKeyedOnWhatItReads(t *testing.T) {
	t.Setenv("ORO_NOCACHE", "")
	work, tools := t.TempDir(), t.TempDir()
	write := func(dir, name, text string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(work, "main.ll", "define i32 @main() { ret i32 0 }\n")
	write(work, "rt.ll", "; the runtime\n")
	write(work, "build.bat", "clang …\n")
	write(tools, "cc.exe", "a tool")
	tool := filepath.Join(tools, "cc.exe")
	key := func(build string) string {
		t.Helper()
		k, ok := hostKey(build, work, []string{tool})
		if !ok {
			t.Fatal("no key: the store is off")
		}
		return k
	}
	k0 := key("cmd /c build.bat")
	if key("cmd /c build.bat") != k0 {
		t.Fatal("one build's inputs keyed twice differently: the key is no function of them")
	}
	moved := func(what string, change, undo func()) {
		t.Helper()
		change()
		if key("cmd /c build.bat") == k0 {
			t.Errorf("%s: the key is unchanged", what)
		}
		undo()
	}
	moved("the runtime rewritten", func() { write(work, "rt.ll", "; another runtime\n") }, func() { write(work, "rt.ll", "; the runtime\n") })
	moved("a definition file added", func() { write(work, "user32.def", "EXPORTS\n") }, func() { os.Remove(filepath.Join(work, "user32.def")) })
	moved("the tool rebuilt", func() { os.Chtimes(tool, time.Now(), time.Now().Add(time.Hour)) }, func() {})
	k0 = key("cmd /c build.bat")
	moved("the toolchain's level", func() { t.Setenv("GOAMD64", "v3") }, func() { os.Unsetenv("GOAMD64") })
	if key("go build -o %s %s") == k0 {
		t.Error("another command: the key is unchanged")
	}
	if !planted.Due(t) {
		return
	}
	PlantHostKeyMainOnly = true
	defer func() { PlantHostKeyMainOnly = false }()
	k0 = key("cmd /c build.bat")
	write(work, "rt.ll", "; another runtime\n")
	if key("cmd /c build.bat") != k0 {
		t.Error("keyed on the program alone, a runtime rewritten should leave the key, so the witness can fail")
	}
}

// A PROGRAM BUILT AGAIN IS READ BACK (hostmemo.go): the second build of one emitted program on Go and on windows runs no host
// toolchain and answers the same; a program that differs by one constant is built.
func TestAProgramBuiltAgainIsReadBack(t *testing.T) {
	t.Setenv("ORO_NOCACHE", "")
	t.Setenv("ORO_CACHE_DIR", t.TempDir())
	const src = "use io\n\nexport fn main() {\n    io.print_int(41 + 1)\n}\n"
	for _, target := range []string{"go", "windows"} {
		h0 := hostStats.Hits.Load()
		a, errA := buildAndRun(t, src, target, "")
		b, errB := buildAndRun(t, src, target, "")
		if errA != nil || errB != nil || a != b || a != "42" && a != "42\n" {
			t.Errorf("%s: %q, %v and %q, %v; want 42 twice", target, a, errA, b, errB)
		}
		if hostStats.Hits.Load() != h0+1 {
			t.Errorf("%s: %d builds read back of the second; want it read back", target, hostStats.Hits.Load()-h0)
		}
		h1 := hostStats.Hits.Load()
		if c, err := buildAndRun(t, "use io\n\nexport fn main() {\n    io.print_int(41 + 2)\n}\n", target, ""); err != nil || c != "43" && c != "43\n" {
			t.Errorf("%s: another program answers %q, %v; want 43", target, c, err)
		}
		if hostStats.Hits.Load() != h1 {
			t.Errorf("%s: another program was read back", target)
		}
	}
}
