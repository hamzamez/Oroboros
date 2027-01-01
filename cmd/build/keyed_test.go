package build

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A HEAP WHOSE KEYS CHANGE (lib/next/keyed), AND ONE MADE OF A WHOLE TABLE (lib/heap's arrange and of). What they promise is proven where they are written. Asked here is that the
// promise is the one meant, against plain definitions; that a library that broke it is refused; and that a program is refused for what it leaves out.

// keyedDrawn does random things to forty keys and prints each answer: whether an offer was taken, the key of what is popped, how many there are, and whether one is there.
const keyedDrawn = `use next/keyed
use io
fn next(s) { s * 48271 mod 2147483647 }
export fn main() () {
    q = keyed.new(40, 20000)
    loop i = 0, s = SEED invariant 0 <= i && q.ok() && 0 <= s && s < 2147483647 {
        i >= 600 -> ()
        s % 8 < 2 -> { x = s / 64 % 40; q.set(x, next(s) / 64 % 1000 * 40 + x); io.print_int(q.size()); again(i + 1, next(next(s))) }
        s % 8 < 5 -> { x = s / 64 % 40; io.print_int(if q.offer(x, next(s) / 64 % 1000 * 40 + x) { 1 } else { 0 }); again(i + 1, next(next(s))) }
        q.size() > 0 -> { io.print_int(q.key(q.pop())); again(i + 1, next(next(s))) }
        else -> { io.print_int(if q.has(s / 64 % 40) { 1 } else { 0 }); again(i + 1, next(next(s))) }
    }
}
`

// heapDrawn is sixty numbers in a heap at once, one more, and all out again, the greatest first.
const heapDrawn = `use heap
use io
use time
export fn main() () {
    s = if time.unix() < 0 { 1 } else { SEED }
    t = array { (k + 1) * s / 7 % 100 : k ∈ 0..59 }
    q = heap.of(0..99, t, 0, 61, fn(x, y) { y - x })
    q.push(34)
    loop i = 0 invariant 0 <= i && q.ok() { q.size() > 0 -> { io.print_int(q.pop()); again(i + 1) }; else -> () }
}
`

func TestAKeyThatChangesIsFollowed(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("builds and runs a program of random operations on three targets")
	}
	seed := 1 + int64(planted.Seed(t)%2_000_000_000)
	next := func(s int64) int64 { return s * 48271 % (1<<31 - 1) }
	var want, sorted strings.Builder
	keys, there := [40]int64{}, map[int64]bool{}
	for x := range keys {
		keys[x] = 20000
	}
	s := seed
	for range 600 {
		x := s / 64 % 40
		k := next(s)/64%1000*40 + x // no two things have one key, so which is popped is what is promised
		switch {
		case s%8 < 2:
			keys[x], there[x] = k, true
			fmt.Fprintln(&want, len(there))
		case s%8 < 5:
			if k < keys[x] {
				keys[x], there[x] = k, true
				fmt.Fprintln(&want, 1)
			} else {
				fmt.Fprintln(&want, 0)
			}
		case len(there) > 0:
			least := int64(-1)
			for v := range there {
				if least < 0 || keys[v] < keys[least] {
					least = v
				}
			}
			fmt.Fprintln(&want, keys[least])
			delete(there, least)
		default:
			fmt.Fprintln(&want, 0)
		}
		s = next(next(s))
	}
	all := []int64{34}
	for k := range int64(60) {
		all = append(all, (k+1)*seed/7%100)
	}
	slices.SortFunc(all, func(x, y int64) int { return int(y - x) })
	for _, x := range all {
		fmt.Fprintln(&sorted, x)
	}
	keyed, heap := strings.ReplaceAll(keyedDrawn, "SEED", fmt.Sprint(seed)), strings.ReplaceAll(heapDrawn, "SEED", fmt.Sprint(seed))
	for _, target := range []string{"go", "browser", "windows"} {
		if got := relateRun(t, "../../lib", keyed, target); got != want.String() {
			t.Errorf("seed %d on %s: %s", seed, target, firstDifference(got, want.String()))
		}
		if got := relateRun(t, "../../lib", heap, target); got != sorted.String() {
			t.Errorf("seed %d on %s, a heap of a table: %s", seed, target, firstDifference(got, sorted.String()))
		}
	}
	if !planted.Due(t) {
		return
	}
	// the comparison can fail: other keys offered
	if got := relateRun(t, "../../lib", strings.Replace(keyed, "q.offer(x, next(s)", "q.offer(x, 40 + next(s)", 1), "go"); got == want.String() || strings.HasPrefix(got, "refused") {
		t.Errorf("seed %d: other keys offered, and the same answers or none: %.200q", seed, got)
	}
}

