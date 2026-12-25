package build

import "testing"

// AN EMPTY SLOT'S STORAGE IS ITS OWN, and not as long as the table of the arm that chose the slot. A variant's table slot where its tag does not select it is a copy where the other is owned, made to be given back; and storage
// given back is the next table's of its size. It was taken for 200,000 bytes and had 9, and a legal program ended in a segmentation fault (corners-2026-12-25): the length nobody reads was read by the copy.
// What is written past a block is seen or not as the heap lies, so its fault is planted where the text is asked instead (cmd/gen, TestARowFindsTheWrongAnswers).
func TestAnEmptySlotsStorageIsItsOwn(t *testing.T) {
	t.Parallel()
	const fill = `use io
fn fill(h ∈ 0..255, a ∈ 0..9) (Int) {
    var t := array { 0 : k ∈ 0..199999 }
    loop i = 0 { i >= 200000 -> (); else -> { t[i] := (h + i * a) mod 256; again(i + 1) } }
    loop i = 0, s = 0 { i >= 200000 -> s; else -> again(i + 1, (s + t[i] * t[199999 - i]) mod 1000003) }
}
fn first(o ∈ Option(Array(0..255)), a ∈ 0..9) (Int) { fill(case o { 'some(p) -> p[0]; 'none -> 0 }, a) }
`
	const main = "export fn main() {\n    s = loop i = 0, s = 0 { i > 9 -> s; else -> again(i + 1, s + g(i)) }\n    io.print_int(s)\n    io.print_int(g(3))\n}\n"
	cases := []string{
		"fn g(x ∈ 0..9) (Int) { first(if x > 7 { 'some(array { (k + x) mod 256 : k ∈ 0..199999 }) } else { 'none }, x) }\n",
		"fn g(x ∈ 0..9) (Int) { first(if x > 7 { 'some(array { (k + x) mod 256 : k ∈ 0..199999 }) } else if x > 3 { 'none } else { 'none }, x) + first('none, x) }\n",
		// carried by a loop, each round's given back before the next is made
		"fn g(x ∈ 0..9) (Int) {\n    loop i = 0, o = if x > 8 { 'some(array { (k + x) mod 256 : k ∈ 0..199999 }) } else { 'none }, s = 0 {\n        i > 3 -> s\n        else -> { h = case o { 'some(p) -> p[i]; 'none -> 0 }; again(i + 1, if (i + x) mod 2 == 1 { 'some(array { (k + x + h) mod 256 : k ∈ 0..199999 }) } else { 'none }, (s + fill(h, x)) mod 1000003) }\n    }\n}\n",
	}
	run := func(k int, target string) (string, error) { return runOnMayFail(t, fill+cases[k]+main, target) }
	for k := range cases {
		want, err := run(k, "go")
		if err != nil {
			t.Fatalf("%d on go: %v", k, err)
		}
		if got, err := run(k, "windows"); err != nil || got != want {
			t.Errorf("%d on windows: %q, want %q: %v", k, got, want, err)
		}
	}
}
