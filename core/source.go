package core

import (
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"strings"

	"github.com/hamzamez/oroboros/tally"
)

// READING A SOURCE IN J (spec/j.md; ADR 0068). Sources are written in J, and
// the compiler reads their declarations as the forms core loads: J's reader
// builds abstract.md's trees, and D makes the forms (FormsOf). core reads
// no source itself; a driver hands it what J read.

// ReadEntry reads a program's entry file: its module is the root, "".
func ReadEntry(text, file string) ([]Form, error) { return ReadModule(text, file, "") }

// ModulePath is the module a file compiled directly is (ADR 0064 item 1: a
// file is a theory named by its path): its path relative to a library
// directory that holds it, `lib/num/u128.oro` being num/u128 on the path lib,
// or "", the root, for a program's entry file. libraries are the search path's
// named directories, not the file's own, which every program is found in. A
// library compiled directly has its public names as its entry points, as
// today's header's exports were.
func ModulePath(file string, libraries []string) string {
	abs, _ := filepath.Abs(file)
	for _, d := range libraries {
		ad, err := filepath.Abs(d)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(ad, abs)
		if err != nil || strings.HasPrefix(rel, "..") {
			continue
		}
		return strings.TrimSuffix(filepath.ToSlash(rel), ".oro")
	}
	return ""
}

// ReadModule reads a module's source, the module named by the path it was
// found under (ADR 0064 item 1: a file is a theory named by its path, and J
// writes no header).
func ReadModule(text, file, module string) ([]Form, error) {
	return readModule(nil, text, file, module)
}

func readModule(im *Imports, text, file, module string) ([]Form, error) {
	dir := filepath.Dir(file)
	decls, err := readProgram(im, text, module, dir, im.Root(dir))
	if err != nil {
		return nil, err
	}
	return FormsOf(decls)
}

// ReadCompiled reads the file a driver is given. A library file compiled directly is the module it is to a program that uses it, so its blocks are its children there too, P/X (ADR
// 0166): named X alone, the file that says `use P/X` was read a second time beside itself.
func ReadCompiled(text, file string, libraries []string) ([]Form, error) {
	path := ModulePath(file, libraries)
	var im *Imports
	if len(libraries) > 0 { // the search path a driver gives the loader: the file's own directory first
		im = ImportsOn(append([]string{filepath.Dir(file)}, libraries...))
		im.program = programFile(file)
	}
	forms, err := readModule(im, text, file, path)
	if err != nil || path == "" || PlantEntryBlocksAbsolute {
		return forms, err
	}
	for i, f := range forms {
		if f.Kind == "module" && f.Name != "" && f.Name != path {
			forms[i].Name = path + "/" + f.Name
		}
	}
	return forms, nil
}

// PlantEntryBlocksAbsolute names a compiled library's blocks by their own names alone (TestALibraryFilesBlockClosesIntoIt).
var PlantEntryBlocksAbsolute bool

// ReadTargetFormsIn is a target file's forms, its abstract syntax (targetforms.go), within a load, its imports memoized by im: what the target loader folds over. target is the target its directory names (ADR 0064 item 2), "" for a library's fragment,
// whose `provides` names its own; an imported module is read from beside the file or from the root, to know which of its names are sets.
func ReadTargetFormsIn(im *Imports, text, file, target string) ([]TargetForm, error) {
	return readTargetForms(im, text, target, filepath.Dir(file), im.Root(filepath.Dir(file)))
}

// IsFragment reports a source holding a target's fragment, `provides T M { … }`:
// the target loader's to read, no program. It looks for a line that begins
// with the word, not for a parse, so that a fragment that does not parse is
// still the loader's and refused naming its file (hoststring-2026-09-24), never
// skipped.
func IsFragment(text string) bool {
	for _, line := range strings.Split(text, string(rune(10))) { // each line
		l := strings.TrimSpace(line)
		if strings.HasPrefix(l, "provides ") {
			return true
		}
	}
	return false
}

// FragmentModules are the modules a fragment's header lines name,
// `provides T M {`: read off the text, as IsFragment reads it, so a file's
// package can be judged before it is parsed (ADR 0184).
func FragmentModules(text string) []string {
	var out []string
	for _, line := range strings.Split(text, string(rune(10))) {
		f := strings.Fields(strings.TrimSpace(line))
		if len(f) >= 3 && f[0] == "provides" {
			out = append(out, strings.TrimSuffix(f[2], "{"))
		}
	}
	return out
}

