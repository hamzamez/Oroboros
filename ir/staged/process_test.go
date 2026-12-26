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
	"github.com/hamzamez/oroboros/ir/judge"
	"github.com/hamzamez/oroboros/planted"
)

// a program of processes is left as it is decided, for its runs to be its meaning's
func init() { eval.NoSchedule = true }

// processes is a program's functions by their definitions' names, decided.
func processes(t *testing.T, src string) (*emit.Target, *eval.Unlowered, map[string]*ir.Func) {
	t.Helper()
	var tg *emit.Target
	_, err := staged(t, "go", src, func(g *emit.Target) func() { tg = g; return func() {} })
	var u *eval.Unlowered
	if !errors.As(err, &u) {
		t.Fatalf("no program of processes: %v", err)
	}
	fs := map[string]*ir.Func{}
	for _, x := range u.Units {
		fs[x.Def()] = x.Func
	}
	return tg, u, fs
}

// runs are the outputs of a program's runs, each chooser one, and how often each was met. What it is made into (ir/schedule.go) runs one way, which is one of them.
func runs(t *testing.T, src string, n int) map[string]int {
	t.Helper()
	tg, u, fs := processes(t, src)
	out := map[string]int{}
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
	if one := lowered(t, tg, u, fs); out[one] == 0 && !ir.PlantPassForgets {
		t.Errorf("made into one function it says %q, and its runs say %v", one, out)
	}
	return out
}

