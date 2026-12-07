package ir

import "testing"

// byteReads compiles src on windows and counts the String byte reads (`str.utf8`) of its final IR.
func byteReads(t *testing.T, src string) int {
	t.Helper()
	c, err := compiled(t, "windows", src)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	c.final(t).Walk(func(r *Region) {
		for _, s := range r.Stmts {
			if s.Op == OCall && s.Name == "llvm/str.utf8" {
				n++
			}
		}
	})
	return n
}

// A WORD'S COPY IS MADE WHERE IT IS KEPT (copysink.go): counting words in a map keyed by strings, the hash and the
// equalities read the text, so none of the word's bytes is read through a copy. THE PLANTED FAULT copies every word where it
// is made, as before: the probe reads the copy's bytes, more reads of a String.
func TestAWordsCopyIsMadeWhereItIsKept(t *testing.T) {
	sunk := byteReads(t, wordKeySrc)
	PlantWordCopiesKept = true
	copied := byteReads(t, wordKeySrc)
	PlantWordCopiesKept = false
	if sunk >= copied {
		t.Errorf("String byte reads: %d with the word read through its text, %d with it copied where made: want fewer", sunk, copied)
	}
}
