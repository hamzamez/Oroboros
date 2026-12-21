package ir

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// THE PRINTER IS A SECTION OF THE READER, read ∘ print = id, on every string: the reader takes NFC text alone, so a string
// that is not NFC is written with its scalars past ASCII escaped, and one that is NFC as itself (readers-2026-12-10, the book's
// looks.oro, whose proven functions did not read back). Planted: PlantStringUnescaped writes it as itself, and it does not read.
func TestAStringReadsBackWhateverItsForm(t *testing.T) {
	strs := []string{"é", "é", "plain", "\U0001F468‍\U0001F469", "äb́", "́", "tab\tand \"quote\""}
	back := func(s string) (string, error) {
		ts, err := core.ReadRaw("(s " + quote(s) + ")")
		if err != nil {
			return "", err
		}
		return ts[0].Kids[1].Str, nil
	}
	for _, s := range strs {
		got, err := back(s)
		if err != nil || got != s {
			t.Errorf("%q printed as %s reads back as %q, %v", s, quote(s), got, err)
		}
	}
	if quote("é") != "\"é\"" {
		t.Errorf("an NFC string is written as itself: %s", quote("é"))
	}
	PlantStringUnescaped = true
	_, err := back("é")
	PlantStringUnescaped = false
	if err == nil {
		t.Error("PlantStringUnescaped: a string that is not NFC, written as itself, read back, so this test cannot see the escape")
	}
}
