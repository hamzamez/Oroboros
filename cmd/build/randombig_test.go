package build

import (
	"fmt"
	"math/big"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/internal/randloop"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// The random loops are internal/randloop's, shared with the run over a heap (ir/heaprun_test.go).

// loopsProgram is one program of the seeds' loops, each printed at six points that reach it unknown, and what it prints.
func loopsProgram(seeds []int64) (src string, want []string) {
	points := [][2]int64{{0, 3}, {1, 1}, {2, 9}, {5, 2}, {8, 7}, {12, 4}}
	var b, calls strings.Builder
	b.WriteString("use io\n")
	vals := make([]func(n, k int64) *big.Int, len(seeds))
	for j, s := range seeds {
		def, val := randloop.Loop(s, fmt.Sprintf("f%d", j))
		b.WriteString(def)
		vals[j] = val
		fmt.Fprintf(&calls, "            io.print_int(f%d(n, k))\n", j)
	}
	arm := func(of int) string {
		t := strconv.FormatInt(points[len(points)-1][of], 10)
		for i := len(points) - 2; i >= 0; i-- {
			t = fmt.Sprintf("if q == %d { %d } else { %s }", i, points[i][of], t)
		}
		return t
	}
	fmt.Fprintf(&b, "export fn main() () {\n    loop q = 0 {\n        q >= %d -> ()\n        else -> {\n            n = %s\n            k = %s\n%s            again(q + 1)\n        }\n    }\n}\n",
		len(points), arm(0), arm(1), calls.String())
	for _, p := range points {
		for _, val := range vals {
			want = append(want, val(p[0], p[1]).String())
		}
	}
	return b.String(), want
}

// bigLoopsWrong are the seeds whose programs answer wrongly, or stop, on target.
func bigLoopsWrong(t *testing.T, target string, seeds []int64) map[int64]string {
	t.Helper()
	wrong := map[int64]string{}
	const each = 10
	for ; len(seeds) > 0; seeds = seeds[min(each, len(seeds)):] {
		now := seeds[:min(each, len(seeds))]
		src, want := loopsProgram(now)
		out, err := buildAndRun(t, src, target, "")
		if err != nil && !strings.Contains(err.Error()+out, "panic: ") {
			t.Fatalf("%s, seeds %v: %.1500s\n%s", target, now, err, src)
		}
		got := strings.Fields(out)
		for i, w := range want {
			s := now[i%len(now)]
			if i >= len(got) || got[i] != w {
				g := "nothing"
				if i < len(got) {
					g = got[i]
				}
				def, _ := randloop.Loop(s, "f")
				wrong[s] = fmt.Sprintf("%s, seed %d at point %d: %.60s, want %.60s\n%s", target, s, i/len(now), g, w, def)
			}
			if i >= len(got) {
				break
			}
		}
	}
	return wrong
}

func TestALoopsIntegersGoRound(t *testing.T) {
	planted.Beside(t)
	fresh, count := planted.Seed(t)%(1<<40), int64(planted.Sample(40)) // a quarter of the fresh draws in a plain run, and the fixed 20, which the faults below are seen by, where those are due
	if s := os.Getenv("ORO_SEED"); s != "" {
		fresh, _ = strconv.ParseInt(s, 10, 64)
	}
	if s := os.Getenv("ORO_SEEDS"); s != "" {
		count, _ = strconv.ParseInt(s, 10, 64)
	}
	var fixed, seeds []int64
	for k := int64(0); k < 20; k++ {
		fixed = append(fixed, k)
	}
	for k := int64(0); k < count; k++ {
		seeds = append(seeds, fresh+k)
	}
	if planted.Due(t) {
		seeds = append(seeds, fixed...)
	}
	for _, w := range bigLoopsWrong(t, "go", seeds) {
		t.Error(w)
	}
	t.Logf("%d programs, from seed %d", len(seeds), fresh)
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		what string
		p    *bool
	}{{"an object given back where it is read again", &ir.PlantPoolLive}, {"an object that goes round and is held", &ir.PlantPoolStored}} {
		*c.p = true
		wrong := bigLoopsWrong(t, "go", fixed)
		*c.p = false
		if t.Logf("%s: %d of %d wrong", c.what, len(wrong), len(fixed)); len(wrong) == 0 {
			t.Errorf("%s: no program answers wrongly, so the test cannot fail", c.what)
		}
	}
}

// On windows, whose integers of any size are the library's numerals, each program alone: accepted, every one, and answered right. 106 of 300 were refused for two steps of the library's, proven nowhere under their own
// parameters' sets and decided where they were copied, until 2026-12-14 (law-2026-12-14, fits-2026-12-14).
func TestALoopsIntegersOnWindows(t *testing.T) {
	t.Parallel()
	fresh, count := planted.Seed(t)%(1<<40), int64(planted.Sample(16))
	if s := os.Getenv("ORO_SEED"); s != "" {
		fresh, _ = strconv.ParseInt(s, 10, 64)
	}
	if s := os.Getenv("ORO_SEEDS"); s != "" {
		count, _ = strconv.ParseInt(s, 10, 64)
	}
	at := int64(0)
	defer func() { // a program that dies ends the test where it is run
		if t.Failed() {
			t.Logf("at seed %d", at)
		}
	}()
	for s := fresh; s < fresh+count; s++ {
		at = s
		src, want := loopsProgram([]int64{s})
		out, err := buildAndRun(t, src, "windows", "")
		if err != nil {
			t.Errorf("seed %d: %.900s\n%s", s, err, src)
			continue
		}
		got := strings.Fields(out)
		for i, w := range want {
			if i >= len(got) || got[i] != w {
				t.Errorf("seed %d at point %d: want %.80s, got %.200v\n%s", s, i, w, got, src)
				break
			}
		}
	}
	t.Logf("%d programs from seed %d", count, fresh)
}

