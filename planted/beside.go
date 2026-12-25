package planted

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// WHICH TESTS MAY RUN BESIDE OTHERS (sideby-2026-12-23). A process has one compiler, and a test that switches a fault on, sets a variable of a package, the environment or the standard error changes it for every test then running. So a
// test says t.Parallel only where it sets nothing, by itself or by what it calls of its package's tests; and planted.Beside where all it sets stands after its `if !planted.Due(t) { return }`, or in an `if planted.Due(t) { … }`. Setters reads that off the source, by Go's
// parser: a pattern over the text ended a test at the first `}` in column 0, which is a program's written in it.

// Setting is what a test of a package does: Sets, that something is set before its faults are asked about; Gated, that it asks.
type Setting struct {
	Sets, Gated bool
	Why         string // what is set, the first found
	Says        string // "Parallel", "Beside" or ""
}

// reads are what a test may not even read beside another: counters and logs of the process, its memory, its clock.
var reads = regexp.MustCompile(`^(ProveTotal|CopiesTaken|ClaimsAsked|Searches|EndsAsked|InstancesMade|CacheStats|HardTries|SameAsked|ModelsBelieved|MembersSaid|ProveOpen|BodiesMade|RhoPredictions|RhoPredictedE|Factored|TargetClaimsAnswered|NatStagings|ExactN|` +
	`QuickN|QuickOver|QuickOut|Rows|LibraryWalks|ImportReads|TreeResolutionCompared|TreeResolutionDiffs|ClosureMade|ReadMemStats|AllocsPerRun|NumGoroutine|SetGCPercent|SetMemoryLimit|GOMAXPROCS|FreeOSMemory|` +
	`Setenv|Unsetenv|Chdir|ForgetLoads|WrittenLoads|WitnessLoads|LoadAlone|lastCode|lastOn|hostStats|libReads|Loads|Since)$`)

