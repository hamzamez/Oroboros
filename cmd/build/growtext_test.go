package build

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// growForms are loops over a text: the body of a function of n, c and w, and whether Go writes the text in place.
var growForms = []struct {
	body    string
	inPlace bool
}{
	{`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ w) }`, true},
	{`loop i = 0, s = w { i == n -> s ++ "."; else -> again(i + 1, s ++ "a" ++ w ++ "é") }`, true},
	{`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, if i mod 3 == c { s ++ w } else { s }) }`, true},
	{`loop i = 0, s = "" { i == n -> s; i == 5 -> s ++ "!"; i mod 3 == c -> again(i + 1, s); else -> again(i + 1, s ++ (if i mod 2 == 0 { "x" } else { w })) }`, true},
	{`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, loop j = 0, t = s ++ "(" { j == c -> t ++ ")"; else -> again(j + 1, t ++ w) }) }`, true},
	{`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ (loop j = 0, t = "" { j == c -> t; else -> again(j + 1, t ++ w) })) }`, true},
	{`{ (s, t) = loop i = 0, s = "", t = "<" { i == n -> (s, t); else -> again(i + 1, s ++ w, t ++ "b") }; t ++ s ++ t }`, true},
	{`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ (w ++ "=" ++ (if i == c { w } else { "." }))) }`, true},
	{`loop i = 0, s = "" { i == n -> s; else -> { p = w ++ "="; again(i + 1, s ++ p ++ p) } }`, true},
	{`loop i = 0, s = w { i == n -> s ++ s; else -> again(i + 1, s ++ "k") }`, false},
	// and those that read a version once there is a later one, or hand it to another
	{`loop i = 0, s = "" { i == n -> s; else -> { t = s ++ "x"; again(i + 1, if i mod 3 == c { t } else { s }) } }`, false},
	{`loop i = 0, s = "" { i == n -> s; else -> { t = s ++ "x"; again(i + 1, s ++ t) } }`, false},
	{`loop i = 0, s = w { i == n -> s; else -> again(i + 1, s ++ s) }`, false},
	{`loop i = 0, s = "" { i == n -> s; else -> { t = s ++ "x"; u = s ++ "y"; again(i + 1, if i mod 3 == c { u } else { t }) } }`, false},
	{`{ (s, t) = loop i = 0, s = "a", t = "b" { i == n -> (s, t); else -> again(i + 1, t, s ++ w) }; s ++ "," ++ t }`, false},
	{`{ (s, t) = loop i = 0, s = "a", t = "b" { i == n -> (s, t); else -> again(i + 1, s ++ w, s) }; s ++ "," ++ t }`, false},
}

// growProgram calls each on numbers known only as it runs, or the compiler would run the loops itself.
func growProgram(bodies []string) string {
	var src strings.Builder
	src.WriteString("use io\nuse os\n")
	for i, b := range bodies {
		fmt.Fprintf(&src, "fn g%d(n ∈ 0..9, c ∈ 0..2, w ∈ String) (String) { %s }\n", i, b)
	}
	src.WriteString("export fn main() {\n    one = len(os.Args()) mod 2\n")
	for i := range bodies {
		for _, a := range []string{`0, one, "p"`, `one, 0, "αb"`, `4 * one, one, "-"`, `7 * one, 2 * one, "yz"`} {
			fmt.Fprintf(&src, "    io.print_line(g%d(%s))\n", i, a)
		}
	}
	src.WriteString("}\n")
	return src.String()
}

