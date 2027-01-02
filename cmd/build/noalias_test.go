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

// A LENT BUFFER IS NOALIAS, AND ITS PREMISE IS REFUSED TWICE (φ's fourth kind;
// ir/llvm.tableAttr). A kept definition's lent buffer is printed `noalias`:
// during the call its region is reached only through that parameter. The
// premise is that no call hands one buffer to two parameters, and two
// independent checks refuse such a call:
//   - P2 (eval.apart): a place is lent to one call once;
//   - P3 (eval.stands): a buffer's version is not read after it was written over,
//     which is what shift(b, b) does, its loop reading t after storing into b.
//
// shift(b, b) lends one parameter, so P3 refuses it; its fault is
// eval.PlantVersionStands, P2's eval.PlantPlaceLentTwice (TestAModeIsKept). The attribute's place
// is read off the printed module: the lent buffer takes noalias, and the table
// it only reads does not. noalias over read-only parameters would be sound, but
// it is not claimed.
func TestALentBufferIsNoalias(t *testing.T) {
	planted.Beside(t)
	const src = "use win/print\nuse os\n\nfn shift(b ∈ Array(0..255) inout, t ∈ Array(0..255)) (Int) {\n" +
		"    loop i = 1, s = 0 {\n        i >= len(b) || i >= len(t) -> s\n" +
		"        else -> { b[i] := t[i - 1]; again(i + 1, s + t[i] % 7 + (t[i] * 3) % 5 + (t[i] + i) % 11) }\n" +
		"    }\n}\n\nexport fn main() {\n    n = len(os.Args())\n" +
		"    var b := array { (k * 37 + n) mod 256 : k ∈ 0..255 }\n    MAIN\n" +
		"    print.print_int(b[200] + b[100] + z + w)\n}\n"
	aliased := plantOnce(t, src, "MAIN", "z = shift(b, b)\n    w = shift(b, b)")
	// the evaluator: a lent buffer read in the same call is read as it was before a store, P3 (ADR 0205)
	if _, err := buildAndRunNoExec(t, aliased, "windows"); !says(err, "R2|ADR 0205, P3") {
		t.Errorf("R2 should refuse a buffer handed to one call twice, got %v", err)
	}
	if planted.Due(t) {
		eval.PlantVersionStands = true // a version read after it was written over
		_, err := buildAndRunNoExec(t, aliased, "windows")
		eval.PlantVersionStands = false
		// the IR's W7 refuses it after (specj-2026-12-12), in words of its own: the evaluator's are what the fault takes away
		if says(err, "ADR 0205, P3") && !says(err, "the IR's W7") {
			t.Errorf("eval.PlantVersionStands: refused still for P3, the plant unseen: %v", err)
		}
	}
	apart := plantOnce(t, src, "MAIN", "c = alloc(array { k mod 256 : k ∈ 0..255 })\n    z = shift(b, c) + shift(b, c)\n    w = shift(b, c) + shift(b, c) + shift(b, c)")
	code, err := emittedLL(t, apart)
	if err != nil {
		t.Fatal(err)
	}
	// outlined as shift~<its hash>, once per shape, or a body compiled apart, x_shift
	var lines []string
	for _, l := range strings.Split(code, "\n") {
		if strings.HasPrefix(l, "define") && (strings.Contains(l, "shift~") || strings.Contains(l, "@x_shift(")) {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		t.Fatalf("shift is not kept, so it has no parameters to mark:\n%s", code)
	}
	for _, line := range lines {
		if strings.Count(line, "noalias") != 1 || !strings.Contains(line, "ptr noalias nonnull") {
			t.Errorf("the lent buffer, and only it, should be noalias: %s", line)
		}
	}
}

// emittedLL is the windows module cmd/gen prints for src, its functions named
// as the program names them.
func emittedLL(t *testing.T, src string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	in, out := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.ll")
	if err := os.WriteFile(in, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", "-tags", "tree", "./cmd/oro", "gen", "-root=.", "-name", "x", "-target=windows", "-o", out, in)
	cmd.Dir = "../.."
	cmd.Env = append(os.Environ(), planted.ReadsBy(t))
	if b, err := cmd.CombinedOutput(); err != nil {
		return "", &genError{string(b)}
	}
	b, err := os.ReadFile(out)
	return string(b), err
}

type genError struct{ out string }

func (e *genError) Error() string { return e.out }
