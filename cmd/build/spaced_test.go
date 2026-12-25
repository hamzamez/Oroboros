package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A FOLDER'S NAME MAY HAVE A SPACE, as `C:\Users\John Smith` has: a target's command is split into its arguments and then filled (reviewed-2026-12-25).
func TestAFoldersNameMayHaveASpace(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "John Smith")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte("use io\nexport fn main() { io.print_line(\"hello\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"go", "browser", "windows"} {
		art, mk := artifact(dir, target)
		cmd, err := built(mk, func() error { return run("../../targets", path, target, art, "../../lib", false, false, "") })
		if err != nil {
			t.Errorf("%s: %v", target, err)
			continue
		}
		if out, err := cmd.Output(); err != nil || strings.TrimSpace(string(out)) != "hello" {
			t.Errorf("%s: %q, %v", target, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantBuildFilledFirst = true
	defer func() { PlantBuildFilledFirst = false }()
	// another program: one built before is read back, and runs no command
	if err := os.WriteFile(path, []byte("use io\nexport fn main() { io.print_line(\"hello again\") }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	art, _ := artifact(dir, "go")
	if err := run("../../targets", path, "go", art+"2", "../../lib", false, false, ""); err == nil {
		t.Error("with the command filled first, a path with a space builds")
	}
}
