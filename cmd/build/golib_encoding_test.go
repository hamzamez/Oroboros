package build

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"
)

// golibEncoding builds a program of testdata/golib-encoding or examples for go and answers a function running it.
func golibEncoding(t *testing.T, src string) func(in string, args ...string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "p.exe")
	if err := run("../../targets", src, "go", exe, "../../lib", false, false, ""); err != nil {
		t.Fatal(err)
	}
	return func(in string, args ...string) string {
		t.Helper()
		c := exec.Command(exe, args...)
		c.Stdin = strings.NewReader(in)
		out, err := c.CombinedOutput()
		s := strings.ReplaceAll(string(out), "\r\n", "\n")
		if err != nil {
			s += err.Error() + "\n"
		}
		return s
	}
}

func sameLines(t *testing.T, got, want string) {
	t.Helper()
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range max(len(g), len(w)) {
		a, b := "(nothing)", "(nothing)"
		if i < len(g) {
			a = g[i]
		}
		if i < len(w) {
			b = w[i]
		}
		if a != b {
			t.Errorf("line %d: %q, and Go's is %q", i+1, a, b)
		}
	}
}

// EVERY DECLARATION OF slices, cmp AND maps, CALLED, AND ITS ANSWER GO'S. The survey generates no generic function, so what checks them is this and the manifest's names
// (gauntlet/stdlib's TestEveryNameIsDeclaredOrSaidNotToBe).
func TestSlicesMapsAndCmpAreGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-encoding/slices.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	dec := func(a, b int) int { return cmp.Compare(b, a) }
	x, w := []int{3, 1, 4, 1, 5, 9, 2, 6}, []string{"pear", "fig", "apple"}
	p(slices.Contains(x, 4), slices.Contains(w, "plum"), slices.Contains([]float64{0.5, 1.5}, 1.5))
	p(slices.Index(x, 1), slices.Index(w, "apple"), slices.Index(x, 7))
	p(slices.Equal(x, x), slices.Equal(w, []string{"pear", "fig"}))
	p(slices.Compare(x, []int{3, 1, 5}), slices.Compare(w, w), slices.Compare(x, []int{3, 1}))
	p(slices.IsSorted(x), slices.IsSorted([]string{"a", "b"}), slices.IsSorted([]float64{1.5, 0.5}))
	p(slices.Min(x), slices.Max(x), slices.Min(w), slices.Max(w), slices.Max([]float64{0.5, 2.5}))
	i, f := slices.BinarySearch([]int{1, 3, 5}, 4)
	j, g := slices.BinarySearch([]string{"a", "b", "c"}, "c")
	p(i, f, j, g)
	p(slices.Clone(x))
	p(slices.Repeat([]int{1, 2}, 3))
	p(slices.ContainsFunc(x, func(v int) bool { return v > 8 }), slices.IndexFunc(x, func(v int) bool { return v > 3 }), slices.IndexFunc(x, func(v int) bool { return v > 9 }))
	p(slices.CompareFunc(x, []int{3, 0}, func(a, b int) int { return cmp.Compare(a, b) }))
	p(slices.IsSortedFunc([]int{3, 2, 1}, dec), slices.MinFunc(x, dec), slices.MaxFunc(x, dec))
	k, h := slices.BinarySearchFunc([]int{5, 3, 1}, 3, dec)
	p(k, h, slices.EqualFunc(x, x, func(a, b int) bool { return a == b }))
	p(slices.Concat(x, []int{7}, []int{8, 8}))
	for v := range slices.Values(x) {
		fmt.Fprint(&o, v, " ")
		if v == 9 {
			break
		}
	}
	for at, v := range slices.All(x) {
		fmt.Fprint(&o, at, ":", v, " ")
	}
	for at, v := range slices.Backward(x) {
		fmt.Fprint(&o, at, ":", v, " ")
	}
	for c := range slices.Chunk(x, 3) {
		fmt.Fprint(&o, c)
	}
	p()
	b := slices.Clone(x)
	slices.Sort(b)
	p(b)
	b = slices.Compact(b)
	p(b)
	slices.SortFunc(b, dec)
	p(b)
	slices.SortStableFunc(b, func(x, y int) int { return dec(x%3, y%3) })
	p(b)
	slices.Reverse(b)
	p(b)
	b = slices.CompactFunc(b, func(x, y int) bool { return x%3 == y%3 })
	p(b)
	b = slices.Insert(b, 1, 70, 80, 90, 100)
	p(b)
	b = slices.Replace(b, 0, 2, 11)
	p(b)
	b = slices.Delete(b, 1, 3)
	p(b)
	b = slices.DeleteFunc(b, func(v int) bool { return v == 11 })
	p(b)
	p(cmp.Compare(2, 1), cmp.Compare("a", "b"), cmp.Less(1.5, 2.5), cmp.Or("", "", "default"), cmp.Or("", ""))
	m := map[string]int{"one": 1, "two": 2}
	p(maps.Equal(m, map[string]int{"two": 2, "one": 1}), maps.Equal(map[int]int{1: 1}, map[int]int{1: 2}))
	c := maps.Clone(m)
	m["two"] = 3
	le := func(x, y int) bool { return x <= y }
	p(c["two"], maps.EqualFunc(c, m, le), maps.EqualFunc(m, c, le))
	n := 0
	for range maps.Keys(c) {
		n++
	}
	for v := range maps.Values(c) {
		n += v
	}
	for _, v := range maps.All(c) {
		n += 10 * v
	}
	p(n)
	p(slices.Clip(slices.AppendSeq(slices.Grow([]int{3, 1}, 100), slices.Values(x))))
	p(slices.Collect(slices.Values(x)))
	p(strings.Join(slices.Sorted(slices.Values(w)), " "), strings.Join(slices.Sorted(maps.Keys(c)), " "))
	p(slices.SortedFunc(slices.Values(x), dec))
	p(slices.SortedStableFunc(slices.Values(x), func(a, b int) int { return dec(a%3, b%3) }))
	p(slices.Sorted(maps.Values(c)))
	p(maps.Equal(c, maps.Collect(maps.All(c))), len(maps.Collect(slices.All(x))))
	sameLines(t, got, o.String())
}

