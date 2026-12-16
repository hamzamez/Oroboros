package ir

import (
	"strings"
	"testing"

	"oroboros/planted"
)

// frameSrc fills a buffer, reads it in another loop and answers a word: the table dies in the call that made it, so it is
// the frame's (ADR 0241). A table of a rule would be fused into its reads and have no storage at all.
const frameSrc = "export fn f(n ∈ 1..1000) (0..1000000000) {\n" +
	"    var o := array { 0 : _ ∈ 0..n-1 }\n" +
	"    t = loop i = 0 { i >= n -> o; else -> { o[i] := i * i; again(i + 1) } }\n" +
	"    loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, s + t[n - 1 - i]) }\n}\n"

// frameLoopSrc fills a buffer in each round of a loop, which dies in its round.
const frameLoopSrc = "export fn f(n ∈ 1..100) (0..100000000) {\n" +
	"    loop j = 0, s = 0 {\n" +
	"        j >= n -> s\n" +
	"        else -> {\n" +
	"            var o := array { 0 : _ ∈ 0..n-1 }\n" +
	"            t = loop i = 0 { i >= n -> o; else -> { o[i] := i * j; again(i + 1) } }\n" +
	"            again(j + 1, s + t[n - 1 - j])\n" +
	"        }\n" +
	"    }\n}\n"

// frameDivSrc divides two numerals: nat.div releases its temporaries and answers its quotient.
const frameDivSrc = "export fn f(n ∈ 1..300) (String) {\n" +
	"    x = loop acc = 1, i = 2 { i > n -> acc; else -> again(acc * i, i + 1) }\n" +
	"    decimal(x / (x / 1000000000000000000000 + 1))\n}\n"

// frameTakenSrc grows a map of words past its first table: map-grow takes the old table, and its term frees it on the heap.
const frameTakenSrc = "export fn f(n ∈ 1..60) (Int) {\n" +
	"    var m := map(64)\n" +
	"    loop i = 0 { i >= n -> (); else -> { m[i] := i * 10; again(i + 1) } }\n" +
	"    case m[2] { 'some(v) -> v; 'none -> 0 }\n}\n"

// frames counts f's final IR's frame instructions, its heap allocations and its frees.
func frames(t *testing.T, src string) (frame, heap int, err error) {
	t.Helper()
	c, err := compiled(t, "windows", src)
	if err != nil {
		return 0, 0, err
	}
	c.final(t).Walk(func(r *Region) {
		for _, s := range r.Stmts {
			switch {
			case s.Op == OCall && strings.HasSuffix(s.Name, "llvm.frame"):
				frame++
			case allocatorCall(&s) == "alloc":
				heap++
			}
		}
	})
	return frame, heap, nil
}

// A REGION THAT DIES IN THE CALL THAT MADE IT IS THE FRAME'S (ADR 0241): the table read and dropped is an alloca, with the
// heap's region beside it past os.frame_max(); a table made in a loop's round is not the frame's, so a round takes none of it.
// The planted faults, each refused by W11's frame rule: a table made in a loop taken into the frame, and a table the
// function answers taken into it (nat.div answers its quotient), its refusal not answered by inlining.
func TestARegionThatDiesInItsCallIsTheFrames(t *testing.T) {
	frame, _, err := frames(t, frameSrc)
	if err != nil {
		t.Fatal(err)
	}
	if frame != 1 {
		t.Errorf("a table read and dropped: want one frame region, got %d", frame)
	}
	frame, _, err = frames(t, frameLoopSrc)
	if err != nil {
		t.Fatal(err)
	}
	if frame != 0 {
		t.Errorf("a table made in each round: want no frame region, got %d", frame)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name  string
		plant *bool
		src   string
		why   string
	}{
		{"a table made in a loop", &PlantFrameInLoop, frameLoopSrc, "inside a loop"},
		{"a table answered", &PlantFrameAnswered, frameDivSrc, "leaves the call that made it"},
		{"a table read past its block", &PlantFrameCrossesBlock, frameFillSrc, "past the block that made it"},
		{"a slot one element short", &PlantFrameSlotShort, frameSrc, "not proven to hold its table"},
		{"a table taken by a call", &PlantFrameTaken, frameTakenSrc, "leaves the call that made it"},
	} {
		// a refused instance is inlined (ADR 0102, P4), so the refusal is asked of the instance itself
		*c.plant, PlantNoInlineFallback = true, true
		_, _, err := frames(t, c.src)
		*c.plant, PlantNoInlineFallback = false, false
		if err == nil || !strings.Contains(err.Error(), "W11") || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s: want W11's frame rule to refuse it (%q), got %v", c.name, c.why, err)
		}
	}
}

// frameFillSrc fills a table in a helper called twice: the tables die in the caller, so they are the caller's frame's.
const frameFillSrc = "fn fill(n ∈ 1..1000, k ∈ 0..9) (Array(0..9000)) {\n" +
	"    var o := array { 0 : _ ∈ 0..n-1 }\n" +
	"    loop i = 0 { i >= n -> o; else -> { o[i] := i * k; again(i + 1) } }\n}\n" +
	"export fn f(n ∈ 1..1000) (0..20000000) {\n" +
	"    a = fill(n, 3)\n    b = fill(n, 7)\n" +
	"    loop i = 0, s = 0 { i >= n -> s; else -> again(i + 1, s + a[i] + b[n - 1 - i]) }\n}\n"

// NO FUNCTION ANSWERS ITS OWN FRAME, asked of the JSON tokenizer, where the fixed slot's own term, a block whose shape repeats,
// became a function answering its popped frame (frames-2026-12-16): no function of the module both makes a frame region and
// answers a value of a pointer's sort. THE PLANTED FAULT lets the frame allocation's term be outlined, and the tokenizer's
// is again.
func TestNoFunctionAnswersItsFrame(t *testing.T) {
	answering := func() []string {
		t.Helper()
		c, err := compiledAt(t, "windows", "../examples/json/tokenize.oro")
		if err != nil {
			t.Fatal(err)
		}
		var bad []string
		for _, f := range c.P.Funcs {
			holds := false
			f.Walk(func(r *Region) {
				for _, s := range r.Stmts {
					holds = holds || s.Op == OCall && strings.HasSuffix(s.Name, "llvm.frame")
				}
			})
			for _, res := range f.Results {
				if holds && (res == "ptr" || res == "string" || strings.HasPrefix(res, "array") || strings.HasPrefix(res, "buffer")) {
					bad = append(bad, f.Name)
				}
			}
		}
		return bad
	}
	if bad := answering(); len(bad) > 0 {
		t.Errorf("functions answer a region of their own frame: %v", bad)
	}
	if !planted.Due(t) {
		return
	}
	PlantFrameOutlined = true
	bad := answering()
	PlantFrameOutlined = false
	if len(bad) == 0 {
		t.Errorf("with the fault planted the slot's term should answer its frame, so the test reaches the rule")
	}
}
