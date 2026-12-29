package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

const colours = "use io\nset Colour = 'red ∪ 'green ∪ 'blue\nset Shape = 'dot ∪ 'round(Int) ∪ 'box(Int)\n"

// TestACaseNeedsNoArmForWhatItsSetLeavesOut: that the arms of a `case` cover its value is a claim, of constructors as of integers, proven by the value's set and by what holds where the `case` is (the book's finding 396). A constructor the value
// may be of is refused by its name, whoever calls the function.
func TestACaseNeedsNoArmForWhatItsSetLeavesOut(t *testing.T) {
	const right = colours + `use time
fn name(c ∈ Colour ∖ 'blue) (String) { case c { 'red -> "red"; 'green -> "green" } }
fn short(c ∈ Colour) (String) { if c != 'blue { case c { 'red -> "r"; 'green -> "g" } } else { "b" } }
fn size(s ∈ Shape) (Int) where s != 'dot { case s { 'round(r) -> r; 'box(a) -> 10 * a } }
fn deep(o ∈ Option(Shape)) (Int) where o == 'none || o == 'some('dot) { case o { 'some('dot) -> 1; 'none -> 0 } }
fn any(c) (Int) { case c { 'red -> 1; 'green -> 2 } }
export fn main() () {
    b = time.unix() < 0
    c = if b { 'red } else { 'green }
    s = if b { 'round(7) } else { 'box(4) }
    io.print_line(name(c) ++ " " ++ short(c) ++ " " ++ short('blue) ++ " " ++ decimal(size(s)) ++ " " ++ decimal(deep(if b { 'none } else { 'some('dot) })) ++ decimal(any('red)))
}
`
	answersOn(t, right, "green g b 40 11", "go", "browser", "windows")
	wrong := []struct{ what, src, says string }{
		{"an arm the set needs, of a function called with others alone", "fn name(c ∈ Colour) (String) { case c { 'red -> \"red\"; 'green -> \"green\" } }\nexport fn main() () { io.print_line(name('red)) }\n", "name, line 4: case on Colour is not exhaustive: blue is unmatched"},
		{"the same, called by nobody", "fn name(c ∈ Colour) (String) { case c { 'red -> \"red\"; 'green -> \"green\" } }\nexport fn main() () { io.print_line(\"\") }\n", "name, line 4: case on Colour is not exhaustive: blue is unmatched"},
		{"of a parameter with no set, at the call that needs it", "fn any(c) (Int) { case c { 'red -> 1; 'green -> 2 } }\nexport fn main() () { io.print_int(any('blue)) }\n", "blue is unmatched"},
		{"another constructor is left out", "fn name(c ∈ Colour ∖ 'red) (String) { case c { 'red -> \"red\"; 'green -> \"green\" } }\nexport fn main() () { io.print_line(name('green)) }\n", "blue is unmatched"},
		{"a constructor of a constructor", "fn deep(o ∈ Option(Shape)) (Int) where o != 'none { case o { 'some('dot) -> 1; 'some('box(_)) -> 0 } }\nexport fn main() () { io.print_int(deep('some('dot))) }\n", "'some('round(_)) is matched by no arm"},
		{"two of three", "fn name(c ∈ Colour) (String) { case c { 'red -> \"red\" } }\nexport fn main() () { io.print_line(name('red)) }\n", "blue, green are unmatched. Add them a clause"},
		{"one of the two with no arm", "fn name(c ∈ Colour ∖ 'green) (String) { case c { 'red -> \"red\" } }\nexport fn main() () { io.print_line(name('red)) }\n", "not exhaustive: blue is unmatched. Add it a clause"},
		{"an entry's own", "use time\nexport fn main() () { c = if time.unix() < 0 { 'red } else { 'blue }; io.print_line(case c { 'red -> \"r\"; 'green -> \"g\" }) }\n", "blue is unmatched"},
	}
	for _, c := range wrong {
		if _, err := runOnMayFail(t, colours+c.src, "go"); err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: want %q, got %v", c.what, c.says, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantTagsCoverUnasked = true
	_, err := runOnMayFail(t, right, "go")
	core.PlantTagsCoverUnasked = false
	if err == nil || !strings.Contains(err.Error(), "no arm") && !strings.Contains(err.Error(), "unmatched") {
		t.Errorf("counted as before, the arm of a constructor the set leaves out is asked for: %v", err)
	}
	eval.PlantLeftOutUnasked = true
	_, err = runOnMayFail(t, colours+wrong[1].src, "go")
	eval.PlantLeftOutUnasked = false
	if err != nil {
		t.Errorf("asked of its calls alone, a function nobody calls compiles without its arm: %v", err)
	}
}
