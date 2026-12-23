package build

import (
	"cmp"
	"fmt"
	"hash/adler32"
	"iter"
	"maps"
	oldrand "math/rand"
	"math/rand/v2"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"testing/quick"
)

// WHAT golib3-misc DECLARED AND NO PROGRAM CALLS, called once, and its answer Go's.
func TestTheMiscellanysCallsAreGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-misc/calls.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	words := []string{"pear", "fig", "apple", "kiwi", "plum", "date"}
	w := slices.Clone(words)
	p(sort.SliceIsSorted(w, func(i, j int) bool { return len(w[i]) < len(w[j]) }))
	sort.SliceStable(w, func(i, j int) bool { return len(w[i]) < len(w[j]) })
	p(strings.Join(w, " "))
	p(sort.SliceIsSorted(w, func(i, j int) bool { return len(w[i]) < len(w[j]) }))
	at := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	oldrand.New(oldrand.NewSource(3)).Shuffle(10, func(i, j int) { at[i], at[j] = at[j], at[i] })
	for _, k := range at {
		fmt.Fprint(&o, k, ":", 10*k, " ")
	}
	p()
	f := sync.OnceValues(func() (int, string) { p("made"); return 7, "seven" })
	a, b := f()
	c, d := f()
	p(a, b, c, d)
	one := func(v int, ok bool) int {
		if ok {
			return v
		}
		return -1
	}
	s := slices.Values([]int{5, 6, 7})
	next, stop := iter.Pull(s)
	p(one(next()), one(next()))
	stop()
	p(one(next()))
	for v := range s {
		fmt.Fprint(&o, v, " ")
		if v == 6 {
			break
		}
	}
	for i, v := range slices.All(words) {
		fmt.Fprint(&o, i, v, " ")
		if i == 2 {
			break
		}
	}
	p()
	more, over := iter.Pull2(slices.All(words))
	p(more())
	over()
	sameLines(t, got, o.String())
}

// examples/lines/teams.oro IS GO'S SHUFFLE AND SORT: the names of a drawing with a seed are those the same calls give in Go, cut and put in order; one without a
// seed holds every name once, and two of them are two orders.
func TestTeamsAreAShuffleCutAndSorted(t *testing.T) {
	t.Parallel()
	teams := golibEncoding(t, "../../examples/lines/teams.oro")
	var names []string
	for i := range 23 {
		names = append(names, []string{"ann", "Bob", "carl", "Dan"}[i%4]+string(rune('a'+i)))
	}
	in := strings.Join(names, "\n") + "\n"
	want := func(k int, seed uint64) string {
		b, n := slices.Clone(names), len(names)
		rand.New(rand.NewPCG(seed, 0)).Shuffle(n, func(i, j int) { b[i], b[j] = b[j], b[i] })
		var o strings.Builder
		for team := range k {
			part := b[n*team/k : n*(team+1)/k]
			sort.Slice(part, func(i, j int) bool { return strings.ToLower(part[i]) < strings.ToLower(part[j]) })
			fmt.Fprintf(&o, "team %d\n", team+1)
			for _, x := range part {
				fmt.Fprintln(&o, " ", x)
			}
		}
		return o.String()
	}
	for _, c := range []struct {
		k    int
		seed uint64
	}{{1, 1}, {3, 7}, {5, 1<<64 - 1}, {40, 2}} {
		sameLines(t, teams(in, "-k", fmt.Sprint(c.k), "-seed", fmt.Sprint(c.seed)), want(c.k, c.seed))
	}
	first, second := teams(in, "-k", "1"), teams(in, "-k", "2")
	if got := strings.Fields(first)[2:]; len(got) != len(names) || !slices.Equal(slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(names))) {
		t.Errorf("one team without a seed is not every name once: %q", got)
	}
	if two := strings.Fields(second); strings.Join(two[2:13], " ") == strings.Join(strings.Fields(want(2, 1))[2:13], " ") {
		t.Error("a drawing without a seed is seed 1's: a chance of one in a million million")
	}
	for in, says := range map[string]string{"": "no names", "ann\n": "-k is 1 to 1024"} {
		if got := teams(in, "-k", "0"); !strings.Contains(got, says) {
			t.Errorf("%q in no team: %q, and %q is what it says", in, got, says)
		}
	}
}

