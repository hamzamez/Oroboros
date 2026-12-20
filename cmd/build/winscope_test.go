package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
)

// A SEARCH IS THE TARGET'S SCOPE, AND ITS RAW CALLS THE TARGET'S OWN (plan item 3, win32-audit-2026-12-01 §A and §C):
// `fileapi.search(pattern, z, step)` folds over the files a pattern matches, opening, walking and closing the search
// itself, so a program counts them; and the calls that carry a protocol a program could break (a search used after it is
// closed, a block freed twice, a text read past its end) are refused by name. THE PLANTED FAULT leaves a module's own host
// operation unbound inside it, and the target's `search` no longer compiles.
func TestATargetsDefinitionNamesItsSiblingBare(t *testing.T) {
	dir := t.TempDir()
	for _, f := range []string{"a1.txt", "a2.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	count := func(pattern string) string {
		return "use win/print\nuse windows/fileapi\n\nexport fn main() {\n" +
			"    n = fileapi.search(\"" + filepath.ToSlash(filepath.Join(dir, pattern)) + "\", 0, fn(acc, d) { acc + 1 })\n" +
			"    print.print_int(n)\n    0\n}\n"
	}
	for pattern, want := range map[string]string{"a*.txt": "2", "*.txt": "3", "*.zz": "0"} {
		got, err := runOn(t, count(pattern), "windows")
		if err != nil || got != want {
			t.Errorf("search %s: got %q, %v; want %s", pattern, got, err, want)
		}
	}
	core.PlantOwnHostUnbound = true
	_, err := runOn(t, count("*.txt"), "windows")
	core.PlantOwnHostUnbound = false
	if err == nil || !strings.Contains(err.Error(), "not bound") {
		t.Errorf("with a module's own host operation unbound inside it: want search refused, got %v", err)
	}
	for name, call := range map[string]string{
		"FindFirstFileA": "use windows/fileapi\nexport fn main() { (d, h) = fileapi.FindFirstFileA(\"*\"); ignore(d); ignore(h); 0 }\n",
		"GlobalAlloc":    "use windows/winbase\nexport fn main() { ignore(winbase.GlobalAlloc(0, 64)); 0 }\n",
		"GlobalFree":     "use windows/winbase\nexport fn main() { ignore(winbase.GlobalFree('none)); 0 }\n",
	} {
		_, err := runOn(t, call, "windows")
		if err == nil || !strings.Contains(err.Error(), "does not make it `pub`") || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: want it refused as the target's own, got %v", name, err)
		}
	}
}
