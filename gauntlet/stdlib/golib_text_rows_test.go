package stdlib

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// textFile is one hand file of golib-text-2026-12-22 and the modules it declares: what the survey also declares, and the companions it has none of.
type textFile struct {
	file          string
	modules, only []string
}

var textFiles = []textFile{
	{"text/template.oro", []string{"go/text/template", "go/text/template/Template", "go/text/template/ExecError"}, []string{"go/text/template/FuncMap"}},
	{"text/template/parse.oro", append([]string{"go/text/template/parse", "go/text/template/parse/Tree"}, prefixed("go/text/template/parse/", "Node", "Branch", "Text", "Action", "Bool", "Chain",
		"Command", "Dot", "Field", "Identifier", "If", "List", "Nil", "Number", "Pipe", "Range", "String", "Template", "Variable", "With", "Comment", "Break", "Continue")...),
		[]string{"go/text/template/parse/trees", "go/text/template/parse/Node"}},
	{"net/textproto.oro", append([]string{"go/net/textproto"}, prefixed("go/net/textproto/", "", "Reader", "Writer", "Conn", "Pipeline", "MIMEHeader", "Error", "ProtocolError")...), nil},
	{"mime.oro", []string{"go/mime", "go/mime/WordEncoder", "go/mime/WordDecoder"}, []string{"go/mime/params"}},
	{"mime/multipart.oro", append([]string{"go/mime/multipart"}, prefixed("go/mime/multipart/", "", "Writer", "Reader", "Part", "Form", "FileHeader", "File")...), nil},
	{"net/mail.oro", append([]string{"go/net/mail"}, prefixed("go/net/mail/", "", "Address", "AddressParser", "Message", "Header")...), nil},
	{"regexp/syntax.oro", append([]string{"go/regexp/syntax"}, prefixed("go/regexp/syntax/", "", "Regexp", "Prog", "Inst", "Op", "InstOp", "ErrorCode", "Error")...), nil},
	{"text/scanner.oro", append([]string{"go/text/scanner"}, prefixed("go/text/scanner/", "", "Scanner", "Position")...), nil},
	{"unicode.oro", append([]string{"go/unicode"}, prefixed("go/unicode/", "", "SpecialCase", "Range16", "Range32", "CaseRange", "RangeTable")...), prefixed("go/unicode/", "", "tables", "aliases")},
	{"fmt.oro", prefixed("go/fmt/", "", "Stringer", "GoStringer", "Formatter", "Scanner", "State", "ScanState"), nil},
	{"html/template.oro", []string{"go/html/template", "go/html/template/Template", "go/html/template/Error"}, nil},
}

const (
	aField = "a field's read, which the survey does not declare; Go compiles it at the header's types (TestTheTextPackagesTemplatesAreGo)"
	aConv  = "a conversion or a call with an `any`, which the survey does not declare; Go compiles it at the header's types (TestTheTextPackagesTemplatesAreGo)"
)

// exemptOf is each of names, `Module.Name` under base, for why.
func exemptOf(base, why, names string, into map[string]string) map[string]string {
	if into == nil {
		into = map[string]string{}
	}
	for _, n := range strings.Fields(names) {
		into[base+n] = why
	}
	return into
}

func textprotoExempt() map[string]string {
	e := exemptOf("go/net/textproto/", aField, "Reader.R Writer.W Conn.Reader Conn.Writer Conn.Pipeline Error.Code Error.Msg", nil)
	return exemptOf("go/net/textproto/", aConv, "Writer.PrintfLine Conn.PrintfLine Conn.Cmd Pipeline.new MIMEHeader.new MIMEHeader.names ProtocolError.new", e)
}

func unicodeExempt() map[string]string {
	e := exemptOf("go/unicode/", aField, "RangeTable.R16 RangeTable.R32 RangeTable.LatinOffset Range16.Lo Range16.Hi Range16.Stride Range32.Lo Range32.Hi Range32.Stride CaseRange.Lo CaseRange.Hi "+
		"CaseRange.Delta", nil)
	exemptOf("go/unicode/", aConv, "RangeTable.of Range16.of Range32.of CaseRange.of SpecialCase.of", e)
	e["go/unicode/tables"] = "Go's map[string]*RangeTable, a type the package has no name for"
	e["go/unicode/aliases"] = "Go's map[string]string, a type the package has no name for"
	return e
}

func prefixed(before, after string, names ...string) (out []string) {
	for _, n := range names {
		out = append(out, before+n+after)
	}
	return
}

