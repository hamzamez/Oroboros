package eval

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// A REFUSAL'S VALUES ARE RUN WHERE THE PROGRAM CAN BE (plan item 2 of assessment-2026-12-17b; falserun-2026-12-17). The `false at:`
// line is a model of what the prover knows, which over-approximates the program, so its values are a counterexample to the
// argument (ir/known.go). The program at them is the entry staged with its parameters those constants (stageEntryAt, the partial
// evaluation at static arguments, ADR 0203): a loop whose state is then static is run by staging (ADR 0217), and what is left is
// decided on constants. Where every parameter is an integer the values give, the entry is staged there and decided: refused there,
// the values are the program's, and the refusal says so; accepted there, they are the facts' alone, and it says that. A parameter
// the values do not give, or one that is no integer (a table), is no run: nothing is added. PlantRunAtFalseUnasked asks nothing.

var falseLine = regexp.MustCompile(`(?m)^  false at: (.*)$`)
var falsePair = regexp.MustCompile(`([^,=]+?) = (-?\d+)`)

// runAtFalse is err with what a run of entry q at its `false at:` values says, where one can be made.
func runAtFalse(tg *emit.Target, r *core.Resolved, q, irName string, err error) error {
	// and what ended the fact it rests on (ADR 0261 item 5), asked here alone, of the one refusal the program is given
	if c := (*ir.ClaimRefused)(nil); errors.As(err, &c) {
		if by := c.Ended(); by != "" {
			err = fmt.Errorf("%w\n  %s", err, by)
		}
	}
	if PlantRunAtFalseUnasked || err == nil {
		return err
	}
	var o *ir.OpenClaims
	if errors.As(err, &o) {
		return err
	}
	m := falseLine.FindStringSubmatch(err.Error())
	sig := r.Sigs[q]
	if m == nil || sig == nil || len(sig.Params) == 0 {
		return err
	}
	vals := map[string]*big.Int{}
	for _, pr := range falsePair.FindAllStringSubmatch(m[1], -1) {
		k, ok := new(big.Int).SetString(pr[2], 10)
		if ok {
			vals[strings.TrimSpace(pr[1])] = k
		}
	}
	fixed := map[int]int64{}
	var at []string
	for i, prm := range sig.Params {
		if !isIntegerSet(prm.Type) {
			return err // no run: a parameter that is no integer (a table is not given by its length)
		}
		v := vals[core.ShowName(prm.Name)]
		if v == nil && !PlantRunNeedsEveryValue {
			// A PARAMETER THE MODEL DOES NOT NAME is constrained by no fact, so any value of its set extends the model: 0 where
			// the set holds it, else its nearer end (`total` beside `people` in the book's no-owed)
			v = inSet(prm.Type)
		}
		if v == nil || !v.IsInt64() {
			return err
		}
		fixed[i] = v.Int64()
		at = append(at, fmt.Sprintf("%s = %s", core.ShowName(prm.Name), v))
	}
	f, serr := stageEntryAt(tg, r, q, irName+"#run", fixed)
	ran := ""
	switch {
	case serr != nil:
		ran = "false there" // the staging itself met the claim false
	case ir.Decide(tg, f, false).Refusal(irName, tg) != nil:
		ran = "false there"
	default:
		// FALSE WHERE ITS NEGATION IS PROVEN, and where a host's answer is not known there it is no more decided than it was: `n == weight(64, z)` of n = OnesCount64(z) is true at z = 0 and was said to be false (nearbits-2026-12-22). PlantRunUndecidedIsFalse.
		var c *ir.ClaimRefused
		why := error(nil)
		if !PlantRunByIntervalsAlone {
			why = ir.ClaimsRefused(tg, f)
		}
		if errors.As(why, &c) && !PlantRunUndecidedIsFalse && !c.False() {
			ran = "not decided there either"
			break
		}
		if why != nil {
			ran = "false there"
			break
		}
		ran = "it holds there: what the compiler knows does not decide it"
	}
	return fmt.Errorf("%w\n  run at %s: %s", err, strings.Join(at, ", "), ran)
}

// inSet is a value of an integer set: 0 where it holds it, else its end nearer 0; nil where it has none.
func inSet(ty string) *big.Int {
	if ty == "int" || ty == "Int" || ty == "Nat" {
		return new(big.Int)
	}
	lo, hi, ok := core.RangeEnds(ty)
	if !ok {
		return nil
	}
	switch {
	case lo != nil && lo.Sign() > 0:
		return lo
	case hi != nil && hi.Sign() < 0:
		return hi
	}
	return new(big.Int)
}

// isIntegerSet says a parameter's set is of integers: a range, `Int`, `Nat`.
func isIntegerSet(ty string) bool {
	return ty == "int" || ty == "Int" || ty == "Nat" || strings.HasPrefix(ty, "int ")
}

// PlantRunAtFalseUnasked runs nothing at a refusal's values; PlantRunByIntervalsAlone decides the run by the intervals and not the
// claims, so a division's requirement is never asked there (TestARefusalsValuesAreRun).
// PlantRunNeedsEveryValue runs only where the model names every parameter, as first built.
// PlantRunUndecidedIsFalse says a claim not proven there is false there.
var PlantRunAtFalseUnasked, PlantRunByIntervalsAlone, PlantRunNeedsEveryValue, PlantRunUndecidedIsFalse bool
