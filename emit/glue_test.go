package emit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A TARGET IS THE GLUE OF ITS LAYERS (ADR 0093, target-system.md §2.1). `glue
// base` makes the base's fragments this target's: a header with no body is an
// operation symbol, completed by a definition under the same header; two
// headers that disagree, a header nothing defines, a cycle and an LLVM target
// with no triple are each refused, naming why.
func TestATargetIsTheGlueOfItsLayers(t *testing.T) {
	write := func(dir, name, body string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name, name+".oro"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const base = "backend llvm\nset Int = host \"i64\"\nrepr -2^63..2^63-1 word\n" +
		"module base/os {\n    fn tick(n ∈ 0..9) (Int)\n}\n"
	load := func(member string) error {
		t.Helper()
		dir := t.TempDir()
		write(dir, "base", base)
		write(dir, "member", member)
		_, err := LoadTarget(filepath.Join(dir, "member"))
		return err
	}
	const triple = "glue base\ntriple \"x86_64-pc-windows-msvc\"\n"
	if err := load(triple + "module base/os {\n    fn tick(n ∈ 0..9) (Int) { n + 1 }\n}\n"); err != nil {
		t.Errorf("a member that defines the base's header under the same header: want a model, got %v", err)
	}
	for _, c := range []struct{ what, member, reason string }{
		{"a header defined under another header", triple + "module base/os {\n    fn tick(n ∈ 0..99) (Int) { n + 1 }\n}\n", "headers disagree"},
		{"a header nothing defines", triple, "requires base/os.tick"},
		{"no triple", "glue base\nmodule base/os {\n    fn tick(n ∈ 0..9) (Int) { n + 1 }\n}\n", "names no `triple`"},
		{"a cycle", "glue member\n" + triple, "cycle"},
	} {
		err := load(c.member)
		if err == nil || !strings.Contains(err.Error(), c.reason) {
			t.Errorf("%s: want it refused naming %q, got %v", c.what, c.reason, err)
		}
	}

	// THE PLANTED FAULT: two headers of one name glued without comparing them.
	PlantGlueFault = true
	defer func() { PlantGlueFault = false }()
	if err := load(triple + "module base/os {\n    fn tick(n ∈ 0..99) (Int) { n + 1 }\n}\n"); err != nil && strings.Contains(err.Error(), "headers disagree") {
		t.Errorf("with the headers not compared the disagreement should pass, so the test reaches the rule; got %v", err)
	}
}

// A PROJECT'S OWN TARGET GLUES A BUILT-IN ONE (target-system.md §7.2): a glued name is that target as the search path has it from the gluer's
// layer on, the chain of its layers, and its backend with it. Looked for in the gluer's own folder, `glue go` was refused, or found the
// project's few declarations of go and not go's.
func TestAProjectsTargetGluesABuiltInOne(t *testing.T) {
	dir := t.TempDir()
	put := func(name, body string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	load := func() (*Target, error) { return LoadTargetLayers("mine", []string{dir, "../targets"}) }
	put("mine/mine.oro", "glue go\nmodule my/host {\n    pub fn twice(n ∈ 0..9) (0..18) pure { host expr \"(2 * ${n})\" }\n}\n")
	tg, err := load()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := tg.Prims.Get("go/strings.ToUpper"); !ok {
		t.Error("go's declarations are not the gluing target's")
	}
	if b, err := tg.ResolveBackend(); err != nil || b != "go" {
		t.Errorf("its backend: want go's, got %q, %v", b, err)
	}
	// the project's own layer of go goes over go's
	put("go/mine.oro", "module go/strings {\n    pub fn ToUpper(s ∈ String) (String) pure { host expr \"mine(${s})\" }\n}\n")
	if tg, err = load(); err != nil {
		t.Fatal(err)
	}
	if p := tg.Prims.At("go/strings.ToUpper"); !strings.Contains(p.Form, "mine(") {
		t.Errorf("the nearer layer of a glued target does not win: %s", p.Form)
	}
	if _, ok := tg.Prims.Get("go/strings.TrimSpace"); !ok {
		t.Error("the farther layer of a glued target is lost")
	}
	PlantGlueOneLayer = true
	defer func() { PlantGlueOneLayer = false }()
	if tg, err = load(); err == nil {
		if _, ok := tg.Prims.Get("go/strings.TrimSpace"); ok {
			t.Error("looked for in one layer, go's declarations should be lost, the fault seen")
		}
	}
}

// A DEFINITION'S HEADER IS ITS OWN: over a base's name a nearer layer defines again, the nearer's sets are what its callers owe and what its body is held to. The last header written was
// read, the base's, so `max_len() (0..100) { 500 }` was asked of nobody (claimends-2026-12-25). PlantFartherHeaderWins.
func TestADefinitionsHeaderIsItsOwn(t *testing.T) {
	planted.Beside(t)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "windows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "windows", "near.oro"), []byte("module llvm/os {\n    pub fn max_len() (0..100) { 500 }\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	read := func() (result string) {
		tg, err := LoadTargetLayers("windows", []string{dir, "../targets"})
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range tg.Defs["llvm/os"] {
			if f.Kind == "sig" && f.Name == "max-len" && f.Sig != nil {
				result = f.Sig.Result
			}
		}
		return result
	}
	if r := read(); r != "int 0 100" {
		t.Errorf("a nearer definition is read under %q, and its own header says 0..100", r)
	}
	if !planted.Due(t) {
		return
	}
	PlantFartherHeaderWins = true
	defer func() { PlantFartherHeaderWins = false }()
	if r := read(); r == "int 0 100" {
		t.Error("with the farther header read, its set should be the base's, so the test can see the rule")
	}
}
