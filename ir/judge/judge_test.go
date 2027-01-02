package judge_test

import (
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/judge"
	"github.com/hamzamez/oroboros/planted"
)

var host = judge.Host{MaxLen: 1<<31 - 1, Lo: big.NewInt(math.MinInt64), Hi: big.NewInt(math.MaxInt64), Wrap: 64, Call: func(string) judge.Call { return judge.Call{} }}

// WHAT THE TEXT SAYS IS ASKED, AND NOT BELIEVED: each of these says a range its statements do not give, or one they deny, or no more than they do.
func TestTheTextIsAsked(t *testing.T) {
	const loop = `(val (%%9 (int 0 10)) (loop (init %%1) (region (params (%%2 RANGE)) (val (%%3 (int 10 10)) (const 10)) (val (%%4 bool) (ge %%2 %%3)) (branch %%4
	  (region (pi %%5 (int 10 10) (%%2 ge %%3)) (break %%5)) (region (pi %%6 (int 0 9) (%%2 lt %%3)) (val (%%7 (int 1 1)) (const 1)) (val (%%8 (int 1 10)) (add exact %%6 %%7)) (continue %%8))))))`
	for _, c := range []struct{ what, body, want string }{
		{"a sum", `(val (%1 (int 1 10)) (add exact %0 %0)) (yield %1)`, "owed"},
		{"a sum that is", `(val (%1 (int 0 18)) (add exact %0 %0)) (yield %1)`, ""},
		{"an or is no more than the sum", `(val (%1 (int 4 4)) (const 4)) (val (%2 (int 4 13)) (or exact %0 %1)) (yield %2)`, ""},
		{"and may be all of it", `(val (%1 (int 4 4)) (const 4)) (val (%2 (int 4 12)) (or exact %0 %1)) (yield %2)`, "owed"},
		{"a sum that cannot be", `(val (%1 (int 30 40)) (add exact %0 %0)) (yield %1)`, "wrong"},
		{"a loop's variable", `(val (%1 (int 0 0)) (const 0)) ` + strings.NewReplacer("%%", "%", "RANGE", "(int 0 10)").Replace(loop) + ` (yield %9)`, ""},
		{"a loop's variable, less than goes round", `(val (%1 (int 0 0)) (const 0)) ` + strings.NewReplacer("%%", "%", "RANGE", "(int 0 9)").Replace(loop) + ` (yield %9)`, "owed"},
		{"a loop's variable, unsaid: what comes in is not all it is", `(val (%1 (int 0 0)) (const 0)) ` + strings.NewReplacer("%%", "%", "RANGE", "int").Replace(loop) + ` (yield %9)`, "owed"},
		{"an arm no run takes says nothing", `(val (%1 (int 20 20)) (const 20)) (val (%2 bool) (gt %0 %1)) (val (%3 (int 0 9)) (if %2 (region (val (%4 (int 7 7)) (const 8)) (yield %4)) (region (yield %0)))) (yield %3)`, ""},
		{"one that a run may", `(val (%1 (int 2 2)) (const 2)) (val (%2 bool) (gt %0 %1)) (val (%3 (int 0 9)) (if %2 (region (val (%4 (int 7 7)) (const 8)) (yield %4)) (region (yield %0)))) (yield %3)`, "wrong"},
		{"a truth value decided by a choice", `(val (%1 (int 20 20)) (const 20)) (val (%2 bool) (gt %0 %1)) (val (%3 bool) (if %2 (region (val (%4 bool) (const true)) (yield %4)) (region (val (%5 bool) (const false)) (yield %5)))) (val (%6 (int 0 9)) (if %3 (region (val (%7 (int 7 7)) (const 8)) (yield %7)) (region (yield %0)))) (yield %6)`, ""},
		{"a value is its own equal: x <= x holds", `(val (%2 bool) (le %0 %0)) (val (%3 (int 3 3)) (if %2 (region (val (%4 (int 3 3)) (const 3)) (yield %4)) (region (val (%5 (int 0 0)) (const 0)) (yield %5)))) (yield %3)`, ""},
		{"and no run comes under x > x", `(val (%2 bool) (le %0 %0)) (val (%3 (int 3 3)) (if %2 (region (val (%4 (int 3 3)) (const 3)) (yield %4)) (region (pi %6 (int 0 9) (%0 gt %0)) (val (%5 (int 0 0)) (const 0)) (yield %5)))) (yield %3)`, ""},
		{"one operation of the same values is one value", `(val (%1 (int 3 3)) (const 3)) (val (%2 (int 0 3)) (div exact %0 %1)) (val (%3 bool) (ge %2 %1)) (val (%4 (int 3 3)) (if %3 (region (val (%5 (int 3 3)) (const 3)) (val (%6 (int 3 3)) (div exact %0 %5)) (yield %6)) (region (yield %1)))) (yield %4)`, ""},
		{"and of others is not", `(val (%1 (int 3 3)) (const 3)) (val (%7 (int 4 4)) (const 4)) (val (%2 (int 0 3)) (rem exact %0 %7)) (val (%3 bool) (ge %2 %1)) (val (%4 (int 0 3)) (if %3 (region (val (%6 (int 2 2)) (rem exact %0 %1)) (yield %6)) (region (yield %1)))) (yield %4)`, "owed"},
		// what an assumption comes after is foreseen and then read, so an operation of it meets itself, which is no other name of it: a name that was one was followed for ever
		{"an operation read twice is itself", `(val (%1 (int 0 18)) (add exact %0 %0)) (val (%2 (int 0 36)) (add exact %1 %1)) (val (%3 bool) (ge %2 %0)) (do (assume %3)) (yield %2)`, ""},
		{"a length a statement gives", `(val (%1 (int 3 3)) (const 3)) (val (%2 (array (int 0 9))) (tabulate %1 (region (params (%3 (int 0 2))) (yield %0)))) (val (%4 (int 3 3)) (len %2)) (yield %4)`, ""},
		{"what is read of a table, under an assumption of it", `(val (%1 (int 3 3)) (const 3)) (val (%2 (array (int 0 9))) (tabulate %1 (region (params (%3 (int 0 2))) (yield %0)))) (val (%4 (int 1 1)) (const 1)) (val (%5 (int 0 2)) (index %2 %4)) (val (%6 bool) (lt %5 %1)) (do (assume %6)) (yield %5)`, ""},
		{"and with none", `(val (%1 (int 3 3)) (const 3)) (val (%2 (array (int 0 9))) (tabulate %1 (region (params (%3 (int 0 2))) (yield %0)))) (val (%4 (int 1 1)) (const 1)) (val (%5 (int 0 2)) (index %2 %4)) (val (%6 bool) (lt %5 %1)) (yield %5)`, "owed"},
		{"and more than it says", `(val (%1 (int 3 3)) (const 3)) (val (%2 (array (int 0 9))) (tabulate %1 (region (params (%3 (int 0 2))) (yield %0)))) (val (%4 (int 1 1)) (const 1)) (val (%5 (int 0 1)) (index %2 %4)) (val (%6 bool) (lt %5 %1)) (do (assume %6)) (yield %5)`, "owed"},
		{"an entry of static data, at an index known", `(val (%1 (array (int 3 9))) (global tb (array 3 9 5))) (val (%2 (int 1 1)) (const 1)) (val (%3 (int 9 9)) (index %1 %2)) (yield %3)`, ""},
		{"and one that is not that entry", `(val (%1 (array (int 3 9))) (global tb (array 3 9 5))) (val (%2 (int 2 2)) (const 2)) (val (%3 (int 9 9)) (index %1 %2)) (yield %3)`, "wrong"},
	} {
		p, err := ir.Read("(ir 1 (target go) (stage P) (ops global index const add or div rem assume ge gt lt len tabulate if loop yield break continue branch)\n(func f (params (%0 (int 0 9))) (results int) (region " + c.body + ")))")
		if err != nil {
			t.Fatalf("%s: %v", c.what, err)
		}
		r := judge.Read(p, host)
		got := ""
		switch {
		case len(r.Wrong) > 0:
			got = "wrong"
		case len(r.Owed) > 0:
			got = "owed"
		}
		if got != c.want {
			t.Errorf("%s: %q, and to be %q: %v %v", c.what, got, c.want, r.Owed, r.Wrong)
		}
		if strings.HasPrefix(c.what, "and of others") && planted.Due(t) {
			judge.PlantLikeOfAnyOperand = true
			r := judge.Read(p, host)
			judge.PlantLikeOfAnyOperand = false
			if len(r.Owed) != 0 {
				t.Errorf("%s, with the second operand unread: want the wrong range taken, the test sees nothing", c.what)
			}
		}
		if strings.HasPrefix(c.what, "an entry of static data") && planted.Due(t) {
			judge.PlantEntriesAnywhere = true
			r := judge.Read(p, host)
			judge.PlantEntriesAnywhere = false
			if len(r.Wrong) == 0 {
				t.Errorf("%s, read as the first: want the text judged wrong, the test sees nothing", c.what)
			}
		}
		// THE PLANTED FAULT reads a value against itself by its ranges alone: the arm of 0 is taken as one a run may come to
		if strings.HasPrefix(c.what, "a value is its own equal") && planted.Due(t) {
			judge.PlantSelfUnrelated = true
			r := judge.Read(p, host)
			judge.PlantSelfUnrelated = false
			if len(r.Wrong) == 0 {
				t.Errorf("%s, with a value read against itself by its ranges: want the text judged wrong, the test sees nothing", c.what)
			}
		}
	}
}

