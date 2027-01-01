package eval_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// TestWhatAProgramIsCompiledAgainForIsSaid: a program whose definitions do not stand compiled once is compiled again with every call written out, and is told for what. The raylib session's printer took two minutes for the end of one number
// (the book's B129), and nothing said so. A small program's second compile is a moment, and is not told of.
func TestWhatAProgramIsCompiledAgainForIsSaid(t *testing.T) {
	var lines strings.Builder
	for k := 1; k <= 25; k++ {
		fmt.Fprintf(&lines, "    io.print_int((n * %d + %d) %% %d)\n", k, 7*k, k+11)
	}
	src := `use io
use time
fn pad(k ∈ 0..2^62) () { io.print_int(k) }
fn show(n ∈ 0..2^20, a ∈ 0..2^62, b ∈ 0..2^62) () {
` + lines.String() + `    pad(a * b)
}
export fn main() {
    k = if time.unix() < 0 { 2 } else { 8 }
    show(k, 3, 2^58 + k)
    show(k + 1, 2^58 + k, 3)
}
`
	file := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	told := func(from int) string {
		was := eval.ToldFrom
		eval.ToldFrom = from
		defer func() { eval.ToldFrom = was }()
		before := eval.Bodies.Fell.Get()
		var notes []string
		if _, err := compileWith("go", file, "", "gen", false, func(s string) { notes = append(notes, s) }); err != nil {
			t.Fatal(err)
		}
		if eval.Bodies.Fell.Get() == before {
			t.Fatal("the program stands with its bodies apart, so nothing is asked of its note")
		}
		for _, n := range notes {
			if strings.HasPrefix(n, "compiled twice") {
				return n
			}
		}
		return ""
	}
	if n := told(100); !strings.Contains(n, "show, line 30: ") || !strings.Contains(n, "a * b") {
		t.Errorf("the note names neither the claim nor its line: %q", n)
	}
	if n := told(5000); n != "" {
		t.Errorf("a small program is told of its second compile: %s", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantSecondCompileUnsaid = true
	defer func() { eval.PlantSecondCompileUnsaid = false }()
	if n := told(100); n != "" {
		t.Errorf("with the fault on it is told still: %s", n)
	}
}