// WHAT NOTHING READS IS SAID SO (ir/golang/unread.go; pidigits-2026-12-13): Go refuses a variable that is not used. A buffer whose every read is known, a loop's variable that is only handed to itself, and a
// digit of a value in two words, each left one. Found by the random programs.
func TestWhatNothingReadsIsSaidSo(t *testing.T) {
	digit, _ := guardProgram(250612706)
	for _, c := range []struct {
		what, src string
	}{
		{"a buffer whose reads are known", "use io\nfn f(n ∈ 0..12) (Int) {\n    var p := array { 0 : _ ∈ 0..12 }\n    n + p[3] * 0\n}\nexport fn main() () { loop q = 0 { q >= 2 -> (); else -> { io.print_int(f(q)); again(q + 1) } } }\n"},
		{"a variable handed to itself", "use io\nfn f(n ∈ 0..12, k ∈ 1..9) (Int) {\n    loop i = 0, b1 = k * 10^30, b2 = 4, b3 = k {\n        i >= n -> b1 + i - b2\n        else -> {\n" +
			"            if b1 - b1 < 6 { x = b2 + k - (i + 1); again(i + 1, x, b2, x) } else { again(i + 1, b2 % 10^300, b3 % 10^300, b3) }\n        }\n    }\n}\nexport fn main() () { loop q = 0 { q >= 2 -> (); else -> { io.print_int(f(q, q + 1)); again(q + 1) } } }\n"},
		{"a digit of a value in two words", digit}, // as the random guards met it
	} {
		if _, err := buildAndRun(t, c.src, "go", ""); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		if c.src == digit { // its value is in a word since 2026-12-14 (ir/demand.go), and no program is known now whose digit is left
			continue
		}
		golang.PlantUnreadLeft, ir.PlantRingUnread = true, true // what is asked of a value (ir/demand.go) leaves fewer unread
		if _, err := buildAndRun(t, c.src, "go", ""); err == nil {
			t.Errorf("%s: with the fault Go is to refuse it, got %v", c.what, err)
		}
		golang.PlantUnreadLeft, ir.PlantRingUnread = false, false
	}
}

// A NUMERAL SAID ONCE MORE TO BE AN INT KEEPS ITS DIGITS (meetF, whose fault TestAMeetKeepsWhatEitherSays plants): what the random loops found, cut down. Its remainder compares the digits of two numerals, and one's were of any size.
func TestAnIntSaidAgainKeepsItsDigits(t *testing.T) {
	t.Parallel()
	const src = `use io
export fn main() () {
    loop q = 0 {
        q >= 4 -> ()
        else -> {
            last = loop i = 0, b = 4 { i >= q -> b; else -> again(i + 1, ((q + 1) % 7 - (2 + b)) % 10^300) }
            io.print_int(last)
            again(q + 1)
        }
    }
}
`
	out, err := buildAndRun(t, src, "windows", "")
	if got := strings.Join(strings.Fields(out), " "); err != nil || got != "4 -4 4 -2" {
		t.Errorf("%q %v", got, err)
	}
}

// A JUMP NO RUN MAKES PASSES ANYTHING (seed 77310044 of the loops above, 2026-12-26): k ∈ 1..9 is given to b in an arm no run enters, and b, held in two words, is proven in 10^30..9·10^30 of the jumps that are made. windows' IR did not verify.
func TestAJumpNoRunMakesPassesAnything(t *testing.T) {
	planted.Beside(t)
	const src = `use io
fn f(n ∈ 0..12, k ∈ 1..9) (Int) {
    loop i = 0, b = k * 10^30 {
        i >= n -> 1
        else -> { if b > 5 { b % 7 } else { if b % 2 == 0 { again(i + 1, k) } else { 0 } } }
    }
}
export fn main() () {
    loop q = 0 { q >= 3 -> (); else -> { io.print_int(f(q, q + 3)); again(q + 1) } }
}
`
	want := "1\n4\n5" // 4·10^30 mod 7 and 5·10^30 mod 7, 10^30 being 1
	for _, target := range []string{"windows", "go", "browser"} {
		if got, err := runOnMayFail(t, src, target); err != nil || strings.Join(strings.Fields(got), "\n") != want {
			t.Errorf("%s: %q, %v; want %s", target, got, err, want)
		}
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantUnrunJumpTyped = true
	defer func() { ir.PlantUnrunJumpTyped = false }()
	if _, err := runOnMayFail(t, src, "windows"); err == nil || !strings.Contains(err.Error(), "a loop parameter") {
		t.Errorf("the jump passed as it is written: %v; the test sees nothing", err)
	}
}
