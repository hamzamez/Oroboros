package build

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A CLAIM THAT IS REFUSED IS SAID ONCE, AND ASKED ONCE (eval/others.go, unrefused): three definitions call worked, whose claim is false, and it is met while the first of them is decided.
// The refusal is worked's, at worked's line, whoever asked first, and what calls it is asked nothing. The fault says the same words, which are merged, and proves it again at each caller:
// so it is the claims asked that are compared, of the whole process, and the test runs beside no other.
func TestARefusedClaimIsSaidOnce(t *testing.T) {
	defer func(was bool) { ir.NoCache = was }(ir.NoCache)
	ir.NoCache = true // the claims are counted
	p := filepath.Join(t.TempDir(), "p.oro")
	os.WriteFile(p, []byte(aClaimOfThree), 0o644)
	said := func() (words []string, asked int) {
		was := ir.ClaimsAsked.Get()
		err := gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: p, Target: "go", Name: "p", Package: "gauntlet", Out: p + ".out"})
		var r *eval.Refused
		if !errors.As(err, &r) {
			t.Fatalf("not refused as a program is: %v", err)
		}
		words = append([]string{err.Error()}, r.Others()...)
		return words, ir.ClaimsAsked.Get() - was
	}
	got, once := said()
	if len(got) != 1 || !strings.Contains(got[0], "worked") || !strings.Contains(got[0], "does not establish") {
		t.Errorf("one claim is false, and %d refusals are said:\n%s", len(got), strings.Join(got, "\n"))
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRefusedOfWhoAsked = true
	eval.PlantFalseClaimForgotten = true // or what was found false is false to whoever asks again, whosever it is kept as (eval/define.go)
	defer func() { eval.PlantRefusedOfWhoAsked, eval.PlantFalseClaimForgotten = false, false }()
	if _, again := said(); again <= once {
		t.Errorf("a refusal kept as the asker's asked %d claims, and as its own %d: it went unnoticed", again, once)
	} else {
		t.Logf("%d claims asked, and %d with the refusal kept as the asker's", once, again)
	}
}

const aClaimOfThree = `use os
use io

fn first(t ∈ Array(0..9), k ∈ Nat) (r ∈ Nat) where 2 * k + 1 < len(t) ensure r < len(t) { worked(k) }

fn second(t ∈ Array(0..9), k ∈ Nat) (r ∈ Nat) where 2 * k + 2 < len(t) ensure r < len(t) { worked(k) + 1 }

fn third(k ∈ 0..100) (r ∈ 1..201) { worked(k) }

fn worked(k ∈ Nat) (r ∈ Nat) ensure r == 2 * k + 1 { 2 * k + 2 }

export fn main() {
    n = len(os.Args())
    t = array { k mod 10 : k ∈ 0..n + 300 }
    io.print_int(first(t, n mod 100) + second(t, n mod 100) + third(n mod 100))
}
`