// A TABLE'S LENGTH IS ASKED WHERE THE READING IS CUT, as an integer's range is: what the text says of it, (long (%v lo hi)), is asked of what comes in, and a length read of it is then given (ir/long.go). Of a choice it is each way's.
func TestALengthIsAskedWhereTheReadingIsCut(t *testing.T) {
	src := func(long, made, call string) string {
		return `(ir 1 (target go) (stage P) (ops const add ge len new set call if loop yield break continue branch)
(func f (params (%0 (int 0 9)) (%1 bool)) (results int) ` + long + ` (region (val (%2 (int 3 3)) (const 3)) (val (%3 (int ` + made + ` ` + made + `)) (const ` + made + `))
  (val (%4 (buffer (int 0 9))) (new %2)) (val (%5 (buffer (int 0 9))) (new %3))
  (val (%6 (buffer (int 0 9))) (if %1 (region (yield %4)) (region (yield %5))))
  (val (%7 (int 3 3)) (loop (init %6) (region (params (%8 (buffer (int 0 9)))) (val (%9 (int 3 3)) (len %8)) (branch %1 (region (break %9)) (region (continue %4)))))) ` + call + `(yield %7)))
(func g (params (%0 (buffer (int 0 9)))) (results int) (internal) (long (%0 3 3)) (region (val (%1 (int 3 3)) (len %0)) (yield %1))))`
	}
	for _, c := range []struct {
		what, long, made, call string
		owed, wrong            int
	}{
		{"said, and so", "(long (%8 3 3))", "3", "", 0, 0},
		{"not said", "", "3", "", 1, 0},
		{"said, and one way in is longer", "(long (%8 3 3))", "4", "", 1, 0},
		{"said wide", "(long (%8 3 4))", "4", "", 1, 0},
		{"said of none there is", "(long (%8 5 5))", "3", "", 0, 3},
		{"a choice given to one that says it", "(long (%8 3 3))", "3", "(val (%10 int) (call g %6)) ", 0, 0},
		{"a choice of which one way is longer", "(long (%8 3 4))", "4", "(val (%10 int) (call g %6)) ", 2, 0},
		{"given one it denies", "(long (%8 3 4))", "4", "(val (%10 int) (call g %5)) ", 1, 1},
	} {
		p, err := ir.Read(src(c.long, c.made, c.call))
		if err != nil {
			t.Fatalf("%s: %v", c.what, err)
		}
		if again, err := ir.Read(ir.Print(p)); err != nil || ir.Print(again) != ir.Print(p) || c.long != "" && !strings.Contains(ir.Print(p), c.long) {
			t.Errorf("%s: the text does not come back: %v\n%s", c.what, err, ir.Print(p))
		}
		if r := judge.Read(p, host); len(r.Owed) != c.owed || len(r.Wrong) != c.wrong {
			t.Errorf("%s: owed %v, denied %v; want %d and %d", c.what, r.Owed, r.Wrong, c.owed, c.wrong)
		}
	}
}

