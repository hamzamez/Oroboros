package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// RELATIONS, RULES, WALKS AND WAYS: lib/next's relation, rules, reach and ways, each held on random values to a plain definition written here, by a program that draws the same values from the same generator and says what it
// found. What the libraries prove (`ensure`) is not asked again but where it costs nothing; what they only say is asked here: a join's rows, all that follows from rules, the best over all ways. A fault is one line of the library
// changed in a copy of it, and must be seen.

// draws is the programs' generator: Lehmer's, and `to` one number below n.
type draws struct{ s int64 }

func (d *draws) to(n int64) int64 { d.s = d.s * 48271 % 2147483647; return d.s / 64 % n }

const drawing = `
fn next(s ∈ 1..2147483646) (r ∈ 1..2147483646) { a = s * 48271 % 2147483647; if a < 1 { 1 } else { a } }
fn row_of(r) { io.print_line(loop i = 0, s = "" invariant 0 <= i { i >= len(r) -> s; else -> again(i + 1, s ++ " " ++ decimal(r[i])) }) }
`

func relateSeed(t *testing.T) int64 { return 1 + int64(uint64(planted.Seed(t))%2147483645) }

// relateRun builds src against the library in lib and runs it on target.
func relateRun(t *testing.T, lib, src, target string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	art, mk := artifact(dir, target)
	cmd, err := built(mk, func() error { return run("../../targets", path, target, art, lib, false, false, "") })
	if err != nil {
		return "refused: " + err.Error()
	}
	b, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Sprintf("%s: %v\n%s", target, err, b)
	}
	return strings.ReplaceAll(string(b), "\r\n", "\n")
}

// relateHolds asks want of src on each target, and that each fault of file is seen.
func relateHolds(t *testing.T, src, want, file string, faults ...[2]string) {
	t.Helper()
	targets := []string{"go", "windows"}
	if _, err := exec.LookPath("node"); err == nil {
		targets = append(targets, "browser")
	}
	for _, target := range targets {
		if got := relateRun(t, "../../lib", src, target); got != want {
			t.Errorf("%s: %s", target, firstDifference(got, want))
		}
	}
	if !planted.DueAt(t, 1) { // the file that calls this, not this one
		return
	}
	for _, f := range faults {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS("../../lib")); err != nil {
			t.Fatal(err)
		}
		path := inLibrary(t, dir, file)
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(b), f[0]); n != 1 {
			t.Fatalf("%s has %q %d times, and the fault changes it once", file, f[0], n)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(b), f[0], f[1], 1)), 0o644); err != nil {
			t.Fatal(err)
		}
		got := relateRun(t, dir, src, "go")
		if got == want {
			t.Errorf("with %q for %q nothing is seen", f[1], f[0])
		}
		t.Logf("%q for %q: %s", f[1], f[0], firstDifference(got, want))
	}
}

func firstDifference(got, want string) string {
	if strings.HasPrefix(got, "refused: ") {
		return got[:min(len(got), 300)]
	}
	g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
	for i := range max(len(g), len(w)) {
		a, b := "nothing", "nothing"
		if i < len(g) {
			a = g[i]
		}
		if i < len(w) {
			b = w[i]
		}
		if a != b {
			return fmt.Sprintf("line %d is %q, and it is to be %q", i+1, a, b)
		}
	}
	return "no difference"
}

func written(xs []int64) string {
	var b strings.Builder
	for _, x := range xs {
		fmt.Fprintf(&b, " %d", x)
	}
	return b.String() + "\n"
}

func ascending(m map[int64]bool) []int64 {
	xs := []int64{}
	for x := range m {
		xs = append(xs, x)
	}
	slices.Sort(xs)
	return xs
}

const relationProgram = `use relation as rel
use io
` + drawing + `
fn some(s0, n) {
    var t := array { 0 : _ ∈ 0..n - 1 }
    s = loop i = 0, s = s0 invariant 0 <= i { i >= n -> s; else -> { a = next(s); b = next(a); t[i] := rel.row(a / 64 % 6, b / 64 % 6); again(i + 1, b) } }
    (s, rel.of(alloc(t)))
}
export fn main() {
    loop k = 0, s0 = SEED {
        k >= 40 -> io.print_line("done")
        else -> {
            (s1, a) = some(s0, k % 13)
            (s2, b) = some(s1, (k * 7) % 20)
WHAT            again(k + 1, s2)
        }
    }
}
`

