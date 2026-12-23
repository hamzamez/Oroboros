package stdlib

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A CLAIM NAMED AS ITS HOST'S FUNCTION TYPE, `set WalkDirFunc = fn(…)` of module
// go/io/fs, is that type where its parameters and result, each Option at its
// host's own value (ADR 0190 item 2), are the type's as Go's documentation
// writes them. So `filepath.WalkDir(root, f ∈ fs.WalkDirFunc)` is compared with
// the host's parameter as any other type is.
func namedClaim(tg *emit.Target, ty string) (string, bool) {
	q, ok := strings.CutPrefix(ty, emit.CallbackPrefix)
	if !ok || !strings.HasSuffix(q, emit.RawSuffix) {
		return "", false
	}
	d, _, ok := tg.CallbackDecl(q)
	if !ok {
		return "", false
	}
	var ps []string
	for _, p := range d.Params {
		ps = append(ps, goType(tg, p))
	}
	name := strings.TrimSuffix(q, emit.RawSuffix)
	i := strings.LastIndex(name, ".")
	host, err := hostFuncType(strings.TrimPrefix(name[:i], "go/") + name[i:])
	mine := "func(" + strings.Join(ps, ", ") + ") " + answersType(tg, d.Result)
	if err != nil || host != mine {
		return fmt.Sprintf("%s = %s, where the host's is %s", name, mine, host), true
	}
	return pathBase(strings.TrimPrefix(name[:i], "go/")) + name[i:], true
}

// goType is a type's own name on Go, its package left off.
func goType(tg *emit.Target, ty string) string {
	if s, ok := tg.Types[ty]; ok {
		ty = s
	}
	return ty[strings.LastIndex(ty, ".")+1:]
}

// answersType is a claim's answers as Go writes a function's results.
func answersType(tg *emit.Target, r string) string {
	var rs []string
	for _, s := range emit.AnswerSets(r) {
		rs = append(rs, goType(tg, s))
	}
	return answered(rs)
}

func answered(rs []string) string {
	if len(rs) == 1 {
		return rs[0]
	}
	return "(" + strings.Join(rs, ", ") + ")"
}

var funcTypes = map[string]string{}

// hostFuncType is the function type Go's documentation writes for the named type,
// its parameters' names left off.
func hostFuncType(name string) (string, error) {
	if t, ok := funcTypes[name]; ok {
		return t, nil
	}
	doc, err := goDoc(name)
	if err != nil {
		return "", err
	}
	m := regexp.MustCompile(`type ` + name[strings.LastIndex(name, ".")+1:] + ` (func\([^)]*\) (?:\([^)]*\)|\S+))`).FindStringSubmatch(doc)
	if m == nil {
		return "", fmt.Errorf("go doc %s writes no function type", name)
	}
	e, err := parser.ParseExpr(m[1])
	if err != nil {
		return "", err
	}
	ft, ok := e.(*ast.FuncType)
	if !ok || ft.Results == nil {
		return "", fmt.Errorf("%s is no function of a result", m[1])
	}
	show := func(x ast.Expr) string {
		var b strings.Builder
		printer.Fprint(&b, token.NewFileSet(), x)
		s := b.String()
		return s[strings.LastIndex(s, ".")+1:]
	}
	var ps []string
	for _, f := range ft.Params.List {
		for range max(len(f.Names), 1) {
			ps = append(ps, show(f.Type))
		}
	}
	var rs []string
	for _, f := range ft.Results.List {
		for range max(len(f.Names), 1) {
			rs = append(rs, show(f.Type))
		}
	}
	t := "func(" + strings.Join(ps, ", ") + ") " + answered(rs)
	funcTypes[name] = t
	return t, nil
}

// The fault: a claim whose result is not its host's, which must not be the host's
// type, and one whose parameters are in another order.
func TestANamedClaimIsItsHostsFunctionType(t *testing.T) {
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	const ty = emit.CallbackPrefix + "go/io/fs.WalkDirFunc" + emit.RawSuffix
	if got, ok := namedClaim(tg, ty); !ok || got != "fs.WalkDirFunc" {
		t.Errorf("WalkDirFunc's claim: %q, %v; want fs.WalkDirFunc", got, ok)
	}
	q := strings.TrimPrefix(ty, emit.CallbackPrefix)
	c := tg.Callbacks[q]
	for _, wrong := range []func(*emit.CallbackSig){
		func(c *emit.CallbackSig) { c.Result = "Bool" },
		func(c *emit.CallbackSig) { c.Types = []string{c.Types[1], c.Types[0], c.Types[2]} },
		func(c *emit.CallbackSig) { c.Types, c.Params = c.Types[:2], c.Params[:2] },
	} {
		w := c
		w.Types = append([]string(nil), c.Types...)
		wrong(&w)
		tg.Callbacks[q] = w
		if got, _ := namedClaim(tg, ty); got == "fs.WalkDirFunc" {
			t.Errorf("a claim %v that is not its host's type was read as it: the check cannot fail", w.Types)
		}
	}
	tg.Callbacks[q] = c
}
