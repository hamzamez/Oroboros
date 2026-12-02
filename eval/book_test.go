package eval_test

import (
	"os"
	"strings"
	"testing"
)

// Every program of the book, for Go: what the compiler before accepts and refuses is accepted and refused (ORO_BOOK, its outcomes).
func TestBook(t *testing.T) {
	list := os.Getenv("ORO_BOOK")
	if list == "" {
		t.Skip("ORO_BOOK")
	}
	text, _ := os.ReadFile(list)
	target := os.Getenv("ORO_TARGET")
	if target == "" {
		target = "go"
	}
	n, lost, gained := 0, 0, 0
	for _, l := range strings.Split(strings.TrimSpace(string(text)), "\n") {
		w := strings.SplitN(strings.TrimSpace(l), "\t", 3)
		if only := os.Getenv("ORO_ONLY"); only != "" && !strings.Contains(w[0], only) {
			continue
		}
		n++
		err := guard(func() error { return compileNoting(target, "../"+w[0], false, func(string) {}) })
		switch {
		case err != nil && w[1] == "0":
			lost++
			t.Logf("LOST %s: %s", w[0], cut(err.Error(), 200))
		case err == nil && w[1] != "0":
			gained++
			t.Logf("GAINED %s: was %s", w[0], cut(w[2], 200))
		case err != nil && os.Getenv("ORO_WHY") != "":
			t.Logf("BOTH %s\n   was %s\n   now %s", w[0], cut(w[2], 160), cut(err.Error(), 160))
		}
	}
	t.Logf("%d: %d lost, %d gained", n, lost, gained)
}
