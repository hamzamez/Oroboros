package build

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/emit"
)

// A DLL IS ASKED FOR WHAT IS CALLED IN IT, where it lies where Windows will look: beside the program, and else in the current folder. A name it does not export builds and links, the import library being made of
// the declarations alone (ADR 0169), and Windows then refuses to start the program (the raylib session's wall 10). Windows' own DLLs are not asked: they are this machine's, and the program is for others.

// PlantDLLNotAsked asks no DLL, as before (TestADLLIsAskedForWhatIsCalledInIt).
var PlantDLLNotAsked bool

// asksDLLs refuses a program that calls what a DLL beside it does not export.
func asksDLLs(tg *emit.Target, code, out string) error {
	if tg.Triple == "" || PlantDLLNotAsked {
		return nil
	}
	here, _ := os.Getwd()
	dirs := []string{filepath.Dir(out), here}
	any := false
	for _, d := range dirs {
		if m, _ := filepath.Glob(filepath.Join(d, "*.dll")); len(m) > 0 {
			any = true
		}
	}
	if !any {
		return nil
	}
	defs, err := tg.ImportDefs(tg.Triple, code)
	if err != nil {
		return fmt.Errorf("target %s: %w", tg.Name, err)
	}
	for _, d := range defs {
		path := ""
		for _, dir := range dirs {
			if p := filepath.Join(dir, emit.DLLFile(d.DLL)); fileThere(p) {
				path = p
				break
			}
		}
		if path == "" || fileThere(filepath.Join(os.Getenv("SystemRoot"), "System32", emit.DLLFile(d.DLL))) {
			continue
		}
		has, machine, err := dllExports(path)
		if err != nil {
			return fmt.Errorf("%s does not read as a DLL: %w", path, err)
		}
		if want := map[bool]uint16{true: pe.IMAGE_FILE_MACHINE_I386, false: pe.IMAGE_FILE_MACHINE_AMD64}[strings.HasPrefix(tg.Triple, "i686")]; machine != want {
			if filepath.Dir(path) != dirs[0] { // the current folder's is another program's, this one being run beside its own
				continue
			}
			return fmt.Errorf("%s is for another processor than %s's programs, so Windows would not start this one with it", path, tg.Name)
		}
		for _, e := range d.Exports {
			name := exportName(e)
			if slices.Contains(has, name) {
				continue
			}
			near := ""
			for _, h := range has {
				if strings.EqualFold(h, name) {
					near = ", and has " + h
				}
			}
			return fmt.Errorf("%s has no function %s%s: Windows would not start the program (%s)", emit.DLLFile(d.DLL), name, near, path)
		}
	}
	return nil
}

func fileThere(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// exportName is the name a line of a module-definition file asks its DLL for: `F`, `F@8` with stdcall's decoration, or `"user32!F" == F`.
func exportName(e string) string {
	if _, n, ok := strings.Cut(e, " == "); ok {
		return n
	}
	n, _, _ := strings.Cut(e, "@")
	return n
}

// dllExports are the names a DLL exports, and the machine it is for (the PE format, "The .edata Section").
func dllExports(path string) (names []string, machine uint16, err error) {
	f, err := pe.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	var dir pe.DataDirectory
	switch h := f.OptionalHeader.(type) {
	case *pe.OptionalHeader64:
		dir = h.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_EXPORT]
	case *pe.OptionalHeader32:
		dir = h.DataDirectory[pe.IMAGE_DIRECTORY_ENTRY_EXPORT]
	default:
		return nil, 0, fmt.Errorf("it has no optional header")
	}
	if dir.VirtualAddress == 0 {
		return nil, f.Machine, nil
	}
	held := map[*pe.Section][]byte{}
	at := func(rva uint32) []byte { // the bytes from rva to its section's end
		for _, s := range f.Sections {
			if rva < s.VirtualAddress || rva-s.VirtualAddress >= s.Size {
				continue
			}
			b, ok := held[s]
			if !ok {
				b, _ = s.Data()
				held[s] = b
			}
			if n := rva - s.VirtualAddress; int(n) < len(b) {
				return b[n:]
			}
		}
		return nil
	}
	head := at(dir.VirtualAddress)
	if len(head) < 40 {
		return nil, 0, fmt.Errorf("its table of exports is outside its sections")
	}
	n, table := binary.LittleEndian.Uint32(head[24:]), at(binary.LittleEndian.Uint32(head[32:]))
	if uint64(len(table)) < 4*uint64(n) {
		return nil, 0, fmt.Errorf("its table of names ends early")
	}
	for i := range n {
		s := at(binary.LittleEndian.Uint32(table[4*i:]))
		k := bytes.IndexByte(s, 0)
		if k < 0 {
			return nil, 0, fmt.Errorf("its name %d does not end", i)
		}
		names = append(names, string(s[:k]))
	}
	return names, f.Machine, nil
}
