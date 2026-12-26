package staged

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// every is all that a program may say: each run of spec/processes.md §4, one after another, by the choices it is made of (ir/world.go). false where there are more than most.
func every(t *testing.T, src string, most int) (map[string]bool, bool) {
	t.Helper()
	_, _, fs := processes(t, src)
	out, seen := map[string]bool{}, map[string]bool{}
	var chosen, among []int // the choices of this run, and of how many each was
	for n := 0; n < most; n++ {
		at := 0
		var said []string
		w := &ir.Processes{Funcs: fs, Main: "main", Limit: 20000, Say: hears(&said), Pick: func(n int) int {
			if at == len(chosen) {
				chosen, among = append(chosen, 0), append(among, n)
			}
			at++
			return chosen[at-1]
		}, Met: func(world string) bool { // where the choices of the run before are behind, a world met has had its runs
			if at < len(chosen) {
				return false
			}
			world += strings.Join(said, "; ")
			met := seen[world]
			seen[world] = true
			return met
		}}
		err := w.Run()
		if err != nil {
			said = append(said, err.Error())
		}
		if !errors.Is(err, ir.ErrMet) {
			out[strings.Join(said, "; ")] = true
		}
		chosen, among = chosen[:at], among[:at]
		for len(chosen) > 0 && chosen[len(chosen)-1] == among[len(among)-1]-1 {
			chosen, among = chosen[:len(chosen)-1], among[:len(among)-1]
		}
		if len(chosen) == 0 {
			return out, true
		}
		chosen[len(chosen)-1]++
	}
	return out, false
}

func hears(to *[]string) func(string, []*big.Int) {
	return func(_ string, args []*big.Int) { *to = append(*to, strings.Trim(fmt.Sprint(args), "[]")) }
}

// drawnBy is the program made to draw its order, as a function of the seed.
func drawnBy(t *testing.T, src string) func(seed int) string {
	t.Helper()
	var tg *emit.Target
	_, err := staged(t, "go", src, func(g *emit.Target) func() {
		tg, g.Orders = g, &emit.Orders{}
		return func() {}
	})
	var u *eval.Unlowered
	if !errors.As(err, &u) {
		t.Fatalf("no program of processes: %v\n%s", err, src)
	}
	fs := map[string]*ir.Func{}
	for _, x := range u.Units {
		fs[x.Def()] = x.Func
	}
	if err := u.ToP(tg); err != nil {
		t.Fatal(err)
	}
	f, err := ir.Schedule(tg, fs, "main")
	if err != nil {
		t.Fatal(err)
	}
	if tg.Orders.Whole != nil {
		t.Errorf("no process is parted: %v\n%s", tg.Orders.Whole, src)
	}
	return func(seed int) string {
		var said []string
		if err := ir.RunOneFrom(f, 1<<22, int64(seed), hears(&said)); err != nil {
			said = append(said, err.Error())
		}
		return strings.Join(said, "; ")
	}
}

// allowed is what is wrong with a program's orders: an answer of the meaning's that is never drawn, and, where may is all of them, one drawn that is none of those.
func allowed(run func(int) string, may map[string]bool, all bool, seeds int) error {
	met := map[string]bool{}
	for seed := 0; seed < seeds && (seed < seeds/20 || len(met) < len(may)); seed++ {
		s := run(seed)
		if met[s] = true; all && !may[s] {
			return fmt.Errorf("the order of seed %d says %q, which no run of the meaning does: %v", seed, s, may)
		}
	}
	for s := range may {
		if !met[s] {
			return fmt.Errorf("in %d orders none says %q, which the meaning allows; those say %v", seeds, s, met)
		}
	}
	return nil
}

const ordersOf = `use go/fmt

`

