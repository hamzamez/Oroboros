package build

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// THE CONTAINERS (lib/heap, ring, fenwick, union): what they promise is proven where they are written, so here is asked what a proof does
// not say: that the promise is the one meant (against a definition anybody can read, on operations drawn at random), that a library that
// broke it would be refused, that a program is refused for what it leaves out, and that the programs answer alike.

func TestTheContainerProgramsAnswerAlike(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds four programs on three targets")
	}
	for name, want := range map[string]string{
		"desk":     "1812 served, 169 turned away, the longest wait 318 s",
		"rankings": "123539 of 499500 pairs are in another order",
		"network":  "299 of 3000 roads, 19357 long, leave 1 piece(s)",
	} { // each want by a program of its own in Python, of the plain definitions
		src, err := os.ReadFile("../../examples/containers/" + name + ".oro")
		if err != nil {
			t.Fatal(err)
		}
		for _, target := range []string{"go", "browser", "windows"} {
			if got, err := runOnMayFail(t, string(src), target); err != nil || got != want {
				t.Errorf("%s on %s: %v, %q, want %q", name, target, err, got, want)
			}
		}
	}
}

// The scheduler, given a file it had not when it was compiled: on Go and Windows by schedule.oro, and in the browser's engine by plan
// itself, called with the bytes.
func TestTheSchedulerPlansAFile(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program on three targets")
	}
	jobs := map[string]string{
		"../../examples/containers/jobs.txt": "wake 0 to 3 milk 1 to 3 boil 3 to 10 toast 3 to 7 tea 10 to 11 eat 11 to 21 all done at 21, waited 17 in all and 7 at most",
	}
	// three of a rank and one that comes later before them all; a job of no length; one word of a line's end
	other := filepath.Join(t.TempDir(), "other.txt")
	if err := os.WriteFile(other, []byte("1\r\nc 5 2 4\r\na 5 2 1\r\n\r\nurgent 6 1 0\r\nlast 0 9 2 a c a"), 0o644); err != nil {
		t.Fatal(err)
	}
	jobs[other] = "c 5 to 9 urgent 9 to 9 a 9 to 10 last 10 to 12 all done at 12, waited 17 in all and 10 at most"
	for _, target := range []string{"go", "windows"} {
		art, _ := artifact(t.TempDir(), target)
		if err := run("../../targets", "../../examples/containers/schedule.oro", target, art, "../../lib", false, false, ""); err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		for file, want := range jobs {
			b, err := program(art, file).Output()
			if got := strings.Join(strings.Fields(string(b)), " "); err != nil || got != want {
				t.Errorf("%s on %s: %v\n%s\nwant\n%s", file, target, err, got, want)
			}
		}
	}
	// a page's: a program that has the text itself, one byte after another
	dir := t.TempDir()
	src, err := os.ReadFile("../../examples/containers/sched.oro")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "sched.oro"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	for file, want := range jobs {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		p := "use sched\nuse io\nexport fn main() () { io.print_line(sched.plan(alloc(array { " + strings.Trim(strings.Join(strings.Fields(fmt.Sprint(text)), ", "), "[]") + " }))) }\n"
		path := filepath.Join(dir, "page.oro")
		if err := os.WriteFile(path, []byte(p), 0o644); err != nil {
			t.Fatal(err)
		}
		art, mk := artifact(t.TempDir(), "browser")
		cmd, err := built(mk, func() error { return run("../../targets", path, "browser", art, "../../lib", false, false, "") })
		if err != nil {
			t.Fatal(err)
		}
		b, err := cmd.Output()
		if got := strings.Join(strings.Fields(string(b)), " "); err != nil || got != want {
			t.Errorf("%s on browser: %v\n%s\nwant\n%s", file, err, got, want)
		}
	}
}

