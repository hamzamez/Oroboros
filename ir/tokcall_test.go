package ir

import (
	"github.com/hamzamez/oroboros/planted"
	"os"
	"strings"
	"testing"
)

// factLoopSrc is the measured shape (alloc-2026-11-17): a numeral times a
// word at every step, the old numeral dying at each call.
const factLoopSrc = "export fn f(n ∈ 0..300) (String) {\n" +
	"    decimal(loop acc = 1, i = 2 { i > n -> acc; else -> again(acc * i, i + 1) })\n}\n"

func has(calls []string, name string) bool {
	for _, c := range calls {
		if c == name {
			return true
		}
	}
	return false
}

// A DEAD REGION CROSSES A CALL AS THE CALLEE'S TOKEN (ADR 0125). In the
// factorial loop each step's `mul-small` makes its result while the caller's
// last numeral dies after the call. R1d carries the region that died at the
// previous step across the back edge, and the call takes it: the loop calls
// the token variant `nat.mul-small~tok`, whose result's storage takes the
// token by fit. The planted faults:
//   - PlantNoTokenCall hands no token to a call, and the loop calls the plain
//     instance again, so the test reaches the rule;
//   - PlantReuseKeepRelease keeps the release of the region handed on, freed
//     and then written, and W12 refuses it;
//   - PlantFitCount hands the call a count not its token's, and W12 refuses it.
func TestADeadRegionCrossesACall(t *testing.T) {
	t.Parallel()
	// EACH COMPILE IS A PROCESS WITH ITS OWN FAULT, and derives the numerals' theory under it, twenty seconds alone and 0.8 GB: two at a time, since the check
	// counts a test's memory as one compile's (four at once put a group of it off, twoways-2026-12-22)
	slots := make(chan struct{}, 2)
	for _, c := range []struct {
		name, plant string
		ok          func(calls []string, err error) bool
	}{
		{"as written, mul-small's token variant is called", "", func(calls []string, err error) bool {
			return err == nil && has(calls, natPrefix+"mul-small"+TokSuffix)
		}},
		{"with no token handed to a call, the plain instance is", "ir.PlantNoTokenCall", func(calls []string, err error) bool {
			return err == nil && !has(calls, natPrefix+"mul-small"+TokSuffix) && has(calls, natPrefix+"mul-small")
		}},
		{"a token handed on and released is W12's refusal", "ir.PlantReuseKeepRelease", func(_ []string, err error) bool {
			return err != nil && strings.Contains(err.Error(), "W12")
		}},
		{"a count not the token's is W12's refusal", "ir.PlantFitCount", func(_ []string, err error) bool {
			return err != nil && strings.Contains(err.Error(), "W12")
		}},
	} {
		if c.plant != "" && !planted.Due(t) {
			continue
		}
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			slots <- struct{}{}
			defer func() { <-slots }()
			if calls, err := callsUnder(t, c.plant, factLoopSrc); !c.ok(calls, err) {
				t.Errorf("got %v, %v", calls, err)
			}
		})
	}
}

// A PRODUCT TAKES A DEAD REGION (ADR 0255; tokenpath-2026-12-20). A round of s + a·b has two regions die, the sum it replaces and the product, and asks for two: both go round, and no operation of the round asks the heap. It is
// Catalan's loop, and a dot product's. THE PLANTED FAULT is the rule as it was, and the product asks at every step.
func TestAProductTakesADeadRegion(t *testing.T) {
	planted.Beside(t)
	const src = "export fn f(n ∈ 0..300, k ∈ 1..9) (String) {\n    decimal(loop s = 0, a = k * 10^30, i = 0 { i >= n -> s; else -> again(s + a * a, a + 1, i + 1) })\n}\n"
	asks := func() (product, sum bool) {
		t.Helper()
		calls, err := callsOn(t, src)
		if err != nil {
			t.Fatal(err)
		}
		return has(calls, natPrefix+"mul") || has(calls, natPrefix+"sqr"), has(calls, natPrefix+"add")
	}
	if product, _ := asks(); product {
		t.Error("the round's product asks the heap: want its token variant called")
	}
	if !planted.Due(t) {
		return
	}
	PlantTokenOneAllocation = true
	product, _ := asks()
	PlantTokenOneAllocation = false
	if !product {
		t.Error("with a variant only where one allocation serves every return, the product should ask the heap: the test sees nothing")
	}
}

