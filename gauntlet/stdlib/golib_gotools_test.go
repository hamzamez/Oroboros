package stdlib

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// goTool is a hand file of go/… and what the check against the survey does not decide of it. A syntax tree and a type are read by the
// projections of Go's structs, and the survey generates a struct's literal and not its projections: those names, which `lacks` lists by
// module, are typed by Go's own compiler instead (TestGoToolsTemplatesAreGos), as every template of these files is.
type goTool struct {
	file, pkg, modules string
	// own is the modules the survey declares nothing in, a file's own abbreviations and interfaces among them
	own string
	// lacks: a module, `.` the package's own, and the names in it the survey does not generate
	lacks []string
	// walls: a name the host exports and the file does not declare, each said in the file's header
	walls []string
	// differs: a name whose declaration is not the survey's, and why
	differs map[string]string
}

var goTools = []goTool{
	{file: "go/token.oro", pkg: "go/go/token",
		modules: ". Token Pos Position FileSet File",
		lacks: []string{
			". PositionOf",
			"FileSet Iterate Write",
			"Position Column Filename Line Offset",
		},
		differs: map[string]string{
			"Position.IsValid": "the method is the pointer's, and the declaration takes the struct, whose address the template takes",
		},
	},
	{file: "go/ast.oro", pkg: "go/go/ast",
		modules: ". Comment CommentGroup Field FieldList File BadExpr Ident Ellipsis BasicLit FuncLit CompositeLit ParenExpr SelectorExpr IndexExpr IndexListExpr SliceExpr TypeAssertExpr CallExpr StarExpr UnaryExpr BinaryExpr KeyValueExpr ArrayType StructType FuncType InterfaceType MapType ChanType BadStmt DeclStmt EmptyStmt LabeledStmt ExprStmt SendStmt IncDecStmt AssignStmt GoStmt DeferStmt ReturnStmt BranchStmt BlockStmt IfStmt CaseClause SwitchStmt TypeSwitchStmt CommClause SelectStmt ForStmt RangeStmt ImportSpec ValueSpec TypeSpec BadDecl GenDecl FuncDecl Object Scope Package ObjKind CommentMap Directive DirectiveArg Files Objects",
		own:     "Files Objects",
		lacks: []string{
			". Fprint FprintNotNil Inspect PreorderStack Print",
			"ArrayType Elt Lbrack Len",
			"AssignStmt Lhs Rhs Tok TokPos",
			"BadDecl From To",
			"BadExpr From To",
			"BadStmt From To",
			"BasicLit Kind Value ValueEnd ValuePos",
			"BinaryExpr Op OpPos X Y",
			"BlockStmt Lbrace List Rbrace",
			"BranchStmt Label Tok TokPos",
			"CallExpr Args Ellipsis Fun Lparen Rparen",
			"CaseClause Body Case Colon List",
			"ChanType Arrow Begin Dir Value",
			"CommClause Body Case Colon Comm",
			"Comment Slash Text",
			"CommentGroup List",
			"CommentMap At",
			"CompositeLit Elts Incomplete Lbrace Rbrace Type",
			"DeclStmt Decl",
			"DeferStmt Call Defer",
			"Directive Args ArgsPos Name Slash Tool",
			"DirectiveArg Arg Pos",
			"Ellipsis Ellipsis Elt",
			"EmptyStmt Implicit Semicolon",
			"ExprStmt X",
			"Field Comment Doc Names Tag Type",
			"FieldList Closing List Opening",
			"File Comments Decls Doc FileEnd FileStart GoVersion Imports Name Package Scope Unresolved",
			"Files At Names",
			"ForStmt Body Cond For Init Post",
			"FuncDecl Body Doc Name Recv Type",
			"FuncLit Body Type",
			"FuncType Func Params Results TypeParams",
			"GenDecl Doc Lparen Rparen Specs Tok TokPos",
			"GoStmt Call Go",
			"Ident Name NamePos Obj SetName",
			"IfStmt Body Cond Else If Init",
			"ImportSpec Comment Doc EndPos Name Path",
			"IncDecStmt Tok TokPos X",
			"IndexExpr Index Lbrack Rbrack X",
			"IndexListExpr Indices Lbrack Rbrack X",
			"InterfaceType Incomplete Interface Methods",
			"KeyValueExpr Colon Key Value",
			"LabeledStmt Colon Label Stmt",
			"MapType Key Map Value",
			"Object Data Decl Kind Name Type",
			"Objects At Names",
			"Package Files Imports Name Scope",
			"ParenExpr Lparen Rparen X",
			"RangeStmt Body For Key Range Tok TokPos Value X",
			"ReturnStmt Results Return",
			"Scope Objects Outer",
			"SelectStmt Body Select",
			"SelectorExpr Sel X",
			"SendStmt Arrow Chan Value",
			"SliceExpr High Lbrack Low Max Rbrack Slice3 X",
			"StarExpr Star X",
			"StructType Fields Incomplete Struct",
			"SwitchStmt Body Init Switch Tag",
			"TypeAssertExpr Lparen Rparen Type X",
			"TypeSpec Assign Comment Doc Name Type TypeParams",
			"TypeSwitchStmt Assign Body Init Switch",
			"UnaryExpr Op OpPos X",
			"ValueSpec Comment Doc Names Type Values",
		},
		walls: []string{"Walk", "NotNilFilter"},
		differs: map[string]string{
			"set Filter":          "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"FilterDecl":          "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"FilterFile":          "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"FilterPackage":       "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"Directive.ParseArgs": "the method is the pointer's, and the declaration takes the struct, whose address the template takes",
			"Directive.Pos":       "the method is the pointer's, and the declaration takes the struct, whose address the template takes",
			"Directive.End":       "the method is the pointer's, and the declaration takes the struct, whose address the template takes",
		},
	},
	{file: "go/parser.oro", pkg: "go/go/parser",
		modules: ". Packages",
		own:     "Packages",
		lacks: []string{
			". ParseDir ParseExprFrom ParseFile ParsePath",
			"Packages At Names",
		},
	},
	{file: "go/scanner.oro", pkg: "go/go/scanner",
		modules: ". Scanner Error ErrorList ErrorListVar",
		own:     "ErrorListVar",
		lacks: []string{
			". ErrorListOf ErrorOf",
			"Error Msg Pos",
			"ErrorList At",
			"ErrorListVar Add Get New RemoveMultiples Reset",
			"Scanner ErrorCount",
		},
		walls: []string{"ErrorList.Add", "ErrorList.RemoveMultiples", "ErrorList.Reset"},
		differs: map[string]string{
			"Scanner.Init": "a scanner made and begun in one act, at no error handler, which the scanner would keep",
		},
	},
	{file: "go/format.oro", pkg: "go/go/format",
		modules: ".",
		lacks: []string{
			". Node",
		},
	},
	{file: "go/printer.oro", pkg: "go/go/printer",
		modules: ". Config CommentedNode",
		own:     ".",
		lacks: []string{
			". CommentedNodeOf ConfigOf Fprint",
			"CommentedNode Comments Node",
			"Config Fprint Indent Mode Tabwidth",
		},
	},
	{file: "go/constant.oro", pkg: "go/go/constant",
		modules: ". Kind Value",
		own:     "Value",
		lacks: []string{
			". BoolKind IntKind Make StringKind Val",
			"Value ExactString Kind String",
		},
	},
	{file: "go/build/constraint.oro", pkg: "go/go/build/constraint",
		modules: ". Expr AndExpr OrExpr NotExpr TagExpr SyntaxError",
		own:     "Expr",
		lacks: []string{
			"AndExpr Eval X Y",
			"Expr Eval String",
			"NotExpr Eval X",
			"OrExpr Eval X Y",
			"SyntaxError Err Offset",
			"TagExpr Eval Tag",
		},
	},
	{file: "go/build.oro", pkg: "go/go/build",
		modules: ". Context Package Places Directive MultiplePackageError NoGoError",
		own:     "Places",
		lacks: []string{
			". DefaultContext",
			"Context BuildTags CgoEnabled Compiler Dir GOARCH GOOS GOPATH GOROOT InstallSuffix ReleaseTags SetBuildTags SetCgoEnabled SetCompiler SetDir SetGOARCH SetGOOS SetGOPATH SetGOROOT SetInstallSuffix SetUseAllFiles ToolTags UseAllFiles",
			"Directive Pos Text",
			"MultiplePackageError Dir Files Packages",
			"NoGoError Dir",
			"Package AllTags BinDir BinaryOnly CFiles CXXFiles CgoCFLAGS CgoCPPFLAGS CgoCXXFLAGS CgoFFLAGS CgoFiles CgoLDFLAGS CgoPkgConfig ConflictDir Dir Directives Doc EmbedPatternPos EmbedPatterns FFiles GoFiles Goroot HFiles IgnoredGoFiles IgnoredOtherFiles ImportComment ImportPath ImportPos Imports InvalidGoFiles MFiles Name PkgObj PkgRoot PkgTargetRoot Root SFiles SrcRoot SwigCXXFiles SwigFiles SysoFiles TestDirectives TestEmbedPatternPos TestEmbedPatterns TestGoFiles TestImportPos TestImports XTestDirectives XTestEmbedPatternPos XTestEmbedPatterns XTestGoFiles XTestImportPos XTestImports",
			"Places At",
		},
	},
	{file: "go/doc/comment.oro", pkg: "go/go/doc/comment",
		modules: ". Parser Printer Doc Code Heading Paragraph List ListItem Plain Italic Link DocLink LinkDef",
		own:     "Italic Plain",
		lacks: []string{
			". NewParser NewPrinter",
			"Code Text",
			"Doc Content Links",
			"DocLink ImportPath Name Recv Text",
			"Heading Text",
			"Italic Value",
			"Link Auto Text URL",
			"LinkDef Text URL Used",
			"List ForceBlankBefore ForceBlankBetween Items",
			"ListItem Content Number",
			"Paragraph Text",
			"Parser SetWord",
			"Plain Value",
			"Printer DocLinkBaseURL HeadingLevel SetDocLinkBaseURL SetHeadingLevel SetTextCodePrefix SetTextPrefix SetTextWidth TextCodePrefix TextPrefix TextWidth",
		},
	},
	{file: "go/doc.oro", pkg: "go/go/doc",
		modules: ". Package Notes Value Type Func Example Note",
		own:     "Notes",
		lacks: []string{
			". NewFromFiles ToHTML",
			"Example Code Comments Doc EmptyOutput Name Order Output Play Suffix Unordered",
			"Func Decl Doc Examples Level Name Orig Recv",
			"Note Body End Pos UID",
			"Notes At Names",
			"Package Bugs Consts Doc Examples Filenames Funcs ImportPath Imports Name Notes Types Vars",
			"Type Consts Decl Doc Examples Funcs Methods Name Vars",
			"Value Decl Doc Names",
		},
		differs: map[string]string{
			"set Filter":     "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"Package.Filter": "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"Examples":       "a variadic function of another package's type, which goToHand does not read",
		},
	},
	{file: "go/types.oro", pkg: "go/go/types",
		modules: ". Type Basic ArrayType Slice Pointer MapType Chan Struct TupleType Signature Interface Named Alias TypeParam Union Term TypeList TypeParamList Object Builtin Const Func Label Nil PkgName TypeName Var VarKind Scope Package Selection MethodSet Config Checker Importer ImporterFrom Info Initializer Instance TypeAndValue Error ArgumentError Sizes StdSizes Hasher HasherIgnoreTags",
		own:     "ArrayType Importer ImporterFrom MapType Object Sizes TupleType Type",
		lacks: []string{
			". BoolKind DeclareAlias DeclareNamed DeclareTypeParam DefPredeclaredTestFuncs DistinctFields DistinctMethods EndsInSlice IntKind IsGeneric IsNamed NewConfig NewHasher NewHasherIgnoreTags NewInfo StdSizesOf StringKind Unbound",
			"ArgumentError Err Index",
			"ArrayType Elem Len String Underlying",
			"Config CheckAll DisableUnusedImportCheck FakeImportC GoVersion IgnoreFuncBodies Importer SetContext SetDisableUnusedImportCheck SetFakeImportC SetGoVersion SetIgnoreFuncBodies SetImporter SetSizes Sizes",
			"Error Fset Msg Pos Soft",
			"Importer Import",
			"ImporterFrom Import ImportFrom",
			"Info Defs FileVersions Implicits InitOrder Instances Scopes Selections Types Uses",
			"Initializer Lhs Rhs",
			"Instance Type TypeArgs",
			"MapType Elem Key String Underlying",
			"Named Takes",
			"Object Exported Id Name Parent Pkg Pos String Type",
			"Sizes Alignof Offsetsof Sizeof",
			"TupleType At Len String Underlying",
			"Type String Underlying",
			"TypeAndValue Type Value",
		},
		walls: []string{"RelativeTo"},
		differs: map[string]string{
			"MethodSet.Methods":         "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"TupleType.Variables":       "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"Union.Terms":               "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"Scope.Children":            "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"Struct.Fields":             "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"Interface.Methods":         "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"Interface.EmbeddedTypes":   "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"Interface.ExplicitMethods": "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"TypeList.Types":            "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"Named.Methods":             "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"TypeParamList.TypeParams":  "a method that answers a sequence: seqs_test.go's agreeSeq reads the functions that do and no method, so TestGoToolsTemplatesAreGos alone types it",
			"Scope.Innermost":           "the template converts by token.Pos and names nothing of go/types, so it imports go/token alone, where the survey imports the method's package",
			"Scope.Contains":            "the template converts by token.Pos and names nothing of go/types, so it imports go/token alone, where the survey imports the method's package",
			"Scope.LookupParent":        "the template converts by token.Pos and names nothing of go/types, so it imports go/token alone, where the survey imports the method's package",
			"ObjectString":              "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"SelectionString":           "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"TypeString":                "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"WriteType":                 "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"WriteSignature":            "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"set Qualifier":             "Go's named function type with no Option in it, which the survey spells as an opaque type and the check reads no claim of (claim_test.go's namedClaim)",
			"StdSizes.Sizeof":           "Go panics of a type with no size: the template recovers, and its second result is the 'none",
			"StdSizes.Alignof":          "Go panics of a type with no size: the template recovers, and its second result is the 'none",
			"StdSizes.Offsetsof":        "Go panics of a type with no size: the template recovers, and its second result is the 'none",
			"LookupSelection":           "Go answers the struct Selection, whose methods are its pointer's: the template takes its address, as Info.Selections holds it",
			"VarKind.String":            "a named integer is its integer here, and the template converts it",
		},
	},
	{file: "go/importer.oro", pkg: "go/go/importer",
		modules: ".",
		differs: map[string]string{
			"For":         "declared at no lookup, a function the importer would keep",
			"ForCompiler": "declared at no lookup, a function the importer would keep",
		},
	},
}

