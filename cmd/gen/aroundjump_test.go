package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
)

// A `var` STANDS AROUND A JUMP (ADR 0205 item 4, the book's finding 314): a block that ends in `again` may bind state, its
// scope one pass of the block, the jump's arguments read before it ends. The reader had refused every such `var` as "local
// state around a jump", four words with no reason, the translation's rule ADR 0205 superseded; the differential's
// var-around-jump runs it on every target. A kept function that captures such a `var` is refused by its own rule
// (TestAKeptPlaceIsOnePerRun). THE PLANTED FAULT refuses it again.
func TestAVarStandsAroundAJump(t *testing.T) {
	const src = "export fn f(n ∈ 0..5) (Int) {\n    loop i = 0, acc = 0 {\n        i < n -> {\n" +
		"            var t := i * i\n            if t > 4 { t := t - 4 } else { () }\n            again(i + 1, acc + t)\n" +
		"        }\n        else -> acc\n    }\n}\n"
	if _, err := genGo(t, src); err != nil {
		t.Errorf("a var around a jump: %v", err)
	}
	core.PlantLocalAroundJump = true
	_, err := genGo(t, src)
	core.PlantLocalAroundJump = false
	if err == nil || !strings.Contains(err.Error(), "local state around a jump") {
		t.Errorf("under the planted fault want the old refusal, got %v", err)
	}
	// and so does a map's, which was refused in the same words for want of a node: it is a binder of a local as any other is
	const keys = "export fn f(n ∈ 0..5) (Int) {\n    loop i = 0, s = 0 {\n        i < n -> {\n" +
		"            var m := map(8)\n            m[\"k\" ++ decimal(i)] := i\n            m[\"j\"] := 2\n            ks = keys(m)\n            again(i + 1, s + len(ks))\n" +
		"        }\n        else -> s\n    }\n}\n"
	if _, err := genGo(t, keys); err != nil {
		t.Errorf("a map around a jump: %v", err)
	}
	core.PlantLocalAroundJump = true
	_, err = genGo(t, keys)
	core.PlantLocalAroundJump = false
	if err == nil || !strings.Contains(err.Error(), "a map buffer around a jump") {
		t.Errorf("under the planted fault want the old refusal of a map, got %v", err)
	}
}
