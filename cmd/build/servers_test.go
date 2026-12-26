package build

import (
	"os"
	"strings"
	"testing"
)

// next/call, next/server AND next/pool ON EACH TARGET: the box office, whose printers die at a ticket, and what only a clock shows. What they promise of every run is asked in ir/staged/servers_test.go.
func TestTheBoxOffice(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("builds a program on four targets")
	}
	src, err := os.ReadFile("../../examples/processes/tickets.oro")
	if err != nil {
		t.Fatal(err)
	}
	const want = "Ada, 2 seats 3 seats given back: the ticket was lost with its printer Bob, 1 seat 4 seats given back: the ticket was lost with its printer Eve, 7 seats not 1, only 0 are free"
	for _, target := range []string{"go", "browser", "windows", "windows32"} {
		if got, err := runOnMayFail(t, string(src), target); err != nil || got != want {
			t.Errorf("on %s: %v, %q", target, err, got)
		}
	}
}

// AN OFFICE THAT WOULD SELL A SEAT TWICE IS REFUSED: what `holds` says is proven of each step, whoever asks and in whatever order. And who knows more than it may, or a pool of nobody, is refused where it is written.
func TestAServerKeepsWhatItSays(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("refuses six programs")
	}
	b, err := os.ReadFile("../../examples/processes/tickets.oro")
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	for _, c := range []struct{ what, of, to, why string }{
		{"seats held are free still", "(free - n, 'held(b))", "(free, 'held(b))", "m.holds(s)"},
		{"seats given back are held still", "                    book(held, b, 0)              // so given back again it is none\n", "", "m.holds(s)"},
		{"more are held than there are", "if n <= free && next < BOOKS", "if next < BOOKS", "m.holds(s)"},
		{"it begins with more than the hall has", "first : SEATS,", "first : SEATS + 1,", "m.holds("},
		{"a pool of nobody", "pool.run(2, 50,", "pool.run(0, 50,", "parameter workers is declared in"},
		{"thirty-one known", "        office = me.knows(to_office)\n", "        loop i = 0 { i >= 31 -> (); else -> { ignore(me.knows(to_office).ask('hold(1))); again(i + 1) } }\n        office = me.knows(to_office)\n", "0..29"},
	} {
		if strings.Count(src, c.of) != 1 {
			t.Fatalf("%s: the program has %q %d times", c.what, c.of, strings.Count(src, c.of))
		}
		refusedWith(t, c.what, strings.Replace(src, c.of, c.to, 1), nil, c.why)
	}
}

// A QUESTION IS GIVEN UP AT ITS TIME, not sooner and not much later, and its answer, which comes after, is not the next one's; and one who has ended is told of at once and not waited for.
// Who is asked answers k after k milliseconds: 1500 is too long for the time of 1000, and comes while 700 is waited for; 2000 ends it.
const inTime = `use io
use time
use next/call
set Asked = 'wait(0..2000) ∪ 'nothing
set Said  = 'waited(0..2000) ∪ 'neither
fn slow() () receive call.To(Asked, Said, ()) {
    loop { receive {
        call.'ask(n, q, from) -> { (case q { 'wait(k) -> { if k == 2000 { abandon("ends") } else { () }; send(from, call.'answer(n, 'waited(k)), k) }; 'nothing -> () }); again() }
        call.'tell(_) -> again()
        call.'stop -> ()
    } }
}
fn say(what ∈ String, was ∈ 0..2^43-1, least ∈ 0..2000, most ∈ 0..2000) () {
    took = time.now() - was
    ignore(io.print_line(what ++ (if took < least { " too soon" } else if took > most { " too late" } else { "" })))
}
export fn main() () receive call.Reply(Said) {
    s = start(slow())
    call.with(1000, self, fn() { receive { m -> m } }, fn(a, m) { watch(a, m) }, fn(me) {
        to = me.knows(s)
        ask = fn(k, least, most) {
            was = time.now()
            say(case to.ask('wait(k)) { call.'is(a) -> (case a { 'waited(x) -> if x == k { "its own" } else { "another's" }; 'neither -> "none" }); call.'late -> "late"; call.'dead -> "dead"; else -> "?" }, was, least, most)
        }
        ask(50, 50, 900)
        ask(1500, 1000, 1490)
        ask(700, 700, 990)
        ask(2000, 0, 900)
        ask(50, 0, 900)
    })
}
`

func TestAnAskIsGivenUpAtItsTime(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("waits for the clock on three targets")
	}
	const want = "its own late its own dead dead"
	for _, target := range []string{"go", "browser", "windows"} {
		if got, err := runOnMayFail(t, inTime, target); err != nil || got != want {
			t.Errorf("on %s: %v, %q, want %q", target, err, got, want)
		}
	}
}
