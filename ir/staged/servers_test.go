package staged

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT next/call, next/server AND next/pool PROMISE IS OF EVERY RUN, so each is asked of the world of spec/processes.md §4 (ir.Processes), where which thing happens next is drawn at random: programs with processes that die at the places drawn,
// each in many orders. The clock of that world stands still and an alarm comes at any time, so with a time of 0 any ask may be too late, and with a longer one none is.
// The same programs with a library a little wrong fail, one fault for each law.

// saysOf runs src with the library's modules changed where changed says, in n orders, and gives what each run printed, and how it ended, to judge.
// atOnce has each message arrive as it is sent. The world of ir/world.go keeps the order between two processes and does not yet keep a message from overtaking what caused it (ADR 0293), which a pool rests on; where each arrives as it is sent
// nothing overtakes, and which process goes on is drawn still.
func saysOf(t *testing.T, src string, changed map[string]string, seed int64, n int, atOnce bool, judge func(said [][]int64, end error) error) error {
	t.Helper()
	dir := t.TempDir()
	write := func(name, text string) {
		p := filepath.Join(dir, name+".oro")
		if err := errors.Join(os.MkdirAll(filepath.Dir(p), 0o755), os.WriteFile(p, []byte(text), 0o644)); err != nil {
			t.Fatal(err)
		}
	}
	write("p", src)
	for name, text := range changed {
		write(name, text)
	}
	path, targets, libs := filepath.Join(dir, "p.oro"), filepath.Join("..", "..", "targets"), []string{dir, filepath.Join("..", "..", "lib")}
	layers, err := emit.SearchPath(path, targets)
	if err != nil {
		t.Fatal(err)
	}
	tg, err := emit.LoadTargetOf(path, "go", layers, libs)
	if err != nil {
		t.Fatal(err)
	}
	forms, err := core.ReadModule(src, path, core.ModulePath(path, libs[1:]))
	if err != nil {
		t.Fatal(err)
	}
	r, err := core.LoadResolved(forms, core.SearchPath(libs), tg)
	if err != nil {
		t.Fatal(err)
	}
	var u *eval.Unlowered
	if _, err = eval.Compile(tg, r, "t", false, nil); !errors.As(err, &u) {
		t.Fatalf("no program of processes: %v\n%s", err, src)
	}
	fs := map[string]*ir.Func{}
	for _, x := range u.Units {
		fs[x.Def()] = x.Func
	}
	for i := range n {
		draw := rand.New(rand.NewSource(seed + int64(i)))
		var said [][]int64
		var w *ir.Processes
		pick := func(n int) int {
			links, on := reflect.ValueOf(w).Elem().FieldByName("links"), 0
			for i := range links.Len() {
				if links.Index(i).FieldByName("sent").Len() > 0 {
					on++
				}
			}
			if !atOnce || on == 0 {
				return draw.Intn(n)
			}
			return n - 1 - draw.Intn(on) // the messages on their way are the last of what can happen
		}
		w = &ir.Processes{Funcs: fs, Main: "main", Pick: pick, Limit: 20000, Say: func(name string, args []*big.Int) {
			if strings.HasSuffix(name, ".Println") {
				var ns []int64
				for _, a := range args {
					ns = append(ns, a.Int64())
				}
				said = append(said, ns)
			}
		}}
		end := w.Run()
		if err := judge(said, end); err != nil {
			return fmt.Errorf("order %d: %w; it says %v", i, err, said)
		}
	}
	return nil
}

// library is a module of next/, a text of it changed: the fault planted.
func library(t *testing.T, module, of, to string) map[string]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "lib", "next", module+".oro"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(b), of) != 1 {
		t.Fatalf("lib/next/%s.oro has %q %d times", module, of, strings.Count(string(b), of))
	}
	return map[string]string{"next/" + module: strings.Replace(string(b), of, to, 1)}
}

