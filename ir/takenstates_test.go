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
  (ops const eq le gt not call if loop yield branch break continue)
  (func p-f (params (%0 (int 1 99))) (results int) (final)
    (region
      (val (%1 windows/windef.HWND) (call "#null:windows/windef:HWND" ))
      (val (%2 windows/winuser.WINDOWDC) (call "#raw:windows/winuser:GetDC" %1))
`

// cond is a truth: of the clock, or of a flag.
func (g *takenText) cond(flags []int) int {
	k := g.new()
	if g.rnd.Intn(4) == 0 { // of the parameter, which others compare too, one way round or the other
		x, at := g.new(), 1+g.rnd.Intn(2)
		g.say(`(val (%%%d (int %d %d)) (const %d))`, x, at, at, at)
		g.say(`(val (%%%d bool) (%s %%0 %%%d))`, k, []string{"gt", "le"}[g.rnd.Intn(2)], x)
		return k
	}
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

// roundsText is a function that holds what it is given over a loop of k cells, each chosen in the round and all read by what says whether another comes.
func roundsText(k int) string {
	var b strings.Builder
	b.WriteString(takenGives)
	n := 3 + k + 1
	b.WriteString("(val (%3 (int 1 1)) (const 1))\n(val")
	for i := range k {
		fmt.Fprintf(&b, " (%%%d (int 1 2))", n+i)
	}
	res := n
	n += k
	b.WriteString(" (loop (init")
	for range k {
		b.WriteString(" %3")
	}
	b.WriteString(") (region (params")
	at := n
	for i := range k {
		fmt.Fprintf(&b, " (%%%d (int 1 2))", at+i)
	}
	n += k
	b.WriteString(")")
	next := make([]int, k)
	for i := range k {
		fmt.Fprintf(&b, `(val (%%%d (int 0 4294967295)) (call windows/sysinfoapi.GetTickCount ))(val (%%%d (int 7 7)) (const 7))(val (%%%d bool) (gt %%%d %%%d))(val (%%%d (int 1 2)) (if %%%d (region (val (%%%d (int 2 2)) (const 2))(yield %%%d)) (region (yield %%%d))))`+"\n",
			n, n+1, n+2, n, n+1, n+3, n+2, n+4, n+4, at+i)
		next[i] = n + 3
		n += 5
	}
	sum := next[0]
	for i := 1; i < k; i++ {
		fmt.Fprintf(&b, "(val (%%%d bool) (eq %%%d %%3))(val (%%%d (int 1 2)) (if %%%d (region (yield %%%d)) (region (yield %%%d))))", n, next[i], n+1, n, sum, next[i])
		sum = n + 1
		n += 2
	}
	fmt.Fprintf(&b, "(val (%%%d bool) (eq %%%d %%3))(branch %%%d (region (continue", n, sum, n)
	for _, v := range next {
		fmt.Fprintf(&b, " %%%d", v)
	}
	b.WriteString(")) (region (break")
	for _, v := range next {
		fmt.Fprintf(&b, " %%%d", v)
	}
	n++
	fmt.Fprintf(&b, "))))))\n(val (%%%d (int -2147483648 2147483647)) (call \"#raw:windows/winuser:ReleaseDC\" %%1 %%2))\n(val (%%%d bool) (eq %%%d %%3))(yield %%0))))\n", n, n+1, res)
	return b.String()
}

// THE CHOICES OF A ROUND ARE FORGOTTEN FIRST, where the loop holds what was given and ends it after: k cells written in the round, all read by what says whether another comes, are not 2^k states.
func TestPathsThatLeaveItAlikeAreOne(t *testing.T) {
	planted.Beside(t)
	tg := llvmTarget(t)
	states := func(k int) int {
		src := roundsText(k)
		c, err := checkTaken(tg, readTaken(t, src))
		if err != nil {
			t.Fatal(err, "\n", src)
		}
		return c
	}
	if a, b := states(4), states(16); b > 6*a {
		t.Errorf("4 cells are walked in %d states, 16 in %d", a, b)
	}
	if !planted.Due(t) {
		return
	}
	PlantPathsNeverMeet = true
	a, b := states(4), states(8)
	PlantPathsNeverMeet = false
	if b < 8*a {
		t.Errorf("walked once, 4 cells take %d states and 8 take %d: the test sees nothing", a, b)
	}
}

// neverEnds is a function that gives up what it was given on one way of a choice, and on the other goes round for ever: what the choice made is what the loop goes round by. Where the two ways meet it is known of neither which it was (meet), and only
// the walk of each by itself sees that nobody comes to the end with the thing in hand.
const neverEnds = takenGives + `
(val (%3 (int 0 4294967295)) (call windows/sysinfoapi.GetTickCount ))
(val (%4 (int 7 7)) (const 7))
(val (%5 bool) (gt %3 %4))
(val (%6 (int 1 2)) (if %5 (region (val (%7 (int 1 1)) (const 1)) (yield %7)) (region (val (%8 (int 2 2)) (const 2)) (yield %8))))
(val (%9 (int 1 2)) (loop (init %6) (region (params (%10 (int 1 2)))
  (val (%11 (int 1 1)) (const 1))
  (val (%12 bool) (eq %10 %11))
  (branch %12 (region (continue %10)) (region (break %10))))))
(val (%13 (int 1 2)) (if %5 (region (yield %9)) (region (val (%14 (int -2147483648 2147483647)) (call "#raw:windows/winuser:ReleaseDC" %1 %2)) (yield %9))))
(yield %0))))
`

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
	if !planted.Due(t) { // the other side of the comparison is the walk that forgets nothing
		return
	}
	for range 1200 {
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
	if t.Logf("%d given up once on every path, %d not", verdicts[true], verdicts[false]); min(verdicts[true], verdicts[false]) < 10 {
		t.Errorf("the draw is of one kind: %v", verdicts)
	}
	verdict := func(plant *bool) error { // the draw shows it no more, since the walk where paths meet takes what it showed (2027-01-01)
		if plant != nil {
			*plant = true
			defer func() { *plant = false }()
		}
		_, err := checkTaken(tg, readTaken(t, neverEnds))
		return err
	}
	if err := verdict(nil); err != nil {
		t.Errorf("given up on the one way that comes to an end, and refused: %v", err)
	}
	if verdict(&PlantLoopsAllEnd) == nil {
		t.Error("every loop taken for one that ends, and what goes round for ever is taken still: whether that is asked is not seen")
	}
	PlantTakenForgetsNothing = true
	a, b := states(6), states(9)
	PlantTakenForgetsNothing = false
	if b < 5*a {
		t.Errorf("keeping every truth, 6 choices are walked in %d states and 9 in %d", a, b)
	}
}

// takenRun runs a function of takenText at n, its clock the draw's: how often what it was given is given up, and whether it is read after. ends is false where the run was stopped in a loop.
type takenRun struct {
	val         map[V]int64
	rnd         *rand.Rand
	taken, left int
	after       bool
}

type runEnd struct {
	how Term
	vs  []int64
}

func (r *takenRun) region(b *Region) (runEnd, bool) {
	vals := func(vs []V) (out []int64) {
		for _, v := range vs {
			out = append(out, r.val[v])
		}
		return
	}
	for i := range b.Stmts {
		s := &b.Stmts[i]
		if r.left--; r.left < 0 {
			return runEnd{}, false
		}
		a := vals(s.Args)
		set := func(vs ...int64) {
			for j, v := range s.Res {
				r.val[v] = vs[j]
			}
		}
		switch s.Op {
		case OConst:
			set(s.Lit.Int)
		case OEq:
			set(truth(a[0] == a[1]))
		case OLe:
			set(truth(a[0] <= a[1]))
		case OGt:
			set(truth(a[0] > a[1]))
		case ONot:
			set(1 - a[0])
		case OCall:
			switch {
			case strings.HasSuffix(s.Name, "ReleaseDC"):
				r.after = r.after || r.taken > 0
				r.taken++
			case strings.HasSuffix(s.Name, "WindowFromDC"):
				r.after = r.after || r.taken > 0
			}
			set(int64(r.rnd.Intn(15)))
		case OIf:
			e, ok := r.region(s.Sub[1-a[0]])
			if !ok {
				return e, false
			}
			set(e.vs...)
		case OLoop:
			for at := a; ; {
				for j, p := range s.Sub[0].Params {
					r.val[p] = at[j]
				}
				e, ok := r.region(s.Sub[0])
				if !ok {
					return e, false
				}
				if at = e.vs; e.how == TBreak {
					set(at...)
					break
				}
			}
		}
	}
	if b.T == TBranch {
		return r.region([]*Region{b.Then, b.Else}[1-r.val[b.Cond]])
	}
	return runEnd{b.T, vals(b.Args)}, true
}

// WHAT IS ACCEPTED IS GIVEN UP ONCE IN EVERY RUN, and not read after: the walk beside a run of the same text, which knows nothing of propositions, of what a path forgets, or of loops that are seen to end.
func TestWhatIsTakenIsTakenOnceInARun(t *testing.T) {
	planted.Beside(t)
	tg := llvmTarget(t)
	rnd := rand.New(rand.NewSource(planted.Seed(t)))
	accepted, asked := 0, 0
	// wrong is a program that is accepted and a run of it that is not as the walk says
	wrong := func(n int) string {
		for range n {
			g := &takenText{n: 2, rnd: rnd, left: 14}
			g.b.WriteString(takenGives)
			g.stmts(nil, 3)
			if rnd.Intn(2) == 0 {
				g.say(`(val (%%%d (int -2147483648 2147483647)) (call "#raw:windows/winuser:ReleaseDC" %%1 %%2))`, g.new())
			}
			g.b.WriteString("(yield %0))))\n")
			f := readTaken(t, g.b.String())
			if _, err := checkTaken(tg, f); err != nil {
				continue
			}
			accepted++
			for k := range 24 {
				r := &takenRun{val: map[V]int64{f.Params[0]: int64(1 + k%4)}, rnd: rnd, left: 2000}
				if _, ended := r.region(f.Body); r.after || ended && r.taken != 1 {
					return fmt.Sprintf("given %d it is given up %d times, read after: %v\n%s", 1+k%4, r.taken, r.after, g.b.String())
				} else if ended {
					asked++
				}
			}
		}
		return ""
	}
	if w := wrong(1500); w != "" {
		t.Error(w)
	}
	if t.Logf("%d programs accepted, %d runs of them to their end", accepted, asked); asked < 200 {
		t.Error("too few runs came to an end")
	}
	if !planted.Due(t) {
		return
	}
	for _, p := range []*bool{&PlantTakenIsKept, &PlantTakenIsRead, &PlantDenialsAgree} {
		*p = true
		w := wrong(3000)
		*p = false
		if w == "" {
			t.Error("a fault of the walk is not seen by any run")
		}
	}
}

// WHAT IS HELD OVER CHOICES IS WALKED ONCE, where what they choose is a loop that is seen to end (raylib's wall 22): k conditions asked twice each, memory held over all of them, took 2^k steps.
func TestWhatIsHeldOverChoicesIsWalkedOnce(t *testing.T) {
	planted.Beside(t)
	tg := llvmTarget(t)
	states := func(k int) int {
		var b strings.Builder
		b.WriteString(takenGives)
		n, conds := 3, []int{}
		for range k {
			fmt.Fprintf(&b, "(val (%%%d (int 0 4294967295)) (call windows/sysinfoapi.GetTickCount ))(val (%%%d (int 7 7)) (const 7))(val (%%%d bool) (gt %%%d %%%d))\n", n, n+1, n+2, n, n+1)
			conds, n = append(conds, n+2), n+3
		}
		fmt.Fprintf(&b, "(val (%%%d (int 1 1)) (const 1))\n", n)
		one := n
		n++
		for _, c := range append(conds, conds...) {
			fmt.Fprintf(&b, `(val (%%%d (int 1 2)) (if %%%d (region
				(val (%%%d (int 1 2)) (loop (init %%%d) (region (params (%%%d (int 1 2)))
					(val (%%%d (int 0 4294967295)) (call windows/sysinfoapi.GetTickCount ))(val (%%%d (int 7 7)) (const 7))(val (%%%d bool) (gt %%%d %%%d))
					(branch %%%d (region (break %%%d)) (region (continue %%%d))))))
				(yield %%%d)) (region (yield %%%d))))`+"\n", n, c, n+1, one, n+2, n+3, n+4, n+5, n+3, n+4, n+5, n+2, n+2, n+1, one)
			n += 6
		}
		fmt.Fprintf(&b, `(val (%%%d (int -2147483648 2147483647)) (call "#raw:windows/winuser:ReleaseDC" %%1 %%2))`+"\n(yield %%0))))\n", n)
		asked, err := checkTaken(tg, readTaken(t, b.String()))
		if err != nil {
			t.Fatal(err)
		}
		return asked
	}
	if a, b := states(5), states(20); b > 5*a {
		t.Errorf("5 choices are walked in %d states, 20 in %d", a, b)
	}
	if !planted.Due(t) {
		return
	}
	PlantLoopsEndUnseen = true
	PlantPathsNeverMeet = true // the walk that knows less first ends it too, for what is held here needs none of the loops' ends
	a, b := states(5), states(8)
	PlantLoopsEndUnseen = false
	PlantPathsNeverMeet = false
	if b < 5*a {
		t.Errorf("each loop one that may come to no end, 5 choices are walked in %d states and 8 in %d", a, b)
	}
}

// WHAT CHOOSES A READING IS FORGOTTEN FIRST (raylib's wall 47): a round of a loop computes k numbers, each kept between two ends, and what was given is read where the last of them says so. What is given up after the loop is given up whatever they were.
func TestWhatChoosesAReadingIsForgotten(t *testing.T) {
	planted.Beside(t)
	tg := llvmTarget(t)
	states := func(k int, taken bool) (int, error) {
		var b strings.Builder
		b.WriteString(takenGives)
		b.WriteString("(val (%3 (int 1 1)) (const 1))\n(val (%4 (int 1 2)) (loop (init %3) (region (params (%5 (int 1 2)))\n")
		n, each := 6, []int{}
		for range k {
			fmt.Fprintf(&b, "(val (%%%d (int 0 4294967295)) (call windows/sysinfoapi.GetTickCount ))(val (%%%d (int 7 7)) (const 7))(val (%%%d bool) (gt %%%d %%%d))\n", n, n+1, n+2, n, n+1)
			fmt.Fprintf(&b, "(val (%%%d (int 1 2)) (if %%%d (region (val (%%%d (int 2 2)) (const 2))(yield %%%d)) (region (yield %%3))))\n", n+3, n+2, n+4, n+4)
			each, n = append(each, n+3), n+5
		}
		last := each[0]
		for _, x := range each[1:] {
			fmt.Fprintf(&b, "(val (%%%d bool) (eq %%%d %%3))(val (%%%d (int 1 2)) (if %%%d (region (yield %%%d)) (region (yield %%%d))))\n", n, x, n+1, n, last, x)
			last, n = n+1, n+2
		}
		fmt.Fprintf(&b, "(val (%%%d bool) (eq %%%d %%3))(val (%%%d (int 1 2)) (if %%%d (region (val (%%%d windows/windef.HWND) (call \"#raw:windows/winuser:WindowFromDC\" %%2))(yield %%3)) (region (yield %%%d))))\n", n, last, n+1, n, n+2, last)
		n += 3
		fmt.Fprintf(&b, "(val (%%%d (int 0 4294967295)) (call windows/sysinfoapi.GetTickCount ))(val (%%%d (int 7 7)) (const 7))(val (%%%d bool) (gt %%%d %%%d))\n", n, n+1, n+2, n, n+1)
		fmt.Fprintf(&b, "(branch %%%d (region (break %%%d)) (region (continue %%%d))))))\n", n+2, last, last)
		if taken {
			fmt.Fprintf(&b, `(val (%%%d (int -2147483648 2147483647)) (call "#raw:windows/winuser:ReleaseDC" %%1 %%2))`, n+3)
		}
		b.WriteString("(yield %0))))\n")
		return checkTaken(tg, readTaken(t, b.String()))
	}
	of := func(k int) int {
		n, err := states(k, true)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if a, b := of(4), of(16); b > 5*a {
		t.Errorf("4 numbers are walked in %d states, 16 in %d", a, b)
	}
	if _, err := states(4, false); err == nil || !strings.Contains(err.Error(), "is not given up on every path") {
		t.Errorf("one never given up is refused, and got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	PlantPathsNeverMeet = true
	a, b := of(4), of(8)
	PlantPathsNeverMeet = false
	if b < 8*a {
		t.Errorf("what chose the reading remembered, 4 numbers are walked in %d states and 8 in %d: the test sees nothing", a, b)
	}
}

// A WALK OF TOO MANY WAYS IS STOPPED, and the program refused, whatever it holds: the states of one game were all the memory there was.
func TestAWalkOfTooManyWaysIsStopped(t *testing.T) {
	planted.Beside(t)
	tg := llvmTarget(t)
	ask := func(most int) error {
		_, err := checkTakenIn(tg, readTaken(t, roundsText(8)), most)
		return err
	}
	if err := ask(20); err == nil || !strings.Contains(err.Error(), "is not followed on every path: there are more than 20") {
		t.Errorf("a walk of more than 20 states goes on: %v", err)
	}
	if err := ask(mostWays); err != nil {
		t.Error(err)
	}
	if !planted.Due(t) {
		return
	}
	PlantWaysUnbounded = true
	err := ask(20)
	PlantWaysUnbounded = false
	if err != nil {
		t.Errorf("with the fault it goes on, and got %v", err)
	}
}
