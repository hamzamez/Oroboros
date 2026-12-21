package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/java"
)

// A FOLDED VALUE'S EFFECT IS KEPT: the JVM printer writes a closed value as its literal where it is read and skips its statement,
// and a value an alias makes another's was folded through the alias. System.out.println answers its argument, so its value is
// aliased to it, and printing a constant past the signed word, whose value the program read again, printed nothing: the call was
// taken for a closed value. Found running a static loop by staging (staticloop-research), on the shipping compiler first. THE
// PLANTED FAULT skips it again.
func TestAFoldedValuesEffectIsKept(t *testing.T) {
	const src = "use java/System as sys\n\nexport fn main() {\n    sys.out_println(461012207434663396)\n    sys.out_println(15165116331320844334)\n}\n"
	const want = "461012207434663396 15165116331320844334"
	out, err := runJava(t, src)
	if got := strings.Join(strings.Fields(out), " "); err != nil || got != want {
		t.Errorf("on the JVM: %q, %v; want %q", got, err, want)
	}
	// the constant as its pieces, closed statements: as a literal (ADR 0252) it is no statement, and nothing is folded there
	java.PlantFoldedEffectDropped = true
	ir.PlantConstantPieces = true
	defer func() { java.PlantFoldedEffectDropped = false }()
	defer func() { ir.PlantConstantPieces = false }()
	out, err = runJava(t, src)
	if got := strings.Join(strings.Fields(out), " "); err != nil || got == want {
		t.Errorf("under the planted fault the second print should be gone: %q, %v", got, err)
	}
}

// runJava builds src for the JVM and runs its Main.
func runJava(t *testing.T, src string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "p.oro")
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	art := filepath.Join(dir, "classes")
	if err := run("../../targets", path, "java", art, "../../lib", false, false, ""); err != nil {
		return "", err
	}
	b, err := program("java", "-cp", art, "Main").Output()
	return string(b), err
}
