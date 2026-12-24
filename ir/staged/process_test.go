package staged

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// processes is a program's functions by their definitions' names, decided.
func processes(t *testing.T, src string) map[string]*ir.Func {
	t.Helper()
	_, err := staged(t, "go", src)
	var u *eval.Unlowered
	if !errors.As(err, &u) {
		t.Fatalf("no program of processes: %v", err)
	}
	fs := map[string]*ir.Func{}
	for _, x := range u.Units {
		fs[x.Local] = x.Func
	}
	return fs
}

// runs are the outputs of a program's runs, each chooser one, and how often each was met.
func runs(t *testing.T, src string, n int) map[string]int {
	t.Helper()
	fs, out := processes(t, src), map[string]int{}
	for seed := range n {
		r := rand.New(rand.NewSource(int64(seed)))
		var said []string
		w := &ir.Processes{Funcs: fs, Main: "main", Pick: r.Intn, Limit: 20000, Say: func(_ string, args []*big.Int) {
			said = append(said, strings.Trim(fmt.Sprint(args), "[]"))
		}}
		if err := w.Run(); err != nil {
			said = append(said, err.Error())
		}
		out[strings.Join(said, "; ")]++
	}
	return out
}

func only(t *testing.T, what string, got map[string]int, want ...string) {
	t.Helper()
	for g, n := range got {
		if !slices.Contains(want, g) {
			t.Errorf("%s: %d runs say %q, and what may be said is %q", what, n, g, want)
		}
	}
	for _, w := range want {
		if got[w] == 0 {
			t.Errorf("%s: no run of %v says %q", what, got, w)
		}
	}
}

const count = `use go/fmt

set ToCount = 'add(0..100) ∪ 'ask(Address(Int))

fn count() () receive ToCount {
    loop n = 0 {
        else -> receive {
            'add(k)    -> again((n + k) % 1000)
            'ask(from) -> { send(from, n); again(n) }
        }
    }
}
`

// A WORLD OF PROCESSES (spec/processes.md §4) run on the IR: the order between two is kept, a message no arm takes waits, and between several senders every order is some run's.
func TestAWorldOfProcesses(t *testing.T) {
	planted.Beside(t)
	only(t, "one sender's order is kept", runs(t, count+`
export fn main() () receive Int {
    c = start(count())
    send(c, 'add(3)); send(c, 'add(4)); send(c, 'ask(self))
    receive { n -> fmt.Println(n) }
}
`, 200), "7")
	only(t, "two senders are in any order", runs(t, count+`
fn other(c ∈ Address(ToCount), done ∈ Address(Int)) () { send(c, 'add(10)); send(done, 0) }

export fn main() () receive Int {
    c = start(count())
    ignore(start(other(c, self)))
    send(c, 'add(3)); send(c, 'ask(self))
    receive { n -> fmt.Println(n) }
}
`, 200), "3", "13", "0")
	const outOfOrder = `use go/fmt

set Msg = 'one(Int) ∪ 'two(Int) ∪ 'done(Address(Int))

fn p() () receive Msg {
    a = receive { 'one(n) -> n % 10 }
    b = receive { 'two(n) -> n % 10 }
    receive { 'done(to) -> { send(to, a); send(to, b) } }
}

export fn main() () receive Int {
    c = start(p())
    send(c, 'done(self)); send(c, 'two(2)); send(c, 'one(1))
    a = receive { n -> n }
    b = receive { n -> n }
    fmt.Println(a, b)
}
`
	only(t, "what no arm takes waits", runs(t, outOfOrder, 200), "1 2")
	only(t, "nobody answers", runs(t, count+`
export fn main() () receive Int {
    c = start(count())
    send(c, 'add(3))
    receive { n -> fmt.Println(n) }
}
`, 20), "nothing can happen: every process waits for a message, and none is on its way")
	if !planted.Due(t) {
		return
	}
	ir.PlantPassForgets = true
	defer func() { ir.PlantPassForgets = false }()
	if got := runs(t, outOfOrder, 20); got["1 2"] == 20 {
		t.Error("planted: a message no arm took was lost, and every run found it")
	}
}

// refused asks that src is refused saying want, or decided where want is "".
func refused(t *testing.T, what, src, want string) {
	t.Helper()
	_, err := staged(t, "go", src)
	var u *eval.Unlowered
	if ok := errors.As(err, &u); want == "" && !ok || want != "" && (err == nil || ok || !strings.Contains(err.Error(), want)) {
		t.Errorf("%s: want %q, got %v", what, want, err)
	}
}

