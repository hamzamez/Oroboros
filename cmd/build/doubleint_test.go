package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// A DOUBLE AGAINST AN INTEGER (the book's findings 148 and 149). Compared with a variable integer, a double is compared
// with the integer's own double, proven to be one; the branch's π relates neither to the other. Rounded onto ℤ it is
// an exact interior, which is not built, and is refused so.
func TestADoubleAgainstAnInteger(t *testing.T) {
	const src = `use io
export fn main() {
    loop i = 0 {
        i >= 4 -> ()
        else -> {
            x = round(F64, i * 0.5)
            io.print_line(if x == i { "same" } else if x > i { "more" } else { "less" })
            again(i + 1)
        }
    }
}
`
	const want = "same less less less"
	for _, target := range []string{"go", "browser", "java", "windows"} {
		if got, err := runOn(t, src, target); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", target, got, err, want)
		}
	}
	far := strings.Replace(src, "x == i", "x == 2^60 + i", 1)
	if _, err := buildAndRunNoExec(t, far, "go"); err == nil || !strings.Contains(err.Error(), "must be within ±2^53") {
		t.Errorf("an integer no double holds: want it refused as past 2^53, got %v", err)
	}
	ir.PlantPiOfAnInteger = true
	_, err := buildAndRunNoExec(t, src, "go")
	ir.PlantPiOfAnInteger = false
	if err == nil || !strings.Contains(err.Error(), "W6") {
		t.Errorf("with the π kept, want the verifier's W6, got %v: the case cannot fail", err)
	}
	const round = `use io
export fn main() {
    loop i = 0 {
        i >= 2 -> ()
        else -> { ignore(io.print_line(decimal(round(Int, round(F64, i * 0.5))))); again(i + 1) }
    }
}
`
	const reason = "a rounding onto Int of a double known at run time is not built"
	if _, err := buildAndRunNoExec(t, round, "go"); err == nil || !strings.Contains(err.Error(), reason) {
		t.Errorf("want it refused: %s, got %v", reason, err)
	}
	ir.PlantRoundOfADouble = true
	defer func() { ir.PlantRoundOfADouble = false }()
	if _, err := buildAndRunNoExec(t, round, "go"); err == nil || strings.Contains(err.Error(), reason) {
		t.Errorf("the fault must refuse it for another reason, got %v: the case cannot fail", err)
	}
}
