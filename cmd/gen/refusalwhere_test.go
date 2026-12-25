package gen

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

func refusedAs(t *testing.T, files map[string]string) string {
	t.Helper()
	_, err := surfaceGen(t, "go", files)
	if err == nil {
		t.Fatal("want it refused")
	}
	return err.Error()
}

// A REFUSAL NAMES THE FUNCTION ITS LINE IS IN (the book's finding 354). Staging inlines, so what `area` does wrong is met in main, and was refused as main's at the line of area's `case`; it
// is area's, at the arm. Two planted: the entry named again, and the arm's line lost.
func TestARefusalNamesTheFunctionItsLineIsIn(t *testing.T) {
	planted.Beside(t)
	const src = "use io\nset Shape = 'circle(Int) ∪ 'rect(Int, Int)\nfn area(s ∈ Shape) (Int) {\n    case s {\n        'circle(r) ->\n            3 * r * r\n" +
		"        'rect(w, h, d) ->\n            w * h\n    }\n}\nexport fn main() {\n    io.print_int(area('rect(3, 4)))\n}\n"
	ask := func() string { return refusedAs(t, map[string]string{"p.oro": src}) }
	const want = "area, line 7: a pattern of 3 name(s) takes apart a value of 2 components"
	if msg := ask(); !strings.Contains(msg, want) || strings.Contains(msg, "main, ") {
		t.Fatalf("want %q, got %s", want, msg)
	}
	// and what the IR decides names it once, where it was "main: tax, line 2"
	rounded := func() string {
		return refusedAs(t, map[string]string{"p.oro": "fn tax(n ∈ 0..10^9) (Int) {\n    y = round(D(2, 0..10^3), n * 0.0825, 'half_away)\n    case { y == 1 -> 1; else -> 2 }\n}\n" +
			"export fn main(n ∈ 0..10^9) (Int) { tax(n) }\n"})
	}
	if msg := rounded(); !strings.Contains(msg, "tax, line 2: round(") || strings.Contains(msg, "main") {
		t.Errorf("want it said of tax alone, got %s", msg)
	}
	// and of one whose name the target has for its own, which is renamed off it and is the program's still (chapter 2's `share`, 2026-12-25)
	own := func() string {
		return refusedAs(t, map[string]string{"p.oro": "fn first(a, b) { a }\nexport fn release(total ∈ 0..100, people ∈ 0..10) (Int) {\n    first(total, total / people)\n}\n"})
	}
	const release = "release, line 3: `/` requires people != 0"
	if msg := own(); !strings.Contains(msg, release) {
		t.Errorf("want %q, got %s", release, msg)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantOwnNameUnsaid = true
	msg := own()
	core.PlantOwnNameUnsaid = false
	if strings.Contains(msg, release) {
		t.Errorf("planted: release is named still, so this test cannot see it: %s", msg)
	}
	ir.PlantLineNamedTwice = true
	msg = rounded()
	ir.PlantLineNamedTwice = false
	if !strings.Contains(msg, "main") {
		t.Errorf("planted: main is not named, so this test cannot see it: %s", msg)
	}
	for name, plant := range map[string]*bool{"core.PlantRefusalEntryNamed": &core.PlantRefusalEntryNamed, "core.PlantArmLineLost": &core.PlantArmLineLost} {
		*plant = true
		msg := ask()
		*plant = false
		if strings.Contains(msg, want) {
			t.Errorf("%s: the refusal is the same, so this test cannot see it: %s", name, msg)
		}
	}
}

// ANOTHER MODULE'S SET THAT IS NOT `pub` IS SAID PRIVATE (ADR 0078; the book's finding 355): it was "no set", and a variant was taken. One the module has not is no set still, and one
// it marks is taken. A module with no `pub` set at all is read too.
func TestAPrivateSetIsSaidPrivate(t *testing.T) {
	planted.Beside(t)
	of := func(set, module string) map[string]string {
		return map[string]string{"p.oro": "use io\nuse shapes\nfn f(n ∈ " + set + ") (Int) { 2 }\nexport fn main() { io.print_int(shapes.one()) }\n", "shapes.oro": module + "\npub fn one() (Int) { 1 }\n"}
	}
	const module = "set Side = 0..1000\nset Colour = 'red ∪ 'green\nset Pair(X) = (X, X)"
	for _, set := range []string{"Side", "Colour", "Pair(Int)"} {
		name, _, _ := strings.Cut(set, "(")
		if msg := refusedAs(t, of("shapes."+set, module)); !strings.Contains(msg, "line 3: module shapes defines the set "+name+" and does not make it `pub`") {
			t.Errorf("%s: want it said private, got %s", set, msg)
		}
	}
	// a set that is the file's first word, and its one set (the book's finding 359)
	first := map[string]string{"p.oro": "use shapes\nexport fn f(n ∈ shapes.Side) (Int) { shapes.one() + n }\n", "shapes.oro": "set Side = 0..1000\n\npub fn one() (Int) { 1 }\n"}
	const said = "module shapes defines the set Side and does not make it `pub`"
	if msg := refusedAs(t, first); !strings.Contains(msg, said) {
		t.Errorf("a file's first word: want it said private, got %s", msg)
	}
	if msg := refusedAs(t, of("shapes.Nope", module)); !strings.Contains(msg, "names shapes.Nope, which is no set") {
		t.Errorf("a set the module has not: want no set, got %s", msg)
	}
	if _, err := surfaceGen(t, "go", of("shapes.Side", "pub "+module)); err != nil {
		t.Errorf("a set it marks: %v", err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantFirstSetUnread = true
	msg := refusedAs(t, first)
	core.PlantFirstSetUnread = false
	if strings.Contains(msg, said) {
		t.Errorf("planted: a file's first set is read still: %s", msg)
	}
	core.PlantPrivateSetUnsaid = true
	defer func() { core.PlantPrivateSetUnsaid = false }()
	if msg := refusedAs(t, of("shapes.Side", module)); strings.Contains(msg, "does not make it `pub`") {
		t.Errorf("planted: still said private, so this test cannot see it: %s", msg)
	}
}
