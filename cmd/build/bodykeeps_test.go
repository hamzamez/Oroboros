package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A BODY KEEPS WHAT ITS HOST DOES (fate-2027-01-01): box.kept does not say `ensure h' ↦ _`, so Windows may have h after it. A handle was closed all the same where a function of its own text had given it to box.kept: of what a function keeps its callers were told of tables alone. And a
// function that says `ensure h' ↦ _` was believed, since a call that answers nothing was read as one whose answer is h. What a pure call read, and answered a number of, is given back. None that is refused is run.
// Planted: PlantBodyKeepsNoObject, PlantStatementAnswers, PlantPureKeeps.
func TestABodyKeepsWhatItsHostDoes(t *testing.T) {
	closing(t)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "box"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "box", "windows.oro"), []byte(`provides windows box {
    use windows/winnt
    use windows/minwindef
    pub fn make() (r ∈ winnt.HANDLE) ensure r ↦ _ { host expr call CreateEventA(NULL, 0, 0, NULL) stdcall lib "kernel32" }
    pub fn end(h ∈ winnt.HANDLE) () where h ↦ _ { host stmt call CloseHandle(h) stdcall lib "kernel32" }
    pub fn kept(h ∈ winnt.HANDLE) () { host stmt call SetEvent(h) stdcall lib "kernel32" }
    pub fn read(h ∈ winnt.HANDLE) (r ∈ minwindef.BOOL) pure { host expr call SetEvent(h) stdcall lib "kernel32" }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	said := func(body string) string {
		t.Helper()
		p := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(p, []byte("use box\nuse io\nuse os\nuse windows/winnt\n"+body), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := run("../../targets", p, "windows", filepath.Join(dir, "p.exe"), "../../lib"+string(os.PathListSeparator)+dir, false, false, ""); err != nil {
			return err.Error()
		}
		return ""
	}
	// twice, its loop of a length not known while compiling, so that it is a body of its own
	part := func(call string) string {
		return "fn f(h ∈ winnt.HANDLE, n ∈ 0..9) (Int) { k = " + call + "; loop i = 0, s = k { i >= n -> s; else -> again(i + 1, (s + i * n) mod 1000) } }\n" +
			"export fn main() () { h = box.make(); n = len(os.Args()) mod 10; a = f(h, n); b = f(h, a mod 10); box.end(h); io.print_int(a + b) }\n"
	}
	kept, read := part("{ box.kept(h); 1 }"), part("box.read(h) mod 2")
	promises := func(call string) string {
		return "fn lent(h ∈ winnt.HANDLE) (r ∈ Int) ensure h' ↦ _ { " + call + " }\nexport fn main() () { h = box.make(); r = lent(h); box.end(h); io.print_int(r) }\n"
	}
	const keeps = "box.kept, which may keep a part of it"
	if got := said(kept); !strings.Contains(got, keeps) {
		t.Errorf("a handle that a body gave to box.kept is given up: %q", got)
	}
	if got := said(promises("box.kept(h); 1")); !strings.Contains(got, "lent, line 5: the body does not establish its `ensure`") {
		t.Errorf("a function that gives h to box.kept says it gives it back: %q", got)
	}
	for _, src := range []string{read, promises("box.read(h)")} {
		if got := said(src); got != "" {
			t.Errorf("%s\nread alone: %s", src, got)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range []struct {
		name string
		p    *bool
		src  string
		ok   bool // with the fault on
	}{
		{"PlantBodyKeepsNoObject", &ir.PlantBodyKeepsNoObject, kept, true},
		{"PlantStatementAnswers", &ir.PlantStatementAnswers, strings.Replace(promises("box.kept(h); 1"), "r = lent(h); box.end(h); io.print_int(r)", "box.end(h)", 1), true},
		{"PlantPureKeeps", &ir.PlantPureKeeps, promises("box.read(h)"), false},
	} {
		if got := said(c.src); (got == "") == c.ok {
			t.Errorf("%s: without it: %q", c.name, got)
		}
		*c.p = true
		if got := said(c.src); (got == "") != c.ok {
			t.Errorf("%s: %q", c.name, got)
		}
		*c.p = false
	}
}
