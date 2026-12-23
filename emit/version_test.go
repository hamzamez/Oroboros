package emit

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// directPrimWrites are the places in src that write a Prims map, or a
// declaration in one, without SetPrim or DeletePrim: an assignment through
// x.Prims[…], a delete of x.Prims, or a second name for the map.
func directPrimWrites(t *testing.T, name, src string) []string {
	t.Helper()
	set := token.NewFileSet()
	var in any
	if src != "" {
		in = src
	}
	file, err := parser.ParseFile(set, name, in, 0)
	if err != nil {
		t.Fatal(err)
	}
	prims := func(e ast.Expr) bool {
		s, ok := e.(*ast.SelectorExpr)
		return ok && s.Sel.Name == "Prims"
	}
	var through func(e ast.Expr) bool
	through = func(e ast.Expr) bool {
		switch x := e.(type) {
		case *ast.IndexExpr:
			return prims(x.X) || through(x.X)
		case *ast.SelectorExpr:
			return through(x.X)
		case *ast.ParenExpr:
			return through(x.X)
		case *ast.CallExpr: // a declaration read from the overlay (overlay.go), tg.Prims.At(n): its slices are the load's
			if s, ok := x.Fun.(*ast.SelectorExpr); ok {
				return prims(s.X) || through(s.X)
			}
		}
		return false
	}
	var out []string
	add := func(n ast.Node) { out = append(out, set.Position(n.Pos()).String()) }
	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, l := range x.Lhs {
				if through(l) || prims(l) {
					add(x)
				}
			}
			for _, r := range x.Rhs {
				if prims(r) {
					add(x)
				}
			}
		case *ast.CallExpr:
			if f, ok := x.Fun.(*ast.Ident); ok && (f.Name == "delete" || f.Name == "clear") && len(x.Args) > 0 && prims(x.Args[0]) {
				add(x)
			}
			if f, ok := x.Fun.(*ast.SelectorExpr); ok && (f.Sel.Name == "set" || f.Sel.Name == "del") && prims(f.X) {
				add(x) // the overlay's own writers, SetPrim's and DeletePrim's alone
			}
		}
		return true
	})
	return out
}

// EVERY WRITE OF A DECLARATION TAKES A VERSION (version.go), read off the
// compiler's source, its tests included. Planted: the forms a write may take,
// keep.go's before analysismemofix-2026-11-28 among them, each found.
func TestEveryWriteOfADeclarationTakesAVersion(t *testing.T) {
	t.Parallel()
	read := 0
	for _, dir := range []string{"core", "emit", "ir", "presburger", "cmd", "gauntlet"} {
		err := filepath.WalkDir(filepath.Join("..", dir), func(p string, d fs.DirEntry, err error) error {
			if errors.Is(err, fs.ErrNotExist) {
				return nil // another package's test made it and removed it, mid-walk
			}
			if err != nil {
				return err
			}
			read++
			if d.IsDir() || !strings.HasSuffix(p, ".go") || filepath.Base(p) == "version.go" {
				return nil
			}
			for _, at := range directPrimWrites(t, p, "") {
				t.Errorf("%s: a target's declarations are written without a version: SetPrim or DeletePrim", at)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if read < 500 {
		t.Errorf("%d files read: the walk does not reach the compiler's source", read)
	}
	for _, w := range []string{"tg.Prims[n] = p", "delete(tg.Prims, n)", "tg.Prims[n].Args[0] = s",
		"a, tg.Prims[n] = 1, p", "m := tg.Prims", "tg.Prims = nil", "tg.Prims.At(n).Args[0] = s", "tg.Prims.set(n, p)",
		"tg.Prims.Get(n).Externs[1] = s"} {
		if len(directPrimWrites(t, "planted.go", "package p\nfunc f() { "+w+" }\n")) == 0 {
			t.Errorf("the planted write %s is not found, so the check cannot fail on it", w)
		}
	}
}
