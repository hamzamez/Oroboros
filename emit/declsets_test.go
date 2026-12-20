package emit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
)

// loadMine loads a target `mine`, Go's with the module given, of a folder of its own.
func loadMine(t *testing.T, module string) (*Target, error) {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "mine", "mine.oro"), []byte("glue go\n"+module), 0o644); err != nil {
		t.Fatal(err)
	}
	return LoadTargetLayers("mine", []string{dir, "../targets"})
}

// A TARGET'S DECLARATION NAMES A SET (declaredSets), asked when it is loaded; every declaration of every target does.
func TestATargetsDeclarationNamesASet(t *testing.T) {
	const decl = "module my/host {\n    pub fn twice(n ∈ Nosuch) (0..18) pure { host expr \"(2 * ${n})\" }\n}\n"
	if _, err := loadMine(t, decl); err == nil || !strings.Contains(err.Error(), "twice names") || !strings.Contains(err.Error(), "which is no set") {
		t.Errorf("want the set refused when the target is loaded, got %v", err)
	}
	if _, err := loadMine(t, strings.Replace(decl, "Nosuch", "0..9", 1)); err != nil {
		t.Errorf("a set: %v", err)
	}
	// a fragment with no backend is no model: its sets may be another's
	dir := t.TempDir()
	writeTarget(t, filepath.Join(dir, "part"), "a", decl)
	if _, err := LoadTargetLayers("part", []string{dir}); err != nil {
		t.Errorf("a fragment alone: %v", err)
	}
	PlantDeclaredSetUnasked = true
	defer func() { PlantDeclaredSetUnasked = false }()
	if _, err := loadMine(t, decl); err != nil {
		t.Errorf("unasked, it should load: %v", err)
	}
}

// A TEMPLATE'S HOLE IS A PARAMETER'S (strayHole): another was written into what is emitted as it stood.
func TestATemplatesHoleIsAParameters(t *testing.T) {
	const decl = "module my/host {\n    pub fn twice(n ∈ 0..9) (0..18) pure { host expr \"(2 * ${m})\" }\n}\n"
	if _, err := loadMine(t, decl); err == nil || !strings.Contains(err.Error(), "the template's ${m} is no parameter's place: its header has n") {
		t.Errorf("want the hole refused, got %v", err)
	}
	if _, err := loadMine(t, strings.Replace(decl, "${m}", "$${m} + ${n}", 1)); err != nil {
		t.Errorf("the host's own ${: %v", err)
	}
	core.PlantStrayHoleKept = true
	defer func() { core.PlantStrayHoleKept = false }()
	if _, err := loadMine(t, decl); err != nil {
		t.Errorf("kept, it should load: %v", err)
	}
}