// HOW VALUES ARE TO EACH OTHER IS ASKED OF THE TEXT (relate.go): each pair is a range that is so by what two values and more are together, and by no range alone, and one that is a number short of it.
func TestHowValuesAreToEachOther(t *testing.T) {
	const under = `(val (%10 bool) (lt %0 %1)) (val (%11 int) (if %10 (region (pi %12 (int 0 8) (%0 lt %1)) (pi %13 (int 1 9) (%1 gt %12)) BODY (yield %12)) (region (yield %0))))`
	const both = `(val (%10 bool) (le %2 %0)) (val (%11 bool) (if %10 (region (val (%14 bool) (lt %0 %1)) (yield %14)) (region (val (%15 bool) (const false)) (yield %15)))) (val (%16 int) (if %11 (region BODY (yield %0)) (region (yield %1))))`
	const either = `(val (%10 bool) (lt %0 %1)) (val (%11 (int 0 9)) (if %10 (region (yield %0)) (region (yield %1)))) `
	body := func(in, body string) string { return strings.Replace(in, "BODY", body, 1) }
	counts := func(step string) string { // an index to %0, and a count that goes up by 1, or by 2, at some of its rounds
		return strings.Replace(`(val (%20 (int 0 0)) (const 0)) (val (%21 (int 0 9)) (loop (init %20 %20) (region (params (%22 (int 0 9)) (%23 (int 0 9))) (val (%24 bool) (ge %22 %0)) (branch %24 (region (break %23))
		  (region (pi %25 (int 0 8) (%22 lt %0)) (val (%26 (int 1 1)) (const 1)) (val (%31 (int 1 1)) (const 1)) (val (%32 (int 2 2)) (const 2)) (val (%27 (int 1 9)) (add exact %25 %26)) (val (%28 bool) (lt %1 %2))
		    (val (%29 (int 0 9)) (if %28 (region (val (%30 (int 1 9)) (add exact %23 STEP)) (yield %30)) (region (yield %23)))) (continue %27 %29))))))`, "STEP", step, 1)
	}
	for _, c := range []struct{ what, true_, false_ string }{
		{"a difference of two, one below the other", body(under, `(val (%20 (int 1 9)) (sub exact %13 %12))`), body(under, `(val (%20 (int 2 9)) (sub exact %13 %12))`)},
		{"a difference, the test not come out so", body(under, `(val (%20 (int 1 9)) (sub exact %13 %12))`), body(strings.Replace(under, "(yield %0))))", `(val (%21 (int 1 9)) (sub exact %1 %0)) (yield %0))))`, 1), ``)},
		{"two tests in one truth value", body(both, `(val (%20 (int 0 9)) (sub exact %0 %2)) (val (%21 (int 1 9)) (sub exact %1 %2))`), body(both, `(val (%20 (int 0 9)) (sub exact %0 %2)) (val (%21 (int 2 9)) (sub exact %1 %2))`)},
		{"the lesser of two", either + `(val (%20 (int 0 9)) (sub exact %1 %11))`, either + `(val (%20 (int 0 9)) (sub exact %11 %1))`},
		{"what is left of a quotient", `(val (%10 (int 3 3)) (const 3)) (val (%11 (int 0 3)) (div exact %0 %10)) (val (%12 (int 0 9)) (mul exact %11 %10)) (val (%13 (int 0 2)) (sub exact %0 %12))`,
			`(val (%10 (int 3 3)) (const 3)) (val (%11 (int 0 3)) (div exact %0 %10)) (val (%12 (int 0 9)) (mul exact %11 %10)) (val (%13 (int 0 1)) (sub exact %0 %12))`},
		{"no more left than there was", `(val (%10 (int 1 10)) (add exact %1 %3)) (val (%11 (int 0 9)) (rem exact %0 %10)) (val (%12 (int 0 9)) (sub exact %0 %11))`,
			`(val (%10 (int 1 10)) (add exact %1 %3)) (val (%11 (int 0 9)) (rem exact %0 %10)) (val (%12 (int 1 9)) (sub exact %0 %11))`},
		{"a sum and back, at a width it fits", `(val (%10 (int 0 18)) (add wrap %0 %1)) (val (%11 (int 0 9)) (sub exact %10 %1))`, `(val (%10 (int 0 18)) (add wrap %0 %1)) (val (%11 (int 0 8)) (sub exact %10 %1))`},
		{"a product's low word is not the product", `(val (%10 (int 4294967296 4294967296)) (const 4294967296)) (val (%11 (int 0 38654705664)) (mul exact %0 %10))`,
			`(val (%10 (int 4294967296 4294967296)) (const 4294967296)) (val (%11 (int 0 38654705664)) (mul exact %0 %10)) (val (%12 (int 1 4294967295)) (mul wrap %11 %10))`},
		{"a length that is said to be one below", `(val (%10 (int 2 5)) (len %4)) (val (%11 (int 2 2)) (const 2)) (val (%12 bool) (le %11 %10)) (do (assume %12)) (val (%13 (int 5 5)) (const 5)) (val (%14 bool) (le %10 %13)) (do (assume %14))`,
			`(val (%10 (int 2 4)) (len %4)) (val (%11 (int 2 2)) (const 2)) (val (%12 bool) (le %11 %10)) (do (assume %12)) (val (%13 (int 5 5)) (const 5)) (val (%14 bool) (le %10 %13)) (do (assume %14))`},
		{"a length read again, each the other's reason", `(val (%10 (int 0 2147483647)) (len %4)) (val (%11 (int 0 2147483647)) (len %4)) (val (%12 bool) (le %10 %11)) (do (assume %12))`,
			`(val (%10 (int 1 1000)) (len %4)) (val (%11 (int 1 1000)) (len %4)) (val (%12 bool) (le %10 %11)) (do (assume %12))`},
		{"an assumption past a call that may not come back", `(val (%10 (int 0 2147483647)) (len %4)) (val (%13 (int 5 5)) (const 5)) (val (%9 int) (call g)) (val (%14 bool) (le %10 %13)) (do (assume %14)) (val (%15 (int 0 5)) (len %4))`,
			`(val (%10 (int 0 5)) (len %4)) (val (%13 (int 5 5)) (const 5)) (val (%9 int) (call g)) (val (%14 bool) (le %10 %13)) (do (assume %14))`},
		{"a tabulation's index", `(val (%10 (array (int 0 18))) (tabulate %3 (region (params (%11 (int 0 0))) (yield %0))))`, `(val (%10 (array (int 0 18))) (tabulate %0 (region (params (%11 (int 0 7))) (yield %0))))`},
		{"what a table is filled with", `(val (%10 (array (int 0 9))) (tabulate %3 (region (params (%11 (int 0 0))) (yield %0))))`, `(val (%10 (array (int 0 8))) (tabulate %3 (region (params (%11 (int 0 0))) (yield %0))))`},
		{"what is stored in one", `(val (%10 (buffer (int 0 9))) (new %0)) (val (%11 (buffer (int 0 9))) (set %10 %1 %0))`, `(val (%10 (buffer (int 0 8))) (new %0)) (val (%11 (buffer (int 0 8))) (set %10 %1 %0))`},
		{"a new one holds 0", `(val (%10 (buffer (int 0 9))) (new %0))`, `(val (%10 (buffer (int 1 9))) (new %0))`},
		{"what a cell is given", `(val (%10 (cell int 0 9)) (cell-ref %0))`, `(val (%10 (cell int 0 8)) (cell-ref %0))`},
		{"a count that goes up no more than the index", counts("%31"), counts("%32")},
		{"one that is said a number short", counts("%31"), strings.Replace(counts("%31"), "(%23 (int 0 9))", "(%23 (int 0 8))", 1)},
		{"what comes round one and comes out the other", `(val (%20 (int 0 0)) (const 0)) (val (%21 (int 0 9)) (loop (init %0 %20) (region (params (%22 (int 0 9)) (%23 (int 0 9))) (val (%24 bool) (le %22 %20)) (branch %24 (region (break %23)) (region (pi %25 (int 1 9) (%22 gt %20)) (val (%26 (int 1 1)) (const 1)) (val (%27 (int 0 8)) (sub exact %25 %26)) (val (%28 (int 1 9)) (add exact %23 %26)) (continue %27 %28))))))`,
			`(val (%20 (int 0 0)) (const 0)) (val (%21 (int 0 9)) (loop (init %0 %20) (region (params (%22 (int 0 9)) (%23 (int 0 9))) (val (%24 bool) (le %22 %20)) (branch %24 (region (break %23)) (region (pi %25 (int 1 9) (%22 gt %20)) (val (%26 (int 1 1)) (const 1)) (val (%27 (int 0 8)) (sub exact %25 %26)) (val (%28 (int 1 9)) (add exact %23 %26)) (continue %25 %28))))))`},
		{"an operation in its word", `(val (%10 (int 1000000000000000000 1000000000000000000)) (const 1000000000000000000)) (val (%11 int) (mul exact %0 %10))`,
			`(val (%10 (int 2000000000000000000 2000000000000000000)) (const 2000000000000000000)) (val (%11 int) (mul exact %0 %10))`},
		{"what a function gives", `(val (%10 (int 7 9)) (call g))`, `(val (%10 (int 7 8)) (call g))`},
	} {
		for k, b := range []string{c.true_, c.false_} {
			p, err := ir.Read("(ir 1 (target go) (stage P) (ops const add sub mul div rem lt le len new set call assume tabulate cell-ref if ge gt loop yield break continue branch)\n(func f (params (%0 (int 0 9)) (%1 (int 0 9)) (%2 (int 0 9)) (%3 (int 1 1)) (%4 (array (int 0 9)))) (results int) (region " + b + " (yield %0)))\n" +
				"(func g (params) (results (int 7 9)) (internal) (region (val (%0 (int 7 9)) (const 9)) (yield %0))))")
			if err != nil {
				t.Fatalf("%s: %v", c.what, err)
			}
			r := judge.Read(p, host)
			if bad := len(r.Owed)+len(r.Wrong) > 0; bad != (k == 1) {
				t.Errorf("%s, %v: owed %v, denied %v", c.what, k == 0, r.Owed, r.Wrong)
			}
		}
	}
}

