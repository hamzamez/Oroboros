package ir

import "testing"

// ElemOf's memo (checktime-2026-11-27) answers a host alias once per target
// and spelling. It is sound only if nothing asks before the target is whole
// and nothing changes the target after: the IR with the memo is the IR
// without it, on programs whose tables cross host aliases on three targets; the
// emission step, byte for byte on every program, is the wider witness.
func TestElemOfsMemoChangesNoProgram(t *testing.T) {
	for _, c := range []struct{ src, target string }{
		{"examples/io/wc.oro", "go"},
		{"examples/io/wc.oro", "windows"},
		{"examples/io/count.oro", "java"},
	} {
		run := func(plant bool) string {
			PlantElemUnmemoized = plant
			defer func() { PlantElemUnmemoized = false }()
			_, p := compileOpt(t, c.src, c.target, Options{Decided: true})
			return Print(p)
		}
		memo, fresh := run(false), run(true)
		if memo == "" {
			t.Fatalf("%s on %s: no IR", c.src, c.target)
		}
		if memo != fresh {
			t.Errorf("%s on %s: the memo changed the IR", c.src, c.target)
		}
	}
}
