package build

import (
	"slices"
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

// The same of a table (hamza, 2026-12-24: one sent to two processes is counted), by programs whose texts are tables of numbers. What each says is what it says on Go.
var tableCases = []struct{ what, defs, before, round, says string }{
	{"a table, and back", `set M = 'say(Array(0..1000), Address(ToMain)) ∪ 'stop
fn p() () receive M { loop { receive { 'say(s, to) -> { send(to, 't(s)); again() }; 'stop -> () } } }
`, `    e = start(p())`, `        send(e, 'say(row(i), self))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`, "989973"},
	{"one table to two, and read after", `set M = 'say(Array(0..1000)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { var b := s
 if len(b) > 1 { b[1] := 7 } else { () }
 send(to, 't(b)); again() }; 'stop -> () } } }
`, `    e = start(p(self))
    f = start(p(self))`, `        var u := row(i)
        u[3] := 5
        t = u
        send(e, 'say(t))
        send(f, 'say(t))
        send(e, 'say(array { 1, 2, 3 }))
        g = receive { 'n(x) -> x; 't(s) -> sum(s) }
        h = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k0 = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = g + h * 3 + k0 * 5 + sum(t)`, "562365"},
	{"a table to one that ended", `set M = 'say(Array(0..1000)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { receive { 'say(s) -> send(to, 'n(sum(s))); 'stop -> send(to, 'n(1)) } }
`, ``, `        e = start(p(self))
        send(e, 'stop)
        send(e, 'say(row(i)))
        send(e, 'say(row(i + 1)))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`, "1000"},
	{"a table begun with", `set M = 'go ∪ 'stop
fn p(s ∈ Array(0..1000), u ∈ Array(0..1000), to ∈ Address(ToMain)) () receive M { receive { 'go -> send(to, 't(s)); 'stop -> () } }
`, ``, `        send(start(p(row(i), array { 1, 2 }, self)), 'go)
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`, "989973"},
	{"one place, a table or another", `set M = 'two(Array(0..1000), Array(0..1000)) ∪ 'one(0..9, Array(0..1000)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'two(a, b) -> { send(to, 't(if len(b) > 1 { b } else { a })); again() }; 'one(n, c) -> { send(to, 'n(n + sum(c))); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        if i mod 2 == 0 { send(e, 'two(row(i), array { 7 })) } else { send(e, 'one(3, row(i))) }
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`, "991473"},
	{"a table a crash held", `set M = 'say(Array(0..1000)) ∪ 'stop
fn p(name ∈ Array(0..1000)) () receive M { loop n = 0 { receive { 'say(s) -> again(sum(s)); 'stop -> { if n > 3 { abandon("no") } else { ignore(sum(name)); () } } } } }
`, ``, `        e = start(p(row(i)))
        watch(e, fn(how) { case how { 'finished -> 'n(1); 'crashed -> 't(row(i)) } })
        send(e, 'say(row(i)))
        send(e, 'stop)
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`, "989973"},
	{"a table to a function that sends", `set M = 'say(Array(0..1000)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 't(s)); again() }; 'stop -> () } } }
fn tell(to ∈ Address(M), s ∈ Array(0..1000)) () {
    n = loop i = 0, n = 0 { i >= len(s) || i >= 100 -> n; else -> again(i + 1, if s[i] % 7 == 3 { n + 1 } else { n }) }
    if n > 50 { send(to, 'stop) } else { send(to, 'say(s)) }
}
`, `    e = start(p(self))`, `        var u := row(i)
        u[3] := 5
        t = u
        tell(e, t)
        tell(e, t)
        z = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = z + receive { 'n(x) -> x; 't(t) -> sum(t) }`, "990946"},
	{"a table kept", `set M = 'say(Array(0..1000)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop last = array { 0 } { receive { 'say(s) -> { send(to, 'n(sum(last))); again(s) }; 'stop -> () } } }
`, `    e = start(p(self))`, `        send(e, 'say(row(i)))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`, "988803"},
	{"a number past the word, answered", `set M = 'big(0..2^200) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'big(n) -> { send(to, 'n(n % 1000)); again() }; 'stop -> () } } }
`,
		`    e = start(p(self))`,
		`        send(e, 'big(2^150 + i * 2^80))
        k = receive { 'n(x) -> x; 't(s) -> sum(s) }`, "496000"},
	{"one left where it was, and asked by a guard", `set M = 'big(0..2^200) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop w = 0 { receive { 'big(n) if n % 2 == w -> { send(to, 'n(n % 1000)); again(1 - w) }; 'stop -> () } } }
`,
		`    e = start(p(self))`,
		`        send(e, 'big(2^150 + 1))
        send(e, 'big(2^150 + 2 * i))
        z = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = z + receive { 'n(x) -> x; 't(s) -> sum(s) }`, "123997"},
	{"one to two processes", `set M = 'big(0..2^200) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'big(n) -> { send(to, 'n(n % 1000)); again() }; 'stop -> () } } }
`,
		`    e = start(p(self))
    f = start(p(self))`,
		`        b = 2^150 + i * 2^80
        send(e, 'big(b))
        send(f, 'big(b))
        z = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = z + b % 7 + receive { 'n(x) -> x; 't(s) -> sum(s) }`, "994999"},
	{"one to two processes, each of which puts it in a table", `set M = 'big(0..2^200) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M {
  loop { receive { 'big(n) -> { var u := array { 0 : _ ∈ 0..2 }; u[0] := n; u[1] := 7; send(to, 'n((u[0] % 1000 + u[1] % 1000) % 1000)); again() }
      'stop -> () } }
}
`,
		`    e = start(p(self))
    f = start(p(self))`,
		`        b = 2^150 + i * 2^80
        send(e, 'big(b))
        send(f, 'big(b))
        z = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = z + receive { 'n(x) -> x; 't(s) -> sum(s) }`, "5997"},
	{"an entry of a table, to two that put it in another", `set M = 'big(0..2^200) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M {
  loop { receive { 'big(n) -> { var u := array { 0 : _ ∈ 0..2 }; u[0] := n; u[1] := n + 1; send(to, 'n((u[0] % 1000 + u[1] % 1000) % 1000)); again() }
      'stop -> () } }
}
`,
		`    e = start(p(self))
    f = start(p(self))`,
		`        t = array { 2^150 + i * 2^80 + j : j ∈ 0..3 }
        send(e, 'big(t[1]))
        send(f, 'big(t[1]))
        z = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = z + receive { 'n(x) -> x; 't(s) -> sum(s) }`, "998000"},
}

const tablesHead = `use io
use int
use windows/heapapi
fn live() (Int) { (s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated } }
fn say(s ∈ String) () { ignore(io.print_line(s)) }
fn row(i ∈ 0..9999) (Array(0..1000)) { array { (i + k) mod 1000 : k ∈ 0..19 } }
fn sum(t ∈ Array(0..1000)) (0..100000) { loop i = 0, s = 0 { i >= len(t) || i >= 100 -> s; else -> again(i + 1, s + t[i]) } }
fn text(i ∈ 0..9999) (String) { "a text of some length, " ++ int.decimal(i) }
fn size(s ∈ String) (0..2^20) { len(utf8_encode(s)) mod 2^20 }
set ToMain = 'n(0..2^40) ∪ 't(Array(0..1000))
`

func messagesSays(t *testing.T, k int) (string, error) {
	head, cs := messagesHead, messagesCases
	if k >= len(cs) {
		k, head, cs = k-len(cs), tablesHead, tableCases
	}
	c := cs[k]
	return runOnMayFail(t, head+c.defs+strings.NewReplacer("BEFORE", c.before, "ROUND", c.round).Replace(messagesMain), "windows")
}

// WHAT A MESSAGE HOLDS IS GIVEN BACK (docs/ownership-research.md §6, step 4): a text sent is the message's, one received is the process's, and one that reaches nobody is ended by the scheduler. A thousand rounds of each way a text
// goes from one process to another keep nothing; before, each kept a text or two a round, for as long as the program ran.
func TestWhatAMessageHoldsIsGivenBack(t *testing.T) {
	planted.Beside(t)
	for k, c := range append(slices.Clone(messagesCases), tableCases...) {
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
		{"a table held for good", &ir.PlantTablesSentKept, []int{21, 23, 24, 29}, ""},
		{"a table taken for its message's alone", &ir.PlantTableSentTwice, []int{22}, "W11"},
		{"another's number put as it is", &ir.PlantSharedNumeralPut, []int{32}, "exit"},
		{"lent", &ir.PlantMessageLent, []int{2, 23}, "exit"},
		{"no share", &ir.PlantSentUnshared, []int{7, 8}, "W11"},
		{"begun with one of its own", &ir.PlantBegunWithAlone, []int{12}, "W11"},
		{"one place of two parts", &ir.PlantPlaceSharedByParts, []int{6}, "exit"},
	} {
		for _, k := range p.cases {
			*p.plant = true
			got, err := messagesSays(t, k)
			*p.plant = false
			if p.says == "" && !strings.Contains(got, "lost") || p.says != "" && (err == nil || !strings.Contains(err.Error(), p.says)) {
				t.Errorf("%s, planted: %s: %q, %v", p.what, append(slices.Clone(messagesCases), tableCases...)[k].what, got, err)
			}
		}
	}
}

// A VAR IS GIVEN AS OFTEN AS IT IS NAMED (ADR 0205, P3): one sent twice, or read after it was sent, has one value where nothing is stored into it after. It was refused on every target, for "a later store" the program has not. One with
// such a store is refused still: what was sent is what it held then.
func TestAVarIsGivenAsOftenAsItIsNamed(t *testing.T) {
	planted.Beside(t)
	const head = `use io
use int
set M = 'say(Array(0..1000)) ∪ 'stop
fn sum(t ∈ Array(0..1000)) (0..100000) { loop i = 0, s = 0 { i >= len(t) || i >= 100 -> s; else -> again(i + 1, s + t[i]) } }
fn p(to ∈ Address(0..100000)) () receive M { loop { receive { 'say(s) -> { send(to, sum(s)); again() }; 'stop -> () } } }
export fn main() () receive 0..100000 {
    e = start(p(self))
    r = loop i = 0, r = 0 { i >= 3 -> r; else -> {
        var u := array { i : _ ∈ 0..3 }
        u[1] := 100
        send(e, 'say(u))
        if u[0] == 1 { send(e, 'say(u)) } else { send(self, 7) }
LATER        t = u
        a = receive { x -> x }
        b = receive { x -> x }
        again(i + 1, r + a + b + sum(t)) } }
    ignore(io.print_line(int.decimal(r)))
}
`
	says := func(target, later string) (string, error) {
		return runOnMayFail(t, strings.Replace(head, "LATER", later, 1), target)
	}
	const want = "735"
	for _, target := range []string{"go", "browser", "windows"} {
		if got, err := says(target, ""); err != nil || got != want {
			t.Errorf("%s: %q, %v, want %s", target, got, err, want)
		}
	}
	const p3 = "a buffer is kept here as it was before a later store into it"
	if _, err := says("go", "        u[2] := 9\n"); err == nil || !strings.Contains(err.Error(), p3) {
		t.Errorf("a store after it was sent: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantFrozenAtEachUse = true
	_, err := says("go", "")
	ir.PlantFrozenAtEachUse = false
	if err == nil || !strings.Contains(err.Error(), p3) {
		t.Errorf("frozen at each use, planted: %v", err)
	}
}

// ONE BUFFER A SCOPE GIVES TWICE IS ONE TABLE WITH TWO NAMES (ADR 0205, P3; ir/oncefrozen.go), and it is given back once: a hundred rounds of it, each of another table, on windows a corrupt heap where each name ended it.
func TestABufferGivenTwiceIsOneTable(t *testing.T) {
	t.Parallel()
	const src = `use io
fn two(n ∈ 0..100) (Int) {
    (p, q) = {
        var b := array { 0 : _ ∈ 0..3 }
        loop i = 0 { i >= 4 -> (b, b); else -> { b[i] := n + i; again(i + 1) } }
    }
    p[0] + q[3]
}
export fn main() {
    io.print_line(decimal(loop i = 0, s = 0 { i >= 100 -> s; else -> again(i + 1, (s + two((7 + i) mod 101)) mod 1000003) }))
}
`
	for _, tg := range []string{"go", "windows"} {
		if out, err := runOn(t, src, tg); err != nil || strings.TrimSpace(out) != "10388" {
			t.Errorf("%s: want 10388, got %q, %v", tg, out, err)
		}
	}
}
