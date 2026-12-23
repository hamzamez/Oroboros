package build

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// places (examples/lines/places.oro) FINDS WHAT A REGULAR EXPRESSION FINDS: a text of a fresh seed over few letters, so that matches would overlap, and patterns that are a word, begin with
// one, and begin with none, against regexp's own search of the whole text and lines counted here. A pattern that is nowhere, and one that is no pattern, are in the status.
func TestPlacesFindsWhatRegexpFinds(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "places.exe")
	if err := run("../../targets", "../../examples/lines/places.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	ask := func(args ...string) (string, string, int) {
		c := program(exe, args...)
		c.Dir = dir
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return out.String(), said.String(), c.ProcessState.ExitCode()
	}
	seed := planted.Seed(t)
	r := rand.New(rand.NewSource(seed))
	text := make([]byte, 3000)
	for i := range text {
		text[i] = "aaabbc \n"[r.Intn(8)]
	}
	if err := os.WriteFile(filepath.Join(dir, "text"), text, 0o644); err != nil {
		t.Fatal(err)
	}
	patterns := []string{"aa", "ab+c?", "aba", "[bc]a", "a\nb", "c$", "b.*c"}
	want := ""
	for _, p := range patterns {
		ms := regexp.MustCompile(p).FindAllIndex(text, -1)
		want += fmt.Sprintf("%s %d\n", p, len(ms))
		for _, m := range ms {
			before := string(text[:m[0]])
			want += fmt.Sprintf("%d:%d %s\n", 1+strings.Count(before, "\n"), m[0]-strings.LastIndex(before, "\n"), text[m[0]:m[1]])
		}
	}
	if out, said, code := ask(append([]string{"text"}, patterns...)...); out != want || said != "" || (code != 0) != strings.Contains(want, " 0\n") {
		t.Fatalf("seed %d: %d %q\n%.1500s\nwant\n%.1500s", seed, code, said, out, want)
	}
	if out, _, code := ask("text", "zz", "a*"); code != 1 || !strings.HasPrefix(out, "zz 0\na* ") {
		t.Errorf("a pattern that is nowhere: %d %.100q", code, out)
	}
	if out, said, code := ask("text", "a(", "zz"); code != 2 || out != "zz 0\n" || !strings.Contains(said, "a pattern: error parsing regexp") {
		t.Errorf("no pattern: %d %q %q", code, out, said)
	}
	if _, said, code := ask("none", "a"); code != 2 || !strings.Contains(said, "the text: open none") {
		t.Errorf("no text: %d %q", code, said)
	}
}
