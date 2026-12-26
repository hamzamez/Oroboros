package build

import (
	"strings"
	"testing"
)

// A LINE SAID ANSWERS NOTHING (ADR 0297): `io.print_line` stands as a statement on every target, and what it answers, (), is no text.
// That the refusal is of its answer, and not of a statement given a name, is shown by `io.print`, which answers its text: the same program builds.
func TestALineSaidAnswersNothing(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"go", "browser", "java", "windows"} {
		if got, err := runOn(t, "use io\nexport fn main() () { io.print_line(\"x\"); io.print_line(\"y\") }\n", target); err != nil || got != "x y" {
			t.Errorf("%s: %q, %v; want x y", target, got, err)
		}
		_, err := runOn(t, "use io\nexport fn main() { s = io.print_line(\"x\"); s ++ \"y\" }\n", target)
		if err == nil || !strings.Contains(err.Error(), "main, line 2: in argument 1 of `++`: () is a tuple, but String is required here") {
			t.Errorf("%s: the text of a line said: %v; want it refused, () for a String", target, err)
		}
	}
	for _, target := range []string{"go", "java", "windows"} {
		if got, err := runOn(t, "use io\nexport fn main() () { s = io.print(\"x\"); ignore(io.print(s ++ \"y\")) }\n", target); err != nil || got != "xxy" {
			t.Errorf("%s: the text of a print: %q, %v; want xxy", target, got, err)
		}
		// an arm that says a line stands beside one that says nothing: refused while a line answered its text
		if got, err := runOn(t, "use io\nuse os\nexport fn main() () { if len(os.Args()) < 100 { io.print_line(\"few\") } else { () } }\n", target); err != nil || got != "few" {
			t.Errorf("%s: a line in one arm: %q, %v; want few", target, got, err)
		}
	}
}