// A POOL: each piece of work is answered once; it was done once where the answer is one, begun once and not done where it is lost, and never begun where it is refused, which none is while there is room and no worker dies before it begins.
// A piece is done (0), kills its worker before that says it begins (1), at the work (2), or once it is done (3).
func poolProgram(draw *rand.Rand) (src string, kinds []int, workers, room int) {
	workers, room = 1+draw.Intn(3), 1+draw.Intn(6)
	n, most := 2+draw.Intn(5), 3+draw.Intn(2) // half the programs have none of the last, where a refusal has fewer reasons
	starts := ""
	for i := range n {
		k := draw.Intn(most)
		kinds = append(kinds, k)
		starts += fmt.Sprintf("    ignore(start(client(%d, %d, p, self)))\n", i, k)
	}
	kinds = append(kinds, 0) // and one more when all are answered, for which there is room
	return fmt.Sprintf(`use go/fmt
use next/call
use next/pool
use supervise
set Piece = 'does(0..9) ∪ 'first(0..9) ∪ 'amid(0..9) ∪ 'last(0..9)
set Did   = 'did(0..9) ∪ 'nothing
set Pool  = pool.To(Piece, Did)
set Kept  = 'answered ∪ 'told
fn worker(k ∈ 0..9, p ∈ Address(Pool)) () receive pool.ToWorker(Piece) {
    var dies := false
    pool.work(k, p, self, fn() {
        if dies { abandon("done, and then it dies") } else { () }
        receive { pool.'work(w) -> { (case w { 'first(_) -> abandon("before it says it begins"); else -> () }); pool.'work(w) }; pool.'rest -> pool.'rest }
    }, fn(a, m) { watch(a, m) }, fn(w) {
        case w {
            'does(n)  -> { fmt.Println(1, n); fmt.Println(2, n); 'did(n) }
            'amid(n)  -> { fmt.Println(1, n); abandon("at it") }
            'last(n)  -> { fmt.Println(1, n); fmt.Println(2, n); dies := true; 'did(n) }
            'first(n) -> { fmt.Println(1, n); 'nothing }
        }
    })
}
fn desk() () receive Pool {
    here = self
    pool.run(%d, %d, fn() { receive { m -> m } }, fn(a, m) { watch(a, m) }, fn(k) { start(supervise.keep(9, fn() { worker(k, here) })) })
}
// it says each answer it was given: when the pool has ended no other can come
fn client(n ∈ 0..9, kind ∈ 0..3, p ∈ Address(Pool), to ∈ Address(Kept)) () receive call.Reply(Did) {
    watch(p, call.'ended(0))
    send(p, call.'ask(n, if kind == 0 { 'does(n) } else if kind == 1 { 'first(n) } else if kind == 2 { 'amid(n) } else { 'last(n) }, self))
    loop { receive {
        call.'answer(m, a) -> { fmt.Println(3, m, n, case a { 'did(x) -> x; 'nothing -> 99 }); send(to, 'answered); again() }
        call.'refusal(m)   -> { fmt.Println(4, m, n); send(to, 'answered); again() }
        call.'loss(m)      -> { fmt.Println(5, m, n); send(to, 'answered); again() }
        call.'ended(_)     -> send(to, 'told)
        call.'alarm        -> ()
    } }
}
export fn main() () receive Kept {
    p = start(desk())
%s    loop k = 0 { k == %d -> (); else -> { receive { 'answered -> () }; again(k + 1) } }
    ignore(start(client(%d, 0, p, self)))
    receive { 'answered -> () }
    send(p, call.'stop)
    loop k = 0 { k == %d -> (); else -> { receive { 'told -> () }; again(k + 1) } }
}
`, workers, room, starts, n, n, n+1), kinds, workers, room
}

