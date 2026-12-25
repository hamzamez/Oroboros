package emit

import (
	"fmt"
	"go/format"
	"go/token"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// AN OBJECT THE HOST CALLS (methods-research, ADR 0284). An interface I with the methods m : A_m → B_m is the product Π_m (A_m → B_m) to the host that calls
// them, so where a host's function takes an I a program may give a record of functions, one for each method. `repr I record { m, … }` says which interfaces: who
// wrote it has read what the host asks of one who implements it.
//
// The host's own introduction of I, mk : Π_m (A_m → B_m) → I, is composed with the function that takes it: F(…, x, …) at a record is F_x(…, x.m₁, x.m₂, …), F_x
// the host's function ∘ (1 × mk × 1). So the functions are the call's own arguments, and what is known of a function given to a host holds of each: the cells it
// writes, what it answers, whether it is kept, and in what order it runs.

// objects is by interface its methods, as `repr I record { … }` gives them.
type objects = map[string][]string

// PlantObjectOwesNothing asks nothing of a function given as a method: it may answer what the method's header says none does (TestAnObjectOwesItsHeaders).
var PlantObjectOwesNothing bool

// objectClaim is the claim of the function that is I's method m, its order the host's promise or not; objectHeld is the definition that makes the host's function
// of a program's: it owes what the method's header claims, and answers in the host's values.
func objectClaim(i, m string, ordered bool) string {
	if ordered {
		return i + "." + m + "#in-turn"
	}
	return i + "." + m + "#given"
}

func objectHeld(m string) string { return m + "#held" }
func objectOwes(m string) string { return m + owes }

const owes = "#owes"

// GivenAs is how a refusal says the function a program gives as a method, `the function given as Writer's Write`, of the definition that owes the method's header.
func GivenAs(def string) (who, m string, ok bool) {
	d, ok := strings.CutSuffix(def, owes)
	if !ok {
		if !IsObjectClaim(def) {
			return "", "", false
		}
		d = def[:strings.LastIndex(def, "#")]
	}
	at := strings.LastIndex(d, ".")
	comp, m := strings.ReplaceAll(d[:at], ".", "/"), d[at+1:]
	return "the function given as " + comp[strings.LastIndexByte(comp, '/')+1:] + "'s " + m, m, true
}

// IsObjectClaim says a claim is a method's: what its function answers is owed by its definition (objectHeldDef).
func IsObjectClaim(q string) bool {
	q, _, _ = strings.Cut(q, LendSuffix)
	return strings.HasSuffix(q, "#in-turn") || strings.HasSuffix(q, "#given")
}

// declareObjects makes of each interface a program may be, its methods' claims, read from the other side: what a caller owes is given, and what it is
// promised is owed. Before the retractions, which replace a method's result by the host's.
func (tg *Target) declareObjects() error {
	size := tg.sizes()
	tg.sizesOf = size // by a spec of the object alone, σ(self), the method that answers it, `Len … ensure n == places(self)`
	for _, i := range slices.Sorted(maps.Keys(tg.Objects)) {
		comp, ok := companionOf(i)
		if !ok {
			return fmt.Errorf("`repr %s record { … }`: %s is no set of a module", core.ShowSet(i), core.ShowSet(i))
		}
		for _, m := range tg.Objects[i] {
			p, ok := tg.Prims.Get(comp + "." + m)
			if !ok || len(p.Args) == 0 || p.Args[0] != i {
				return fmt.Errorf("`repr %s record { … %s … }`: %s declares no %s of its own `self`", core.ShowSet(i), m, core.ShowName(comp), m)
			}
			self := ""
			if len(p.Names) > 0 {
				self = p.Names[0]
			}
			answers := func(t *core.Term) *core.Term { // σ(self) of a record is what its method answers
				return answered(t, self, func(s string) string {
					if m := size[i+"\x00"+s]; m != "" {
						return AnswerOf + m
					}
					return ""
				})
			}
			var keeps []string
			p.Ensures, keeps = frameOf(p.Ensures, self, func(s string) string { return size[i+"\x00"+s] })
			if size := size[i+"\x00"+sizeOf(p, self)]; size == m { // which it is by definition
				p.Ensures = nil
			}
			p.Where, p.Ensures = answers(p.Where), answers(p.Ensures)
			switch {
			case len(p.Static) > 0 || p.Variadic || p.Throws:
				return fmt.Errorf("`repr %s record { … %s … }`: %s's header is of any set, or of a list, or throws, and a program's function in its place is not built", core.ShowSet(i), m, m)
			case saysOf(p.Where, self) || saysOf(p.Ensures, self):
				return fmt.Errorf("`repr %s record { … %s … }`: %s's header claims something of %s, the object itself, which a record does not hold", core.ShowSet(i), m, m, self)
			}
			p = answersApart(p)
			c := CallbackSig{Mod: comp, Params: append([]string{}, p.Names[1:]...), Types: append([]string(nil), p.Args[1:]...), Result: p.Result, Where: p.Where, Keeps: keeps}
			for _, k := range p.OptArgs { // which a function of the program is given as one, as a host's callback is (encodeCallback)
				if k > 0 {
					c.Types[k-1] = "option(" + c.Types[k-1] + ")"
				}
			}
			switch {
			case p.Retract != nil:
				c.Answer = p.Retract
				c.Result = core.TypeTerm(p.Retract)
			case len(p.Results) > 0:
				c.Result = "prod(" + strings.Join(p.Results, ", ") + ")"
			case p.Result == "":
				c.Result = core.UnitType
			}
			if tg.Callbacks == nil {
				tg.Callbacks = map[string]CallbackSig{}
			}
			for _, o := range []bool{false, true} {
				c.Ordered = o
				tg.Callbacks[objectClaim(i, m, o)] = c
			}
			if err := tg.objectHeldDef(comp, i, m, p, c); err != nil {
				return err
			}
		}
	}
	// WHO TAKES ONE SPEAKS THROUGH ITS DEFINITIONS, so the module that declares it imports the interface's, by a name no program writes
	if len(tg.Objects)+len(tg.Products) == 0 {
		return nil
	}
	at := map[string][]string{}
	speaks := func(mod, a string) {
		if _, ok := tg.Objects[a]; ok || tg.Products[a] {
			comp, _ := companionOf(a)
			if mod != "" && mod != comp && !slices.Contains(at[mod], comp) {
				at[mod] = append(at[mod], comp)
			}
		}
	}
	for i, ms := range tg.Objects { // and an interface whose method answers another's object, whose own it may be
		comp, _ := companionOf(i)
		for _, m := range ms {
			p := tg.Prims.At(comp + "." + m)
			speaks(comp, p.Result)
			var in func(t *core.Term)
			in = func(t *core.Term) {
				if t != nil {
					if t.Kind == core.KName {
						speaks(comp, tg.SetIn(comp, t.Name))
					}
					for _, k := range t.Kids {
						in(k)
					}
				}
			}
			in(p.Retract)
		}
	}
	for n, p := range tg.Prims.All() {
		for _, a := range p.Args {
			if el := core.OptionElem(a); el != "" {
				a = el
			}
			if el := core.ArrayElem(a); el != "" {
				a = el
			}
			speaks(moduleOf(n), a)
		}
	}
	for mod, comps := range at {
		slices.Sort(comps)
		for _, c := range comps {
			tg.Defs[mod] = append(tg.Defs[mod], core.Form{Kind: "use", Name: c, Alias: "#" + c})
		}
	}
	return nil
}

// frameOf takes out of a method's promise what it says of the object after it, `σ(self') == σ(self)`, and gives the methods that answer each σ.
func frameOf(t *core.Term, self string, method func(string) string) (*core.Term, []string) {
	if t == nil {
		return nil, nil
	}
	var rest *core.Term
	var keeps []string
	for _, c := range conjuncts(t) {
		if formWord(c) == "=" && len(c.Kids) == 3 {
			if s := ofSelf(c.Kids[1], self+"'"); s != "" && s == ofSelf(c.Kids[2], self) && method(s) != "" {
				keeps = append(keeps, method(s))
				continue
			}
		}
		if rest == nil {
			rest = c
		} else {
			rest = core.App(core.Name("if"), rest, c, core.Bool(false))
		}
	}
	return rest, keeps
}

// PlantFrameUnowed owes nothing of what a method leaves as it was (TestAnObjectsLengthIsKept).
var PlantFrameUnowed bool

// ofSelf is the spec σ of σ(self), or "".
func ofSelf(t *core.Term, self string) string {
	if t.Kind == core.KApp && len(t.Kids) == 2 && t.Kids[0].Kind == core.KName && t.Kids[1].Kind == core.KName && t.Kids[1].Name == self {
		return t.Kids[0].Name
	}
	return ""
}

// sizeOf is the σ of a method whose whole promise is that it answers σ(self), or "".
func sizeOf(p Prim, self string) string {
	if t := p.Ensures; t != nil && len(p.Args) == 1 && formWord(t) == "=" && len(t.Kids) == 3 && t.Kids[1].Kind == core.KName && t.Kids[1].Name == core.ResultName {
		return ofSelf(t.Kids[2], self)
	}
	return ""
}

func whereOf(p Prim) []*core.Term {
	if p.Where == nil {
		return nil
	}
	return conjuncts(p.Where)
}

// AnswerOf names in a method's `where` what another of the object's methods answers.
const AnswerOf = "#answer:"

func answered(t *core.Term, self string, method func(string) string) *core.Term {
	if t == nil {
		return nil
	}
	if s := ofSelf(t, self); s != "" && method(s) != "" {
		return core.App(core.Name(method(s)))
	}
	if len(t.Kids) == 0 {
		return t
	}
	u := *t
	u.Kids = make([]*core.Term, len(t.Kids))
	for k, x := range t.Kids {
		u.Kids[k] = answered(x, self, method)
	}
	return &u
}

// sizes gives by an interface and a spec of an object of it alone, σ(self), the method that answers it, `Len … ensure n == places(self)`.
func (tg *Target) sizes() map[string]string {
	size := map[string]string{}
	for i, ms := range tg.Objects {
		comp, _ := companionOf(i)
		for _, m := range ms {
			p, ok := tg.Prims.Get(comp + "." + m)
			if !ok || len(p.Args) != 1 || p.Ensures == nil || len(p.Names) != 1 {
				continue
			}
			for _, c := range conjuncts(p.Ensures) {
				if p.Pure && formWord(c) == "=" && len(c.Kids) == 3 && c.Kids[1].Kind == core.KName && c.Kids[1].Name == core.ResultName && ofSelf(c.Kids[2], p.Names[0]) != "" {
					size[i+"\x00"+ofSelf(c.Kids[2], p.Names[0])] = m
				}
			}
		}
	}
	return size
}

// objectHeldDef is `m#owes(f, x…) R ensure φ = f(x…)`, and `m#held = λf. s ∘ (m#owes f) ∘ r` in the host's values.
func (tg *Target) objectHeldDef(comp, i, m string, p Prim, c CallbackSig) error {
	xs := make([]string, len(c.Params))
	call := core.App(core.Name("#f"))
	for k, n := range c.Params {
		xs[k] = n
		call.Kids = append(call.Kids, core.Name(n))
	}
	if tg.Defs == nil {
		tg.Defs = map[string][]core.Form{}
	}
	lends := func(ps []string, t *core.Term) *core.Term { // what a function is lent to write is a place in its body
		var bs []string
		for k, n := range c.Params {
			if strings.HasPrefix(c.Types[k], "buffer ") {
				bs = append(bs, n)
			}
		}
		if len(bs) == 0 {
			return core.Fn(ps, t)
		}
		kids := []*core.Term{core.Name(core.BorrowName)}
		for _, b := range bs {
			kids = append(kids, core.Name(b))
		}
		return core.Fn(ps, &core.Term{Kind: core.KApp, Kids: append(kids, core.Fn(bs, t))})
	}
	host := func(t *core.Term) *core.Term { // where it answers an object, that may be the program's too
		if p.Retract != nil {
			return t // encodeCallback's to say
		}
		return tg.asObject(p.Result, t)
	}
	give := lends(xs, host(call))
	if !PlantObjectOwesNothing {
		sig := &core.Sig{Params: []core.SigParam{{Name: "#f"}}, Ensures: promisedOf(p), Said: p.Said}
		for k, n := range c.Params {
			sig.Params = append(sig.Params, core.SigParam{Name: n, Type: c.Types[k]})
		}
		switch {
		case p.Retract != nil:
			if cs, ok := tupleComponents(p.Retract); ok && len(cs) > 1 {
				for _, r := range cs {
					sig.Results = append(sig.Results, core.TypeTerm(r))
				}
			} else {
				sig.Result = core.TypeTerm(p.Retract)
			}
		case len(p.Results) > 0:
			sig.Results = append([]string(nil), p.Results...)
		default:
			sig.Result = p.Result
		}
		tg.Defs[comp] = append(tg.Defs[comp],
			core.Form{Kind: "sig", Name: objectOwes(m), Sig: sig},
			core.Form{Kind: "def", Name: objectOwes(m), Term: lends(append([]string{"#f"}, xs...), call), Made: true})
		give = lends(xs, host(core.App(core.Name(objectOwes(m)), append([]*core.Term{core.Name("#f")}, call.Kids[1:]...)...)))
	}
	q := objectClaim(i, m, false)
	if tg.claimOptions(q) {
		held, rq, err := tg.encodeCallback(q, give, false)
		if err != nil {
			return err
		}
		raw := tg.Callbacks[rq]
		for _, o := range []bool{false, true} { // the host's own claim is the one the call is held to
			raw.Ordered = o
			tg.Callbacks[objectClaim(i, m, o)] = raw
		}
		delete(tg.Callbacks, rq)
		give = held
	}
	tg.Defs[comp] = append(tg.Defs[comp], core.Form{Kind: "def", Name: objectHeld(m), Term: core.Fn([]string{"#f"}, give), Made: true})
	return nil
}

// promisedOf is what a header claims of its results: what it says of what it is given is the host's to its caller, that it changes and keeps none of it, and a function given
// can do neither to a table it only reads.
func promisedOf(p Prim) *core.Term {
	if p.Ensures == nil {
		return nil
	}
	var out *core.Term
	for _, c := range conjuncts(p.Ensures) {
		if slices.ContainsFunc(p.Names, func(n string) bool {
			at := slices.Index(p.Names, n)
			return saysOf(c, n+"'") && !strings.HasPrefix(p.Args[at], "buffer ")
		}) || saysOf(c, core.GivenName) {
			continue
		}
		if out == nil {
			out = c
		} else {
			out = core.App(core.Name("if"), out, c, core.Bool(false))
		}
	}
	return out
}

func tupleOf(t *core.Term) ([]*core.Term, bool) {
	if t == nil {
		return nil, false
	}
	return tupleComponents(t)
}

// HandedBack is the statement that a table a host lent a function is the host's again, as the function left it: what observes its last stores, and no text.
const HandedBack = "#handed-back"

// answersApart is a method's declaration with what it answers alone in its result: a caller's view has each table lent first there, as the call left it (ADR 0070), which is
// `p'` to who writes it.
func answersApart(p Prim) Prim {
	if len(p.InPlace) == 0 {
		return p
	}
	back := map[int]string{}
	for _, ip := range p.InPlace {
		back[ip.Result] = p.Names[ip.Arg]
	}
	sub, said := map[string]*core.Term{}, map[string]string{}
	keep := func(n int) (at []int) {
		for j := range n {
			if x, ok := back[j]; ok {
				sub[core.ResultComponent(j)] = core.Name(x + "'")
				continue
			}
			sub[core.ResultComponent(j)] = core.Name(core.ResultComponent(len(at)))
			said[core.ResultComponent(len(at))] = p.Said[core.ResultComponent(j)]
			at = append(at, j)
		}
		return at
	}
	alone := func(n int) {
		if n == 1 { // one result alone is `result`
			for j, t := range sub {
				if t.Name == core.ResultComponent(0) {
					sub[j], said[core.ResultName] = core.Name(core.ResultName), said[core.ResultComponent(0)]
				}
			}
		}
	}
	if cs, ok := tupleOf(p.Retract); ok {
		var rest []*core.Term
		for _, j := range keep(len(cs)) {
			rest = append(rest, cs[j])
		}
		if alone(len(rest)); len(rest) == 1 {
			p.Retract = rest[0]
		} else {
			k := p.Retract.Params[0]
			p.Retract = core.Fn([]string{k}, core.App(core.Name(k), rest...))
		}
	} else if len(p.Results) > 0 {
		var rest []string
		for _, j := range keep(len(p.Results)) {
			rest = append(rest, p.Results[j])
		}
		if alone(len(rest)); len(rest) == 1 {
			p.Result, p.Results = rest[0], nil
		} else {
			p.Results = rest
		}
	} else { // it answers the table alone
		p.Result = ""
		sub[core.ResultName] = core.Name(back[0] + "'")
	}
	p.Ensures, p.Said = core.Rename2(p.Ensures, sub), said
	return p
}

func saysOf(t *core.Term, n string) bool {
	return t != nil && n != "" && (t.Kind == core.KName && (t.Name == n || t.Name == n+"'") || slices.ContainsFunc(t.Kids, func(k *core.Term) bool { return saysOf(k, n) }))
}

// Methods is the methods of the interface a host's parameter is of, where a program may be one, and the module each one's definition is in.
func (tg *Target) Methods(p Prim, i int) (ms []string, comp string, ok bool) {
	if i >= len(p.Args) {
		return nil, "", false
	}
	ms, ok = tg.Objects[p.Args[i]]
	comp, _ = companionOf(p.Args[i])
	return ms, comp, ok
}

// LentTo says of each parameter of an interface's method whether it is lent to be written, nil where none is.
func (tg *Target) LentTo(i, m string) (into []bool) {
	for k, t := range tg.Callbacks[objectClaim(i, m, false)].Types {
		if strings.HasPrefix(t, "buffer ") {
			if into == nil {
				into = make([]bool, len(tg.Callbacks[objectClaim(i, m, false)].Types))
			}
			into[k] = true
		}
	}
	return into
}

// ObjectHeld is the definition a method's function is given through.
func ObjectHeld(comp, m string) string { return comp + "." + objectHeld(m) }

// OverObject is F_i, F at a record of functions in its i-th argument: the first method's function stands there and the others after the last argument, so no other's place moves.
func (tg *Target) OverObject(f string, p Prim, i int) (string, error) {
	name := fmt.Sprintf("%s%s%d", f, objectMark, i)
	if _, ok := tg.Prims.Get(name); ok {
		return name, nil
	}
	of := p.Args[i]
	ms := tg.Objects[of]
	x := ""
	if i < len(p.Names) {
		x = p.Names[i]
	}
	if len(p.Results) > 0 && len(p.InPlace) > 0 && len(ms) > 1 {
		return "", fmt.Errorf("%s writes what it is lent, and its %s of %d methods is not built", core.ShowName(f), x, len(ms))
	}
	at := make([]int, len(ms))
	at[0] = i
	v := p
	v.Name = name
	v.Args, v.Names = slices.Clone(p.Args), slices.Clone(p.Names)
	for k := 1; k < len(ms); k++ {
		at[k] = len(v.Args)
		v.Args, v.Names = append(v.Args, ""), append(v.Names, "")
	}
	if p.Kind == "stmt" && p.Value == i && p.Result == of { // it answers the object it was given, and a record is none after the call
		v.Result = core.UnitType
	}
	v.Kept, v.Back = map[int]bool{}, map[string]bool{}
	for k := range p.Kept {
		v.Kept[k] = true
	}
	for n := range p.Back {
		v.Back[n] = true
	}
	back := x != "" && p.Back[x]
	delete(v.Back, x)
	for k, m := range ms {
		v.Args[at[k]] = CallbackPrefix + objectClaim(of, m, p.InTurn[i])
		v.Names[at[k]] = x + "." + m
		if back {
			v.Back[v.Names[at[k]]] = true
		} else {
			v.Kept[at[k]] = true
		}
	}
	// and what F asks of it, `where 1 <= length(h)`, is asked of what its own method answers there
	var others *core.Term
	for _, c := range whereOf(p) {
		for sp, m := range tg.sizesOf {
			if i, s, _ := strings.Cut(sp, "\x00"); i == of {
				c = answered(c, x, func(t string) string {
					if t == s {
						return x + "." + m
					}
					return ""
				})
			}
		}
		if others == nil {
			others = c
		} else {
			others = core.App(core.Name("if"), others, c, core.Bool(false))
		}
	}
	v.Where = others
	m, imports, err := tg.objectMade(of, ms, at, !back)
	if err != nil {
		return "", err
	}
	hole := fmt.Sprintf("%%[%d]s", i+1)
	form := indexed(p.Form)
	v.Form = strings.ReplaceAll(form, hole, m.Text)
	v.Objs = append(slices.Clone(p.Objs), m)
	if !strings.Contains(form, hole) {
		return "", fmt.Errorf("%s's text names no place for %s: a record of functions there is not built", core.ShowName(f), x)
	}
	v.Externs, v.TypeImports = append(slices.Clone(p.Externs), m.Clause), append(slices.Clone(p.TypeImports), imports...)
	tg.SetPrim(name, v)
	tg.Names = append(tg.Names, name)
	lendable := len(p.InPlace) == 0 // what its functions write may be a buffer (lend.go), where each function of the call is in order and none is kept
	var fns []int
	for k, a := range v.Args {
		if q, ok := strings.CutPrefix(a, CallbackPrefix); ok {
			fns = append(fns, k)
			lendable = lendable && !v.Kept[k] && tg.Callbacks[q].InOrder()
		}
	}
	if lendable {
		for n := 1; n <= LendMost; n++ {
			if err := tg.lendVariant(name, v, fns, n); err != nil {
				return "", err
			}
		}
	}
	return name, nil
}

// indexed is a template whose places are filled in order, each now by its number: `%s, %s` is `%[1]s, %[2]s`.
func indexed(form string) string {
	var b strings.Builder
	n := 0
	for k := 0; k < len(form); k++ {
		if form[k] == '%' && k+1 < len(form) {
			if form[k+1] == 's' {
				n++
				fmt.Fprintf(&b, "%%[%d]s", n)
			} else {
				b.WriteString(form[k : k+2])
			}
			k++
			continue
		}
		b.WriteByte(form[k])
	}
	return b.String()
}

// objectMade is the host's text of an I made of the functions at the given arguments, the clauses it needs, and the packages its types are of. In Go it is a type whose
// methods call the functions it holds, as http.HandlerFunc. One the host keeps may be asked of a value of the type it made
// itself, which holds none (flag.PrintDefaults makes a zero flag.Value to see what it says): it answers zeros.
func (tg *Target) objectMade(of string, ms []string, at []int, kept bool) (made Made, imports []string, err error) {
	var text, name string
	var hosts []string
	var given [][]string
	b, err := tg.ResolveBackend()
	if err != nil {
		return Made{}, nil, err
	}
	comp, _ := companionOf(of)
	host := func(m string) (name, form string) { // the method's name is its declaration's text's, `%s.Write(%s)`
		if p, ok := tg.Prims.Get(comp + "." + m); ok || func() bool { p, ok = tg.Prims.Get(RawName(comp + "." + m)); return ok }() {
			if _, rest, ok := strings.Cut(p.Form, "."); ok {
				if n, _, ok := strings.Cut(rest, "("); ok {
					return n, p.Form
				}
			}
		}
		return m, ""
	}
	hole := func(k int) string { return fmt.Sprintf("%%[%d]s", at[k]+1) }
	if b != "go" {
		return Made{}, nil, fmt.Errorf("a record of functions is given as a %s, and on target %s it is not built: it is Go's, whose interfaces ask for it", core.ShowSet(of), tg.Name)
	}
	for _, w := range strings.FieldsFunc(strings.TrimPrefix(of, "go/"), func(r rune) bool { return r == '/' || r == '.' }) {
		name += strings.ToUpper(w[:1]) + w[1:]
	}
	see := func(ty string) string {
		if p := hostPackage(ty); p != "" && !slices.Contains(imports, p) {
			imports = append(imports, p)
		}
		return tg.ty(ty)
	}
	if kept {
		name += "Kept"
	}
	named := func(n string, taken ...string) string { // a name of the program's or the host's as Go's, `type` none of them
		if !token.IsIdentifier(n) || slices.Contains(taken, n) {
			return n + "_"
		}
		return n
	}
	var fields, methods, holes []string
	for k, m := range ms {
		c := tg.Callbacks[objectClaim(of, m, false)]
		h, form := host(m)
		var ts, ps, as, rs []string
		hs := make([]string, len(c.Types))
		for j, t := range c.Types {
			n := named(core.Spell(c.Params[j]), "o")
			if !token.IsIdentifier(n) {
				n = fmt.Sprintf("a%d", j+1)
			}
			ty, arg := see(t), n
			if w := convertedAt(form, j+1); w != "" && w != ty {
				hs[j], ty, arg = w, w, ty+"("+n+")"
			}
			ts, as, ps = append(ts, see(t)), append(as, arg), append(ps, n+" "+ty)
		}
		for j, t := range AnswerSets(c.Result) {
			if r := see(t); kept {
				rs = append(rs, fmt.Sprintf("r%d %s", j+1, r))
			} else {
				rs = append(rs, r)
			}
		}
		answers := strings.Join(rs, ", ")
		if len(rs) > 1 || kept && len(rs) > 0 {
			answers = "(" + answers + ")"
		}
		hosts, given = append(hosts, h), append(given, hs)
		f := named(strings.ToLower(h[:1]) + h[1:])
		if f == h {
			f += "_"
		}
		plain := make([]string, 0, len(rs))
		for _, t := range AnswerSets(c.Result) {
			plain = append(plain, see(t))
		}
		gives := strings.Join(plain, ", ")
		if len(plain) > 1 {
			gives = "(" + gives + ")"
		}
		fields, holes = append(fields, f+" func("+strings.Join(ts, ", ")+") "+gives), append(holes, hole(k))
		body := "o." + f + "(" + strings.Join(as, ", ") + ")"
		if len(rs) > 0 {
			body = "return " + body
		}
		if kept {
			body = "if o." + f + " == nil {\nreturn\n}\n" + body
		}
		methods = append(methods, "func (o *"+name+") "+h+"("+strings.Join(ps, ", ")+") "+answers+" {\n"+body+"\n}")
	}
	text = "type " + name + " struct {\n" + strings.Join(fields, "\n") + "\n}\n\n" + strings.Join(methods, "\n\n")
	out, err := format.Source([]byte("package p\n\n" + text))
	if err != nil {
		return Made{}, nil, fmt.Errorf("the %s made of a record is no text of Go's: %w\n%s", core.ShowSet(of), err, text)
	}
	clause := strings.TrimSpace(strings.TrimPrefix(string(out), "package p"))
	return Made{Text: "&" + name + "{" + strings.Join(holes, ", ") + "}", Clause: clause, Name: name, Hosts: hosts, Given: given, At: at, Kept: kept}, imports, nil
}

// convertedAt is the number type of Go's that a declaration's text gives its argument k in, `int64(${off})`: what a method of the program's takes there, for Go asks a method's types to be the interface's
// own. "" where the text gives it as it is.
func convertedAt(form string, k int) string {
	if PlantMethodAsHeld {
		return ""
	}
	m := regexp.MustCompile(`\b(u?int(?:8|16|32|64)?|float32|float64)\(` + regexp.QuoteMeta(fmt.Sprintf("%%[%d]s", k+1)) + `\)`).FindStringSubmatch(indexed(form))
	if m == nil {
		return ""
	}
	return m[1]
}

// PlantMethodAsHeld writes a method's numbers in the types the program holds them in, whatever the interface's: Go refuses the text (TestAnArchiveInPieces).
var PlantMethodAsHeld bool

// itself ends the name of the operation that answers an object as it is given.
const itself = ".#itself"

// Itself is the identity at an interface: at a record of functions it is the making of the host's object and nothing else, what a definition answers where the host is not called yet (ADR 0289).
func (tg *Target) Itself(set string) (string, Prim) {
	n := set + itself
	p, ok := tg.Prims.Get(n)
	if !ok {
		p = Prim{Name: n, Args: []string{set}, Names: []string{"x"}, Result: set, Kind: "expr", Form: "%s"}
		tg.SetPrim(n, p)
	}
	return n, p
}

// objectMark is before the place of an object in the name of an operation at it.
const objectMark = "#object"

// HandBack is the statement by which a function gives a table it is lent back to its host, by the table's set.
func (tg *Target) HandBack(ty string) string {
	name := HandedBack + ":" + ty
	if _, ok := tg.Prims.Get(name); !ok {
		tg.SetPrim(name, Prim{Name: name, Args: []string{ty}, Result: core.UnitType, Kind: "stmt", Form: " "})
	}
	return name
}

// Made is an object in a call's text: how it is written there with its type's clause, and by what a printer that writes the type itself writes it, the methods' names, where their functions are given, and the types the host gives their numbers in where the program holds them in another.
type Made struct {
	Text, Clause, Name string
	Hosts              []string
	Given              [][]string
	At                 []int
	Kept               bool
}

// Within are the declarations of a module.
func (tg *Target) Within(mod string) []string {
	if v, ok := tg.Cache().Load(withinKey(mod)); ok {
		return v.([]string)
	}
	var out []string
	for n := range tg.Prims.All() {
		if moduleOf(n) == mod {
			out = append(out, n)
		}
	}
	for _, f := range tg.Defs[mod] { // one that takes an Option is a definition over the host's (retract.go)
		if f.Kind == "def" {
			out = append(out, mod+"."+f.Name)
		}
	}
	slices.Sort(out)
	out = slices.Compact(out)
	tg.Cache().Store(withinKey(mod), out)
	return out
}

type withinKey string

// MembersOf are what a record given as the product of module mod may have, each by its label: all of them, on a part of the target too, which has only what the program mentions (loadpart.go)
// and says what the whole says.
func (tg *Target) MembersOf(mod string) []string {
	names, part := tg.recordNames[mod]
	if !part {
		for _, n := range tg.Within(mod) {
			names = append(names, oneSpelling(strings.TrimPrefix(n, mod+".")))
		}
	}
	set := map[string]bool{}
	for _, n := range names {
		if s, ok := strings.CutPrefix(n, "set_"); ok {
			set[s] = true
		} else if s, ok := strings.CutPrefix(n, "set"); ok && s != "" && s[0] >= 'A' && s[0] <= 'Z' {
			set[s] = true
		}
	}
	var out []string
	for s := range set {
		whole := true // set_headers_Record is another way to write headers
		for i := range s {
			whole = whole && !(s[i] == '_' && set[s[:i]])
		}
		if whole {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return out
}

// PlantMembersOfThePart says of a product the members the part has, those the program mentions (TestAPayloadsRefusalIsInTheProgramsWords).
var PlantMembersOfThePart bool

// CompanionOf is the module of an interface's methods.
func (tg *Target) CompanionOf(i string) string {
	c, _ := companionOf(i)
	return c
}