// A TEXT A LOOP ADDS TO IS WRITTEN IN PLACE (ir/growtext.go), and is the text it was: each form, and random ones, against windows, which copies.
func TestATextThatGrowsIsWrittenInPlace(t *testing.T) {
	planted.Beside(t)
	var bodies []string
	for _, f := range growForms {
		bodies = append(bodies, f.body)
	}
	fixed := growProgram(bodies)
	want := ownedRun(t, "windows", fixed, "")
	if got := ownedRun(t, "go", fixed, ""); got != want {
		t.Errorf("in place:\n%.900s\nand on windows:\n%.900s", got, want)
	}
	if !planted.Due(t) {
		return
	}
	ir.PlantTextOldTaken = true
	if got := ownedRun(t, "go", fixed, ""); got == want {
		t.Error("PlantTextOldTaken: a version is written over, and it prints the same")
	}
	ir.PlantTextOldTaken = false
	ir.PlantTextPartsSwapped = true
	if got := ownedRun(t, "go", fixed, ""); got == want {
		t.Error("PlantTextPartsSwapped: a text's parts are written the second first, and it prints the same")
	}
	ir.PlantTextPartsSwapped = false
}

func TestRandomTextsThatGrow(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	var text func(d int) string
	names := []string{"s", "t"}
	text = func(d int) string {
		if d == 0 || r.Intn(3) == 0 {
			return []string{"s", "s", "s", "t", "t", "w", `"k"`}[r.Intn(7)]
		}
		switch r.Intn(5) {
		case 0:
			return fmt.Sprintf("(if (i + %d) mod 3 == c { %s } else { %s })", r.Intn(3), text(d-1), text(d-1))
		case 1:
			return fmt.Sprintf("(loop j = 0, u = %s { j == c -> u%s; else -> again(j + 1, u ++ %s) })", text(d-1), []string{"", ` ++ ")"`}[r.Intn(2)], text(0))
		case 2:
			return "(" + text(d-1) + " ++ " + text(0) + " ++ " + text(0) + ")"
		}
		return "(" + names[r.Intn(2)] + " ++ " + text(d-1) + ")"
	}
	var bodies []string
	for range 16 {
		bodies = append(bodies, fmt.Sprintf(`{ (s, t) = loop i = 0, s = "", t = w { i == n -> (%s, %s); %selse -> again(i + 1, %s, %s) }; s ++ "|" ++ t }`,
			text(1), text(1), []string{"", "i == 6 -> (s, t); "}[r.Intn(2)], text(2), text(2)))
	}
	src := growProgram(bodies)
	src = strings.ReplaceAll(src, "n ∈ 0..9", "n ∈ 0..4") // a text that doubles stays short
	src = strings.ReplaceAll(src, `7 * one`, `3 * one`)
	if got, want := ownedRun(t, "go", src, ""), ownedRun(t, "windows", src, ""); got != want {
		g, w := strings.Split(got, "\n"), strings.Split(want, "\n")
		for i := range w {
			if i >= len(g) || g[i] != w[i] {
				t.Fatalf("%s\nline %d: in place %q, on windows %q", bodies[i/4], i, g[min(i, len(g)-1)], w[i])
			}
		}
	}
}

// And which of them Go writes in place, as one variable declared once.
func TestWhichTextsAreWrittenInPlace(t *testing.T) {
	planted.Beside(t)
	emitted := func(body, plants string) string {
		t.Helper()
		return emittedFor(t, "export fn g(n ∈ 0..9, c ∈ 0..2, w ∈ String) (String) { "+body+" }\n", "go", plants)
	}
	for _, f := range growForms {
		if out := emitted(f.body, ""); strings.Contains(out, "strings.Builder") != f.inPlace {
			t.Errorf("%s\nin place: want %v, and it is\n%s", f.body, f.inPlace, out)
		} else if strings.Contains(out, "var v") && strings.Contains(out, " *strings.Builder") {
			t.Errorf("%s\na version has a variable of its own:\n%s", f.body, out)
		}
	}
	if !planted.Due(t) {
		return
	}
	if out := emitted(`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ (w ++ "=" ++ w)) }`, ""); strings.Contains(out, " + v") || strings.Count(out, "WriteString") != 3 {
		t.Errorf("a text made only to be added is made:\n%s", out)
	}
	if out := emitted(growForms[0].body, "ir.PlantTextCopied"); strings.Contains(out, "strings.Builder") {
		t.Errorf("PlantTextCopied: written in place:\n%s", out)
	}
}