func poolLaw(kinds []int, room int) func([][]int64, error) error {
	return func(said [][]int64, end error) error {
		if end != nil {
			return end
		}
		begun, did, told := make([]int, len(kinds)), make([]int, len(kinds)), make([]int64, len(kinds))
		for _, s := range said {
			n := s[1]
			switch s[0] {
			case 1:
				begun[n]++
			case 2:
				did[n]++
			default:
				if told[n] != 0 {
					return fmt.Errorf("piece %d is answered twice", n)
				}
				if told[n] = s[0]; s[2] != n || s[0] == 3 && s[3] != n {
					return fmt.Errorf("who asked for %d is answered of %d", s[2], n)
				}
			}
		}
		for n, k := range kinds {
			ok := false
			switch told[n] {
			case 0:
				return fmt.Errorf("piece %d is not answered", n)
			case 3:
				ok = begun[n] == 1 && did[n] == 1 && (k == 0 || k == 3)
			case 4: // while there is room for all, a worker dies holding what it has not begun only by a piece of the first kind, or having died of one of the last
				ok = begun[n] == 0 && (k == 1 || room < len(kinds)-1 && n < len(kinds)-1 || strings.Contains(fmt.Sprint(kinds), "3"))
			case 5:
				ok = begun[n] == 1 && did[n] == 0 && k == 2
			}
			if !ok {
				return fmt.Errorf("piece %d, of kind %d, was begun %d times and done %d, and its answer is %d", n, k, begun[n], did[n], told[n])
			}
		}
		return nil
	}
}

func TestAPoolAnswersEachPieceOnce(t *testing.T) {
	t.Parallel()
	seed := planted.Seed(t)
	draw := rand.New(rand.NewSource(seed))
	for range 12 {
		src, kinds, workers, room := poolProgram(draw)
		if err := saysOf(t, src, nil, seed, 60, true, poolLaw(kinds, room)); err != nil {
			t.Errorf("seed %d, %d workers, room for %d, pieces of kinds %v: %v", seed, workers, room, kinds, err)
		}
	}
	for _, c := range []struct{ what, of, to string }{
		{"a worker does not say it begins", "{ send(pool, call.'tell('begun(k))); a = act(w);", "{ a = act(w);"},
		{"one that died idle is given work", "else if was == idle { unlist(k) }", "else if was == idle { () }"},
		{"a loss is called a refusal", "if was == begun { ends(k, fn(n) { call.'loss(n) }) }", "if was == begun { ends(k, fn(n) { call.'refusal(n) }) }"},
		{"the place of what is answered is not emptied", "        behind[p] := spare\n        spare := p\n", ""},
		{"what waits is forgotten where another comes", "if last < 0 { first := p } else { behind[last] := p }", "first := p"},
		{"a worker that dies at its work is not heard", "hear(a, call.'tell('down(k))); rests(k)", "rests(k)"},
	} {
		found := false
		changed, draw := library(t, "pool", c.of, c.to), rand.New(rand.NewSource(seed))
		for i := 0; i < 40 && !found; i++ {
			src, kinds, _, room := poolProgram(draw)
			found = saysOf(t, src, changed, seed, 60, true, poolLaw(kinds, room)) != nil
		}
		if !found {
			t.Errorf("planted, %s: and forty programs say nothing of it", c.what)
		}
	}
}

// AN ASK: its answer is that of its own question, or that it is late, or that who was asked has ended; and once one has ended every later ask says so. A server answers a question (0), never (1), or dies of it (2).
func askProgram(draw *rand.Rand, ms int) (string, []int) {
	n := 2 + draw.Intn(5)
	var kinds []int
	asks := ""
	for i := range n {
		k := draw.Intn(4) % 3
		kinds = append(kinds, k)
		asks += fmt.Sprintf(`        fmt.Println(%d, case to.ask(%s(%d)) { call.'is(a) -> (case a { 'did(x) -> x; 'nothing -> 99 }); call.'refused -> 101; call.'lost -> 102; call.'late -> 103; call.'dead -> 104 })
`, i, []string{"'does", "'leaves", "'kills"}[k], i)
	}
	return fmt.Sprintf(`use go/fmt
use next/call
set Asked = 'does(0..9) ∪ 'leaves(0..9) ∪ 'kills(0..9)
set Did   = 'did(0..9) ∪ 'nothing
fn answers() () receive call.To(Asked, Did, ()) {
    loop { receive {
        call.'ask(n, q, from) -> { (case q { 'does(x) -> send(from, call.'answer(n, 'did(x))); 'leaves(_) -> (); 'kills(_) -> abandon("asked too much") }); again() }
        call.'tell(_) -> again()
        call.'stop -> ()
    } }
}
export fn main() () receive call.Reply(Did) {
    s = start(answers())
    call.with(%d, self, fn() { receive { m -> m } }, fn(a, m) { watch(a, m) }, fn(me) {
        to = me.knows(s)
%s    })
}
`, ms, asks), kinds
}

