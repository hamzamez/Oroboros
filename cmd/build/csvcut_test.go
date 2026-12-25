package build

import (
	"bytes"
	"encoding/csv"
	"math/rand"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// csvcut (examples/lines/csvcut.oro) IS Go's encoding/csv, cut: random records of fields that need quoting and do not, the columns asked by name and by number,
// against the same written here. And what it refuses: a column that is none, a record not as wide as the first, what is no CSV; and an empty input is no record.
func TestCsvcutAgreesWithGo(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "csvcut.exe")
	if err := run("../../targets", "../../examples/lines/csvcut.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	ask := func(in string, args ...string) (string, string, int) {
		c := program(exe, args...)
		c.Stdin = strings.NewReader(in)
		var out, said bytes.Buffer
		c.Stdout, c.Stderr = &out, &said
		_ = c.Run()
		return out.String(), said.String(), c.ProcessState.ExitCode()
	}
	write := func(rows [][]string) string {
		var b bytes.Buffer
		w := csv.NewWriter(&b)
		if err := w.WriteAll(rows); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	draw := rand.New(rand.NewSource(planted.Seed(t)))
	pieces := []string{"", "a", "b c", "\"", ",", "\n", "é", " x", "12"}
	rows, cut := [][]string{{"id", "two words", "a,b", "4"}}, [][]string(nil)
	for i := 0; i < 300; i++ {
		r := make([]string, 4)
		for j := range r {
			r[j] = pieces[draw.Intn(len(pieces))] + pieces[draw.Intn(len(pieces))]
		}
		r[0] = "x" + r[0] // a record of nothing but empty fields is written as one, and read
		rows = append(rows, r)
	}
	for _, r := range rows {
		cut = append(cut, []string{r[2], r[0], r[3], r[2]})
	}
	// the last by its name, `4`, which is its number too, and a column twice
	if got, said, code := ask(write(rows), "a,b", "1", "4", "3"); got != write(cut) || said != "" || code != 0 {
		t.Errorf("status %d, said %q, and %d bytes are not Go's %d", code, said, len(got), len(write(cut)))
	}
	for _, c := range []struct {
		in, col, out, said string
		code               int
	}{
		{"a,b\n1,2\n", "3", "", "csvcut: no column 3", 1},
		{"a,b\n1,2\n", "0", "", "csvcut: no column 0", 1},
		{"a,b\n1,2\nx\n", "b", "b\n2\n", "csvcut: record on line 3: wrong number of fields", 1},
		{"a,b\n1,\"2\n", "b", "b\n", "csvcut: parse error on line 2", 1},
		{"", "b", "", "", 0},
	} {
		if out, said, code := ask(c.in, c.col); out != c.out || !strings.Contains(said, c.said) || c.said == "" && said != "" || code != c.code {
			t.Errorf("%q cut at %s: %q, said %q, status %d; want %q, %q, %d", c.in, c.col, out, said, code, c.out, c.said, c.code)
		}
	}
	if _, said, code := ask("a\n"); code != 2 || !strings.Contains(said, "usage") {
		t.Errorf("no column asked: status %d, said %q", code, said)
	}
}