// WHO TAKES MESSAGES (spec/processes.md §3): a header says what its function's process takes, a call of one is under the same clause or begins a process, and what is begun answers nobody.
func TestWhoTakesMessages(t *testing.T) {
	planted.Beside(t)
	const wait = "fn wait() () receive Int { receive { n -> () } }\n"
	const other = wait + "export fn main() () receive 0..9 { wait(); receive { n -> () } }"
	refused(t, "with no clause", "export fn main() { receive { n -> () } }", "whose header does not say what its process takes")
	refused(t, "called where another set is taken", other, "wait takes messages of Int, and is called in main, which takes 0..9")
	refused(t, "called where none is", wait+"export fn main() { wait() }", "called in main, which takes none")
	refused(t, "called under its own clause", wait+"export fn main() () receive Int { ignore(start(wait())); wait() }", "")
	refused(t, "begun, one that answers", "fn three() (Int) { 3 }\nexport fn main() { ignore(start(three())) }", "a process answers nobody")
	refused(t, "begun, no call", wait+"export fn main() { ignore(start(wait)) }", "is given a call of a definition")
	refused(t, "a parameter named self", "fn w(self ∈ Int) () receive Int { () }\nexport fn main() { ignore(start(w(3))) }", "the parameter self")
	refused(t, "with an else", "export fn main() () receive Int { receive { 3 -> (); else -> () } }", "a `receive` has no `else`")
	if _, err := staged(t, "go", "fn start(n ∈ 0..9) (Int) { n + 1 }\nexport fn main() { ignore(start(3)) }"); err != nil {
		t.Errorf("a program's own start: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantClauseUnasked = true
	defer func() { core.PlantClauseUnasked = false }()
	if _, err := staged(t, "go", other); err != nil && strings.Contains(err.Error(), "wait takes messages") {
		t.Error("planted: nobody is asked, and it is refused as before")
	}
}

// AN ADDRESS IS CONTRAVARIANT (§2): who takes all of N takes all of M ⊆ N, so its address goes where fewer are sent, and no other way.
func TestAnAddressIsContravariant(t *testing.T) {
	planted.Beside(t)
	src := func(takes, sends string) string {
		return "fn sink() () receive " + takes + " { receive { n -> () } }\nfn relay(to ∈ Address(" + sends + ")) () { send(to, 3) }\nexport fn main() { relay(start(sink())) }"
	}
	refused(t, "fewer sent than taken", src("0..100", "0..9"), "")
	refused(t, "more sent than taken", src("0..9", "0..100"), "Address(0..9), but Address(0..100) is required here")
	refused(t, "every integer sent", src("0..9", "Int"), "Address(0..9), but Address(Int) is required here")
	refused(t, "what is sent owes the set", "fn sink() () receive 0..9 { receive { n -> () } }\nexport fn main() { send(start(sink()), 10) }", "0..9, and a call passes 10")
	if !planted.Due(t) {
		return
	}
	emit.PlantAddressCovariant = true
	defer func() { emit.PlantAddressCovariant = false }()
	refused(t, "planted, the other way round", src("0..9", "0..100"), "")
}

const peers = `use go/fmt

set Peer = 'hello(Address(Peer)) ∪ 'bye(0..9)

fn talk() () receive Peer {
    receive { 'hello(who) -> send(who, 'bye(3)) }
}

export fn main() () receive Peer {
    send(start(talk()), 'hello(self))
    receive { 'bye(n) -> fmt.Println(n) }
}
`

const boss = `use go/fmt

set ToBoss = 'ready(Address(ToWorker)) ∪ 'sum(0..100)
set ToWorker = 'add(0..50, 0..50, Address(ToBoss)) ∪ 'stop

fn worker(boss ∈ Address(ToBoss)) () receive ToWorker {
    send(boss, 'ready(self))
    receive { 'add(a, b, to) -> send(to, 'sum(a + b)); 'stop -> () }
}

export fn main() () receive ToBoss {
    ignore(start(worker(self)))
    receive { 'ready(w) -> send(w, 'add(3, 4, self)) }
    receive { 'sum(n) -> fmt.Println(n) }
}
`

// A SET NAMES ITSELF THROUGH AN ADDRESS, AND IN NO OTHER WAY (§2): an address is a name, made of none of the elements it may be sent. Two sets name each other so, in either order.
func TestASetNamesItselfThroughAnAddress(t *testing.T) {
	planted.Beside(t)
	only(t, "itself", runs(t, peers, 20), "3")
	only(t, "two, each the other", runs(t, boss, 50), "7")
	refused(t, "of its own elements", "set T = 'node(T) ∪ 'leaf\n"+peers, "defined by itself")
	refused(t, "in a pair of its own", "set T = 'node(T, Int) ∪ 'leaf\n"+peers, "contains itself")
	refused(t, "one sent to who takes the other", strings.Replace(boss, "send(w, 'add(3, 4, self))", "send(w, 'sum(3))", 1), "is a value of ToBoss, but ToWorker is required")
	if !planted.Due(t) {
		return
	}
	core.PlantAddressCarries = true
	defer func() { core.PlantAddressCarries = false }()
	refused(t, "planted, an address made of them", peers, "contains itself")
}

// WHAT CROSSES IS WHAT TWO MAY HOLD AT ONCE (§2, ADR 0267), asked of a message and of what a process is begun with.
func TestWhatCrossesIsShared(t *testing.T) {
	planted.Beside(t)
	const buffer = `use go/bytes
fn p(b ∈ bytes.Buffer) () { () }
export fn main() { b = bytes.NewBufferString("a"); ignore(start(p(b))) }
`
	refused(t, "begun with a buffer of Go's", buffer, "start gives another process a value, `go/bytes`.Buffer")
	refused(t, "a message holding one", `use go/bytes
set M = 'b(bytes.Buffer) ∪ 'no
fn p() () receive M { receive { 'b(x) -> (); 'no -> () } }
export fn main() { b = bytes.NewBufferString("a"); send(start(p()), 'b(b)) }
`, "send gives another process a value, `go/bytes`.Buffer")
	refused(t, "a table and a text", `use go/fmt
fn p(b ∈ Array(0..9), s ∈ String) () { fmt.Println(s) }
export fn main() { a = array { k : k ∈ 0..9 }; ignore(start(p(a, "x"))) }
`, "")
	refused(t, "a place of who begins it", `fn p(b ∈ Array(Int) inout) () { b[0] := 1 }
export fn main() { var b := array { 0, 0 }; ignore(start(p(b))) }
`, "is a place of the program that starts it")
	if !planted.Due(t) {
		return
	}
	ir.PlantCrossesUnasked = true
	defer func() { ir.PlantCrossesUnasked = false }()
	refused(t, "planted, anything", buffer, "")
}

const watched = `use go/fmt

set Msg = 'ended(Ending) ∪ 'done ∪ 'said(0..9)

fn work(n ∈ 0..9, to ∈ Address(Msg)) () { send(to, 'said(n)); if n == 3 { abandon("three") } else { () } }

export fn main() () receive Msg {
    w = start(work(N, self))
    watch(w, HOW)
    receive { 'said(n) -> fmt.Println(n) }
    receive {
        'ended('finished) -> fmt.Println(10)
        'ended('crashed)  -> fmt.Println(11)
        'done -> fmt.Println(12)
    }
}
`

// A PROCESS IS WATCHED (§4, ADR 0273): its end is told once, how it ended with it, after all it had sent, and whether it had ended when it was asked or not.
func TestAProcessIsWatched(t *testing.T) {
	planted.Beside(t)
	at := func(n, how string) string { return strings.NewReplacer("N,", n+",", "HOW", how).Replace(watched) }
	only(t, "finished", runs(t, at("4", "'ended"), 100), "4; 10")
	only(t, "crashed", runs(t, at("3", "'ended"), 100), "3; 11")
	only(t, "a message that does not say how", runs(t, at("3", "'done"), 100), "3; 12")
	only(t, "a function of how", runs(t, at("3", "fn(e) { 'ended(e) }"), 100), "3; 11")
	does := at("3", "fn(e) { fmt.Println(5); 'ended(e) }")
	refused(t, "a function that does something", does, "so it does nothing else: `go/fmt`.Println is a call that does")
	if !planted.Due(t) {
		return
	}
	eval.PlantWatchDoes = true
	defer func() { eval.PlantWatchDoes = false }()
	refused(t, "planted, one that does", does, "")
}

// A PROGRAM OF PROCESSES IS DECIDED, AND IS NO PROGRAM OF A TARGET'S YET: the operations are calls of no host, so nothing is printed of one.
func TestAProgramOfProcessesIsDecided(t *testing.T) {
	planted.Beside(t)
	refused(t, "decided", peers, "")
	if !planted.Due(t) {
		return
	}
	eval.PlantProcessesPrinted = true
	defer func() { eval.PlantProcessesPrinted = false }()
	if fs, err := staged(t, "go", peers); err != nil || !strings.HasPrefix(strings.Join(calls(fs), " "), "#") {
		t.Errorf("planted: a printer is given %v, %v", calls(fs), err)
	}
}

// WHAT MUST END IS A STEP (§5): a loop round a `receive` runs for ever and each of its rounds ends; one that may go round with none is not proven to.
func TestAProcesssStepEnds(t *testing.T) {
	planted.Beside(t)
	ends := func(src string) (n, of int) {
		t.Helper()
		_, err := staged(t, "go", src)
		var u *eval.Unlowered
		if !errors.As(err, &u) {
			t.Fatal(err)
		}
		for _, x := range u.Units {
			n, of = n+x.Leg.Halts, of+x.Leg.Loops
		}
		return n, of
	}
	const server = "fn p() () receive 0..9 { loop n = 0 { else -> receive { k -> again((n + k) % 10) } } }\nexport fn main() { ignore(start(p())) }"
	const spins = "fn p() () receive 0..9 { loop n = 0 { n == 3 -> again(n); else -> receive { k -> again((n + k) % 10) } } }\nexport fn main() { ignore(start(p())) }"
	if n, of := ends(server); n != 1 || of != 1 {
		t.Errorf("a loop round a receive: %d of %d", n, of)
	}
	if n, of := ends(spins); n != 0 || of != 1 {
		t.Errorf("one that may go round with none: %d of %d", n, of)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantAnyRoundAStep = true
	defer func() { ir.PlantAnyRoundAStep = false }()
	if n, _ := ends(spins); n != 1 {
		t.Error("planted: every round is a step, and the one that spins is proven all the same")
	}
}
