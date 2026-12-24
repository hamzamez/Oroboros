package build

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A HOLE TAKES A PRIMARY EXPRESSION, and a number written is not one where it has a sign or a dot comes next: `5.toFixed(2)`, `--5` and `-2 ** 2` are no JavaScript, and `-2.5.toFixed(1)` is the number (-(2.5.toFixed(1))). Every
// declaration of the browser's is written with -5, 2.5 and 5 in its holes, and node reads the whole.
func TestANumberInAHoleIsHeldWhole(t *testing.T) {
	planted.Beside(t)
	for _, c := range []struct{ form, a, want string }{
		{"%s.toFixed(%s)", "5", "(5).toFixed(5)"}, {"%s.toFixed(1)", "-2.5", "(-2.5).toFixed(1)"}, {"-%s", "-5", "-(-5)"}, {"-%s", "5", "-5"}, {"%s ** 2", "-2", "(-2) ** 2"}, {"2 ** %s", "-2", "2 ** -2"},
		{"f(%s, %s)", "-5", "f(-5, -5)"}, {"%[1]s < 0 ? -%[1]s : %[1]s", "-7", "-7 < 0 ? -(-7) : -7"}, {"%s - %s", "-5", "-5 - -5"}, {"%s.x", "v5", "v5.x"}, {"f(...%s)", "5", "f(...5)"}, {"%s %% 2", "-5", "-5 % 2"},
	} {
		if got := emit.Fill(c.form, c.a, c.a); got != c.want {
			t.Errorf("%s of %s is %s, want %s", c.form, c.a, got, c.want)
		}
	}
	tg, err := emit.LoadTarget("../../targets/browser")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for n, p := range tg.Prims.All() {
		if (p.Kind == "expr" || p.Kind == "stmt") && p.Form != "" && len(p.Args) > 0 && len(p.Static) == 0 { // a family has no text before its sets
			names = append(names, n)
		}
	}
	sort.Strings(names)
	dir := t.TempDir()
	read := func(a string) string {
		var b strings.Builder
		for i, n := range names {
			p := tg.Prims.At(n)
			args := make([]string, len(p.Args))
			for j := range args {
				args[j] = a
			}
			dests := strings.Contains(p.Form, "%r") // a call that throws is a statement into its results
			said := emit.Fill(emit.FillDests(p.Form, []string{"r0", "r1", "r2", "r3", "r4", "r5"}), args...)
			if p.Kind == "expr" && !dests {
				said = "return (" + said + ")"
			}
			fmt.Fprintf(&b, "async function f%d() { %s; } // %s\n", i, strings.ReplaceAll(said, "\n", " "), n)
		}
		f := filepath.Join(dir, "all.js")
		if err := os.WriteFile(f, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("node", "--check", f).CombinedOutput(); err != nil {
			return string(out)[:min(len(out), 600)]
		}
		return ""
	}
	if len(names) < 5000 {
		t.Fatalf("%d declarations read, so little is checked", len(names))
	}
	for _, a := range []string{"x", "-5", "2.5", "5"} {
		if out := read(a); out != "" {
			t.Errorf("with %s in each hole: %s", a, out)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantLiteralPasted = true
	five, neg := read("5"), read("-5")
	emit.PlantLiteralPasted = false
	if five == "" || neg == "" {
		t.Error("a number pasted as it is written is read by node all the same, so this sees nothing")
	}
}
