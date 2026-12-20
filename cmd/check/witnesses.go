package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// THE WITNESSES, AT THE STEP THAT MAY BLIND THEM (the plan of 2026-12-20, item 1). A planted fault shows that a test can still fail, and what blinds it is
// seldom its own file: a new rule of an analysis gives the program a second way to the fact the fault takes away, and the test that planted it, in
// another package, passes with the fault on. A run from scratch plants the faults of the tests a branch changes and of those naming a fault a changed file
// declares (faults.go); the rest wait for the night. On 2026-12-20 four runs from scratch failed so, each 25 minutes, five witnesses gone blind by one rule of
// ir/interval.go. `check -witnesses` runs the tests that plant, every fault planted, and nothing else: about half the compiler step's tests.

// plants is what a function's body does to plant: ask planted.Due, or switch a fault on.
var plants = regexp.MustCompile(`planted\.Due|\bPlant[A-Z]\w*(, [\w.]+)* = true|\bPlant[A-Z]\w*\s*=\s*true`)

// witnessTests are the tests of package p that plant a fault: by their own body, or by calling a function of the package that does (one level). Read by Go's
// parser: a test's body may hold a program's text whose `}` begins a line, and a pattern took that for its end (TestTheRealizationsByTheEvaluator).
func witnessTests(root, p string) map[string]bool {
	dir := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(p, "github.com/hamzamez/Oroboros/")))
	files, _ := filepath.Glob(filepath.Join(dir, "*_test.go"))
	type fn struct {
		body  string
		calls []string
	}
	fns := map[string]fn{}
	fset := token.NewFileSet()
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		file, err := parser.ParseFile(fset, f, src, 0)
		if err != nil {
			continue
		}
		for _, d := range file.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Body == nil || fd.Recv != nil {
				continue
			}
			x := fn{body: string(src[fset.Position(fd.Body.Pos()).Offset:fset.Position(fd.Body.End()).Offset])}
			ast.Inspect(fd.Body, func(n ast.Node) bool {
				if c, ok := n.(*ast.CallExpr); ok {
					if id, ok := c.Fun.(*ast.Ident); ok {
						x.calls = append(x.calls, id.Name)
					}
				}
				return true
			})
			fns[fd.Name.Name] = x
		}
	}
	out := map[string]bool{}
	for name, f := range fns {
		if !strings.HasPrefix(name, "Test") {
			continue
		}
		if plants.MatchString(f.body) && !PlantWitnessesUnread {
			out[name] = true
			continue
		}
		for _, c := range f.calls {
			if h, ok := fns[c]; ok && !strings.HasPrefix(c, "Test") && plants.MatchString(h.body) {
				out[name] = true
			}
		}
	}
	return out
}

// PlantWitnessesUnread finds a planting test by a helper alone (TestTheWitnessesAreTheTestsThatPlant).
var PlantWitnessesUnread bool

// witnessesOnly keeps of each package's tests those that plant, and the packages that have one.
func witnessesOnly(listed map[string][]string, of func(p string) map[string]bool) {
	for p, ts := range listed {
		w := of(p)
		var keep []string
		for _, t := range ts {
			if w[t] {
				keep = append(keep, t)
			}
		}
		if len(keep) == 0 {
			delete(listed, p)
			continue
		}
		listed[p] = keep
	}
}
