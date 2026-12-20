package build

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
	"github.com/hamzamez/Oroboros/planted"
)

// A CLOSED LOOP IS RUN AFTER THE DECISION (ADR 0250): testdata/closedloop.oro's CRC-32 table is the program's constant data, the
// loop that made it gone, and its entries the run's; a table a closed loop fills and lends to a host stays code, so the host writes
// its own storage and the constant c, the same integers, reads 4 still. ir.PlantClosedLoopKept leaves the table's loop as code;
// ir.PlantClosedTableWritten makes the lent table the constant too, and the host writes the constant c reads.
func TestAClosedLoopIsRunAfterTheDecision(t *testing.T) {
	dir := t.TempDir()
	build := func() (string, string) {
		exe := filepath.Join(dir, "closedloop.exe")
		if err := run("../../targets", "testdata/closedloop.oro", "go", exe, "../../lib", false, false, ""); err != nil {
			t.Fatal(err)
		}
		out, err := program(exe, "a", "b").Output()
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")), lastCode
	}
	const want = "1996959894\n755167117\n9\n4"
	// the table a constant, read from the global its integers name, and one loop left, the lent table's
	table := func(code string) bool { return strings.Contains(code, "tbl7f46166529fb0b25") }
	out, code := build()
	if out != want {
		t.Errorf("printed\n%s\nwant\n%s", out, want)
	}
	if !table(code) || strings.Count(code, "for ; ;") != 1 {
		t.Errorf("the table should be constant data and the lent table's loop the one left:\n%s", code)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantClosedLoopKept = true
	_, code = build()
	ir.PlantClosedLoopKept = false
	if table(code) {
		t.Error("under PlantClosedLoopKept the table should be made at run time")
	}
	ir.PlantClosedTableWritten = true
	out, _ = build()
	ir.PlantClosedTableWritten = false
	if out == want {
		t.Error("under PlantClosedTableWritten the host should write the constant c reads")
	}
}

// loopsAsCode leaves every closed loop as code for the test (ADR 0250's run off): a witness whose program's loops read only
// constants, and whose subject is what a later pass does with such a loop, would otherwise see it computed while compiling.
func loopsAsCode(t *testing.T) {
	t.Helper()
	ir.ClosedLoopsRun = false
	t.Cleanup(func() { ir.ClosedLoopsRun = true })
}
