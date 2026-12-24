package gen

import (
	"github.com/hamzamez/oroboros/planted"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/internal/randclaim"
	"github.com/hamzamez/oroboros/ir"
)

// accepted is how many of the seeds' false claims are proven, the first few said, and how many were asked.
func accepted(t *testing.T, from, n int64, say bool) (proven, asked int) {
	t.Helper()
	return acceptedOf(t, randclaim.False, from, n, say)
}

func acceptedOf(t *testing.T, drawn func(int64) (string, string), from, n int64, say bool) (proven, asked int) {
	t.Helper()
	for s := from; s < from+n; s++ {
		src, at := drawn(s)
		if src == "" {
			continue
		}
		asked++
		err := logicGen(t, src)
		if err == nil {
			if proven++; say && proven <= 5 {
				t.Errorf("seed %d: a false claim is proven, false at %s\n%s", s, at, src)
			}
		} else if !strings.Contains(err.Error(), "assert") && os.Getenv("ORO_CLAIMS_SAY") != "" {
			t.Logf("seed %d: %v\n%s", s, err, src)
		}
	}
	return proven, asked
}

func TestNoFalseClaimIsProven(t *testing.T) {
	t.Parallel()
	n, from := int64(planted.Sample(150)), planted.Seed(t)%1_000_000_000
	if v := os.Getenv("ORO_CLAIMS"); v != "" { // many: ORO_CLAIMS=20000
		n, _ = strconv.ParseInt(v, 10, 64)
	}
	_, asked := accepted(t, from, n, true)
	_, ofArms := acceptedOf(t, randclaim.Arm, from, n/2, true)
	_, ofGiven := acceptedOf(t, randclaim.Given, from, n/2, true)
	_, ofCalls := acceptedOf(t, randclaim.Promised, from, n/2, true)
	_, ofExports := acceptedOf(t, randclaim.Exported, from, n/2, true)
	_, ofStores := acceptedOf(t, randclaim.Stored, from, n/2, true)
	_, ofMarks := acceptedOf(t, randclaim.Marks, from, n/2, true)
	t.Logf("%d false claims, %d of either arm of a choice, %d of a function that is given, %d of tables made by calls, %d of an export's result and %d of a buffer after loops, from seed %d", asked, ofArms, ofGiven, ofCalls, ofExports, ofStores, from)
	_, ofChosen := acceptedOf(t, randclaim.Chosen, from, n/2, true)
	t.Logf("and %d of tables of truth values, and %d of variants that hold tables", ofMarks, ofChosen)
	if ofChosen < int(n)/6 {
		t.Errorf("only %d of %d programs state a false claim of a variant", ofChosen, n/2)
	}
	if ofMarks < int(n)/6 {
		t.Errorf("only %d of %d programs state a false claim of a table of truth values", ofMarks, n/2)
	}
	if asked < int(n)/2 || ofArms < int(n)/4 || ofGiven < int(n)/4 || ofCalls < int(n)/4 || ofExports < int(n)/4 || ofStores < int(n)/5 {
		t.Errorf("only %d of %d programs state a false claim, and %d, %d, %d, %d and %d of %d", asked, n, ofArms, ofGiven, ofCalls, ofExports, ofStores, n/2)
	}
}

// The search finds each of the six that were accepted: these seeds' claims are proven with the fault, and refused without it. Where what a seed draws changes, they are to be found again: each
// fault is met by 6 to 70 of 1,000.
func TestTheSearchFindsAFalseClaim(t *testing.T) {
	for _, c := range []struct {
		what  string
		p     *bool
		seeds []int64
		drawn func(int64) (string, string) // randclaim.False where nil
	}{
		{"two elements of a rule are one", &ir.PlantPlacelessIsConstant, []int64{850, 738, 786}, nil},
		{"a spec's equation past its sets", &ir.PlantSpecPastItsSets, []int64{103, 118, 171}, nil},
		{"an arm's claim lost", &eval.PlantArmsClaimsLost, []int64{4, 21, 67}, nil},
		{"an invariant of what is made after its loop", &ir.PlantHeadedOfLater, []int64{388947167}, nil},   // which the search found, one in 21,000
		{"a choice's range said of every index", &ir.PlantChoiceBoundsEverywhere, []int64{672084049}, nil}, // and this, in the check that followed
		{"what a rule's body makes the same at every index", &ir.PlantMadeOnceForAll, []int64{9, 18, 32}, randclaim.Promised},
		{"a product of a bound variable one symbol", &ir.PlantBoundInProduct, []int64{711629754}, randclaim.Arm},  // one in 47,000, a night's search (ringrow-2026-12-15)
		{"an export's claim is not asked", &eval.PlantExportClaimUnasked, []int64{3, 10, 33}, randclaim.Exported}, // the bug that shipped
		{"a loop's writes said to be apart, unproven", &ir.PlantFootprintUnproven, []int64{17, 27, 37}, randclaim.Stored},
		{"a rule's truth value that of any index", &ir.PlantTruthOfAnyIndex, []int64{8, 10, 30}, randclaim.Marks},
		{"the table of a slot no arm chose is empty", &ir.PlantUnchosenSaid, []int64{0, 1, 4}, randclaim.Chosen},
		{"a table nobody makes has a length that is none", &ir.PlantTableOfNobody, []int64{39, 43, 60}, randclaim.Chosen},
	} {
		drawn := c.drawn
		if drawn == nil {
			drawn = randclaim.False
		}
		for _, s := range c.seeds {
			*c.p, ir.PlantLaterKnown = true, c.p == &ir.PlantHeadedOfLater // two rules over one hole (known-2026-12-14)
			with, _ := acceptedOf(t, drawn, s, 1, false)
			*c.p, ir.PlantLaterKnown = false, false
			if without, _ := acceptedOf(t, drawn, s, 1, true); with != 1 || without != 0 {
				t.Errorf("%s: seed %d's false claim is to be proven with the fault, got %d, and refused without, got %d", c.what, s, with, without)
			}
		}
	}
}
