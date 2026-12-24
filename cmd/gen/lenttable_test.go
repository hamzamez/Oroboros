package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE OF ANOTHER'S WORDS ENDS BEFORE THEM: a word read out of `ks = keys(m)` is m's, and ks is given back like any table. Its words were said to be ks's, and ks was given back by nobody.
func TestATableOfAnothersWordsIsGivenBack(t *testing.T) {
	planted.Beside(t)
	const src = `use io
export fn tally(src ∈ Array(0..127)) (0..2^61) where 1 <= len(src) && len(src) <= 2^20 {
    var m := map(16)
    m["a" ++ ascii(src, 0, 1)] := 3
    ks = keys(m)
    loop k = 0, s = 0 {
        k >= len(ks) -> s
        else -> again(k + 1, (s + (case m[ks[k]] { 'some(x) -> x; 'none -> 0 })) mod 1000000007)
    }
}
`
	frees := func() int {
		ll, err := surfaceGen(t, "windows", map[string]string{"p.oro": src})
		if err != nil {
			t.Fatal(err)
		}
		return strings.Count(ll, "call i32 @HeapFree(")
	}
	want := frees()
	if want == 0 {
		t.Fatal("nothing is given back")
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantLentByTheHolder = true
	if got := frees(); got >= want {
		t.Errorf("PlantLentByTheHolder: ks is given back by nobody, and %d are, as the %d without it", got, want)
	}
	ir.PlantLentByTheHolder = false
}
