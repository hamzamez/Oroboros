package eval

import (
	"fmt"
	"math/rand/v2"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A THING WRITTEN STANDS WHILE ONE WRITING OF IT DOES (ledger.go), whatever the order of proofs begun, kept and thrown away. What is true is read off the writings themselves: each is kept with the proof it was made in, and one is gone
// where that proof went back past it. A program was told "a claim was asked of nobody" by what its store held: `told`'s proof, thrown away, took back what `write`'s, kept, had found written (ledger-2026-12-27).
func TestWhatIsWrittenStandsWhileAWritingDoes(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	run := func(seed uint64) error {
		r := rand.New(rand.NewPCG(seed, 27))
		l := &ledger{ends: map[endKey]*ir.End{}, used: map[string]bool{}, seen: map[int64]bool{}}
		stands := map[int]int{} // the writings of each thing that stand
		names := []string{"a", "b", "c"}
		is := func(k int) bool {
			switch {
			case k < 3:
				return l.used[names[k]]
			case k < 6:
				return l.seen[int64(k)]
			}
			return l.end(endKey{int64(k), "", range_}).Done
		}
		var said string
		var proof func(depth int)
		proof = func(depth int) {
			type at struct{ log, mine int }
			var mine []int // what this proof wrote
			marks := []at{{l.at(), 0}}
			for range r.IntN(12) + 1 {
				switch r.IntN(5) {
				case 0, 1:
					k := r.IntN(9)
					switch {
					case k < 3:
						put(l, &l.used, names[k])
					case k < 6:
						put(l, &l.seen, int64(k))
					default:
						l.end(endKey{int64(k), "", range_}).Is()
					}
					mine = append(mine, k)
					stands[k]++
				case 2:
					marks = append(marks, at{l.at(), len(mine)})
				case 3:
					m := marks[r.IntN(len(marks))]
					l.back(m.log)
					for _, k := range mine[m.mine:] {
						stands[k]--
					}
					mine = mine[:m.mine]
					for marks[len(marks)-1].log > m.log || marks[len(marks)-1].mine > m.mine {
						marks = marks[:len(marks)-1]
					}
				case 4:
					if depth < 4 {
						end := l.apart()
						proof(depth + 1)
						end()
					}
				}
				for k := range 9 {
					if is(k) != (stands[k] > 0) && said == "" {
						said = fmt.Sprintf("seed %d: thing %d is written %v, and %d writings of it stand", seed, k, is(k), stands[k])
					}
				}
			}
		}
		proof(0)
		if said != "" {
			return fmt.Errorf("%s", said)
		}
		return nil
	}
	for seed := range uint64(3000) {
		if err := run(seed); err != nil {
			t.Fatal(err)
		}
	}
	PlantWrittenOnce = true
	defer func() { PlantWrittenOnce = false }()
	for seed := range uint64(3000) {
		if run(seed) != nil {
			return
		}
	}
	t.Error("a thing written once goes with its first writing, and the test cannot see it")
}
