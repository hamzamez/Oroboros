package gen

import (
	"strings"
	"testing"
)

// THE PATTERNS' REFUSALS (ADR 0162), each for its reason.
func TestAPatternsRefusals(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, src, why string }{
		{"an arm the arms above take", "export fn f(n ∈ 0..100) (Int) {\n    case n {\n        x ∈ 0..9 -> 1\n        5 -> 2\n        else -> 3\n    }\n}\n", "the arm 5 can never be chosen"},
		{"an arm after `_`", "export fn f(n ∈ 0..100) (Int) {\n    case n {\n        _ -> 1\n        5 -> 2\n    }\n}\n", "the arm 5 can never be chosen"},
		{"one literal twice", "export fn f(n ∈ 0..100) (Int) {\n    case n {\n        5 -> 1\n        5 -> 2\n        else -> 3\n    }\n}\n", "the arm 5 can never be chosen"},
		{"`else` after everything", "export fn f(n ∈ 0..100) (Int) {\n    case n {\n        x -> x\n        else -> 3\n    }\n}\n", "`else` is dead code"},
		{"arms that do not cover", "export fn f(n ∈ 0..1000) (Int) {\n    case n % 7 {\n        0 -> 1\n        1 -> 2\n        5 -> 3\n    }\n}\n", "not proven exhaustive"},
		{"a guard that does not cover", "export fn f(n ∈ 0..100) (Int) {\n    case n {\n        x if x > 10 -> 1\n        x if x < 5 -> 2\n    }\n}\n", "not proven exhaustive"},
		{"a variant no arm names", "set S = 'a(Int) ∪ 'b\n\nfn g(s) {\n    case s {\n        'a(x) if x > 0 -> 1\n        'a(_) -> 2\n    }\n}\n\nexport fn f() (Int) { g('b) }\n", "b is unmatched"},
		{"a nested value no arm matches", "set K = 'a ∪ 'b\nset B = 'full(K) ∪ 'none2\n\nfn g(x ∈ B) {\n    case x {\n        'full('a) -> 1\n        'none2 -> 2\n    }\n}\n\nexport fn f() (Int) { g('none2) }\n", "'full('b) is matched by no arm"},
		{"a pair no arm matches", "fn g(a ∈ Option(Int), b ∈ Option(Int)) {\n    case (a, b) {\n        ('some(x), 'some(y)) -> x + y\n        ('none, _) -> 0\n    }\n}\n\nexport fn f() (Int) { g('none, 'none) }\n", "('some(_), 'none) is matched by no arm"},
		{"a nested arm the arms above take", "set K = 'a ∪ 'b\nset B = 'full(K) ∪ 'none2\n\nfn g(x) {\n    case x {\n        'full(_) -> 1\n        'full('a) -> 2\n        'none2 -> 3\n    }\n}\n\nexport fn f() (Int) { g('none2) }\n", "the arm 'full('a) can never be chosen"},
		{"a number", "export fn f(n ∈ 0..100) (Int) {\n    case n {\n        1.5 -> 1\n        else -> 2\n    }\n}\n", "is no literal pattern"},
		{"a string at an integer", "export fn f(n ∈ 0..100) (Int) {\n    case n {\n        \"x\" -> 1\n        else -> 2\n    }\n}\n", "which no value is both of"},
		{"an expression", "export fn f(n ∈ 0..100) (Int) {\n    case n {\n        n + 1 -> 1\n        else -> 2\n    }\n}\n", "is no pattern"},
		{"integers and Booleans", "export fn f(n ∈ 0..100) (Int) {\n    case n {\n        1 -> 1\n        true -> 2\n        else -> 3\n    }\n}\n", "do not mix"},
		{"a product the arms do not cover", "export fn f(n ∈ 0..1000) (Int) {\n    case (n % 2, n % 3) {\n        (0, 0) -> 1\n        (0, 1) -> 2\n        (1, 0) -> 4\n        (1, 1) -> 5\n        (1, 2) -> 6\n    }\n}\n", "part 1 == 1 && part 2 == 2 does not follow|n % 2 = 1 && n % 3 = 2) does not follow"},
		{"a box the arms above cover", "export fn f(a ∈ 0..9, b ∈ 0..9) (Int) {\n    case (a, b) {\n        (0, _) -> 1\n        (_, 0) -> 2\n        (0, 0) -> 3\n        _ -> 4\n    }\n}\n", "the arm (0, 0) can never be chosen"},
		{"`else` after a full product", "export fn f(p ∈ Bool, q ∈ Bool) (1..4) {\n    case (p, q) {\n        (true, _) -> 1\n        (false, _) -> 2\n        else -> 3\n    }\n}\n", "`else` is dead code"},
		{"two arities", "export fn f(a ∈ 0..9, b ∈ 0..9) (Int) {\n    case (a, b) {\n        (0, 0) -> 1\n        (x, y, z) -> 2\n    }\n}\n", "one case takes one tuple apart"},
		{"a last arm that jumps, unproven here", "export fn f(n ∈ 0..100) (Int) {\n    loop i = 0 {\n        i < n -> case i % 2 {\n            0 -> again(i + 1)\n            1 -> again(i + 2)\n        }\n        else -> i\n    }\n}\n", "write it as `else`"},
	} {
		if _, err := onGo(t, c.src); !says(err, c.why) {
			t.Errorf("%s: want %q, got %v", c.name, c.why, err)
		}
	}
}

