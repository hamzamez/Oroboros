package gen

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// knobs is a library of objects each made by one call and ended by another.
const knobs = `provides windows knob {
    pub set Word = -2^31..2^31-1
    pub set Knob = host "KNOB__*"
    pub fn made(n ∈ Word) (d ∈ Option(Knob)) ensure d ↦ _ { host expr call MakeKnob(n) niche NULL lib "knob" }
    pub fn sure(n ∈ Word) (d ∈ Knob) ensure d ↦ _ { host expr call SureKnob(n) lib "knob" }
    pub fn look(d ∈ Knob) (r ∈ Word) ensure d' ↦ _ { host expr call LookKnob(d) lib "knob" }
    pub fn close(d ∈ Knob) () where d ↦ _ { host stmt call CloseKnob(d) lib "knob" }
}
`

// knobsAsked is what is refused of a program over knobs, "" where nothing is: with each body apart, or written out at its calls. stands is whether the program stood with its bodies apart.
func knobsAsked(t *testing.T, src string, apart bool) (bad string, stands bool) {
	t.Helper()
	defer func(n int) { eval.CloseFrom = n }(eval.CloseFrom)
	if eval.CloseFrom = 0; apart {
		eval.CloseFrom = 1
	}
	was := eval.Bodies.Fell.Get() + eval.Bodies.Opened.Get()
	if _, err := surfaceGen(t, "windows", map[string]string{"knob/windows.oro": knobs, "p.oro": src}); err != nil {
		bad = err.Error()
	}
	return bad, apart && eval.Bodies.Fell.Get()+eval.Bodies.Opened.Get() == was
}

// under is a program whose `shut` is given an `Option`, or a number that says whether to, and whose main does BODY with a knob it was given.
func under(shut, body string) string {
	const count = "    k = loop i = 0 invariant 0 <= i && i <= n { i >= n -> i; else -> again(i + 1) }\n"
	return "use io\nuse time\nuse knob\n" +
		"fn shut(h, n ∈ 0..9) (0..9) {\n" + count + "    case h { 'some(x) -> { io.print_int(knob.look(x)); " + shut + " }; 'none -> io.print_int(k) }\n    k\n}\n" +
		"fn last(c ∈ 0..3, x ∈ knob.Knob, n ∈ 0..9) (0..9) {\n" + count + "    if c == 1 { knob.close(x) } else { io.print_int(knob.look(x)) }\n    k\n}\n" +
		"export fn main() () {\n    n = if time.unix() < 0 { 3 } else { 5 }\n    h = knob.made(n)\n    " + body + "\n    io.print_int(shut(knob.made(n + 1), n))\n}\n"
}

