package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// THE EVALUATOR'S SIZE IS HELD (getput-2026-12-02): each executable gauntlet/check/evalsize.txt names, built through the evaluator,
// is at most its bound. The old compiler's emission is held byte for byte; the evaluator's was held by nothing, and TinyRetroPad
// grew from 36,864 to 45,056 bytes unseen for a day.
func TestTheEvaluatorsSizeIsHeld(t *testing.T) {
	was := useEval
	defer func() { useEval = was }()
	f, err := os.Open(filepath.Join("..", "..", "gauntlet", "check", "evalsize.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		w := strings.Fields(sc.Text())
		if len(w) != 3 || strings.HasPrefix(w[0], "#") {
			continue
		}
		bound, err := strconv.Atoi(w[2])
		if err != nil {
			t.Fatalf("evalsize.txt: %q", sc.Text())
		}
		n++
		useEval = true
		exe := filepath.Join(t.TempDir(), "p.exe")
		err = run("../../targets", filepath.Join("..", "..", filepath.FromSlash(w[0])), w[1], exe, "../../lib", false, false, "")
		useEval = was // the switch as this test found it (5(d)(ii): a reset to false ran the rest on the old path)
		if err != nil {
			t.Errorf("%s on %s: %v", w[0], w[1], err)
			continue
		}
		st, err := os.Stat(exe)
		if err != nil {
			t.Fatal(err)
		}
		switch size := int(st.Size()); {
		case size > bound:
			t.Errorf("%s on %s by the evaluator is %d bytes, past its bound %d", w[0], w[1], size, bound)
		case size < bound:
			t.Logf("%s on %s by the evaluator is %d bytes, below its bound %d: lower it", w[0], w[1], size, bound)
		}
	}
	if n == 0 {
		t.Fatal("evalsize.txt names no executable: the test holds nothing")
	}
}
