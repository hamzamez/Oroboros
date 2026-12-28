package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/planted"
)

// A LIST OF C STRINGS IS A PREFIX CODE'S CONCATENATION (ADR 0163):
// SHFILEOPSTRUCTA's pFrom is `Array(String)`, its pointer the layout's,
// C's s₁ 0 s₂ 0 0. SHFileOperationA with FO_DELETE and FOF_NO_UI decodes the
// list as any C reader does, to its first empty part, and deletes each file:
// both gone, on both triples. The faults: each part's NUL dropped (one name
// made of the two, nothing deleted); an empty part, which would end the list,
// refused naming s != "", and with the claim dropped it builds; a part
// holding a NUL refused naming nulfree.
func TestAListOfCStringsIsAPrefixCode(t *testing.T) {
	// lit is a path as a J literal, its backslashes escaped
	lit := func(p string) string { return `"` + strings.ReplaceAll(p, `\`, `\\`) + `"` }
	src := func(q ...string) string {
		return "use win/print\nuse windows/shellapi\nuse llvm\n\nexport fn main() {\n" +
			"    var op := record { hwnd : 'none, wFunc : 3, pFrom : array { " + strings.Join(q, ", ") + " },\n" +
			"        fFlags : 1556, fAnyOperationsAborted : 0 }\n" +
			"    ignore(print.print_int(shellapi.SHFileOperationA(op)))\n}\n"
	}
	two := func() (string, string, string) {
		dir := filepath.Join(t.TempDir(), "del")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		a, b := filepath.Join(dir, "one.txt"), filepath.Join(dir, "two.txt")
		for _, p := range []string{a, b} {
			if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return dir, a, b
	}
	gone := func(p string) bool { _, err := os.Stat(p); return os.IsNotExist(err) }
	for _, target := range []string{"windows", "windows32"} {
		_, a, b := two()
		if n := numbers(t, src(lit(a), lit(b)), target, 1); n[0] != 0 || !gone(a) || !gone(b) {
			t.Errorf("%s: SHFileOperationA answered %d, %s gone %v, %s gone %v", target, n[0], a, gone(a), b, gone(b))
		}
	}
	// A LIST KNOWN ONLY AT RUN TIME is E's loop, a literal one its constant (TestAListOfCStringsAtAConstantIsAConstant): the
	// loop is run here, the list's second part chosen by a host's answer
	for _, target := range []string{"windows", "windows32"} {
		_, a, b := two()
		c := b + ".other"
		if err := os.WriteFile(c, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		dyn := "use win/print\nuse windows/shellapi\nuse llvm\n\nexport fn main() {\n" +
			"    p = if print.print_int(0) { " + lit(b) + " } else { " + lit(c) + " }\n" +
			"    var op := record { hwnd : 'none, wFunc : 3, pFrom : array { " + lit(a) + ", p },\n" +
			"        fFlags : 1556, fAnyOperationsAborted : 0 }\n" +
			"    ignore(print.print_int(shellapi.SHFileOperationA(op)))\n}\n"
		if n := numbers(t, dyn, target, 2); n[1] != 0 || !gone(a) || gone(b) == gone(c) {
			t.Errorf("%s, a run-time list: SHFileOperationA answered %d, %s gone %v, of %s and %s one gone: %v, %v", target, n[1], a,
				gone(a), b, c, gone(b), gone(c))
		}
	}
	_, a, _ := two()
	empty := src(lit(a), `""`)
	if _, err := buildAndRunNoExec(t, empty, "windows"); err == nil || !strings.Contains(err.Error(), `!= ""`) {
		t.Errorf("a list with an empty part: %v, want a refusal naming its claim", err)
	}
	if _, err := buildAndRunNoExec(t, src(lit(a), `"x\u{0}y"`), "windows"); err == nil || !strings.Contains(err.Error(), "nulfree") {
		t.Errorf("a part holding a NUL: %v, want a refusal naming nulfree", err)
	}
	if !planted.Due(t) {
		return
	}
	core.PlantCStringNulDropped = true
	defer func() { core.PlantCStringNulDropped = false }()
	_, a, b := two()
	exe, err := buildAndRunNoExec(t, src(lit(a), lit(b)), "windows")
	core.PlantCStringNulDropped = false
	if err != nil {
		t.Fatalf("with each part's NUL dropped: %v", err)
	}
	_, _ = program(exe).CombinedOutput()
	if gone(a) || gone(b) {
		t.Errorf("with each part's NUL dropped a file is still deleted: the case cannot fail")
	}
	core.PlantCStringPartUnclaimed = true
	defer func() { core.PlantCStringPartUnclaimed = false }()
	_, err = buildAndRunNoExec(t, empty, "windows")
	core.PlantCStringPartUnclaimed = false
	if err != nil {
		t.Errorf("with the parts unclaimed the empty part is still refused (%v): the case cannot fail", err)
	}
}

// AN OPEN DIALOG'S FILTER IS A LIST OF PAIRS (ADR 0163, 0136): OPENFILENAMEA's
// lpstrFilter is `Array((String, String))`, (description, pattern), encoded
// d₁ 0 p₁ 0 … 0 by the layout, each part claimed non-empty and NUL-free and
// decided on the literal table's entries; a `const char *` field comes back as
// the value written. GetOpenFileNameA fails before any dialog, past its size
// check (CDERR_LOCKRESFAILURE, 8), on both triples, the filter still two
// pairs. The faults: the table's entries unread (the parts unknown, refused);
// the filter read back from the host's copy (a C string into ours, refused);
// and an empty description refused, naming s != "".
func TestAFilterIsAListOfPairs(t *testing.T) {
	t.Parallel()
	src := func(filter string) string {
		return "use win/print\nuse windows/commdlg\nuse llvm\n\nexport fn main() {\n" +
			"    var o := record { hwndOwner : 'none, lpstrInitialDir : 'none, lpstrTitle : 'none, lpstrDefExt : 'none, lpstrFilter : array { " + filter + " },\n" +
			"        nFilterIndex : 0, lpstrFile : alloc(array { 0 : k ∈ 0..259 }),\n" +
			"        Flags : 128, nFileOffset : 0, nFileExtension : 0, FlagsEx : 0 }\n" +
			"    r = commdlg.GetOpenFileNameA(o)\n" +
			"    ignore(print.print_int(r))\n    ignore(print.print_int(commdlg.CommDlgExtendedError()))\n" +
			"    ignore(print.print_int(len(o.lpstrFilter)))\n}\n"
	}
	ok := src(`("All Files", "*.*"), ("Text", "*.txt")`)
	for _, target := range []string{"windows", "windows32"} {
		if n := numbers(t, ok, target, 3); n[0] != 0 || n[1] != 8 || n[2] != 2 {
			t.Errorf("%s: GetOpenFileNameA answered %d, error %d, a filter of %d pairs", target, n[0], n[1], n[2])
		}
	}
}
