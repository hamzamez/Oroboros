package gen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
)

// wordsTableSrc fills a table of Strings with a text's words, born full of "", and counts one word in it, its first
// element read before the count and used after it (so the table must outlive the read); ESCAPE is a statement the
// variants put before the store. One function, so that no definition kept apart hides the stores from the release pass.
const wordsTableSrc = `export fn count(src ∈ Array(0..127)) (0..2^20) where len(src) <= 2^20 {
    n = len(src)
    var ws := array { "" : _ ∈ 0..n }
    nw = loop i = 0, k = 0 {
        i < 0 || i >= n || k < 0 || k >= n -> k
        src[i] == 32 -> again(i + 1, k)
        else -> {
            e = loop j = i + 1 { j >= n || src[j] == 32 -> j; else -> again(j + 1) }
            w = ascii(src, i, e - i)
            ESCAPE
            ws[k] := w
            again(e, k + 1)
        }
    }
    first = ws[0]
    c = loop j = 0, c = 0 { j >= nw || j >= len(ws) -> c; ws[j] == "the" -> again(j + 1, c + 1); else -> again(j + 1, c) }
    if first == "a" && c < 2^19 { c + 1 } else { c }
}
`

// genWin is the LLVM module cmd/gen writes for src on windows, in this process, so a planted fault reaches it.
func genWin(t *testing.T, src string) (string, error) {
	t.Helper()
	dir, err := os.MkdirTemp(".", "strtabtest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	if err := os.WriteFile(filepath.Join(dir, "p.oro"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "p.ll")
	if err := run("../../targets", filepath.Join(dir, "p.oro"), "windows", out, "", "../../lib", false, ""); err != nil {
		return "", err
	}
	b, err := os.ReadFile(out)
	return string(b), err
}

// A TABLE OF STRINGS OWNS ITS WORDS (containment-research §7, plan item 14): a table born full of the empty literal whose
// every other element is a word moved in releases its words at its death (its drop glue's own release beside the table's),
// each element read out a borrow of it. THE PLANTED FAULTS: every element an escape, as before (one release, the table's);
// an element read out as no one's, and a drop glue over a table holding a caller's text that was given no share, each refused by W11 (a literal is owned by whoever has it, and asked at its end: literal.go).
func TestATableOfStringsOwnsItsWords(t *testing.T) {
	// the table kept a table of copies, its subject (segtab.go would hold it as its words' segments, and nothing to drop)
	ir.PlantSegmentTablesOff = true
	defer func() { ir.PlantSegmentTablesOff = false }()
	plain := strings.Replace(wordsTableSrc, "ESCAPE", "()", 1)
	frees := func() int {
		ll, err := genWin(t, plain)
		if err != nil {
			t.Fatal(err)
		}
		return releasesIn(ll)
	}
	owns := frees()
	ir.PlantStrElemsEscape = true
	escaped := frees()
	ir.PlantStrElemsEscape = false
	if owns <= escaped {
		t.Errorf("the table's words released: want more release sites than %d with every element an escape, got %d", escaped, owns)
	}
	const callers = "export fn f(s ∈ String, n ∈ 0..9) (Int) {\n    var b := array { \"\" : _ ∈ 0..3 }\n    b[n mod 4] := s\n    b[(n + 1) mod 4] := \"a\" ++ decimal(n)\n    len(utf8_encode(b[2]))\n}\n"
	for _, c := range []struct {
		name     string
		plant    *bool
		src      string
		unshared bool
	}{
		{"an element read out as no one's", &ir.PlantStrElemUnborrowed, plain, false},
		{"a drop glue over a table holding a caller's text", &ir.PlantStrDropAny, callers, true},
	} {
		ir.PlantNoShare = c.unshared
		if _, err := genWin(t, c.src); err != nil {
			t.Fatalf("%s, without the fault: %v", c.name, err)
		}
		*c.plant = true
		_, err := genWin(t, c.src)
		*c.plant, ir.PlantNoShare = false, false
		if err == nil || !strings.Contains(err.Error(), "W11") {
			t.Errorf("%s: want W11's refusal, got %v", c.name, err)
		}
	}
}

// A TABLE OF WORDS IS ONE CLASS WITH WHAT IT IS JOINED WITH (ir/segtab.go's closure; cmd/build's TestATableOfWordsIsOneClass runs one). The fault grows the class along the flow
// alone, and the program is refused.
func TestAJoinedTableOfWordsIsOneClass(t *testing.T) {
	const src = `export fn f(src ∈ Array(0..127), q ∈ 0..9) (Int) where len(src) == 200 {
    var b := array { "" : _ ∈ 0..3 }
    r = if q > 5 { { u = if q > 3 { { var z := array { "" : _ ∈ 0..3 }; z[2] := ascii(src, 31 + q, 0); z } } else { alloc(array { b[3], ascii(src, 23 + q, 7), b[3], "" }) }
        if u[3] == u[1] { 1 } else { 2 } } } else { b[q % 3] := ascii(src, q, 3); 0 }
    if b[1] == "x" { r } else { r + 5 }
}
`
	if _, err := genWin(t, src); err != nil {
		t.Error(err)
	}
	ir.PlantSegmentForwardOnly = true
	ir.PlantProvenTestKept = true // or q > 3, which is proven, is no choice, and no two are joined
	_, err := genWin(t, src)
	ir.PlantProvenTestKept = false
	ir.PlantSegmentForwardOnly = false
	if err == nil {
		t.Error("with the class grown along the flow alone, the join of two representations should be refused")
	}
}
