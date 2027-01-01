package emit

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeTarget is a one-file layer, so the tests below read as the algebra does.
func writeTarget(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(body, "provides ") { // a library's fragment has no word of the target's
		body = withWord(body)
	}
	if err := os.WriteFile(filepath.Join(dir, name+".oro"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// GLUE IS ORDER-FREE; OVERRIDE IS ORDERED. target-system.md §2.
//
// The two operations that compose targets differ only at a collision, and this
// is that difference stated as a test: within a layer a repeated name is an
// error whichever file is read first, and between layers the nearer one wins,
// silently and deterministically.
func TestGlueIsOrderFreeAndOverrideIsOrdered(t *testing.T) {
	t.Parallel()
	root := t.TempDir()

	// Two layers, both declaring `f`, disagreeing on purpose.
	near, far := filepath.Join(root, "near"), filepath.Join(root, "far")
	writeTarget(t, filepath.Join(near, "x"), "a",
		"backend go\nfn f(a ∈ Int) (Int) pure { host expr \"NEAR(${a})\" }\n")
	writeTarget(t, filepath.Join(far, "x"), "a",
		"backend go\nfn f(a ∈ Int) (Int) pure { host expr \"FAR(${a})\" }\nfn g(a ∈ Int) (Int) pure { host expr \"ONLYFAR(${a})\" }\n")

	tg, err := LoadTargetLayers("x", []string{near, far})
	if err != nil {
		t.Fatal(err)
	}
	if got := tg.Prims.At("f").Form; got != "NEAR(%s)" {
		t.Errorf("`f` resolved to %q; the NEARER layer must win", got)
	}
	// And the far layer still contributes everything the near one did not say.
	if _, ok := tg.Prims.Get("g"); !ok {
		t.Error("`g` was lost; override replaces a NAME, not a layer")
	}

	// Reversing the order reverses the answer — which is what makes ▷ ordered
	// and distinguishes it from ⊔.
	tg2, err := LoadTargetLayers("x", []string{far, near})
	if err != nil {
		t.Fatal(err)
	}
	if got := tg2.Prims.At("f").Form; got != "FAR(%s)" {
		t.Errorf("with the layers reversed `f` is %q; override must depend on order", got)
	}

	// WITHIN one layer the same collision is an ERROR, whichever file is read
	// first — the sheaf condition, and the reason a directory's file order
	// cannot change a program.
	one := filepath.Join(root, "one")
	writeTarget(t, filepath.Join(one, "x"), "a",
		"backend go\nfn f(a ∈ Int) (Int) pure { host expr \"A(${a})\" }\n")
	writeTarget(t, filepath.Join(one, "x"), "b",
		"fn f(a ∈ Int) (Int) pure { host expr \"B(${a})\" }\n")
	if _, err := LoadTargetLayers("x", []string{one}); err == nil {
		t.Error("two files in ONE layer declaring `f` must be refused; glue requires agreement")
	}
}

// A LAYER THAT DOES NOT HAVE THE TARGET CONTRIBUTES NOTHING.
//
// The empty fragment is `⊔`'s identity, so an absent layer needs no special
// case — which is the practical half of the question this was built for: a
// user's target can live beside the program AND the built-ins stay on the path.
func TestAnAbsentLayerIsTheIdentity(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeTarget(t, filepath.Join(root, "x"), "a",
		"backend go\nfn f(a ∈ Int) (Int) pure { host expr \"${a}\" }\n")
	tg, err := LoadTargetLayers("x", []string{filepath.Join(root, "nothing-here"), root})
	if err != nil {
		t.Fatalf("an absent layer must be skipped, not refused: %v", err)
	}
	if _, ok := tg.Prims.Get("f"); !ok {
		t.Error("the layer that does have the target contributed nothing")
	}
	// And a name no layer has is still an error, with the path in the message.
	_, err = LoadTargetLayers("nosuch", []string{root})
	if err == nil || !strings.Contains(err.Error(), root) {
		t.Errorf("a missing target must name where it looked; got %v", err)
	}
}

// A LIBRARY MAY DECLARE A TARGET'S NATIVE — target-system.md §8, modules.md §6.
//
// `(provides T M decl…)` is exactly `(target T (module M decl…))` written in a
// library file, so it is a target FRAGMENT and joins the same chain. It was
// specified in August and nothing parsed it, which is why a library with a
// native fast path needed a file inside `targets/` for every host it supported.
//
// It is the LOWEST layer: a library's opinion about a host loses to the target's
// own files, which are the authority on that host.
func TestALibraryMayProvideANative(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	// in its package, std (ADR 0184)
	writeTarget(t, filepath.Join(lib, "std"), "words-go",
		"provides go std/words {\n    fn shout(a ∈ String) (String) pure { host expr \"UP(${a})\" }\n}\n")

	// ../lib too: the Go target reads lib/result for its fallible declarations
	// (retract.go), so its library path must hold that module.
	tg, err := LoadTargetLayers("go", []string{"../targets"}, []string{lib, "../lib"})
	if err != nil {
		t.Fatal(err)
	}
	p, ok := tg.Prims.Get("std/words.shout")
	if !ok {
		t.Fatal("the library's (provides go std/words …) did not reach the target")
	}
	if p.Form != "UP(%s)" {
		t.Errorf("shout is %q, want the library's declaration", p.Form)
	}
	// A `provides` for a DIFFERENT target must not leak into this one.
	writeTarget(t, filepath.Join(lib, "std"), "words-js",
		"provides js std/words {\n    fn shout(a ∈ String) (String) pure { host expr \"JS(${a})\" }\n}\n")
	tg2, err := LoadTargetLayers("go", []string{"../targets"}, []string{lib, "../lib"})
	if err != nil {
		t.Fatal(err)
	}
	if got := tg2.Prims.At("std/words.shout").Form; got != "UP(%s)" {
		t.Errorf("shout is %q; a (provides js …) must not reach the go target", got)
	}
}

// A LAYER NAMED ON THE COMMAND LINE MUST EXIST (SearchPath), while the loader
// keeps an absent layer as the identity: the refusal is the driver's, for what a
// person typed, and the algebra is untouched.
func TestANamedLayerThatDoesNotExistIsRefused(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	src := filepath.Join(root, "p.oro")
	missing := filepath.Join(root, "nothing-here")
	if _, err := SearchPath(src, missing); err == nil || !strings.Contains(err.Error(), "nothing-here") {
		t.Errorf("a missing -targets layer must be refused, naming it; got %v", err)
	}
	empty := filepath.Join(root, "empty")
	if err := os.MkdirAll(empty, 0o755); err != nil {
		t.Fatal(err)
	}
	dirs, err := SearchPath(src, empty+string(filepath.ListSeparator)+root)
	if err != nil {
		t.Fatalf("existing layers, one without any target, must be accepted: %v", err)
	}
	if len(dirs) != 3 || dirs[0] != root {
		t.Errorf("the chain is the source's directory, then the named layers, nearest first: %v", dirs)
	}
}
