package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A PAGE HAS NO FILES (ADR 0193, 0223; the book's 169). `browser` glues `js`, so what `js`
// holds the browser has: the language, and the console. Files, the process and standard
// output without a line break were `node`'s, archived (ADR 0223), and a program that uses one
// is refused for the browser, where it would stop at its first line.
func TestAPageHasNoFiles(t *testing.T) {
	t.Parallel()
	build := func(src, target string) (string, error) {
		dir := t.TempDir()
		p, out := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.mjs")
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", p, target, out, "../../lib", false, false, ""); err != nil {
			return "", err
		}
		b, err := program("node", out).Output()
		return strings.Join(strings.Fields(string(b)), " "), err
	}
	const line = "use io\nexport fn main() { io.print_line(\"a\") }\n"
	const part = "use io\nexport fn main() { io.print(\"a\"); io.print_line(\"b\") }\n"
	const file = "use io\nuse os\nexport fn main() { io.print_int(len(os.Args())) }\n"
	if got, err := build(line, "browser"); err != nil || got != "a" {
		t.Errorf("a line on the browser: %q, %v; want a", got, err)
	}
	// what a page has not, standard output without a line break and files, is refused on JavaScript: node, which had
	// them, is archived (ADR 0223)
	for what, c := range map[string][2]string{"standard output": {part, "ab"}, "files": {file, "1"}} {
		for _, target := range []string{"browser", "js"} {
			if _, err := build(c[0], target); err == nil || !strings.Contains(err.Error(), "is not bound") {
				t.Errorf("%s on %s: want it refused as not bound, got %v", what, target, err)
			}
		}
	}
}