// askLaw judges a run of askProgram with a time of 0, where any may be late, or with none late but those never answered, which are then none.
func askLaw(kinds []int, late bool) func([][]int64, error) error {
	return func(said [][]int64, end error) error {
		if end != nil {
			return end
		}
		if len(said) != len(kinds) {
			return fmt.Errorf("%d asks have %d answers", len(kinds), len(said))
		}
		dead, killed := false, false
		for i, s := range said {
			a := s[1]
			killed = killed || kinds[i] == 2 // from here it may have died, whether or not it has been heard
			switch {
			case dead && a != 104:
				return fmt.Errorf("ask %d says %d after who is asked was said to have ended", i, a)
			case a == 104 && killed:
				dead = true
			case a == 103 && late:
			case a == int64(i) && kinds[i] == 0:
			default:
				return fmt.Errorf("ask %d, of kind %d, says %d", i, kinds[i], a)
			}
		}
		return nil
	}
}

func TestAnAskIsAnsweredOfItsOwnQuestion(t *testing.T) {
	t.Parallel()
	seed := planted.Seed(t)
	draw := rand.New(rand.NewSource(seed))
	for range 12 {
		src, kinds := askProgram(draw, 0)
		if err := saysOf(t, src, nil, seed, 60, false, askLaw(kinds, true)); err != nil {
			t.Errorf("seed %d, kinds %v: %v", seed, kinds, err)
		}
	}
	for _, c := range []struct{ what, of, to string }{
		{"an answer that is late is the next one's", "'answer(m, a) -> if m == n { 'is(a) } else { again() }", "'answer(m, a) -> 'is(a)"},
		{"that one has ended is said once", "{ dead := dead | (1 << j); if j == k", "{ if j == k"},
		{"nobody is told of an end", "        hear(who, 'ended(k))\n", ""},
		{"a second alarm is set, and the first believed", "ringing := false; 'late", "'late"},
	} {
		found := false
		changed, draw := library(t, "call", c.of, c.to), rand.New(rand.NewSource(seed))
		for i := 0; i < 40 && !found; i++ {
			src, kinds := askProgram(draw, 0)
			found = saysOf(t, src, changed, seed, 60, false, askLaw(kinds, true)) != nil
		}
		if !found && c.what != "nobody is told of an end" { // where any may be late, that is an answer; on the clock it is not (cmd/build)
			t.Errorf("planted, %s: and forty programs say nothing of it", c.what)
		}
	}
}