// Go's Interface of its own three slices.
func TestSortsInterfaceIsGos(t *testing.T) {
	t.Parallel()
	got := golibEncoding(t, "testdata/golib-encoding/sort.oro")("")
	var o strings.Builder
	p := func(a ...any) { fmt.Fprintln(&o, a...) }
	s := sort.IntSlice{3, 1, 4, 1, 5, 9}
	p(s.Len(), sort.IsSorted(s), s.Less(1, 0))
	sort.Sort(sort.Reverse(s))
	p(s, sort.IsSorted(s), sort.IsSorted(sort.Reverse(s)))
	s.Swap(0, 5)
	p(s)
	s.Sort()
	p(s, s.Search(4), s.Search(100))
	w := sort.StringSlice{"pear", "fig", "apple"}
	sort.Stable(w)
	p(w[0], w[1], w[2], w.Len(), w.Less(0, 1), w.Search("b"))
	w.Swap(0, 2)
	p(sort.IsSorted(w))
	w.Sort()
	p(sort.IsSorted(w))
	f := sort.Float64Slice{2.5, 0.5, 1.5}
	f.Swap(0, 1)
	p(f.Len(), f.Less(0, 1), sort.IsSorted(f))
	f.Sort()
	p(f[0], f[1], f[2], f.Search(1.0))
	sameLines(t, got, o.String())
}

// examples/num/quantile.oro: the percentiles by nearest rank, how many at most a limit, and how many values are different.
func TestQuantile(t *testing.T) {
	t.Parallel()
	q := golibEncoding(t, "../../examples/num/quantile.oro")
	xs, in := []int{}, ""
	for i := range 1000 {
		v := i * i * 7919 % 1009
		xs = append(xs, v)
		in += fmt.Sprintf("%d%s", v, []string{" ", "\n", "\t "}[i%3])
	}
	slices.Sort(xs)
	most, _ := slices.BinarySearch(xs, 501)
	want := fmt.Sprintf("min %d\np50 %d\np90 %d\np99 %d\nmax %d\n%d of 1000 at most 500\n", xs[0], xs[499], xs[899], xs[989], xs[999], most)
	want += fmt.Sprintf("1000 values, %d different\n", len(slices.Compact(slices.Clone(xs))))
	sameLines(t, q(in, "500"), want)
	sameLines(t, q("7"), "min 7\np50 7\np90 7\np99 7\nmax 7\n1 values, 1 different\n")
	sameLines(t, q("-3 4", "-1"), "min -3\np50 -3\np90 4\np99 4\nmax 4\n1 of 2 at most -1\n2 values, 2 different\n")
	sameLines(t, q(" "), "quantile: no values\nexit status 2\n")
	sameLines(t, q("1 x"), "quantile: strconv.Atoi: parsing \"x\": invalid syntax\nexit status 2\n")
}

// examples/lines/samelines.oro: two files as bags of lines, and as sets with -u.
func TestSameLines(t *testing.T) {
	t.Parallel()
	s := golibEncoding(t, "../../examples/lines/samelines.oro")
	dir := t.TempDir()
	file := func(name, text string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	a, b, c, d := file("a", "x\ny\ny\nz\n"), file("b", "y\nz\r\ny\nx"), file("c", "w\nz\ny\nx\n"), file("d", "z\ny\nx\n")
	sameLines(t, s("", a, b), "")
	sameLines(t, s("", a, c), "-2+1 y\n-0+1 w\nexit status 1\n")
	sameLines(t, s("", a, d), "-2+1 y\nexit status 1\n")
	sameLines(t, s("", "-u", a, d), "")
	sameLines(t, s("", "-u", a, c), "-0+1 w\nexit status 1\n")
	sameLines(t, s("", a), "usage: samelines [-u] A B\nexit status 2\n")
}
