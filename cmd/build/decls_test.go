package build

import (
	"debug/dwarf"
	"debug/elf"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// examples/os/decls.oro SAYS WHERE EACH FUNCTION OF A C PROGRAM IS DECLARED, by the files a unit's table of lines holds (dwarf.LineReader.Files). Asked of the files debug/dwarf and
// debug/elf are tested with, of versions 2 to 5, against the same walk written in Go.
func TestDeclsSaysWhereAFunctionIs(t *testing.T) {
	t.Parallel()
	exe := builtFile(t, "../../examples/os/decls.oro")
	debug := filepath.Join(runtime.GOROOT(), "src", "debug")
	said := 0
	for _, name := range []string{"dwarf/testdata/line-gcc.elf", "dwarf/testdata/line-gcc-dwarf5.elf", "dwarf/testdata/line-clang-dwarf5.elf", "dwarf/testdata/cycle.elf",
		"elf/testdata/go-relocation-test-gcc441-x86-64.obj", "elf/testdata/gcc-amd64-linux-exec"} {
		file := filepath.Join(debug, filepath.FromSlash(name))
		f, err := elf.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		d, err := f.DWARF()
		f.Close()
		var want strings.Builder
		if err == nil {
			var files []*dwarf.LineFile
			for r := d.Reader(); ; {
				e, err := r.Next()
				if err != nil {
					t.Fatal(err)
				}
				if e == nil {
					break
				}
				if e.Tag == dwarf.TagCompileUnit {
					files = nil
					if l, err := d.LineReader(e); err == nil && l != nil {
						files = l.Files()
					}
				}
				fn, named := e.Val(dwarf.AttrName).(string)
				line, placed := e.Val(dwarf.AttrDeclLine).(int64)
				if e.Tag != dwarf.TagSubprogram || !named || !placed {
					continue
				}
				in := "?"
				if i, _ := e.Val(dwarf.AttrDeclFile).(int64); 0 <= i && i < int64(len(files)) && files[i] != nil {
					in = files[i].Name
				}
				fmt.Fprintln(&want, fn, in, line)
				said++
			}
		}
		out, runErr := program(exe, file).Output()
		if string(out) != want.String() || (runErr != nil) != (err != nil) {
			t.Errorf("%s: %v and\n%swant %v and\n%s", name, runErr, out, err, want.String())
		}
	}
	if said < 8 {
		t.Errorf("%d functions in all", said)
	}
	if out, err := program(exe, filepath.Join(debug, "elf", "testdata", "hello.c")).Output(); err == nil || len(out) > 0 {
		t.Errorf("a file of C's: %q, %v", out, err)
	}
}
