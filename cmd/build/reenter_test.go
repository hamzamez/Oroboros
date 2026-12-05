package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A RE-ENTERED WINDOW PROCEDURE'S WRITE IS NOT LOST, by either compiler: a slot's leaf read before a host call that runs the
// window procedure again, and the state written after, keeps what that activation wrote (ADR 0133: a read is a load and a write
// a store, in program order). Three shapes: a call then a write, a write whose value makes the call, and a definition lent the
// state that makes the call before its caller writes (TinyRetroPad's `if left(s, h, e) { s.path := … }`). Since the evaluator writes
// back only the leaves that changed (getput-2026-12-02), nothing else held this.
func TestAReentrantWriteIsNotLost(t *testing.T) {
	was := useEval
	defer func() { useEval = was }()
	for _, c := range []struct{ file, want string }{{"reenter-call.oro", "101"}, {"reenter-write.oro", "107"}, {"reenter-ask.oro", "101"}} {
		for _, ev := range []bool{false, true} {
			src, err := os.ReadFile(filepath.Join("testdata", c.file))
			if err != nil {
				t.Fatal(err)
			}
			useEval = ev
			out, err := runOn(t, string(src), "windows")
			useEval = was // the switch as this test found it (5(d)(ii): a reset to false ran the rest on the old path)
			if err != nil || strings.TrimSpace(out) != c.want {
				t.Errorf("%s (evaluator %v): %q, %v; want %s", c.file, ev, out, err, c.want)
			}
		}
	}
}
