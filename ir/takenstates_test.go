package ir

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// takenText is a function as the IR's text has it, which is given a device context first, %2: the body is written with fresh names from %3 on.
type takenText struct {
	b    strings.Builder
	n    int
	rnd  *rand.Rand
	left int
}

func (g *takenText) new() int { g.n++; return g.n }

func (g *takenText) say(f string, args ...any) { fmt.Fprintf(&g.b, f+"\n", args...) }

const takenGives = `(ir 1
  (target windows)
  (stage P)
  (ops const eq gt not call if loop yield branch break continue)
  (func p-f (params (%0 (int 1 99))) (results int) (final)
    (region
      (val (%1 windows/windef.HWND) (call "#null:windows/windef:HWND" ))
      (val (%2 windows/windef.HDC) (call "#raw:windows/winuser:GetDC" %1))
`

// cond is a truth: of the clock, or of a flag.
func (g *takenText) cond(flags []int) int {
	k := g.new()
	if len(flags) == 0 || g.rnd.Intn(3) == 0 {
		t, c := g.new(), k
		g.say(`(val (%%%d (int 0 4294967295)) (call windows/sysinfoapi.GetTickCount ))`, t)
		z := g.new()
		g.say(`(val (%%%d (int 7 7)) (const 7))`, z)
		g.say(`(val (%%%d bool) (gt %%%d %%%d))`, c, t, z)
	} else {
		v, one := flags[g.rnd.Intn(len(flags))], g.new()
		x := 1 + g.rnd.Intn(2)
		g.say(`(val (%%%d (int %d %d)) (const %d))`, one, x, x, x)
		g.say(`(val (%%%d bool) (eq %%%d %%%d))`, k, v, one)
	}
	if g.rnd.Intn(4) == 0 {
		n := g.new()
		g.say(`(val (%%%d bool) (not %%%d))`, n, k)
		return n
	}
	return k
}

func (g *takenText) flag() int {
	v, x := g.new(), 1+g.rnd.Intn(2)
	g.say(`(val (%%%d (int 1 2)) (const %d))`, v, x)
	return v
}

func (g *takenText) stmts(flags []int, depth int) []int {
	flags = append([]int{}, flags...)
	for range 1 + g.rnd.Intn(4) {
		if g.left--; g.left < 0 {
			break
		}
		switch k := g.rnd.Intn(8); {
		case k == 0:
			g.say(`(val (%%%d windows/windef.HWND) (call "#raw:windows/winuser:WindowFromDC" %%2))`, g.new())
		case k <= 2:
			g.say(`(val (%%%d (int -2147483648 2147483647)) (call "#raw:windows/winuser:ReleaseDC" %%1 %%2))`, g.new())
		case k == 3 && depth > 0:
			// a loop with a flag of its own, left as a truth says
			init, r, p := g.flag(), g.new(), g.new()
			g.say(`(val (%%%d (int 1 2)) (loop (init %%%d) (region (params (%%%d (int 1 2)))`, r, init, p)
			in := g.stmts(append(flags, p), depth-1)
			c, out, next := g.cond(in), in[g.rnd.Intn(len(in))], in[g.rnd.Intn(len(in))]
			g.say(`(branch %%%d (region (break %%%d)) (region (continue %%%d))))))`, c, out, next)
			flags = append(flags, r)
		case depth > 0:
			c, v := g.cond(flags), g.new()
			g.say(`(val (%%%d (int 1 2)) (if %%%d`, v, c)
			for range 2 {
				g.say(`(region`)
				in := append(g.stmts(flags, depth-1), g.flag())
				g.say(`(yield %%%d))`, in[len(in)-1-g.rnd.Intn(min(2, len(in)))])
			}
			g.say(`))`)
			flags = append(flags, v)
		}
	}
	return flags
}

func readTaken(t *testing.T, body string) *Func {
	t.Helper()
	p, err := Read(body)
	if err != nil {
		t.Fatalf("%v\n%s", err, body)
	}
	return p.Funcs[0]
}

// WHAT A PATH FORGETS CHANGES NO VERDICT (takenCtx.deciding), and k choices that say nothing of what was given are walked in 2k steps and not in 2^k: a program of 20 such choices took a compile 21 GB (views-2026-12-26).
func TestWhatIsTakenIsAskedOnce(t *testing.T) {
	planted.Beside(t)
	tg := llvmTarget(t)
	states := func(k int) int {
		var b strings.Builder
		b.WriteString(takenGives)
		n, sum := 3, []string{}
		for range k {
			fmt.Fprintf(&b, `(val (%%%d (int 0 4294967295)) (call windows/sysinfoapi.GetTickCount ))(val (%%%d (int 7 7)) (const 7))(val (%%%d bool) (gt %%%d %%%d))(val (%%%d (int 1 2)) (if %%%d (region (val (%%%d (int 1 1)) (const 1)) (yield %%%d)) (region (val (%%%d (int 2 2)) (const 2)) (yield %%%d))))`+"\n",
				n, n+1, n+2, n, n+1, n+3, n+2, n+4, n+4, n+5, n+5)
			sum = append(sum, fmt.Sprint("%", n+3))
			n += 6
		}
		fmt.Fprintf(&b, `(val (%%%d (int -2147483648 2147483647)) (call "#raw:windows/winuser:ReleaseDC" %%1 %%2))`+"\n", n)
		for _, v := range sum { // each is read after
			n++
			fmt.Fprintf(&b, "(val (%%%d bool) (eq %s %%0))\n", n, v)
		}
		b.WriteString("(yield %0))))\n")
		n, err := checkTaken(tg, readTaken(t, b.String()))
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if a, b := states(10), states(40); b > 5*a {
		t.Errorf("10 choices are walked in %d states, 40 in %d", a, b)
	}
	rnd := rand.New(rand.NewSource(planted.Seed(t)))
	verdicts := map[bool]int{}
	due := planted.Due(t)
	for range 400 {
		if !due { // the other side of the comparison is the walk that forgets nothing
			break
		}
		g := &takenText{n: 2, rnd: rnd, left: 14}
		g.b.WriteString(takenGives)
		g.stmts(nil, 3)
		if rnd.Intn(2) == 0 {
			g.say(`(val (%%%d (int -2147483648 2147483647)) (call "#raw:windows/winuser:ReleaseDC" %%1 %%2))`, g.new())
		}
		g.b.WriteString("(yield %0))))\n")
		_, err := checkTaken(tg, readTaken(t, g.b.String()))
		PlantTakenForgetsNothing = true
		_, whole := checkTaken(tg, readTaken(t, g.b.String()))
		PlantTakenForgetsNothing = false
		if (err == nil) != (whole == nil) {
			t.Fatalf("forgetting says %v, and the whole walk %v:\n%s", err, whole, g.b.String())
		}
		verdicts[err == nil]++
	}
	if due {
		if t.Logf("%d given up once on every path, %d not", verdicts[true], verdicts[false]); min(verdicts[true], verdicts[false]) < 10 {
			t.Errorf("the draw is of one kind: %v", verdicts)
		}
		PlantTakenForgetsNothing = true
		a, b := states(6), states(9)
		PlantTakenForgetsNothing = false
		if b < 5*a {
			t.Errorf("keeping every truth, 6 choices are walked in %d states and 9 in %d", a, b)
		}
	}
}