// A BODY TAKES UNDER A TAG (ir/bodygives.go): one that closes what an `Option` holds, or closes where a number says so, stands, and its callers know when the knob is gone. A knob never closed, closed twice or read after is refused as where the
// body is written out.
func TestABodyTakesUnderATag(t *testing.T) {
	const closes, whole, some = "knob.close(x)", "io.print_int(shut(h, n))", "case h { 'some(x) -> { %s }; 'none -> () }"
	in := func(s string) string { return fmt.Sprintf(some, s) }
	// one that closes it too on a path that never asks the number: no number tells where, and the body goes back to its calls
	sometimes := strings.Replace(under(closes, in("io.print_int(last(0, x, n)); knob.close(x)")), "if c == 1 { knob.close(x) } else", "if n > 4 { knob.close(x) } else if c == 1 { knob.close(x) } else", 1)
	stand := []string{
		under(closes, whole),
		under(closes, in("io.print_int(last(0, x, n)); io.print_int(last(1, x, n))")),
		under(closes, in("c = if n == 3 { 1 } else { 0 }; io.print_int(last(c, x, n)); if c == 0 { knob.close(x) } else { () }")),
	}
	refused := []struct{ src, why string }{
		{under("()", whole), "is not given up on every path"},                                                          // never
		{under("if n > 4 { "+closes+" } else { () }", whole), "is not given up on every path"},                         // on one path of two
		{under(closes, in("io.print_int(last(0, x, n))")), "is not given up on every path"},                            // where the number says it stays
		{under(closes, in("io.print_int(last(2, x, n)); io.print_int(last(3, x, n))")), "is not given up on every"},    // of two others
		{under(closes, whole+"; "+in(closes)), "is given up again"},                                                    // twice, here and there
		{under(closes, in("io.print_int(last(1, x, n)); io.print_int(last(1, x, n))")), "after knob.close"},            // twice, there
		{under(closes, whole+"; "+in("io.print_int(knob.look(x))")), "is read after"},                                  // read after
		{under(closes, in("io.print_int(last(1, x, n)); io.print_int(last(0, x, n))")), "is read after"},               // and there
		{under(closes, in("c = if n == 3 { 1 } else { 0 }; io.print_int(last(c, x, n))")), "is not given up on every"}, // where nobody asks the number after
		{sometimes, "is given up again"},
	}
	for _, src := range stand {
		if bad, _ := knobsAsked(t, src, false); bad != "" {
			t.Fatalf("written out it is refused: %s\n%s", bad, src)
		}
		if bad, stands := knobsAsked(t, src, true); bad != "" || !stands {
			t.Errorf("apart: refused %q, stands %v\n%s", bad, stands, src)
		}
	}
	for _, r := range refused {
		for _, apart := range []bool{false, true} {
			if bad, _ := knobsAsked(t, r.src, apart); !strings.Contains(bad, r.why) {
				t.Errorf("apart %v: want %q, got %q\n%s", apart, r.why, bad, r.src)
			}
		}
	}
	for _, c := range []struct {
		name  string
		ps    []*bool
		src   string
		wrong bool // it is then accepted, and nobody closes the knob or two do; else the bodies are opened
	}{
		{"PlantTakesWhereUnfound", []*bool{&ir.PlantTakesWhereUnfound}, stand[0], false},
		{"PlantTakenUnderNoTag", []*bool{&ir.PlantTakenUnderNoTag}, refused[2].src, true},
		{"PlantTakenByABodyUnasked", []*bool{&ir.PlantTakenByABodyUnasked}, refused[1].src, true},
		{"PlantTakesWhereGuessed and PlantTakenWhateverTheTag", []*bool{&ir.PlantTakesWhereGuessed, &ir.PlantTakenWhateverTheTag}, sometimes, true},
	} {
		planting(t, c.ps, func() {
			if bad, stands := knobsAsked(t, c.src, true); c.wrong && bad != "" || !c.wrong && stands {
				t.Errorf("%s is not seen: %q, stands %v", c.name, bad, stands)
			}
		})
	}
}