// the programs, one for each thing §4 says of an order
var orderPrograms = []struct{ law, src string }{
	{"the order between two is kept", `
fn p() () receive Int { receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }
export fn main() () receive Bool { x = start(p()); watch(x, true); send(x, 1); send(x, 2); send(x, 3); receive { _ -> () } }`},
	{"a message does not overtake what caused it", `
fn q(to ∈ Address(Int)) () receive Bool { receive { _ -> send(to, 2) } }
export fn main() () receive Int { y = start(q(self)); send(self, 1); send(y, true); receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }`},
	{"nor what caused what caused it", `
fn q(to ∈ Address(Int), on ∈ Address(Bool)) () receive Bool { receive { _ -> { send(to, 2); send(on, true) } } }
fn r(to ∈ Address(Int)) () receive Bool { receive { _ -> send(to, 3) } }
export fn main() () receive Int { z = start(r(self)); y = start(q(self, z)); send(self, 1); send(y, true); receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }`},
	{"nor does what a process begun after it sends", `
fn q(to ∈ Address(Int)) () { send(to, 2) }
export fn main() () receive Int { send(self, 1); ignore(start(q(self))); receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }`},
	{"a death is told after all the dead one sent", `
fn q(to ∈ Address(Int)) () receive Bool { receive { _ -> { send(to, 1); send(to, 2) } } }
export fn main() () receive Int { y = start(q(self)); watch(y, 3); send(y, true); receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }`},
	{"and so to who watches it after it", `
fn q(to ∈ Address(Int)) () { send(to, 1) }
export fn main() () receive Int { y = start(q(self)); watch(y, 2); watch(y, 3); receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }`},
	{"an end is one step, so what comes of telling one is after what it tells another", `
fn q() () receive Bool { receive { _ -> () } }
fn r(to ∈ Address(Int), y ∈ Address(Bool)) () receive Bool { watch(y, true); send(to, 0); receive { _ -> send(to, 2) } }
export fn main() () receive Int {
    y = start(q()); watch(y, 1); ignore(start(r(self, y)))
    receive { n -> fmt.Println(n) }
    send(y, true)
    receive { n -> fmt.Println(n) }
    receive { n -> fmt.Println(n) }
}`},
	{"two senders are in any order", `
fn q(to ∈ Address(Int), n ∈ 0..9) () { send(to, n) }
export fn main() () receive Int { ignore(start(q(self, 1))); ignore(start(q(self, 2))); receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }`},
	{"what two do on the outside is in any order, of each its own", `
fn q(n ∈ 0..9) () { fmt.Println(n); fmt.Println(n + 1) }
export fn main() () receive Bool { x = start(q(1)); watch(x, true); fmt.Println(5); fmt.Println(6); receive { _ -> () } }`},
	{"main ends when it does", `
fn q(n ∈ 0..9) () { fmt.Println(n) }
export fn main() { ignore(start(q(1))); fmt.Println(5) }`},
	{"what no arm takes waits, and is taken in the order it came", `
set M = 'a(0..9) ∪ 'b
fn q(to ∈ Address(M), n ∈ 0..9) () { send(to, 'a(n)); send(to, 'b) }
export fn main() () receive M {
    ignore(start(q(self, 1))); ignore(start(q(self, 2)))
    receive { 'b -> fmt.Println(0) }
    receive { 'a(n) -> fmt.Println(n) }
    receive { 'a(n) -> fmt.Println(n) }
}`},
	{"what is sent to who has ended is lost", `
fn p() () receive Int { receive { n -> fmt.Println(n) } }
export fn main() () receive Bool { x = start(p()); watch(x, true); send(x, 1); send(x, 2); receive { _ -> () }; send(x, 3) }`},
	// no one order of the four sendings is behind both: each queue in the order it was sent to would never say 24 and 13 together
	{"two who each hear two, crosswise", `
fn both(a ∈ Address(0..9), b ∈ Address(0..9), n ∈ 0..9, m ∈ 0..9) () { send(a, n); send(b, m) }
fn first(to ∈ Address(Int), k ∈ 0..90) () receive 0..9 { receive { n -> send(to, k + n) } }
export fn main() () receive Int {
    x = start(first(self, 10)); y = start(first(self, 20))
    ignore(start(both(x, y, 1, 2))); ignore(start(both(y, x, 3, 4)))
    a = receive { n -> n }
    b = receive { n -> n }
    fmt.Println(a % 100, b % 100)
}`},
	{"of those for later the one due first arrives first", `
export fn main() () receive Int { send(self, 1, 10); send(self, 2, 10); send(self, 3, 20); receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }`},
	{"no time is now", `
export fn main() () receive Int { send(self, 1, 0); send(self, 2); receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }`},
	{"one for later is in no order with one for now", `
export fn main() () receive Int { send(self, 1, 10); send(self, 2); receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }`},
	{"nor with one for another", `
fn q(to ∈ Address(Int)) () receive Bool { receive { _ -> send(to, 1) } }
export fn main() () receive Int { y = start(q(self)); send(y, true, 10); send(self, 2, 20); receive { n -> fmt.Println(n) }; receive { n -> fmt.Println(n) } }`},
}

