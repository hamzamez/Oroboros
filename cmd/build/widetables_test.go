package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A MESSAGE'S TABLE OF NUMBERS PAST THE WORD (docs/ownership-research.md, "A table of texts sent to a process"). Its sender and its receiver are compiled apart, so how its numbers are held is said by the message's set and by nothing either of them proves; and on windows, where such a number is
// a table of its digits, whoever has the table last ends them. What each program says on Go is what it is to say on every target, and on windows a thousand rounds leave the heap as it was.
const bigsHead = `use io
use int
use windows/heapapi
fn live() (Int) { (s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated } }
fn say(s ∈ String) () { io.print_line(s) }
set Nums = Array(0..2^200)
set ToMain = 'n(0..2^40) ∪ 't(Nums)
fn bigs(i ∈ 0..1000) (Nums) { array { 2^150 * (j + 1) + i * j : j ∈ 0..i mod 4 + 1 } }
fn sum(t ∈ Nums) (0..1008) { loop i = 0, n = 0 { i >= len(t) || i >= 100 -> n; else -> again(i + 1, (n * 7 + t[i] % 1009) mod 1009) } }
`

const bigsAnswer = `fn p(to ∈ Address(ToMain)) () receive M { loop { receive { 'say(s) -> { send(to, 'n(sum(s))); again() }; 'stop -> () } } }
`

var bigsCases = []struct{ what, defs, before, round string }{
	{"there and back", `set M = 'say(Nums, Address(ToMain)) ∪ 'stop
fn p() () receive M { loop { receive { 'say(s, to) -> { send(to, 't(array { s[k] * (k + 3) mod 2^190 : k ∈ 0..len(s) - 1 })); again() }; 'stop -> () } } }
`, `    e = start(p())`, `        send(e, 'say(bigs(i), self))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`},
	{"one to two, and read after", `set M = 'say(Nums) ∪ 'stop
` + bigsAnswer, `    e = start(p(self))
    f = start(p(self))`, `        t = bigs(i)
        send(e, 'say(t))
        send(f, 'say(t))
        g = receive { 'n(x) -> x; 't(s) -> sum(s) }
        k = (g * 3 + sum(t) + receive { 'n(x) -> x; 't(s) -> sum(s) }) mod 1000`},
	{"one of a caller's numbers, and small ones", `set M = 'say(Nums) ∪ 'stop
` + bigsAnswer, `    e = start(p(self))`, `        t = bigs(i)
        send(e, 'say(array { t[1], t[0], 5, t[0], i, 0 }))
        k = (sum(t) + receive { 'n(x) -> x; 't(s) -> sum(s) }) mod 1000`},
	{"a number kept past its table", `set M = 'say(Nums) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop last = 7 { receive { 'say(s) -> { send(to, 'n(last % 1009)); again(if len(s) > 1 { s[1] } else { 1 }) }; 'stop -> () } } }
`, `    e = start(p(self))`, `        send(e, 'say(bigs(i)))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`},
	{"one kept by a process till the next", `set M = 'say(Nums) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { loop last = array { 2^170, 3 } { receive { 'say(s) -> { send(to, 't(last)); again(s) }; 'stop -> () } } }
`, `    e = start(p(self))`, `        send(e, 'say(bigs(i)))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`},
	{"one to a process that ended", `set M = 'say(Nums) ∪ 'stop
fn p(to ∈ Address(ToMain)) () receive M { receive { 'say(s) -> send(to, 'n(sum(s))); 'stop -> send(to, 'n(1)) } }
`, ``, `        e = start(p(self))
        send(e, 'stop)
        send(e, 'say(bigs(i)))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`},
	{"begun with one, and one a crash held", `set M = 'say(Nums) ∪ 'stop
fn p(first ∈ Nums) () receive M { loop n = 0 { receive { 'say(s) -> again(sum(s)); 'stop -> { if n > 3 { abandon("no") } else { ignore(sum(first)); () } } } } }
`, ``, `        e = start(p(bigs(i)))
        watch(e, fn(how) { case how { 'finished -> 'n(1); 'crashed -> 'n(7) } })
        send(e, 'say(bigs(i)))
        send(e, 'stop)
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`},
	{"one made by a process", `set M = 'say(Nums) ∪ 'stop
fn p(to ∈ Address(ToMain), i ∈ 0..1000) () receive M { send(to, 't(array { 2^170 + i * j : j ∈ 0..4 })) }
`, ``, `        ignore(start(p(self, i)))
        k = receive { 'n(x) -> x; 't(t) -> sum(t) }`},
	{"one filled place by place", `set M = 'say(Nums) ∪ 'stop
` + bigsAnswer, `    e = start(p(self))`, `        var u := bigs(i)
        x = u[0]
        u[0] := u[1] + 1
        u[1] := x
        send(e, 'say(u))
        k = receive { 'n(x) -> x; 't(s) -> sum(s) }`},
}

