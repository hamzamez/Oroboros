package webidl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// THE ROWS SAY THE WHOLE OF WHAT A DRAFT IS READ OFF: the draft of the page they say is the draft they were written with, byte for byte, and their rows are they. So the evidence in the repository stands
// for the two archives, which are not in it. ORO_WEBIDL names a folder of drafts and rows to ask, the archives' own (browsergen.go).
func TestTheEvidenceIsTheWholeOfTheDraft(t *testing.T) {
	dir := filepath.Join("..", "browser")
	fs, _ := filepath.Glob(filepath.Join(dir, "*.tsv"))
	rows := map[string]string{}
	for _, f := range fs {
		if b, err := os.ReadFile(f); err != nil {
			t.Fatal(err)
		} else if n := strings.TrimSuffix(filepath.Base(f), ".tsv"); !strings.HasPrefix(n, "prose") && n != "differs" {
			rows[n] = string(b)
		}
	}
	if len(rows) < 100 {
		t.Fatalf("%d files of rows", len(rows))
	}
	pg, err := Evidence(rows)
	if err != nil {
		t.Fatal(err)
	}
	files, again, _, _, _ := pg.Draft()
	for f, s := range rows {
		if again[f] != s {
			t.Errorf("%s.tsv: its page's rows are others:\n%s", f, differs(s, again[f]))
		}
	}
	if d := os.Getenv("ORO_WEBIDL"); d != "" {
		for f, s := range files {
			b, _ := os.ReadFile(filepath.Join(d, f+".oro"))
			if string(b) != s {
				t.Errorf("%s.oro: the archives' draft is another:\n%s", f, differs(string(b), s))
			}
		}
	}
}

func differs(a, b string) string {
	as, bs := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range as {
		if i >= len(bs) || as[i] != bs[i] {
			other := "nothing"
			if i < len(bs) {
				other = bs[i]
			}
			return as[i] + "\n" + other
		}
	}
	return "more lines"
}

// ONLY AN INTERFACE THE PAGE HAS BY ITS NAME IS ASKED (the browser review of 2026-12-24, 1.5): `x instanceof ScrollToOptions` was a ReferenceError, a dictionary's name and an enumeration's being no name of the page's, nor that of what
// WebGL calls an extension.
func TestOnlyAnInterfaceIsAsked(t *testing.T) {
	var pg Page
	if err := pg.Read("x", `[Exposed=*] interface Up {}; [Exposed=(Window,Worker)] interface Down : Up {}; [Exposed=Worker] interface Far {}; [LegacyNoInterfaceObject, Exposed=Window] interface Old {};
dictionary Options { long top; }; enum Way { "a", "b" };`); err != nil {
		t.Fatal(err)
	}
	drawn := func() string {
		var out []string
		for _, n := range []string{"Up", "Down", "Far", "Old", "Options", "Way"} {
			if pg.Defs[n].named() {
				out = append(out, n)
			}
		}
		return strings.Join(out, " ")
	}
	if got := drawn(); got != "Up Down" {
		t.Errorf("asked of are %q, want Up and Down", got)
	}
	for _, n := range []string{"Up", "Far", "Old"} { // the row says it, and is read back so
		var back Page
		if err := back.Read("x", pg.Defs[n].Text()); err != nil || back.Defs[n].named() != pg.Defs[n].named() {
			t.Errorf("%s: its row %q reads back another: %v", n, pg.Defs[n].Text(), err)
		}
	}
	PlantEverySetNamed = true
	got := drawn()
	PlantEverySetNamed = false
	if got == "Up Down" {
		t.Error("with every set named, a dictionary is to be asked of")
	}
}
