package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A LAW IS ASKED WHERE A WHOLE SIDE OF IT STANDS: associativity at one (a, b, c) proves that what is taken out of a group and put in again is there, where every combination of the terms is six thousand facts. A thing the law does not give is refused still.
func TestALawIsAskedWhereItStands(t *testing.T) {
	was := ir.NoCache
	ir.NoCache = true
	defer func() { ir.NoCache = was }()
	const src = `use next/algebra
use io

fn taken(p ∈ SET, q ∈ SET, m ∈ algebra.Group(SET)) (r ∈ Int) ensure m.op(p, r) == q {
    assert m.op(m.op(p, m.back(p)), q) == m.op(p, m.op(m.back(p), q))
    m.op(m.back(p), q)
}

export fn main() { ignore(io.print_int(1)) }
`
	ask := func(src string) (facts, few int, err error) {
		n, k := ir.InstancesMade.Get(), ir.LawProofs.Get()
		_, err = surfaceGen(t, "go", map[string]string{"p.oro": src})
		return ir.InstancesMade.Get() - n, ir.LawProofs.Get() - k, err
	}
	// of 0..99 every combination was asked for forty seconds, and nothing found
	if _, few, err := ask(strings.ReplaceAll(src, "SET", "0..99")); err != nil || few == 0 {
		t.Errorf("a group on 0..99: %v, %d claims of the whole sides alone", err, few)
	}
	if _, _, err := ask(strings.ReplaceAll(src, "SET", "Nat")); err != nil {
		t.Errorf("a group on ℕ: %v", err)
	}
	wrong := `use next/algebra
use io

fn taken(p ∈ Nat, q ∈ Nat, m ∈ algebra.Monoid(Nat)) (r ∈ Int) ensure r == m.op(q, p) { m.op(p, q) }

export fn main() { ignore(io.print_int(1)) }
`
	if _, _, err := ask(wrong); err == nil || !strings.Contains(err.Error(), "does not establish its `ensure`, r == m.op(q, p)") {
		t.Errorf("a monoid that need not commute: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLawEverywhere = true
	defer func() { ir.PlantLawEverywhere = false }()
	if _, few, _ := ask(strings.ReplaceAll(src, "SET", "Nat")); few != 0 {
		t.Errorf("PlantLawEverywhere: %d claims proven of the whole sides alone", few)
	}
}
