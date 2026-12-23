package build

import (
	"bytes"
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// randomLines is n lines over a few words, some with more after the word, some empty, so that every count and every window is met.
func randomLines(r *rand.Rand, n, words int) []string {
	out := make([]string, n)
	for i := range out {
		switch w := r.IntN(words + 1); {
		case w == words:
		case r.IntN(3) == 0:
			out[i] = fmt.Sprintf("w%d and more %d", w, r.IntN(3))
		default:
			out[i] = fmt.Sprintf("w%d", w)
		}
	}
	return out
}

// output is what a built program prints of an input, and its status 0.
func output(t *testing.T, exe, in string, args ...string) string {
	t.Helper()
	cmd := program(exe, args...)
	var errs bytes.Buffer
	cmd.Stdin, cmd.Stderr = strings.NewReader(in), &errs
	out, err := cmd.Output()
	if err != nil || errs.Len() > 0 {
		t.Fatalf("%q: %v, %s", args, err, errs.String())
	}
	return string(out)
}

// examples/lines/distinct.oro KEEPS THE INPUT'S ORDER (targets/go/sync.oro; golib-net-2026-12-22): each line at its first time, and with -d
// at its second, against a Go map of counts.
func TestDistinctIsTheFirstOfEachLine(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "distinct.exe")
	if err := run("../../targets", "../../examples/lines/distinct.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	lines := randomLines(rand.New(rand.NewPCG(1, 2)), 400, 40)
	for at, args := range [][]string{{}, {"-d"}} {
		want, seen := "", map[string]int{}
		for _, l := range lines {
			if seen[l]++; seen[l] == at+1 {
				want += l + "\n"
			}
		}
		if got := output(t, exe, strings.Join(lines, "\n")+"\n", args...); got != want || want == "" {
			t.Errorf("%q: %q, want %q", args, got, want)
		}
	}
	if got := output(t, exe, ""); got != "" {
		t.Errorf("no lines: %q", got)
	}
	if err := program(exe, "-x").Run(); err == nil {
		t.Error("-x is taken")
	}
}

// examples/lines/burst.oro SAYS A KEY WHEN IT COMES UP TO N OF THE LAST W (targets/go/unique.oro; golib-net-2026-12-22): against the counts of
// each window and of the one before it, written out in Go.
func TestBurstIsAKeysCountComingUpToN(t *testing.T) {
	t.Parallel()
	exe := filepath.Join(t.TempDir(), "burst.exe")
	if err := run("../../targets", "../../examples/lines/burst.oro", "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("build: %v", err)
	}
	lines := randomLines(rand.New(rand.NewPCG(3, 4)), 300, 7)
	within := func(end, w int, key string) (n int) { // of lines end-w … end-1
		for _, l := range lines[max(end-w, 0):end] {
			if k, _, _ := strings.Cut(l, " "); k == key {
				n++
			}
		}
		return n
	}
	said := 0
	for _, nw := range [][2]int{{1, 1}, {1, 5}, {2, 2}, {2, 6}, {3, 9}, {5, 300}, {5, 65536}} {
		n, w, want := nw[0], nw[1], ""
		for k, l := range lines {
			if key, _, _ := strings.Cut(l, " "); key != "" && within(k+1, w, key) == n && within(k, w, key) < n {
				want += fmt.Sprintln(k+1, key)
				said++
			}
		}
		if got := output(t, exe, strings.Join(lines, "\n")+"\n", strconv.Itoa(n), strconv.Itoa(w)); got != want {
			t.Errorf("%d of %d: %q, want %q", n, w, got, want)
		}
	}
	if said < 50 {
		t.Errorf("%d keys said: the input asks too little", said)
	}
	for _, args := range [][]string{{}, {"0", "3"}, {"4", "3"}, {"1", "65537"}, {"x", "3"}} {
		if err := program(exe, args...).Run(); err == nil {
			t.Errorf("%q is taken", args)
		}
	}
}
