package core

import (
	"strings"
	"testing"
)

func TestLoopDesugars(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{`loop acc = 0.0, i = 0 { lt(i, 10) -> again(add(acc, 1.0), add(i, 1)); else -> acc }`,
			`(loop (fn (acc i) (if (lt i 10) (again (add acc 1.0) (add i 1)) acc)) 0.0 0)`},
		{`loop i = 0 { ge(i, n) -> -1; hit(i) -> i; else -> again(add(i, 1)) }`,
			`(loop (fn (i) (if (ge i n) -1 (if (hit i) i (again (add i 1))))) 0)`},
	} {
		got, err := ReadTerm(c.src)
		if err != nil {
			t.Fatalf("%s: %v", c.src, err)
		}
		if got.String() != c.want {
			t.Errorf("\n got %s\nwant %s", got, c.want)
		}
	}
	for _, bad := range []string{
		`loop i = 0 { lt(i, 3) -> again(add(i, 1)) }`,
		`loop i = 0 { else -> i; lt(i, 3) -> again(add(i, 1)) }`,
		`loop i = 0 { lt(i, 3) -> f(again(add(i, 1))); else -> i }`,
		`loop i = 0, i = 1 { else -> i }`,
		`loop again = 0 { else -> again }`,
		`loop i = 0, j = 0 { lt(i, 3) -> again(add(i, 1)); else -> i }`,
		`loop { else -> 1 }`,
	} {
		if _, err := ReadTerm(bad); err == nil {
			t.Errorf("should be rejected: %s", bad)
		}
	}
	// `again` under a let IS allowed — let binds, if branches.
	if _, err := ReadTerm(`loop i = 0 { lt(i, 3) -> { x = f(i); again(x) }; else -> i }`); err != nil {
		t.Errorf("again under a let must be allowed: %v", err)
	}
}

// A NESTED LOOP'S `again` IS ITS OWN. A literal loop bound by a clause that then
// jumps was refused for the inner loop's `again`, as if it jumped out of the
// outer clause; an `again` that really is inside an expression still is.
func TestANestedLoopsAgainIsItsOwn(t *testing.T) {
	ok := `loop s = 0, j = 0 {
    j >= 3 -> s
    else -> {
        x = loop i = 0 { i >= 2 -> i; else -> again(i + 1) }
        again(s + x, j + 1)
    }
}`
	if _, err := ReadTerm(ok); err != nil {
		t.Errorf("a nested loop bound by a clause: %v", err)
	}
	bad := `loop s = 0, j = 0 {
    j >= 3 -> s
    else -> {
        x = 1 + again(0, 0)
        again(s + x, j + 1)
    }
}`
	if _, err := ReadTerm(bad); err == nil {
		t.Errorf("an again inside a let's value was accepted")
	}
}

// A LOOP'S LAST ARM IS `else`, AND ONLY ITS LAST (ADR 0015): every path out of
// the loop is one of its arms. In J the rule is the reader's, as it was today's
// reader's (TestElseMustBeLast, deleted with it in step 5b).
func TestALoopsLastArmIsElse(t *testing.T) {
	for _, src := range []string{"loop i = 0 { else -> 1; i > 2 -> 3 }", "loop i = 0 { i > 2 -> 3 }",
		"loop i = 0 { i > 2 -> 3; else -> 1; else -> 2 }"} {
		if _, err := ReadTerm(src); err == nil || !strings.Contains(err.Error(), "the last arm of loop must be `else`") {
			t.Errorf("%s: want the last-arm refusal, got %v", src, err)
		}
	}
	if _, err := ReadTerm("loop i = 0 { i > 2 -> 3; else -> again(i + 1) }"); err != nil {
		t.Errorf("an else last is a loop: %v", err)
	}
}

// A GUARDED CHOICE'S LAST ARM IS `else`, AND ONLY ITS LAST, as a loop's is
// (booleans.md §4: first match wins, `else` required; abstract.md W4). The
// reader checked a loop's arms and not a `case { … }`'s, so a chain with no
// `else` read its last guard as one, and `case { c -> 1; d -> 2 }` answered 2
// where neither held; an arm after `else` reached D's chain with no guard and
// the reader crashed; and no arm at all indexed an empty list. Found by the
// book's chapter 4.
func TestAGuardedChoicesLastArmIsElse(t *testing.T) {
	for _, src := range []string{"case { c -> 1; d -> 2 }", "case { else -> 2; c -> 1 }",
		"case { c -> 1; else -> 2; else -> 3 }", "case { }"} {
		_, err := ReadTerm("fn(c, d) { " + src + " }")
		if err == nil || !strings.Contains(err.Error(), "the last arm of case must be `else`") {
			t.Errorf("%s: want the last-arm refusal, got %v", src, err)
		}
	}
	if _, err := ReadTerm("fn(c, d) { case { c -> 1; d -> 2; else -> 3 } }"); err != nil {
		t.Errorf("an else last is a choice: %v", err)
	}
	if _, err := ReadTerm("fn(c) { case { else -> 3 } }"); err != nil {
		t.Errorf("an else alone is a choice: %v", err)
	}
}

// A LOOP'S BODY MAY HAVE NO GUARD: a block that says `again` in its tail is the one arm `else`, and a loop may have no variable, its state (). What says no `again` is no loop's body, and is refused as the arm
// it is not.
func TestALoopsBodyMayHaveNoGuard(t *testing.T) {
	read := func(src string) (string, error) {
		x, err := ReadTerm(src)
		if err != nil {
			return "", err
		}
		return x.String(), nil
	}
	bare, err := read("loop i = n { if lt(i, 3) { i } else { again(sub(i, 1)) } }")
	if err != nil {
		t.Fatal(err)
	}
	if arm, err := read("loop i = n { else -> { if lt(i, 3) { i } else { again(sub(i, 1)) } } }"); err != nil || arm != bare {
		t.Errorf("read apart, %v:\n%s\n%s", err, bare, arm)
	}
	if _, err := read("loop { if lt(n, 3) { n } else { again() } }"); err != nil {
		t.Errorf("a loop of no variable: %v", err)
	}
	if _, err := read("loop i = n { add(i, 1) }"); err == nil || !strings.Contains(err.Error(), `where "->" was expected`) {
		t.Errorf("a body that never goes round: %v", err)
	}
	if _, err := read("loop i = n { again(i, 1) }"); err == nil || !strings.Contains(err.Error(), "again takes 1 argument(s)") {
		t.Errorf("again of another arity: %v", err)
	}
}
