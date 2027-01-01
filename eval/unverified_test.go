package eval

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TEXT THAT DOES NOT VERIFY IS TOLD (unverified-2027-01-01): the passes that made it say two things, whatever the program is, and the program was compiled another way in silence. Here the first way gives the verifier a function that says it answers a text
// and yields a number, and the second stands, which no program of the corpus and no planted fault of a pass does. A user is told, and the check, which judges, is refused. PLANTED: kept by nobody, and taken where it is judged.
func TestAnUnverifiedTextIsTold(t *testing.T) {
	if !planted.Due(t) {
		return
	}
	compiled := func(broken bool) (said []string, err error) {
		t.Helper()
		tg, err := emit.LoadTarget("../targets/windows")
		if err != nil {
			t.Fatal(err)
		}
		note := func(s string) { said = append(said, s) }
		yields := "string"
		if !broken {
			yields = "(int 7 7)"
		}
		ways := 0
		err = attempts(tg, nil, false, note, nil, func(attempt, func(string)) error {
			if ways++; ways > 1 {
				return nil
			}
			p, err := ir.Read("(ir 1 (target windows) (stage A) (ops const yield) (func f (params) (results " + yields + ") (long)\n (region (val (%0 (int 7 7)) (const 7)) (yield %0))))")
			if err != nil {
				t.Fatal(err)
			}
			return ir.ToP(tg, p.Funcs[0])
		})
		if stood := ways == 1; stood == broken {
			t.Errorf("broken %v, and %d ways were tried", broken, ways)
		}
		return said, unverifiedTold(tg, err, note)
	}
	told := func() bool {
		said, err := compiled(true)
		if err != nil {
			t.Errorf("a program one of whose ways stands is refused: %v", err)
		}
		return len(said) == 1 && strings.Contains(said[0], "a fault of this compiler, and none of the program's") && strings.Contains(said[0], "(f: ")
	}
	if said, err := compiled(false); err != nil || len(said) > 0 {
		t.Errorf("with a text that verifies: %v, %v", said, err)
	}
	if !told() {
		t.Error("a text that does not verify is not told")
	}
	ir.PlantUnverifiedUntold = true
	if told() {
		t.Error("PlantUnverifiedUntold: it is told all the same")
	}
	ir.PlantUnverifiedUntold = false
	was := ir.StatesOn
	defer func() { ir.StatesOn = was }()
	ir.StatesOn = true
	if _, err := compiled(true); err == nil || !strings.Contains(err.Error(), "which the next way hides") {
		t.Errorf("judged, it is not refused: %v", err)
	}
	PlantJudgedUnverifiedTaken = true
	if _, err := compiled(true); err != nil {
		t.Errorf("PlantJudgedUnverifiedTaken: refused all the same: %v", err)
	}
	PlantJudgedUnverifiedTaken = false
}