// A TOKEN VARIANT EXISTS WHERE EVERY PATH MAKES ITS RESULT (ADR 0125 item 2, by path since ADR 0255): `mul` chooses among three algorithms, an allocation each, and `div` answers 0 by another; a remainder by a word is made in a
// loop, and has none.
func TestATokenVariantIsItsResultsStorage(t *testing.T) {
	t.Parallel()
	for _, tg := range numeralTargets(t) {
		for _, fn := range []string{"mul-small", "add", "mul", "div"} {
			if _, err := buildNatCallee(tg, fn+TokSuffix, natPrefix+fn+TokSuffix); err != nil {
				t.Errorf("%s: %s's token variant: %v", tg.Name, fn, err)
			}
		}
		if _, err := buildNatCallee(tg, "rem-small"+TokSuffix, natPrefix+"rem-small"+TokSuffix); err == nil {
			t.Errorf("%s: rem-small makes its result in a loop, and has a token variant", tg.Name)
		}
	}
}

// AND ONE PATH THAT MAKES NONE IS ENOUGH TO HAVE NONE, of functions written out. THE PLANTED FAULT makes the variant all the same, and W12 refuses it: its token would be lost on the way that takes it nowhere.
func TestAVariantNeedsEveryPath(t *testing.T) {
	planted.Beside(t)
	const tok, k, n, w, c, given = V(0), V(1), V(2), V(3), V(4), V(5)
	makes := func(a, b V) *Region {
		return &Region{T: TYield, Args: []V{b}, Stmts: []Stmt{{Op: OCall, Name: "alloc", Args: []V{n, w}, Res: []V{a}}, {Op: OTabulate, Args: []V{n}, Store: []V{a}, Res: []V{b}}}}
	}
	variant := func(then, els *Region) *Func {
		return &Func{Params: []V{given, tok, k}, ResultTok: []V{tok, k}, Types: make([]string, 12), Results: []string{"array int"},
			Body: &Region{T: TBranch, Cond: c, Then: then, Else: els}}
	}
	answers := func() *Region { return &Region{T: TYield, Args: []V{given}} }
	for _, q := range []struct {
		what string
		f    *Func
		want bool
	}{
		{"an allocation on each way", variant(makes(6, 7), makes(8, 9)), true},
		{"a way that does not return", variant(makes(6, 7), &Region{T: TUnreachable}), true},
		{"an argument answered on one", variant(makes(6, 7), answers()), false},
		{"an argument answered on both", variant(answers(), answers()), false},
	} {
		err := TakeResultToken(nil, q.f)
		if (err == nil) != q.want {
			t.Errorf("%s: a variant %v, want %v (%v)", q.what, err == nil, q.want, err)
		}
		if err == nil {
			if err := checkResultToken(q.f); err != nil {
				t.Errorf("%s: %v", q.what, err)
			}
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantTokenAnyBuild = true
	f := variant(makes(6, 7), answers())
	err := TakeResultToken(nil, f)
	PlantTokenAnyBuild = false
	if err != nil {
		t.Fatalf("planted, the variant is made: %v", err)
	}
	if err := checkResultToken(f); err == nil || !strings.Contains(err.Error(), "not once on each") {
		t.Errorf("with a variant made where one way takes no token, W12 should refuse it; got %v", err)
	}
}

// W12 INSIDE A VARIANT COUNTS EVERY PATH (checkResultToken), of functions written out: once on each, by its own count, and never in a loop.
func TestAVariantsTokenIsConsumedOnceOnEveryPath(t *testing.T) {
	t.Parallel()
	const tok, k, n, w, c = V(0), V(1), V(2), V(3), V(4)
	take := Stmt{Op: OCall, Name: "reuse-fit", Args: []V{tok, k, n, w}, Res: []V{5}}
	back := Stmt{Op: OCall, Name: "discard", Args: []V{tok, k, w}, Res: []V{6}}
	end := func(ss ...Stmt) *Region { return &Region{Stmts: ss, T: TYield} }
	fork := func(a, b *Region, ss ...Stmt) *Region {
		return &Region{Stmts: ss, T: TBranch, Cond: c, Then: a, Else: b}
	}
	never := func() *Region { return &Region{T: TUnreachable} }
	for _, q := range []struct {
		what string
		body *Region
		want string // "" where it is right
	}{
		{"taken on each way", fork(end(take), end(take)), ""},
		{"taken on one and given back on the other", fork(end(take), end(back)), ""},
		{"a way that does not return", fork(end(take), never()), ""},
		{"by the arms of an if", end(Stmt{Op: OIf, Args: []V{c}, Sub: []*Region{end(take), end(back)}}), ""},
		{"on one way only", fork(end(take), end()), "not once on each"},
		{"on none", end(), "consumed 0 times"},
		{"twice on a way", end(take, back), "consumed 2 times"},
		{"before the ways and on one", fork(end(take), end(), back), "not once on each"},
		{"in a loop", end(take, Stmt{Op: OLoop, Sub: []*Region{{Stmts: []Stmt{back}, T: TContinue}}}), "in a loop"},
		{"with another count", end(Stmt{Op: OCall, Name: "reuse-fit", Args: []V{tok, n, n, w}, Res: []V{5}}), "a count not its own"},
		{"by a release", end(Stmt{Op: OCall, Name: "release", Args: []V{tok, k, w}}), "is taken by release"},
		{"handed out", &Region{T: TYield, Args: []V{tok}}, "leaves by an exit"},
	} {
		f := &Func{Params: []V{tok, k}, ResultTok: []V{tok, k}, Body: q.body, Types: make([]string, 8)}
		err := checkResultToken(f)
		if q.want == "" && err != nil || q.want != "" && (err == nil || !strings.Contains(err.Error(), q.want)) {
			t.Errorf("%s: want %q, got %v", q.what, q.want, err)
		}
	}
}

// A LOOP'S TOKEN REACHES THE ROUND'S PREFIX (heapone-2026-12-16). The digits of π make most of a round's numerals before its last branch, 3q + r, its quotient's product, 4q + r − t, in the body itself; R1d handed its back edge's
// token to a terminal arm's allocation alone, and those took none, a fresh region every round. Handed to an allocation at any node of the round's terminator tree, consumed on every path below it and given back on the others, the
// round's requests take as many as its arms have regions to hand on. Every operation the round asks takes one since ADR 0255, the quotient and the product with the sums, in the order they are written, so it is the requests that go
// without that are counted, and not the sums: two, for two regions die in the same stretch before the round's last branch, where nothing hands them on (tokenpath-2026-12-20). THE PLANTED FAULT hands it to terminal arms alone again, and more go without.
func TestATokenReachesTheRoundsPrefix(t *testing.T) {
	planted.Beside(t)
	src, err := os.ReadFile("../examples/big/pidigits.oro")
	if err != nil {
		t.Fatal(err)
	}
	ask := func() (with, without int) {
		t.Helper()
		calls, err := callsOn(t, string(src))
		if err != nil {
			t.Fatalf("the digits of π: %v", err)
		}
		for _, c := range calls {
			fn, ok := strings.CutPrefix(c, natPrefix)
			fn, tokened := strings.CutSuffix(fn, TokSuffix)
			switch {
			case !ok || fn == "render" || fn == "rem-small":
			case tokened:
				with++
			default:
				without++
			}
		}
		return with, without
	}
	with, without := ask()
	if with == 0 || with < 4*without {
		t.Errorf("the round's requests: %d take a token and %d go without, want most of them to", with, without)
	}
	if !planted.Due(t) {
		return
	}
	PlantTokenLeavesOnly = true
	_, before := ask()
	PlantTokenLeavesOnly = false
	if before <= without {
		t.Errorf("with the token at terminal arms alone %d requests go without, and %d with the rule: want more", before, without)
	}
	t.Logf("%d with a token, %d without; at terminal arms alone %d without", with, without, before)
}
