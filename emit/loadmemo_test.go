package emit

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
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
		lib0, imp0 := libReads, core.ImportReads
		// the load itself, not the process's memo of it (loadmemo.go), whose answer reads nothing
		tg, err := loadTargetLayers("go", []string{"../targets"}, []string{"../lib"})
		if err != nil {
			t.Fatal(err)
		}
		return tg, libReads - lib0, core.ImportReads - imp0
	}
	tg, lib, imp := load()
	// lib/result.oro is the one variant module the Go target's retractions
	// name, so it is read once; each imported file is read once
	if lib != 1 {
		t.Errorf("readVariant read a library module %d times in one load, want once", lib)
	}
	if imp == 0 || imp > 8 {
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