// A BODY TELLS WHAT ITS TEXT SAYS IS NEW. `made` stands at its call in `one`, for nothing says of all it is given that q is not p, and brings its `ensure r ↦ _` with it; `one` answers that knob, and its own callers are to hear of it.
func TestABodyTellsWhatItsTextSays(t *testing.T) {
	src := func(ensure, end string) string {
		const count = "    k = loop i = 0 invariant 0 <= i && i <= n { i >= n -> i; else -> again(i + 1) }\n"
		return "use io\nuse time\nuse knob\n" +
			"fn made(q ∈ 0..9, p ∈ 0..9, n ∈ 0..9) (r ∈ knob.Knob) " + ensure + " {\n" + count + "    knob.sure(k + 100 / (q - p))\n}\n" +
			"fn one(q ∈ 0..9, p ∈ 0..9, n ∈ 0..9) (knob.Knob) where q > p {\n" + count + "    io.print_int(k)\n    made(q, p, k)\n}\n" +
			"export fn main() () {\n    n = if time.unix() < 0 { 3 } else { 5 }\n    x = one(n + 1, n, n)\n    io.print_int(knob.look(x))\n    " + end + "\n}\n"
	}
	for _, ensure := range []string{"ensure r ↦ _", ""} {
		for _, apart := range []bool{false, true} {
			if bad, _ := knobsAsked(t, src(ensure, "knob.close(x)"), apart); bad != "" {
				t.Errorf("apart %v, %q: refused: %s", apart, ensure, bad)
			}
			if bad, _ := knobsAsked(t, src(ensure, "()"), apart); !strings.Contains(bad, "is not given up on every path") {
				t.Errorf("apart %v, %q: a knob is never closed, and got %q", apart, ensure, bad)
			}
		}
	}
	planting(t, []*bool{&ir.PlantBodySaysToNobody, &ir.PlantFoundClaimsStay}, func() { // each of the two is enough alone
		if bad, _ := knobsAsked(t, src("ensure r ↦ _", "()"), true); bad != "" {
			t.Errorf("PlantBodySaysToNobody and PlantFoundClaimsStay are not seen: %q", bad)
		}
	})
	if bad, stands := knobsAsked(t, src("", "knob.close(x)"), true); bad != "" || stands {
		t.Errorf("one body of two is to go back to its calls: %q, %v", bad, stands)
	}
	// And what a body was told of its parameters goes with it. `some` closes the knob on a path that no number tells apart, and stands at its call; main was then told that it is given that knob, and was refused with all it calls.
	const count = "    k = loop i = 0 invariant 0 <= i && i <= n { i >= n -> i; else -> again(i + 1) }\n"
	some := "use io\nuse time\nuse knob\n" +
		"fn some(h, n ∈ 0..9) (0..9) {\n" + count + "    case h { 'some(x) -> if n > 4 { knob.close(x) } else { io.print_int(knob.look(x)) }; 'none -> () }\n    k\n}\n" +
		"fn beside(n ∈ 0..9) (0..9) {\n" + count + "    io.print_int(k)\n    k\n}\n" +
		"export fn main() () {\n    n = if time.unix() < 0 { 3 } else { 5 }\n    h = knob.made(beside(n))\n    io.print_int(some(h, n))\n    if n > 4 { () } else { case h { 'some(x) -> knob.close(x); 'none -> () } }\n}\n"
	fell := func() bool {
		was := eval.Bodies.Fell.Get()
		if bad, _ := knobsAsked(t, some, true); bad != "" {
			t.Errorf("refused: %s\n%s", bad, some)
		}
		return eval.Bodies.Fell.Get() > was
	}
	if fell() {
		t.Errorf("no body stood, and one alone does not\n%s", some)
	}
	planting(t, []*bool{&ir.PlantFoundClaimsStay}, func() {
		if !fell() {
			t.Errorf("PlantFoundClaimsStay is not seen")
		}
	})
}

