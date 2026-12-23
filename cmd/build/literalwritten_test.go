package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A LITERAL A CALL WRITES IS ITS OWN (the book's finding 341, literalwritten-2026-12-21, wrong-answers.md): a table made where it
// stands is the call's own (unwritten-2026-11-29), but a literal of constants was static data, the one copy every equal literal reads,
// so a host that wrote it wrote the next literal's too: `utf8_encode("....")[i]` printed 97 for 46 on Go. Each form: the text's bytes,
// a graph, a rule, and the literal in a loop, where tables of constants are made in front of it.
func TestALiteralACallWritesIsItsOwn(t *testing.T) {
	planted.Beside(t)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "silent"), 0o755); err != nil {
		t.Fatal(err)
	}
	const host = "provides go silent {\n    use go\n    pub fn fill(b ∈ Array(0..255), s ∈ go.bytestring) (0..2^63-1) { host expr \"copy(${b}, ${s})\" }\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "silent", "go.oro"), []byte(host), 0o644); err != nil {
		t.Fatal(err)
	}
	prog := func(given, read string) string {
		return "use silent\nuse os\nuse io\n\nexport fn main() {\n    i = len(os.Args()) - 1\n    if 0 <= i && i <= 3 {\n" +
			"        ignore(silent.fill(" + given + ", \"abcd\"))\n        t = " + read + "\n        io.print_int(t[i])\n        ()\n    } else { () }\n}\n"
	}
	runIt := func(name, src string) string {
		t.Helper()
		path := filepath.Join(dir, name+".oro")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		exe := filepath.Join(dir, name+".exe")
		if err := run("../../targets", path, "go", exe, "../../lib", false, false, ""); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		out, err := exec.Command(exe).Output()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		return strings.TrimSpace(string(out))
	}
	cases := map[string]string{
		"text":  prog(`utf8_encode("....")`, `utf8_encode("....")`),
		"graph": prog("array { 46, 46, 46, 46 }", "array { 46, 46, 46, 46 }"),
		"mixed": prog(`utf8_encode("....")`, "array { 46, 46, 46, 46 }"),
		"rule":  prog("array { 46 : _ ∈ 0..3 }", "array { 46 : _ ∈ 0..3 }"),
	}
	for name, src := range cases {
		if got := runIt(name, src); got != "46" {
			t.Errorf("%s: %s, want 46: the call wrote another literal's table", name, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantWrittenLiteralShared = true
	defer func() { eval.PlantWrittenLiteralShared = false }()
	if got := runIt("planted", cases["text"]); got != "97" {
		t.Errorf("with the literal's static data given to the call, %s: the test cannot see the wrong answer", got)
	}
}