// A KEPT CELL IS WHAT IT IS GIVEN, by any of the program's writes, one after the read in the text too. THE PLANTED FAULT takes the first.
func TestAKeptCellIsWhatItIsGiven(t *testing.T) {
	ask := func(what, body, want string) {
		t.Helper()
		p, err := ir.Read("(ir 1 (target go) (stage P) (ops const call yield)\n(func f (params (%0 (int 0 9))) (results (int 0 9)) (region " + body + ")))")
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		r, got := judge.Read(p, host), ""
		switch {
		case len(r.Wrong) > 0:
			got = "wrong"
		case len(r.Owed) > 0:
			got = "owed"
		}
		if got != want {
			t.Errorf("%s: %q, and to be %q: %v %v", what, got, want, r.Owed, r.Wrong)
		}
	}
	const first, more = `(val (%1 (int 4 4)) (const 4)) (val (%2 (int 4 4)) (call f~slot0~0~set %1)) `, ` (val (%4 (int 0 9)) (call f~slot0~0~set %0)) (yield %0)`
	ask("a write", first+`(yield %2)`, "")
	ask("a write, less than it is given", `(val (%2 (int 0 4)) (call f~slot0~0~set %0)) (yield %2)`, "owed")
	ask("one write", first+`(val (%3 (int 4 4)) (call f~slot0~0~get )) (yield %3)`, "")
	ask("two", first+`(val (%3 (int 0 9)) (call f~slot0~0~get ))`+more, "")
	ask("two, and the first alone is said", first+`(val (%3 (int 4 4)) (call f~slot0~0~get ))`+more, "owed")
	ask("another cell's", first+`(val (%3 (int 4 4)) (call f~slot1~0~get )) (yield %3)`, "owed")
	if !planted.Due(t) {
		return
	}
	judge.PlantCellFirstWrite = true
	defer func() { judge.PlantCellFirstWrite = false }()
	ask("two, the first taken for both", first+`(val (%3 (int 4 4)) (call f~slot0~0~get ))`+more, "")
}

