package eval

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// A DECLARATION'S CLAIM IS A FORMULA OF ITS SETS (ADR 0204, golibcipher-2026-12-09): each target declaration's `where` and
// `ensure` evaluated once at unknowns of its parameters' and results' sets, as a definition's claim is. A formula the logic has
// no form for (a rounding onto F64, a term of the logic as a value) is `undecided`: assumed at a call it is dropped, which is
// sound, assuming less. A REFUSAL is the declaration's defect: an ill-sorted formula, `ensure len(s) >= 26` of a String, had
// loaded silently and been dropped at every call, a claim no program got and no one saw (`holds`' drop is silent). The pinned
// are read by the IR, not the logic, each with its reason; a pin no longer refused is stale.
func TestEveryDeclarationsClaimIsAFormula(t *testing.T) {
	t.Parallel()
	pinned := map[string]string{
		"llvm.sdiv-natk": "a realization's condition, point(b) && !pow2(b), decided by ir/realize from the facts (ADR 0088, 0138)",
		"llvm.srem-natk": "a realization's condition, point(b) && !pow2(b), decided by ir/realize from the facts (ADR 0088, 0138)",
	}
	refused := map[string]bool{}
	for _, target := range []string{"go", "java", "browser", "windows", "windows32"} {
		for name, why := range declarationClaims(t, target, []string{filepath.Join("..", "targets")}) {
			refused[name] = true
			if _, ok := pinned[name]; !ok {
				t.Errorf("%s: %s: %s", target, name, why)
			}
		}
	}
	for name, why := range pinned {
		if !refused[name] {
			t.Errorf("%s is pinned (%s) and no longer refused: the pin is stale", name, why)
		}
	}
	// THE CHECK REFUSES SOMETHING FALSE BEFORE IT IS TRUSTED TO PASS SOMETHING TRUE: a layer of go declares a String's length.
	layer := t.TempDir()
	if err := os.MkdirAll(filepath.Join(layer, "go"), 0o755); err != nil {
		t.Fatal(err)
	}
	const bad_ = `module bad {
    pub fn text() (s ∈ String) ensure len(s) >= 1 { host expr "\"x\"" }
}
`
	if err := os.WriteFile(filepath.Join(layer, "go", "bad.oro"), []byte(bad_), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := declarationClaims(t, "go", []string{layer, filepath.Join("..", "targets")})
	if why := bad["bad.text"]; !strings.Contains(why, "a String is text") {
		t.Errorf("an ill-sorted ensure, len(s) of a String, should be refused, got %q", why)
	}
}

// declarationClaims is every declaration of the target whose `where` or `ensure` is refused at unknowns of its sets, with why.
func declarationClaims(t *testing.T, target string, layers []string) map[string]string {
	t.Helper()
	// the libraries a promise speaks of (sort.Ints' count, OnesCount64's weight), which a program that uses neither does not load, and then has no claim to read
	uses := "use sort\nuse hamming\n"
	if strings.HasPrefix(target, "windows") { // and how wide an address is, which a table of records' length is said by (WSAPoll)
		uses += "use windows/basetsd\nuse windows/winhttp\n" // and the options one of its functions takes, by their names
	}
	tg, err := emit.LoadTargetLayers(target, layers, []string{filepath.Join("..", "lib")})
	if err != nil {
		t.Fatal(target, err)
	}
	forms, err := core.ReadModule(uses+"export fn main() { () }\n", "x.oro", "x")
	if err != nil {
		t.Fatal(err)
	}
	r, err := core.LoadResolved(forms, core.SearchPath([]string{filepath.Join("..", "lib")}), tg)
	if err != nil {
		t.Fatal(target, err)
	}
	if _, err := tg.EnvResolved(r); err != nil { // which marks what is the logic's
		t.Fatal(target, err)
	}
	p := New(tg, r)
	var ns []string
	for n := range tg.Prims.All() {
		ns = append(ns, n)
	}
	sort.Strings(ns)
	out := map[string]string{}
	for _, n := range ns {
		q := tg.Prims.At(n)
		if q.Spec || (q.Where == nil && q.Ensures == nil) || strings.Contains(n, "#") {
			continue
		}
		if len(q.Names) < len(q.Args) {
			out[n] = fmt.Sprintf("its formula names %d of its %d parameters", len(q.Names), len(q.Args))
			continue
		}
		if why := claimAtUnknowns(p, n, q); why != "" {
			out[n] = why
		}
	}
	return out
}

// claimAtUnknowns evaluates a declaration's `where` and `ensure` at unknowns of its sets: "" where each is a formula or one
// the logic has no form for, else the refusal. A parameter's primed name, what a call leaves in it, is an unknown of its set
// too, and so is each result.
func claimAtUnknowns(p *Program, name string, q emit.Prim) (why string) {
	e := p.ev(&core.Sig{Result: "any", Unstated: true})
	e.given_ = true
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		e.unkMod = name[:i]
	}
	e.cur = &region{Region: &ir.Region{T: ir.TYield}}
	var params []ir.V
	defer func() {
		if x := recover(); x != nil {
			why = fmt.Sprint(x)
		}
	}()
	var as, primed []Val
	for _, a := range q.Args {
		as = append(as, e.unknown(a, &params))
		primed = append(primed, e.unknown(a, &params))
	}
	try := func(key string, f *core.Term, names []string, vs []Val) string {
		c := e.over(name+key, f, names)
		e.logic = &claimant{base: e.nloc}
		defer func() { e.logic = nil }()
		var refused string
		func() {
			defer func() {
				switch x := recover().(type) {
				case nil, undecided:
				case refusal:
					refused = key + ": " + x.msg
				default:
					panic(x)
				}
			}()
			e.propOf(e.apply(clo{lam: c.lam, env: c.env}, vs))
		}()
		return refused
	}
	if q.Where != nil {
		if w := try("#where", q.Where, q.Names[:len(q.Args)], as); w != "" {
			return w
		}
	}
	if q.Ensures == nil {
		return ""
	}
	names := append([]string(nil), q.Names...)
	vs := append([]Val(nil), as...)
	for k := len(q.Args); k < len(q.Names); k++ { // a C function's out-results, by name
		vs = append(vs, e.unknown("int", &params))
	}
	for i := range q.Args {
		names, vs = append(names, q.Names[i]+"'"), append(vs, primed[i])
	}
	rs := q.Results
	if len(rs) == 0 && q.Result != "" {
		rs = []string{q.Result}
	}
	var comps []Val
	for j, rt := range rs {
		v := e.unknown(rt, &params)
		comps = append(comps, v)
		names, vs = append(names, core.ResultComponent(j)), append(vs, v)
	}
	if len(comps) == 1 {
		names, vs = append(names, core.ResultName), append(vs, comps[0])
	} else if len(comps) > 1 {
		names, vs = append(names, core.ResultName), append(vs, Val(tup{vs: comps}))
	}
	return try("#ensures", q.Ensures, names, vs)
}
