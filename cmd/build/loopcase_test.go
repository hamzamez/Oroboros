package build

import "testing"

// A LOOP'S BODY IS A CASE BY PATTERNS (ADR 0056, 0162): a body needs no guard of its own (2026-12-24), so its arms may be those of a `case` over a state or of a
// table's read, each jumping or answering. It was on the list of what is not built until that list's test found it running.
func TestALoopsBodyIsACase(t *testing.T) {
	t.Parallel()
	const src = `use io
fn f(n ∈ 0..9) (Int) { loop i = n { case i { 0 -> again(1); 1 -> again(2); x ∈ 0..9 -> x } } }
fn g(n ∈ Int, m ∈ Map(Int, Int)) (Int) { loop i = 0, s = 0 { case m[i] { 'some(x) if i < n -> again(i + 1, s); 'some(x) -> x; 'none -> s } } }
export fn main() () { ignore(io.print_int(f(0) * 100 + f(7) * 10 + g(2, map { 0 : 5, 1 : 6, 2 : 9 }))) }
`
	for _, target := range []string{"go", "browser"} {
		if got, err := runOn(t, src, target); err != nil || got != "279" {
			t.Errorf("on %s: %q, want 279: %v", target, got, err)
		}
	}
}
