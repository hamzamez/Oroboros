package build

import (
	"debug/elf"
	"debug/macho"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// A FAT FILE'S ARCHITECTURES ANSWER AS ITS FILES DO, and a relocation has Go's number and name (targets/go/debug/macho.oro, elf.oro; golib-system-2026-12-23). The file is Go's
// own test's.
func TestAFatFileAnswersAsGos(t *testing.T) {
	t.Parallel()
	text, err := os.ReadFile(filepath.Join(runtime.GOROOT(), "src", "debug", "macho", "testdata", "fat-gcc-386-amd64-darwin-exec.base64"))
	if err != nil {
		t.Skip("Go's sources are not here: ", err)
	}
	b, err := base64.StdEncoding.DecodeString(string(text))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	fat, src := filepath.Join(dir, "fat"), filepath.Join(dir, "p.oro")
	if err := os.WriteFile(fat, b, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte(fatSource), 0o600); err != nil {
		t.Fatal(err)
	}
	var want strings.Builder
	say := func(a ...any) { fmt.Fprintln(&want, a...) }
	f, err := macho.OpenFat(fat)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	for _, a := range f.Arches {
		libs, _ := a.ImportedLibraries()
		syms, _ := a.ImportedSymbols()
		say(uint32(a.Cpu), libs[0], len(syms), syms[0], a.Section("__text").Size, a.Segment("__TEXT").Memsz, a.Section("nosuch") == nil)
		_, err := a.DWARF()
		say(err != nil)
	}
	n := elf.R_INFO(7, uint32(elf.R_X86_64_PC32))
	say(n, elf.R_X86_64(elf.R_TYPE64(n)), int(elf.R_AARCH64_CALL26), int(elf.R_RISCV_JAL))
	if got := output(t, builtFile(t, src), "", fat); got != want.String() {
		t.Errorf("printed\n%swant\n%s", got, want.String())
	}
}

const fatSource = "use go\nuse go/debug/elf\nuse go/debug/elf/`R_X86_64` as rx\n" + `use go/debug/macho
use go/debug/macho/FatArch
use go/debug/macho/FatFile
use go/debug/macho/Section
use go/debug/macho/Segment
use go/fmt
use go/os as gos
use result
fn say(r) { case r { result.'ok(_) -> fmt.Println(false); result.'err(_) -> fmt.Println(true) } }
fn of(a) {
    case FatArch.ImportedLibraries(a) { result.'err(e) -> ignore(fmt.Println(e)); result.'ok(libs) -> case FatArch.ImportedSymbols(a) { result.'err(e) -> ignore(fmt.Println(e)); result.'ok(syms) ->
        case FatArch.Section(a, "__text") { 'none -> (); 'some(s) -> case FatArch.Segment(a, "__TEXT") { 'none -> (); 'some(g) ->
            if len(libs) > 0 && len(syms) > 0 {
                ignore(fmt.Println(FatArch.Cpu(a), libs[0], len(syms), syms[0], Section.Size(s), Segment.Memsz(g), case FatArch.Section(a, "nosuch") { 'some(_) -> false; 'none -> true }))
            } else { () } } } } }
    ignore(say(FatArch.DWARF(a)))
}
export fn main() {
    av = gos.Args()
    if len(av) == 2 { case macho.OpenFat(av[1]) { result.'err(e) -> ignore(fmt.Println(e)); result.'ok(f) -> {
        loop i = 0 { else -> { a = FatFile.Arches(f); if i < len(a) { of(a[i]); again(i + 1) } else { () } } }
        ignore(FatFile.Close(f)) } } } else { () }
` + "    n = elf.`R_INFO`(7, elf.`R_X86_64_PC32`)\n    fmt.Println(n, rx.String(elf.`R_TYPE64`(n)), elf.`R_AARCH64_CALL26`, elf.`R_RISCV_JAL`)\n}\n"
