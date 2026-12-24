package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
)

// A HOST'S OBJECT IS NO NUMBER (fixes-2026-12-24): what is done with one is the host's, and an operation of numbers given one says so where it is written. It was refused by the IR's verifier, in its words. THE PLANTED FAULT sends it there.
func TestAHostsObjectIsNoNumber(t *testing.T) {
	const why = "a number is required here: only the host's functions read what the host made"
	add := "use go\n\nexport fn f() (Int) { go.as_int64(7) + 1 }\n"
	logicAsk(t, []logicCase{
		{"a sum", add, why},
		{"an order", "use go/strings\n\nexport fn f() (Bool) { strings.NewReader(\"a\") < 1 }\n", why},
		{"the host's integer is one", "use go/unicode/utf8\n\nexport fn f() (Int) { utf8.RuneCountInString(\"ab\") + 1 }\n", ""},
	})
	logicPlanted(t, &eval.PlantHostObjectANumber, "a host's object given to a sum", add, "W5")
}
