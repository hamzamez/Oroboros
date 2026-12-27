package build

import "testing"

// A MAP IN A LOOP'S ARM IS ONE PASS'S (ADR 0205 item 4): made anew at each, read by the jump's arguments before the pass ends. Its keys and its table are given back there (ir's TestAMapOfEachPassIsGivenBack).
func TestAMapStandsAroundAJump(t *testing.T) {
	t.Parallel()
	const src = `use io
use time
export fn main() () {
    n = if time.unix() < 0 { 9 } else { 4 }
    s = loop i = 0, s = "" {
        i < n -> {
            var m := map(8)
            m["k" ++ decimal(i % 2)] := i
            m["k0"] := i + 10
            ks = keys(m)
            again(i + 1, s ++ decimal(len(ks)) ++ (case m["k0"] { 'some(x) -> decimal(x); 'none -> "-" }) ++ " ")
        }
        else -> s
    }
    io.print_line(s)
}
`
	answersOn(t, src, "110 211 112 213", "go", "browser", "windows")
}
