package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// bigMessages are programs whose messages, or what a process is begun with, hold numbers past the machine's word, and what each says on every target.
var bigMessages = []struct{ what, src, says string }{
	{"left where they were, and read by a guard", `use io
use int
set M = 'num(0..2^200) ∪ 'other(0..2^200) ∪ 'stop
fn p(to ∈ Address(0..9)) () receive M {
    loop last = 3 {
        k = receive {
            'num(n) if n % 7 == last -> { send(to, n % 10); (last * 5 + 1) % 7 }
            'stop -> 9
        }
        if k == 9 { () } else { again(k) }
    }
}
export fn main() () receive 0..9 {
    e = start(p(self))
    loop i = 0 { i >= 70 -> (); else -> { send(e, 'num(2^150 + i * 3)); send(e, 'other(2^160 + i)); again(i + 1) } }
    s = loop i = 0, s = 0 { i >= 40 -> s; else -> { a = receive { x -> x }; again(i + 1, (s * 10 + a) % 1000000007) } }
    send(e, 'stop)
    ignore(io.print_line(int.decimal(s)))
}
`, "115892657"},
	{"one past the signed word alone", `use io
use int
set M = 'num(0..2^63) ∪ 'other(0..2^63) ∪ 'stop
fn p(to ∈ Address(0..9)) () receive M {
    loop last = 3 {
        k = receive {
            'num(n) if n % 7 == last -> { send(to, n % 10); (last * 5 + 1) % 7 }
            'stop -> 9
        }
        if k == 9 { () } else { again(k) }
    }
}
export fn main() () receive 0..9 {
    e = start(p(self))
    loop i = 0 { i >= 70 -> (); else -> { send(e, 'num(1000 + i * 3)); send(e, 'other(2000 + i)); again(i + 1) } }
    s = loop i = 0, s = 0 { i >= 40 -> s; else -> { a = receive { x -> x }; again(i + 1, (s * 10 + a) % 1000000007) } }
    send(e, 'stop)
    ignore(io.print_line(int.decimal(s)))
}
`, "133469719"},
	{"told from a constant", `use io
use int
set M = 'num(0..2^200) ∪ 'stop
fn p(to ∈ Address(0..9)) () receive M {
    loop { receive { 'num(n) -> { send(to, if n == 5 { 1 } else { 2 }); again() }; 'stop -> () } }
}
export fn main() () receive 0..9 {
    e = start(p(self))
    send(e, 'num(5))
    a = receive { x -> x }
    send(e, 'stop)
    ignore(io.print_int(a))
}
`, "1"},
	{"what a process is begun with, and a total carried", `use io
use int
set M = 'add(0..2^200) ∪ 'say ∪ 'stop
fn p(to ∈ Address(0..10^9), n ∈ 0..2^200) () receive M {
  loop t = n % 2^190 { receive { 'add(x) -> again((t + x) % 2^190); 'say -> { send(to, t % 999999937); again(t) }; 'stop -> () } }
}
export fn main() () receive 0..10^9 {
    e = start(p(self, 2^150 + 9))
    loop i = 0 { i >= 50 -> (); else -> { send(e, 'add(2^180 + 2^100 * i)); again(i + 1) } }
    send(e, 'say)
    r = receive { x -> x }
    send(e, 'stop)
    ignore(io.print_line(int.decimal(r)))
}
`, "864098751"},
	{"with a sign", `use io
use int
set M = 'add(-(2^100)..2^100) ∪ 'say ∪ 'stop
fn p(to ∈ Address(0..10^9)) () receive M {
  loop t = 0 { receive { 'add(x) -> again(if x < 0 { (t + 1) % 100 } else { (t + 10) % 100 }); 'say -> { send(to, t); again(t) }; 'stop -> () } }
}
export fn main() () receive 0..10^9 {
    e = start(p(self))
    loop i = 0 { i >= 9 -> (); else -> { send(e, 'add((i - 4) * 2^80)); again(i + 1) } }
    send(e, 'say)
    r = receive { x -> x }
    send(e, 'stop)
    ignore(io.print_line(int.decimal(r)))
}
`, "54"},
	{"in the unsigned word", `use io
use int
set M = 'add(0..2^64-1) ∪ 'say ∪ 'stop
fn p(to ∈ Address(0..10^9)) () receive M {
  loop t = 0 { receive { 'add(x) -> again((t + x % 1000) % 1000003); 'say -> { send(to, t); again(t) }; 'stop -> () } }
}
export fn main() () receive 0..10^9 {
    e = start(p(self))
    loop i = 0 { i >= 9 -> (); else -> { send(e, 'add(2^63 + i * 12345)); again(i + 1) } }
    send(e, 'say)
    r = receive { x -> x }
    send(e, 'stop)
    ignore(io.print_line(int.decimal(r)))
}
`, "4692"},
	{"answered alone, and printed by a process", `use io
use int
set M = 'say ∪ 'stop
fn p(to ∈ Address(0..2^100)) () receive M { loop i = 0 { receive { 'say -> { send(to, 2^99 + i); again((i + 1) % 9) }; 'stop -> () } } }
export fn main() () receive 0..2^100 {
    e = start(p(self))
    send(e, 'say)
    send(e, 'say)
    a = receive { x -> x }
    b = receive { x -> x }
    send(e, 'stop)
    ignore(io.print_line(int.decimal(a + b)))
}
`, "1267650600228229401496703205377"},
	// printed by no `int.decimal`, whose parameter is of any size: with it in the program every numeral is of any length already, and what the process is begun with has no width to mistake
	{"two a process is begun with, one of them with a sign", `use io
set M = 'say ∪ 'stop
fn p(to ∈ Address(0..10^9), n ∈ 0..2^64-1, m ∈ -(2^90)..2^90) () receive M {
  loop { receive { 'say -> { send(to, n % 1000003 + (if m < 0 { 1 } else { 0 }) + (if m == -(2^89) { 10 } else { 0 })); again() }; 'stop -> () } }
}
export fn main() () receive 0..10^9 {
    e = start(p(self, 2^63 + 12345, -(2^89)))
    send(e, 'say)
    r = receive { x -> x }
    send(e, 'stop)
    ignore(io.print_int(r))
}
`, "687701"},
	{"a loop begun with what the process is", `use io
use int
set M = 'say ∪ 'stop
fn p(to ∈ Address(0..10^9), n ∈ 0..2^200) () receive M {
  loop t = n { receive { 'say -> { send(to, t % 1000000); again((t + 2^100) % 2^190) }; 'stop -> () } }
}
export fn main() () receive 0..10^9 {
    e = start(p(self, 2^150 + 9))
    send(e, 'say)
    r = receive { x -> x }
    send(e, 'stop)
    ignore(io.print_line(int.decimal(r)))
}
`, "746633"},
	{"whose digits pass 2^63", `use io
use int
set M = 'big(0..2^200) ∪ 'stop
fn p(to ∈ Address(0..10^6)) () receive M {
  loop { receive { 'big(n) -> { var u := array { 0 : _ ∈ 0..2 }; u[0] := n; u[1] := n; send(to, u[0] % 1000 + u[1] % 7); again() }
      'stop -> () } }
}
export fn main() () receive 0..10^6 {
    e = start(p(self))
    r = loop i = 0, r = 0 { i >= 9 -> r; else -> { send(e, 'big(2^150 - 1 - i)); a = receive { x -> x }; again(i + 1, (r * 7 + a) % 1000003) } }
    send(e, 'stop)
    ignore(io.print_line(int.decimal(r)))
}
`, "520584"},
	{"of a set with one end, of two kinds of message", `use io
use int
set M = 'a(Nat) ∪ 'b(Nat) ∪ 'less(..0)
fn sends(to ∈ Address(M)) () { send(to, 'a(1)); send(to, 'b(2^70)); send(to, 'less(0 - 2^70)) }
export fn main() () receive M {
    ignore(start(sends(self)))
    loop n = 0, s = 0 {
        n >= 3 -> ignore(io.print_line(int.decimal(s + 5)))
        else -> { x = receive { 'a(k) -> k; 'b(k) -> k; 'less(k) -> k }; again(n + 1, s + x) }
    }
}
`, "6"},
	{"one from a loop that may end its process", `use io
use int
set M = 'say(0..9) ∪ 'stop
fn p(to ∈ Address(0..2^100)) () receive M { loop { receive {
    'say(n) -> { x = loop i = 0, x = 2^99 { i >= 3 -> x + 1; else -> if n > 5 { abandon("no") } else { again(i + 1, (x + n) % 2^100) } }; send(to, x); again() }
    'stop -> ()
} } }
export fn main() () receive 0..2^100 {
    e = start(p(self))
    send(e, 'say(1))
    send(e, 'say(1))
    a = receive { x -> x }
    b = receive { x -> x }
    send(e, 'say(7))
    ignore(io.print_line(int.decimal(a + b)))
}
`, "1267650600228229401496703205384"},
}