// relationCase is the values of one round, and what each line of it says.
func relationCases(d *draws, lines func(a, b map[int64]bool, say func(keep func(x int64) bool))) string {
	some := func(n int) map[int64]bool {
		m := map[int64]bool{}
		for range n {
			a := d.to(6)
			m[a*pair+d.to(6)] = true
		}
		return m
	}
	var want strings.Builder
	for k := range 40 {
		a := some(k % 13)
		b := some(k * 7 % 20)
		lines(a, b, func(keep func(x int64) bool) {
			m := map[int64]bool{}
			for x := range int64(6) {
				for y := range int64(6) {
					if keep(x*pair + y) {
						m[x*pair+y] = true
					}
				}
			}
			want.WriteString(written(ascending(m)))
		})
	}
	return want.String() + "done\n"
}

const pair = 1 << 23

func TestRelationsAsSets(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	want := relationCases(&draws{seed}, func(a, b map[int64]bool, say func(func(int64) bool)) {
		say(func(x int64) bool { return a[x] })
		say(func(x int64) bool { return a[x] || b[x] })
		say(func(x int64) bool { return a[x] && !b[x] })
		say(func(x int64) bool { return a[x] && b[x] })
	})
	src := strings.NewReplacer("SEED", fmt.Sprint(seed), "WHAT", `            ignore(row_of(a))
            ignore(row_of(rel.union(a, b)))
            ignore(row_of(rel.minus(a, b)))
            ignore(row_of(rel.common(a, b)))
`).Replace(relationProgram)
	// each of these is refused where it is compiled, by what the functions promise
	relateHolds(t, src, want, "relation.oro", [2]string{"fn(a, b) { a && !b }", "fn(a, b) { a && b }"})
}

func TestRelationsTurnedAndJoined(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	want := relationCases(&draws{seed}, func(a, b map[int64]bool, say func(func(int64) bool)) {
		say(func(x int64) bool { return b[x%pair*pair+x/pair] })
		say(func(x int64) bool { return b[x] && x%3 == 1 })
		tied := func(x, y, z int64) bool { return a[x*pair+y] && b[y*pair+z] }
		some := func(p func(y int64) bool) bool {
			for y := range int64(6) {
				if p(y) {
					return true
				}
			}
			return false
		}
		say(func(x int64) bool { return some(func(y int64) bool { return tied(x/pair, y, x%pair) }) })
		say(func(x int64) bool { return some(func(z int64) bool { return tied(x%pair, x/pair, z) }) })
	})
	src := strings.NewReplacer("SEED", fmt.Sprint(seed), "WHAT", `            ignore(row_of(rel.turned(b)))
            ignore(row_of(rel.select(b, fn(x) { x % 3 == 1 })))
            ignore(case rel.compose(a, b) { 'some(t) -> row_of(t); 'none -> io.print_line("many") })
            ignore(case rel.join(a, b, fn(x, y, z) { rel.row(y, x) }) { 'some(t) -> row_of(t); 'none -> io.print_line("many") })
`).Replace(relationProgram)
	relateHolds(t, src, want, "relation.oro",
		[2]string{"{ join(r, s, fn(a, b, c) { row(a, c) }) }", "{ join(r, s, fn(a, b, c) { row(a, b) }) }"},
		[2]string{"second(s[from[i] + k])", "second(s[from[i]])"},
		[2]string{"row(second(r[i]), first(r[i]))", "row(first(r[i]), second(r[i]))"})
}

// ruleTexts are sets of rules whose relations the program fills: e and f of two names, u of one.
var ruleTexts = []string{`
    path(x, y) if e(x, y)
    path(x, z) if path(x, y), path(y, z)
    ring(x) if path(x, x)
    apart(x, y) if u(x), path(x, y), f(y, x)
`, `
    same(x, y) if f(z, x), f(z, y)
    three(x, y) if e(x, y), e(y, z), e(z, x)
    far(x, z) if u(x), e(x, y), f(y, z)
    loops(x) if e(x, x), u(x)
    back(y, x) if same(x, y), u(y)
`}

