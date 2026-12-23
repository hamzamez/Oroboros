package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A HOST'S WALK OVER A BUFFER GIVES IT BACK (hostwalk-2026-12-23). `maps.Keys(m, …)` answers () and says m' == m: m is there after it, to be read and
// written. The verifier took the first argument of every host statement for its value, so m was used up and each use of it after was refused. A
// statement that does not say so may have written it (ADR 0261, what is unsaid is the top), and the reads after it are of what it holds then.
func TestAHostsWalkGivesItsBufferBack(t *testing.T) {
	planted.Beside(t)
	const decl = "module go/walk {\n    pub fn Unsaid(s ∈ Array(Word)) () { host stmt \"slices.Reverse(${s})\" import \"slices\" }\n" +
		"    pub fn Given(s ∈ Array(Word)) () ensure s' ↦ _ { host stmt \"slices.Reverse(${s})\" import \"slices\" }\n" +
		"    pub fn Wipe(m ∈ Map(String, Word)) () { host stmt \"clear(${m})\" }\n" +
		"    pub fn Wiped(m ∈ Map(String, Word)) (Int) { host expr \"func() int { clear(${m}); return 1 }()\" }\n}\n"
	built := func(body string) (string, error) {
		dir, out := t.TempDir(), t.TempDir()
		p, art := filepath.Join(out, "p.oro"), filepath.Join(out, "p.exe")
		if err := os.MkdirAll(filepath.Join(dir, "go"), 0o755); err != nil {
			t.Fatal(err)
		}
		src := "use go/maps\nuse go/slices\nuse go/walk\nuse io\n\nexport fn main() {\n" + body + "}\n"
		for f, s := range map[string]string{filepath.Join(dir, "go", "walk.oro"): decl, p: src} {
			if err := os.WriteFile(f, []byte(s), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := run(dir+string(os.PathListSeparator)+"../../targets", p, "go", art, "../../lib", false, false, ""); err != nil {
			return "", err
		}
		b, err := program(art).Output()
		return strings.Join(strings.Fields(string(b)), " "), err
	}
	const table = "    var b := array { k : k ∈ 0..3 }\n    b[1] := 5\n"
	const walked = "    var m := map(4)\n    m[\"a\"] := 2\n    maps.Keys(m, fn(k) { io.print(k); true })\n    m[\"b\"] := 3\n    io.print_int(len(m))\n"
	for _, c := range []struct{ what, body, want string }{
		{"a map walked, then written", walked, "a2"},
		{"a table walked, then written", table + "    slices.Values(b, fn(v) { io.print_int(v); true })\n    b[2] := 7\n    io.print_int(b[2])\n", "0 5 2 3 7"},
	} {
		if got, err := built(c.body); err != nil || got != c.want {
			t.Errorf("%s: %q, %v; want %q", c.what, got, err, c.want)
		}
	}
	// one that says nothing may keep it, and it is no more the program's; one that gives it back may have written it (ADR 0261), b[0] was 0 and is 3
	if _, err := built(table + "    walk.Unsaid(b)\n    io.print_int(b[0])\n"); err == nil || !strings.Contains(err.Error(), "does not give it back") {
		t.Errorf("a table handed to a statement that says nothing, read after: %v", err)
	}
	if _, err := built(table + "    walk.Given(b)\n    io.print_int(b[0])\n"); err == nil || !strings.Contains(err.Error(), "does not say it is as it was") {
		t.Errorf("a table a statement may have written, read after: %v", err)
	}
	// a map as a table: emptied by a call that says nothing of it
	for _, call := range []string{"walk.Wipe(m)", "io.print_int(walk.Wiped(m))"} {
		if got, err := built("    var m := map(4)\n    m[\"a\"] := 2\n    " + call + "\n    assert len(m) == 1\n    io.print_int(len(m))\n"); err == nil || !strings.Contains(err.Error(), "handed on") {
			t.Errorf("%s: a map handed to a call that says nothing, read after: %q, %v", call, got, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantMapNotHandedOn = true
	if _, err := built("    var m := map(4)\n    m[\"a\"] := 2\n    walk.Wipe(m)\n    io.print_int(len(m))\n"); err != nil {
		t.Errorf("PlantMapNotHandedOn: want the map read after it was handed on, got %v", err)
	}
	emit.PlantMapNotHandedOn = false
	ir.PlantUnitCallConsumes = true
	defer func() { ir.PlantUnitCallConsumes = false }()
	if _, err := built(walked); err == nil || !strings.Contains(err.Error(), "as it was before a later store") {
		t.Errorf("PlantUnitCallConsumes: want the walk to use the map up, got %v", err)
	}
}
