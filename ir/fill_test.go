package ir

import (
	"testing"
)

// fillOf compiles src on windows by the compiler that ships (viagen_test.go), takes its entry decided, before the release
// and reuse passes, and answers, for each new buffer, whether the written-prefix theorem proves its fill dead.
func fillOf(t *testing.T, src string) []bool {
	t.Helper()
	c, err := compiled(t, "windows", src)
	if err != nil {
		t.Fatal(err)
	}
	f := c.entry(t, c.C) // decided, its requires gone, as storage.go reads it
	var out []bool
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if r.Stmts[i].Op == ONew {
				out = append(out, fillDead(f, &r.Stmts[i]))
			}
		}
	})
	return out
}

// THE WRITTEN-PREFIX THEOREM (ir/fill.go): a build whose loop writes every
// element at its counter before any read is born full, ascending or
// descending; one that reads its buffer before every element is written, or
// reads what it never wrote, keeps its zero fill.
func TestTheWrittenPrefixTheorem(t *testing.T) {
	for _, c := range []struct {
		name string
		src  string
		dead bool
	}{
		{"ascending, add's shape", "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0, c = k { i >= n -> o; else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n" +
			"    t[0]\n}\n", true},
		{"descending, div_small's shape", "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = n - 1, r = k { i < 0 -> o; else -> { o[i] := r % 7; again(i - 1, r / 7) } } }\n" +
			"    t[0]\n}\n", true},
		{"ascending, the arm that goes round first", "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0, c = k { i < n -> { o[i] := c % 7; again(i + 1, c / 7) }; else -> o } }\n" +
			"    t[0]\n}\n", true},
		{"descending, the arm that goes round first", "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = n - 1, r = k { i >= 0 -> { o[i] := r % 7; again(i - 1, r / 7) }; else -> o } }\n" +
			"    t[0]\n}\n", true},
		{"the arm that goes round first, and it stops one short", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0, c = k { i < n - 1 -> { o[i] := c % 7; again(i + 1, c / 7) }; else -> o } }\n" +
			"    t[n - 1]\n}\n", false},
		{"the arm that goes round first, and it reads what is not written", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0 { i < n -> { o[i] := (o[n - 1] + k) % 7; again(i + 1) }; else -> o } }\n" +
			"    t[0]\n}\n", false},
		{"two continuing arms, each writing at the counter: the sign entry's shape", "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n }; loop i = 0, c = k { i >= n + 1 -> o; i == n -> { o[i] := 1; again(i + 1, c) }; else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n" +
			"    t[0]\n}\n", true},
		{"two continuing arms, one not writing", "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n }; loop i = 0, c = k { i >= n + 1 -> o; i == n -> again(i + 1, c); else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n" +
			"    t[0] + t[n]\n}\n", false},
		{"a second exit before the table is full", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0, c = k { i >= n -> o; c == 3 -> o; else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n" +
			"    t[n - 1]\n}\n", false},
		{"a read of the buffer before it is full", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0 { i >= n -> o; else -> { o[i] := (o[n - 1] + k) % 7; again(i + 1) } } }\n" +
			"    t[0]\n}\n", false},
		{"the written prefix with a tail, mul_small's shape", "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n + 1 }; loop i = 0, c = k { i >= n -> { o[n] := c; o[n + 1] := 9; o }; else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n" +
			"    t[0]\n}\n", true},
		{"a tail missing a slot", "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n + 1 }; loop i = 0, c = k { i >= n -> { o[n] := c; o }; else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n" +
			"    t[n + 1]\n}\n", false},
		{"a tail read before it is written", "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n + 1 }; loop i = 0, c = k { i >= n -> { o[n] := o[n + 1]; o[n + 1] := 9; o }; else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n" +
			"    t[n]\n}\n", false},
		{"a tail store whose value reads the buffer first: refused, a cost", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n + 1 }; loop i = 0, c = k { i >= n -> { o[n + 1] := 9; o[n] := o[n + 1] + o[0]; o }; else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n" +
			"    t[n]\n}\n", false},
		{"a count and a guard each reading one table's length", "export fn f(a ∈ Array(0..9), k ∈ 0..1000) (Int) where len(a) > 0 {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..len(a)-1 }; loop i = 0, c = k { i >= len(a) -> o; else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n" +
			"    t[0]\n}\n", true},
		{"a count and a guard reading two tables' lengths", "export fn f(a ∈ Array(0..9), b ∈ Array(0..9), k ∈ 0..1000) (Int) where len(a) > 0 && len(b) <= len(a) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..len(a)-1 }; loop i = 0, c = k { i >= len(b) -> o; else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n" +
			"    t[0]\n}\n", false},
		{"a read of the buffer in an arm of the if that makes the element", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0 { i >= n -> o; else -> { o[i] := if i + 1 < n && k > 5 { o[i + 1] + 1 } else { 3 }; again(i + 1) } } }\n" +
			"    t[0]\n}\n", false},
		{"an if that makes the element and reads another table", "export fn f(a ∈ Array(0..9), n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0 { i >= n -> o; else -> { o[i] := if i < len(a) && k > 5 { a[i] + 1 } else { 3 }; again(i + 1) } } }\n" +
			"    t[0]\n}\n", true},
		{"a loop of its own that reads it before", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    var o := array { 0 : _ ∈ 0..n-1 }\n    s = loop j = 0, s = 0 invariant 0 <= j { j >= n || s > 999 -> s; else -> again(j + 1, s + o[j]) }\n" +
			"    loop i = 0 { i >= n -> (); else -> { o[i] := k % 7; again(i + 1) } }\n    o[0] + s % 5\n}\n", false},
		{"left on i > n - 1", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0 { i > n - 1 -> o; else -> { o[i] := k % 7; again(i + 1) } } }\n" +
			"    t[n - 1]\n}\n", true},
		{"left on i > n - 2, one entry short", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0 { i > n - 2 -> o; else -> { o[i] := k % 7; again(i + 1) } } }\n" +
			"    t[n - 1]\n}\n", false},
		{"two places a turn, a byte as its letters", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..2 * n - 1 }; loop i = 0 { i >= n -> o; else -> { o[2 * i] := k % 7; o[2 * i + 1] := i; again(i + 1) } } }\n" +
			"    t[n]\n}\n", true},
		{"two places a turn, the second first and the constant on the right", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n * 2 - 1 }; loop i = 0 { i < n -> { o[i * 2 + 1] := k % 7; o[i * 2] := i; again(i + 1) }; else -> o } }\n" +
			"    t[n]\n}\n", true},
		{"two places a turn and one of them on one arm alone", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..2 * n - 1 }; loop i = 0 { i >= n -> o; i == k -> { o[2 * i] := 1; again(i + 1) }; else -> { o[2 * i] := k % 7; o[2 * i + 1] := i; again(i + 1) } } }\n" +
			"    t[n]\n}\n", false},
		{"three places a turn and the last not written", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..3 * n - 1 }; loop i = 0 { i >= n -> o; else -> { o[3 * i] := k % 7; o[3 * i + 1] := i; again(i + 1) } } }\n" +
			"    t[2]\n}\n", false},
		{"two places a turn of a table of three times", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..3 * n - 1 }; loop i = 0 { i >= n -> o; else -> { o[2 * i] := k % 7; o[2 * i + 1] := i; again(i + 1) } } }\n" +
			"    t[3 * n - 1]\n}\n", false},
		{"the place before the counter's", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..2 * n - 1 }; loop i = 0 { i >= n -> o; else -> { o[2 * i] := k % 7; o[2 * i + 2 - 2] := i; again(i + 1) } } }\n" +
			"    t[1]\n}\n", false},
		{"a counter of twos, a colour's shape", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) where n % 2 == 0 {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n - 1 }; loop i = 0 invariant 0 <= i && i % 2 == 0 { i >= n -> o; else -> { o[i] := k % 7; o[i + 1] := i; again(i + 2) } } }\n" +
			"    t[1]\n}\n", true},
		{"a counter of twos that writes one place", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n - 1 }; loop i = 0 { i >= n -> o; else -> { o[i] := k % 7; again(i + 2) } } }\n" +
			"    t[1]\n}\n", false},
		{"a table of a known size, by fours", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..31 }; loop i = 0 { i >= 8 -> o; else -> { o[4 * i] := k % 7; o[4 * i + 1] := i; o[4 * i + 2] := i; o[4 * i + 3] := n; again(i + 1) } } }\n" +
			"    t[5]\n}\n", true},
		{"a table of a known size, and it stops one turn short", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..31 }; loop i = 0 { i >= 7 -> o; else -> { o[4 * i] := k % 7; o[4 * i + 1] := i; o[4 * i + 2] := i; o[4 * i + 3] := n; again(i + 1) } } }\n" +
			"    t[31]\n}\n", false},
		{"two places a turn, reading the one that the turn after writes", "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..2 * n - 1 }; loop i = 0 { i >= n -> o; else -> { o[2 * i] := o[2 * i + 1]; o[2 * i + 1] := i; again(i + 1) } } }\n" +
			"    t[0]\n}\n", false},
		{"a fill read where nothing wrote, the sieve's shape", "export fn f(n ∈ 2..100, k ∈ 0..99) (Int) {\n" +
			"    t = { var o := array { 0 : _ ∈ 0..n-1 }; o[k % n] := 1; o }\n" +
			"    t[0] + t[1]\n}\n", false},
	} {
		got := fillOf(t, c.src)
		if len(got) == 0 {
			t.Errorf("%s: no build", c.name)
			continue
		}
		if got[0] != c.dead {
			t.Errorf("%s: fill dead = %v, want %v", c.name, got[0], c.dead)
		}
	}
	PlantFillWithinUnseen = true
	got := fillOf(t, "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n"+
		"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0 { i >= n -> o; else -> { o[i] := if i + 1 < n && k > 5 { o[i + 1] + 1 } else { 3 }; again(i + 1) } } }\n    t[0]\n}\n")
	PlantFillWithinUnseen = false
	if len(got) == 0 || !got[0] {
		t.Errorf("with no region looked into, a buffer read in one should be taken as full; got %v", got)
	}
	PlantStrideOneShort = true
	got = fillOf(t, "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n"+
		"    t = { var o := array { 0 : _ ∈ 0..3 * n - 1 }; loop i = 0 { i >= n -> o; else -> { o[3 * i] := k % 7; o[3 * i + 1] := i; again(i + 1) } } }\n    t[2]\n}\n")
	PlantStrideOneShort = false
	if len(got) == 0 || !got[0] {
		t.Errorf("with one place fewer asked of a turn, a table whose every third entry nobody wrote should be taken as full; got %v", got)
	}
	PlantLeavingArmFirst = true
	got = fillOf(t, "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n"+
		"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0 { i < n -> { o[i] := k % 7; again(i + 1) }; else -> o } }\n    t[0]\n}\n")
	PlantLeavingArmFirst = false
	if len(got) == 0 || got[0] {
		t.Errorf("with the leaving arm wanted first, the loop that goes round first should be unseen; got %v", got)
	}
	PlantFillGtShort = true
	got = fillOf(t, "export fn f(n ∈ 2..100, k ∈ 0..1000) (Int) {\n"+
		"    t = { var o := array { 0 : _ ∈ 0..n-1 }; loop i = 0 { i > n - 2 -> o; else -> { o[i] := k % 7; again(i + 1) } } }\n"+
		"    t[n - 1]\n}\n")
	PlantFillGtShort = false
	if len(got) == 0 || !got[0] {
		t.Errorf("with i > n - 2 taken for i >= n, a table one entry short should be taken as full; got %v", got)
	}
	// THE PLANTED FAULT checks only the tail's first store: the tail missing a
	// slot is then taken as born full, its last element the heap's
	PlantFillTailOne = true
	defer func() { PlantFillTailOne = false }()
	if got := fillOf(t, "export fn f(n ∈ 1..100, k ∈ 0..1000) (Int) {\n"+
		"    t = { var o := array { 0 : _ ∈ 0..n + 1 }; loop i = 0, c = k { i >= n -> { o[n] := c; o }; else -> { o[i] := c % 7; again(i + 1, c / 7) } } }\n"+
		"    t[n + 1]\n}\n"); len(got) == 0 || !got[0] {
		t.Errorf("with the tail checked at its first store only, a tail missing a slot should be taken as full, so the test reaches the rule; got %v", got)
	}
}