// WHAT THE ARMS PROVE, the claim on the result decided from the pattern's set, and
// the exhaustive arms with no `else` on a Boolean, ℤ/7 and split guards.
func TestWhatAPatternProves(t *testing.T) {
	t.Parallel()
	for _, src := range []string{
		"export fn sq(n ∈ 0..1000000) (0..81) {\n    case n {\n        x ∈ 0..9 -> x * x\n        else -> 0\n    }\n}\n",
		"export fn f(b ∈ Bool) (1..2) {\n    case b {\n        true -> 1\n        false -> 2\n    }\n}\n",
		"export fn f(n ∈ 0..1000) (1..7) {\n    case n % 7 {\n        0 -> 1\n        1 -> 2\n        2 -> 3\n        3 -> 4\n        4 -> 5\n        5 -> 6\n        6 -> 7\n    }\n}\n",
		"export fn f(n ∈ 0..100) (1..2) {\n    case n {\n        x if x > 10 -> 1\n        x if x <= 10 -> 2\n    }\n}\n",
		"set S = 'c(Int) ∪ 'd(Int)\n\nfn g(s) {\n    case s {\n        'c(r) if r > 10 -> 1\n        'c(r) if r <= 10 -> 2\n        'd(a) if a > 0 -> 3\n        'd(a) if a <= 0 -> 4\n    }\n}\n\nexport fn f(p ∈ Bool, n ∈ 0..100) (1..4) { g(if p { 'c(n) } else { 'd(n) }) }\n",
		"export fn f(x ∈ 0..9, n ∈ 0..9) (0..10) {\n    case n {\n        0 -> x\n        x -> x + 1\n    }\n}\n",
		// products: every pair of ℤ/2 × ℤ/3, Booleans, quadrants, the whole tuple, guards, a tuple value
		"export fn f(n ∈ 0..1000) (1..6) {\n    case (n % 2, n % 3) {\n        (0, 0) -> 1\n        (0, 1) -> 2\n        (0, 2) -> 3\n        (1, 0) -> 4\n        (1, 1) -> 5\n        (1, 2) -> 6\n    }\n}\n",
		"export fn f(p ∈ Bool, q ∈ Bool) (1..4) {\n    case (p, q) {\n        (true, true) -> 1\n        (true, false) -> 2\n        (false, true) -> 3\n        (false, false) -> 4\n    }\n}\n",
		"export fn quadrant(x ∈ -9..9, y ∈ -9..9) (0..4) {\n    case (x, y) {\n        (0, _) -> 0\n        (_, 0) -> 0\n        (a ∈ 1..9, b ∈ 1..9) -> 1\n        (a ∈ -9..-1, b ∈ 1..9) -> 2\n        (a ∈ -9..-1, b ∈ -9..-1) -> 3\n        (a ∈ 1..9, b ∈ -9..-1) -> 4\n    }\n}\n",
		"fn add(p) { (a, b) = p; a + b }\n\nexport fn f(a ∈ 0..9, b ∈ 0..9) (0..100) {\n    case (a, b) {\n        (0, 0) -> 100\n        t -> add(t)\n    }\n}\n",
		"export fn f(a ∈ 0..9, b ∈ 0..9) (0..2) {\n    case (a, b) {\n        (x, y) if x < y -> 0\n        (x, y) if x == y -> 1\n        (x, y) if x > y -> 2\n    }\n}\n",
		"set K = 'a ∪ 'b\nset B = 'full(K) ∪ 'none2\n\nfn g(x) {\n    case x {\n        'full('a) -> 1\n        'full('b) -> 2\n        'none2 -> 3\n    }\n}\n\nexport fn f(i ∈ 0..1) (1..3) { g(if i == 0 { 'full('a) } else { 'none2 }) }\n",
		"export fn f(a ∈ 0..9) (1..2) {\n    case ('some(a), a) {\n        ('some(0), 0) -> 1\n        else -> 2\n    }\n}\n",
		"fn pair(n) { (n / 10, n % 10) }\n\nexport fn f(n ∈ 0..99) (0..2) {\n    p = pair(n)\n    case p {\n        (0, _) -> 0\n        (_, 0) -> 1\n        _ -> 2\n    }\n}\n",
	} {
		if _, err := onGo(t, src); err != nil {
			t.Errorf("%q should compile: %v", src, err)
		}
	}
}

// The seventh comparison is not emitted: the last arm of ℤ/7 has no test.
func TestTheLastArmHasNoTest(t *testing.T) {
	t.Parallel()
	const src = "export fn f(n ∈ 0..1000) (Int) {\n    case n % 7 {\n        0 -> 11\n        1 -> 12\n        2 -> 13\n        3 -> 14\n        4 -> 15\n        5 -> 16\n        6 -> 17\n    }\n}\n"
	code, err := onGo(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(code, "== 6") || !strings.Contains(code, "== 5") {
		t.Errorf("six comparisons, and none for the last arm:\n%s", code)
	}
}
