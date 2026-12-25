package core

import (
	"strings"
	"testing"
)

// A NOTATION'S TEXT IS THE SAME WHATEVER THE FILE'S LINE ENDS ARE (the raylib session's 14, 2026-12-25), its text on lines of their own or begun on the opening's.
func TestABlocksLinesEndInNewlines(t *testing.T) {
	for _, block := range []string{"m.k {\n    a\n      b\n\n    c\n}", "m.k { a\n    b\n    c }", "m.k #{ a }\n  b }#"} {
		texts := func(src string) (out []string) {
			toks, err := lexWith(src, map[string]bool{"m.k": true})
			if err != nil {
				t.Fatal(err)
			}
			for _, k := range toks {
				if k.kind == tBlock {
					out = append(out, k.text)
				}
			}
			return out
		}
		a, b := texts(block), texts(strings.ReplaceAll(block, "\n", "\r\n"))
		if len(a) != 1 || len(b) != 1 || a[0] != b[0] || !strings.Contains(a[0], "\n") {
			t.Errorf("%q gives %q, and %q with Windows' line ends", block, a, b)
		}
	}
}
