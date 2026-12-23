package js_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/eval"
)

// units compiles a source by the compiler that ships, as `gen` does, and answers every export's printed text by its name.
// (Until step 4b the test lowered the reducer's residual itself, reducerdel-2026-12-06.)
// lastOn is the target units last compiled on.
var lastOn *emit.Target

func units(t *testing.T, target, src string) map[string]string {
	t.Helper()
	src = filepath.Join("..", "..", src)
	layers, err := emit.SearchPath(src, filepath.Join("..", "..", "targets"))
	if err != nil {
		t.Fatal(err)
	}
	dirs := []string{filepath.Dir(src), filepath.Join("..", "..", "lib")}
	tg, err := emit.LoadTargetLayers(target, layers, dirs)
	if err != nil {
		t.Fatal(err)
	}
	lastOn = tg
	text, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	forms, err := core.ReadModule(string(text), src, core.ModulePath(src, nil))
	if err != nil {
		t.Fatal(err)
	}
	r, err := core.LoadResolved(forms, core.SearchPath(dirs), tg)
	if err != nil {
		t.Fatal(err)
	}
	us, err := eval.Compile(tg, r, "t", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	funcs := map[string]string{}
	for _, u := range us {
		funcs[u.Name] = u.Code
	}
	return funcs
}

// print is every export printed into one module, as `gen` writes a `.mjs` file.
func print(t *testing.T, src string) string {
	t.Helper()
	fs := units(t, "js", src)
	return lastOn.Printed().JSFile(fs)
}

func has(t *testing.T, code, want, why string) {
	t.Helper()
	if !strings.Contains(code, want) {
		t.Errorf("missing %q (%s) in\n%s", want, why, code)
	}
}

// TestTheMeasuredShapes: the JavaScript decisions of spec §9.4.
func TestTheMeasuredShapes(t *testing.T) {
	dot := print(t, "examples/native/dot.oro")
	has(t, dot, "return v", "a tail loop returns from its exit (1.31× on V8)")
	has(t, dot, "for (;; ", "PostVars: the index steps in the post clause")
	if strings.Contains(dot, "break;") {
		t.Errorf("a tail loop breaks instead of returning:\n%s", dot)
	}
	shapes := print(t, "ir/testdata/js-shapes.oro")
	// A build is packed, not sparse: an Array filled with zeros, or a typed
	// array, dense by construction (ADR 0083: an integer table's element set
	// chooses one).
	if !strings.Contains(shapes, ".fill(0)") && !regexp.MustCompile(`new (Ui|I)nt(8|16|32)Array\(`).MatchString(shapes) {
		t.Errorf("a build is neither filled nor a typed array, so it may be sparse:\n%s", shapes)
	}
}

// TestDivisionIsTheTargetsIntegerDivision: ℤ's division prints as `idiv`'s
// truncating form, and JavaScript's own `/`, division in the reals, stays `/`.
func TestDivisionIsTheTargetsIntegerDivision(t *testing.T) {
	code := print(t, "ir/testdata/js-shapes.oro")
	i := strings.Index(code, "function tIntDiv")
	j := strings.Index(code, "function tRealDiv")
	if i < 0 || j < 0 {
		t.Fatalf("functions not found in\n%s", code)
	}
	intDiv, realDiv := code[i:], code[j:]
	if k := strings.Index(intDiv[1:], "export function"); k >= 0 {
		intDiv = intDiv[:k+1]
	}
	has(t, intDiv, "Math.trunc", "ℤ's division is idiv")
	if strings.Contains(realDiv, "Math.trunc") {
		t.Errorf("JavaScript's `/` printed as ℤ's division:\n%s", realDiv)
	}
}

// TestTheSwapIsAParallelMove: a loop that swaps two parameters needs one
// temporary, and computes what the simultaneous assignment computes. Run under
// node when it is on the path.
func TestTheSwapIsAParallelMove(t *testing.T) {
	code := print(t, "ir/testdata/js-shapes.oro")
	has(t, code, "const u", "the swap's cycle is broken by a temporary")
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not on the path")
	}
	dir := t.TempDir()
	mod := filepath.Join(dir, "m.mjs")
	if err := os.WriteFile(mod, []byte(code+"\nconsole.log([0,1,2,3].map(tSwapSum).join(' '), tIntDiv(7, 2), tRealDiv(7, 2), tZeroFill(0));\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// a time limit, so a stalled program costs this test (timeouts-2026-11-19)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, node, mod).CombinedOutput()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, out)
	}
	// a, b start 1, 2 and swap n times; the result is a + 10b.
	if got, want := strings.TrimSpace(string(out)), "21 12 21 12 3 3.5 7"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
