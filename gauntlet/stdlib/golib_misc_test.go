package stdlib

import (
	"path/filepath"
	"strings"
	"testing"
)

// AN ORDER GO'S DOCUMENT DOES NOT STATE IS READ OFF ITS SOURCE (golib3-misc-2026-12-23): math/rand's Shuffle calls its swap in a loop on the caller's goroutine, and go doc is silent.
// Each such row's sentence is in the file it names, as each row over a sequence's application is in iter's document; one that is in neither is found nowhere.
func TestAnOrderIsReadOffGosSource(t *testing.T) {
	rows, err := markerRows(filepath.Join(root, "gauntlet", "stdlib", "callbacks-go-markers.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"math/rand.Shuffle", "math/rand.Rand.Shuffle", "math/rand/v2.Shuffle", "math/rand/v2.Rand.Shuffle", "iter.Seq.call", "iter.Seq2.call"} {
		r := rows[name]
		if r.escape != "L" || r.order != "S" || r.sentence == "" || r.at == "" {
			t.Errorf("%s's row is %+v", name, r)
			continue
		}
		text, err := goDoc(r.at)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(text, r.sentence) {
			t.Errorf("%s: %q is not in %s", name, r.sentence, r.at)
		}
		if strings.Contains(text, strings.Replace(r.sentence, "swap(i, j)", "go swap(i, j)", 1)+"!") {
			t.Errorf("planted: %s: a loop Go has not was found in %s", name, r.at)
		}
	}
	if _, err := goDoc("src/math/rand/none.go"); err == nil {
		t.Error("planted: a file Go has not was read")
	}
}
