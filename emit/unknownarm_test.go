package emit_test

import (
	"testing"

	"github.com/hamzamez/Oroboros/ir"
)

// AN ARM OF UNKNOWN LENGTH DECIDES NOTHING. A conditional's length is its arms' where
// they agree, and an arm that is an `again` yields nothing, so the other decides. An arm
// whose length is unknown was read as that one: t below had a's length where it may be
// strings.Fields("x"), one long, and t[i] compiled for any i < len(a).
func TestAnArmOfUnknownLengthDecidesNothing(t *testing.T) {
	src := func(arm string) string {
		return "use go/strings as strings\nuse go\nuse io\n" +
			"export fn pick(c ∈ Bool, a ∈ Array(go.bytestring), i ∈ 0..1000) (go.bytestring) where i < len(a) {\n" +
			"    t = loop j = 0 {\n" +
			"        j > 3 -> if c { a } else { " + arm + " }\n" +
			"        else -> { io.print_line(\"hi\"); again(j + 1) }\n" +
			"    }\n    t[i]\n}\n"
	}
	refuses(t, "a host's table in one arm", src(`strings.Fields("x")`), "is an indexing, and i < len(t) does not follow")
	accepts(t, "the same table in both", src("a"))
	// the rule is the prover's (ir/prove.go's lengths): a conditional's table has one arm's length only where every arm's exit
	// is a version of that table; the fault asks the first arm alone
	ir.PlantArmLengthUnchecked = true
	defer func() { ir.PlantArmLengthUnchecked = false }()
	accepts(t, "the fault, the unknown arm read as none", src(`strings.Fields("x")`))
}
