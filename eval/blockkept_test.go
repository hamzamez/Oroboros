package eval_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A BLOCK'S RUN PROVED IS KEPT WITH ITS VALUE (blockkept.go): the loops it ended are counted in the compile that reads the value as in the one that computed it. The fault keeps the value alone.
func TestAKeptBlockSaysItsLoops(t *testing.T) {
	dir, own := t.TempDir(), time.Now().UnixNano()
	os.WriteFile(filepath.Join(dir, "s.oro"), []byte("pub notation sum(w ∈ String) { b = utf8_encode(w); loop i = 0, s = 0 { i >= len(b) -> s; else -> again(i + 1, s + int(b[i])) } }\nfn int(n) { loop k = 0 { k >= n -> k; else -> again(k + 1) } }\n"), 0o644)
	counted := func(k int) (string, int) {
		p := filepath.Join(dir, "p.oro")
		os.WriteFile(p, []byte(fmt.Sprintf("use s\nS = s.sum { a%d%d }\nexport fn f(i ∈ 0..3) (Int) { S + i }\n", own, k)), 0o644)
		var notes []string
		from := eval.BlocksKept.Get()
		if _, err := compileWith("go", p, "", "s", false, func(s string) { notes = append(notes, s) }); err != nil {
			t.Fatal(err)
		}
		return strings.Join(notes, "\n"), eval.BlocksKept.Get() - from
	}
	first, _ := counted(1)
	if again, n := counted(1); n != 1 || again != first || !strings.Contains(first, "2 of 2 loop(s) proven terminating") {
		t.Errorf("the second compile read %d blocks from the store and says\n%s\nand the first\n%s", n, again, first)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantKeptLoopsUnsaid = true
	defer func() { eval.PlantKeptLoopsUnsaid = false }()
	first, _ = counted(2)
	if again, _ := counted(2); again == first {
		t.Errorf("the loops not kept, and the second compile says what the first does, so this test sees nothing:\n%s", again)
	}
}
