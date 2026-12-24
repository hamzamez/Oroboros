package build

import "testing"

// A MESSAGE FOR LATER ARRIVES NO SOONER THAN ITS TIME (ADR 0286), by the clock a program reads itself, and two of one time as they were asked for, on every target that has processes.
func TestAMessageArrivesNoSoonerThanItsTime(t *testing.T) {
	t.Parallel()
	const src = `use io
use time
set M = 'a ∪ 'b ∪ 'c
export fn main() () receive M {
    t = time.micros()
    time.after(40, self, 'a)
    time.after(40, self, 'b)
    time.after(20, self, 'c)
    receive { 'c -> ignore(io.print_int(if time.micros() - t >= 20000 { 1 } else { 0 })) }
    receive { 'a -> ignore(io.print_int(if time.micros() - t >= 40000 { 2 } else { 0 })); 'b -> ignore(io.print_int(3)) }
}
`
	for _, target := range []string{"go", "browser", "windows"} {
		t.Run(target, func(t *testing.T) {
			if out, err := runOn(t, src, target); err != nil || out != "1 2" {
				t.Errorf("%q, %v; want 1 2", out, err)
			}
		})
	}
}