const keyedUsed = `use next/keyed
use io
use time
export fn main() () {
    q = keyed.new(9, 1000)
    q.set(3, time.unix() mod 1000)
    q.set(3, time.unix() mod 500)
    io.print_int(q.pop())
}
`
const heapedUsed = `use heap
use io
use time
export fn main() () {
    q = heap.of(array { (k + 1) * (time.unix() mod 100 + 1) % 10 : k ∈ 0..7 }, 0, 9, fn(x, y) { x - y })
    io.print_int(q.pop())
}
`

// Each fault is one somebody has shipped, and is refused by the proof it breaks, before anything runs.
func TestAKeyedHeapThatBrokeItsWordIsRefused(t *testing.T) {
	planted.Beside(t)
	if testing.Short() {
		t.Skip("proves six broken modules")
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct{ what, module, of, to, why string }{
		{"a thing moved and its place not said", "keyed", "    place[y] := i\n", "", "trade"},
		{"its key changed and not beside it", "keyed", "    a[i] := k\n", "", "matched"},
		{"a later key brought up and not down", "keyed", "} else { sink(a, h, place, key, size, at, up) }", "} else { () }", "moved"},
		{"the greater child", "keyed", "a[b + 1] < a[b] { b + 1 } else { b }", "a[b + 1] < a[b] { b } else { b + 1 }", "child"},
		{"the last that has a child left as it is", "heap", "loop i = n / 2", "loop i = n / 2 - 1", "invariant"},
		{"nothing brought down", "heap", "{ lower(S, h, i - 1, n, c, up); again(i - 1) }", "{ again(i - 1) }", "arranged(Int), line"},
	} {
		b, err := os.ReadFile(inLibrary(t, "../../lib", c.module+".oro"))
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(b), c.of); n != 1 {
			t.Fatalf("%s: %s.oro has %q %d times", c.what, c.module, c.of, n)
		}
		src := map[string]string{"keyed": keyedUsed, "heap": heapedUsed}[c.module]
		refusedWith(t, c.what, src, map[string]string{c.module: strings.Replace(string(b), c.of, c.to, 1)}, c.why)
	}
}

func TestAKeyedHeapAsksWhatItNeeds(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("proves two modules")
	}
	refusedWith(t, "keyed as it is", keyedUsed, nil, "")
	refusedWith(t, "heap as it is", heapedUsed, nil, "")
	const first, second = "    q.set(3, time.unix() mod 1000)\n", "    q.set(3, time.unix() mod 500)\n"
	if strings.Count(keyedUsed, first+second) != 1 {
		t.Fatal("the program puts nothing in where this test takes it out")
	}
	refusedWith(t, "a pop of one that is empty", strings.Replace(keyedUsed, first+second, "", 1), nil, "pop requires 0 < q")
	refusedWith(t, "a thing there is not", strings.Replace(keyedUsed, "q.set(3, time.unix() mod 500)", "q.set(9, time.unix() mod 500)", 1), nil, "x < len(q.key), which is false, with q = a place, x = 9")
	refusedWith(t, "a table with no room for it", strings.Replace(heapedUsed, "}, 0, 9,", "}, 0, 7,", 1), nil, "requires q.size <= len(q.items), which is false")
	// a Fenwick tree of the greatest, which has no way back, asked for a stretch
	refusedWith(t, "a stretch of the greatest", "use next/fenwick\nuse io\nexport fn main() () {\n    q = fenwick.new(0..99, 9, record { op : fn(x, y) { if x > y { x } else { y } }, unit : 0 })\n    q.add(3, 5); io.print_int(q.stretch(2, 4))\n}\n", nil, "back")
}
