package build

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/ir/golang"
	"github.com/hamzamez/oroboros/planted"
)

// A CHAIN OF TESTS OF ONE NUMBER IS A SWITCH on Go (ir/golang/switch.go), where Go makes a table of it, and an arm that ends the loop ends the loop. A constant that is asked twice is the first arm's, and what is asked of two numbers, or of constants
// far apart, stays as it was.
func TestAChainIsASwitch(t *testing.T) {
	planted.Beside(t)
	const head = "use io\nuse time\n"
	// a machine of nine instructions over a table: 3 stops it from within a loop in a loop's arm, 8 as the last arm
	const machine = head + `fn run(code, n) (Int) {
    loop pc = 0, a = 1, k = 0 {
        k >= n -> 0 - a
        else -> {
            c = code[pc mod len(code)]
            case {
                c == 0 -> again(pc + 1, (a + 1) mod 1000, k + 1)
                c == 1 -> again(pc + 1, a * 2 mod 1000, k + 1)
                c == 2 -> again(pc + 2, a, k + 1)
                c == 3 -> a + 5000
                c == 4 || c == 5 -> again(pc + 1, a * 3 mod 1000, k + 1)
                c == 6 -> { s = loop i = 0, s = 0 { i < a mod 7 -> if s > 9 { s } else { again(i + 1, s + i) }; else -> s }; again(pc + 1, (a + s) mod 1000, k + 1) }
                c == 7 -> again(pc + 3, (a + 11) mod 1000, k + 1)
                c == 1 -> again(pc + 1, 0, k + 1)
                c == 8 -> a + 7000
                else -> again(pc + 1, (a + 100) mod 1000, k + 1)
            }
        }
    }
}
export fn main() {
    z = time.unix() mod 1
    io.print_int(run(alloc(array { (i * i + z) mod 8 mod 3 + i mod 2 * 5 : i ∈ 0..30 }), 40))
    io.print_int(run(alloc(array { if i < 9 + z { (i * 4) mod 7 mod 3 } else { 3 } : i ∈ 0..12 }), 40))
    io.print_int(run(alloc(array { if i < 9 + z { 9 - i mod 3 } else { 8 } : i ∈ 0..12 }), 40))
    io.print_int(run(alloc(array { 1 + z : _ ∈ 0..2 }), 5))
}
`
	// computed by hand of the same steps in Go
	run := func(code []int, n int) int {
		pc, a := 0, 1
		for k := 0; k < n; k++ {
			switch c := code[pc%len(code)]; c {
			case 0:
				pc, a = pc+1, (a+1)%1000
			case 1:
				pc, a = pc+1, a*2%1000
			case 2:
				pc += 2
			case 3:
				return a + 5000
			case 4, 5:
				pc, a = pc+1, a*3%1000
			case 6:
				s := 0
				for i := 0; i < a%7 && s <= 9; i++ {
					s += i
				}
				pc, a = pc+1, (a+s)%1000
			case 7:
				pc, a = pc+3, (a+11)%1000
			case 8:
				return a + 7000
			default:
				pc, a = pc+1, (a+100)%1000
			}
		}
		return -a
	}
	table := func(n int, f func(i int) int) (xs []int) {
		for i := range n {
			xs = append(xs, f(i))
		}
		return
	}
	first := func(i, end, x int) int {
		if i < 9 {
			return x
		}
		return end
	}
	var want []string
	for _, x := range []int{run(table(31, func(i int) int { return i*i%8%3 + i%2*5 }), 40), run(table(13, func(i int) int { return first(i, 3, i*4%7%3) }), 40),
		run(table(13, func(i int) int { return first(i, 8, 9-i%3) }), 40), run([]int{1, 1, 1}, 5)} {
		want = append(want, strconv.Itoa(x))
	}
	emitted := func(src string) string { // in this process, whose faults are read
		t.Helper()
		p, out := filepath.Join(t.TempDir(), "p.oro"), filepath.Join(t.TempDir(), "p.go")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := gen.Run(gen.Options{Target: "go", Name: "t", Package: "main", Out: out, Targets: "../../targets", Path: "../../lib", Src: p}); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(out)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	text := emitted(machine)
	for _, has := range []string{"switch ", "case 4, 5:", "break loop1", "default:"} {
		if !strings.Contains(text, has) {
			t.Errorf("no %q in\n%.3000s", has, text)
		}
	}
	answers := func() string { return strings.Join(strings.Fields(ownedRun(t, "go", machine, "")), " ") }
	if got := answers(); got != strings.Join(want, " ") {
		t.Errorf("the machine answers %s, want %s", got, strings.Join(want, " "))
	}
	// what Go makes no table of stays a chain: eight constants, one of them far; and where eight follow the far one, they are the switch
	seven := strings.Replace(machine, "c == 8 -> a + 7000\n", "", 1)
	if s := emitted(strings.Replace(seven, "c == 0 ->", "c == 800 ->", 1)); strings.Contains(s, "switch v") {
		t.Error("constants far apart are a switch")
	}
	if s := emitted(strings.Replace(machine, "c == 0 ->", "c == 800 ->", 1)); !strings.Contains(s, "== 800") || !strings.Contains(s, "switch v") {
		t.Error("the eight after a far one are no switch")
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantSwitchTakesTheBreak = true
	if got := answers(); got == strings.Join(want, " ") {
		t.Errorf("PlantSwitchTakesTheBreak: an arm's break leaves the switch and the loop goes on, and the answers are right: %s", got)
	}
	golang.PlantSwitchTakesTheBreak = false
	golang.PlantChainWritten = true
	if s := emitted(machine); strings.Contains(s, "switch v") {
		t.Error("PlantChainWritten: a switch is written")
	}
	golang.PlantChainWritten = false
}
