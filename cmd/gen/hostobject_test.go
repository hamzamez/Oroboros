package gen

import (
	"testing"

	"github.com/hamzamez/oroboros/core"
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

// A VARIANT CARRIES WHAT ITS FILE'S IMPORTS NAME, as a header's sets do: `'a(bytes.Reader)` at a definition's parameter named "bytes.Reader, which is no set". A name of nothing is refused still. THE PLANTED FAULT leaves it as it is written.
func TestAVariantCarriesAnImportedSet(t *testing.T) {
	src := func(payload string) string {
		return "use go/bytes\n\nset R = 'a(" + payload + ") ∪ 'b\nfn f(r ∈ R) (Int) { case r { 'a(_) -> 1; 'b -> 0 } }\nexport fn g(n ∈ 0..9) (Int) { f(if n > 3 { 'a(bytes.NewReader(array { 1 })) } else { 'b }) }\n"
	}
	logicAsk(t, []logicCase{
		{"imported", src("bytes.Reader"), ""},
		{"no set", src("bytes.Raeder"), "which is no set"},
	})
	logicPlanted(t, &core.PlantPayloadAliasRaw, "a payload as it is written", src("bytes.Reader"), "bytes.Reader, which is no set")
}
