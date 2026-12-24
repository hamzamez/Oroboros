package build

import (
	"errors"
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// api checks a folder's package and says what it exports, against the same written in Go: a package of interfaces and structs, one of generic
// functions, and one with two type errors, where the errors are said, the status is 1 and what was found is written still.
func TestApiSaysWhatAPackageExports(t *testing.T) {
	t.Parallel()
	run := gosrc(t, "api")
	bad := t.TempDir()
	text := "package bad\n\nimport \"errors\"\n\ntype T[P any] struct{ V P }\n\nfunc (t *T[P]) Get() P { return t.V }\n\ntype A = T[int]\n\n" +
		"const C = 1 << 40\n\nvar E error = errors.New(1)\n\nfunc F() int { return \"\" }\n"
	if err := os.WriteFile(filepath.Join(bad, "bad.go"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(runtime.GOROOT(), "src")
	for _, dir := range []string{filepath.Join(root, "go", "build", "constraint"), filepath.Join(root, "slices"), bad} {
		wantOut, wantErr := apiByHand(t, dir)
		out, errs, code := run("", dir)
		same(t, dir, out, wantOut)
		same(t, dir+"'s errors", errs, wantErr)
		if wantOut == "" || (code != 0) != (dir == bad) || (wantErr == "") == (dir == bad) {
			t.Errorf("%s: status %d, %d bytes in Go and errors %q", dir, code, len(wantOut), wantErr)
		}
	}
}

func apiByHand(t *testing.T, dir string) (string, string) {
	t.Helper()
	b, err := build.ImportDir(dir, 0)
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var fs []*ast.File
	for _, n := range b.GoFiles {
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		fs = append(fs, f)
	}
	var out, errs strings.Builder
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil), Error: func(e error) { fmt.Fprintln(&errs, e) }}
	p, _ := conf.Check(b.ImportPath, fset, fs, nil)
	q := types.RelativeTo(p)
	for _, n := range p.Scope().Names() {
		o := p.Scope().Lookup(n)
		if !o.Exported() {
			continue
		}
		if c, ok := o.(*types.Const); ok {
			fmt.Fprintln(&out, types.ObjectString(o, q), "=", c.Val())
		} else {
			fmt.Fprintln(&out, types.ObjectString(o, q))
		}
		if _, ok := o.(*types.TypeName); ok {
			r := o.Type()
			if !types.IsInterface(r) {
				r = types.NewPointer(r)
			}
			for m := range types.NewMethodSet(r).Methods() {
				if m.Obj().Exported() {
					fmt.Fprintln(&out, "   ", types.ObjectString(m.Obj(), q))
				}
			}
		}
	}
	return out.String(), errs.String()
}

// TYPES MADE BY A PROGRAM: a struct with a tag, a named type, a signature, the sizes, 'none of an untyped constant's; a scope's Insert,
// which answers what is there already. The answers are Go's, the same calls beside it.
func TestTypesMadeAreGos(t *testing.T) {
	t.Parallel()
	src := `use go/fmt
use go/hash/maphash
use go/hash/maphash/Hash
use go/go/token
use go/go/types
use go/go/types/Type
use go/go/types/Named
use go/go/types/Signature
use go/go/types/TypeParam
use go/go/types/Hasher
use go/go/types/Object
use go/go/types/Scope
use go/go/types/Package
use go/go/types/Sizes
use go/go/types/Struct
use go/go/types/Var
use go/go/types/TypeAndValue
use go/go/constant/Value
use go
use result

fn size(s, t) { case Sizes.Sizeof(s, t) { 'none -> ignore(fmt.Println("no size")); 'some(n) -> ignore(fmt.Println(n)) } }

export fn main() {
    ts = types.Typ()
    if len(ts) == 26 {
        int = ts[types.intKind]
        str = ts[types.stringKind]
        untyped = ts[types.UntypedInt]
        pkg = types.NewPackage("a/p", "p")
        fields = alloc(array { types.NewField(0, 'some(pkg), "N", int, false), types.NewField(0, 'some(pkg), "s", types.NewSlice(str), false) })
        if types.distinctFields(fields) {
            st = types.NewStruct(fields, array { "json:n" })
            n = types.declareNamed(0, 'some(pkg), "T", st)
            ignore(fmt.Println(Type.String(st), Struct.NumFields(st)))
            ignore(fmt.Println(Type.String(n), types.Identical(Type.Underlying(n), st), types.isNamed(n)))
            case Scope.Insert(Package.Scope(pkg), Named.Obj(n)) { 'none -> ignore(fmt.Println("new")); 'some(o) -> ignore(fmt.Println("there")) }
            case Scope.Insert(Package.Scope(pkg), Named.Obj(n)) { 'none -> ignore(fmt.Println("new")); 'some(o) -> ignore(fmt.Println("there")) }
            sig = types.NewSignatureType('none, array {}, array {}, types.NewTuple(types.NewParam(0, 'none, "x", n)), types.NewTuple(types.NewParam(0, 'none, "", int)), false)
            ignore(fmt.Println(Type.String(sig)))
            case types.SizesFor("gc", "amd64") {
                'none -> ()
                'some(s) -> { size(s, st); size(s, types.NewArray(int, 5)); size(s, untyped) }
            }
        }
    }
}
`
	pkg := types.NewPackage("a/p", "p")
	in, str := types.Typ[types.Int], types.Typ[types.String]
	st := types.NewStruct([]*types.Var{types.NewField(0, pkg, "N", in, false), types.NewField(0, pkg, "s", types.NewSlice(str), false)}, []string{"json:n"})
	n := types.NewNamed(types.NewTypeName(0, pkg, "T", nil), st, nil)
	var want strings.Builder
	fmt.Fprintln(&want, st, st.NumFields())
	fmt.Fprintln(&want, n, types.Identical(n.Underlying(), st), true)
	for range 2 {
		if pkg.Scope().Insert(n.Obj()) == nil {
			fmt.Fprintln(&want, "new")
		} else {
			fmt.Fprintln(&want, "there")
		}
	}
	fmt.Fprintln(&want, types.NewSignatureType(nil, nil, nil, types.NewTuple(types.NewParam(0, nil, "x", n)), types.NewTuple(types.NewParam(0, nil, "", in)), false))
	s := types.SizesFor("gc", "amd64")
	fmt.Fprintf(&want, "%d\n%d\nno size\n", s.Sizeof(st), s.Sizeof(types.NewArray(in, 5)))
	same(t, "types made", typesRun(t, src), strings.Join(strings.Fields(want.String()), " "))
}

// A GENERIC TYPE at its arguments: one that satisfies the constraint, one that does not, whose error is an ArgumentError with its place; a
// hash that agrees with Identical; an expression's constant, and one that is refused.
func TestAGenericTypeIsGos(t *testing.T) {
	t.Parallel()
	src := `use go/fmt
use go/hash/maphash
use go/hash/maphash/Hash
use go/go/token
use go/go/types
use go/go/types/Type
use go/go/types/Named
use go/go/types/Interface
use go/go/types/Func
use go/go/types/TypeAndValue
use go/go/types/Hasher
use go/go/types/Scope
use go/go/types/Object
use go/go/constant/Value
use go/errors
use go/go/types/ArgumentError
use result
use go/go/types/TypeList

fn hash(seed, t) {
    h = Hash.new()
    Hash.SetSeed(h, seed)
    Hasher.Hash(types.newHasher(), h, t)
    Hash.Sum64(h)
}

fn inst(x, l, a) {
    if types.isGeneric(l) {
        case types.Instantiate(x, l, array { a }, true) {
            result.'ok(t) -> ignore(fmt.Println(Type.String(t), Type.String(Type.Underlying(t))))
            result.'err(e) -> case errors.AsType(types.ArgumentError)(e) {
                'some(a) -> ignore(fmt.Println(ArgumentError.Index(a), ArgumentError.Error(a)))
                'none -> ignore(fmt.Println(e))
            }
        }
    }
}

export fn main() {
    ts = types.Typ()
    if len(ts) == 26 {
        int = ts[types.intKind]
        str = ts[types.stringKind]
        pkg = types.NewPackage("a/p", "p")
        // type L[P comparable] []P
        case Scope.Lookup(types.Universe(), "comparable") {
            'none -> ()
            'some(c) -> {
                p = types.declareTypeParam(0, 'some(pkg), "P", Object.Type(c))
                l = types.declareNamed(0, 'some(pkg), "L", types.NewSlice(p))
                ps = alloc(array { p })
                if types.unbound(ps) && TypeList.Len(Named.TypeArgs(l)) == 0 { Named.SetTypeParams(l, ps) }
                x = types.NewContext()
                inst(x, l, int)
                inst(x, l, types.NewSlice(int))
            }
        }
        seed = maphash.MakeSeed()
        ignore(fmt.Println(hash(seed, types.NewSlice(int)) == hash(seed, types.NewSlice(int))))
    }
    case types.Eval(token.NewFileSet(), 'none, 0, "1 << 70 / 3.0") {
        result.'err(e) -> ignore(fmt.Println(e))
        result.'ok(tv) -> case TypeAndValue.Value(tv) { 'none -> (); 'some(v) -> ignore(fmt.Println(case TypeAndValue.Type(tv) { 'some(t) -> Type.String(t); 'none -> "no type" }, Value.String(v))) }
    }
    case types.Eval(token.NewFileSet(), 'none, 0, "\"a\" + 1") {
        result.'err(e) -> ignore(fmt.Println(e))
        result.'ok(tv) -> ignore(fmt.Println("accepted"))
    }
}
`
	pkg := types.NewPackage("a/p", "p")
	in := types.Typ[types.Int]
	p := types.NewTypeParam(types.NewTypeName(0, pkg, "P", nil), types.Universe.Lookup("comparable").Type())
	l := types.NewNamed(types.NewTypeName(0, pkg, "L", nil), types.NewSlice(p), nil)
	l.SetTypeParams([]*types.TypeParam{p})
	var want strings.Builder
	for _, a := range []types.Type{in, types.NewSlice(in)} {
		r, err := types.Instantiate(nil, l, []types.Type{a}, true)
		if e, ok := errors.AsType[*types.ArgumentError](err); ok {
			fmt.Fprintln(&want, e.Index, e.Error())
		} else {
			fmt.Fprintln(&want, r, r.Underlying())
		}
	}
	fmt.Fprintln(&want, true)
	tv, err := types.Eval(token.NewFileSet(), nil, 0, "1 << 70 / 3.0")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprintln(&want, tv.Type, tv.Value)
	_, err = types.Eval(token.NewFileSet(), nil, 0, "\"a\" + 1")
	fmt.Fprintln(&want, err)
	same(t, "a generic type", typesRun(t, src), strings.Join(strings.Fields(want.String()), " "))
}

// INFO is what a checked file's names and expressions are: every identifier's object, defined or used, every expression's type, value and whether it
// has an address, in a walk's order; then a promoted field and method, the method a value lacks and its pointer has, a sequence of methods, and two
// types written into a buffer.
func TestInfoIsGos(t *testing.T) {
	t.Parallel()
	src := `use go
use result
use go/fmt
use go/bytes
use go/bytes/Buffer
use go/go/token
use go/go/parser
use go/go/ast
use go/go/ast/Ident
use go/go/ast/CallExpr
use go/go/ast/File
use go/go/types
use go/go/types/Config
use go/go/types/Checker
use go/go/types/Info
use go/go/types/Type
use go/go/types/TypeAndValue
use go/go/types/Object
use go/go/types/TypeName
use go/go/types/Package
use go/go/types/Scope
use go/go/types/Selection
use go/go/types/Named
use go/go/types/Func
use go/go/types/Var
use go/go/types/Alias
use go/go/types/Interface
use go/go/constant/Value

fn walk(info, f) {
    ignore(ast.Preorder(f, fn(n) {
        case go.as(ast.Node, ast.Ident)(n) {
            'some(id) -> {
                case Info.Defs(info, id) { 'some(o) -> ignore(fmt.Println("def", types.ObjectString(o, fn(p) { "" }))); 'none -> () }
                case Info.Uses(info, id) { 'some(o) -> ignore(fmt.Println("use", types.ObjectString(o, fn(p) { "" }))); 'none -> () }
            }
            'none -> case go.as(ast.Node, ast.Expr)(n) {
                'none -> ()
                'some(e) -> case Info.Types(info, e) {
                    'none -> ()
                    'some(tv) -> ignore(fmt.Println(types.ExprString(e), case TypeAndValue.Type(tv) { 'some(t) -> types.TypeString(t, fn(p) { "" }); 'none -> "no type" },
                        case TypeAndValue.Value(tv) { 'some(v) -> Value.String(v); 'none -> "-" }, TypeAndValue.Addressable(tv)))
                }
            }
        }
        true
    }))
}

fn shape(t) {
    buf = bytes.NewBufferString("")
    types.WriteType(buf, t, fn(p) { "" })
    ignore(fmt.Println(Buffer.String(buf)))
}

fn look(p, name) {
    case Scope.Lookup(Package.Scope(p), name) { 'some(o) -> Object.Type(o); 'none -> types.Unalias(types.NewTuple()) }
}

export fn main() {
    fset = token.NewFileSet()
    (t, e) = parser.ParseFile(fset, "a.go", "package p\ntype S struct{ E; b []int }\ntype E struct{ a int }\nfunc (e *E) M() int { return e.a }\ntype I interface{ M() int }\nconst K = 3 * 4\nfunc f(s *S) int { s.b[0] = K; return s.a + s.M() }\n", parser.SkipObjectResolution)
    ignore(e)
    case t {
        'none -> ()
        'some(f) -> {
            info = types.newInfo()
            pkg = types.NewPackage("p", "p")
            ck = types.NewChecker(types.newConfig(), fset, pkg, info)
            case Checker.Files(ck, array { f }) { result.'ok(u) -> ignore(fmt.Println("ok")); result.'err(x) -> ignore(fmt.Println(x)) }
            walk(info, f)
            s = look(pkg, "S")
            i = look(pkg, "I")
            (o, path, ind) = types.LookupFieldOrMethod(s, true, 'some(pkg), "a")
            case o { 'some(v) -> ignore(fmt.Println(Object.String(v), len(path), ind)); 'none -> ignore(fmt.Println("none", len(path), ind)) }
            case types.LookupSelection(s, true, 'some(pkg), "M") { 'some(x) -> ignore(fmt.Println(types.SelectionString(x, fn(p) { "" }))); 'none -> ignore(fmt.Println("none")) }
            case go.as(types.Type, types.Interface)(Type.Underlying(i)) {
                'none -> ()
                'some(it) -> {
                    (m, wrong) = types.MissingMethod(s, it, true)
                    case m { 'some(x) -> ignore(fmt.Println(Func.Name(x), wrong)); 'none -> ignore(fmt.Println("none", wrong)) }
                    ignore(fmt.Println(types.Implements(s, it), types.Implements(types.NewPointer(s), it)))
                    ignore(Interface.Methods(it, fn(x) { ignore(fmt.Println(Func.FullName(x))); true }))
                }
            }
            shape(types.NewMap(s, types.NewChan(types.RecvOnly, i)))
            shape(types.NewInterfaceType(array { }, array { i }))
        }
    }
}
`
	bare := func(*types.Package) string { return "" }
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.go", "package p\ntype S struct{ E; b []int }\ntype E struct{ a int }\nfunc (e *E) M() int { return e.a }\ntype I interface{ M() int }\nconst K = 3 * 4\nfunc f(s *S) int { s.b[0] = K; return s.a + s.M() }\n", parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	pkg := types.NewPackage("p", "p")
	if err := types.NewChecker(new(types.Config), fset, pkg, info).Files([]*ast.File{f}); err != nil {
		t.Fatal(err)
	}
	var want strings.Builder
	fmt.Fprintln(&want, "ok")
	for n := range ast.Preorder(f) {
		if id, ok := n.(*ast.Ident); ok {
			if o := info.Defs[id]; o != nil {
				fmt.Fprintln(&want, "def", types.ObjectString(o, bare))
			}
			if o := info.Uses[id]; o != nil {
				fmt.Fprintln(&want, "use", types.ObjectString(o, bare))
			}
		} else if e, ok := n.(ast.Expr); ok {
			if tv, ok := info.Types[e]; ok {
				v := "-"
				if tv.Value != nil {
					v = tv.Value.String()
				}
				fmt.Fprintln(&want, types.ExprString(e), types.TypeString(tv.Type, bare), v, tv.Addressable())
			}
		}
	}
	s, i := pkg.Scope().Lookup("S").Type(), pkg.Scope().Lookup("I").Type()
	o, path, ind := types.LookupFieldOrMethod(s, true, pkg, "a")
	fmt.Fprintln(&want, o, len(path), ind)
	x, _ := types.LookupSelection(s, true, pkg, "M")
	fmt.Fprintln(&want, types.SelectionString(&x, bare))
	it := i.Underlying().(*types.Interface)
	m, wrong := types.MissingMethod(s, it, true)
	fmt.Fprintln(&want, m.Name(), wrong)
	fmt.Fprintln(&want, types.Implements(s, it), types.Implements(types.NewPointer(s), it))
	for m := range it.Methods() {
		fmt.Fprintln(&want, m.FullName())
	}
	fmt.Fprintln(&want, types.TypeString(types.NewMap(s, types.NewChan(types.RecvOnly, i)), bare))
	fmt.Fprintln(&want, types.TypeString(types.NewInterfaceType(nil, []types.Type{i}), bare))
	same(t, "Info", typesRun(t, src), strings.Join(strings.Fields(want.String()), " "))
}

// WHERE GO PANICS the program is refused, and with the question asked first it is not.
func TestWhereGoTypesPanicsIsRefused(t *testing.T) {
	t.Parallel()
	const head = "use go/fmt\nuse go/go/types\nuse go/go/types/Type\nuse go/go/types/tupleType\nuse go/go/types/Struct\nuse go/go/types/Signature\nuse go/go/types/Var\n" +
		"export fn main() {\n    ts = types.Typ()\n    if len(ts) == 26 {\n        t = ts[2]\n        v = types.NewParam(0, 'none, \"x\", t)\n        %s\n    }\n}\n"
	asks, want := "", ""
	for _, c := range []struct{ body, says, asked, answer string }{
		{"ignore(types.declareNamed(0, 'none, \"A\", t))", "isNamed", "if !types.isNamed(t) { ignore(fmt.Println(Type.String(types.declareNamed(0, 'none, \"A\", t)))) } else { ignore(fmt.Println(\"a name\")) }", "A "},
		{"ignore(types.NewUnion(array {}))", "0 < len(terms)", "ignore(fmt.Println(Type.String(types.NewUnion(array { types.NewTerm(true, t) }))))", "~int "},
		{"ignore(tupleType.At(types.NewTuple(v), 1))", "", "q = types.NewTuple(v)\n        if tupleType.Len(q) > 1 { ignore(tupleType.At(q, 1)) } else { ignore(fmt.Println(\"one\")) }", "one "},
		{"ignore(types.NewSignature('none, types.NewTuple(v), types.NewTuple(v), true))", "endsInSlice", "p = types.NewTuple(v)\n        if types.endsInSlice(p) { ignore(types.NewSignature('none, p, p, true)) } else { ignore(fmt.Println(\"no slice\")) }", "no slice "},
		{"ignore(types.NewStruct(array { v, v }, array {}))", "distinctFields", "vs = alloc(array { v, v })\n        if types.distinctFields(vs) { ignore(types.NewStruct(vs, array {})) } else { ignore(fmt.Println(\"twice\")) }", "twice "},
	} {
		asks, want = asks+c.asked+"\n        ", want+c.answer
		dir := t.TempDir()
		f := filepath.Join(dir, "p.oro")
		if err := os.WriteFile(f, []byte(fmt.Sprintf(head, c.body)), 0o644); err != nil {
			t.Fatal(err)
		}
		err := run("../../targets", f, "go", filepath.Join(dir, "p.exe"), "../../lib", false, false, "")
		if err == nil || !strings.Contains(err.Error(), c.says) || !(strings.Contains(err.Error(), "does not follow") || strings.Contains(err.Error(), "requires")) {
			t.Errorf("%s: %v", c.body, err)
		}
	}
	if got := typesRun(t, fmt.Sprintf(head, asks)); got != strings.TrimSpace(want) {
		t.Errorf("asked first: %q, not %q", got, want)
	}
}

// typesRun is a program's output, each run of white space one space.
func typesRun(t *testing.T, src string) string {
	t.Helper()
	out, err := runOnMayFail(t, src, "go")
	if err != nil {
		t.Fatal(err)
	}
	return out
}
