package eval_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// A MEMBER OF A FAMILY OVER SETS, COMPILED ONCE AND CALLED, IS READ BACK FROM ITS TEXT (ADR 0038): `size#[option(int)]` is the program's own function, and its brackets, which an instance of a target's declaration has in its
// name too, made of it an operation the target was asked for (examples/json/fleet.oro, wholefill-2026-12-29 §8).
func TestAMemberIsReadBackFromItsText(t *testing.T) {
	const src = `use os
use io
fn size(S, t ∈ Array(S)) (Int) { loop i = 0, n = 0 { i >= len(t) -> n; i % 3 == 1 -> again(i + 1, n + 2); else -> again(i + 1, n + 1) } }
export fn main() () {
    n = len(os.Args()) mod 3
    t = alloc(array { if k == 1 { 'some(k) } else { 'none } : k ∈ 0..n })
    io.print_int(size(Option(0..9), t))
    io.print_int(size(Option(0..9), t))
}
`
	path := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	from := eval.CloseFrom
	eval.CloseFrom = 1
	defer func() { eval.CloseFrom = from }()
	us, err := compile("go", path, "", "gen", false)
	if err != nil {
		t.Fatal(err)
	}
	var funcs []*ir.Func
	code, member := map[string]string{}, false
	for _, u := range us {
		funcs, code[u.Name], member = append(funcs, u.Func), u.Code, member || strings.HasSuffix(u.Name, ")]")
	}
	if !member {
		t.Fatal("no member stands apart, so nothing here is asked")
	}
	ask := func() error {
		p, err := ir.Read(ir.Print(&ir.Program{Target: "go", Stage: ir.StageP, Funcs: funcs}))
		if err != nil {
			return err
		}
		fresh, err := emit.LoadTarget(filepath.Join("..", "targets", "go"))
		if err != nil {
			t.Fatal(err)
		}
		if err := fresh.Instances(p.Calls()); err != nil {
			return err
		}
		ir.RegisterProgram(fresh, p)
		if err := ir.Verify(fresh, p); err != nil {
			return err
		}
		for _, f := range p.Funcs {
			if got, err := golang.FromFunc(fresh, f); err != nil {
				return err
			} else if got != code[f.Name] {
				return errDiffer(f.Name)
			}
		}
		return nil
	}
	if err := ask(); err != nil {
		t.Error(err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantOwnCallAnInstance = true
	defer func() { ir.PlantOwnCallAnInstance = false }()
	if err := ask(); err == nil || !strings.Contains(err.Error(), "takes no static parameters") {
		t.Errorf("with the member looked for in the target: %v", err)
	}
}
