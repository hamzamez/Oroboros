package main

import (
	"strings"
	"testing"

	"oroboros/core"
	"oroboros/eval"
)

// A VARIANT'S TAG IS NO OTHER'S (ADR 0196, core/tagset.go): a tag is an element
// of its variant's own set, and the integer that represents it is its place in
// it. Read by its place alone, a program's 'x(5) given where Option(Int) is
// declared was the none or the some of that place: seven compiled programs
// printed wrong answers, on every target. Each flow of a tag is tried, and each
// has its control, the same program with its own constructors. THE FAULTS: the
// sets forgotten, and the wrong answer is seen; the residual's tests undecided,
// and a tag known at run time alone is read; a declared result undecided, and a
// false header compiles.
func TestAVariantsTagIsNoOthers(t *testing.T) {
	const v = "use io\nset V = 'y ∪ 'x(Int)\n"
	const clash = "two variants are two sets"
	loop := func(body string) string {
		return "export fn main() {\n    loop i = 0 {\n        i < 3 -> {\n            " + body +
			"\n            again(i + 1)\n        }\n        else -> ()\n    }\n}\n"
	}
	const pickV = "fn pick(k ∈ Int) (V) { if k == 0 { 'y } else { 'x(k) } }\n"
	const read = "{ 'some(n) -> n; 'none -> 7 }"
	const own = "{ 'x(n) -> n; 'y -> 7 }"
	cases := []struct{ name, src, want string }{
		{"a definition's parameter",
			v + "fn f(o ∈ Option(Int)) (Int) { case o " + read + " }\nexport fn main() { io.print_int(f('x(5))); io.print_int(f('y)) }\n", ""},
		{"a definition's result", v + pickV + loop("io.print_int(case pick(i) "+read+")"), ""},
		{"a conditional", v + loop("w = if i == 1 { 'y } else { 'x(i) }\n            io.print_int(case w "+read+")"), ""},
		{"one arm of each", v + loop("w = if i == 1 { 'y } else { 'some(i) }\n            io.print_int(case w "+read+")"), ""},
		{"a literal table's element", v + "export fn main() {\n    t = array { 'x(4), 'y, 'x(6) }\n" +
			"    loop i = 0 { i < 3 -> { io.print_int(case t[i] " + read + "); again(i + 1) }; else -> () }\n}\n", ""},
		{"a map's read", v + "export fn main() {\n    m = map { 1 : 5 }\n" +
			"    loop i = 0 { i < 3 -> { io.print_int(case m[i] " + own + "); again(i + 1) }; else -> () }\n}\n", ""},
		{"a map parameter's read", v + "fn get(m ∈ Map(Int, Int), i ∈ Int) (Int) { case m[i] " + own + " }\nexport fn main() { io.print_int(1) }\n", ""},
		{"an equality", v + "fn eq(a, b) { a == b }\n" + loop("io.print_int(if eq(if i == 1 { 'y } else { 'x(i) }, 'some(2)) { 1 } else { 0 })"), ""},
		{"three constructors read as two", "use io\nset V = 'a ∪ 'b ∪ 'x(Int)\nfn pick(k ∈ Int) (V) { if k == 0 { 'a } else if k == 1 { 'b } else { 'x(k) } }\n" +
			loop("io.print_int(case pick(i) "+read+")"), ""},
		{"a result's variant", "use io\nuse result\n" + loop("r = if i == 1 { 'none } else { 'some(i) }\n            io.print_int(case r { result.'ok(n) -> n; result.'err(n) -> 7 })"), ""},
	}
	for _, c := range cases {
		for _, target := range []string{"go", "js", "java"} {
			if _, err := buildAndRunNoExec(t, c.src, target); err == nil || !strings.Contains(err.Error(), clash) {
				t.Errorf("%s: %s: want the two variants refused, got %v", target, c.name, err)
			}
		}
		win := strings.NewReplacer("use io", "use win/print", "io.", "print.").Replace(c.src)
		for _, target := range []string{"windows", "windows32"} {
			if _, err := buildAndRunNoExec(t, win, target); err == nil || !strings.Contains(err.Error(), clash) {
				t.Errorf("%s: %s: want the two variants refused, got %v", target, c.name, err)
			}
		}
	}
	// and a declaration's optional argument on Windows, refused as a definition's
	const hdc = "use win/print\nuse windows/wingdi\nuse windows/windef\nset V = 'y ∪ 'x(windef.HDC)\n" +
		"export fn main() { print.print_int(if wingdi.GetDeviceCaps('y, 8) > 0 { 1 } else { 0 }) }\n"
	if _, err := buildAndRunNoExec(t, hdc, "windows"); err == nil || !strings.Contains(err.Error(), clash) {
		t.Errorf("an optional argument: want the two variants refused, got %v", err)
	}
	// THE CONTROLS, each its own constructors
	for _, c := range []struct{ name, src, want string }{
		{"a definition's result", v + pickV + loop("io.print_int(case pick(i) "+own+")"), "7 1 2"},
		{"a conditional", v + loop("w = if i == 1 { 'y } else { 'x(i) }\n            io.print_int(case w "+own+")"), "0 7 2"},
		{"a literal table's element", v + "export fn main() {\n    t = array { 'x(4), 'y, 'x(6) }\n" +
			"    loop i = 0 { i < 3 -> { io.print_int(case t[i] " + own + "); again(i + 1) }; else -> () }\n}\n", "4 7 6"},
		{"an equality", v + "fn eq(a, b) { a == b }\n" + loop("io.print_int(if eq(if i == 1 { 'y } else { 'x(i) }, 'x(2)) { 1 } else { 0 })"), "0 0 1"},
		{"two variants beside each other", v + loop("o = if i == 1 { 'none } else { 'some(i) }\n            w = if i == 2 { 'y } else { 'x(i) }\n"+
			"            io.print_int(case o "+read+" + case w "+own+")"), "0 8 9"},
		{"one rebuilt as the other", v + pickV + loop("o = case pick(i) { 'x(n) -> 'some(n); 'y -> 'none }\n            io.print_int(case o "+read+")"), "7 1 2"},
		{"a map's read", "use io\nexport fn main() {\n    m = map { 1 : 5 }\n" +
			"    loop i = 0 { i < 3 -> { io.print_int(case m[i] " + read + "); again(i + 1) }; else -> () }\n}\n", "7 5 7"},
	} {
		if out, err := runOn(t, c.src, "go"); err != nil || out != c.want {
			t.Errorf("control, %s: %q, %v; want %s", c.name, out, err, c.want)
		}
	}
	// A HEADER THAT DECLARES ANOTHER VARIANT is false whoever reads the value
	falseHeader := v + strings.Replace(pickV, "(V)", "(Option(Int))", 1) + loop("io.print_int(case pick(i) "+own+")")
	if _, err := buildAndRunNoExec(t, falseHeader, "go"); err == nil || !strings.Contains(err.Error(), "its header declares Option") {
		t.Errorf("a header declaring another variant: want it refused, got %v", err)
	}
	func() { // the evaluator's faults, each with its witness
		defer newPath()()
		called := v + "fn get(m ∈ Map(Int, Int), i ∈ Int) (Int) { case m[i] " + own + " }\n" +
			"export fn main() { var m := map(4); m[1] := 3; io.print_int(get(m, 1)) }\n"
		if _, err := buildAndRunNoExec(t, called, "go"); err == nil || !strings.Contains(err.Error(), clash) {
			t.Errorf("a called map parameter's read: want the two variants refused, got %v", err)
		}
		for _, f := range []struct {
			name string
			on   *bool
			src  string
			want string
		}{
			{"a map read's tag of no set", &eval.PlantMapReadTagless, called, "7"},
			{"a clash a refusal of a value", &eval.PlantTagClashUnsorted, cases[6].src, "1"},
			{"a result's tag unclaimed", &eval.PlantResultTagUnclaimed, falseHeader, "7 1 2"},
			{"a sort refusal left to the calls", &eval.PlantUnknownsSortLeft, falseHeader, "7 1 2"},
		} {
			*f.on = true
			out, err := runOn(t, f.src, "go")
			*f.on = false
			if err != nil || out != f.want {
				t.Errorf("%s: printed %q, %v; want %s, the fault seen", f.name, out, err, f.want)
			}
		}
	}()

	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantTagSetsForgotten = true
	if out, err := runOn(t, cases[1].src, "go"); err != nil || out != "0 7 7" {
		t.Errorf("with the sets forgotten pick's value should be read by its place, the fault seen: %q, %v", out, err)
	}
	if out, err := runOn(t, falseHeader, "go"); err != nil || out != "7 1 2" {
		t.Errorf("with the sets forgotten a false header should compile, the fault seen: %q, %v", out, err)
	}
	core.PlantTagSetsForgotten = false
	defer oldPath()() // the old compiler's faults: their rules and these witnesses go at step 5(e1)
	core.PlantResidualTagsUnread = true
	if out, err := runOn(t, cases[4].src, "go"); err != nil || out == "4 7 6" {
		t.Errorf("with the residual's tests undecided the table's element should be read wrongly, the fault seen: %q, %v", out, err)
	}
	core.PlantResidualTagsUnread = false
	core.PlantResultTagsUnclaimed = true
	if out, err := runOn(t, falseHeader, "go"); err != nil || out != "7 1 2" {
		t.Errorf("with a result's variant undecided a false header should compile, the fault seen: %q, %v", out, err)
	}
	core.PlantResultTagsUnclaimed = false
}