// lowered is what the one function a program of processes is made into says.
func lowered(t *testing.T, tg *emit.Target, u *eval.Unlowered, fs map[string]*ir.Func) string {
	t.Helper()
	if err := u.ToP(tg); err != nil {
		t.Fatal(err)
	}
	f, err := ir.Schedule(tg, fs, "main")
	if err != nil {
		t.Fatal(err)
	}
	var said []string
	if err := ir.RunOne(f, 1<<20, func(_ string, args []*big.Int) {
		said = append(said, strings.Trim(fmt.Sprint(args), "[]"))
	}); err != nil {
		said = append(said, err.Error())
	}
	return strings.Join(said, "; ")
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
	refused(t, "begun, no call", wait+"export fn main() { ignore(start(wait)) }", "is given a call of a definition or of a function")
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

// A FUNCTION THE HOST KEEPS CAN SEND, AND NO MORE (ADR 0287): it is outside every process, so what touches the table of them is refused there. One the host calls during the call, one after
// another, is on the process's own thread and does what the process may.
func TestWhatIsDoneOutsideAProcess(t *testing.T) {
	planted.Beside(t)
	const timer = `use go/time
use go/fmt
set M = 'tick ∪ 'no
export fn main() () receive M { me = self; ignore(time.AfterFunc(1000, fn() { BODY })); receive { 'tick -> fmt.Println(1); 'no -> () } }
`
	with := func(body string) string { return strings.Replace(timer, "BODY", body, 1) }
	why := "in a function the host calls later, or on another thread"
	refused(t, "a timer's", with("send(me, 'tick)"), "")
	refused(t, "for later, from there", with("send(me, 'tick, 5)"), "`send(a, m, ms)` "+why)
	refused(t, "one of another set", with("send(me, 'tock)"), "'tock")
	refused(t, "a buffer of Go's", "use go/bytes\nuse go/time\nset M = 'b(bytes.Buffer) ∪ 'no\nexport fn main() () receive M { me = self; ignore(time.AfterFunc(1000, fn() { send(me, 'b(bytes.NewBufferString(\"a\"))) })); receive { 'no -> () } }",
		"send gives another process a value, `go/bytes`.Buffer")
	refused(t, "a process begun there", strings.Replace(with("ignore(start(p(me)))"), "export", "fn p(to ∈ Address(M)) () { send(to, 'tick) }\nexport", 1), "`start` "+why)
	refused(t, "during the call, in turn", `use go
use go/fmt
use go/sync
use go/sync/Map
set M = 'k(0..9) ∪ 'no
export fn main() () receive M {
    me = self
    m = sync.newMap()
    ignore(Map.Store(m, 1, 2))
    ignore(Map.Range(m, fn(k, v) { send(me, 'no); true }))
    receive { 'k(n) -> fmt.Println(n); 'no -> fmt.Println(0) }
}
`, "")
	if !planted.Due(t) {
		return
	}
	ir.PlantOutsideSends = true
	defer func() { ir.PlantOutsideSends = false }()
	refused(t, "planted, for later", with("send(me, 'tick, 5)"), "")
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

// A PROGRAM OF PROCESSES IS MADE INTO ONE FUNCTION (docs/lowering-research.md §4), whose run is one of the program's: runs asks it of every program of this file. Here are those that lean on what it
// keeps: messages left and taken in the order they came, a lock whose users wait, a process that keeps a table and a text, a row used again by another, and a process watched after it has ended.
func TestAProgramOfProcessesRuns(t *testing.T) {
	planted.Beside(t)
	for what, x := range lean {
		only(t, what, runs(t, "use go/fmt\n"+x.src, 60), x.says...)
	}
	if !planted.Due(t) {
		return
	}
	for name, p := range map[string]*bool{"PlantLeftLost": &ir.PlantLeftLost} {
		func() {
			*p = true
			defer func() { *p = false }()
			tg, u, fs := processes(t, "use go/fmt\n"+lean["left"].src)
			if got := lowered(t, tg, u, fs); got == lean["left"].says[0] {
				t.Errorf("planted, %s: it still says %q", name, got)
			}
		}()
	}
}

var lean = map[string]struct {
	src  string
	says []string
}{
	"left": {`set M = 'a(0..999) ∪ 'b(0..999) ∪ 'c
export fn main() () receive M {
    loop i = 0 { i == 3 -> (); else -> { send(self, 'a(i)); send(self, 'b(10 * i)); again(i + 1) } }
    send(self, 'c)
    receive { 'c -> fmt.Println(99) }
    loop i = 0 { i == 3 -> (); else -> { receive { 'b(n) -> fmt.Println(n) }; again(i + 1) } }
    loop i = 0 { i == 3 -> (); else -> { receive { 'a(n) -> fmt.Println(n) }; again(i + 1) } }
}
`, []string{"99; 0; 10; 20; 0; 1; 2"}},
	"lock": {`set ToLock = 'take(Address(ToUser)) ∪ 'give
set ToUser = 'yours ∪ 'no
fn lock(n ∈ 0..100) () receive ToLock {
    loop i = n {
        i == 0 -> ()
        else -> {
            receive { 'take(u) -> send(u, 'yours) }
            receive { 'give -> () }
            again(i - 1)
        }
    }
}
fn user(l ∈ Address(ToLock), boss ∈ Address(0..9)) () receive ToUser {
    send(l, 'take(self))
    receive { 'yours -> { send(boss, 1); send(boss, 2) } }
    send(l, 'give)
}
export fn main() () receive 0..9 {
    l = start(lock(3))
    loop i = 0 { i == 3 -> (); else -> { ignore(start(user(l, self))); again(i + 1) } }
    loop i = 0, s = 0 { i == 6 -> fmt.Println(s); else -> { n = receive { n -> n }; again(i + 1, (s + n) % 100) } }
}
`, []string{"9"}},
	"table": {`set M = 'put(Array(0..255), String) ∪ 'end(Address(Int))
fn keeper(t ∈ Array(0..255), s ∈ String) () receive M {
    loop u = t, w = s {
        receive {
            'put(a, b) -> again(a, b)
            'end(to) -> { fmt.Println(len(u), if len(u) > 0 { u[0] } else { 0 }); send(to, 5) }
        }
    }
}
export fn main() () receive Int {
    p = start(keeper(array { 1, 2 }, "a"))
    send(p, 'put(array { 7, 8, 9 }, "b"))
    send(p, 'end(self))
    receive { n -> fmt.Println(n) }
}
`, []string{"3 7; 5"}},
	"again": {`fn one(k ∈ 0..1000, boss ∈ Address(0..1000)) () { send(boss, k) }
export fn main() () receive 0..1000 {
    loop i = 0, s = 0 {
        i == 5 -> fmt.Println(s)
        else -> {
            ignore(start(one(i, self))); ignore(start(one(1, self)))
            a = receive { k -> k }
            b = receive { k -> k }
            again(i + 1, (s + a + b) % 100000)
        }
    }
}
`, []string{"15"}},
	"two buffers": {`fn p(to ∈ Address(0..99)) () receive 0..9 {
    var b := array { 0 : _ ∈ 0..9 }
    var m := array { 0 : _ ∈ 0..2 }
    loop i = 0 {
        i == 5 -> { t = b; send(to, t[3] + t[4]); u = m; send(to, u[0]) }
        else -> { k = receive { n -> n }; b[k] := k + 1; m[k % 3] := k; again(i + 1) }
    }
}
export fn main() () receive 0..99 {
    a = start(p(self))
    loop i = 0 { i == 5 -> (); else -> { send(a, i); again(i + 1) } }
    x = receive { n -> n }
    y = receive { n -> n }
    fmt.Println(x, y)
}
`, []string{"9 3"}},
	"ended before it is watched": {`set M = 'ended(Ending) ∪ 'said
fn work(n ∈ 0..9, boss ∈ Address(M)) () { send(boss, 'said); if n == 3 { abandon("three") } else { () } }
fn how(e ∈ Ending) (0..9) { case e { 'finished -> 1; 'crashed -> 2 } }
export fn main() () receive M {
    p = start(work(3, self))
    q = start(work(4, self))
    receive { 'said -> () }
    receive { 'said -> () }
    watch(p, 'ended)
    a = receive { 'ended(e) -> how(e) }
    watch(q, 'ended)
    b = receive { 'ended(e) -> how(e) }
    fmt.Println(a, b)
}
`, []string{"2 1"}},
}

// A PROCESS IS CUT WHERE IT WAITS (lowering-research §2): what is needed after is kept, each name in a place of its own, and a piece that only goes to another is none.
func TestAProcessIsCut(t *testing.T) {
	planted.Beside(t)
	const src = `use go/fmt
fn p(to ∈ Address(0..9)) () receive 0..9 {
    a = receive { n -> n }
    b = receive { n -> n }
    if a < b { c = receive { n -> n }; send(to, c) } else { () }
    send(to, a); send(to, b)
    loop i = 0 { // what follows the choice only goes round again
        i == 3 -> ()
        else -> { if i == 1 { d = receive { n -> n }; send(to, d) } else { () }; again(i + 1) }
    }
}
export fn main() () receive 0..9 {
    q = start(p(self))
    send(q, 3); send(q, 5); send(q, 7); send(q, 8)
    x = receive { n -> n }
    y = receive { n -> n }
    z = receive { n -> n }
    w = receive { n -> n }
    fmt.Println(x, y, z, w)
}
`
	size := func() (n int, says string) {
		tg, u, fs := processes(t, src)
		if err := u.ToP(tg); err != nil {
			t.Fatal(err)
		}
		f, err := ir.Schedule(tg, fs, "main")
		if err != nil {
			t.Fatal(err)
		}
		f.Walk(func(r *ir.Region) { n += len(r.Stmts) })
		return n, lowered(t, tg, u, fs)
	}
	n, says := size()
	if says != "7 3 5 8" {
		t.Errorf("says %q", says)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantSlotsShared = true
	_, shared := size()
	ir.PlantSlotsShared = false
	if shared == says {
		t.Error("planted: two names in one place, and the answer stands")
	}
	ir.PlantEntriesKept = true
	kept, same := size()
	ir.PlantEntriesKept = false
	if kept <= n || same != says {
		t.Errorf("planted: every entry its own piece, %d statements where there were %d, and it says %q", kept, n, same)
	}
}

// AN ADDRESS READ BACK out of a table or a map is of the set of those put in it, and one table holds those of one set.
func TestAnAddressInATable(t *testing.T) {
	planted.Beside(t)
	const head = `use go/fmt
fn echo(to ∈ Address(0..99)) () receive 0..9 { receive { n -> send(to, n * 2) } }
export fn main() () receive 0..99 {
    a = start(echo(self)); b = start(echo(self))
`
	const tail = `
    x = receive { n -> n }
    y = receive { n -> n }
    fmt.Println(x + y)
}
`
	const inMap = head + `    var m := map(5)
    m[0] := a
    m[1] := b
    loop i = 0 { i == 2 -> (); else -> { case m[i] { 'some(p) -> send(p, i + 1); 'none -> () }; again(i + 1) } }` + tail
	only(t, "a buffer", runs(t, head+`    var m := array { a, a }
    m[1] := b
    loop i = 0 { i == 2 -> (); else -> { send(m[i], i + 1); again(i + 1) } }`+tail, 20), "6")
	only(t, "a table", runs(t, head+`    t = array { a, b }
    loop i = 0 { i == 2 -> (); else -> { send(t[i], i + 1); again(i + 1) } }`+tail, 20), "6")
	const round = head + `    c = loop i = 0, p = b { i == 2 -> p; else -> { send(p, 3); again(i + 1, a) } }
    ignore(c)` + tail
	only(t, "a loop's variable", runs(t, round, 20), "12")
	refused(t, "a loop's variable of two sets", strings.Replace(round, "again(i + 1, a)", "again(i + 1, self)", 1),
		"a loop's variable is a value, Address(0..9), and a back edge brings a value, Address(0..99): a value is of one sort")
	refused(t, "two sets in one", head+`    var m := map(5)
    m[0] := a
    m[1] := self
    ignore(len(m)); ignore(b)`+tail, "a map holds Address(0..9), and what is stored in it here is Address(0..99): it holds values of one set")
	if !planted.Due(t) {
		return
	}
	eval.PlantAddressSetForgotten = true
	defer func() { eval.PlantAddressSetForgotten = false }()
	refused(t, "planted, its set forgotten", inMap, "an address is required here")
}

// A NAME IS NEVER GIVEN TWICE: what is sent to a process that has ended is dropped, though its row is another's by then, and so when a row's names are all given and it is no one's again.
func TestANameIsNeverGivenTwice(t *testing.T) {
	const src = `use go/fmt
fn one(boss ∈ Address(0..9)) () receive 0..9 { receive { k -> send(boss, k) } }
export fn main() () receive 0..9 {
    old = start(one(self))
    send(old, 1)
    a = receive { k -> k }
    s = loop i = 0, s = a {
        i == 40 -> s
        else -> {
            p = start(one(self))
            send(old, 9) // nobody's
            send(p, 2)
            k = receive { k -> k }
            again(i + 1, (s + k) % 1000)
        }
    }
    fmt.Println(s)
}
`
	tg, u, fs := processes(t, src)
	if got := lowered(t, tg, u, fs); got != "81" {
		t.Errorf("says %q", got)
	}
	ir.RowBits, ir.NameEnd = 6, 1<<9-1 // eight names a row
	defer func() { ir.RowBits, ir.NameEnd = 0, 0 }()
	if got := lowered(t, tg, u, fs); got != "81" {
		t.Errorf("a row's names all given: says %q", got)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNamesRepeat = true
	defer func() { ir.PlantNamesRepeat = false }()
	if got := lowered(t, tg, u, fs); got == "81" {
		t.Error("planted: a name given twice, and nobody is told what was another's")
	}
}

// A PROCESS IS BEGUN WITH A FUNCTION (spec/processes.md §3): `start(e)` is e not computed, so what the new process has is what e's functions hold, each of the set it is handed to, and what they do is theirs. A supervisor is then a definition.
func TestASupervisorIsADefinition(t *testing.T) {
	planted.Beside(t)
	const keep = `use go/fmt
fn keep(most ∈ 0..9, child ∈ fn() ()) () receive Ending {
    watch(start(child()), fn(e) { e })
    loop n = 0 { receive { 'finished -> (); 'crashed -> { if n >= most { abandon("too often") } else { () }; watch(start(child()), fn(e) { e }); again(n + 1) } } }
}
fn work(n ∈ 0..100, to ∈ Address(Int)) () { send(to, n); if n > 3 { abandon("too large") } else { () } }
set Ask = 'ask(Address(Int)) ∪ 'stop
fn server(told ∈ Address(Address(Ask))) () receive Ask { send(told, self); receive { 'ask(a) -> send(a, 1); 'stop -> () } }
fn small(t ∈ Array(0..9), to ∈ Address(Int)) () { if len(t) > 1 { send(to, t[1]) } else { () } }
fn writes(b ∈ Array(0..9) inout) () { b[0] := 1 }
`
	says := func(what, body, want string) {
		t.Helper()
		only(t, what, runs(t, keep+"export fn main() () receive Int { p = self\n"+body+" }", 100), want)
	}
	const three = "receive { a -> receive { b -> receive { c -> { fmt.Println(a); fmt.Println(b); fmt.Println(c) } } } }"
	const one = "receive { a -> fmt.Println(a) }"
	says("a child that crashes is begun again", "ignore(start(keep(2, fn() { work(5, p) })))\n"+three, "5; 5; 5")
	says("a function that holds a number, a table and an address", "send(p, 4)\nreceive { n -> { t = array { k + 2 : k ∈ 0..4 }; if 0 <= n && n < 9 { m = n + 1; ignore(start(keep(1, fn() { small(t, p) }))) } else { () } } }\n"+one, "3")
	says("a function of the program's own", "f = fn(k) { work(k, p) }\nignore(start(f(2)))\n"+one, "2")
	in := func(body string) string { return keep + "export fn main() () receive Int { p = self\n" + body + " }" }
	refused(t, "what it holds is of the set it is handed to", in("receive { n -> ignore(start(keep(1, fn() { work(n, p) }))) }"), "a value held by the function given to keep is in 0..100")
	refused(t, "and by its name where it has one", in("receive { n -> { m = n + 1; ignore(start(keep(1, fn() { work(m, p) }))) } }"), "m, held by the function given to keep, is in 0..100")
	refused(t, "a cell", in("var c := 0\nignore(start(keep(1, fn() { work(c, p) })))"), "holds a `var` of the process that starts it")
	refused(t, "a buffer", in("var b := array { 1, 2 }\nignore(start(keep(1, fn() { writes(b) })))"), "holds a `var` of the process that starts it")
	refused(t, "a receive of its writer's", in("ignore(start(keep(1, fn() { receive { n -> () } })))"), "says `receive`, of the messages of the process that wrote it")
	refused(t, "a call under another clause, by the one it is given to", keep+"fn runs(f ∈ fn() ()) () { f() }\nexport fn main() () receive Int { p = start(keep(1, fn() { () }))\nrelay = self\nruns(fn() { keep(1, fn() { () }) }) }", "keep takes messages of Ending, and is called in")
	if !planted.Due(t) {
		return
	}
	defer func() { eval.PlantHeldOfNoSet, core.PlantClauseUnasked = false, false }()
	eval.PlantHeldOfNoSet = true
	if _, err := staged(t, "go", in("receive { n -> if 0 <= n && n < 50 { ignore(start(keep(1, fn() { work(n, p) }))) } else { () } }")); err == nil || !strings.Contains(err.Error(), "0..100") {
		t.Errorf("planted, what is held is of no set, and the new process does not know it: %v", err)
	}
	eval.PlantHeldOfNoSet = false
	core.PlantClauseUnasked = true
	if _, err := staged(t, "go", keep+"fn runs(f ∈ fn() ()) () { f() }\nexport fn main() () receive Int { runs(fn() { keep(1, fn() { () }) }) }"); err != nil && strings.Contains(err.Error(), "keep takes messages") {
		t.Errorf("planted, a call is asked its clause still: %v", err)
	}
}

// A PROCESS MAY BEGIN ANOTHER OF ITSELF: `start(f(x))` calls no f, so nothing is unfolded without end and ADR 0014's reason does not reach it. A call is refused as before, beside a start or through another's.
func TestAProcessBeginsAnotherOfItself(t *testing.T) {
	planted.Beside(t)
	const link = `use go/fmt
fn link(n ∈ 0..100, back ∈ Address(0..5050)) () receive 0..5050 {
    if n == 0 { send(back, 0) } else { ignore(start(link(n - 1, self))); receive { s -> if s + n <= 5050 { send(back, s + n) } else { () } } }
}
export fn main() () receive 0..5050 { ignore(start(link(100, self))); receive { s -> fmt.Println(s) } }
`
	only(t, "a chain", runs(t, link, 20), "5050")
	only(t, "each begins the other", runs(t, `use go/fmt
fn even(n ∈ 0..50, to ∈ Address(Bool)) () { if n == 0 { send(to, true) } else { ignore(start(odd(n - 1, to))) } }
fn odd(n ∈ 0..50, to ∈ Address(Bool)) () { if n == 0 { send(to, false) } else { ignore(start(even(n - 1, to))) } }
export fn main() () receive Bool { ignore(start(even(37, self))); receive { b -> if b { fmt.Println(1) } else { fmt.Println(0) } } }
`, 20), "0")
	refused(t, "a call beside a start", strings.Replace(link, "send(back, 0)", "link(0, back)", 1), "link is recursive")
	refused(t, "a call through what is begun with", `use go/fmt
fn up(n ∈ 0..9) (0..9) { ignore(start(say(up(n)))); n }
fn say(n ∈ 0..9) () { fmt.Println(n) }
export fn main() () { ignore(up(1)) }
`, "up")
	refused(t, "a function larger each time", `use go/fmt
fn more(f ∈ fn() ()) () { ignore(start(more(fn() { f(); f() }))) }
export fn main() () { ignore(start(more(fn() { fmt.Println(1) }))) }
`, "a larger function, and that another, without end")
	if !planted.Due(t) {
		return
	}
	core.PlantBegunIsCalled = true
	defer func() { core.PlantBegunIsCalled = false }()
	refused(t, "planted, what is begun is called", link, "link is recursive")
}

// A MESSAGE SENT FOR LATER (ADR 0286): in the world it arrives at some time, in order with no other; made into one function, in the order of the times and not before its own, two of one time as they were asked for.
func TestAMessageSentForLater(t *testing.T) {
	planted.Beside(t)
	const pre = "use go/fmt\nuse time\n"
	both := func(src string) (map[string]int, string) {
		tg, u, fs := processes(t, src)
		one := lowered(t, tg, u, fs)
		return runs(t, src, 100), one
	}
	// the k-th in (7k mod 11) hundredths of a second, so the k's come in the order of 7k mod 11
	const eleven = pre + "export fn main() () receive Int { me = self\nloop k = 0 { k >= 11 -> (); else -> { time.after(k * 7 % 11 * 10, me, k); again(k + 1) } }\nloop n = 0 { n >= 11 -> (); else -> { receive { k -> fmt.Println(k) }; again(n + 1) } } }"
	const order = "0; 8; 5; 2; 10; 7; 4; 1; 9; 6; 3"
	tg, u, fs := processes(t, eleven)
	if got := lowered(t, tg, u, fs); got != order {
		t.Errorf("eleven sent for later come as %s, want %s", got, order)
	}
	same := strings.Replace(eleven, "k * 7 % 11 * 10", "20", 1)
	const asked = "0; 1; 2; 3; 4; 5; 6; 7; 8; 9; 10"
	tg, u, fs = processes(t, same)
	if got := lowered(t, tg, u, fs); got != asked {
		t.Errorf("eleven for one moment come as %s, want as they were asked for", got)
	}
	const two = pre + "export fn main() () receive Int { me = self\ntime.after(50, me, 1); time.after(20, me, 2); receive { k -> fmt.Println(k) } }"
	in, one := both(two)
	only(t, "in the world either comes first", in, "1", "2")
	if one != "2" {
		t.Errorf("the sooner is not first: %s", one)
	}
	const parts = pre + "set M = 'late(0..9) ∪ 'said(String, Int) ∪ 'no\nexport fn main() () receive M { me = self\ntime.after(20, me, 'said(\"a\", 4)); time.after(10, me, 'late(7)); send(me, 'no)\n" +
		"receive { 'late(k) -> fmt.Println(k) }; receive { 'said(_, n) -> fmt.Println(n) }; receive { 'no -> fmt.Println(1) } }"
	in, one = both(parts)
	only(t, "what a message carries, and one left where it is meanwhile", in, "7; 4; 1")
	if one != "7; 4; 1" {
		t.Errorf("made into one function: %s", one)
	}
	const ever = pre + "export fn main() () receive 'tick ∪ 'no { me = self\ntime.after(1000, me, 'tick)\nloop n = 0 { receive { 'tick -> { time.after(1000, me, 'tick); fmt.Println(n); if n == 2 { () } else { again(n + 1) } } } } }"
	in, one = both(strings.Replace(strings.Replace(ever, "receive 'tick ∪ 'no", "receive M", 1), pre, pre+"set M = 'tick ∪ 'no\n", 1))
	only(t, "one that asks for the next", in, "0; 1; 2")
	if one != "0; 1; 2" {
		t.Errorf("one that asks for the next, made into one function: %s", one)
	}
	const dead = pre + "fn gone() () receive Int { () }\nexport fn main() () receive Int { me = self\ng = start(gone()); time.after(5, g, 1); time.after(9, me, 2); receive { k -> fmt.Println(k) } }"
	in, one = both(dead)
	only(t, "to one that has ended it is dropped", in, "2")
	if one != "2" {
		t.Errorf("to one that has ended, made into one function: %s", one)
	}
	refused(t, "a time of no set", pre+"export fn main() () receive Int { me = self\ntime.after(-1, me, 1) }", "time.after's parameter ms is declared in 0..2^31-1, and a call passes -1")
	refused(t, "of a send that says one", pre+"export fn main() () receive Int { me = self\nsend(me, 1, -1) }", "send's parameter ms is declared in 0..2^31-1, and a call passes -1")
	refused(t, "a time that is a text", pre+"export fn main() () receive Int { me = self\nsend(me, 1, \"a\") }", "in argument 3 of send")
	refused(t, "four", pre+"export fn main() () receive Int { me = self\nsend(me, 1, 2, 3) }", "`send(a, m, ms)`; it is given 4 argument(s)")
	refused(t, "a buffer of Go's, later", "use go/bytes\nset M = 'b(bytes.Buffer) ∪ 'no\nexport fn main() () receive M { me = self\nsend(me, 'b(bytes.NewBufferString(\"a\")), 5) }", "send gives another process a value, `go/bytes`.Buffer")
	refused(t, "the word the clock's module had", "export fn main() { idle(4) }", "idle is not bound")
	if !planted.Due(t) {
		return
	}
	defer func() { ir.PlantLastIsSoonest, ir.PlantTimesAlone = false, false }()
	ir.PlantLastIsSoonest = true
	tg, u, fs = processes(t, eleven)
	if got := lowered(t, tg, u, fs); got == order {
		t.Error("planted, the last put first, and the order is right still")
	}
	ir.PlantLastIsSoonest = false
	ir.PlantTimesAlone = true
	tg, u, fs = processes(t, same)
	if got := lowered(t, tg, u, fs); got == asked {
		t.Error("planted, the times alone, and those of one moment come as they were asked for")
	}
}

// A MESSAGE DOES NOT OVERTAKE WHAT CAUSED IT (ADR 0293): main tells a, then b; b, having heard, tells a too, and a hears main first in every run. Of two whose sending has no order, either is first in some run.
func TestAMessageDoesNotOvertakeItsCause(t *testing.T) {
	planted.Beside(t)
	const caused = `use go/fmt

fn hears() () receive Int { receive { n -> { fmt.Println(n); receive { m -> fmt.Println(m) } } } }
fn passes(a ∈ Address(Int)) () receive Int { receive { _ -> send(a, 2) } }

export fn main() () receive Int {
    a = start(hears())
    b = start(passes(a))
    watch(a, 0)
    send(a, 1)
    send(b, 1)
    receive { _ -> () }
}
`
	apart := strings.Replace(caused, "    send(a, 1)\n    send(b, 1)\n", "    send(b, 1)\n    send(a, 1)\n", 1)
	only(t, "one caused by the other", runs(t, caused, 200), "1; 2")
	only(t, "neither caused by the other", runs(t, apart, 200), "1; 2", "2; 1")
	if !planted.Due(t) {
		return
	}
	ir.PlantCauseForgotten = true
	defer func() { ir.PlantCauseForgotten = false }()
	if got := runs(t, caused, 200); got["2; 1"] == 0 {
		t.Errorf("with the cause forgotten no run overtakes it: %v", got)
	}
}

// WHAT WAS PROVEN OF A KEPT VALUE IS SAID in the one function a program is made into: i is 0..2 where the message has come, so `i < 1000` holds and k is 1..3. Kept in a row, i was any integer to a reader of the text, who found k 500 (ir/judge).
func TestWhatWasProvenOfAKeptValueIsSaid(t *testing.T) {
	planted.Beside(t)
	const src = `use go/fmt
set M = 'more(0..9) ∪ 'stop

fn takes(boss ∈ Address(Bool)) () receive M {
    loop i = 0 {
        i >= 3 -> send(boss, true)
        else -> receive {
            'more(x) -> { k = if i < 1000 { i + 1 } else { 500 }; fmt.Println(k * 2 + x); again(i + 1) }
            'stop -> again(3)
        }
    }
}

export fn main() () receive Bool {
    p = start(takes(self))
    send(p, 'more(4)); send(p, 'more(5)); send(p, 'stop)
    receive { _ -> () }
}
`
	wrong := func() []judge.Owed {
		tg, u, fs := processes(t, src)
		if err := u.ToP(tg); err != nil {
			t.Fatal(err)
		}
		f, err := ir.Schedule(tg, fs, "main")
		if err != nil {
			t.Fatal(err)
		}
		return judge.Read(&ir.Program{Target: "go", Stage: ir.StageP, Funcs: []*ir.Func{f}}, judge.HostOf(tg)).Wrong
	}
	if w := wrong(); len(w) > 0 {
		t.Errorf("a range the text denies: %v", w)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantKeptRangeUnsaid = true
	defer func() { ir.PlantKeptRangeUnsaid = false }()
	if w := wrong(); len(w) == 0 {
		t.Error("with nothing said of what is kept, want a range the text denies: the test sees nothing")
	}
}
