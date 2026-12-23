package stdlib

import "strings"

const mathAConstant = "a constant of a named integer type, which the survey does not generate, held as its integer"

const mathGeneric = "generic over Go's integer types, which the survey does not generate; declared at int"

func init() {
	handDeclared = append(handDeclared,
		handEntry{"go", "targets/go", "math/rand.oro", []string{"go/math/rand", "go/math/rand/Rand", "go/math/rand/Zipf"}, nil, true, nil,
			[]string{"go/math/rand/Source", "go/math/rand/Source64"}, nil})
}

// bigExempt is what the survey lacks of math/big: the constants of its two named types, a fresh Float, and its Int and Rat called with no number to write.
func bigExempt() map[string]string {
	out := map[string]string{
		"go/math/big/Float.new":    "the zero Float, new(big.Float): the survey writes a literal only for a struct with exported fields",
		"go/math/big/Float.IntOf":  "x.Int(nil), the integer the host makes: one of the program's is a value of the language, which no call writes",
		"go/math/big/Int.DivideOf": "z.Divide(x, y, r, mode) with z and r fresh: r stands between the arguments, where the rule of a fresh receiver (ADR 0219) reads an out parameter first or last",
		"go/math/big/Float.RatOf":  "x.Rat(nil), the rational the host makes, as IntOf",
	}
	for _, n := range strings.Fields("ToNearestEven ToNearestAway ToZero AwayFromZero ToNegativeInf ToPositiveInf Trunc Floor Round Ceil Below Exact Above") {
		out["go/math/big."+n] = mathAConstant
	}
	return out
}