func init() {
	for _, g := range goTools {
		listed, skip := []string{}, map[string]string{}
		why := "a projection of a struct, a literal, or a function over `any` or a function: the survey generates none, and TestGoToolsTemplatesAreGos types it"
		for _, m := range subs(g.pkg, g.modules) {
			if g.isOwn(m) {
				skip[m] = "the survey declares nothing in it; TestGoToolsTemplatesAreGos types its templates"
				continue
			}
			if g.different(m) != "" {
				skip[m] = "a difference justified in goTools, checked by TestGoToolsDifferences"
				continue
			}
			listed = append(listed, m)
		}
		for n := range g.lack() {
			if i := strings.LastIndex(n, "."); skip[n[:i]] == "" {
				skip[n] = why
			}
		}
		handDeclared = append(handDeclared, handEntry{host: "go", dir: "targets/go", generated: g.file, modules: listed, partial: true, exempt: skip})
	}
}

func (g goTool) isOwn(module string) bool {
	for _, m := range subs(g.pkg, g.own) {
		if m == module {
			return true
		}
	}
	return false
}

// different is the names of a module that differ from the survey's.
func (g goTool) different(module string) string {
	var out []string
	for n := range g.differs {
		if i := strings.LastIndex(n, "."); qualified(g.pkg, n[:max(i, 0)]) == module {
			out = append(out, n)
		}
	}
	return strings.Join(out, " ")
}