func TestAMessageHoldsATableOfNumbersPastTheWord(t *testing.T) {
	planted.Beside(t)
	says := func(k int, target string) (string, error) {
		c, head := bigsCases[k], bigsHead
		if !strings.HasPrefix(target, "windows") {
			head = strings.Replace(head, "use windows/heapapi\nfn live() (Int) { (s, ok) = heapapi.HeapSummary(heapapi.GetProcessHeap(), 0); if ok == 0 { 0 } else { s.cbAllocated } }", "fn live() (Int) { 0 }", 1)
		}
		return runOnMayFail(t, head+c.defs+strings.NewReplacer("BEFORE", c.before, "ROUND", c.round).Replace(messagesMain), target)
	}
	want := make([]string, len(bigsCases))
	for k, c := range bigsCases {
		var err error
		if want[k], err = says(k, "go"); err != nil || !strings.HasSuffix(want[k], " kept none") {
			t.Errorf("%s, go: %q, %v", c.what, want[k], err)
			continue
		}
		targets := []string{"windows", "browser"}
		if k == 0 {
			targets = append(targets, "windows32")
		}
		for _, target := range targets {
			if got, err := says(k, target); err != nil || got != want[k] {
				t.Errorf("%s, %s: %q, %v, want %q", c.what, target, got, err, want[k])
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []struct {
		what  string
		plant *bool
		cases []int
		says  string
	}{
		{"held as each side would", &ir.PlantWideTableInTheWords, []int{0}, "a number is required here"},
		{"its entries tables, in the proof of sum", &ir.PlantDigitsAreATable, []int{0}, "sum, line 9: in argument 1 of `%`: an entry of a table is Array(Int), but a number is required here"},
		{"held for good", &ir.PlantNumbersSentKept, []int{0, 1, 5}, " lost"},
		{"ended unasked", &ir.PlantNumbersUnasked, []int{1}, "W11"},
		{"a numeral's crash taken for the process's", &ir.PlantNumeralsCrashAProcess, []int{7}, "in the middle of"},
	} {
		for _, k := range p.cases {
			*p.plant = true
			got, err := says(k, "windows")
			*p.plant = false
			if err != nil {
				got = err.Error()
			}
			if !strings.Contains(got, p.says) {
				t.Errorf("%s, planted: %s: %q, want %s", p.what, bigsCases[k].what, got, p.says)
			}
		}
	}
	// A DIGIT OF i686 IS FOUR BYTES, and a number asked for at eight and given back at four goes on the list of another size: W15 says so, and unasked it is lost
	defer func(was bool) { ir.NoCache = was }(ir.NoCache)
	ir.NoCache, ir.PlantNumeralClaimedLate = true, true
	_, err := says(0, "windows32")
	ir.PlantLayoutNarrowed = true
	got, lost := says(0, "windows32")
	ir.PlantLayoutNarrowed, ir.PlantNumeralClaimedLate = false, false
	if err == nil || !strings.Contains(err.Error(), "W15") || lost != nil || !strings.Contains(got, " lost") {
		t.Errorf("a number's digits claimed late: %v; and with its layout unasked %q, %v", err, got, lost)
	}
}
