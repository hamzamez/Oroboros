package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/core"
)

// genTree compiles p.oro among files at paths of their own, a directory made for each, on target go.
func genTree(t *testing.T, files map[string]string) (string, error) {
	t.Helper()
	dir, err := os.MkdirTemp(".", "childtest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	for n, src := range files {
		p := filepath.Join(dir, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out := filepath.Join(dir, "p.out")
	if err := run("../../targets", filepath.Join(dir, "p.oro"), "go", out, "", "../../lib", false, ""); err != nil {
		return "", err
	}
	b, err := os.ReadFile(out)
	return string(b), err
}

// A BLOCK IN A LIBRARY FILE IS ITS CHILD (ADR 0166): `module inner { … }` in holder.oro is the module holder/inner, reached by
// `use holder/inner` whatever else is loaded, and a path both a file and a block is refused, naming both. Its witness was
// deleted at step 5 with the old path's tests (witnesses-2026-12-10), so PlantChildUnresolved, PlantChildAbsolute and
// PlantChildTwiceUnchecked guarded code no test switched on.
func TestABlockInALibraryFileIsItsChild(t *testing.T) {
	const holder = "pub fn one() (Int) { 1 }\n\nmodule inner {\n    pub fn seven() (Int) { 7 }\n}\n"
	const prog = "use holder/inner\n\nexport fn f() (Int) { inner.seven() }\n"
	files := map[string]string{"p.oro": prog, "holder.oro": holder}
	if code, err := genTree(t, files); err != nil || !strings.Contains(code, "7") {
		t.Fatalf("use holder/inner of holder.oro's block: %v\n%s", err, code)
	}
	twice := map[string]string{"p.oro": prog, "holder.oro": holder, "holder/inner.oro": "pub fn seven() (Int) { 8 }\n"}
	if _, err := genTree(t, twice); err == nil {
		t.Error("holder/inner both a file and a block of holder.oro: compiled; want it refused, naming both")
	}
	for name, plant := range map[string]*bool{"PlantChildUnresolved": &core.PlantChildUnresolved, "PlantChildAbsolute": &core.PlantChildAbsolute} {
		*plant = true
		_, err := genTree(t, files)
		*plant = false
		if err == nil {
			t.Errorf("%s: use holder/inner compiled; want it unresolved", name)
		}
	}
	core.PlantChildTwiceUnchecked = true
	_, err := genTree(t, twice)
	core.PlantChildTwiceUnchecked = false
	if err != nil {
		t.Errorf("PlantChildTwiceUnchecked: %v; want the path both a file and a block admitted, as the fault has it", err)
	}
}

// TWO PAYLOADS IN SCOPE ARE TWO NAMES (finding 53): a case inside a case's arm binds its payload apart from the outer one's,
// each case's binders a generation of their own, so x·10 + y of 'some(3) and 'some(4) is 34. Its witness was deleted at step 5;
// under PlantCaseBinderCaptures every case takes generation 0's spellings, the inner binder captures the outer, and the answer
// is not 34.
func TestTwoPayloadsInScopeAreTwoNames(t *testing.T) {
	const src = "fn f(a ∈ Option(Int), b ∈ Option(Int)) (Int) {\n" +
		"    case a { 'some(x) -> case b { 'some(y) -> x * 10 + y; 'none -> x }; 'none -> 0 }\n}\n\n" +
		"export fn g() (Int) { f('some(3), 'some(4)) }\n"
	code, err := onGo(t, src)
	if err != nil || !strings.Contains(code, "34") {
		t.Fatalf("two payloads in scope: %v\n%s", err, code)
	}
	core.PlantCaseBinderCaptures = true
	code, err = onGo(t, src)
	core.PlantCaseBinderCaptures = false
	if err == nil && strings.Contains(code, "34") {
		t.Errorf("PlantCaseBinderCaptures: still 34; want the capture seen\n%s", code)
	}
}
