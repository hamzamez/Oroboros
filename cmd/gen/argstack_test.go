package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// NOTHING IS KEPT OF THE SLICE A STATEMENT'S ARGUMENTS STAND IN (argstack-2026-12-31): written over once each statement is evaluated, every program's code is the same, of loops inside loops, of tables read while
// they are filled, and of static data read at an index. Nothing is taken from the store, or the second compile would ask no analysis. Seen by writing over them before the statement is evaluated.
func TestAStatementsArgumentsAreNotKept(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	defer func(was bool) { ir.NoCache = was }(ir.NoCache)
	ir.NoCache = true
	programs := []string{"table/sieve", "num/ledger", "lines/ages", "hash/crc32"}
	of := func() (out []string) {
		for _, p := range programs {
			f := filepath.Join(t.TempDir(), "p.go")
			said := "accepted"
			if err := Run(Options{Target: "go", Name: "p", Package: "main", Out: f, Targets: "../../targets", Path: "../../lib", Src: "../../examples/" + p + ".oro"}); err != nil {
				said = err.Error()
			}
			b, _ := os.ReadFile(f)
			out = append(out, said+"\n"+string(b))
		}
		return
	}
	as := of()
	ir.PlantArgsOverwritten = true
	over := of()
	ir.PlantArgsOverwritten = false
	for i, p := range programs {
		if !strings.HasPrefix(as[i], "accepted") || len(as[i]) < 500 {
			t.Errorf("%s: no code to compare: %s", p, as[i])
		}
		if as[i] != over[i] {
			t.Errorf("%s: other code when what a statement was given is written over after it", p)
		}
	}
	ir.PlantArgsWrittenEarly = true
	early := of()
	ir.PlantArgsWrittenEarly = false
	same := true
	for i := range as {
		same = same && as[i] == early[i]
	}
	if same {
		t.Error("PlantArgsWrittenEarly: written over before they are read, and nothing is decided otherwise: the test sees nothing")
	}
}