// drawnKnobs is a program of definitions that are given a knob, or an `Option` of one, and close it, look at it, hand it on or do nothing, under choices of what they are given.
func drawnKnobs(seed int64) string {
	r := rand.New(rand.NewSource(seed))
	pick := func(xs ...string) string { return xs[r.Intn(len(xs))] }
	var b strings.Builder
	var opts, bare []string
	number := func() string { return pick("c", "0", "0", "1", "1") }
	var use, stmt func(depth int) string
	use = func(depth int) string { // of x, a knob
		switch k := r.Intn(12); {
		case k < 4:
			return "knob.close(x)"
		case k < 6:
			return "if " + pick("c == 1", "c == 1", "c != 0") + " { knob.close(x) } else { io.print_int(knob.look(x)) }"
		case k < 7:
			return "io.print_int(knob.look(x))"
		case k < 9 && len(bare) > 0:
			return "io.print_int(" + pick(bare...) + "(" + number() + ", x, n))"
		case k < 11 && depth > 0:
			return "if " + pick("c == 1", "c == 1", "n > 4", "c != 0") + " { " + use(depth-1) + " } else { " + use(depth-1) + " }"
		case depth > 0:
			return use(depth-1) + "; " + use(depth-1)
		}
		return "io.print_int(n)"
	}
	stmt = func(depth int) string { // of h, an Option
		switch k := r.Intn(12); {
		case k < 5:
			return "case h { 'some(x) -> { " + use(1) + " }; 'none -> " + pick("()", "io.print_int(c)") + " }"
		case k < 8 && len(opts) > 0:
			return "io.print_int(" + pick(opts...) + "(" + number() + ", h, n))"
		case k < 10 && depth > 0:
			return "if " + pick("c == 1", "n > 4", "c != 0") + " { " + stmt(depth-1) + " } else { " + stmt(depth-1) + " }"
		case k < 11 && depth > 0:
			return stmt(depth-1) + "; " + stmt(depth-1)
		}
		return "case h { 'some(x) -> { " + use(2) + " }; 'none -> () }"
	}
	b.WriteString("use io\nuse time\nuse knob\n")
	for i := range 1 + r.Intn(3) {
		ty, body, names := " ∈ knob.Knob", use, &bare
		if r.Intn(2) == 0 {
			ty, body, names = "", stmt, &opts
		}
		name, x := fmt.Sprintf("f%d", i), "x"
		if ty == "" {
			x = "h"
		}
		s := body(2)
		fmt.Fprintf(&b, "fn %s(c ∈ 0..2, %s%s, n ∈ 0..9) (0..9) {\n    k = loop i = 0 invariant 0 <= i && i <= n { i >= n -> i; else -> again(i + 1) }\n    %s\n    k\n}\n", name, x, ty, s)
		*names = append(*names, name)
	}
	b.WriteString("export fn main() () {\n    n = if time.unix() < 0 { 3 } else { 5 }\n    c = if n == 3 { 1 } else { 0 }\n    h = knob.made(n)\n    " + stmt(2) + "\n}\n")
	return b.String()
}

// THE TWO COMPILES SAY ONE THING of a program that is given objects to end: with each body apart, whose header is found, and with each written out at its calls, where nothing is found and every path is walked. Many: ORO_KNOBS=2000.
func TestBodiesApartEndWhatTheyAreGivenAlike(t *testing.T) {
	from, n := planted.Seed(t)%1_000_000_000, planted.Sample(48)
	if v := os.Getenv("ORO_KNOBS"); v != "" {
		n, _ = strconv.Atoi(v)
	}
	right, wrong, standing := 0, 0, 0
	for s := from; s < from+int64(n); s++ {
		src := drawnKnobs(s)
		out, _ := knobsAsked(t, src, false)
		in, stands := knobsAsked(t, src, true)
		switch {
		case (out == "") != (in == ""):
			t.Errorf("seed %d: written out %q, apart %q\n%s", s, out, in, src)
		case out != "" && !strings.Contains(out, "give"):
			t.Errorf("seed %d is refused for something else: %s\n%s", s, out, src)
		case out != "":
			wrong++
		default:
			if right++; stands {
				standing++
			}
		}
	}
	t.Logf("%d programs from seed %d: %d right, %d of them with every body apart, and %d wrong", n, from, right, standing, wrong)
	if n >= 48 && (right < n/8 || wrong < n/8 || standing < right/2) {
		t.Errorf("the search asks too little of one of them")
	}
	// each fault has one of these accepted with a knob that nobody closes, or two do
	for _, c := range []struct {
		name  string
		p     *bool
		seeds []int64
	}{{"PlantTakenByABodyUnasked", &ir.PlantTakenByABodyUnasked, []int64{3, 14, 27}}, {"PlantTakenUnderNoTag", &ir.PlantTakenUnderNoTag, []int64{27, 28, 71}}} {
		planting(t, []*bool{c.p}, func() {
			for _, s := range c.seeds {
				if bad, _ := knobsAsked(t, drawnKnobs(s), true); bad == "" {
					return
				}
			}
			t.Errorf("%s is not seen by the search", c.name)
		})
	}
}
