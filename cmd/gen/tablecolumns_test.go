package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE OF RECORDS HOLDS EACH FIELD IN ITS OWN SET (the raylib session's wall 16; ir/columns.go). Each program is accepted, and with `was` made `is` refused for the reason.
var tableColumns = []struct{ what, src, was, is, why string }{
	{"a list nobody touches", `fn f(l ∈ Array(L) inout, n ∈ 0..3) where len(l) == 4 { () }`, "{ () }", "{ l[n].x := 10 }", "what it leaves in the buffer it is lent"},
	{"a record put in", `fn f(l ∈ Array(L) inout, n ∈ 0..3) where len(l) == 4 { l[n] := record { x : n, y : 100 * n } }`, "x : n, y : 100 * n", "y : n, x : 100 * n", "what it leaves in the buffer it is lent"},
	{"a loop that writes one field", `fn f(l ∈ Array(L) inout, n ∈ 0..3) where len(l) == 4 { loop i = 0 { i < 4 -> { l[i].y := 7 * i; again(i + 1) }; else -> () } }`, "l[i].y", "l[i].x", "what it leaves in the buffer it is lent"},
	{"a loop that writes a field of itself", `fn f(l ∈ Array(L) inout, n ∈ 0..3) where len(l) == 4 { loop i = 0 { i < 4 -> { l[i].x := 9 - l[i].x; again(i + 1) }; else -> () } }`, "9 - l[i].x", "9 - l[i].y", "what it leaves in the buffer it is lent"},
	{"a part of it", `fn f(l ∈ Array(L) inout, n ∈ 0..3) where len(l) == 4 { g(l[1:3]) }
fn g(l ∈ Array(L) inout) where len(l) == 2 { l[1].x := 3 }`, "l[1].x := 3", "l[1].x := 30", "what it leaves in the buffer it is lent"},
	{"one that is read", `fn f(l ∈ Array(L), n ∈ 0..3) (0..9) where len(l) == 4 { l[n].x }`, "l[n].x", "l[n].y", "does not establish 0 <= result && result <= 9"},
	{"pairs", `fn f(l ∈ Array((0..9, 0..999)), n ∈ 0..3) (0..9) where len(l) == 4 { l[n][0] }`, "l[n][0]", "l[n][1]", "does not establish 0 <= result && result <= 9"},
	{"an unbounded field beside", `fn f(l ∈ Array(record { x ∈ 0..9, y ∈ Int }), n ∈ 0..3) (0..9) where len(l) == 4 { l[n].x }`, "l[n].x", "l[n].y", "does not establish 0 <= result && result <= 9"},
}

func columnsSrc(src string) string {
	call := "ignore(f(t, 2))"
	if strings.Contains(src, "inout") {
		call = "f(t, 2)"
	}
	el := "record { x : k mod 10, y : k * 100 }"
	if strings.Contains(src, "Array((") {
		el = "(k mod 10, k * 100)"
	}
	return "use io\nset L = record { x ∈ 0..9, y ∈ 0..999 }\n" + src + "\nexport fn main() {\n  var t := array { " + el + " : k ∈ 0..3 }\n  " + call + "\n  io.print_int(1)\n}\n"
}

func TestATablesColumnsAreEachInItsSet(t *testing.T) {
	planted.Beside(t)
	for _, c := range tableColumns {
		src := columnsSrc(c.src)
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err != nil {
			t.Errorf("%s: %v", c.what, err)
		}
		bad := strings.Replace(src, c.was, c.is, 1)
		if bad == src {
			t.Fatalf("%s: nothing changed", c.what)
		}
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": bad}); err == nil || !strings.Contains(err.Error(), c.why) {
			t.Errorf("%s, changed: want it refused with %q, got %v", c.what, c.why, err)
		}
	}
	// and what a caller lends owes each field its own set
	for _, l := range []string{"Array(L)", "Array(L) inout"} {
		src := strings.Replace(columnsSrc("fn f(l ∈ "+l+", n ∈ 0..3) (0..9) where len(l) == 4 { l[n].x }"), "k mod 10", "k + 9", 1)
		src = strings.Replace(src, "  f(t, 2)", "  ignore(f(t, 2))", 1)
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "f's parameter l is in") {
			t.Errorf("a list with an x of 12 given to %s: %v", l, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant *bool
		of    int
		false bool // the fault believes the changed program; else it refuses the true one
	}{{&ir.PlantRowsJoined, 0, false}, {&ir.PlantRowsJoined, 5, false}} {
		src := columnsSrc(tableColumns[c.of].src)
		*c.plant = true
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		*c.plant = false
		if err == nil {
			t.Errorf("%s: the fault is not seen", tableColumns[c.of].what)
		}
	}
}

// A FIELD OF NO INTEGERS SAYS NOTHING OF THE OTHERS (the raylib session's wall 17): a flag or a text beside a number had lost the number's set. Each is accepted, and changed is refused.
func TestAFlagBesideANumberKeepsItsSet(t *testing.T) {
	planted.Beside(t)
	program := func(flag, value, f string) string {
		call := "ignore(f(t, 2))"
		if strings.Contains(f, "(9)") {
			call = "f(t, 2)"
		}
		return "use io\nset L = record { a ∈ 0..9, m ∈ " + flag + ", x ∈ 0..999 }\n" + strings.Replace(f, "(9)", "", 1) + "\nexport fn main() {\n  var t := array { record { a : k, m : " + value + ", x : 100 * k } : k ∈ 0..3 }\n  " + call + "\n  io.print_int(1)\n}\n"
	}
	sets := []struct{ flag, value string }{{"Bool", "k == 2"}, {"String", `"a"`}}
	forms := []struct{ what, src, was, is, why string }{
		{"one that is read", `fn f(l ∈ Array(L), n ∈ 0..3) (0..9) where len(l) == 4 { l[n].a }`, "l[n].a", "l[n].x", "does not establish 0 <= result && result <= 9"},
		{"the last", `fn f(l ∈ Array(L), n ∈ 0..3) (0..999) where len(l) == 4 { l[n].x }`, "l[n].x", "l[n].x + 1", "does not establish 0 <= result && result <= 999"},
		{"a list nobody touches", `fn f(l ∈ Array(L) inout, n ∈ 0..3)(9) where len(l) == 4 { () }`, "{ () }", "{ l[n].a := 10 }", "what it leaves in the buffer it is lent"},
		{"a flag written", `fn f(l ∈ Array(L) inout, n ∈ 0..3)(9) where len(l) == 4 { l[n].m := l[0].m; l[n].a := l[1].a }`, "l[1].a", "l[1].x", "what it leaves in the buffer it is lent"},
	}
	for _, s := range sets {
		for _, c := range forms {
			src := program(s.flag, s.value, c.src)
			if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err != nil {
				t.Errorf("%s beside a %s: %v", c.what, s.flag, err)
			}
			bad := strings.Replace(src, c.was, c.is, 1)
			if bad == src {
				t.Fatalf("%s: nothing changed", c.what)
			}
			if _, err := surfaceGen(t, "go", map[string]string{"p.oro": bad}); err == nil || !strings.Contains(err.Error(), c.why) {
				t.Errorf("%s beside a %s, changed: want it refused with %q, got %v", c.what, s.flag, c.why, err)
			}
		}
		// what a caller lends is in its set beside a flag too
		src := strings.Replace(program(s.flag, s.value, forms[0].src), "a : k,", "a : k + 9,", 1)
		if _, err := surfaceGen(t, "go", map[string]string{"p.oro": src}); err == nil || !strings.Contains(err.Error(), "f's parameter l is in") {
			t.Errorf("a list with an a of 12 beside a %s: %v", s.flag, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant *bool
		of    int
	}{{&eval.PlantFlagEndsTheRow, 0}, {&ir.PlantConstantsOfALoopAlone, 3}} {
		*c.plant = true
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": program("Bool", "k == 2", forms[c.of].src)})
		*c.plant = false
		if err == nil {
			t.Errorf("%s: the fault is not seen", forms[c.of].what)
		}
	}
}

// THE LAST OF MANY FIELDS IS PUT IN ITS OWN COLUMN AS THE FIRST IS (wall 18): a row of twelve given to the function that puts it in the list.
func TestARowOfManyFieldsIsPutInWhole(t *testing.T) {
	planted.Beside(t)
	const program = `use io
set L = record { a ∈ 0..9, b ∈ 0..999, c ∈ 0..999, d ∈ 0..999, e ∈ 0..999, f ∈ 0..999, g ∈ 0..999, h ∈ 0..999, i ∈ 0..999, j ∈ 0..999, k ∈ 0..999, l ∈ 0..9 }
fn line(k ∈ 0..36) (0..9, 0..9) { case { k == 0 -> (1, 2); k == 1 -> (3, 4); k > 20 -> (k % 10, 5); else -> (0, k / 4) } }
fn put(t ∈ Array(L) inout, n ∈ 0..39, x ∈ L) where len(t) == 40 { t[n] := x }
fn f(t ∈ Array(L) inout) where len(t) == 40 {
    loop k = 0 {
        k > 36 -> ()
        else -> { (x, y) = line(k); put(t, k, record { a : x, b : k, c : k, d : k, e : k, f : k, g : k, h : k, i : k, j : k, k : k, l : y }); again(k + 1) }
    }
}
export fn main() {
    var t := array { record { a : 0, b : 0, c : 0, d : 0, e : 0, f : 0, g : 0, h : 0, i : 0, j : 0, k : 0, l : 0 } : _ ∈ 0..39 }
    f(t)
    io.print_int(t[30].l)
}
`
	compiles := func(src string) error {
		_, err := surfaceGen(t, "go", map[string]string{"p.oro": src})
		return err
	}
	if err := compiles(program); err != nil {
		t.Error(err)
	}
	if err := compiles(strings.Replace(program, "l : y", "l : k", 1)); err == nil || !strings.Contains(err.Error(), "put's parameter x.l is in 0..9") {
		t.Errorf("a last field out of its set: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantNamesCounted = true
	defer func() { ir.PlantNamesCounted = false }()
	if compiles(program) == nil {
		t.Error("the fault is not seen")
	}
}
