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
