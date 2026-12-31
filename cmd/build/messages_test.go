package build

import (
	"cmp"
	"os"
	"os/exec"
	"path/filepath"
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
fn say(s ∈ String) () { io.print_line(s) }
fn text(i ∈ 0..9999) (String) { "a text of some length, " ++ int.decimal(i) }
fn size(s ∈ String) (0..2^20) { len(utf8_encode(s)) mod 2^20 }
set ToMain = 'n(0..2^40) ∪ 's(String)
`

// What is kept may be the table of the processes, eight bytes for each one started, and those it outgrew: 17,664 bytes for a thousand. A region lost in each round is 64,000 at the least.
const messagesMain = `export fn main() () receive ToMain {
BEFORE
    a = live()
    r = loop i = 0, r = 0 { i >= 1000 -> r; else -> {
ROUND
        again(i + 1, (r + k) mod 1000003) } }
    b = live()
    say(int.decimal(r))
    say(if b - a > 20000 { "lost " ++ int.decimal(b - a) } else { "kept none" })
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
fn say(s ∈ String) () { io.print_line(s) }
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

// messagesHeld says the same where each region given back goes to Windows' heap at once, which stops the program at one given back twice: a list of dead regions takes it again (deadlist-2026-12-31).
func messagesHeld(t *testing.T, targets string, k int) (string, error) {
	head, cs := messagesHead, messagesCases
	if k >= len(cs) {
		k, head, cs = k-len(cs), tablesHead, tableCases
	}
	c := cs[k]
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(head+c.defs+strings.NewReplacer("BEFORE", c.before, "ROUND", c.round).Replace(messagesMain)), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := strings.TrimSuffix(p, "oro") + "exe"
	if err := run(targets, p, "windows", exe, filepath.Join("..", "..", "lib"), false, false, ""); err != nil {
		return "", err
	}
	b, err := exec.Command(exe).Output()
	return strings.Join(strings.Fields(string(b)), " "), err
}

// The same of a table of texts, which owns its words too: how many letters each program counts is what it says on Go.
const wordsDefs = `fn words(i ∈ 0..1000) (Array(String)) { array { decimal(i * 1000 + j) ++ "!" : j ∈ 0..i mod 4 + 1 } }
fn letters(t ∈ Array(String)) (0..1000) { loop i = 0, n = 0 { i >= len(t) || i >= 100 -> n; else -> again(i + 1, (n + len(utf8_encode(t[i]))) mod 1000) } }
`

var wordCases = []struct{ what, defs, before, round, says string }{
	{"a table of texts, and back", wordsDefs + `set M = 'say(Array(String), Address(ToMain)) ∪ 'stop
fn p() () receive M { loop { receive { 'say(s, to) -> { send(to, 'n(letters(s))); again() }; 'stop -> () } } }
`, `    e = start(p())`, `        send(e, 'say(words(i), self))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`, "24111"},
	{"one to two, and read after", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 'n(letters(s))); again() }; 'stop -> () } } }
`, `    e = start(p(self))
    f = start(p(self))`, `        t = words(i)
        send(e, 'say(t))
        send(f, 'say(t))
        g = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = (g * 3 + letters(t) + receive { 'n(x) -> x; 't(s) -> sum(s) }) mod 1000`, "120555"},
	{"one whose words were moved about in it", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 'n(letters(s))); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        var u := words(i)
        x = u[0]
        u[0] := u[1]
        u[1] := x
        t = u
        send(e, 'say(t))
        k = (letters(t) + receive { 'n(x) -> x; 't(s) -> sum(s) }) mod 1000`, "48222"},
	{"one of a caller's words", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 'n(letters(s))); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        t = words(i)
        send(e, 'say(array { t[1], t[0], "end", t[0] }))
        k = (letters(t) + receive { 'n(x) -> x; 't(s) -> sum(s) }) mod 1000`, "47772"},
	{"a word kept past its table", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop last = "none" { receive { 'say(s) -> { send(to, 'n(len(utf8_encode(last)) mod 1000)); again(if len(s) > 1 { s[1] } else { "one" }) }; 'stop -> () } } }
`, `    e = start(p(self))`, `        send(e, 'say(words(i)))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`, "6884"},
	{"one to a process that ended", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { receive { 'say(s) -> send(to, 'n(letters(s))); 'stop -> send(to, 'n(1)) } }
`, ``, `        e = start(p(self))
        send(e, 'stop)
        send(e, 'say(words(i)))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`, "1000"},
	{"begun with one, and one a crash held", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(name ∈ Array(String)) () receive M { loop n = 0 { receive { 'say(s) -> again(letters(s)); 'stop -> { if n > 3 { abandon("no") } else { ignore(letters(name)); () } } } } }
`, ``, `        e = start(p(words(i)))
        watch(e, fn(how) { case how { 'finished -> 'n(1); 'crashed -> 'n(7) } })
        send(e, 'say(words(i)))
        send(e, 'stop)
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`, "7000"},
	{"one of literals", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 'n(letters(s))); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        send(e, 'say(array { "a", "bc" }))
        send(e, 'say(array { if i mod 2 == 0 { "even" } else { "odd" }, "x" }))
        g = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = g + receive { 'n(x) -> x; 't(s) -> sum(s) }`, "7500"},
	{"one a function sends for its caller", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 'n(letters(s))); again() }; 'stop -> () } } }
fn tell(to ∈ Address(M), s ∈ Array(String)) () {
    n = loop i = 0, n = 0 { i >= len(s) || i >= 100 -> n; else -> again(i + 1, if len(utf8_encode(s[i])) % 7 == 3 { n + 1 } else { n }) }
    if n > 50 { send(to, 'stop) } else { send(to, 'say(s)) }
}
`, `    e = start(p(self))`, `        t = words(i)
        tell(e, t)
        tell(e, t)
        z = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = (letters(t) + z + receive { 'n(x) -> x; 't(s) -> sum(s) }) mod 1000`, "72333"},
	{"one a function sends and answers", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 'n(letters(s))); again() }; 'stop -> () } } }
fn made(to ∈ Address(M), i ∈ 0..1000) (Array(String)) {
    t = array { decimal(i * 1000 + j) ++ "!" : j ∈ 0..i mod 4 + 1 }
    if letters(t) > 900 { send(to, 'stop) } else { send(to, 'say(t)) }
    t
}
`, `    e = start(p(self))`, `        t = made(e, i)
        z = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = (letters(t) + z) mod 1000`, "48222"},
	{"a map's keys", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 'n(letters(s))); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        m = {
            var b := map(8)
            b[decimal(i)] := 1
            b[decimal(i * 7) ++ "?"] := 2
            b
        }
        t = keys(m)
        send(e, 'say(t))
        send(e, 'say(keys(m)))
        z = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = (letters(t) + z + receive { 'n(x) -> x; 't(s) -> sum(s) }) mod 1000`, "23190"},
	{"one of a map's keys, or one received", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain), d ∈ 0..9) () receive M {
    var m := map(8)
    m["one of a map"] := 1
    m[decimal(d) ++ " more"] := 2
    loop last = keys(m), n = 0 { receive { 'say(s) -> { send(to, 'n((letters(last) + len(s)) mod 1000)); again(if n % d2(d) == 0 { keys(m) } else { s }, (n + 1) mod 100) }; 'stop -> () } }
}
fn d2(d ∈ 0..9) (1..10) { d + 1 }
`, `    e = start(p(self, 1))
    f = start(p(self, 2))`, `        t = words(i)
        send(e, 'say(t))
        send(f, 'say(t))
        z = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = (letters(t) + z + receive { 'n(x) -> x; 't(s) -> sum(s) }) mod 1000`, "75915"},
	{"one made each round, or one made before", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 'n(letters(s))); again() }; 'stop -> () } } }
`, `    e = start(p(self))`, `        send(e, 'say(if i mod 3 == 1 { array { decimal(i) ++ "!", "x" } } else { array { "none" } }))
        k = receive { 'n(x) -> x; 't(s) -> sum(s) }`, "4297"},
	{"one of words whose bytes a function reads", wordsDefs + `set M = 'say(Array(String)) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 'n(letters(s))); again() }; 'stop -> () } } }
fn digest(b ∈ Array(0..255), n ∈ 0..9) (0..100000) {
    h = loop i = 0, h = 7 { i >= len(b) || i >= 100 -> h; else -> again(i + 1, (h * 31 + b[i] * (n + 1)) mod 99991) }
    g = loop i = 0, g = h { i >= len(b) || i >= 90 -> g; b[i] % 3 == 0 -> again(i + 1, (g * 17 + b[i]) mod 99989); else -> again(i + 1, (g * 5 + n) mod 99971) }
    loop i = 0, f = g { i >= len(b) || i >= 80 -> f; b[i] % 5 == n -> again(i + 1, (f * 13 + b[i]) mod 99961); else -> again(i + 1, (f * 11 + h) mod 99929) }
}
`, `    e = start(p(self))`, `        x = decimal(i) ++ "!"
        y = decimal(i * 7) ++ "?"
        t = array { x, y, x }
        d = digest(utf8_encode(x), i mod 7) + digest(utf8_encode(y), i mod 5)
        send(e, 'say(t))
        k = (d + letters(t) + receive { 'n(x) -> x; 't(s) -> sum(s) }) mod 1000`, "505190"},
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
	heap := changedTargets(t, "os", "if b <= 32768 {", "if b < 0 {")
	if got, err := messagesHeld(t, heap, 32); err != nil || !strings.HasSuffix(got, " kept none") {
		t.Errorf("each region given back to the heap at once: %q, %v", got, err)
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
			var got string
			var err error
			if p.says == "exit" {
				got, err = messagesHeld(t, heap, k)
			} else {
				got, err = messagesSays(t, k)
			}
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
    io.print_line(int.decimal(r))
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

// A TABLE OF TEXTS IN A MESSAGE IS GIVEN BACK WITH ITS WORDS (docs/ownership-research.md, "A table of texts sent to a process"): whoever has it last ends each word and then the table. Each word of a table received is
// that table's to end, so one whose words are another's too is sent as a table of its own, each word with a share. The last but one and the one before it are KEPT: joined with a table
// of another's words, whose they are is not known, and a word of it may be read when another has ended the table; and one of two tables, of which one is not made each round, is not a round's to give. The last, words whose
// bytes a function reads, is given back since the bytes are a table of their own (widetables-2026-12-26).
func TestATableOfTextsInAMessageIsGivenBack(t *testing.T) {
	planted.Beside(t)
	says := func(k int, target string) (string, error) {
		c, head := wordCases[k], tablesHead
		if target == "go" { // which has no such heap to ask
			head = strings.Replace(head, "use windows/heapapi\nfn live() (Int) { (s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated } }", "fn live() (Int) { 0 }", 1)
		}
		return runOnMayFail(t, head+c.defs+strings.NewReplacer("BEFORE", c.before, "ROUND", c.round).Replace(messagesMain), target)
	}
	last := len(wordCases) - 3
	for k, c := range wordCases {
		want := c.says + " kept none"
		if k == last || k == last+1 {
			want = c.says + " lost"
		}
		if got, err := says(k, "windows"); err != nil || !strings.HasPrefix(got, want) {
			t.Errorf("%s: %q, %v, want %q", c.what, got, err, want)
		}
	}
	for _, k := range []int{0, last} {
		if got, err := says(k, "go"); err != nil || got != wordCases[k].says+" kept none" {
			t.Errorf("%s, go: %q, %v", wordCases[k].what, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		what  string
		plant *bool
		cases []int
		says  string // of a refusal, "" where it loses, "exit" where the run is wrong
	}{
		{"a table of texts held for good", &ir.PlantTextsSentKept, []int{0, 1, 5}, ""},
		// W11 refuses it where the function is kept, so it is staged again with the function opened, and then nothing is lost
		{"another's words sent", &ir.PlantAnothersWordsSent, []int{last + 2}, "kept none"},
		{"what is not its own given", &ir.PlantMadeIsGiven, []int{last + 1}, "W11"},
		{"words ended unasked", &ir.PlantWordsUnasked, []int{1}, "W11"},
		{"one received given up", &ir.PlantReceivedGivenUp, []int{last}, "W11"},
		{"no share where the word outlives its table", &ir.PlantOutlivedUnshared, []int{4}, "W11"},
	} {
		for _, k := range p.cases {
			*p.plant = true
			got, err := says(k, "windows")
			*p.plant = false
			if err != nil {
				got = err.Error()
			}
			if want := cmp.Or(p.says, "lost"); !strings.Contains(got, want) {
				t.Errorf("%s, planted: %s: %q, want %s", p.what, wordCases[k].what, got, want)
			}
		}
	}
}

// A WORD OUTLIVES ITS TABLE where a loop carries it to the next round: it is given a share, and the round's table is ended with the rest of its words. Windows refused the program.
func TestAWordOutlivesItsTable(t *testing.T) {
	planted.Beside(t)
	const src = `use io
use int
use os
use windows/heapapi
fn live() (Int) { (s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated } }
fn sum(s ∈ String) (0..100000) { b = utf8_encode(s); loop i = 0, h = 0 { i >= len(b) || i >= 100 -> h; else -> again(i + 1, (h * 31 + b[i]) mod 99991) } }
export fn main() () {
    a = len(os.Args()) mod 2
    was = live()
    r = loop last = "none", i = 0, n = 0 { i >= 1000 -> n * 1000 + len(utf8_encode(last)); else -> {
        m = (n * 7 + sum(last)) mod 1000
        var b := array { "" : _ ∈ 0..3 }
        loop j = 0 { j >= 4 -> (); else -> { b[j] := decimal(i * 1000 + j + a) ++ "!"; again(j + 1) } }
        t = b
        again(if i mod 3 < 2 { t[(i * 3 + a) mod 4] } else { "one" }, i + 1, m) } }
    now = live()
    io.print_line(int.decimal(r))
    io.print_line(if now - was > 10000 { "lost " ++ int.decimal(now - was) } else { "kept none" })
}
`
	const want = "307007"
	if got, err := runOnMayFail(t, src, "windows"); err != nil || got != want+" kept none" {
		t.Errorf("%q, %v, want %s kept none", got, err, want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantOutlivedUnshared = true
	got, err := runOnMayFail(t, src, "windows")
	ir.PlantOutlivedUnshared = false
	if err == nil || !strings.Contains(err.Error(), "W11") {
		t.Errorf("no share, planted: %q, %v", got, err)
	}
}
