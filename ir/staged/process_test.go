package staged

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"slices"
	"strings"
	"testing"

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