// Setters is each test of the package in dir.
func Setters(dir string) (map[string]*Setting, error) {
	files, _ := filepath.Glob(filepath.Join(dir, "*.go")) // its own code too, whose variables a test of the package sets by their bare name
	sort.Strings(files)
	set := token.NewFileSet()
	funcs, vars := map[string]*ast.FuncDecl{}, map[string]bool{}
	for _, f := range files {
		a, err := parser.ParseFile(set, f, nil, 0)
		if err != nil {
			return nil, err
		}
		for _, d := range a.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Body != nil && strings.HasSuffix(f, "_test.go") {
					funcs[d.Name.Name] = d
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					if v, ok := s.(*ast.ValueSpec); ok && d.Tok == token.VAR {
						for _, n := range v.Names {
							vars[n.Name] = true
						}
					}
				}
			}
		}
	}
	type found struct {
		why   string
		calls map[string]bool
		gate  token.Pos
		asks  bool // its faults stand in `if planted.Due(t) { … }`
		says  string
	}
	// a helper that asks first, `if !planted.DueAt(t, 1) { return }`: of its caller's file, as the caller's planted.Beside asks, so where the fault it is given is not due the call does nothing
	asks := map[string]bool{}
	for n, d := range funcs {
		for _, s := range d.Body.List {
			if e, ok := s.(*ast.ExprStmt); ok && called(e.X) == "t.Helper" {
				continue
			}
			if i, ok := s.(*ast.IfStmt); ok && i.Else == nil && len(i.Body.List) > 0 {
				u, not := i.Cond.(*ast.UnaryExpr)
				_, ret := i.Body.List[len(i.Body.List)-1].(*ast.ReturnStmt)
				asks[n] = not && ret && u.Op == token.NOT && called(u.X) == "planted.DueAt"
			}
			break
		}
	}
	look := func(d *ast.FuncDecl) found {
		f := found{calls: map[string]bool{}, gate: token.Pos(1 << 60)}
		locals := map[string]bool{}
		ast.Inspect(d, func(n ast.Node) bool { // a name bound in the function is its own, whatever the package's is
			switch x := n.(type) {
			case *ast.AssignStmt:
				if x.Tok == token.DEFINE {
					for _, l := range x.Lhs {
						if i, ok := l.(*ast.Ident); ok {
							locals[i.Name] = true
						}
					}
				}
			case *ast.Field:
				for _, i := range x.Names {
					locals[i.Name] = true
				}
			case *ast.ValueSpec:
				for _, i := range x.Names {
					locals[i.Name] = true
				}
			case *ast.RangeStmt:
				for _, e := range []ast.Expr{x.Key, x.Value} {
					if i, ok := e.(*ast.Ident); ok {
						locals[i.Name] = true
					}
				}
			}
			return true
		})
		// the gate: `if !planted.Due(t) { …; return }`, a statement of the function's own body
		for _, s := range d.Body.List {
			i, ok := s.(*ast.IfStmt)
			if !ok || i.Else != nil || len(i.Body.List) == 0 {
				continue
			}
			u, ok := i.Cond.(*ast.UnaryExpr)
			_, ret := i.Body.List[len(i.Body.List)-1].(*ast.ReturnStmt)
			if ok && ret && u.Op == token.NOT && called(u.X) == "planted.Due" {
				f.gate = i.Pos()
				break
			}
		}
		say := func(p token.Pos, why string) {
			if p < f.gate && f.why == "" {
				f.why = why
			}
		}
		global := func(e ast.Expr) string {
			for {
				switch x := e.(type) {
				case *ast.IndexExpr:
					e = x.X
				case *ast.ParenExpr:
					e = x.X
				case *ast.StarExpr:
					return "a variable by its address" // `*p = true`, a fault's switch in a table of them
				case *ast.SelectorExpr:
					if i, ok := x.X.(*ast.Ident); ok && !locals[i.Name] && !vars[i.Name] {
						return i.Name + "." + x.Sel.Name // a package's
					}
					e = x.X
				case *ast.Ident:
					if x.Name != "_" && !locals[x.Name] && (vars[x.Name] || ast.IsExported(x.Name) || strings.HasPrefix(x.Name, "plant")) {
						return x.Name
					}
					return ""
				default:
					return ""
				}
			}
		}
		ast.Inspect(d.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.IfStmt:
				if called(x.Cond) == "planted.Due" && x.Else == nil { // `if planted.Due(t) { … }`: run where the test runs alone
					f.asks = true
					return false
				}
			case *ast.AssignStmt:
				if x.Tok != token.DEFINE {
					for _, l := range x.Lhs {
						if g := global(l); g != "" {
							say(x.Pos(), g)
						}
					}
				}
			case *ast.IncDecStmt:
				if g := global(x.X); g != "" {
					say(x.Pos(), g)
				}
			case *ast.UnaryExpr:
				if x.Op == token.AND {
					if s, ok := x.X.(*ast.SelectorExpr); ok {
						if g := global(s); strings.Contains(g, ".") {
							say(x.Pos(), "&"+g)
						}
					}
					if i, ok := x.X.(*ast.Ident); ok && !locals[i.Name] && (vars[i.Name] || strings.HasPrefix(strings.ToLower(i.Name), "plant")) {
						say(x.Pos(), "&"+i.Name)
					}
				}
			case *ast.CallExpr:
				if d, ok := x.Fun.(*ast.SelectorExpr); ok && d.Sel.Name == "Do" {
					return false // sync.Once's: set once, before any reader goes on
				}
				c := called(x)
				if asks[c] && strings.HasPrefix(d.Name.Name, "Test") { // of a test itself: called by a helper in another file it would ask about that file
					f.asks = true
					return false
				} else if asks[c] {
					say(x.Pos(), c)
				}
				if c == "t.Parallel" || c == "planted.Beside" {
					f.says = c[strings.Index(c, ".")+1:]
				}
				if strings.Contains(c, ".Plant") {
					say(x.Pos(), c)
				}
			case *ast.Ident:
				if reads.MatchString(x.Name) && !locals[x.Name] {
					say(x.Pos(), x.Name)
				}
				if x.Pos() < f.gate && x.Name != d.Name.Name && !locals[x.Name] {
					f.calls[x.Name] = true
				}
			}
			return true
		})
		return f
	}
	all := map[string]found{}
	for n, d := range funcs {
		all[n] = look(d)
	}
	if r, ok := all["run"]; ok && (strings.HasSuffix(filepath.ToSlash(dir), "cmd/gen") || strings.HasSuffix(filepath.ToSlash(dir), "cmd/build")) {
		r.why, r.calls = "", map[string]bool{} // reads what a test that runs alone sets, and keeps the last code under a lock
		all["run"] = r
	}
	for grew := true; grew; {
		grew = false
		for n, f := range all {
			if f.why != "" {
				continue
			}
			for c := range f.calls {
				if g, ok := all[c]; ok && g.why != "" && !strings.HasPrefix(c, "Test") {
					f.why, grew = c+": "+g.why, true
					all[n] = f
					break
				}
			}
		}
	}
	out := map[string]*Setting{}
	for n, f := range all {
		if strings.HasPrefix(n, "Test") && n != "TestMain" {
			out[n] = &Setting{Sets: f.why != "", Gated: f.asks || f.gate < token.Pos(1<<60), Why: f.why, Says: f.says}
		}
	}
	return out, nil
}

// called is a call's function as written, `planted.Due`.
func called(e ast.Expr) string {
	c, ok := e.(*ast.CallExpr)
	if !ok {
		return ""
	}
	switch x := c.Fun.(type) {
	case *ast.SelectorExpr:
		if i, ok := x.X.(*ast.Ident); ok {
			return i.Name + "." + x.Sel.Name
		}
	case *ast.Ident:
		return x.Name
	}
	return ""
}
