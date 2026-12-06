package core

import (
	"strings"
	"testing"
)

// `try` IS THE EXCEPTION MONAD'S BIND (spec/errors.md §5). It expands to an
// exhaustive `case` that continues on the success constructor and returns every
// other one unchanged, so a chain of fallible steps reduces to the tests the
// steps make, with no tag left.

const resultDecl = "use go\nset Result(T, E) = 'ok(T) ∪ 'err(E) success 'ok relevant\nfn half(n) { if go.`>`(go.`%`(n, 2), 0) { 'err(n) } else { 'ok(go.`/`(n, 2)) } }"

// `again` MAY SIT IN A SUCCESS ARM (spec/errors.md §5): the arm binds the
// payload and runs once, now, a binding's tail. Nowhere else in the form: the
// value, the pattern and expect's reason are expressions.
func TestAgainMaySitInASuccessArmOnly(t *testing.T) {
	const ok = `fn f(n) { loop i = 0 { i >= n -> i; else -> { try r.ok(x) = r.g(i) { again(i + x) } } } }`
	if _, err := Read(ok); err != nil {
		t.Errorf("again in try's success arm is a binding's tail: %v", err)
	}
	const okExpect = `fn f(n) {
    loop i = 0 { i >= n -> i; else -> { expect r.ok(x) = r.g(i) else "why"; p(x); again(i + 1) } }
}`
	if _, err := Read(okExpect); err != nil {
		t.Errorf("again in expect's success arm, under a seq: %v", err)
	}
	for _, bad := range []string{
		`fn f(n) { loop i = 0 { i >= n -> i; else -> try r.ok(x) = again(i) { x } } }`,
		`fn f(n) { loop i = 0 { i >= n -> i; else -> { expect r.ok(x) = r.g(i) else again(i); x } } }`,
		`fn f(n) { loop i = 0 { i >= n -> i; else -> try r.ok(x) = r.g(i) { 1 + again(i) } } }`,
	} {
		if _, err := Read(bad); err == nil || !strings.Contains(err.Error(), "again") {
			t.Errorf("want again refused in %s, got %v", bad, err)
		}
	}
}
