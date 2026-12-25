package ir

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// printFunc is f's canonical text, to compare two builds.
func printFunc(f *Func) string {
	return Print(&Program{Target: "windows", Stage: StageA, Funcs: []*Func{f}})
}

// AN INSTANCE IS A FUNCTION OF ITS TARGET'S VALUE (progfunc.go's natInstances):
//   - a program's compile changes no part of the target the instance reads: the
//     target a numeral program was compiled on has a fresh load's digest;
//   - every instance the memo answers prints as a fresh build of it on a fresh
//     load does;
//   - the planted faults are in the key: under PlantNatFault the memo answers
//     the faulted instance, and with them out of the key
//     (PlantInstanceKeyNoPlants) the unfaulted one, which the test then sees;
//   - the digest is of the target as loaded: digesting a compile's additions
//     too (PlantDigestWholeTarget) separates the compiled target from a load.
func TestAnInstanceIsAFunctionOfItsTargetsValue(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "nat.oro")
	prog := "export fn run(n ∈ 0..40) (0..) {\n" +
		"    loop k = 1, a = 1, b = 0 { k > n -> a + b; else -> again(k + 1, a * k, b + a) }\n}\n"
	if err := os.WriteFile(src, []byte(prog), 0o644); err != nil {
		t.Fatal(err)
	}
	// loaded as compilePath loads it: the source's directory a layer and a
	// library directory, ../lib the other
	layers, err := emit.SearchPath(src, filepath.Join("..", "targets"))
	if err != nil {
		t.Fatal(err)
	}
	load := func() *emit.Target {
		t.Helper()
		tg, err := emit.LoadTargetOf(src, "windows", layers, []string{dir, filepath.Join("..", "lib")})
		if err != nil {
			t.Fatal(err)
		}
		return tg
	}
	fresh := load()
	compiled, _, err := compilePath(t, src, "windows", Options{})
	if err != nil {
		t.Fatalf("the numeral program: %v", err)
	}
	if compiled.LoadedDigest() != fresh.LoadedDigest() {
		t.Fatal("a program's compile changed the target as loaded: the memo's premise fails")
	}
	// the instances, built on the compiled target, then answered by the memo on
	// a new load: each the same IR as a fresh build on a fresh load
	fns := []string{"add", "mul", "sub", "mul-small"}
	for _, fn := range fns {
		if _, err := natCallee(compiled, fn); err != nil {
			t.Fatalf("%s: %v", fn, err)
		}
	}
	calleeMu.Lock()
	before := len(natInstances)
	calleeMu.Unlock()
	// on a load whose library path is another directory, as each test
	// program's is its own (emit's digestExcluded)
	other := t.TempDir()
	otherLayers, err := emit.SearchPath(filepath.Join(other, "q.oro"), filepath.Join("..", "targets"))
	if err != nil {
		t.Fatal(err)
	}
	answered, err := emit.LoadTargetOf(src, "windows", otherLayers, []string{other, filepath.Join("..", "lib")})
	if err != nil {
		t.Fatal(err)
	}
	if answered.LibDirs[0] == compiled.LibDirs[0] {
		t.Fatal("the second load's library path should differ from the first's")
	}
	for _, fn := range fns {
		if _, err := natCallee(answered, fn); err != nil {
			t.Fatalf("%s: %v", fn, err)
		}
		calleeMu.Lock()
		got := regOf(answered).callees[calleeKey{fn, false}]
		calleeMu.Unlock()
		want, err := buildNatCallee(load(), fn, natPrefix+fn)
		if err != nil {
			t.Fatal(err)
		}
		if printFunc(got) != printFunc(want) {
			t.Errorf("%s answered by the memo is not its fresh build", fn)
		}
	}
	calleeMu.Lock()
	after := len(natInstances)
	calleeMu.Unlock()
	if before == 0 || after != before {
		t.Fatalf("the memo held %d instances and then %d: the new load was not answered by it", before, after)
	}
	// the planted faults are in the key
	faulted := func() string {
		t.Helper()
		tg := load()
		if _, err := natCallee(tg, "sub"); err != nil {
			t.Fatal(err)
		}
		calleeMu.Lock()
		defer calleeMu.Unlock()
		return printFunc(regOf(tg).callees[calleeKey{"sub", false}])
	}
	clean := faulted()
	PlantNatFault = true
	withFault := faulted()
	PlantNatFault = false
	if withFault == clean {
		t.Fatal("PlantNatFault does not change sub's instance, so the test cannot see the plants in the key")
	}
	PlantInstanceKeyNoPlants = true
	PlantNatFault = true
	stale := faulted()
	PlantNatFault, PlantInstanceKeyNoPlants = false, false
	if stale != clean {
		t.Error("with the plants out of the key, a faulted compile should be answered by the clean instance, so the witness can fail")
	}
	emit.PlantDigestWholeTarget = true
	defer func() { emit.PlantDigestWholeTarget = false }()
	if compiled.LoadedDigest() == load().LoadedDigest() {
		t.Error("digesting a compile's additions too should separate the compiled target from a load, so the witness can fail")
	}
}

// EVERY PLANTED FAULT IS REGISTERED (core/plants.go, cmd/plants): a switch the
// registry lacks is no part of a memo's key, and a memo would answer a compile
// under it with a build made without it. Planted: a declaration the scan must
// report.
func TestEveryPlantIsRegistered(t *testing.T) {
	scan := func(src string) []string {
		f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, d := range f.Decls {
			if g, ok := d.(*ast.GenDecl); ok && g.Tok == token.VAR {
				for _, s := range g.Specs {
					for _, n := range s.(*ast.ValueSpec).Names {
						if strings.HasPrefix(n.Name, "Plant") || strings.HasPrefix(n.Name, "plant") {
							out = append(out, n.Name)
						}
					}
				}
			}
		}
		return out
	}
	registered := map[string]bool{}
	for _, n := range core.PlantNames() {
		registered[n] = true
	}
	if got := scan("package p\nvar PlantNotListed bool\nvar (\n\tplantInBlock = 1\n)\n"); len(got) != 2 || registered["ir.PlantNotListed"] {
		t.Fatalf("the scan should find the planted declarations and the registry lack them: %v", got)
	}
	missing := 0
	for _, pkg := range []string{"core", "emit", "ir", "presburger"} { // eval's in eval, which links it (TestEveryEvalPlantIsRegistered)
		files, _ := filepath.Glob(filepath.Join("..", pkg, "*.go"))
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			for _, n := range scan(string(b)) {
				if !registered[pkg+"."+n] {
					t.Errorf("%s declares %s, which no registry holds: run go run ./cmd/plants", f, n)
					missing++
				}
			}
		}
	}
	if len(registered) < 400 {
		t.Fatalf("%d switches registered: the registry cannot see the code it guards", len(registered))
	}
}
