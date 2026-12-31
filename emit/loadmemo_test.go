package emit

import (
	"fmt"
	"github.com/hamzamez/oroboros/planted"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/core"
)

// primsShown is a target's declarations as text, sorted, to compare two loads.
func primsShown(tg *Target) string {
	var lines []string
	for n, p := range tg.Prims.All() {
		lines = append(lines, fmt.Sprintf("%s %+v", n, p))
	}
	sort.Strings(lines)
	var defs []string
	for m, fs := range tg.Defs {
		for _, f := range fs {
			defs = append(defs, fmt.Sprintf("%s %s %s %s", m, f.Kind, f.Name, f.Alias))
		}
	}
	sort.Strings(defs)
	return strings.Join(lines, "\n") + "\n--\n" + strings.Join(defs, "\n")
}

// A LOAD READS EACH FILE IT IMPORTS ONCE (golibtime-2026-11-28). Within one
// load the files are fixed, so readVariant and the reader's imports are
// functions of their paths and memoizing them is the identity on answers:
// the target loaded with each memo planted off is the same target, read with
// more reads. Before the memos a Go compile read and parsed lib/result.oro
// once per declaration whose result is a result.Result(…), and lexed it twice
// per `use result` in each target file; the night of the Go library took a Go
// compile from 132 to 275 ms that way, every other target unchanged.
func TestALoadReadsEachImportOnce(t *testing.T) {
	load := func() (*Target, int, int) {
		lib0, imp0 := libReads.Get(), core.ImportReads.Get()
		// the load itself, not the process's memo of it (loadmemo.go), whose answer reads nothing
		tg, err := loadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		return tg, libReads.Get() - lib0, core.ImportReads.Get() - imp0
	}
	tg, lib, imp := load()
	// lib/result.oro is the one variant module the Go target's retractions
	// name, so it is read once; each imported file is read once, and a path of two names asks its parent's file for a block (ADR 0166, 0271)
	if lib != 1 {
		t.Errorf("readVariant read a library module %d times in one load, want once", lib)
	}
	if imp == 0 || imp > 40 { // twenty-one modules another names, 2026-12-26; that each is read once is asked below
		t.Errorf("the reader read %d import files in one load; each is read once, a handful in all", imp)
	}
	want := primsShown(tg)

	PlantLibFormsUnshared = true
	tgL, libL, _ := load()
	PlantLibFormsUnshared = false
	if libL <= 10*lib {
		t.Errorf("with readVariant's memo planted off a load read %d modules, not many more than %d: the count cannot see the memo", libL, lib)
	}
	if primsShown(tgL) != want {
		t.Error("readVariant's memo changed the target loaded")
	}

	core.PlantImportsUnshared = true
	tgI, _, impI := load()
	core.PlantImportsUnshared = false
	if impI <= 10*imp {
		t.Errorf("with the reader's memo planted off a load read %d import files, not many more than %d: the count cannot see the memo", impI, imp)
	}
	if primsShown(tgI) != want {
		t.Error("the reader's import memo changed the target loaded")
	}
	t.Logf("one load: %d library module read, %d import files; with the memos off %d and %d", lib, imp, libL, impI)
}

