package build

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/llvm"
	"github.com/hamzamez/oroboros/planted"
)

// A JUMP THAT ANSWERS ITS LOOP'S FIRST QUESTION GOES TO THE ANSWER (ir/llvm/thread.go), and the loop answers what it answered. Each loop here has two states and a table, and what is wanted is counted below in Go: a flag that
// is a number and one that is a truth value, a question whose answer is no, one asked by `<`, the arm that is come to holding a loop of its own and handing on what it read, and a jump to the arm out of a choice.
func TestAJumpThatAnswersTheQuestion(t *testing.T) {
	planted.Beside(t)
	const n = 40
	loops := []struct{ what, src string }{
		{"a number", "loop i = 0, s = 0, bad = 0 { bad == 1 -> again((i + 1) % 64, (s + 100 + i) % 65536, 0); i >= n -> s; else -> if t[i] == 3 { again(i, s, 1) } else { again(i + 1, (s + t[i]) % 65536, 0) } }"},
		{"a truth value", "loop i = 0, s = 0, bad = false { bad -> again((i + 1) % 64, (s + 100 + i) % 65536, false); i >= n -> s; else -> if t[i] == 3 { again(i, s, true) } else { again(i + 1, (s + t[i]) % 65536, false) } }"},
		{"no", "loop i = 0, s = 0, good = 1 { good != 0 -> if i >= n { s } else { if t[i] == 3 { again(i, s, 0) } else { again(i + 1, (s + t[i]) % 65536, 1) } }; else -> again((i + 1) % 64, (s + 100 + i) % 65536, 1) }"},
		{"less", "loop i = 0, s = 0, bad = 5 { bad < 2 -> again((i + 1) % 64, (s + 100 + i) % 65536, 7); i >= n -> s; else -> if t[i] == 3 { again(i, s, 1) } else { again(i + 1, (s + t[i]) % 65536, 6) } }"},
		{"a loop within", "loop i = 0, s = 0, bad = 0 { bad == 1 -> { h = loop j = 0, h = 0 { j >= 100 + i -> h; else -> again(j + 1, h + 1) }; again((i + 1) % 64, (s + h) % 65536, 0) }; i >= n -> s; else -> case t[i] { 3 -> again(i, s, 1); else -> again(i + 1, (s + t[i]) % 65536, 0) } }"},
	}
	var src strings.Builder
	src.WriteString("use io\nuse time\n")
	want := ""
	sum := 0
	for i := 0; i < n; i++ {
		if x := i * 7 % 5; x == 3 {
			sum += 100 + i
		} else {
			sum += x
		}
	}
	src.WriteString("export fn main() {\n    k = if time.unix() < 0 { 1 } else { 0 }\n    n = 40 - k\n    t = alloc(array { (i * 7 + k) % 5 : i ∈ 0..39 })\n")
	for i, l := range loops {
		fmt.Fprintf(&src, "    r%d = %s\n    io.print_int(r%d)\n", i, l.src, i)
		want += fmt.Sprintf("%d ", sum)
	}
	src.WriteString("}\n")
	prog, want := src.String(), strings.TrimSpace(want)
	answersOn(t, prog, want, "windows")
	if !planted.Due(t) {
		return
	}
	llvm.PlantEveryJumpAnswers = true
	got, err := runOnMayFail(t, prog, "windows")
	llvm.PlantEveryJumpAnswers = false
	if err == nil && strings.Join(strings.Fields(got), " ") == want {
		t.Error("PlantEveryJumpAnswers: a jump that says no goes to yes, and the sums are right all the same")
	}
}
