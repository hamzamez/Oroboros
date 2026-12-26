package gen

import (
	"fmt"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A CLOSED BLOCK'S VALUE IS KEPT BY ITS TEXT AND WHAT IT REACHES (eval/blockkept.go): it is read from the store by the next program that has it, and computed again where a definition it reaches is another, though its own text is the same.
// The numbers are this run's own, since the store outlives the run.
func TestABlocksValueIsKeptByWhatItReaches(t *testing.T) {
	const module = `pub notation sum(w ∈ String) { b = utf8_encode(w); loop i = 0, s = 0 { i >= len(b) -> s; else -> again(i + 1, s + weight(b[i])) } }
fn weight(n ∈ 0..255) (Int) { n + %d }
`
	own := int(time.Now().UnixNano() % (1 << 40))
	ask := func(add int, more string) (string, int) {
		from := eval.BlocksKept.Get()
		out, err := surfaceGen(t, "go", map[string]string{"s.oro": fmt.Sprintf(module, add),
			"p.oro": fmt.Sprintf("use s\n%sS = s.sum { a%d }\nexport fn f(i ∈ 0..3) (Int) { S + i }\n", more, own)})
		if err != nil {
			t.Fatal(err)
		}
		return out, eval.BlocksKept.Get() - from
	}
	one, n := ask(1, "")
	if n != 0 {
		t.Fatalf("a text no one has written before was in the store %d times", n)
	}
	if again, n := ask(1, ""); n != 1 || again != one {
		t.Errorf("asked again: read from the store %d times, want once, and the same text:\n%s\n%s", n, one, again)
	}
	if again, n := ask(1, "fn g(x ∈ Int) (Int) { x }\n"); n != 1 || again != one { // another program that has it
		t.Errorf("asked in another program: read from the store %d times, want once", n)
	}
	if other, n := ask(2, ""); n != 0 || other == one {
		t.Errorf("a definition it reaches is another: read from the store %d times, and the sum of ten or more letters is the same", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantBlockKeptByText = true
	defer func() { eval.PlantBlockKeptByText = false }()
	ask(3, "")
	if stale, n := ask(4, ""); n != 1 || stale == one {
		t.Errorf("kept by its own text alone: read from the store %d times; want the other's sum, once, or the test sees nothing", n)
	}
}
