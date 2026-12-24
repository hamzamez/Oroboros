package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A TABLE LENT TO A FUNCTION A HOST CALLS IS WRITTEN WHOLE (lentwhole-2026-12-24): `t := array { 1, 2 }` in one made a table of the function's own and lost it with the function, so the program printed 5.
// Where another table is left, by an assignment, on one way alone, from the table itself or from another that is lent beside it, it is written into the storage lent.
func TestATableLentIsWrittenWhole(t *testing.T) {
	const twice, once, each = "go/math/rand", "windows/synchapi", "js/Array"
	program := func(host, vars, body, after string) string {
		call := map[string]string{
			twice: "    rand.Shuffle(2, fn(i, j) { BODY })\n",
			once:  "    var b := synchapi.InitOnceInitialize()\n    ignore(synchapi.InitOnceExecuteOnce(b, fn(o, c) { BODY; 1 }))\n",
			each:  "    Array.forEach(alloc(array { 0 }), fn(x) { BODY })\n",
		}[host]
		return "use io\nuse " + host + "\nexport fn main() {\n    " + vars + "\n" + strings.Replace(call, "BODY", body, 1) + "    io.print_int(" + after + ")\n}\n"
	}
	on := map[string]string{twice: "go", once: "windows", each: "js"}
	const one, two = "var t := array { 5, 6 }", "var t := array { 5, 6 }\n    var u := array { 7, 8 }"
	const swap = "x = t; t := u; u := x"
	cases := []struct{ vars, body, after, want string }{
		{one, "t := array { 1, 2 }", "t[0] * 10 + t[1]", "12"},
		{one, "t[0] := 4; t := array { t[1 - k] : k ∈ 0..1 }", "t[0] * 10 + t[1]", "64"},
		{one, "if t[0] == 5 { t := array { 1, 2 } } else { t[0] := 7 }", "t[0]", "1"},
		{one, "if t[0] == 4 { t := array { 1, 2 } } else { t[0] := 7 }", "t[0]", "7"},
		{two, swap, "t[0] * 10 + u[0]", "75"},
	}
	for _, c := range cases {
		for host, target := range on {
			if out, err := runOn(t, program(host, c.vars, c.body, c.after), target); err != nil || out != c.want {
				t.Errorf("%s: %s: %q, %v; want %s", target, c.body, out, err, c.want)
			}
		}
	}
	if _, err := buildOnly(t, program(twice, one, "t := array { 1, 2, 3 }", "t[0]"), "go"); err == nil || !strings.Contains(err.Error(), "what it leaves in t is of another length") {
		t.Errorf("a table of another length: %v", err)
	}
	// and one the host lends, a reader's
	const reader = "use go/io as gio\nuse go/bufio\nuse go/bufio/Reader\nuse go/fmt\nuse result\nexport fn main() {\n    var n := 0\n" +
		"    s = bufio.NewReaderSize(record { Read : fn(p) {\n        if n == 0 && len(p) == 16 { n := 1; p := array { 65 + k : k ∈ 0..15 }; (16, result.'ok(())) } else { (0, result.'err(gio.EOF())) }\n    } }, 16)\n" +
		"    (text, e) = Reader.ReadString(s, 10)\n    ignore(e)\n    ignore(fmt.Println(text))\n}\n"
	if out, err := runOn(t, reader, "go"); err != nil || out != "ABCDEFGHIJKLMNOP" {
		t.Errorf("a reader's table: %q, %v", out, err)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		plant      *bool
		what, want string
		src        string
	}{
		{&eval.PlantLentWholeLost, "lost", "56", program(twice, one, cases[0].body, cases[0].after)},
		{&eval.PlantLentWrittenAtOnce, "written at once", "77", program(twice, two, swap, "t[0] * 10 + u[0]")},
	} {
		*c.plant = true
		out, err := runOn(t, c.src, "go")
		*c.plant = false
		if err != nil || out != c.want {
			t.Errorf("planted, %s: %q, %v; want the wrong %s", c.what, out, err, c.want)
		}
	}
}
