package stdlib

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// winspool.oro says how long a row of Windows' lists of printers and jobs is by a sum, which both triples read: it is the record's size, by the layout the compiler gives it, and clang holds that to the SDK's (TestWin32sDraftsAreClangs). The sums planted wrong are wrong.
func TestAPrintersRowsAreAsLongAsTheyAre(t *testing.T) {
	root := filepath.Join("..", "..", "targets")
	src, err := os.ReadFile(filepath.Join(root, "win32", "winspool.oro"))
	if err != nil {
		t.Fatal(err)
	}
	sums := regexp.MustCompile(`fn wide_(\w+)\(\) \{ (\d+) \* basetsd\.POINTER_BYTES(?: \+ (\d+))? \}`).FindAllStringSubmatch(string(src), -1)
	if len(sums) != 2 {
		t.Fatalf("%d sums, and there are 2", len(sums))
	}
	for target, pointer := range map[string]int64{"windows": 8, "windows32": 4} {
		tg, err := emit.LoadTarget(filepath.Join(root, target))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range sums {
			_, _, size, _, err := tg.FieldLayout("windows/winspool." + core.Unspell(s[1]))
			if err != nil {
				t.Fatal(err)
			}
			n, _ := strconv.ParseInt(s[2], 10, 64)
			more, _ := strconv.ParseInt("0"+s[3], 10, 64)
			if got := n*pointer + more; got != int64(size) {
				t.Errorf("%s: a %s is %d bytes, and the declaration says %d", target, s[1], size, got)
			}
			if got := (n+1)*pointer + more; got == int64(size) {
				t.Errorf("%s: a sum of one address more is right too, so this shows nothing", s[1])
			}
		}
	}
}
