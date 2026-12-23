package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A MODULE'S OWN SET CONSTRUCTOR IS NAMED BARE IN ITS OWN GENERIC FUNCTION (ADR 0073, one rule for every name of a set): read for a variant of a module with no name, it was refused, "module go/unik has no `use` for" nothing (golib-net-2026-12-22), so
// Go's unique spelled its path. One that no scope has is still refused.
func TestAModulesOwnConstructorIsBare(t *testing.T) {
	planted.Beside(t)
	const src = "use go\nuse go/unik\nuse io\n\nexport fn main() {\n    a = unik.Make(go.bytestring)(\"ab\")\n    b = unik.Make(go.bytestring)(\"ab\")\n    io.print_int(if go.`==`(a, b) { 2 } else { 0 })\n}\n"
	built := func(named string) (string, error) {
		dir, out := t.TempDir(), t.TempDir()
		decl := "module go/unik {\n    pub set Handle(T) = host \"unique.Handle[${T}]\"\n    pub fn Make(T ⊆ Any) {\n        fn(value ∈ T) (" + named + "(T)) pure { host expr \"unique.Make[${T}](${value})\" import \"unique\" }\n    }\n" +
			"    pub fn Value(T ⊆ Any) {\n        fn(h ∈ Handle(T)) (T) pure { host expr \"${h}.Value()\" }\n    }\n}\n"
		p, art := filepath.Join(out, "p.oro"), filepath.Join(out, "p.exe")
		if err := os.MkdirAll(filepath.Join(dir, "go"), 0o755); err != nil {
			t.Fatal(err)
		}
		for f, s := range map[string]string{filepath.Join(dir, "go", "unik.oro"): decl, p: src} {
			if err := os.WriteFile(f, []byte(s), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if err := run(dir+string(os.PathListSeparator)+"../../targets", p, "go", art, "../../lib", false, false, ""); err != nil {
			return "", err
		}
		b, err := program(art).Output()
		return strings.TrimSpace(string(b)), err
	}
	for _, n := range []string{"Handle", "`go/unik`.Handle"} {
		if got, err := built(n); err != nil || got != "2" {
			t.Errorf("%s: %q, %v; want 2", n, got, err)
		}
	}
	if _, err := built("Handel"); err == nil || !strings.Contains(err.Error(), "is in Handel, which module go/unik neither") {
		t.Errorf("a constructor no scope has: want it refused by its name, got %v", err)
	} else {
		t.Log(err)
	}
	compared := func() error {
		p := filepath.Join(t.TempDir(), "p.oro")
		if err := os.WriteFile(p, []byte("use go\nuse go/unique\nuse io\n\nexport fn main() {\n    a = unique.Make(go.bytestring)(\"ab\")\n    b = unique.Make(go.bytestring)(\"ab\")\n    io.print_int(if a == b { 2 } else { 0 })\n}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		return run("../../targets", p, "go", p+".exe", "../../lib", false, false, "")
	}
	// `==` AT A SET A CONSTRUCTOR MADE is refused as at any host set that states no diagonal, and not in the verifier's words
	if err := compared(); err == nil || !strings.Contains(err.Error(), "main, line 8: `==` at the host's set") {
		t.Errorf("a == b of two handles: want the refusal of a host's set, got %v", err)
	}
	if !planted.Due(t) {
		return
	}
	emit.PlantMadeSetNoHosts = true
	if err := compared(); err == nil || !strings.Contains(err.Error(), "W5") {
		t.Errorf("PlantMadeSetNoHosts: want the verifier's refusal, got %v", err)
	}
	emit.PlantMadeSetNoHosts = false
	emit.PlantFormerByPath = true
	defer func() { emit.PlantFormerByPath = false }()
	if _, err := built("Handle"); err == nil {
		t.Error("PlantFormerByPath: the bare name is found still, so this test cannot see it")
	}
}
