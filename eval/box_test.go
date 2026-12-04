package eval_test

import (
	"strings"
	"testing"

	"oroboros/eval"
)

// A HOST'S TABLE ENTERS THE HOST'S EMPTY INTERFACE (ADR 0045, 0190): Σ_T T takes every type whose value is one host value
// (emit.Subsumes), and a table the host gave has its host type, `[][]string` here, recorded where the host gave it and carried
// through a join (the result's payload, joined across its error's test). The evaluator refused every table at `any`, where the
// old compiler took it (step 5(d)'s list, the Go library's acceptance programs). PlantNoHostTableBoxed refuses it again.
func TestAHostTableEntersTheEmptyInterface(t *testing.T) {
	const reason = "go.Value is required here"
	if _, err := compileWith("go", "testdata/box/rows.oro", "", "gen", false, nil); err != nil {
		t.Errorf("rows.oro: %v; want it compiled, its rows a host value", err)
	}
	eval.PlantNoHostTableBoxed = true
	_, err := compileWith("go", "testdata/box/rows.oro", "", "gen", false, nil)
	eval.PlantNoHostTableBoxed = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantNoHostTableBoxed: rows.oro %v, so this test cannot see a host's table boxed", err)
	}
}

// A TEXT BESIDE A TABLE IS ITS BYTES (ADR 0190 item 3): a table of texts read at an unknown index joins its entries, and where
// one was already the table a host's string is, a literal beside it is its UTF-8. The join recursed without end there, the
// evaluator overflowing its stack (path-filepath); what is no table beside a table is now refused by its reason.
// PlantTextNoTable leaves the literal as it is.
func TestATextBesideATableIsItsBytes(t *testing.T) {
	if _, err := compileWith("go", "../gauntlet/stdlib/acceptance/path-filepath.oro", "", "gen", true, nil); err != nil {
		t.Errorf("path-filepath.oro: %v; want it compiled", err)
	}
	eval.PlantTextNoTable = true
	_, err := compileWith("go", "../gauntlet/stdlib/acceptance/path-filepath.oro", "", "gen", true, nil)
	eval.PlantTextNoTable = false
	if err == nil || !strings.Contains(err.Error(), "one arm of a choice gives a table") {
		t.Errorf("PlantTextNoTable: path-filepath.oro %v, so this test cannot see a text joined as its bytes", err)
	}
}

// AN ALLOC COPIES A HOST'S WINDOW (ADR 0191): a table a host gave is a part of its memory until the next call that may write
// it, a place, and alloc is how a program asks for its value. The evaluator read alloc of any frozen table as the table, so
// tally-java's lines, copied as ADR 0191 asks, was still a window read after the next call. PlantAllocKeepsWindow reads it so.
func TestAnAllocCopiesAHostsWindow(t *testing.T) {
	const reason = "is a window into the host's memory"
	if _, err := compileWith("go", "testdata/box/window.oro", "", "gen", false, nil); err != nil {
		t.Errorf("window.oro: %v; want it compiled, its bytes copied", err)
	}
	eval.PlantAllocKeepsWindow = true
	_, err := compileWith("go", "testdata/box/window.oro", "", "gen", false, nil)
	eval.PlantAllocKeepsWindow = false
	if err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("PlantAllocKeepsWindow: window.oro %v, so this test cannot see the copy", err)
	}
}