func qualified(pkg, module string) string {
	if module == "" || module == "." {
		return pkg
	}
	return pkg + "/" + module
}

func (g goTool) lack() map[string]bool {
	out := map[string]bool{}
	for _, l := range g.lacks {
		f := strings.Fields(l)
		for _, n := range f[1:] {
			out[qualified(g.pkg, f[0])+"."+n] = true
		}
	}
	return out
}

// subs is a package's modules, `.` its own and each other name a type's companion.
func subs(pkg, names string) (out []string) {
	for _, n := range strings.Fields(names) {
		out = append(out, qualified(pkg, n))
	}
	return out
}

// goToolsErrors is what the survey says of a file's modules, each error named by its module and name.
func (g goTool) errors(t *testing.T, handTg *emit.Target) map[string]string {
	hostTg, err := emit.LoadTarget(filepath.Join(surveyOf(t, "go").runs[0].emit, filepath.FromSlash(g.file)))
	if err != nil {
		t.Fatal(err)
	}
	h := handEntry{host: "go", dir: "targets/go", generated: g.file}
	out := map[string]string{}
	for _, module := range subs(g.pkg, g.modules) {
		host, hand := modulePrims(hostTg, module), modulePrims(handTg, module)
		if own := g.isOwn(module); own != (len(host) == 0) {
			t.Errorf("OWN %s %s: said to be the file's own %v, and the survey declares %d names in it", g.file, strings.TrimPrefix(strings.TrimPrefix(module, g.pkg), "/"), own, len(host))
		} else if own {
			continue
		}
		errs := h.judgeSpreads(hostTg.Word, module, hand, host, realization(handTg),
			agreeAll(hostTg.Word, hand, host, realization(handTg), realizationOver(hostTg, handTg), hostTg))
		errs = append(errs, aliasesAgree(hostTg.Word, handTg, module)...)
		for _, e := range errs {
			s := strings.TrimPrefix(e.Error(), "set ")
			name := s[:strings.IndexAny(s, ": ")]
			if strings.HasPrefix(e.Error(), "set ") {
				name = "set " + name
			}
			out[module+"."+name] = e.Error()
		}
	}
	return out
}

