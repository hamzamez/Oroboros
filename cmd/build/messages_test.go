package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// Each says what its thousand rounds come to, and whether the process's heap holds more after them than before. Those that crashed are remembered, 8 bytes each, for one who watches later.
const messagesHead = `use io
use int
use windows/heapapi
fn live() (Int) { (s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated } }
fn say(s ∈ String) () { ignore(io.print_line(s)) }
fn text(i ∈ 0..9999) (String) { "a text of some length, " ++ int.decimal(i) }
fn size(s ∈ String) (0..2^20) { len(utf8_encode(s)) mod 2^20 }
set ToMain = 'n(0..2^40) ∪ 's(String)
`

const messagesMain = `export fn main() () receive ToMain {
BEFORE
    a = live()
    r = loop i = 0, r = 0 { i >= 1000 -> r; else -> {
ROUND
        again(i + 1, (r + k) mod 1000003) } }
    b = live()
    say(int.decimal(r))
    say(if b - a > 10000 { "lost " ++ int.decimal(b - a) } else { "kept none" })
}
`

var messagesCases = []struct{ what, defs, before, round, says string }{
	{"echo", `set M = 'say(String, Address(ToMain)) ∪ 'stop
fn p() () receive M { loop { receive { 'say(s, to) -> { send(to, 's(s ++ "!")); again() }; 'stop -> () } } }
`, `    e = start(p())`, `        send(e, 'say(text(i), self))
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "26890"},
	{"back as it came", `set M = 'say(String, Address(ToMain)) ∪ 'stop
fn p() () receive M { loop { receive { 'say(s, to) -> { send(to, 's(s)); again() }; 'stop -> () } } }
`, `    e = start(p())`, `        send(e, 'say(text(i), self))
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "25890"},
	{"to one that ended", `set M = 'say(String) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { receive { 'say(s) -> send(to, 'n(size(s))); 'stop -> send(to, 'n(1)) } }
`, ``, `        e = start(p(self))
        send(e, 'stop)
        send(e, 'say(text(i)))
        send(e, 'say(text(i) ++ "b"))
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "1000"},
	{"left, then taken", `set M = 'say(String) ∪ 'key(0..2^20+9, Address(ToMain)) ∪ 'stop
fn p() () receive M { loop { receive { 'key(n, to) -> { t = receive { 'say(s) if size(s) == n -> s }; send(to, 's(t)); again() }; 'stop -> () } } }
`, `    e = start(p())`, `        t = text(i)
        send(e, 'say(t ++ "xyz"))
        send(e, 'say(t))
        send(e, 'key(size(t), self))
        h = receive { 'n(x) -> x; 's(s) -> size(s) }
        send(e, 'key(size(t) + 3, self))
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "28890"},
	{"left, never taken", `set M = 'say(String) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { receive { 'stop -> send(to, 'n(1)) } }
`, ``, `        e = start(p(self))
        send(e, 'say(text(i)))
        send(e, 'say(text(i) ++ "b"))
        send(e, 'stop)
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "1000"},
	{"begun with", `set M = 'go ∪ 'stop
fn p(s ∈ String, u ∈ String, to ∈ Address(ToMain)) () receive M { receive { 'go -> send(to, 's(s)); 'stop -> () } }
`, ``, `        send(start(p(text(i), text(i) ++ "never read", self)), 'go)
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "25890"},
	{"one place, two parts", `set M = 'two(String, String) ∪ 'one(0..9, String) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'two(a, b) -> { send(to, 's(b ++ a)); again() }; 'one(n, c) -> { send(to, 'n(n + size(c))); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        if i mod 2 == 0 { send(e, 'two(text(i), "b")) } else { send(e, 'one(3, text(i))) }
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "27890"},
	{"one text to two, and read after", `set M = 'say(String) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 's(s)); again() }; 'stop -> () } } }
`, `    e = start(p(self))
    f = start(p(self))`, `        t = text(i)
        send(e, 'say(t))
        send(f, 'say(t))
        send(e, 'say("a literal"))
        g = receive { 'n(x) -> x; 's(s) -> size(s) }
        h = receive { 'n(x) -> x; 's(s) -> size(s) }
        k0 = receive { 'n(x) -> x; 's(s) -> size(s) }
        k = g + h * 3 + k0 * 5 + size(t)`, "174450"},
	{"a word of a table", `set M = 'say(String) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 's(s)); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        var t := array { "" : _ ∈ 0..2 }
        t[0] := text(i)
        t[1] := text(i) ++ "c"
        send(e, 'say(t[i mod 2]))
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "26390"},
	{"watched", `set M = 'go ∪ 'stop
fn p() () receive M { receive { 'go -> (); 'stop -> abandon("no") } }
`, ``, `        e = start(p())
        watch(e, fn(how) { case how { 'finished -> 's(text(i)); 'crashed -> 's(text(i) ++ "crashed") } })
        send(e, if i mod 3 == 0 { 'stop } else { 'go })
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "28228"},
	{"later", `set M = 'say(String) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 's(s)); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        send(e, 'say(text(i)), 0)
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "25890"},
	{"held over a loop", `set M = 'say(String) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop last = "" { receive { 'say(s) -> { send(to, 'n(size(last))); again(s) }; 'stop -> () } } }
`, `    e = start(p(self))`, `        send(e, 'say(text(i)))
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "25864"},
	{"begun with a literal", `set M = 'say(String) ∪ 'stop
fn p(name ∈ String, to ∈ Address(ToMain)) () receive M { receive { 'say(s) -> send(to, 's(name ++ s)); 'stop -> send(to, 's(name ++ "!")) } }
`, ``, `        e = start(p(if i mod 2 == 0 { "a literal" } else { text(i) }, self))
        send(e, if i mod 3 == 0 { 'say(text(i)) } else { 'stop })
        g = start(p("another", self))
        send(g, 'stop)
        k0 = receive { 'n(x) -> x; 's(s) -> size(s) }
        k = k0 + receive { 'n(x) -> x; 's(s) -> size(s) }`, "34757"},
	{"crashed", `set M = 'say(String) ∪ 'stop
fn p(name ∈ String) () receive M { loop held = "" { receive { 'say(s) -> again(s ++ name); 'stop -> { if size(held) > 3 { abandon("no") } else { () } } } } }
`, ``, `        e = start(p(text(i)))
        watch(e, fn(how) { case how { 'finished -> 'n(1); 'crashed -> 'n(2) } })
        send(e, 'say(text(i)))
        send(e, 'say(text(i)))
        send(e, 'stop)
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "2000"},
	{"watched when it had ended", `set M = 'go ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { receive { 'go -> { send(to, 'n(5)); () }; 'stop -> { send(to, 'n(6)); abandon("no") } } }
`, ``, `        e = start(p(self))
        send(e, if i mod 2 == 0 { 'go } else { 'stop })
        z = receive { 'n(x) -> x; 's(s) -> size(s) }
        watch(e, fn(how) { case how { 'finished -> 's(text(i)); 'crashed -> 's(text(i) ++ "crashed") } })
        k = z + receive { 'n(x) -> x; 's(s) -> size(s) }`, "34890"},
	{"two watch one", `set M = 'go ∪ 'stop
fn p() () receive M { receive { 'go -> (); 'stop -> abandon("no") } }
`, ``, `        e = start(p())
        t = text(i)
        watch(e, fn(how) { case how { 'finished -> 's(t); 'crashed -> 's(t) } })
        watch(e, fn(how) { case how { 'finished -> 'n(1); 'crashed -> 's(t ++ "b") } })
        send(e, if i mod 3 == 0 { 'stop } else { 'go })
        z = receive { 'n(x) -> x; 's(s) -> size(s) }
        k = z + receive { 'n(x) -> x; 's(s) -> size(s) }`, "35536"},
	{"one text two parts", `set M = 'two(String, String) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'two(a, b) -> { send(to, 's(if size(a) mod 2 == 0 { a } else { b })); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        t = text(i)
        send(e, 'two(t, t))
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "25890"},
	{"kept in a map", `set M = 'say(0..7, String) ∪ 'get(0..7) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { var m := map(8)
    loop { receive { 'say(k, s) -> { if len(m) < 8 { m[k] := s } else { () }; again() }; 'get(k) -> { send(to, 's(case m[k] { 'some(s) -> s; 'none -> "" })); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        send(e, 'say(i mod 8, text(i)))
        send(e, 'get(i mod 5))
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "24000"},
	{"passed along", `set M = 'say(String) ∪ 'stop
fn q(to ∈ Address(ToMain)) () receive M { receive { 'say(s) -> send(to, 's(s)); 'stop -> () } }
fn p(to ∈ Address(M)) () receive M { receive { 'say(s) -> { send(to, 'say(s)); send(to, 'stop) }; 'stop -> () } }
`, ``, `        e = start(p(start(p(start(q(self))))))
        send(e, 'say(text(i)))
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "25890"},
	{"a text to a function that sends", `set M = 'say(String) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 's(s)); again() }; 'stop -> () } } }
fn tell(to ∈ Address(M), s ∈ String) () { send(to, 'say(s)) }
`, `    e = start(p(self))`, `        t = text(i)
        tell(e, t)
        tell(e, t)
        z = receive { 'n(x) -> x; 's(s) -> size(s) }
        k = z + receive { 'n(x) -> x; 's(s) -> size(s) }`, "51780"},
	{"later to one that ended", `set M = 'say(String) ∪ 'stop
fn p() () receive M { receive { 'say(s) -> (); 'stop -> () } }
`, ``, `        e = start(p())
        send(e, 'stop)
        send(e, 'say(text(i)), 1)
        send(self, 'n(3), 1)
        k = receive { 'n(x) -> x; 's(s) -> size(s) }`, "3000"},
}

func messagesSays(t *testing.T, k int) (string, error) {
	c := messagesCases[k]
	return runOnMayFail(t, messagesHead+c.defs+strings.NewReplacer("BEFORE", c.before, "ROUND", c.round).Replace(messagesMain), "windows")
}

// WHAT A MESSAGE HOLDS IS GIVEN BACK (docs/ownership-research.md §6, step 4): a text sent is the message's, one received is the process's, and one that reaches nobody is ended by the scheduler. A thousand rounds of each way a text
// goes from one process to another keep nothing; before, each kept a text or two a round, for as long as the program ran.
func TestWhatAMessageHoldsIsGivenBack(t *testing.T) {
	planted.Beside(t)
	for k, c := range messagesCases {
		if got, err := messagesSays(t, k); err != nil || got != c.says+" kept none" {
			t.Errorf("%s: %q, %v, want %q", c.what, got, err, c.says+" kept none")
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		what  string
		plant *bool
		cases []int
		says  string // of a refusal, "" where it loses
	}{
		{"held for good", &ir.PlantMessageKept, []int{0, 3, 5, 9}, ""},
		{"nobody's kept", &ir.PlantDroppedKept, []int{2, 4, 9, 14}, ""},
		{"what a crash held kept", &ir.PlantCrashKeeps, []int{13}, ""},
		{"a path's end followed", &ir.PlantEndFollowed, []int{13}, "released twice"},
		{"no share", &ir.PlantSentUnshared, []int{7, 8}, "W11"},
		{"begun with one of its own", &ir.PlantBegunWithAlone, []int{12}, "W11"},
		{"one place of two parts", &ir.PlantPlaceSharedByParts, []int{6}, "exit"},
	} {
		for _, k := range p.cases {
			*p.plant = true
			got, err := messagesSays(t, k)
			*p.plant = false
			if p.says == "" && !strings.Contains(got, "lost") || p.says != "" && (err == nil || !strings.Contains(err.Error(), p.says)) {
				t.Errorf("%s, planted: %s: %q, %v", p.what, messagesCases[k].what, got, err)
			}
		}
	}
}