const ruleProgram = `use sort
use next/rules (rules)
use io
` + drawing + `
fn given(s0, e, f, u) {
    var t := array { 0 : _ ∈ 0..19 }
    s = loop i = 0, s = s0 invariant 0 <= i { i >= 20 -> s; else -> { a = next(s); b = next(a)
        t[i] := if i < 8 { rules.fact(e, a / 64 % 5, b / 64 % 5) } else if i < 17 { rules.fact(f, a / 64 % 5, b / 64 % 5) } else { rules.fact(u, a / 64 % 5, a / 64 % 5) }
        again(i + 1, b) } }
    (s, alloc(t))
}
export fn main() {
    r = rules {RULES}
    loop k = 0, s0 = SEED invariant 0 <= k {
        k >= 60 -> io.print_line("done")
        else -> {
            (s, g) = given(s0, rules.called(r, "e"), rules.called(r, "f"), rules.called(r, "u"))
            case rules.follow(r, g, 40) {
                'some(all) -> ignore(row_of(sort.by(all, fn(x, y) { x - y })))
                'none -> io.print_line("full")
            }
            again(k + 1, s)
        }
    }
}
`

var ruleAtom = regexp.MustCompile(`(\w+)\((\w+)(?:, (\w+))?\)`)

// everythingThatFollows is the least set the rules are true of, by the definition: every name in every place, until a round makes nothing.
func everythingThatFollows(text string, facts map[[3]string]bool) {
	names := []string{"0", "1", "2", "3", "4"}
	for again := true; again; {
		again = false
		for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
			atoms := ruleAtom.FindAllStringSubmatch(line, -1)
			vars := []string{}
			for i := range atoms {
				if atoms[i][3] == "" {
					atoms[i][3] = atoms[i][2]
				}
				for _, v := range atoms[i][2:] {
					if !slices.Contains(vars, v) {
						vars = append(vars, v)
					}
				}
			}
			is := map[string]string{}
			var each func(i int)
			each = func(i int) {
				if i < len(vars) {
					for _, n := range names {
						is[vars[i]] = n
						each(i + 1)
					}
					return
				}
				for _, a := range atoms[1:] {
					if !facts[[3]string{a[1], is[a[2]], is[a[3]]}] {
						return
					}
				}
				if h := ([3]string{atoms[0][1], is[atoms[0][2]], is[atoms[0][3]]}); !facts[h] {
					facts[h], again = true, true
				}
			}
			each(0)
		}
	}
}

// rulesHold asks one set of rules of random facts; an answer longer than the room is to be no answer.
func rulesHold(t *testing.T, text string, faults ...[2]string) {
	t.Helper()
	seed := relateSeed(t)
	d := &draws{seed}
	var want strings.Builder
	for range 60 {
		{
			facts := map[[3]string]bool{}
			for i := range 20 {
				a, b := fmt.Sprint(d.to(5)), fmt.Sprint(d.to(5))
				switch {
				case i < 8:
					facts[[3]string{"e", a, b}] = true
				case i < 17:
					facts[[3]string{"f", a, b}] = true
				default:
					facts[[3]string{"u", a, a}] = true
				}
			}
			everythingThatFollows(text, facts)
			number := map[string]int64{} // a relation's, by where its name is first
			for _, a := range ruleAtom.FindAllStringSubmatch(text, -1) {
				if _, ok := number[a[1]]; !ok {
					number[a[1]] = int64(len(number))
				}
			}
			rows := map[int64]bool{}
			for f := range facts {
				if p, ok := number[f[0]]; ok {
					rows[(p<<23+int64(f[1][0]-'0'))<<23+int64(f[2][0]-'0')] = true
				}
			}
			if len(rows) > 40 {
				want.WriteString("full\n")
			} else {
				want.WriteString(written(ascending(rows)))
			}
		}
	}
	want.WriteString("done\n")
	src := strings.NewReplacer("SEED", fmt.Sprint(seed), "RULES", text).Replace(ruleProgram)
	relateHolds(t, src, want.String(), "rules.oro", faults...)
}