// The rows. A FIELD'S READ, x.F, a conversion, T(x), and a call with an `any` are not the survey's: each is exempt from it by name, and is Go that Go compiles, at the
// types its header says (TestTheTextPackagesTemplatesAreGo).
func init() {
	const field, conv = aField, aConv
	node := "go/text/template/parse/"
	parse := map[string]string{
		node + "trees": "Go's map[string]*Tree, a type the package has no name for",
		node + "Node":  "an interface whose methods answer named integers, which the interface check does not read; Go compiles each (TestTheTextPackagesTemplatesAreGo)",
	}
	for k, fs := range map[string]string{
		"Tree": "Mode Name ParseName Root setMode", "BranchNode": "Line Pipe List ElseList", "IfNode": "Line Pipe List ElseList", "RangeNode": "Line Pipe List ElseList",
		"WithNode": "Line Pipe List ElseList", "TextNode": "Text", "ActionNode": "Line Pipe", "BoolNode": "True", "ChainNode": "Field Node", "CommandNode": "Args", "FieldNode": "Ident",
		"IdentifierNode": "Ident", "ListNode": "Nodes", "NumberNode": "IsInt IsUint IsFloat IsComplex Int64 Uint64 Float64 Complex128 Text", "PipeNode": "Line IsAssign Decl Cmds",
		"StringNode": "Quoted Text", "TemplateNode": "Line Name Pipe", "VariableNode": "Ident", "CommentNode": "Text", "BreakNode": "Line", "ContinueNode": "Line",
	} {
		for _, f := range strings.Fields(fs) {
			parse[node+k+"."+f] = field
		}
	}
	html := map[string]string{"go/html/template/Template.Tree": field}
	for _, f := range strings.Fields("ErrorCode Name Line Description Node") {
		html["go/html/template/Error."+f] = field
	}
	for _, f := range strings.Fields("cssOf htmlOf htmlAttrOf jsOf jsStrOf srcsetOf urlOf IsTrue") {
		html["go/html/template."+f] = conv
	}
	html["go/html/template/Template.Execute"], html["go/html/template/Template.ExecuteTemplate"] = conv, conv
	syntax := exemptOf("go/regexp/syntax/", field, "Regexp.Op Regexp.Flags Regexp.Sub Regexp.Rune Regexp.Min Regexp.Max Regexp.Cap Regexp.Name Prog.size Prog.at Prog.Start Prog.NumCap Inst.Op Inst.Out "+
		"Inst.Arg Inst.Rune Error.Code Error.Expr", nil)
	exemptOf("go/regexp/syntax.", "a constant of a named string type, which the survey does not declare; Go compiles it at the header's type (TestTheTextPackagesTemplatesAreGo)",
		"ErrInternalError ErrInvalidCharClass ErrInvalidCharRange ErrInvalidEscape ErrInvalidNamedCapture ErrInvalidPerlOp ErrInvalidRepeatOp ErrInvalidRepeatSize ErrInvalidUTF8 "+
			"ErrMissingBracket ErrMissingParen ErrMissingRepeatArgument ErrTrailingBackslash ErrUnexpectedParen ErrNestingDepth ErrLarge", syntax)
	scanner := exemptOf("go/text/scanner/", field, "Scanner.Position Scanner.ErrorCount Scanner.Mode Scanner.Whitespace Scanner.setMode Scanner.setWhitespace Scanner.setFilename "+
		"Position.Filename Position.Offset Position.Line Position.Column", nil)
	exemptOf("go/text/scanner/Scanner.", "a callback the host keeps (ADR 0193): the survey generates no function-typed parameter", "setError setIsIdentRune", scanner)
	scanner["go/text/scanner/Position.of"] = "the struct literal as a value, where the survey's is a pointer to one"
	scanner["go/text/scanner/Scanner.new"] = "the zero Scanner, new(scanner.Scanner): the survey writes a literal with its function fields"
	rows := map[string]map[string]string{"regexp/syntax.oro": syntax, "text/scanner.oro": scanner,
		"text/template/parse.oro": parse, "html/template.oro": html}
	for _, f := range textFiles {
		exempt, own := rows[f.file]
		if !own {
			continue // a row of tooling_test.go's
		}
		handDeclared = append(handDeclared, handEntry{"go", "targets/go", f.file, append(append([]string(nil), f.modules...), f.only...), nil, true, exempt, nil, nil})
	}
}

// goTypeOf is a parameter's type in Go: a function's from its claim, its parameters' and its answers'.
func goTypeOf(tg *emit.Target, a string) string {
	q, isFunc := strings.CutPrefix(a, emit.CallbackPrefix)
	if !isFunc {
		return strings.ReplaceAll(tg.HostType(strings.Replace(a, "buffer ", "array ", 1)), "\n", "")
	}
	c := tg.Callbacks[q]
	all := func(sets []string) string {
		var ts []string
		for _, s := range sets {
			g := goTypeOf(tg, s)
			if strings.HasPrefix(g, "/*") && !strings.ContainsAny(s, "/. ") { // a name of the target's own module, which a claim says bare
				if g = goTypeOf(tg, "go."+s); strings.HasPrefix(g, "/*") {
					g = s // int32: one of Go's own sizes, said as Go does
				}
			}
			ts = append(ts, g)
		}
		return strings.Join(ts, ", ")
	}
	return "func(" + all(c.Types) + ") (" + all(emit.AnswerSets(c.Result)) + ")"
}

