package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE IN A CELL A HOST WRITES IS THE CELL'S OWN (celltable-2026-12-24). A host writes a cell through a reference to a fresh copy (ADR 0048), and what was copied of a table was where it is: json.Unmarshal puts what it reads in the storage it finds, so `var box := t` made t "x;b;c", and a table of tables' rows likewise. And what
// the host is told it is given, `*[]int`, holds of the table put there: it went as the []byte its entries would let it be, and Go refused the program. THE PLANTED FAULTS: the storage shared, the rows alone shared, the table held by its entries.
func TestACellsTableIsItsOwn(t *testing.T) {
	const head = "use go\nuse go/fmt\nuse go/strings\nuse go/encoding/json\n\nexport fn main() {\n"
	cases := []struct {
		what, body, want string
		fault            *bool
	}{
		{"a table a host made", `    t = strings.Split("a,b,c", ",")
    var box := t
    ignore(json.Unmarshal(array { 91, 34, 120, 34, 93 }, box))
    fmt.Println(strings.Join(box, ";"), strings.Join(t, ";"))
`, "x a;b;c", &eval.PlantCellTableShared},
		{"its rows", `    a = array { strings.Split("a,b", ","), strings.Split("c", ",") }
    var box := a
    ignore(json.Unmarshal(array { 91, 91, 34, 120, 34, 93, 93 }, box))
    fmt.Println(len(box), strings.Join(a[0], ";"))
`, "1 a;b", &eval.PlantRowsShared},
		{"small integers", `    var box := array { 1, 2, 3 }
    ignore(json.Unmarshal(array { 91, 52, 93 }, box))
    fmt.Println(len(box), if len(box) > 0 { box[0] } else { 0 })
`, "1 4", &ir.PlantCellTableFree},
	}
	ask := func(body string) string {
		out, err := buildAndRun(t, head+body+"}\n", "go", "")
		if err != nil {
			return err.Error()
		}
		return strings.TrimSpace(out)
	}
	for _, c := range cases {
		if got := ask(c.body); got != c.want {
			t.Errorf("%s: %q, want %q", c.what, got, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range cases {
		*c.fault = true
		got := ask(c.body)
		*c.fault = false
		if got == c.want {
			t.Errorf("%s: with its fault it is still %q, so the test cannot fail", c.what, got)
		}
	}
}

// A CHOICE OF TWO SORTS IS ONE OF THE HOST'S INTERFACE where each arm is put in it, `go.value(v)`, Go's any(v): the arms alone are two sorts, and refused.
func TestAChoiceInTheHostsInterface(t *testing.T) {
	t.Parallel()
	src := func(one, two string) string {
		return "use go\nuse go/fmt\nuse go/os\n\nfn pick(n ∈ Int) (go.Value) { if n > 1 { " + one + " } else { " + two + " } }\nexport fn main() { fmt.Println(pick(len(os.Args())), pick(len(os.Args()) + 1)) }\n"
	}
	if out, err := buildAndRun(t, src("go.value(n)", `go.value("one")`), "go", ""); err != nil || strings.TrimSpace(out) != "one 2" {
		t.Errorf("each arm put in the interface: %q, %v", out, err)
	}
	if _, err := buildAndRun(t, src("n", `"one"`), "go", ""); err == nil || !strings.Contains(err.Error(), "the branches of a conditional are Int and String") {
		t.Errorf("the arms alone: %v", err)
	}
}