// WHAT THE HOST GIVES A FUNCTION OF THE PROGRAM'S IS WHAT ITS HEADER SAYS: `Less(i ∈ 0..2^63-1, …)` had its places owed at every sort (examples/lines/merge.oro).
func TestAFunctionsParametersAreItsHeaders(t *testing.T) {
	with := host
	with.Fn = func(claim string) []string { return map[string][]string{"callback h.Less": {"int 0 9"}}[claim] }
	ask := func(said, want string) {
		t.Helper()
		p, err := ir.Read(`(ir 1 (target go) (stage P) (ops call fn yield)
(func f (params) (results) (region (val (%0 (callback "h.Less")) (fn (callback "h.Less") (region (params (%1 (int ` + said + `))) (yield %1)))) (do (call h.Sort %0)) (yield))))`)
		if err != nil {
			t.Fatal(err)
		}
		r, got := judge.Read(p, with), "so"
		if len(r.Wrong)+len(r.Owed) > 0 {
			got = "owed"
		}
		if got != want {
			t.Errorf("%s: %q, and to be %q: %v %v", said, got, want, r.Owed, r.Wrong)
		}
	}
	ask("0 9", "so")
	ask("0 5", "owed")
	if !planted.Due(t) {
		return
	}
	judge.PlantHeaderUnread = true
	defer func() { judge.PlantHeaderUnread = false }()
	ask("0 9", "owed")
}

