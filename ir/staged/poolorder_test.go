package staged

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A POOL'S WORK IS BEGUN FIRST COME, FIRST SERVED (next/pool): with one worker, what it says it begins stands in the order it was asked in, whichever pieces it dies at and in whatever order the rest happens. Of two workers nobody says which
// begins first, so there is nothing to ask.
func TestAPoolBeginsWhatCameFirst(t *testing.T) {
	planted.Beside(t)
	seed := planted.Seed(t)
	program := func(draw *rand.Rand) string {
		n, asks := 3+draw.Intn(6), ""
		for i := range n {
			asks += fmt.Sprintf("    send(p, call.'ask(%d, 'does(%d, %v), self))\n", i, i, draw.Intn(3) > 0)
		}
		return fmt.Sprintf(`use go/fmt
use next/call
use next/pool
use supervise
set Piece = 'does(0..9, Bool) ∪ 'none_yet
set Pool  = pool.To(Piece, 0..9)
fn worker(k ∈ 0..9, p ∈ Address(Pool)) () receive pool.ToWorker(Piece) {
    pool.work(k, p, self, fn() { receive { m -> m } }, fn(a, m) { watch(a, m) }, fn(w) {
        case w { 'does(n, well) -> { fmt.Println(1, n); if well { n } else { abandon("at it") } }; 'none_yet -> 0 }
    })
}
fn desk() () receive Pool {
    here = self
    pool.run(1, %d, fn() { receive { m -> m } }, fn(a, m) { watch(a, m) }, fn(k) { start(supervise.keep(9, fn() { worker(k, here) })) })
}
export fn main() () receive call.Reply(0..9) {
    p = start(desk())
%s    loop k = 0 { k == %d -> (); else -> { receive { call.'answer(_, _) -> (); call.'refusal(_) -> (); call.'loss(_) -> (); call.'ended(_) -> (); call.'alarm -> () }; again(k + 1) } }
    send(p, call.'stop)
}
`, n, asks, n)
	}
	law := func(said [][]int64, end error) error {
		if end != nil {
			return end
		}
		for i, s := range said {
			if s[1] != int64(i) {
				return fmt.Errorf("piece %d is begun when %d pieces were", s[1], i)
			}
		}
		if len(said) == 0 {
			return fmt.Errorf("nothing is begun")
		}
		return nil
	}
	draw := rand.New(rand.NewSource(seed))
	for range 8 {
		src := program(draw)
		if err := saysOf(t, src, nil, seed, 40, true, law); err != nil {
			t.Errorf("seed %d: %v\n%s", seed, err, src)
		}
	}
	if !planted.Due(t) {
		return
	}
	changed, draw := library(t, "pool", "if last < 0 { first := p } else { behind[last] := p }", "if last < 0 { first := p } else { behind[p] := first; first := p }"), rand.New(rand.NewSource(seed))
	for range 20 {
		if err := saysOf(t, program(draw), changed, seed, 40, true, law); err != nil {
			if !strings.Contains(err.Error(), "is begun when") {
				t.Errorf("the last that came is begun first, and what is seen is something else: %v", err)
			}
			return
		}
	}
	t.Error("the last that came is begun first, and twenty programs say nothing of it")
}