// ExactFile reports that rel names a file under dir with every segment spelled
// as the directory spells it. A module path is resolved by the source alone
// (ADR 0025): on a file system that ignores case, `use Geometry` read
// geometry.oro, and the same program was refused where case matters (book
// finding 17). So a name that differs only in case is no file.
func ExactFile(dir, rel string) bool {
	if PlantCaseBlind {
		_, err := os.Stat(filepath.Join(dir, rel))
		return err == nil
	}
	if readsDir == "" { // a file of no spelling is told by one question, and most of a search path's folders have none; what lists says so, where that is asked (opened.go)
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			return false
		}
	}
	d := dir
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		entries, err := ListDir(d)
		if err != nil {
			return false
		}
		found := false
		for _, e := range entries {
			if e.Name() == seg {
				found = true
				break
			}
		}
		if !found {
			return false
		}
		d = filepath.Join(d, seg)
	}
	return true
}

// PlantCaseBlind resolves a module path by the file system's own comparison,
// as before: `use Geometry` then reads geometry.oro on Windows
// (TestAModulePathIsResolvedCaseExactly).
var PlantCaseBlind bool

// SearchPath finds a module on a search path, `use num/vec` in DIR/num/vec.oro,
// and reads it in J. A path with no file is one the target provides.
func SearchPath(dirs []string) Resolver { return SearchPathOf("", dirs) }

// SearchPathOf is SearchPath of a program, its file given and its folder the first of dirs. A PROGRAM IS NO MODULE (ADR 0025), so no `use` names it: fold.oro that says `use fold` has the library's.
func SearchPathOf(program string, dirs []string) Resolver {
	if len(dirs) == 0 {
		return func(string) ([]Form, bool, error) { return nil, false, nil }
	}
	im := ImportsOn(dirs)
	im.program = programFile(program)
	return im.resolver(dirs)
}

// programFile is a program's file as a path is spelled that is made of its folder and a name.
func programFile(file string) string {
	if file == "" || PlantProgramIsAModule {
		return ""
	}
	return filepath.Join(filepath.Dir(file), filepath.Base(file))
}

// PlantProgramIsAModule lets a program's file be what its own `use` names, as before (TestALibraryIsNotTheProgramsToChange).
var PlantProgramIsAModule bool

func (im *Imports) resolver(dirs []string) Resolver {
	return func(path string) ([]Form, bool, error) {
		file, ok := im.onPath(dirs, path)
		if !ok {
			return nil, false, nil
		}
		if part := im.fragmentOf(strings.TrimSuffix(file, filepath.FromSlash(path)+".oro"), path); part != "" && !PlantFileHidesFragment {
			return nil, false, fmt.Errorf("%s is two modules: the file %s, and what a target provides of that name in %s. A path names one module (ADR 0166): rename the file, a program's own among them, or the "+
				"`%s/host` as the library's", path, filepath.ToSlash(file), filepath.ToSlash(part), path)
		}
		b, err := ReadSource(file)
		if err != nil {
			return nil, false, err
		}
		of := im.from(file)
		forms, err := readModule(of, string(b), file, path)
		if len(forms) > 0 {
			forms[0].File = filepath.ToSlash(file)
			if of != im {
				forms[0].Near = of.resolver(dirs[1:])
			}
			if !PlantHiddenUnsaid {
				forms[0].Hides = func() string { return hides(dirs, file, path) }
			}
		}
		return forms, true, err
	}
}

// hides says that file, the module path's on dirs, stands before another of that path, asked only where the module lacks what a program wants of it: a person's own ring.oro beside the program is the module `ring`, and the
// library's is not (hamza, 2026-12-31: bare names, and a refusal that says so).
func hides(dirs []string, file, path string) string {
	for i, d := range dirs {
		if ExactFile(d, path+".oro") && filepath.Join(d, filepath.FromSlash(path)+".oro") == file {
			if other, ok := OnPath(dirs[i+1:], path); ok {
				return fmt.Sprintf(". It is %s, which is found before %s: give the first another name to use the second", filepath.ToSlash(file), filepath.ToSlash(other))
			}
			return ""
		}
	}
	return ""
}

// PlantHiddenUnsaid leaves unsaid that a module hides another of its name (TestAModuleSaysWhatItHides).
var PlantHiddenUnsaid bool