// THE ZERO OF A TABLE IS THE EMPTY ONE, so how long it is, is said by it.
func TestAZeroTableIsEmpty(t *testing.T) {
	for says, wrong := range map[string]int{"0 0": 0, "1 1": 1} {
		p, err := ir.Read(`(ir 1 (target windows) (stage P) (ops zero len yield)
(func f (params) (results int) (region (val (%0 (array (int 0 9))) (zero)) (val (%1 (int ` + says + `)) (len %0)) (yield %1))))`)
		if err != nil {
			t.Fatal(err)
		}
		if r := judge.Read(p, host); len(r.Owed) != 0 || len(r.Wrong) != wrong {
			t.Errorf("said %s: owed %v, denied %v; want none and %d", says, r.Owed, r.Wrong, wrong)
		}
	}
}

// WHAT AN UNSIGNED WORD IS SAID TO BE AT LEAST (ir/long.go) is asked of each call, and read by the function: its arm for 0 is one no run comes to.
func TestAnUnsignedWordsLeastIsAsked(t *testing.T) {
	t.Parallel()
	reads := func(least, given string) judge.Report {
		p, err := ir.Read(`(ir 1 (target windows) (stage P) (ops const call if yield)
  (func f (params (%0 u64)) (results (int 0 0)) (final) (internal)` + least + `
    (region (val (%1 (int 0 0)) (const 0)) (val (%2 u64) (call u64-of %1)) (val (%3 bool) (call "u64=" %0 %2))
      (val (%4 (int 0 0)) (if %3 (region (val (%5 int) (const 1)) (yield %5)) (region (yield %1)))) (yield %4)))
  (func main (params) (results int) (final)
    (region (val (%0 (int ` + given + ` ` + given + `)) (const ` + given + `)) (val (%1 u64) (call u64-of %0)) (val (%2 (int 0 0)) (call f %1)) (yield %2))))`)
		if err != nil {
			t.Fatal(err)
		}
		h := host
		h.Unsigned, h.Call = true, func(n string) judge.Call { return judge.Call{As: n} }
		return judge.Read(p, h)
	}
	if r := reads(" (long (%0 1))", "7"); len(r.Wrong)+len(r.Owed) != 0 {
		t.Errorf("of 7, said to be 1 or more: %v %v", r.Owed, r.Wrong)
	}
	if r := reads("", "7"); len(r.Wrong) == 0 {
		t.Errorf("with nothing said, the arm for 0 is one a run may take, and the text was believed")
	}
	if r := reads(" (long (%0 1))", "0"); len(r.Wrong)+len(r.Owed) == 0 {
		t.Errorf("0 given to one said to be 1 or more was believed")
	}
}
