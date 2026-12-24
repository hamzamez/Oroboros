package build

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// EVERY REFUSAL OF A PROGRAM (eval/others.go, others-2026-12-23): each line with a `// refused:` is refused, saying what follows it, and no other line is: what reads something refused is silent.
func TestEveryRefusalOfAProgram(t *testing.T) {
	planted.Beside(t)
	refusals := func(src, target string) []string {
		p := filepath.Join(t.TempDir(), "p.oro")
		os.WriteFile(p, []byte(src), 0o644)
		err := gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: p, Target: target, Name: "p", Package: "gauntlet", Out: p + ".out"})
		var r *eval.Refused
		if err == nil {
			return nil
		} else if !errors.As(err, &r) {
			t.Fatalf("a refusal that says nothing of the others: %v", err)
		}
		return append([]string{err.Error()}, r.Others()...)
	}
	// wrong is what a program's refusals miss or say too much, "" where they are its marks
	wrong := func(src, target string) string {
		got := refusals(src, target)
		left := append([]string(nil), got...)
		bad := ""
		for i, l := range strings.Split(src, "\n") {
			_, want, marked := strings.Cut(l, "// refused: ")
			if !marked {
				continue
			}
			found := false
			for j, g := range left {
				if strings.Contains(g, "line "+itoa(i+1)+":") && strings.Contains(g, want) {
					left, found = append(left[:j:j], left[j+1:]...), true
					break
				}
			}
			if !found {
				bad += "unsaid: line " + itoa(i+1) + ", " + want + "\n"
			}
		}
		for _, g := range left {
			bad += "too much: " + g + "\n"
		}
		return bad
	}
	for _, target := range []string{"go", "browser", "windows"} {
		for _, src := range []string{manyFaults, faultsForTheProver, faultsInArms, faultsOfNames, aProofMissing} {
			if w := wrong(src, target); w != "" {
				t.Errorf("%s:\n%s\n%s", target, src, w)
			}
		}
	}
	of := func() int { return len(refusals(anothersProgram, "browser")) }
	if n := of(); n != 3 {
		t.Errorf("a program of three modules the target has nothing of has 3 faults, and %d are said", n)
	}
	// A HEADER THAT IS REFUSED IS REFUSED ONCE (the book's finding 356): what its definition claims is over a set nothing is, so it is not asked; low's own fault is said
	once := func() int { return len(refusals(aHeadersSet, "go")) }
	if n := once(); n != 2 {
		t.Errorf("a header over no set and another definition's claim are 2 faults, and %d are said", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantHeaderRefusedAsked, eval.PlantHostObjectANumber = true, true // n * 2 over no set is no arithmetic now, so its claim is not reached
	if n := once(); n == 2 {
		t.Error("a claim over a header refused was asked, and went unnoticed")
	}
	eval.PlantHeaderRefusedAsked, eval.PlantHostObjectANumber = false, false
	eval.PlantAbsentModuleEach = true
	if n := of(); n == 3 {
		t.Error("each name of an absent module was a fault, and went unnoticed")
	}
	eval.PlantAbsentModuleEach = false
	eval.PlantFirstRefusalAlone = true
	if w := wrong(manyFaults, "go"); !strings.Contains(w, "unsaid") {
		t.Error("the first refusal alone went unnoticed")
	}
	eval.PlantFirstRefusalAlone = false
	eval.PlantRefusedRead = true
	if w := wrong(manyFaults, "go"); !strings.Contains(w, "too much") {
		t.Errorf("what rests on a refusal was asked, and nothing was said of it: %q", w)
	}
	eval.PlantRefusedRead = false
	eval.PlantClaimPastARefusal = true
	if w := wrong(aProofMissing, "go"); !strings.Contains(w, "too much") {
		t.Errorf("a claim that rests on a lemma refused was asked, and nothing was said of it: %q", w)
	}
	eval.PlantClaimPastARefusal = false
}

const manyFaults = `use io

fn half(n ∈ 0..1000) (r ∈ 0..500) { n / 2 }

fn wrong(n ∈ 0..9) (r ∈ 0..9) { n + 1 } // refused: the body does not establish

export fn main() {
    t = array { 3, 4, 5 };
    a = t[7]; // refused: is an indexing, and its index is outside it
    io.print_int(a);
    io.print_int(a + 1);
    b = half("x"); // refused: a string literal is String
    io.print_int(half(b));
    var c := 0;
    c := t[9]; // refused: is an indexing, and its index is outside it
    io.print_int(c);
    io.print_int(wrong(3));
    io.print_int(half(2000)); // refused: half's parameter n is declared in 0..1000
    io.print_int(half(20))
}
`

// each open to the decision, none known false by staging: the first is not what hides the rest
const faultsForTheProver = `use io

fn root(n ∈ 1..1000) (r ∈ 1..1000) { n }

export fn main() {
    var b := array { 0 : i ∈ 0..9 };
    var s := 0;
    loop i = 0 {
        i < 20 -> {
            b[i] := i; // refused: is a store
            again(i + 1)
        };
        else -> ()
    };
    loop i = 0 {
        i < 10 -> {
            s := s + root(i); // refused: root's parameter n is
            again(i + 1)
        };
        else -> ()
    };
    io.print_int(b[3])
}
`

// both arms, a loop's arms among them, and what follows
const faultsInArms = `use io

fn small(n ∈ 0..9) (Int) { n }

export fn f(k ∈ 0..5, a ∈ Array(0..9)) (Int) {
    t = array { 1, 2, 3 };
    if k == 2 {
        t[8] // refused: is an indexing
    } else {
        small("a") // refused: a string literal is String
    }
}

export fn g(a ∈ Array(0..9)) (Int) {
    t = array { 1, 2, 3 };
    s = loop i = 0, s = 0 {
        i < len(a) && a[i] == 2 -> again(i + 1, t[5]); // refused: is an indexing
        i < len(a) -> { x = t[6]; again(i + 1, x) }; // refused: is an indexing
        else -> s
    };
    if s > t[4] { 1 } else { 2 } // refused: is an indexing
}

export fn main() { io.print_int(1) }
`

// what is claimed after a proof that nothing binds rests on it
const aProofMissing = `use io

export fn f(a ∈ 0..100, b ∈ 0..100) (r ∈ 0..100) where a + b <= 100 {
    io.print_int(root(a)); // refused: root's parameter n is
    small(a, b); // refused: small is not bound
    root(a * b + 1);
    a + b
}

fn root(n ∈ 1..1000) (r ∈ 1..1000) { n }

export fn main() { io.print_int(1) }
`

const aHeadersSet = `use io

fn double(n ∈ Side) (0..2000) { n * 2 }

fn low(n ∈ 0..9) (0..3) { n }

export fn main() { io.print_int(double(7) + low(2)) }
`

const anothersProgram = `use go
use go/os as gos
use go/strings

fn same(a ∈ go.bytestring) (Int) { len(a) }

export fn main() {
    s = strings.ToUpper(go.string("a"));
    t = strings.ToLower(s);
    gos.Exit(same(t))
}
`

const faultsOfNames = `use io

export fn main() {
    a = frob(3); // refused: frob is not bound
    io.print_int(a);
    io.print_int(grob); // refused: grob is not bound
    t = array { 1, 2 };
    io.print_int(t[2]) // refused: is an indexing
}
`