// onPath is the file a module's path names on a search path: the first directory's that has it, each segment spelled as the directory spells it. The loader and the reader ask it alike.
func (im *Imports) onPath(dirs []string, path string) (string, bool) {
	for _, d := range dirs {
		if im.exact(d, path+".oro") && !(im != nil && im.program != "" && filepath.Join(d, filepath.FromSlash(path)+".oro") == im.program) {
			return filepath.Join(d, filepath.FromSlash(path)+".oro"), true
		}
		if !PlantFarModuleTakes && im.fragmentOf(d, path) != "" {
			return "", false // the module is that root's, and is what its fragment says of it on each target (ADR 0184, item 4)
		}
	}
	return "", false
}

// OnPath is onPath, for the loader.
func OnPath(dirs []string, path string) (string, bool) { return (*Imports)(nil).onPath(dirs, path) }

// PlantFarModuleTakes reads a module's file from a further root than the one whose fragment provides it: a library that gained a module took a program's own of that name (TestTheNearestRootOwnsAModule).
var PlantFarModuleTakes bool

// exact is ExactFile, each folder on the way listed once a load (holds).
func (im *Imports) exact(dir, rel string) bool {
	if !im.memo() || PlantCaseBlind || PlantFolderAskedEach {
		return ExactFile(dir, rel)
	}
	for _, seg := range strings.Split(filepath.ToSlash(rel), "/") {
		if !im.holds(dir, seg) {
			return false
		}
		dir = filepath.Join(dir, seg)
	}
	return true
}

// fragmentOf is the first file under root d, in path's package, that provides the module path, "" where none does: `provides go clock` in d/clock/go.oro, of `clock`.
//
// A PACKAGE IS WALKED ONCE A LOAD, for all that its files provide: each module sought in `next` read the whole of `next` to know whether one of its parts was that module, 2,208 readings of 131
// files in one compile (modulesonce-2026-12-31). PlantPackageWalkedEach.
func (im *Imports) fragmentOf(d, path string) string {
	pkg, _, _ := strings.Cut(path, "/")
	if im.memo() && !PlantPackageWalkedEach {
		at := filepath.Join(d, pkg)
		of, ok := im.parts[at]
		if !ok {
			of = partsUnder(im.on(), at)
			if im.parts == nil {
				im.parts = map[string]map[string]string{}
			}
			im.parts[at] = of
		}
		return of[path]
	}
	return partsUnder(nil, filepath.Join(d, pkg))[path]
}

// PlantPackageWalkedEach walks a package for each module sought there, as before; PackagesWalked counts the walks (TestAPackageIsWalkedOnceALoad).
var PlantPackageWalkedEach bool

var PackagesWalked tally.N

// partsUnder is, of each module that a file under folder at provides, the first file that does.
func partsUnder(on *Folders, at string) map[string]string {
	if st, err := os.Stat(at); err != nil || !st.IsDir() {
		return nil
	}
	PackagesWalked.Inc()
	of := map[string]string{}
	on.Walk(at, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() || !strings.HasSuffix(p, ".oro") {
			return nil
		}
		if b, err := ReadSource(p); err == nil {
			for _, m := range FragmentModules(string(b)) {
				if of[m] == "" {
					of[m] = p
				}
			}
		}
		return nil
	})
	return of
}

// PlantFileHidesFragment takes a module's file in silence where a target's part beside it provides the same module, as before (TestAPathNamesOneModule).
var PlantFileHidesFragment bool

// Root is the directory holding go.mod above dir, whose lib/ a source's imports
// are read from, or "." where none is above it.
func Root(dir string) string {
	if r, ok := rootAbove(dir); ok {
		return r
	}
	return "."
}

func rootAbove(dir string) (string, bool) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", false
	}
	for d := abs; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			return d, true
		}
		if filepath.Dir(d) == d {
			return "", false
		}
	}
}

// Read reads a program's entry source in J: its module the root.
func Read(text string) ([]Form, error) { return ReadEntry(text, "") }

// ReadTerm reads one expression in J and gives D of it, the core term it means.
func ReadTerm(text string) (*Term, error) {
	toks, err := lex(text)
	if err != nil {
		return nil, err
	}
	p := &parser{toks: toks, sets: map[string]string{"Option": "option", AddressSet: AddressType, EndingSet: EndingType}, folded: map[Expr]*big.Int{},
		indexed: map[Expr]bool{}}
	t, err := p.tail()
	if err != nil {
		return nil, err
	}
	p.endOfStatement()
	if p.peek().kind != tEOF {
		return nil, p.errorf("%s after the expression", p.peek())
	}
	return Desugar(t), nil
}