// plainly is a program that does the same random operations to each container and to a definition of what it is, and prints for each how many answers differ.
const plainly = `use heap
use next/ring
use next/fenwick
use next/union
use io

fn next(s) { s * 48271 mod 2147483647 }

export fn main() () {
    // a heap of numbers below 50 in the order of their last digit and then of themselves, and how often each is there
    var there := array { 0 : _ ∈ 0..49 }
    q = heap.new(0..49, 0, 40, fn(x, y) { if x % 10 != y % 10 { x % 10 - y % 10 } else { x - y } })
    a = loop i = 0, s = SEED, bad = 0 invariant 0 <= i && q.ok() && 0 <= s && s < 2147483647 {
        i >= 3000 -> bad
        q.size() < 40 && s % 5 < 3 -> { x = s % 50; q.push(x); if there[x] < 100 { there[x] := there[x] + 1 } else { () }; again(i + 1, next(s), bad) }
        q.size() > 0 -> {
            x = q.pop()
            least = loop k = 0, m = 99 { k >= 50 -> m; there[k] > 0 && (m == 99 || k % 10 < m % 10) -> again(k + 1, k); else -> again(k + 1, m) }
            if there[x] > 0 { there[x] := there[x] - 1 } else { () }
            again(i + 1, next(s), if x == least { bad } else { bad + 1 })
        }
        else -> again(i + 1, next(s), bad)
    }
    // a queue of 7, and everything put into it one after another
    var all := array { 0 : _ ∈ 0..2999 }
    q = ring.new(0, 7)
    b = loop i = 0, s = SEED, put = 0, taken = 0, bad = 0 invariant 0 <= i && q.ok() && 0 <= s && s < 2147483647 && 0 <= put && 0 <= taken {
        i >= 3000 || put >= 3000 || taken >= 3000 -> bad
        q.size() < 7 && s % 2 == 0 -> { q.put(s); all[put] := s; again(i + 1, next(s), put + 1, taken, bad) }
        q.size() > 0 -> { x = q.take(); again(i + 1, next(s), put, taken + 1, if x == all[taken] { bad } else { bad + 1 }) }
        else -> again(i + 1, next(s), put, taken, bad)
    }
    // the greatest of the first k, of 100 things
    var said := array { 0 : _ ∈ 0..99 }
    f = fenwick.new(0..999, 100, record { unit : 0, op : fn(x, y) { if x > y { x } else { y } } })
    c = loop i = 0, s = SEED, bad = 0 invariant 0 <= i && f.ok() && 0 <= s && s < 2147483647 {
        i >= 400 -> bad
        else -> {
            k = s % 100
            x = next(s) % (i + 1)
            f.add(k, x)
            if x > said[k] { said[k] := x } else { () }
            n = next(next(s)) % 101
            most = loop k = 0, m = 0 { k >= n -> m; said[k] > m -> again(k + 1, said[k]); else -> again(k + 1, m) }
            again(i + 1, next(next(s)), if f.upto(n) == most { bad } else { bad + 1 })
        }
    }
    // 60 things, each with the least of its class
    var class := array { x : x ∈ 0..59 }
    u = union.new(60)
    d = loop i = 0, s = SEED, bad = 0 invariant 0 <= i && u.ok() && 0 <= s && s < 2147483647 {
        i >= 80 -> bad
        else -> {
            x = s % 60
            y = next(s) % 60
            (p, q) = if class[x] < class[y] { (class[x], class[y]) } else { (class[y], class[x]) }
            loop k = 0 { k >= 60 -> (); class[k] == q -> { class[k] := p; again(k + 1) }; else -> again(k + 1) }
            new = u.join(x, y)
            z = next(next(s)) % 60
            again(i + 1, next(next(s)), if new == (p != q) && u.find(z) == class[z] { bad } else { bad + 1 })
        }
    }
    io.print_line(decimal(a) ++ " " ++ decimal(b) ++ " " ++ decimal(c) ++ " " ++ decimal(d))
}
`

