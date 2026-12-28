package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A LARGER RECORD IS CUT WHERE IT IS GIVEN (ADR 0308 item 2): a call's argument has the labels its parameter asks, of data as of functions, and the function sees no other. It is a rule
// of giving, and the set is exact all the same: a claim, an answer and what a table holds have the labels said and no more. What is cut away may not be a failure nobody looked at.
func TestALargerRecordIsCutWhereItIsGiven(t *testing.T) {
	planted.Beside(t)
	const (
		sum  = "fn sum(r ∈ record { a ∈ Int, b ∈ 0..9 }) (Int) { r.a + r.b }\n"
		low  = "fn apart(r ∈ set { r ∈ record { a ∈ Int, b ∈ Int } : r.a < r.b }) (Int) { r.b - r.a }\n"
		same = "fn same(r ∈ record { a ∈ Int }, s ∈ record { a ∈ Int }) (Bool) { r == s }\n"
		half = "fn half(n ∈ Int) (result.Result(Int, String)) { if n mod 2 == 0 { result.'ok(n / 2) } else { result.'err(\"odd\") } }\n"
		run  = "fn run(m ∈ record { op ∈ fn(a ∈ Int) (Int) }) (Int) { m.op(3) }\n"
	)
	of := func(defs, body string) string {
		return "use io\nuse result\n" + defs + "export fn main() { " + body + " }\n"
	}
	rows := []struct{ name, src, want string }{
		{"named", of(sum, `p = record { a : 1, b : 2, c : "x" }; io.print_int(sum(p))`), "3"},
		{"within another", of("fn f(r ∈ record { p ∈ record { a ∈ Int }, n ∈ Int }) (Int) { r.p.a + r.n }\n", `io.print_int(f(record { n : 1, p : record { a : 2, b : 9 }, q : "t" }))`), "3"},
		{"its set's claim", of(low, "io.print_int(apart(record { a : 1, b : 5, c : 3 }))"), "4"},
		{"what is cut away is run", of(sum+"fn tell(n ∈ Int) (Int) { io.print_line(decimal(n)); n }\n", "io.print_int(sum(record { a : tell(5), z : tell(6), b : 2 }))"), "5 6 7"},
		{"equal in what is asked", of(same, "io.print_int(if same(record { a : 1, b : 2 }, record { a : 1, b : 3 }) { 1 } else { 0 })"), "1"},
		{"functions", of(run, "io.print_int(run(record { op : fn(a) { a + 1 }, more : 7 }))"), "4"},
	}
	refused := []struct{ name, src, says string }{
		{"its set's claim, false", of(low, "io.print_int(apart(record { a : 5, b : 1, c : 3 }))"), "apart requires r.a < r.b, which is false"},
		{"the function sees no other", of("fn f(r ∈ record { a ∈ Int }) (Int) { r.b }\n", "io.print_int(f(record { a : 1, b : 2 }))"), "a record of a has no b"},
		{"a label too few", of(sum, "io.print_int(sum(record { a : 1, c : 2 }))"), "gives no b"},
		{"an answer", of("fn mk(n ∈ 0..9) (record { a ∈ Int }) { record { a : 1, b : n } }\n", "io.print_int(mk(2).a)"), "gives b, which is not among its labels"},
		{"a claim", of("", "p ∈ record { a ∈ Int } = record { a : 1, b : 2 }; io.print_int(p.a)"), "gives b, which is not among its labels"},
		{"a table's entries", of("fn count(t ∈ Array(record { a ∈ Int })) (Int) { len(t) }\n", "io.print_int(count(array { record { a : 1, b : 2 } }))"), "gives b, which is not among its labels"},
		{"one that is lent", of("fn f(r ∈ record { a ∈ Int } inout) () { r.a := 3 }\n", "var p := record { a : 1, b : 2 }; f(p); io.print_int(p.a + p.b)"), "gives b, which is not among its labels"},
		{"a failure nobody looked at", of(sum+half, "io.print_int(sum(record { a : 1, b : 2, e : half(3) }))"), "with a label it does not ask for, e, whose value is of a relevant type"},
		{"the same, beside functions", of(run+half, "io.print_int(run(record { op : fn(a) { a + 1 }, e : half(3) }))"), "with a label it does not ask for, e, whose value is of a relevant type"},
	}
	for _, r := range rows {
		if got, err := runOnMayFail(t, r.src, "go"); err != nil || strings.Join(strings.Fields(got), " ") != r.want {
			t.Errorf("%s: want %s, got %q %v", r.name, r.want, got, err)
		}
	}
	for _, r := range refused {
		if got, err := runOnMayFail(t, r.src, "go"); err == nil || !strings.Contains(err.Error(), r.says) {
			t.Errorf("%s: want %q, got %q %v", r.name, r.says, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantRecordGivenWhole = true
	for _, r := range rows[:5] {
		if _, err := runOnMayFail(t, r.src, "go"); err == nil {
			t.Errorf("PlantRecordGivenWhole: %s: accepted all the same", r.name)
		}
	}
	eval.PlantRecordGivenWhole = false
	eval.PlantCutForgets = true
	defer func() { eval.PlantCutForgets = false }()
	for _, r := range refused[len(refused)-2:] {
		if _, err := runOnMayFail(t, r.src, "go"); err != nil {
			t.Errorf("PlantCutForgets: %s: refused all the same: %v", r.name, err)
		}
	}
}