func TestRulesSayAllThatFollows(t *testing.T) {
	t.Parallel()
	rulesHold(t, ruleTexts[0],
		[2]string{"newest[S * b + 2 * p + 1] := 2 * c + 2", "newest[S * b + 2 * p + 1] := 2 * c + 1"},
		[2]string{"r.one[l] == 1 && a != b -> again(l + 1)", ""})
}

func TestRulesSayNoMoreThanFollows(t *testing.T) {
	t.Parallel()
	rulesHold(t, ruleTexts[1],
		[2]string{"of(r.cb[j])) -> again(j + 1); else -> false", "of(r.cb[j])) -> again(j + 1); else -> true"},
		[2]string{"(if r.k2[l] == 0 { a } else { x })", "x"})
}

func TestARuleThatIsNoneIsRefusedWhereItIsWrong(t *testing.T) {
	t.Parallel()
	for _, c := range [][2]string{
		{"a(x, y) if b(x)", "nothing after `if` says what"},
		{"a(x) if b(x), c(y)", "nothing the rule asks ties"},
		{"a(x) if b(x) a(x, y) if b(x), b(y)", "another number of names"},
		{"a(x) if b(x, y), b(y, z), b(z, w)", "three names at most"},
		{"a(x)", "expected `if`"},
		{"a(x) when b(x)", "`when b(x)`: expected `if`"},
		{"a(x, y, z) if b(x)", "of one name or of two"},
		{"", "expected a rule"},
		{"a(7) if b(x)", "`7) if b(x)`: expected a name"},
	} {
		got := relateRun(t, "../../lib", "use next/rules (rules)\nuse io\nexport fn main() {\n    r = rules { "+c[0]+" }\n    io.print_int(rules.called(r, \"a\"))\n}\n", "go")
		if !strings.HasPrefix(got, "refused: ") || !strings.Contains(got, c[1]) {
			t.Errorf("%q: %s, and it is to be refused saying %q", c[0], got, c[1])
		}
		t.Log(got)
	}
}

// THE WAYS: the best over all ways, against the best over all walks of at most n edges, made one edge at a time by the definition.

const waysProgram = `use ways
use io
` + drawing + `
fn roads(s0, m) {
    var tail := array { 0 : _ ∈ 0..m - 1 }
    var head := array { 0 : _ ∈ 0..m - 1 }
    var cost := array { 0 : _ ∈ 0..m - 1 }
    s = loop i = 0, s = s0 invariant 0 <= i && len(tail) == m && len(head) == m && len(cost) == m && (∀ e ∈ 0..m - 1 : tail[e] < 7 && head[e] < 7) {
        i >= m -> s
        else -> { a = next(s); b = next(a); c = next(b); tail[i] := a / 64 % 7; head[i] := b / 64 % 7; cost[i] := c / 64 % 50; again(i + 1, c) } }
    (s, alloc(tail), alloc(head), alloc(cost))
}
// a road from each place to the ones after it that it has one to, in order
fn ahead(s0) {
    var tail := array { 0 : _ ∈ 0..20 }
    var head := array { 0 : _ ∈ 0..20 }
    var cost := array { 0 : _ ∈ 0..20 }
    (s, m) = loop i = 0, j = 1, s = s0, m = 0
        invariant 0 <= i && i < j && j <= 7 && 0 <= m && len(tail) == 21 && len(head) == 21 && len(cost) == 21 &&
            (∀ e ∈ 0..m - 1 : e < 21 ⇒ tail[e] < head[e] && head[e] < 7 && tail[e] <= i) && (∀ e ∈ 0..m - 1 : ∀ f ∈ 0..m - 1 : e <= f && f < 21 ⇒ tail[e] <= tail[f])
    {
        i >= 6 || m >= 21 -> (s, m)
        j >= 7 -> again(i + 1, i + 2, s, m)
        else -> { a = next(s); if a / 64 % 3 == 0 { again(i, j + 1, a, m) } else { b = next(a); tail[m] := i; head[m] := j; cost[m] := b / 64 % 50; again(i, j + 1, b, m + 1) } }
    }
    (s, alloc(tail[0:m]), alloc(head[0:m]), alloc(cost[0:m]))
}
export fn main() {
    loop k = 0, s0 = SEED invariant 0 <= k {
        k >= 60 -> io.print_line("done")
        else -> {
            (s1, tail, head, cost) = roads(s0, k % 24)
            ignore(row_of(ways.close(ways.of(7, tail, head, cost, ways.shortest), 7, ways.shortest)))
            ignore(row_of(ways.close(ways.of(7, tail, head, cost, ways.widest), 7, ways.widest)))
            (s2, up, on, days) = ahead(s1)
            ignore(row_of(ways.onward(array { 10 * i : i ∈ 0..6 }, up, on, days, ways.longest)))
            ignore(row_of(ways.onward(array { if i == 0 { 1 } else { 0 } : i ∈ 0..6 }, up, on, days, ways.counted)))
            again(k + 1, s2)
        }
    }
}
`