// A PROGRAM'S FOLDER IS READ WHERE IT SPEAKS, AND SHARES A LOAD WHERE IT DOES NOT (loadfolder-2026-12-22). A load reads the folder as a layer, for its fragments and for a module a declaration names; each of the three, and a folder of none, gives the target
// a load of its own gives, and two folders of none one load between them. Planted: each way left out loses what the folder says, and the folder in every key loads twice.
func TestAProgramsFolderIsReadWhereItSpeaks(t *testing.T) {
	root := t.TempDir()
	write := func(p, s string) {
		t.Helper()
		p = filepath.Join(root, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	head := "backend go\nrepr -2^63..2^63-1 word\n"
	write("decls/t.oro", head+"set error = host \"error\"\nrepr error niche host expr \"%s == nil\"\nmodule m {\n    use result\n    fn f(n ∈ Int) (result.Result(Int, error)) { host expr \"f(${n})\" }\n}\n")
	write("lib/result.oro", "set Result(T, E) = 'ok(T) ∪ 'err(E) success 'ok relevant\n")
	const program = "export fn main(n ∈ 0..9) (Int) { n }\n"
	write("quiet/p.oro", program)
	write("other/q.oro", program)
	write("other/deep/r.oro", program)
	write("layer/p.oro", program)
	write("layer/t.oro", head+"module mine {\n    pub fn g(n ∈ Int) (Int) pure { host expr \"g(${n})\" }\n}\n")
	write("fragment/p.oro", program)
	write("fragment/k/go.oro", "provides t k {\n    pub fn g(n ∈ Int) (Int) pure { host expr \"g(${n})\" }\n}\n")
	write("asked/p.oro", program)
	write("asked/result.oro", "set Result(T, E) = 'fine(T) ∪ 'bad(E) success 'fine relevant\n")
	load := func(folder string) string {
		t.Helper()
		d := filepath.Join(root, folder)
		tg, err := LoadTargetLayers("t", []string{d, filepath.Join(root, "decls")}, []string{d, filepath.Join(root, "lib")})
		if err != nil {
			t.Fatalf("%s: %v", folder, err)
		}
		return fmt.Sprint(tg.FieldDigests(), tg.LibDirs, tg.OwnLibs, tg.Dirs)
	}
	alone := map[string]string{}
	LoadAlone = true
	for _, f := range []string{"quiet", "other", "layer", "fragment", "asked"} {
		alone[f] = load(f)
	}
	LoadAlone = false
	defer ForgetLoads()
	ForgetLoads()
	for _, f := range []string{"quiet", "other", "layer", "fragment", "asked"} {
		if load(f) != alone[f] {
			t.Errorf("%s: the shared load is not the one the folder alone gives", f)
		}
	}
	bases := func() int { return len(loadMemo.order) }
	ForgetLoads()
	load("quiet")
	load("other")
	if n := bases(); n != 1 {
		t.Errorf("two folders that say nothing made %d loads, not one", n)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		folder string
		p      *bool
	}{{"layer", &PlantFolderIsNoLayer}, {"fragment", &PlantFolderHasNoFragment}, {"asked", &PlantFolderIsNotAsked}} {
		*c.p = true
		got := load(c.folder)
		*c.p = false
		if got == alone[c.folder] {
			t.Errorf("%s: with what it says unread the load is the same, so this test cannot fail", c.folder)
		}
	}
	ForgetLoads()
	PlantProgramsFolderKeyed = true
	load("quiet")
	load("other")
	PlantProgramsFolderKeyed = false
	if n := bases(); n != 2 {
		t.Errorf("with the folder in every key two folders made %d loads, not two", n)
	}
}

// A TARGET IS LOADED BY ONE, whoever asks for it meanwhile waiting: tests side by side each read the whole of windows (roomclaims-2026-12-31).
func TestATargetIsLoadedByOne(t *testing.T) {
	tg, err := LoadTarget("../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	made := func(what string) int64 {
		var n atomic.Int64
		begun := make(chan struct{}, 6)
		load := func() (*Target, error) {
			n.Add(1)
			begun <- struct{}{}
			for end := time.Now().Add(300 * time.Millisecond); len(begun) < 6 && time.Now().Before(end); { // the others have time to begin
				time.Sleep(time.Millisecond)
			}
			return tg.copied(), nil
		}
		var all sync.WaitGroup
		for range 6 {
			all.Go(func() {
				if got, err := memoLoad(nil, what, nil, load); err != nil || got.Prims.Len() != tg.Prims.Len() {
					t.Errorf("%v", err)
				}
			})
		}
		all.Wait()
		return n.Load()
	}
	if n := made("loaded by one"); n != 1 {
		t.Errorf("six who ask at one moment loaded it %d times", n)
	}
	if !planted.Due(t) {
		return
	}
	PlantLoadedByEach = true
	defer func() { PlantLoadedByEach = false }()
	if n := made("loaded by each"); n < 2 {
		t.Error("with the fault it is loaded once too: the test cannot fail")
	}
}