// goFuncOf is a Go function whose body is the declaration's template at parameters of the header's types, its results assigned at the header's types. An integer's
// result is received in the host's own type, as the printer receives it, so what is asked of it is that it is an integer.
func goFuncOf(tg *emit.Target, name string, p emit.Prim) string {
	var holes []any
	var ps []string
	for i, a := range p.Args {
		ps = append(ps, fmt.Sprintf("a%d %s", i, goTypeOf(tg, a)))
		holes = append(holes, fmt.Sprintf("a%d", i))
	}
	form := p.Form
	if strings.Contains(form, "%s") || strings.Contains(form, "%[") {
		form = fmt.Sprintf(form, holes...)
	}
	b := fmt.Sprintf("func f_%s(%s) {\n", name, strings.Join(ps, ", "))
	rs := emit.HostResults(p)
	if p.Kind == "stmt" || len(rs) == 0 {
		return b + "\t" + form + "\n}\n"
	}
	var lhs []string
	for i := range rs {
		lhs = append(lhs, fmt.Sprintf("r%d", i))
	}
	b += "\t" + strings.Join(lhs, ", ") + " := " + form + "\n"
	for i, r := range rs {
		if strings.HasPrefix(r, "int") {
			b += fmt.Sprintf("\t_ = r%d + 0\n\t_ = 1 << r%d\n", i, i)
		} else {
			b += fmt.Sprintf("\tvar _ %s = r%d\n", tg.HostType(r), i)
		}
	}
	return b + "}\n"
}

// EVERY TEMPLATE OF THESE FILES IS GO, at the types its header says: a field's read, a conversion and a call with an `any`, which the survey does not declare, are
// checked by Go's compiler, and so is each axiom T ⊆ S over their sets. THE FAULTS: a field the struct has not, a result of another type, and an interface the type is none of.
func TestTheTextPackagesTemplatesAreGo(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	write := func(dir string, f textFile, plant func(n string, p *emit.Prim)) {
		imports := map[string]bool{}
		var fns []string
		for _, m := range append(append([]string(nil), f.modules...), f.only...) {
			for n, p := range modulePrims(tg, m) {
				if plant != nil {
					plant(n, &p)
				}
				fns = append(fns, goFuncOf(tg, strings.NewReplacer("/", "_", ".", "_", "-", "_").Replace(m+"_"+n), p))
			}
		}
		// each axiom T ⊆ S of the file's sets: a value of T's type is assigned to S's
		for sub, ups := range tg.Implements {
			if i := strings.LastIndex(sub, "."); i < 0 || sub[:i] != "go/"+strings.TrimSuffix(f.file, ".oro") {
				continue
			}
			if plant != nil && strings.HasSuffix(sub, ".TextNode") {
				ups = append(append([]string(nil), ups...), "go/io.Reader")
			}
			for i, up := range ups {
				fns = append(fns, fmt.Sprintf("func e_%s_%d(x %s) { var _ %s = x }\n", strings.NewReplacer("/", "_", ".", "_").Replace(sub), i, tg.HostType(sub), tg.HostType(up)))
			}
		}
		sort.Strings(fns)
		body := strings.Join(fns, "\n")
		for _, l := range append(textImports, "go/"+strings.TrimSuffix(f.file, ".oro")) {
			l = strings.TrimPrefix(l, "go/")
			if strings.Contains(body, pathBase(l)+".") && !imports[pathBase(l)] {
				imports[l] = true
			}
		}
		src := "package p\n\n"
		for l := range imports {
			if pathBase(l) == "template" && l != strings.TrimSuffix(f.file, ".oro") && f.file != "text/template/parse.oro" {
				continue
			}
			src += fmt.Sprintf("import %q\n", l)
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "p.go"), []byte(src+"\n"+body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	compile := func(dir string) ([]byte, error) {
		cmd := exec.Command("go", "build", "-gcflags=-e", "./...")
		cmd.Dir = dir
		return cmd.CombinedOutput()
	}
	tmp := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmp, "go.mod"), []byte("module m\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, f := range textFiles {
		write(filepath.Join(tmp, strings.TrimSuffix(strings.ReplaceAll(f.file, "/", "_"), ".oro")), f, nil)
	}
	if out, err := compile(tmp); err != nil {
		t.Errorf("Go refuses a template: %v\n%s", err, out)
	}
	bad := t.TempDir()
	if err := os.WriteFile(filepath.Join(bad, "go.mod"), []byte("module m\n\ngo 1.27\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(bad, "a"), textFiles[1], func(n string, p *emit.Prim) {
		switch n {
		case "Quoted":
			p.Form = "%s.Quote"
		case "True":
			p.Result = "go/text/template/parse.Node"
		}
	})
	out, err := compile(bad)
	if err == nil || !strings.Contains(string(out), "Quote undefined") || !strings.Contains(string(out), "a0.True") && !strings.Contains(string(out), "as parse.Node") || !strings.Contains(string(out), "io.Reader") {
		t.Errorf("a field that is not there, a result of another type and a false axiom: want each refused, got %v\n%s", err, out)
	}
}

var textImports = []string{"bufio", "bytes", "mime", "net/textproto", "time", "io", "io/fs", "maps", "slices", "text/template", "text/template/parse"}