// A MESSAGE HOLDS A NUMBER PAST THE WORD (spec/processes.md §8): its set says how it is held, as an entry point's does, so two processes compiled each by itself read one the same: the host's own integer on Go and in the
// browser, a numeral of any length on windows, never limbs of a width one of them chose.
func TestAMessageHoldsANumberPastTheWord(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"go", "browser", "windows"} {
		t.Run(target, func(t *testing.T) {
			for _, c := range bigMessages {
				if got, err := runOnMayFail(t, c.src, target); err != nil || got != c.says {
					t.Errorf("%s: %q, %v, want %s", c.what, got, err, c.says)
				}
			}
		})
	}
}

// Each fault of it is seen by one of the programs.
func TestAMessagesNumberIsHeldBySet(t *testing.T) {
	planted.Beside(t)
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		what   string
		plant  *bool
		k      int
		target string
		says   string // of a refusal, "" where the answer is another
	}{
		{"kept in the words' table", &ir.PlantWideInTheWords, 1, "windows", "W"},
		{"a constant's digits written at each place", &ir.PlantConstantTableAgain, 2, "windows", "W6"},
		{"its digits taken for signed", &ir.PlantReceivedDigitsSigned, 9, "windows", ""},
		{"of one end, of a class of its own", &ir.PlantNaturalsApart, 10, "windows", "W5"},
		{"given back before it is made", &ir.PlantCrashBeforeMade, len(bigMessages) - 1, "windows", "W2"},
		{"a numeral's own function asked to end", &ir.PlantNumeralsAskedToEnd, 6, "windows", "not proven to end"},
		{"begun with signed words", &ir.PlantBegunWithWords, 8, "windows", "cannot be proven"},
		{"begun on limbs of its own", &ir.PlantBegunOnItsOwnLimbs, 7, "windows", ""},
		{"a loop begun with a table", &ir.PlantBegunWithATable, 8, "windows", "a value is Array(Int)"},
	} {
		c := bigMessages[p.k]
		*p.plant = true
		got, err := runOnMayFail(t, c.src, p.target)
		*p.plant = false
		if p.says == "" && (err != nil || got == c.says) || p.says != "" && (err == nil || !strings.Contains(err.Error(), p.says)) {
			t.Errorf("%s, planted: %s: %q, %v", p.what, c.what, got, err)
		}
	}
}
