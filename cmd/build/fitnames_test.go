package build

import (
	"math/big"
	"os/exec"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A HOST WROTE IS NO ZERO, to the question whether a number is of a word as to a claim (ir/prove.go, eraseAfter). Windows writes the command line into a buffer made of zeros; the names that tell the two contents apart went with the claims, and the
// fits were asked after. Each argument was then empty, no byte of one was ever come to, and 10^29 fitted a word: fifty 9s answered 1796132416133100264.
func TestWhatAHostWroteIsNoZero(t *testing.T) {
	const src = `use io
use os
export fn main() {
    a = os.Args()
    loop i = 1 { i >= len(a) -> (); else -> {
        b = utf8_encode(a[i])
        n = loop j = 0, n = 0 {
            j >= len(b) -> n
            b[j] < 48 || n >= 10^29 -> 0
            else -> again(j + 1, n * 3 + 10)
        }
        ignore(io.print_line(decimal(n)))
        again(i + 1) } }
}
`
	want := func(steps int) string {
		n := new(big.Int)
		for range steps {
			n.Add(n.Mul(n, big.NewInt(3)), big.NewInt(10))
		}
		return n.String()
	}
	answers := func(target string) string {
		exe, err := buildOnly(t, src, target)
		if err != nil {
			return err.Error()
		}
		out, err := exec.Command(exe, "99", strings.Repeat("9", 50)).CombinedOutput()
		if err != nil {
			return err.Error()
		}
		return strings.Join(strings.Fields(string(out)), " ")
	}
	right := want(2) + " " + want(50)
	for _, target := range bothWindows {
		if got := answers(target); got != right {
			t.Errorf("%s: %s, want %s", target, got, right)
		}
	}
	if got := answers("go"); got != right {
		t.Errorf("go: %s, want %s", got, right)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNamesGoneBeforeFits = true
	defer func() { ir.PlantNamesGoneBeforeFits = false }()
	if got := answers("windows"); got == right {
		t.Error("the names gone before the fits, and it is right still: this cannot see it")
	}
}
