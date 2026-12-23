package build

import (
	"bytes"
	"debug/dwarf"
	"debug/elf"
	"debug/gosym"
	"debug/macho"
	"debug/pe"
	"debug/plan9obj"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// examples/os/exe.oro SAYS WHAT AN OBJECT FILE IS (targets/go/debug, golib-files-2026-12-22), asked of the files Go's own packages are tested with
// and of the program itself, a PE file Go's linker made: every section and library, and the line of an address by DWARF and by Go's table. What it
// should say is computed here by the same packages of Go's.
func TestExeReadsAnObjectFile(t *testing.T) {
	t.Parallel()
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Skip("go is not on the path")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "exe.exe")
	if err := run("../../targets", "../../examples/os/exe.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	debug := filepath.Join(strings.TrimSpace(string(root)), "src", "debug")
	check := func(want string, status int, args ...string) {
		t.Helper()
		out, err := program(exe, args...).Output()
		got := 0
		if ee, ok := err.(*exec.ExitError); ok {
			got = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if string(out) != want || got != status {
			t.Errorf("%q: status %d and\n%swant %d and\n%s", args, got, out, status, want)
		}
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	// what is said of pc, and the status: a line, or nothing and 1 where Go finds none
	lineOf := func(d *dwarf.Data, err error, pc uint64) (string, int) {
		t.Helper()
		must(err)
		u, err := d.Reader().SeekPC(pc)
		if err != nil {
			return "", 1
		}
		r, err := d.LineReader(u)
		must(err)
		var e dwarf.LineEntry
		if r.SeekPC(pc, &e) != nil {
			return "", 1
		}
		return fmt.Sprintln("dwarf", e.File.Name, e.Line), 0
	}
	found := 0
	libraries := func(b *strings.Builder, l []string, err error) {
		if err != nil {
			fmt.Fprintln(b, "  no libraries read:", err)
		}
		for _, n := range l {
			fmt.Fprintln(b, "  library", n)
		}
	}

	for _, name := range []string{"elf/testdata/gcc-amd64-linux-exec", "elf/testdata/gcc-386-freebsd-exec", "elf/testdata/gcc-riscv64-linux-exec", "dwarf/testdata/line-gcc.elf"} {
		path := filepath.Join(debug, filepath.FromSlash(name))
		if _, err := os.Stat(path); err != nil {
			t.Skip("this Go has no test files of debug's")
		}
		f, err := elf.Open(path)
		must(err)
		var b strings.Builder
		fmt.Fprintln(&b, "elf", f.Machine)
		for _, s := range f.Sections {
			fmt.Fprintln(&b, "  section", s.Name, s.Size)
		}
		l, err := f.ImportedLibraries()
		libraries(&b, l, err)
		check(b.String(), 0, path)
		if strings.HasPrefix(name, "dwarf") {
			syms, err := f.Symbols()
			must(err)
			for _, s := range syms {
				if s.Name == "main" {
					d, err := f.DWARF()
					line, status := lineOf(d, err, s.Value)
					found += 1 - status
					check(b.String()+line, status, path, fmt.Sprint(s.Value))
				}
			}
			check(b.String(), 1, path, "1")
		}
		f.Close()
	}

	path := filepath.Join(debug, "plan9obj", "testdata", "amd64-plan9-exec")
	p, err := plan9obj.Open(path)
	must(err)
	var b strings.Builder
	fmt.Fprintln(&b, "plan9", p.PtrSize)
	for _, s := range p.Sections {
		fmt.Fprintln(&b, "  section", s.Name, s.Size)
	}
	y, err := p.Symbols()
	must(err)
	fmt.Fprintln(&b, "  symbols", len(y))
	check(b.String(), 0, path)
	p.Close()

	text, err := os.ReadFile(filepath.Join(debug, "macho", "testdata", "gcc-amd64-darwin-exec.base64"))
	must(err)
	raw, err := base64.StdEncoding.DecodeString(string(bytes.ReplaceAll(bytes.ReplaceAll(text, []byte("\n"), nil), []byte("\r"), nil)))
	must(err)
	path = filepath.Join(dir, "macho")
	must(os.WriteFile(path, raw, 0o600))
	m, err := macho.Open(path)
	must(err)
	b.Reset()
	fmt.Fprintln(&b, "macho", m.Cpu)
	for _, s := range m.Sections {
		fmt.Fprintln(&b, "  section", s.Name, s.Size)
	}
	l, err := m.ImportedLibraries()
	libraries(&b, l, err)
	check(b.String(), 0, path)
	m.Close()

	// THE PROGRAM ITSELF, its main.main found by Go's table and by DWARF
	x, err := pe.Open(exe)
	if err != nil {
		t.Skip("the program is no PE file on this system")
	}
	defer x.Close()
	at := map[string]*pe.Symbol{}
	for _, s := range x.Symbols {
		at[s.Name] = s
	}
	h := x.OptionalHeader.(*pe.OptionalHeader64)
	addr := func(name string) uint64 {
		return h.ImageBase + uint64(x.Sections[at[name].SectionNumber-1].VirtualAddress) + uint64(at[name].Value)
	}
	data, err := x.Sections[at["runtime.pclntab"].SectionNumber-1].Data()
	must(err)
	tab, err := gosym.NewTable(nil, gosym.NewLineTable(data[at["runtime.pclntab"].Value:at["runtime.epclntab"].Value], addr("runtime.text")))
	must(err)
	b.Reset()
	fmt.Fprintln(&b, "pe amd64")
	for _, s := range x.Sections {
		fmt.Fprintln(&b, "  section", s.Name, s.Size)
	}
	l, err = x.ImportedSymbols()
	libraries(&b, l, err)
	check(b.String(), 0, exe)
	for _, pc := range []uint64{addr("main.main"), addr("fmt.Fprintln"), addr("runtime.text")} {
		file, line, fn := tab.PCToLine(pc)
		d, err := x.DWARF()
		text, status := lineOf(d, err, pc)
		found += 1 - status
		check(b.String()+fmt.Sprintln("go", fn.Name, file, line)+text, status, exe, fmt.Sprintf("%#x", pc))
	}
	if found < 3 {
		t.Errorf("DWARF found %d lines: main of a C program and two addresses of this one were to have one", found)
	}
	check("", 2, filepath.Join(debug, "elf", "elf.go"))
	check("", 2, exe, "here")
	check("", 2)
}
