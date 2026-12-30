package eval_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// nest is four loops, one in the other, over a buffer. still is handed round by the third and never changed: no variable of it.
const nest = `export fn f(n ∈ 0..9) (Int) {
    var b := array { 0 : _ ∈ 0..9 }
    loop i = 0 {
        i >= n -> ()
        else -> {
            loop j = 0 {
                j >= n -> ()
                else -> {
                    loop k = 0, still = 7 {
                        k >= n -> ()
                        else -> {
                            loop l = 0 { l >= n -> (); else -> { b[l] := (i + j + k + still) mod 9; again(l + 1) } }
                            again(k + 1, still)
                        }
                    }
                    again(j + 1)
                }
            }
            again(i + 1)
        }
    }
    b[n]
}
`

// nestOf compiles the nest, and gives its text and how many rounds its loops were staged in.
func nestOf(t *testing.T) (string, int) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "p.oro")
	if err := os.WriteFile(p, []byte(nest), 0o644); err != nil {
		t.Fatal(err)
	}
	from := eval.LoopRounds.Get()
	us, err := compile("go", p, "", "gen", false)
	if err != nil {
		t.Fatal(err)
	}
	text := ""
	for _, u := range us {
		text += u.Code
	}
	return text, eval.LoopRounds.Get() - from
}

// A NEST OF LOOPS IS STAGED ONCE A DEPTH, AND NOT ONCE A CHOICE OF ROUNDS (warm.go): four loops in 2 + 3 + 4 + 5 rounds where they were 2 + 4 + 8 + 16. FAULT: each begins from nothing in every round of the one around it, and the text is the same.
func TestANestOfLoopsIsStagedOnceADepth(t *testing.T) {
	text, n := nestOf(t)
	if n != 2*(2+3+4+5) { // an entry is staged twice: its claims decided, and then with them decided (compile.go)
		t.Errorf("%d rounds, want 28", n)
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantLoopColdEachRound = true
	defer func() { eval.PlantLoopColdEachRound = false }()
	cold, m := nestOf(t)
	t.Logf("%d rounds, and from nothing %d", n, m)
	if m < 2*n {
		t.Errorf("%d rounds, and from nothing %d: want half at most", n, m)
	}
	if text != cold {
		t.Errorf("another program than from nothing:\n%s\n%s", text, cold)
	}
}

// A LOOP'S STATE IS THE LEAST, whatever it was begun from: begun with every part of it a variable, `still` is found to be changed by no jump, and the loop is staged from nothing. FAULT: it is believed, and `still` is a variable of the program.
func TestALoopsStateIsTheLeast(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	want, _ := nestOf(t)
	eval.PlantWarmEverything = true
	defer func() { eval.PlantWarmEverything, eval.PlantWarmBelieved = false, false }()
	if text, _ := nestOf(t); text != want {
		t.Errorf("begun from too much, another program:\n%s\n%s", text, want)
	}
	eval.PlantWarmBelieved = true
	if text, _ := nestOf(t); text == want {
		t.Error("what it was begun from is believed, and the program is the same: the test cannot fail")
	}
}