func TestTheBestOfAllWays(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	d := &draws{seed}
	type road struct{ tail, head, cost int64 }
	const far = 1<<31 - 1
	var want strings.Builder
	best := func(roads []road, none, here int64, either, then func(a, b int64) int64) {
		at := [7][7]int64{} // the best walk of k roads or fewer
		for i := range at {
			for j := range at[i] {
				at[i][j] = none
			}
			at[i][i] = here
		}
		for range 7 {
			next := at
			for i := range at {
				for _, r := range roads {
					next[i][r.head] = either(next[i][r.head], then(at[i][r.tail], r.cost))
				}
			}
			at = next
		}
		for i := range at {
			for j := range at[i] {
				fmt.Fprintf(&want, " %d", at[i][j])
			}
		}
		want.WriteString("\n")
	}
	add := func(a, b int64) int64 { return min(a+b, far) }
	least := func(a, b int64) int64 { return min(a, b) }
	most := func(a, b int64) int64 { return max(a, b) }
	for k := range 60 {
		roads := []road{}
		for range k % 24 {
			a, b := d.to(7), d.to(7)
			roads = append(roads, road{a, b, d.to(50)})
		}
		best(roads, far, 0, least, add)
		best(roads, 0, far, most, least)
		out := map[int64][]road{}
		for i := range int64(6) {
			for j := i + 1; j < 7; j++ {
				if d.to(3) > 0 {
					out[j] = append(out[j], road{i, j, d.to(50)})
				}
			}
		}
		var latest, many func(v int64) int64 // by what comes before, one place after another
		latest = func(v int64) int64 {
			m := 10 * v
			for _, r := range out[v] {
				m = max(m, latest(r.tail)+r.cost)
			}
			return m
		}
		many = func(v int64) int64 {
			if v == 0 {
				return 1
			}
			n := int64(0)
			for _, r := range out[v] {
				n += many(r.tail)
			}
			return n
		}
		for _, f := range []func(int64) int64{latest, many} {
			for v := range int64(7) {
				fmt.Fprintf(&want, " %d", f(v))
			}
			want.WriteString("\n")
		}
	}
	want.WriteString("done\n")
	relateHolds(t, strings.Replace(waysProgram, "SEED", fmt.Sprint(seed), 1), want.String(), "ways.oro",
		[2]string{"loop k = 0 invariant", "loop k = 1 invariant"},
		[2]string{"if c <= x + y { c }", "if c < x + y - 1 { c }"}, // a step that is not plus of times: algebra.one_step
		[2]string{"if p % (n + 1) == 0 { w.times.unit }", "if p % (n + 1) == 1 { w.times.unit }"},
		[2]string{"w.plus.op(v[head[e]], w.along(v[tail[e]], cost[e]))", "w.plus.op(start[head[e]], w.along(v[tail[e]], cost[e]))"})
}