// A SERVER'S ANSWERS ARE THOSE OF ITS STEPS ONE AFTER ANOTHER, in some order that keeps each asker's own (Herlihy and Wing's linearizability, 1990): two ask three questions each of a machine whose steps do not commute.
func TestAServerIsItsStepsInSomeOrder(t *testing.T) {
	t.Parallel()
	seed := planted.Seed(t)
	draw := rand.New(rand.NewSource(seed))
	program := func(of [2][3]int) string {
		asks := func(who int) (s string) {
			for i, q := range of[who] {
				s += fmt.Sprintf("        said(%d, %d, to.ask('step(%d)))\n", who, i, q)
			}
			return
		}
		return fmt.Sprintf(`use go/fmt
use next/call
use next/server
set Asked = 'step(0..9) ∪ 'nothing
set Now   = 'now(0..1008) ∪ 'neither
set Told  = 'stopped ∪ 'nobody
fn machine(to ∈ Address(Told)) () receive server.To(Asked, Now, 0..9) {
    last = server.run(fn() { receive { m -> m } }, record {
        first : 1, holds : fn(s) { 0 <= s && s < 1009 },
        asked : fn(s, q) { case q { 'step(k) -> { t = (3 * s + k) %% 1009; (t, 'now(t)) }; 'nothing -> (s, 'neither) } },
        told : fn(s, k) { (5 * s + k) %% 1009 }
    })
    fmt.Println(9, 0, last)
    send(to, 'stopped)
}
fn said(who ∈ 0..1, i ∈ 0..2, a ∈ call.Answer(Now)) () { fmt.Println(who, i, case a { call.'is(n) -> (case n { 'now(x) -> x; 'neither -> 2000 }); else -> 2001 }) }
fn first(m ∈ Address(server.To(Asked, Now, 0..9)), to ∈ Address(Told)) () receive call.Reply(Now) {
    call.with(1, self, fn() { receive { m -> m } }, fn(a, m) { watch(a, m) }, fn(me) {
        to = me.knows(m)
%s    })
    send(to, 'nobody)
}
fn second(m ∈ Address(server.To(Asked, Now, 0..9)), to ∈ Address(Told)) () receive call.Reply(Now) {
    call.with(1, self, fn() { receive { m -> m } }, fn(a, m) { watch(a, m) }, fn(me) {
        to = me.knows(m)
%s    })
    send(to, 'nobody)
}
export fn main() () receive Told {
    m = start(machine(self))
    ignore(start(first(m, self))); ignore(start(second(m, self)))
    receive { 'nobody -> () }; receive { 'nobody -> () }
    send(m, call.'tell(7)); send(m, call.'stop)
    receive { 'stopped -> () }
}
`, asks(0), asks(1))
	}
	law := func(of [2][3]int) func([][]int64, error) error {
		return func(said [][]int64, end error) error {
			if end != nil {
				return end
			}
			var got [2][]int64
			last := int64(-1)
			for _, s := range said {
				if s[0] == 9 {
					last = s[2]
				} else {
					got[s[0]] = append(got[s[0]], s[2])
				}
			}
			if len(got[0]) != 3 || len(got[1]) != 3 {
				return fmt.Errorf("not every ask is answered")
			}
			var some func(s int64, i, j int) bool
			some = func(s int64, i, j int) bool {
				if i == 3 && j == 3 {
					return (5*s+7)%1009 == last
				}
				a, b := int64(-1), int64(-1)
				if i < 3 {
					a = (3*s + int64(of[0][i])) % 1009
				}
				if j < 3 {
					b = (3*s + int64(of[1][j])) % 1009
				}
				return i < 3 && a == got[0][i] && some(a, i+1, j) || j < 3 && b == got[1][j] && some(b, i, j+1)
			}
			if !some(1, 0, 0) {
				return fmt.Errorf("no order of the steps gives these answers")
			}
			return nil
		}
	}
	drawn := func(draw *rand.Rand) (of [2][3]int) {
		for i := range of {
			for j := range of[i] {
				of[i][j] = draw.Intn(10)
			}
		}
		return
	}
	for range 8 {
		of := drawn(draw)
		if err := saysOf(t, program(of), nil, seed, 40, false, law(of)); err != nil {
			t.Errorf("seed %d, questions %v: %v", seed, of, err)
		}
	}
	for _, c := range []struct{ what, of, to string }{
		{"a step's state is forgotten", "send(from, call.'answer(n, a)); again(t)", "send(from, call.'answer(n, a)); again(s)"},
		{"what it is told changes nothing", "again(m.told(s, x))", "again(s)"},
	} {
		of := drawn(draw)
		if saysOf(t, program(of), library(t, "server", c.of, c.to), seed, 40, false, law(of)) == nil {
			t.Errorf("planted, %s: and no run says so", c.what)
		}
	}
}
