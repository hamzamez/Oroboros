package build

import (
	"strings"
	"testing"
)

// WHAT IS SAID ANSWERS NOTHING (ADR 0297): `io.print_line`, `io.print` and `io.print_int` stand as statements on every target, and what each answers, (), is no text and no number.
// That the refusal is of the answer, and not of a statement given a name, is shown by a definition that prints and answers its argument: the same program builds.
func TestALineSaidAnswersNothing(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"go", "browser", "java", "windows"} {
		if got, err := runOn(t, "use io\nexport fn main() () { io.print_line(\"x\"); io.print_int(3); io.print_line(\"y\") }\n", target); err != nil || got != "x 3 y" {
			t.Errorf("%s: %q, %v; want x 3 y", target, got, err)
		}
		if got, err := runOn(t, "use io\nfn say(n) { io.print_int(n); n }\nexport fn main() () { io.print_int(say(3) + say(4)) }\n", target); err != nil || got != "3 4 7" {
			t.Errorf("%s: a number said and kept: %q, %v; want 3 4 7", target, got, err)
		}
		// and `ignore` of one is accepted, as before
		if got, err := runOn(t, "use io\nexport fn main() () { ignore(io.print_int(3)) }\n", target); err != nil || got != "3" {
			t.Errorf("%s: ignore of a print: %q, %v; want 3", target, got, err)
		}
	}
	said := func(call, use, want string) {
		for _, target := range []string{"go", "browser", "java", "windows"} {
			if strings.HasPrefix(call, "io.print(") && target == "browser" { // a page has no output without a line's end (lib/io/js.oro)
				continue
			}
			_, err := runOn(t, "use io\nexport fn main() { s = "+call+"; "+use+" }\n", target)
			if err == nil || !strings.Contains(err.Error(), "main, line 2: "+want) {
				t.Errorf("%s: the answer of %s: %v; want it refused, %s", target, call, err, want)
			}
		}
	}
	said(`io.print_line("x")`, `s ++ "y"`, "in argument 1 of `++`: () is a tuple, but String is required here")
	said(`io.print("x")`, `s ++ "y"`, "in argument 1 of `++`: () is a tuple, but String is required here")
	said(`io.print_int(3)`, `s + 1`, "in argument 1 of `+`: () is a tuple, but Int is required here")
	for _, target := range []string{"go", "java", "windows"} {
		// an arm that says something stands beside one that says nothing: refused while a print answered its argument
		if got, err := runOn(t, "use io\nuse os\nexport fn main() () { if len(os.Args()) < 100 { io.print_line(\"few\"); io.print_int(1) } else { () }; if len(os.Args()) < 100 { io.print_line(\"few\") } else { io.print_int(2) } }\n", target); err != nil || got != "few 1 few" {
			t.Errorf("%s: a print in one arm: %q, %v; want few 1 few", target, got, err)
		}
		if got, err := runOn(t, "use io\nuse os\nexport fn main() () { if len(os.Args()) < 100 { io.print(\"x\") } else { () }; io.print(\"y\") }\n", target); err != nil || got != "xy" {
			t.Errorf("%s: two texts without a line's end: %q, %v; want xy", target, got, err)
		}
	}
}