// EACH DIFFERENCE FROM THE SURVEY IS NAMED: what the host exports and a file lacks is a wall it says, and what it declares otherwise is
// justified here. Nothing is left over on either side.
func TestGoToolsDifferences(t *testing.T) {
	handTg, err := emit.LoadTarget(filepath.Join(root, "targets/go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range goTools {
		found := g.errors(t, handTg)
		want := g.lack()
		for _, n := range g.walls {
			i := strings.LastIndex(n, ".")
			want[qualified(g.pkg, n[:max(i, 0)])+"."+n[i+1:]] = true
		}
		for n := range g.differs {
			i := strings.LastIndex(n, ".")
			want[qualified(g.pkg, n[:max(i, 0)])+"."+n[i+1:]] = true
		}
		surveyed := map[string]bool{}
		hostTg, err := emit.LoadTarget(filepath.Join(surveyOf(t, "go").runs[0].emit, filepath.FromSlash(g.file)))
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range subs(g.pkg, g.modules) {
			surveyed[m] = len(modulePrims(hostTg, m)) > 0
		}
		for n, e := range found {
			if !want[n] {
				if strings.HasSuffix(n, ".new") {
					continue // a struct's literal, declared where a program makes one
				}
				t.Errorf("%s: %s", n, e)
			}
		}
		for n := range want {
			if found[n] == "" && surveyed[n[:strings.LastIndex(n, ".")]] {
				t.Errorf("%s is said to differ from the survey, and does not", n)
			}
		}
	}
}

// EVERY TEMPLATE IS GO, OF THE TYPES THE DECLARATION SAYS. Each declaration of the goTools files is written as a Go function of its
// parameters' realizations whose body is the template at them, in a file of its own that imports what the declaration does, and Go's
// compiler reads them all: a field that is not there, of another type, or an import a template does not use, is refused. THE FAULTS: a
// field read at another type, and one that is not there, each refused.
func TestGoToolsTemplatesAreGos(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets/go"))
	if err != nil {
		t.Fatal(err)
	}
	w := &templateFiles{tg: tg, types: map[string]string{}, dir: t.TempDir()}
	n := 0
	for _, g := range goTools {
		for k, p := range tg.Prims.All() {
			mod := k
			if d, ok := emit.DeclaredName(k); ok {
				mod = d
			}
			if (strings.HasPrefix(mod, g.pkg+".") || strings.HasPrefix(mod, g.pkg+"/") && !goToolUnder(g.pkg, mod)) && !strings.Contains(strings.TrimSuffix(k, emit.RawSuffix), "#") && p.LendOf == "" && p.Form != "" && !p.Spec {
				if err := w.add(fmt.Sprintf("p%d", n), k, p); err != nil {
					t.Errorf("%s: %v", k, err)
				}
				n++
			}
		}
	}
	t.Logf("%d templates", n)
	if out := w.build(t); out != "" {
		t.Errorf("Go refuses templates:\n%s", out)
	}
	if n < 100 {
		t.Errorf("%d templates read: the check reads nothing", n)
	}
	for _, bad := range []emit.Prim{
		{Args: []string{"go/go/token.Position"}, Result: "bool", Form: "%s.Line"},
		{Args: []string{"go/go/token.Position"}, Result: "bool", Form: "%s.Lines"},
		{Args: []string{"go/go/token.Position"}, Result: "go.bytestring", Form: "%s.Filename", Import: "go/token"},
	} {
		f := &templateFiles{tg: tg, types: map[string]string{}, dir: t.TempDir()}
		if err := f.add("planted", "planted", bad); err != nil {
			t.Fatal(err)
		}
		if f.build(t) == "" {
			t.Errorf("planted: %q as a %s importing %q was accepted", bad.Form, bad.Result, bad.Import)
		}
	}
}

// goToolUnder reports whether a longer package of goTools holds the name.
func goToolUnder(pkg, name string) bool {
	for _, g := range goTools {
		if len(g.pkg) > len(pkg) && (strings.HasPrefix(name, g.pkg+".") || strings.HasPrefix(name, g.pkg+"/")) {
			return true
		}
	}
	return false
}

var reQualifier = regexp.MustCompile(`([a-z]+)\.[A-Z]`)

type templateFiles struct {
	tg    *emit.Target
	types map[string]string // Go's spelling → its alias
	dir   string
}

// goSpelling is a declared type as Go writes it, and whether it is an integer of a set.
func (w *templateFiles) goSpelling(ty string) (string, bool, error) {
	switch {
	case strings.HasPrefix(ty, "int "):
		if hi := ty[strings.LastIndex(ty, " ")+1:]; len(hi) == 20 {
			return "uint64", true, nil
		}
		return "int", true, nil
	case ty == "int 0 255":
		return "byte", true, nil
	case strings.HasPrefix(ty, "array "):
		el := strings.TrimPrefix(ty, "array ")
		if el == "int 0 255" {
			return "[]byte", false, nil
		}
		if el == "int -9223372036854775808 9223372036854775807" {
			return "[]int", false, nil
		}
		s, _, err := w.goSpelling(el)
		return "[]" + s, false, err
	case strings.HasPrefix(ty, emit.CallbackPrefix):
		d, _, ok := w.tg.CallbackDecl(strings.TrimPrefix(ty, emit.CallbackPrefix))
		if !ok {
			return "", false, fmt.Errorf("no claim for %s", ty)
		}
		var ps []string
		for _, p := range d.Params {
			s, _, err := w.goSpelling(p)
			if err != nil {
				return "", false, err
			}
			ps = append(ps, s)
		}
		r, _, err := w.goSpelling(d.Result)
		if d.Result == "" || d.Result == "unit" {
			r, err = "", nil
		}
		return "func(" + strings.Join(ps, ", ") + ") " + r, false, err
	}
	if s, ok := w.tg.Types[ty]; ok && s != "" {
		return s, false, nil
	}
	if s, ok := w.tg.Types[strings.TrimSuffix(ty, emit.RawSuffix)]; ok && s != "" {
		return s, false, nil
	}
	switch ty {
	case "bool", "string", "any", "error":
		return ty, false, nil
	}
	return "", false, fmt.Errorf("the type %q has no spelling", ty)
}

func (w *templateFiles) alias(ty string) (string, bool, error) {
	s, isInt, err := w.goSpelling(ty)
	if err != nil || isInt {
		return s, isInt, err
	}
	if w.types[s] == "" {
		w.types[s] = fmt.Sprintf("t%d", len(w.types))
	}
	return w.types[s], false, nil
}

func (w *templateFiles) add(name, key string, p emit.Prim) error {
	var b strings.Builder
	b.WriteString("package p\n\n// " + key + "\n")
	for _, i := range append([]string{p.Import}, p.Externs...) {
		if i != "" {
			fmt.Fprintf(&b, "import %q\n", i)
		}
	}
	var ps, as []string
	for i, a := range p.Args {
		s, _, err := w.alias(a)
		if err != nil {
			return err
		}
		ps, as = append(ps, fmt.Sprintf("a%d %s", i, s)), append(as, fmt.Sprintf("a%d", i))
	}
	form := p.Form
	for _, a := range as {
		form = strings.Replace(form, "%s", a, 1)
	}
	if strings.Contains(form, "%s") {
		return fmt.Errorf("the template %q has more holes than arguments", p.Form)
	}
	fmt.Fprintf(&b, "func %s(%s) {\n", name, strings.Join(ps, ", "))
	if p.Kind == "stmt" {
		fmt.Fprintf(&b, "\t%s\n", form)
	} else {
		var xs []string
		var body strings.Builder
		rs := resultsOf(p)
		for i, r := range rs {
			s, isInt, err := w.alias(r)
			if err != nil {
				return err
			}
			xs = append(xs, fmt.Sprintf("x%d", i))
			if isInt {
				fmt.Fprintf(&body, "\tinteger(x%d)\n", i)
			} else {
				fmt.Fprintf(&body, "\tvar _ %s = x%d\n", s, i)
			}
		}
		fmt.Fprintf(&b, "\t%s := %s\n%s", strings.Join(xs, ", "), form, body.String())
	}
	b.WriteString("}\n")
	return os.WriteFile(filepath.Join(w.dir, name+".go"), []byte(b.String()), 0o644)
}

// build is what Go's compiler says of the files, "" where it takes them.
func (w *templateFiles) build(t *testing.T) string {
	t.Helper()
	var ss []string
	pkgs := map[string]bool{}
	for s, a := range w.types {
		ss = append(ss, fmt.Sprintf("type %s = %s\n", a, s))
		for _, q := range reQualifier.FindAllStringSubmatch(s, -1) {
			path := ""
			for _, g := range goTools {
				if pathBase(g.pkg) == q[1] {
					path = strings.TrimPrefix(g.pkg, "go/")
				}
			}
			if path == "" {
				path = map[string]string{"fs": "io/fs", "template": "text/template", "maphash": "hash/maphash"}[q[1]]
			}
			if path == "" {
				path = q[1]
			}
			pkgs[path] = true
		}
	}
	sort.Strings(ss)
	src := "package p\n\n"
	for p := range pkgs {
		src += fmt.Sprintf("import %q\n", p)
	}
	src += "\nfunc integer[T ~int | ~int64 | ~int32 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64](T) {}\n\n" + strings.Join(ss, "")
	for name, text := range map[string]string{"types.go": src, "go.mod": "module p\n\ngo 1.25\n"} {
		if err := os.WriteFile(filepath.Join(w.dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	c := exec.Command("go", "build", "-gcflags=-e", "./...")
	c.Dir = w.dir
	c.Env = append(os.Environ(), "GOFLAGS=-mod=mod", "GOWORK=off")
	out, err := c.CombinedOutput()
	if err == nil {
		return ""
	}
	return string(out)
}
