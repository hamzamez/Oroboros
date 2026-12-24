package build

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// THE WORDS OF A TEXT COUNTED IN A DATABASE (examples/win/words.oro) are a Go map's: a word is found again by its key, and the table is read in its keys' order, which is the bytes'. One word is of 300 bytes, of which the first 255 are kept. The second run is over the first's database.
func TestWordsAreCountedInADatabase(t *testing.T) {
	dir := t.TempDir()
	text, err := os.ReadFile("../../docs/spec/effects.md")
	if err != nil {
		t.Fatal(err)
	}
	long := strings.Repeat("w", 300)
	text = fmt.Appendf(text, "\nété été %s x\t%s\r\n last", long, long)
	if err := os.WriteFile(filepath.Join(dir, "text"), text, 0o644); err != nil {
		t.Fatal(err)
	}
	n, all := map[string]int{}, 0
	for _, w := range bytes.FieldsFunc(text, func(r rune) bool { return r <= 32 }) {
		n[string(w[:min(len(w), 255)])]++
		all++
	}
	var want strings.Builder
	for _, w := range slices.Sorted(maps.Keys(n)) {
		if n[w] > 1 {
			fmt.Fprintf(&want, "%d %s\n", n[w], w)
		}
	}
	fmt.Fprintf(&want, "%d words, %d different\n", all, len(n))
	if n["été"] != 2 || len(n) < 100 {
		t.Fatal("a text of few words")
	}
	for _, target := range []string{"windows", "windows32"} {
		if got := winRunWith(t, "words", target, dir, "text"); got != want.String() {
			t.Errorf("%s:\n%s\nwant\n%s", target, got, want.String())
		}
	}
	if left, err := filepath.Glob(filepath.Join(dir, "*.log")); err != nil || len(left) > 0 {
		t.Errorf("it keeps a log: %v, %v", left, err)
	}
}