func TestTheContainersAreWhatTheyAreSaidToBe(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("builds and runs a program of random operations")
	}
	seed := planted.Seed(t)%2147483000 + 1
	if seed < 1 {
		seed += 2147483000
	}
	src := strings.ReplaceAll(plainly, "SEED", fmt.Sprint(seed))
	for _, target := range []string{"go", "browser", "windows"} {
		if got, err := runOnMayFail(t, src, target); err != nil || got != "0 0 0 0" {
			t.Errorf("seed %d on %s: %v, %q", seed, target, err, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	// the comparison can fail: each definition a little wrong
	for _, c := range []struct{ of, to string }{{"k % 10 < m % 10", "k % 10 <= m % 10"}, {"x == all[taken]", "x == all[if taken > 0 { taken - 1 } else { 0 }]"}, {"% 101", "% 50 + 51"}, {"class[k] == q ->", "k % 2 == 1 && class[k] == q ->"}} {
		if !strings.Contains(src, c.of) {
			t.Fatalf("the program has no %q", c.of)
		}
		src = strings.Replace(src, c.of, c.to, 1)
	}
	src = strings.Replace(src, "k >= n -> m; said", "k >= n - 40 -> m; said", 1)
	got, err := runOnMayFail(t, src, "go")
	if err != nil {
		t.Fatal(err)
	}
	for i, n := range strings.Fields(got) {
		if n == "0" {
			t.Errorf("with the definitions made wrong, container %d still agrees (%s): seed %d", i, got, seed)
		}
	}
}

// inLibrary is the file of a module under a library's folder, in next/ or out of it (ADR 0326).
func inLibrary(t *testing.T, lib, file string) string {
	t.Helper()
	for _, d := range []string{"next", ""} {
		at := filepath.Join(lib, d, filepath.FromSlash(file))
		if _, err := os.Stat(at); err == nil {
			return at
		}
	}
	t.Fatalf("no module %s under %s", file, lib)
	return ""
}

// refusedWith builds a program for Go, with library modules changed where changed says, and requires the refusal to say why.
func refusedWith(t *testing.T, what, src string, changed map[string]string, why string) {
	t.Helper()
	dir, lib := t.TempDir(), t.TempDir()
	for name, text := range changed { // a library's file, before the library's own
		at := filepath.Join(lib, strings.TrimPrefix(inLibrary(t, "../../lib", name+".oro"), filepath.FromSlash("../../lib")))
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(at, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	err := run("../../targets", path, "go", filepath.Join(dir, "p.exe"), lib+string(filepath.ListSeparator)+"../../lib", false, false, "")
	switch {
	case why == "" && err != nil:
		t.Errorf("%s: %v", what, err)
	case why != "" && (err == nil || !strings.Contains(err.Error(), why)):
		t.Errorf("%s: %v, want a refusal that says %q", what, err, why)
	}
}

var containerUse = map[string]string{
	"heap": `use heap
use io
export fn main() () {
    q = heap.new(0..99, 0, 9, fn(x, y) { x - y })
    loop i = 0 invariant 0 <= i && q.ok() { i < 200 && q.size() < 9 -> { q.push(i * 7 % 100); again(i + 1) }; i < 200 && q.size() > 0 -> { io.print_int(q.pop()); again(i + 3) }; else -> () }
}
`,
	"ring": `use next/ring
use io
export fn main() () {
    q = ring.new(0, 9)
    loop i = 0 invariant 0 <= i && q.ok() { i < 200 && q.size() < 9 -> { q.put(i); again(i + 1) }; i < 200 && q.size() > 0 -> { io.print_int(q.take()); again(i + 3) }; else -> () }
}
`,
	"fenwick": `use next/fenwick
use io
export fn main() () {
    q = fenwick.new(0..2^20 - 1, 9, record { unit : 0, op : fn(x, y) { (x + y) mod 2^20 } })
    loop i = 0 invariant 0 <= i && q.ok() { i < 200 -> { q.add(i % 9, i); io.print_int(q.upto(i % 10)); again(i + 1) }; else -> () }
}
`,
	"union": `use next/union
use io
export fn main() () {
    q = union.new(9)
    loop i = 0 invariant 0 <= i && q.ok() { i < 200 -> { ignore(q.join(i % 9, i * 7 % 9)); io.print_int(q.find(i % 9)); again(i + 1) }; else -> () }
}
`,
}

// A CONTAINER THAT BROKE ITS WORD IS REFUSED, where it is written and used: each fault is one somebody has shipped.
func TestABrokenContainerIsRefused(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("proves four modules and five broken ones")
	}
	for _, c := range []struct{ what, module, of, to, why string }{
		{"the greater child", "heap", "c(h[a + 1], h[a]) < 0 { a + 1 } else { a }", "c(h[a + 1], h[a]) < 0 { a } else { a + 1 }", "child"},
		{"the last lost at a pop", "heap", "    swap(S, q.items, 0, q.size - 1, q.size)\n", "", "pop"},
		{"the ring's end not gone round", "ring", "if head + k < cap {", "if head + k <= cap {", "next/ring"},
		{"the node after, one too few", "fenwick", "again(j + (j - (j & (j - 1))))", "again(j + 1)", "invariant"},
		{"what is put, put after", "fenwick", "        j > 0 -> {\n", "        j > 1 -> {\n", "walked"},
		{"the lesser end linked to the greater", "union", "link(p, v, u); true } else if", "link(p, u, v); true } else if", "link"},
	} {
		b, err := os.ReadFile(inLibrary(t, "../../lib", c.module+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Count(string(b), c.of) != 1 {
			t.Fatalf("%s: %s.oro has %q %d times", c.what, c.module, c.of, strings.Count(string(b), c.of))
		}
		refusedWith(t, c.what, containerUse[c.module], map[string]string{c.module: strings.Replace(string(b), c.of, c.to, 1)}, c.why)
	}
	for module, src := range containerUse { // the copy is what is read, and whole it is taken
		b, err := os.ReadFile(inLibrary(t, "../../lib", module+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		refusedWith(t, module+" as it is", src, map[string]string{module: string(b)}, "")
	}
}

// What a program leaves out is said to it.
func TestAContainerAsksWhatItNeeds(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("proves modules")
	}
	for _, c := range []struct{ what, module, of, to, why string }{
		{"a put into a queue that may be full", "ring", "i < 200 && q.size() < 9 ->", "i < 200 && i % 2 == 0 ->", "put(Int) requires q < len(q.items), which does not follow"}, // (q.size, which the refusal should say)
		{"a take from a queue that may be empty", "ring", "i < 200 && q.size() > 0 ->", "i < 200 ->", ""},
		{"a push into a heap that may be full", "heap", "i < 200 && q.size() < 9 ->", "i < 200 && i % 2 == 0 ->", "push(0..99) requires q < len(q.items), which does not follow"},
		{"a number the heap was not made for", "heap", "i * 7 % 100", "i * 7", "push(0..99)'s parameter x is in 0..99, which is not proven here"},
		{"an order that is none", "heap", "fn(x, y) { x - y }", "fn(x, y) { x + y }", "heap"},
		{"an op whose order matters", "fenwick", "(x + y) mod 2^20", "if x == 0 { y } else { x }", "algebra.commuting(0..2^20-1, m.op), which does not hold"},
		{"an op grouping matters to", "fenwick", "(x + y) mod 2^20", "(x * y + 1) mod 2^20", "m.op"},
		{"a unit that changes something", "fenwick", "unit : 0", "unit : 1", "m.unit"},
		{"a thing the classes do not have", "union", "i % 9, i * 7 % 9", "i % 9, i * 7 % 10", "len(p)"},
	} {
		src := containerUse[c.module]
		if strings.Count(src, c.of) != 1 {
			t.Fatalf("%s: the program has %q %d times", c.what, c.of, strings.Count(src, c.of))
		}
		if c.why == "" { // the one before it cannot leave the queue empty here
			src = strings.Replace(src, "q.size() < 9", "i % 2 == 0 && q.size() < 9", 1)
			c.why = "take(Int) requires 0 <"
		}
		refusedWith(t, c.what, strings.Replace(src, c.of, c.to, 1), nil, c.why)
	}
}

// WHAT A PROGRAM PROVES OF ONE: a table put into a heap and taken out is in order, by what push and pop promise.
func TestWhatComesOutOfAHeapIsInOrder(t *testing.T) {
	t.Parallel()
	const src = `use heap
use io
fn sorted(t ∈ Array(Nat)) (r ∈ Array(Nat)) where len(t) <= 1000
    ensure len(r) == len(t) && (∀ k ∈ 1..len(r) - 1 : r[k - 1] <= r[k])
{
    var h := array { 0 : _ ∈ 0..len(t) - 1 }
    var q := record { items : h, size : 0 }
    loop i = 0 invariant 0 <= i && i <= len(t) && q.size == i && len(q.items) == len(t) && heap.ok(q, fn(x, y) { x - y }) { i < len(t) -> { heap.push(Nat, q, t[i], fn(x, y) { x - y }); again(i + 1) }; else -> () }
    var r := array { 0 : _ ∈ 0..len(t) - 1 }
    loop i = 0
        invariant 0 <= i && i <= len(t) && q.size == len(t) - i && heap.ok(q, fn(x, y) { x - y }) && (∀ k ∈ 1..i - 1 : r[k - 1] <= r[k]) &&
            (∀ k ∈ 0..q.size - 1 : i > 0 ⇒ r[i - 1] <= q.items[k])
    { i < len(t) -> { r[i] := heap.pop(Nat, q, fn(x, y) { x - y }); again(i + 1) }; else -> r }
}
export fn main() () { r = sorted(array { 9, 2, 7, 2 }); io.print_line(decimal(r[0]) ++ decimal(r[1]) ++ decimal(r[2]) ++ decimal(r[3])) }
`
	if got, err := runOnMayFail(t, src, "go"); err != nil || got != "2279" {
		t.Errorf("%v, %q", err, got)
	}
}

// A QUEUE IS OF ANY SET, as a list is: what is proven of `put` and `take` is proven of records, and one of texts and one of records are run.
func TestAQueueIsOfAnySet(t *testing.T) {
	t.Parallel()
	const src = `use io
use int
use next/ring
use time
set P = record { a ∈ 0..999, b ∈ String }
fn order(x ∈ P, y ∈ P) (r ∈ Bool) ensure r == true { var w := record { items : array { x : _ ∈ 0..3 }, head : 3, size : 0 }; ring.put(P, w, x); ring.put(P, w, y); p = ring.take(P, w); q = ring.take(P, w); p == x && q == y }
export fn main() () {
  k = if time.unix() < 0 { 4 } else { 3 }
  w = ring.new("", 4)
  v = ring.new(record { a : 0, b : "" }, 3)
  loop i = 0 invariant w.ok() && v.ok() {
    i >= 10 -> ()
    else -> {
      if w.size() == 4 { io.print_line(w.take()) } else { () }
      if v.size() == 3 { p = v.take(); io.print_line(p.b ++ int.decimal(p.a)) } else { () }
      if w.size() < 4 { w.put("w" ++ int.decimal(i * k)) } else { () }
      if v.size() < 3 { v.put(record { a : i, b : "v" }) } else { () }
      again(i + 1)
    }
  }
  if w.size() > 1 && order(record { a : k, b : "x" }, record { a : 1, b : "y" }) { io.print_line(w.at(1)) } else { () }
}
`
	answersOn(t, src, "v0 w0 v1 w3 v2 w6 v3 w9 v4 w12 v5 w15 v6 w21", "go", "windows", "browser")
	answersOn(t, strings.Replace(src, "p == x && q == y", "p == y && q == x", 1), "!does not establish its `ensure`", "go")
}
