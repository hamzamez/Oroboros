package build

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"text/tabwriter"
	"time"

	"github.com/hamzamez/oroboros/planted"
)

// byhour (examples/lines/byhour.oro) IS A FOLD INTO A COMMUTATIVE MONOID: random logs of a fresh seed, in three zones, with lines of no time and a last one of no end, against the same made here; and the laws that make it one: the files in any order, and their lines in any order, give one answer.
func TestByhourIsAFoldOfItsLines(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	exe := filepath.Join(dir, "byhour.exe")
	if err := run("../../targets", "../../examples/lines/byhour.oro", "go", exe, "../../lib", false, false, ""); err != nil {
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
	zones := []*time.Location{time.UTC, time.FixedZone("a", 3600), time.FixedZone("b", -5*3600-1800)}
	log := func() (lines []string) {
		at := time.Unix(r.Int63n(2e9)-1e8, 0)
		for i := r.Intn(60); i > 0; i-- {
			at = at.Add(time.Duration(r.Intn(4000)) * time.Second)
			switch r.Intn(8) {
			case 0:
				lines = append(lines, []string{"", " ", "no time", "2026-13-01T00:00:00Z x", "2026-12-20T07:12:32Z"}[r.Intn(5)])
			default:
				lines = append(lines, at.In(zones[r.Intn(3)]).Format(time.RFC3339)+" "+strings.Repeat("é", r.Intn(20)))
			}
		}
		return
	}
	want := func(lines []string) string {
		n, size, none, all, bytesOf := map[int64]int{}, map[int64]int{}, 0, 0, 0
		for _, l := range lines {
			s, _, ok := strings.Cut(l, " ")
			at, err := time.Parse(time.RFC3339, s)
			if !ok || err != nil {
				none++
				continue
			}
			h := at.Truncate(time.Hour).Unix()
			n[h]++
			size[h] += len(l)
			all++
			bytesOf += len(l)
		}
		var hs []int64
		for h := range n {
			hs = append(hs, h)
		}
		sort.Slice(hs, func(i, j int) bool { return hs[i] < hs[j] })
		var b bytes.Buffer
		w := tabwriter.NewWriter(&b, 0, 8, 2, ' ', tabwriter.AlignRight)
		fmt.Fprintln(w, "hour\tlines\tbytes\t")
		for _, h := range hs {
			fmt.Fprintf(w, "%s\t%d\t%d\t\n", time.Unix(h, 0).UTC().Format("2006-01-02 15:04"), n[h], size[h])
		}
		fmt.Fprintf(w, "in all\t%d\t%d\t\n", all, bytesOf)
		if none > 0 {
			fmt.Fprintf(w, "no time\t%d\t\t\n", none)
		}
		w.Flush()
		return b.String()
	}
	write := func(name string, lines []string, end string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(strings.Join(lines, "\n")+end), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for k := 0; k < 15; k++ {
		a, b := log(), log()
		if len(a) == 0 || len(b) == 0 || a[len(a)-1] == "" || b[len(b)-1] == "" { // the last line of no end is one only where it is not empty
			continue
		}
		write("a", a, "\n")
		write("b", b, "")
		both := append(append([]string{}, a...), b...)
		w := want(both)
		for _, files := range [][]string{{"a", "b"}, {"b", "a"}} {
			if got, said, code := ask(files...); got != w || said != "" || code != 0 {
				t.Fatalf("seed %d, %v: %d %s\n%s\nwant\n%s", seed, files, code, said, got, w)
			}
		}
		r.Shuffle(len(both), func(i, j int) { both[i], both[j] = both[j], both[i] })
		write("c", both, "\n")
		if got, _, _ := ask("c"); got != w {
			t.Fatalf("seed %d, the lines in another order:\n%s\nwant\n%s", seed, got, w)
		}
	}
	write("d", []string{"2026-12-20T07:12:32Z x"}, "\n")
	if got, said, code := ask("none", "d"); code != 1 || !strings.HasPrefix(said, "byhour: a file:") || got != want([]string{"2026-12-20T07:12:32Z x"}) {
		t.Errorf("one file missing: %d %q\n%s", code, said, got)
	}
	if got, said, code := ask(); got != "" || said == "" || code != 2 {
		t.Errorf("no file: %q %q %d", got, said, code)
	}
}
