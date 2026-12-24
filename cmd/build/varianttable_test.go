package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

const steps = "use io\nuse result\nset Step = 'go(0..9) ∪ 'back(0..9) ∪ 'stay\nset Light = 'red ∪ 'green\n"

// A TABLE OF A VARIANT THAT CARRIES SOMETHING IS A SET a definition takes, answers and is lent (the book's finding 363): Array(S) for S = Σ_c A_c is a column of tags and one of each slot,
// and t ∈ Array(S) is each entry's payload in its tag's set.
func TestATableOfAVariantIsASet(t *testing.T) {
	planted.Beside(t)
	walk := "fn run(t ∈ Array(Step)) (Int) { loop k = 0, at = 0 { k == len(t) -> at; else -> again(k + 1, case t[k] { 'go(n) -> (at + n) mod 100; 'back(n) -> (at + 100 - n) mod 100; 'stay -> at }) } }\n"
	for _, c := range []struct{ what, defs, main, want string }{
		{"a parameter", walk, "run(array { 'go(3), 'stay, 'back(1) })", "2"},
		{"of Options", "fn sum(t ∈ Array(Option(0..9))) (Int) { loop k = 0, s = 0 { k == len(t) -> s; else -> again(k + 1, case t[k] { 'some(n) -> (s + n) mod 1000; 'none -> s }) } }\n", "sum(array { 'some(3), 'none, 'some(4) })", "7"},
		{"of a library's", "fn f(t ∈ Array(result.Result(0..9, Int))) (Int) { case t[0] { result.'ok(n) -> n; result.'err(_) -> 1 } }\n", "f(array { result.'ok(4), result.'err(3) })", "4"},
		{"an answer", walk + "fn made(n ∈ 0..20) (Array(Step)) { array { if k mod 2 == 0 { 'go(k mod 10) } else { 'stay } : k ∈ 0..n } }\n", "run(made(6))", "12"},
		{"a part of a record", "fn f(r ∈ record { a ∈ Array(Step) }) (Int) { case r.a[0] { 'go(n) -> n; else -> 0 } }\n", "f(record { a : array { 'go(5) } })", "5"},
	} {
		for _, target := range []string{"go", "js"} {
			got, err := runOn(t, steps+c.defs+"export fn main() { ignore(io.print_int("+c.main+")) }\n", target)
			if err != nil || strings.TrimSpace(got) != c.want {
				t.Errorf("%s on %s: %q, %v; want %s", c.what, target, got, err, c.want)
			}
		}
	}
	lent := steps + "fn turn(t ∈ Array(Step) inout) () { t[0] := 'back(%) }\nexport fn main() { var t := array { 'go(1), 'stay }; turn(t); case t[0] { 'back(n) -> ignore(io.print_int(n)); else -> () } }\n"
	if got, err := runOn(t, strings.Replace(lent, "%", "2", 1), "go"); err != nil || strings.TrimSpace(got) != "2" {
		t.Errorf("lent: %q, %v", got, err)
	}
	refused := []struct{ what, src, want string }{
		{"a payload outside its set", steps + walk + "export fn main() { ignore(io.print_int(run(array { 'go(12), 'stay }))) }\n", "run's parameter t is in Array(Step), and is given a value outside it"},
		{"integers", steps + walk + "export fn main() { ignore(io.print_int(run(array { 1, 2 }))) }\n", "in entry 1 of a table: an integer literal is Int, but Step is required here"},
		{"an answer outside it", steps + "fn made(n ∈ 0..20) (Array(Step)) { array { 'go(k) : k ∈ 0..n } }\nexport fn main() { ignore(io.print_int(len(made(15)))) }\n", "the body does not establish that its result is in Array(Step)"},
		{"written outside it", strings.Replace(lent, "%", "12", 1), "what it leaves in the buffer it is lent is in Array(Step)"},
		{"an entry point's parameter", steps + "export fn f(t ∈ Array(Step)) (Int) { len(t) }\nexport fn main() { () }\n", "f's parameter t ∈ Array(Step) is a table of a variant, and f is an entry point"},
		{"of bare tags", steps + "export fn f(t ∈ Array(Light)) (Int) { len(t) }\nexport fn main() { () }\n", "f's parameter t ∈ Array(Light) is a table of a variant, and f is an entry point"},
		{"an entry point's answer", steps + "export fn f(n ∈ 0..9) (Array(Step)) { array { 'go(n) } }\nexport fn main() { () }\n", "f answers Array(Step), a table of a variant, and is an entry point"},
	}
	for _, c := range refused {
		if _, err := buildOnly(t, c.src, "go"); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s\n  want %q\n  got  %v", c.what, c.want, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	core.PlantVariantTableNoSet = true
	_, err := buildOnly(t, steps+walk+"export fn main() { ignore(io.print_int(run(array { 'go(3) }))) }\n", "go")
	core.PlantVariantTableNoSet = false
	if err == nil {
		t.Error("planted, no set read: accepted")
	}
	core.PlantVariantTableCrosses = true
	_, err = buildOnly(t, refused[4].src, "go")
	core.PlantVariantTableCrosses = false
	if err != nil && strings.Contains(err.Error(), "is an entry point") {
		t.Errorf("planted, a table of a variant crosses: still refused at the entry point: %v", err)
	}
}