// AN ORDER DRAWN IS ONE THE MEANING ALLOWS, AND EACH THAT IT ALLOWS IS DRAWN (ADR 0301 item 4): every run of §4 is had by the interpreter, one after another, and what the program made to draw its order says is asked to be the same set.
func TestAnOrderDrawnIsOneTheMeaningAllows(t *testing.T) {
	planted.Beside(t)
	may := make([]map[string]bool, len(orderPrograms))
	try := func(i int) error {
		all := may[i] != nil
		if !all {
			may[i], all = every(t, ordersOf+orderPrograms[i].src, 8000)
			t.Logf("%s: %d answers, all of them %v", orderPrograms[i].law, len(may[i]), all)
		}
		return allowed(drawnBy(t, ordersOf+orderPrograms[i].src), may[i], all, 4000)
	}
	for i, p := range orderPrograms {
		if err := try(i); err != nil {
			t.Errorf("%s: %v", p.law, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range []struct {
		plant *bool
		laws  []int
	}{{&ir.PlantSenderUnordered, []int{0, 1}}, {&ir.PlantCauseOvertaken, []int{1, 2}}, {&ir.PlantDeathToldEarly, []int{4}}, {&ir.PlantEndInSteps, []int{6}}, {&ir.PlantNeverStopped, []int{8, 9}}, {&ir.PlantTimesUnordered, []int{13}}, {&ir.PlantNoTimeIsATime, []int{14}}} {
		*f.plant = true
		for _, i := range f.laws {
			if try(i) == nil {
				t.Errorf("planted, and nothing is said of: %s", orderPrograms[i].law)
			}
		}
		*f.plant = false
	}
	ir.PlantOutsideWithNext = true
	defer func() { ir.PlantOutsideWithNext = false }()
	may[8] = nil
	if try(8) == nil {
		t.Error("planted in the interpreter, what is done on the outside is with what follows, and nothing is said")
	}
}

// AND SO OF PROGRAMS DRAWN: three processes that each say, send and take a few numbers, those of them with few enough runs for all to be had.
func TestOrdersOfProgramsDrawn(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	held, answers := 0, 0
	for n := 0; n < 80 && held < 12; n++ {
		src := orderedAnyhow(r)
		may, all := every(t, src, 1500)
		if !all {
			continue
		}
		held++
		answers = max(answers, len(may))
		if err := allowed(drawnBy(t, src), may, true, 40000); err != nil {
			t.Errorf("%v\n%s", err, src)
		}
	}
	t.Logf("%d programs, the most answers of one %d", held, answers)
	if held < 4 || answers < 2 {
		t.Errorf("%d programs held, of %d answers at most: the search sees nothing", held, answers)
	}
}

func orderedAnyhow(r *rand.Rand) string {
	var b strings.Builder
	b.WriteString(ordersOf)
	say := 0
	steps := func(n int, knows []string) {
		for range n {
			say++
			switch k := r.Intn(5); {
			case k < 3 && len(knows) > 0:
				fmt.Fprintf(&b, "    send(%s, %d)\n", knows[r.Intn(len(knows))], say)
			case k == 3:
				b.WriteString("    receive { n -> fmt.Println(n) }\n")
			default:
				fmt.Fprintf(&b, "    fmt.Println(%d)\n", say)
			}
		}
	}
	b.WriteString("fn p(m ∈ Address(Int)) () receive Int {\n")
	steps(1+r.Intn(3), []string{"m", "m", "self"})
	b.WriteString("}\nfn q(m ∈ Address(Int), a ∈ Address(Int)) () receive Int {\n")
	steps(1+r.Intn(3), []string{"m", "a", "a"})
	b.WriteString("}\nexport fn main() () receive Int {\n    a = start(p(self))\n")
	steps(r.Intn(2), []string{"a"})
	b.WriteString("    b = start(q(self, a))\n")
	if r.Intn(2) == 0 {
		b.WriteString("    watch(a, 0)\n")
	}
	steps(r.Intn(3), []string{"a", "b"})
	b.WriteString("    receive { n -> fmt.Println(n) }\n    ignore(b)\n}\n")
	return b.String()
}