// examples/lines/sums.oro IS GO'S MAP, ITS KEYS IN AN ORDER: the alphabet's, or the largest sum first and the alphabet's where two are equal.
func TestSumsAreAMapsKeysInOrder(t *testing.T) {
	t.Parallel()
	sums := golibEncoding(t, "../../examples/lines/sums.oro")
	var in strings.Builder
	m := map[string]int{}
	for i := range 500 {
		k, x := string(rune('a'+i*7%26))+string(rune('A'+i%5)), i*i%31-15
		m[k] += x
		fmt.Fprintf(&in, "%s  %d\n", k, x)
	}
	list := func(ks []string) string {
		var o strings.Builder
		for _, k := range ks {
			fmt.Fprintf(&o, "%s\t%d\n", k, m[k])
		}
		return o.String()
	}
	sameLines(t, sums(in.String()), list(slices.Sorted(maps.Keys(m))))
	sameLines(t, sums(in.String(), "-most"), list(slices.SortedFunc(maps.Keys(m), func(a, b string) int { return cmp.Or(m[b]-m[a], strings.Compare(a, b)) })))
	if got := sums("rent 7\nrent\n"); !strings.Contains(got, "line 2 is not KEY AMOUNT") {
		t.Errorf("a line of one word: %q", got)
	}
}

// The calls no program makes: a map of texts beside a tar's header read back, a model of a function of the program's, and a test run by testing.Main with a matcher of the program's.
func TestAProgramsModelRecordsAndMatcher(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-misc/more.oro")("", "-test.run", "TestIt")
	v, ok := quick.Value(reflect.TypeFor[int](), oldrand.New(oldrand.NewSource(3)))
	if !ok {
		t.Fatal("Go draws no int")
	}
	sameLines(t, got, fmt.Sprintf("2 OROBOROS.a D of E is the identity none\n{65535} {0}\n%v\nasked TestIt\nPASS\n", v))
}

// examples/lines/paras.oro IS THE TEXT CUT AT ITS EMPTY LINES: over texts whose paragraphs are longer than the reads that bring them, and with newlines before, between and after.
func TestParasAreTheTextCutAtItsEmptyLines(t *testing.T) {
	t.Parallel()
	paras := golibEncoding(t, "../../examples/lines/paras.oro")
	long := strings.Repeat("a line of a long paragraph\n", 9000)
	for _, in := range []string{"", "\n", "\n\n\n", "a fig", "a fig\n", "\n\n\na fig\nb\n\n\nc\n\nd fig\n\n", "c\n\n\n\n\nfig\nfig", long + "\n\n\n" + long + "fig\n\nz", long + "fig"} {
		for _, but := range []bool{false, true} {
			var want []string
			for _, p := range regexp.MustCompile(`\n\n+`).Split(strings.Trim(in, "\n"), -1) {
				if p != "" && strings.Contains(p, "fig") != but {
					want = append(want, p+"\n")
				}
			}
			args := []string{"fig"}
			if but {
				args = []string{"-v", "fig"}
			}
			out := strings.Join(want, "\n")
			if want == nil {
				out = "exit status 1\n"
			}
			sameLines(t, paras(in, args...), out)
		}
	}
}

// examples/testing/laws.oro DRAWS WHAT GO DRAWS: the checksum written there is Go's Adler-32, and a wrong one is refuted by the text Go's own Check refutes it with.
func TestLawsAreHeldOrRefutedAsGoDoes(t *testing.T) {
	t.Parallel()
	laws := golibEncoding(t, "../../examples/testing/laws.oro")
	sameLines(t, laws("", "-seed", "5"), "the host's checksum    holds\nan action              holds\nhex read back          holds\n")
	err := quick.CheckEqual(func(s string) int {
		h := adler32.Checksum([]byte(s))
		if h>>16 < 2000 {
			return int(h)
		}
		return int(h & 0xffff)
	}, func(s string) int { return int(adler32.Checksum([]byte(s))) }, &quick.Config{MaxCount: 200, Rand: oldrand.New(oldrand.NewSource(5))})
	if err == nil {
		t.Fatal("Go refutes nothing: the mistake is none")
	}
	sameLines(t, strings.SplitAfter(laws("", "-weak", "-seed", "5"), "\n")[0], fmt.Sprintf("%-22s %v\n", "the host's checksum", err))
}