func TestAChoiceOfWaysThatHasNoBestIsRefused(t *testing.T) {
	t.Parallel()
	// the most over roads that multiply: round and round is more, so being here already is not the best of all; no way at all is 0, and stays it whatever follows
	got := relateRun(t, "../../lib", "use algebra\nuse ways\nuse io\nexport fn main() { d = ways.close(array { 0 : i ∈ 0..3 }, 2, algebra.semiring(algebra.greatest(0), "+
		"algebra.monoid(1, fn(a, b) { if a == 0 || b == 0 { 0 } else { if a == 1 { b } else { if b == 1 { a } else { ways.FAR } } } }))); io.print_int(len(d)) }\n", "go")
	if !strings.HasPrefix(got, "refused: ") || !strings.Contains(got, "ways.none_better(") {
		t.Errorf("the longest of ways that go round is taken: %s", got)
	}
}

const reachProgram = `use reach
use io
` + drawing + `
fn graph(s0) {
    var tail := array { 0 : _ ∈ 0..99 }
    var head := array { 0 : _ ∈ 0..99 }
    (s, m) = loop i = 0, j = 0, s = s0, m = 0
        invariant 0 <= i && i <= 10 && 0 <= j && j <= 10 && 0 <= m && len(tail) == 100 && len(head) == 100 &&
            (∀ e ∈ 0..m - 1 : e < 100 ⇒ tail[e] < 10 && head[e] < 10 && tail[e] <= i) && (∀ e ∈ 0..m - 1 : ∀ f ∈ 0..m - 1 : e <= f && f < 100 ⇒ tail[e] <= tail[f])
    {
        i >= 10 || m >= 100 -> (s, m)
        j >= 10 -> again(i + 1, 0, s, m)
        else -> { a = next(s); if a / 64 % 8 == 0 { tail[m] := i; head[m] := j; again(i, j + 1, a, m + 1) } else { again(i, j + 1, a, m) } }
    }
    (s, alloc(tail[0:m]), alloc(head[0:m]))
}
fn line(tail ∈ Array(0..2^26-1), head ∈ Array(0..2^26-1), s ∈ 0..9)
    where len(tail) <= 2^26 && len(head) == len(tail) && (∀ i ∈ 0..len(tail) - 1 : ∀ j ∈ 0..len(tail) - 1 : i <= j ⇒ tail[i] <= tail[j]) && (∀ e ∈ 0..len(tail) - 1 : tail[e] < 10 && head[e] < 10)
{
    (count, order, place, via, back) = reach.traced(tail, head, 10, s)
    io.print_line(loop v = 0, l = "" invariant 0 <= v {
        v >= 10 -> l
        place[v] >= count -> again(v + 1, l ++ " -")
        else -> again(v + 1, l ++ " " ++ decimal(len(reach.way(tail, head, order, via, back, place[v]))))
    })
}
export fn main() {
    loop k = 0, s0 = SEED invariant 0 <= k {
        k >= 80 -> io.print_line("done")
        else -> {
            (s, tail, head) = graph(s0)
            line(tail, head, k % 10)
            line(tail, head, (k + 3) % 10)
            again(k + 1, s)
        }
    }
}
`

// the places one walk comes to, each by the fewest steps: `traced` proves that the way is a way, and here it is asked that none is shorter
func TestAWalkComesToAPlaceByTheFewestSteps(t *testing.T) {
	t.Parallel()
	seed := relateSeed(t)
	d := &draws{seed}
	var want strings.Builder
	for k := range 80 {
		tied := map[[2]int]bool{}
		for i := range 10 {
			for j := range 10 {
				if d.to(8) == 0 {
					tied[[2]int{i, j}] = true
				}
			}
		}
		for _, start := range []int{k % 10, (k + 3) % 10} {
			at := [10]int{} // 1 + the steps to each, by rounds
			at[start] = 1
			for n := 1; n < 10; n++ {
				for e := range tied {
					if at[e[0]] == n && at[e[1]] == 0 {
						at[e[1]] = n + 1
					}
				}
			}
			for _, n := range at {
				if n == 0 {
					want.WriteString(" -")
				} else {
					fmt.Fprintf(&want, " %d", n-1)
				}
			}
			want.WriteString("\n")
		}
	}
	want.WriteString("done\n")
	relateHolds(t, strings.Replace(reachProgram, "SEED", fmt.Sprint(seed), 1), want.String(), "reach.oro",
		[2]string{"back[t] := h", "back[t] := 0"})
}
