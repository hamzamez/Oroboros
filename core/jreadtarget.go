package core

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

// READING A TARGET FILE OR FRAGMENT IN J (spec/j.md §2.1–2.5, §2.11–2.12): the
// inverse of target.go. It gives the raw forms the target loader reads today
// (emit/target.go), each a datum of today's notation: a host declaration a
// `sig` with its host body, a set's carrier a `type`, a constant a `const`, an
// inclusion `implements`, the model's data in its words. A definition inside a
// fragment is a program's, read by ReadProgram and carried as D's term.

func readTarget(im *Imports, src, target, dir, root string) ([]*Term, error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{imports: im, toks: toks, sets: map[string]string{"Option": "option"}, folded: map[Expr]*big.Int{}, indexed: map[Expr]bool{}, target: true}
	p.registerSets(src, dir, root)
	p.x86 = numberedHoles(target)
	forms, err := p.targetForms()
	if err != nil {
		return nil, err
	}
	if target == "" {
		return Data(forms), nil
	}
	return []*Term{app(append([]*Term{Name("target"), Name(target)}, Data(forms)...)...)}, nil
}

// readTargetForms is a target file's forms, its abstract syntax (targetforms.go).
func readTargetForms(im *Imports, src, target, dir, root string) ([]TargetForm, error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	p := &parser{imports: im, toks: toks, sets: map[string]string{"Option": "option"}, folded: map[Expr]*big.Int{}, indexed: map[Expr]bool{}, target: true}
	p.registerSets(src, dir, root)
	p.x86 = numberedHoles(target)
	return p.targetForms()
}

// targetForms is the file's forms, each module's axioms lifted to its top level.
func (p *parser) targetForms() ([]TargetForm, error) {
	forms, err := p.targetItems()
	if err != nil {
		return nil, err
	}
	return liftAxioms(forms), nil
}

func app(ks ...*Term) *Term { return &Term{Kind: KApp, Kids: ks} }

func (p *parser) targetItems() ([]TargetForm, error) {
	var out []TargetForm
	for {
		p.endOfStatement()
		if p.peek().kind == tEOF || p.is("}") {
			return out, nil
		}
		f, err := p.targetItem()
		if err != nil {
			return nil, err
		}
		// AN INLINE CLAIM's own declaration, before the signature that names it
		out = append(out, p.pending...)
		p.pending = nil
		// A `pub` DECLARATION is its forms and its marker
		if g, ok := f.(formGroup); ok {
			out = append(out, g...)
			continue
		}
		// A DEFINITION WITH A HEADER is two forms, its `sig` and its `def`.
		if t := datumOf(f); t != nil && t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName && t.Kids[0].Name == programGroup {
			for _, k := range t.Kids[1:] {
				out = append(out, Datum{k})
			}
			continue
		}
		out = append(out, f)
	}
}

// programGroup wraps the forms one program definition in a target file reads
// as (targetItem); targetItems takes them apart.
const programGroup = "‹program›"

// liftAxioms takes each inclusion out of the module J writes it in, to the
// file's top level with its type's whole name, `(implements P.T I…)`, where the
// loader reads it: one law, ADR 0064 item 9, an inclusion is an axiom of the
// model, wherever it is written.
func liftAxioms(forms []TargetForm) []TargetForm {
	var out, lifted []TargetForm
	var walk func(m ModuleForm, path string) ModuleForm
	walk = func(m ModuleForm, path string) ModuleForm {
		p := m.Path
		if path != "" && !strings.Contains(p, "/") {
			p = path + "/" + p
		}
		kept := ModuleForm{Target: m.Target, Path: m.Path}
		for _, k := range m.Items {
			switch k := k.(type) {
			case ModuleForm:
				kept.Items = append(kept.Items, walk(k, p))
				continue
			case Datum:
				if head(k.T) == "implements" {
					ax := append([]*Term{k.T.Kids[0], Name(p + "." + k.T.Kids[1].Name)}, k.T.Kids[2:]...)
					lifted = append(lifted, Datum{app(ax...)})
					continue
				}
			}
			kept.Items = append(kept.Items, k)
		}
		return kept
	}
	for _, f := range forms {
		if m, ok := f.(ModuleForm); ok && m.Target == "" {
			out = append(out, walk(m, ""))
			continue
		}
		out = append(out, f)
	}
	return append(out, lifted...)
}

func (p *parser) targetItem() (TargetForm, error) {
	start, marked := p.peek().pos, p.is("pub")
	f, err := p.targetItemAt()
	if err == nil && p.pubStarts != nil && !marked && p.inModule > 0 && len(itemNames(f.Datum())) > 0 {
		*p.pubStarts = append(*p.pubStarts, start)
	}
	return f, err
}

// A TARGET MODULE'S INTERFACE IS WHAT IT MARKS `pub` (ADR 0078, as every module's; set-aside-2026-12-07 item 1, hamza:
// "I like pub better it is consistent"): `pub` before a declaration a program may name puts it in the module's
// interface, a `(pub NAME…)` form beside it, which the loader reads per module (emit's declareModule). An unmarked one is
// the target's own: its definitions may use it, a program may not name it.
func (p *parser) pubItem() (TargetForm, error) {
	if p.inModule == 0 {
		return nil, p.errorf("`pub` marks a module's member: a declaration outside a module is the target's realization, " +
			"no program's to name")
	}
	f, err := p.targetItemAt()
	if err != nil {
		return nil, err
	}
	t := f.Datum()
	names := itemNames(t)
	if len(names) == 0 {
		return nil, p.errorf("`pub` marks a declaration a program may name (a function, a definition, a set or a constant), not %s", ShowTerm(t))
	}
	var forms formGroup
	if g, ok := f.(formGroup); ok {
		forms = append(forms, g...) // a definition's forms
	} else if d := datumOf(f); d != nil && d.Kind == KApp && len(d.Kids) > 0 && d.Kids[0].Kind == KName && d.Kids[0].Name == programGroup {
		for _, k := range d.Kids[1:] {
			forms = append(forms, Datum{k})
		}
	} else {
		forms = append(forms, f) // a node stays one
	}
	pub := []*Term{Name("pub")}
	for _, n := range names {
		pub = append(pub, Name(n))
	}
	return append(forms, Datum{app(pub...)}), nil
}

// ItemNames are the names a target item declares that a program may name: a host function's (`sig`), a definition's
// (`def`, `sig`), a constant's, a set's (`type`, a named claim), a spec's: a module's members (ADR 0078).
func ItemNames(t *Term) []string { return itemNames(t) }

func itemNames(t *Term) []string {
	if t == nil || t.Kind != KApp || len(t.Kids) == 0 || t.Kids[0].Kind != KName {
		return nil
	}
	if t.Kids[0].Name == programGroup {
		var out []string
		seen := map[string]bool{}
		for _, k := range t.Kids[1:] {
			for _, n := range itemNames(k) {
				if !seen[n] {
					seen[n] = true
					out = append(out, n)
				}
			}
		}
		return out
	}
	switch t.Kids[0].Name {
	case "sig", "def", "const", "type", "callback-set":
		if len(t.Kids) > 1 {
			if n := declName(t.Kids[1]); n != "" {
				return []string{n}
			}
		}
	}
	return nil
}

// TargetItemStarts is, of a target file or a fragment, the offset of each item a module declares that a program may
// name: where the migration puts `pub` (ADR 0078 for targets). Items already marked are not listed.
func TargetItemStarts(src, target, dir, root string) ([]int, error) {
	toks, err := lex(src)
	if err != nil {
		return nil, err
	}
	var starts []int
	p := &parser{toks: toks, sets: map[string]string{"Option": "option"}, folded: map[Expr]*big.Int{}, indexed: map[Expr]bool{}, target: true, pubStarts: &starts}
	p.registerSets(src, dir, root)
	p.x86 = numberedHoles(target)
	if _, err := p.targetItems(); err != nil {
		return nil, err
	}
	return starts, nil
}

func (p *parser) targetItemAt() (TargetForm, error) {
	switch {
	case p.accept("pub"):
		return p.pubItem()
	case p.accept("module"):
		path := p.path()
		p.inModule++
		inner, err := p.bracedItems()
		p.inModule--
		if err != nil {
			return nil, err
		}
		return ModuleForm{Path: path, Items: inner}, nil
	case p.accept("provides"):
		target := p.next().text
		path := p.path()
		saved := p.x86
		p.x86 = numberedHoles(target)
		p.inModule++
		inner, err := p.bracedItems()
		p.inModule--
		p.x86 = saved
		if err != nil {
			return nil, err
		}
		return ModuleForm{Target: target, Path: path, Items: inner}, nil
	case p.is("set") && p.peekN(1).kind != tSym:
		return p.hostSet()
	case p.is("fn") && p.isProgramDef(),
		(p.peek().kind == tIdent || p.peek().kind == tQuoted) && p.peekN(1).text == "=" && p.peekN(1).kind == tSym:
		// A PROGRAM'S DEFINITION IN A TARGET, D_T (target-system.md §6): the program reader's, its forms D's with their
		// trees (core.DefForm), as a program's are; ALL of them, a header with its body (llvm-2026-11-02)
		ds, _, err := p.item()
		if err != nil {
			return nil, err
		}
		// D'S REFUSAL IS THE TARGET'S: DeclTerms ignored it, so a definition D refused (a binder of a language name, a local
		// recursion) vanished, and a program calling it heard only "not bound" (targetforms-2026-12-11)
		ts, fs, err := DeclForms(ds)
		if err != nil {
			return nil, err
		}
		g := make(formGroup, len(ts))
		for i := range ts {
			g[i] = DefForm{T: ts[i], F: fs[i]}
		}
		return g, nil
	case p.is("fn") && !p.isProgramDef():
		// A HOST DECLARATION is a definition with a host body, read into its tree (core.HostDeclForm); a header with no
		// body, an operation symbol (ADR 0093), stays a datum
		t, err := p.hostFn()
		if err != nil {
			return nil, err
		}
		if hostWord(t) == "sig" && HasHostBody(t) {
			return hostDeclOf(t), nil
		}
		return Datum{t}, nil
	}
	t, err := p.targetDatumAt()
	if err != nil {
		return nil, err
	}
	return Datum{t}, nil
}

// targetDatumAt reads a form that has no node of its own yet, as its datum.
func (p *parser) targetDatumAt() (*Term, error) {
	switch {
	case p.accept("use"):
		u := []*Term{Name("use"), Name(p.path())}
		if p.accept("as") {
			u = append(u, Name("as"), Name(p.next().text))
		}
		return app(u...), nil
	case p.is("fn"):
		return p.hostFn()
	case goneWord[p.peek().text] != "" && (p.peekN(1).kind == tIdent || p.peekN(1).kind == tQuoted):
		return nil, p.gone()
	case p.accept("axiom"):
		if p.is("∀") {
			return p.axiomForm()
		}
		t := p.rawName(p.next())
		if err := p.expect("⊆"); err != nil {
			return nil, err
		}
		out := []*Term{Name("implements"), t}
		for {
			out = append(out, p.rawName(p.next()))
			if !p.accept("∩") {
				break
			}
		}
		return app(out...), nil
	}
	t := p.peek()
	if (t.kind == tIdent || t.kind == tQuoted) && p.peekN(1).text == "∈" {
		return p.hostConst()
	}
	// A C TYPE'S LAYOUT, `repr NAME c(l₁, …, lₙ) [pack(p)]` (llvm.md §6b, ADR
	// 0128 item 8): the representation of the record set NAME at a C boundary,
	// its fields in the C definition's order, read before the model's `repr`.
	if t.kind == tIdent && t.text == "repr" && p.peekN(1).kind == tIdent && p.peekN(2).text == "c" && p.peekN(3).text == "(" {
		return p.cLayout()
	}
	if t.kind == tIdent {
		switch t.text {
		case "repr", "backend", "link", "build", "artifact", "data", "glue", "triple", "cpu", "runtime", "window", "console",
			"underlying", "max_len", "big_repr", "int_repr":
			return p.modelForm()
		case "realize":
			return p.realizeForm()
		}
	}
	return nil, p.errorf("%s begins no form of a target file", t)
}

func (p *parser) bracedItems() ([]TargetForm, error) {
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	p.open(false)
	inner, err := p.targetItems()
	if err != nil {
		return nil, err
	}
	p.close()
	return inner, p.expect("}")
}

// rawName is a name in today's spelling: σ_J⁻¹, a quoted name as written, a
// qualified one joined by `.`; a set's name by the convention's inverse.
func (p *parser) rawName(t token) *Term {
	name := Unspell(t.text)
	if t.kind == tQuoted {
		name = t.text
		if !p.is(".") || p.peek().nl {
			// A QUOTED NAME IS THE NAME ITSELF (σ_J, spec/j.md §1.5): `Int` is
			// the language's set, and `` `Int` `` text/scanner's constant.
			return Name(name)
		}
	}
	for p.is(".") && !p.peek().nl {
		p.next()
		m := p.next()
		if m.kind == tQuoted {
			name += "." + m.text
		} else {
			name += "." + Unspell(m.text)
		}
	}
	return Name(p.setName(name))
}

// rawExpr reads an expression and gives today's datum for it.
func (p *parser) rawExprTerm() (*Term, error) {
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	return datum(e), nil
}

// datum is an expression a target file writes as the loader reads it: D of
// its tree, as ReadAll gives every datum of today's target files (a
// tuple's Church form, the connectives as `if`).
func datum(e Expr) *Term { return Desugar(e) }

// setDatum is today's spelling of a set a target file writes.
func (p *parser) setDatum(e Expr, mode string) *Term { return datum(p.toSet(e, mode)) }

// hostFn reads a host declaration, `fn NAME(params) (result) clauses { host … }`,
// or a λ returning one, `fn NAME(E ⊆ B) { fn(params) … { host … } }` (ADR 0066),
// into today's `sig`.
func (p *parser) hostFn() (*Term, error) {
	p.next()
	nt := p.next()
	name := Name(Unspell(nt.text))
	if nt.kind == tQuoted {
		name = Name(nt.text)
	}
	var statics []string
	var head *Term = name
	if p.peekStatic() {
		p.next()
		heads := []*Term{name}
		for !p.is(")") {
			n := p.next().text
			statics = append(statics, n)
			if p.accept("⊆") {
				b, err := p.expr()
				if err != nil {
					return nil, err
				}
				heads = append(heads, app(Name(n), app(Name("subsets"), p.setDatum(b, ""))))
			} else if p.accept("∈") {
				b, err := p.expr()
				if err != nil {
					return nil, err
				}
				heads = append(heads, app(Name(n), p.setDatum(b, "")))
			} else {
				heads = append(heads, Name(n))
			}
			p.accept(",")
		}
		p.next()
		head = app(heads...)
		if err := p.expect("{"); err != nil {
			return nil, err
		}
		p.open(false)
		if err := p.expect("fn"); err != nil {
			return nil, err
		}
		sig, err := p.hostSigRest(head, statics)
		if err != nil {
			return nil, err
		}
		p.close()
		return sig, p.expect("}")
	}
	return p.hostSigRest(head, nil)
}

// startsItem are the words an item of a target file begins with.
var startsItem = map[string]bool{"pub": true, "fn": true, "set": true, "repr": true, "module": true, "provides": true, "use": true, "axiom": true, "notation": true, "realize": true}

// isProgramDef reports whether the `fn` ahead is a program's definition: its
// body, the first brace at depth zero, does not begin with `host`, and no λ
// inside it returns one (ADR 0066's static λ, whose body is `fn(…) … { host … }`).
func (p *parser) isProgramDef() bool {
	depth := 0
	for k := p.i + 1; k < len(p.toks); k++ {
		t := p.toks[k]
		// A HEADER WITH NO BODY ENDS WHERE THE NEXT ITEM BEGINS, a symbol of the logic or an operation another layer gives: the brace after it is the next item's
		if depth == 0 && k > p.i+1 && t.nl && startsItem[t.text] || depth == 0 && t.text == "}" {
			return false
		}
		switch t.text {
		case "(", "[":
			depth++
		case ")", "]":
			depth--
		case "{":
			if depth == 0 && t.kind == tSym {
				nx := p.toks[k+1]
				return nx.text != "host" && nx.text != "fn"
			}
		}
		if t.kind == tEOF {
			return false
		}
	}
	return false
}

// peekStatic reports whether a definition's parentheses bind sets: `(E ⊆ B)`,
// followed by a block holding a λ.
func (p *parser) peekStatic() bool {
	if !p.is("(") {
		return false
	}
	depth := 0
	for k := p.i; k < len(p.toks); k++ {
		switch p.toks[k].text {
		case "(":
			depth++
		case ")":
			depth--
			if depth == 0 {
				return k+2 < len(p.toks) && p.toks[k+1].text == "{" && p.toks[k+2].text == "fn"
			}
		}
	}
	return false
}

func (p *parser) hostSigRest(head *Term, statics []string) (*Term, error) {
	if err := p.expect("("); err != nil {
		return nil, err
	}
	p.open(true)
	var params []*Term
	var names []string
	// The `linear` parameters, in order: each is handed back first in the core's
	// threaded result (ADR 0052's borrow, ADR 0070), as its own storage or as the
	// storage the result `p'` names.
	type borrowed struct {
		name string
		set  Expr
		at   int
	}
	var linear []borrowed
	// AN ARROW AS A BINDER'S SET (j.md §2.4, ADR 0066 item 4; ADR 0175): a
	// callback parameter `f ∈ fn(x ∈ elems(a), …) (R) ordered calls 0..len(a)`,
	// a telescope, its sets naming the declaration's earlier binders. It is a
	// claim of its own, declared before this signature (p.pending), and two
	// facts recorded here: each claim parameter `x ∈ elems(a)` an element of the
	// table a, read (over i k…) with k −1 where a parameter is no table's
	// element; and `calls lo..len(a)`, the host's count at most a's length,
	// read (calls-len i k…).
	type overs struct {
		at     int
		tables []string
	}
	var over, callsLen []overs
	for !p.is(")") {
		n := p.name()
		names = append(names, n)
		if err := p.expect("∈"); err != nil {
			return nil, err
		}
		var s Expr
		if p.is("fn") && p.peekN(1).text == "(" {
			cname := declName(head) + "~" + Unspell(n) // `~` is no J name's character, and an IR identifier's
			claim, elems, counts, err := p.inlineClaim(cname, names[:len(names)-1], params)
			if err != nil {
				return nil, err
			}
			p.pending = append(p.pending, claim)
			if len(elems) > 0 {
				over = append(over, overs{len(names) - 1, elems})
			}
			if len(counts) > 0 {
				callsLen = append(callsLen, overs{len(names) - 1, counts})
			}
			s = &Var{Name: cname}
		} else {
			e, err := p.expr()
			if err != nil {
				return nil, err
			}
			s = e
		}
		if err := p.coreFormer(s); err != nil {
			return nil, err
		}
		mode := ""
		if p.is("linear") || p.is("kept") && !p.peek().nl {
			return nil, p.gone()
		}
		if p.is("inout") {
			mode = p.next().text
		}
		if mode == "inout" && isLent(p.toSet(s, "linear")) {
			mode = "linear" // a host's `inout` table is the table (ADR 0268 item 2): that it wants the table's address is its host text's to say
		}
		if p.is("kept") && !p.peek().nl {
			return nil, p.gone()
		}
		if mode == "linear" {
			linear = append(linear, borrowed{n, p.toSet(s, "linear"), len(names) - 1})
		}
		if p.is("over") {
			return nil, p.errorf("`over a` is j.md §2.4's arrow, the parameter's set: write " +
				"`f ∈ fn(x ∈ elems(a)) (…) calls 0..len(a)` (ADR 0175)")
		}
		params = append(params, ParamTerm(n, p.setDatum(s, mode)))
		if !p.accept(",") {
			break
		}
	}
	p.close()
	if err := p.expect(")"); err != nil {
		return nil, err
	}
	sig := []*Term{Name("sig"), head, app(params...)}
	result := ""
	p.resultHoles = nil
	// A GROUP RESULT `(q ∈ B, n ∈ N, r ∈ E)` is the tuple pattern of its components
	// (spec/j.md §2.4), its set the product B × N × E, and each named component
	// renamed in the `ensure` to its position (ResultComponent): `File.Read`'s
	// count is at most the length of the buffer it fills, io.Reader's law.
	var components map[string]string
	// AN _Out_ IS A RESULT (ADR 0131): a result the call writes `&r` is a cell
	// of the call, fresh, the host's to fill. The header states it as a result;
	// here it becomes a cell parameter after the declared ones, which a caller
	// omits and the state translation fills with `out T` (core/outcell.go), so
	// the call's value is the cells' values, then the C function's result.
	outs := p.cOutsAhead(names)
	var outsClause *Term
	if err := p.expect("("); err != nil {
		return nil, err
	}
	p.open(true)
	var parts []Expr
	var rnames []string
	if !p.is(")") {
		for {
			name := ""
			switch {
			case p.peek().kind == tIdent && p.peekN(1).text == "∈":
				name = p.next().text
				p.next()
			case p.peek().kind == tIdent && p.peekN(1).kind == tPrime && p.peekN(2).text == "∈":
				name = p.next().text + "'"
				p.next()
				p.next()
			}
			s, err := p.expr()
			if err != nil {
				return nil, err
			}
			if err := p.coreFormer(s); err != nil {
				return nil, err
			}
			// A PRIMED RESULT, `b' ∈ Array(V)`, is a buffer the host hands back, the core's (buffer V): the prime says it, and a
			// result takes no mode (ADR 0140, 0268)
			if p.is("linear") && !p.peek().nl {
				return nil, p.gone()
			}
			if strings.HasSuffix(name, "'") {
				if p.is("inout") && !p.peek().nl {
					return nil, p.errorf("`inout` on the result %s: a result takes no mode, and the prime says it is the parameter the host hands back, `(%s ∈ S)` (ADR 0268)", name, name)
				}
				s = p.toSet(s, "linear")
			}
			parts, rnames = append(parts, s), append(rnames, name)
			if !p.accept(",") {
				break
			}
		}
	}
	if len(outs) > 0 {
		var implicit []*Term
		for k := 0; k < len(parts) && k < len(rnames) && outs[rnames[k]]; k++ {
			names = append(names, Unspell(rnames[k]))
			params = append(params, ParamTerm(Unspell(rnames[k]), p.setDatum(parts[k], "inout")))
			implicit = append(implicit, Int(int64(len(params)-1)))
		}
		if len(implicit) != len(outs) {
			return nil, p.errorf("the results a C call writes `&r` lead the result tuple, in order, before the C function's own (ADR 0131 item 3)")
		}
		parts, rnames = parts[len(implicit):], rnames[len(implicit):]
		sig[2] = app(params...)
		outsClause = app(append([]*Term{Name("outs")}, implicit...)...)
	}
	// A RESULT WRITTEN AS A PRODUCT, `(A × B)`, is its factors, as the group
	// `(a ∈ A, b ∈ B)` is: one shape for several results (ADR 0051).
	if len(parts) == 1 && rnames[0] == "" {
		if a, ok := parts[0].(*Apply); ok {
			if v, ok := a.Fn.(*Var); ok && v.Name == "×" && len(a.Args) >= 2 {
				parts = append([]Expr(nil), a.Args...)
				rnames = make([]string, len(parts))
			}
		}
	}
	// THE THREADED RESULT (ADR 0070). The header is the caller's view: its result
	// is what the call gives, and a `linear` parameter is borrowed by reference
	// (ADR 0052 item 3). The core's is the state-passing translation's: each
	// borrowed buffer handed back first, then the rest, a unit dropped (B × 1 ≅ B).
	// A borrowed p with a result `p'` is handed back as the storage that result
	// names (a consume-and-return, an append); one with none is handed back as
	// its own storage (a write-borrow), recorded `(inplace j i)` for the IR.
	var threaded []Expr
	var tnames []string
	var inplace []*Term
	used := map[int]bool{}
	for _, b := range linear {
		at := -1
		for k, n := range rnames {
			if n == b.name+"'" {
				at = k
			}
		}
		if at >= 0 {
			threaded, tnames = append(threaded, parts[at]), append(tnames, rnames[at])
			used[at] = true
			continue
		}
		inplace = append(inplace, app(Name("inplace"), Int(int64(len(threaded))), Int(int64(b.at))))
		threaded, tnames = append(threaded, b.set), append(tnames, b.name+"'")
	}
	for k, part := range parts {
		if used[k] {
			continue
		}
		if strings.HasSuffix(rnames[k], "'") {
			return nil, p.errorf("the result %s names no `inout` parameter's storage", rnames[k])
		}
		if len(linear) > 0 && rnames[k] == "" && isBufferSet(part) {
			return nil, p.errorf("a buffer among the results of a declaration that borrows one: the header " +
				"is the caller's view (ADR 0070), so name it `p'` when the host hands back storage, " +
				"or leave it out when the host writes p in place")
		}
		threaded, tnames = append(threaded, part), append(tnames, rnames[k])
	}
	switch len(threaded) {
	case 0:
		sig = append(sig, app())
	case 1:
		result = tnames[0]
		sig = append(sig, p.resultDatum(threaded[0]))
	default:
		components = map[string]string{}
		p.resultHoles = map[string]string{}
		// A BUFFER WRITTEN IN PLACE HAS NO HOST VALUE (ADR 0070): the host's
		// destinations count only the other components.
		inPlaceAt := map[int]bool{}
		for _, ip := range inplace {
			inPlaceAt[int(ip.Kids[1].Int)] = true
		}
		host := 0
		for j, n := range tnames {
			if n != "" {
				components[Unspell(strings.TrimSuffix(n, "'"))+suffixOf(n)] = ResultComponent(j)
				// A TEMPLATE THAT ASSIGNS ITS RESULTS names each by its binder:
				// component j is destination %rj, exact when every component
				// is one host value, which ADR 0070's check holds a write-borrow
				// to (lib/os/java.oro's ReadAt).
				if !strings.HasSuffix(n, "'") {
					p.resultHoles[Unspell(n)] = fmt.Sprintf("r%d", host)
				}
			}
			if !inPlaceAt[j] {
				host++
			}
		}
		sig = append(sig, p.resultDatum(&Apply{Fn: &Var{Name: "×"}, Args: threaded}))
	}
	sig = append(sig, inplace...)
	if outsClause != nil {
		sig = append(sig, outsClause)
	}
	for _, w := range []struct {
		word string
		of   []overs
	}{{"over", over}, {"calls-len", callsLen}} {
		for _, o := range w.of {
			kids := []*Term{Name(w.word), Int(int64(o.at))}
			for _, tn := range o.tables {
				k := -1
				for j, n := range names {
					if n == tn {
						k = j
					}
				}
				if k < 0 && tn != "" {
					return nil, p.errorf("`elems(%s)` or `len(%s)` names no earlier parameter of this declaration", tn, tn)
				}
				kids = append(kids, Int(int64(k)))
			}
			sig = append(sig, app(kids...))
		}
	}
	p.close()
	if err := p.expect(")"); err != nil {
		return nil, err
	}
	for {
		switch {
		case p.is("pure") || p.is("index") || p.is("variadic") || p.is("throws"):
			// `throws`: the host signals failure by throwing, the declaration a Kleisli arrow whose run is the target's (ADR 0222)
			sig = append(sig, Name(p.next().text))
			continue
		case p.accept("where"):
			p.taking = true
			e, err := p.rawExprTerm()
			p.taking = false
			if err != nil {
				return nil, err
			}
			sig = append(sig, app(Name("where"), e))
			continue
		case p.accept("ensure"):
			p.ensures = true
			e, err := p.expr()
			p.ensures = false
			if err != nil {
				return nil, err
			}
			if result != "" {
				e = renameExpr(e, map[string]string{Unspell(strings.TrimSuffix(result, "'")) + suffixOf(result): ResultName})
			}
			if components != nil {
				e = renameExpr(e, components)
			}
			sig = append(sig, app(Name("ensures"), datum(e)))
			continue
		}
		break
	}
	// A HEADER WITH NO BODY is an operation symbol (ADR 0093): f ∈ (S → R) and
	// nothing more, which a glued fragment defines under the same header, or the
	// target is refused when it is loaded (emit's requirementsMet).
	if !p.is("{") {
		return app(sig...), nil
	}
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	p.open(false)
	host, err := p.hostBodyDatum(names, statics, result)
	if err != nil {
		return nil, err
	}
	p.close()
	if err := p.expect("}"); err != nil {
		return nil, err
	}
	return app(append(sig, host)...), nil
}

// resultDatum is today's spelling of a sig's result: a product as the list of
// its factors, `(int int)`, as today's `sig` writes several results.
func (p *parser) resultDatum(e Expr) *Term { return p.setDatum(e, "") }

// hostBodyDatum reads `host [KIND] "template" clauses…` into today's `(host …)`,
// its named splices back to today's positional holes.
func (p *parser) hostBodyDatum(params, statics []string, result string) (*Term, error) {
	if err := p.expect("host"); err != nil {
		return nil, err
	}
	out := []*Term{Name("host")}
	if p.is("expr") || p.is("stmt") {
		out = append(out, Name(p.next().text))
	}
	// A C FUNCTION BY ITS CALL, AS C WRITES IT (ADR 0094, 0131): `call F(a…)
	// [stdcall]`, F the C identifier, each argument one of five forms
	// read as a term over the parameters and results (llvm.md §6a):
	//   x          the parameter by its C type
	//   &x         (amp x): a struct parameter's const T*, or a cell's address
	//   &b[lo]     (elem b lo), a byte table's element's address
	//   len(s)     (len s), a byte table's length (ADR 0132)
	//   NULL       null
	// The spellings before ADR 0131 are refused naming these.
	if p.is("call") {
		p.next()
		if p.peek().kind == tString {
			return nil, p.errorf("a C function is called as C writes it, `call %s(…)` (ADR 0131), not `call \"%s\"`", p.peek().text, p.peek().text)
		}
		if p.peek().kind != tIdent {
			return nil, p.errorf("`host expr call F(…)` names the C function, got %s", p.peek())
		}
		c := []*Term{Name("call"), Str(p.next().text)}
		if p.accept("(") {
			args := []*Term{Name("args")}
			ident := func(what string) (string, error) {
				if p.peek().kind != tIdent {
					return "", p.errorf("%s takes a parameter, got %s", what, p.peek())
				}
				return Unspell(p.next().text), nil
			}
			for !p.is(")") {
				switch {
				case p.accept("&"):
					x, err := ident("&x")
					if err != nil {
						return nil, err
					}
					if p.accept("[") {
						lo, err := ident("&b[lo]")
						if err != nil {
							return nil, err
						}
						if !p.accept("]") {
							return nil, p.errorf("&b[lo] closes with `]`, got %s", p.peek())
						}
						args = append(args, app(Name("elem"), Name(x), Name(lo)))
					} else {
						args = append(args, app(Name("amp"), Name(x)))
					}
				case p.is("NULL"):
					p.next()
					args = append(args, Name("null"))
				case p.is("len") && p.peekN(1).text == "(":
					p.next()
					p.next()
					x, err := ident("len(s)")
					if err != nil {
						return nil, err
					}
					if !p.accept(")") {
						return nil, p.errorf("len(s) takes one parameter")
					}
					args = append(args, app(Name("len"), Name(x)))
				case p.is("size") && p.peekN(1).text == "(":
					// THE SIZE OF A STRUCT (ADR 0200): size(r), the layout's N of the
					// struct r, the C integer its prototype takes there
					p.next()
					p.next()
					x, err := ident("size(r)")
					if err != nil {
						return nil, err
					}
					if !p.accept(")") {
						return nil, p.errorf("size(r) takes one struct")
					}
					args = append(args, app(Name("size"), Name(x)))
				case p.is("ctx") && p.peekN(1).text == "(":
					// THE CONTEXT WORD (ADR 0143): ctx(f), the address of the
					// callback parameter f's environment, which C passes back
					p.next()
					p.next()
					f, err := ident("ctx(f)")
					if err != nil {
						return nil, err
					}
					if !p.accept(")") {
						return nil, p.errorf("ctx(f) takes one callback parameter")
					}
					args = append(args, app(Name("ctx"), Name(f)))
				case p.is("elem") && p.peekN(1).text == "(":
					return nil, p.errorf("an element's address is written as C writes it, `&b[lo]` (ADR 0131), not `elem(b, lo)`")
				case p.is("ref") && p.peekN(1).text == "(":
					return nil, p.errorf("a struct's const T* is written as C writes it, `&x` (ADR 0131), not `ref(x)`")
				case p.is("null"):
					return nil, p.errorf("C's null pointer is written `NULL` (ADR 0131)")
				case p.peek().kind == tIdent:
					args = append(args, Name(Unspell(p.next().text)))
				case p.peek().kind == tString:
					// A C STRING CONSTANT, the member a C function indexes by a name:
					// CreateWindowExA's class (ADR 0201)
					args = append(args, Str(p.next().text))
				case p.peek().kind == tInt || (p.is("-") && p.peekN(1).kind == tInt):
					// A CONSTANT, the member of a family a C function indexes by
					// it (ADR 0084's P5, ADR 0141): SendMessageA's message
					neg := p.accept("-")
					v, err := strconv.ParseInt(p.next().text, 0, 64)
					if err != nil {
						return nil, p.errorf("a C argument's constant is an integer: %v", err)
					}
					if neg {
						v = -v
					}
					args = append(args, Int(v))
				default:
					return nil, p.errorf("a C argument is a parameter, a constant, a string, &x, &b[lo], len(s), size(r), ctx(f) or NULL, got %s", p.peek())
				}
				if !p.accept(",") {
					break
				}
			}
			if !p.accept(")") {
				return nil, p.errorf("a C call's arguments end with `)`, got %s", p.peek())
			}
			c = append(c, app(args...))
		}
		if p.is("cdecl") {
			return nil, p.errorf("`cdecl` is C's default convention, which a C call states by naming none: " +
				"write `call F(…)` (the words audit's second pass, ADR 0174)")
		}
		if p.is("stdcall") {
			c = append(c, Name(p.next().text))
		}
		out = append(out, app(c...))
	} else if p.peek().kind == tString {
		tpl := p.next().text
		if h := strayHole(tpl, params, statics, result, p.resultHoles); h != "" && !PlantStrayHoleKept {
			return nil, p.errorf("the template's ${%s} is no parameter's place: its header has %s; a `${` of the host's own is written `$${`", h, saidNames(params))
		}
		out = append(out, Str(positionalHoles(tpl, params, statics, result, p.x86, p.resultHoles)))
	}
	for !p.is("}") && !p.lineEnds() {
		switch {
		case p.is("jump"):
			return nil, p.errorf("`jump` was the MASM backend's branching predicate, retired with it " +
				"(ADR 0080; ADR 0174): no target reads it")
		case p.is("import") || p.is("lib") || p.is("checked"):
			word := p.next().text
			c := []*Term{Name(word)}
			for !p.is("}") && !p.lineEnds() && (p.peek().kind == tString || (word == "checked" && p.peek().kind == tIdent)) {
				t := p.next()
				if t.kind == tString {
					s := t.text
					if word == "jump" && len(c) == 2 {
						s = positionalHoles(s, params, statics, result, p.x86, p.resultHoles)
					}
					c = append(c, Str(s))
				} else {
					// a checked form may be another module's, `checked lang.add_exact`:
					// a term over this module's operations (templates-research §3)
					name := Unspell(t.text)
					for p.is(".") && p.peekN(1).kind == tIdent {
						p.next()
						name += "." + Unspell(p.next().text)
					}
					c = append(c, Name(name))
				}
				if word != "import" && word != "jump" {
					break
				}
			}
			out = append(out, app(c...))
		case p.accept("comma_ok"):
			out = append(out, app(Name("comma-ok")))
		case p.is("segment"):
			// THE CALL OVER A SEGMENT of the one parameter whose ends it names, where the
			// host has no value for b[lo:hi] (ADR 0190 item 1): `${b.lo}` and `${b.hi}`
			// are the segment's ends in the whole table `${b}`.
			p.next()
			if p.peek().kind != tString {
				return nil, p.errorf("`segment` takes the call over a segment, a template (ADR 0190 item 1), got %s", p.peek())
			}
			tpl := p.next().text
			at := -1
			for k, n := range params {
				if strings.Contains(tpl, "${"+Spell(n)+".lo}") && strings.Contains(tpl, "${"+Spell(n)+".hi}") {
					if at >= 0 {
						return nil, p.errorf("a `segment` call names the ends of one parameter, and this one names %s's and %s's", params[at], n)
					}
					at = k
				}
			}
			if at < 0 {
				return nil, p.errorf("a `segment` call names its segment's ends, `${b.lo}` and `${b.hi}`, b a lent parameter (ADR 0190 item 1)")
			}
			b := Spell(params[at])
			tpl = strings.NewReplacer("${"+b+".lo}", "${`"+b+".lo`}", "${"+b+".hi}", "${`"+b+".hi`}").Replace(tpl)
			ps := append([]string(nil), params[:at+1]...)
			ps = append(append(ps, b+".lo", b+".hi"), params[at+1:]...)
			if h := strayHole(tpl, ps, statics, result, p.resultHoles); h != "" && !PlantStrayHoleKept {
				return nil, p.errorf("the template's ${%s} is no parameter's place: its header has %s; a `${` of the host's own is written `$${`", h, saidNames(params))
			}
			out = append(out, app(Name("segment"), Int(int64(at)),
				Str(positionalHoles(tpl, ps, statics, result, p.x86, p.resultHoles))))
		case p.accept("niche"):
			// A FAILED CALL'S VALUE, the declaration's own (ADR 0146 item 4):
			// `niche NULL` or `niche -1`, the point of the host's set its
			// `Option` result's none is
			switch {
			case p.is("NULL"):
				p.next()
				out = append(out, app(Name("niche"), Name("NULL")))
			case p.is("-") && p.i+1 < len(p.toks) && p.toks[p.i+1].text == "1":
				p.next()
				p.next()
				out = append(out, app(Name("niche"), Int(-1)))
			default:
				return nil, p.errorf("a declaration's niche is NULL or -1 (ADR 0146), got %s", p.peek())
			}
		default:
			return nil, p.errorf("%s in a host body", p.peek())
		}
	}
	return app(out...), nil
}

// numberedHoles reports a target whose templates number their holes: the LLVM
// layer and the target that glues it (docs/spec/llvm.md §6, ADR 0093), whose
// templates are instruction sequences that name operands out of order and their
// result. By name, as WriteProgram's layout is (inventory.md §6's finding): the
// reader runs before a fragment's backend is known.
func numberedHoles(target string) bool {
	switch target {
	case "llvm", "win32", "windows", "windows32": // the LLVM layer, the windows family's base and members (ADR 0122)
		return true
	}
	return false
}

// positionalHoles is the inverse of named (target.go): `${x}` back to today's
// holes. A template that splices the result or a register's view is x86's,
// whose holes are numbered, `%n` and `%r`; any other's are `%s`, filled in
// order (emit/target.go, fill). `${#}` is `%u`, `$${` a literal `${`, and a
// literal `%` is `%%`.
func positionalHoles(tpl string, params, statics []string, result string, x86 bool, multi map[string]string) string {
	// THE HOLES' STYLE IS THE BACKEND'S: x86's assembly templates number every
	// hole, `%n`, `%r`; every other target's fill `%s` in order and name the
	// result `%r` (emit/target.go, fill). Read off the model, not the template:
	// a JavaScript template that splices its result keeps its `%s`
	// (jswitch-2026-10-16, lib/os/js.oro's WriteFile).
	numbered := x86
	// A TEMPLATE THAT NAMES ITS PARAMETERS OUT OF ORDER, OR ONE TWICE, cannot be
	// filled by `%s` in order: Java's `(${b} >= 64 ? 0L : ${a} >>> ${b})` was
	// filled `(a >= 64 ? 0L : b >>> a)`. Its holes are indexed, `%[2]s`, which
	// fill passes to Sprintf as they are. One that names each in order keeps `%s`.
	indexed := !numbered && !inOrder(tpl, params)
	var b strings.Builder
	for i := 0; i < len(tpl); i++ {
		switch {
		case strings.HasPrefix(tpl[i:], "$${"):
			b.WriteString("${")
			i += 2
		case strings.HasPrefix(tpl[i:], "${"):
			end := strings.IndexByte(tpl[i:], '}')
			inner := tpl[i+2 : i+end]
			i += end
			name, view := inner, ""
			if k := strings.IndexByte(inner, ':'); k >= 0 {
				name, view = inner[:k], inner[k+1:]
			}
			// A quoted splice is the name itself, as a quoted binder is.
			if len(name) > 1 && name[0] == '`' && name[len(name)-1] == '`' {
				name = name[1 : len(name)-1]
			} else {
				name = Unspell(name)
			}
			h := hole(name, view, params, statics, result, numbered, multi)
			if indexed && h == "%s" {
				for k, n := range params {
					if n == name {
						h = fmt.Sprintf("%%[%d]s", k+1)
					}
				}
			}
			b.WriteString(h)
		case tpl[i] == '%':
			b.WriteString("%%")
		default:
			b.WriteByte(tpl[i])
		}
	}
	return b.String()
}

// strayHole is the first splice of a template that is none of its declaration's names, "" where each is. It was written into what is emitted
// as it stood, `(2 * ${m})` (target-files.md §10, 2026-12-12).
func strayHole(tpl string, params, statics []string, result string, multi map[string]string) string {
	for i := 0; i < len(tpl); i++ {
		if strings.HasPrefix(tpl[i:], "$${") {
			i += 2
			continue
		}
		if !strings.HasPrefix(tpl[i:], "${") {
			continue
		}
		end := strings.IndexByte(tpl[i:], '}')
		if end < 0 {
			return tpl[i+2:]
		}
		inner := tpl[i+2 : i+end]
		i += end
		name := inner
		if k := strings.IndexByte(name, ':'); k >= 0 {
			name = name[:k]
		}
		if len(name) > 1 && name[0] == '`' && name[len(name)-1] == '`' {
			name = name[1 : len(name)-1]
		} else {
			name = Unspell(name)
		}
		if h := hole(name, "", params, statics, result, false, multi); strings.HasPrefix(h, "${") {
			return inner
		}
	}
	return ""
}

// saidNames is a header's names in a message.
func saidNames(ns []string) string {
	if len(ns) == 0 {
		return "none"
	}
	return strings.Join(ShowNames(ns), ", ")
}

// PlantStrayHoleKept writes a splice of no parameter as it stands, as before (TestATemplatesHoleIsAParameters).
var PlantStrayHoleKept bool

// inOrder reports a template whose parameter splices are a prefix of params,
// in order, each once.
func inOrder(tpl string, params []string) bool {
	next := 0
	for i := 0; i < len(tpl); i++ {
		if strings.HasPrefix(tpl[i:], "$${") {
			i += 2
			continue
		}
		if !strings.HasPrefix(tpl[i:], "${") {
			continue
		}
		end := strings.IndexByte(tpl[i:], '}')
		if end < 0 {
			return true
		}
		name := tpl[i+2 : i+end]
		if k := strings.IndexByte(name, ':'); k >= 0 {
			name = name[:k]
		}
		if len(name) > 1 && name[0] == '`' && name[len(name)-1] == '`' {
			name = name[1 : len(name)-1]
		} else {
			name = Unspell(name)
		}
		i += end
		for k, n := range params {
			if n == name {
				if k != next {
					return false
				}
				next++
			}
		}
	}
	return true
}

func hole(name, view string, params, statics []string, result string, numbered bool, multi map[string]string) string {
	if name == "#" {
		return "%u"
	}
	if h, ok := multi[name]; ok {
		return "%" + view + h
	}
	if result != "" && name == Unspell(result) {
		return "%" + view + "r"
	}
	for k, s := range statics {
		if s == name {
			return fmt.Sprintf("%%t%d", k+1)
		}
	}
	for k, n := range params {
		if n == name {
			if numbered || view != "" {
				// Past the ninth operand the number is braced: `%10` is
				// operand 1 and then `0` (emit/host.go).
				if k+1 > 9 {
					return fmt.Sprintf("%%%s{%d}", view, k+1)
				}
				return fmt.Sprintf("%%%s%d", view, k+1)
			}
			return "%s"
		}
	}
	return "${" + name + "}"
}

// hostSet reads `set N = host "s"`, `set F(A…) = host "…${A}…"` or `set N = S`.
func (p *parser) hostSet() (TargetForm, error) {
	p.next()
	nameTok := p.next()
	name := Name(p.setName(Unspell(nameTok.text)))
	if nameTok.kind == tQuoted {
		name = Name(nameTok.text)
	}
	var params []string
	applied := false
	if p.accept("(") {
		applied = true
		for !p.is(")") {
			// A FORMER'S PARAMETER IS A NAME, one a set binds (ADR 0220 item 4): `set F(3)` was read as a parameter named 3
			if !p.is(")") && p.peekN(0).kind != tIdent {
				return nil, p.errorf("`set %s(…)`: a former's parameter is a name, one a set binds, not %q", nameTok.text, p.peekN(0).text)
			}
			tok := p.next()
			n := tok.text
			params = append(params, n)
			p.accept(",")
		}
		p.next()
	}
	if err := p.expect("="); err != nil {
		return nil, err
	}
	// A NAMED CLAIM, `set Q = fn(x ∈ S, …) (r ∈ R)` (ADR 0053, 0133): a λ's
	// header without a body, the set of the operators of that shape, read
	// (callback-set Q (x "S")… (r "R")).
	if p.is("fn") && p.peekN(1).text == "(" {
		return p.claimSet(name)
	}
	if p.is("host") {
		h, err := p.hostBodyDatum(params, nil, "")
		if err != nil {
			return nil, err
		}
		return SetForm{Name: name, Params: params, Applied: applied, Host: h}, nil
	}
	s, err := p.expr()
	if err != nil {
		return nil, err
	}
	return SetForm{Name: name, Params: params, Applied: applied, Set: p.setDatum(s, "")}, nil
}

// declName is a signature head's name, its static parameters aside.
func declName(head *Term) string {
	if head.Kind == KApp && len(head.Kids) > 0 {
		head = head.Kids[0]
	}
	return head.Name
}

// inlineClaim reads an arrow written as a parameter's set, `fn(x ∈ S, …) (R)
// markers`, into a claim named cname, (callback-set cname …): a parameter's set
// `elems(a)`, a an earlier binder of the declaration, is a's element set, and
// the parameter is recorded as a's element (elems, one entry per claim
// parameter, "" for none); `calls lo..len(a)` is the count `lo..` with a's
// length its bound (counts). Every other set and marker is claimSet's.
func (p *parser) inlineClaim(cname string, earlier []string, params []*Term) (TargetForm, []string, []string, error) {
	p.next() // fn
	if err := p.expect("("); err != nil {
		return nil, nil, nil, err
	}
	if p.claims == nil {
		p.claims = map[string]bool{}
	}
	p.claims[cname] = true
	elemOf := func(e Expr) (string, *Term, bool) {
		ap, ok := e.(*Apply)
		if !ok || len(ap.Args) != 1 {
			return "", nil, false
		}
		f, ok := ap.Fn.(*Var)
		if !ok || f.Name != "elems" {
			return "", nil, false
		}
		v, ok := ap.Args[0].(*Var)
		if !ok {
			return "", nil, false
		}
		for j, n := range earlier {
			if Unspell(n) == Unspell(v.Name) {
				// a table's element set: Array(S)'s S; a host's table type,
				// its host's integers, the set its claim had before
				if d := params[j].Kids[1]; d.Kind == KApp && len(d.Kids) == 2 && d.Kids[0].Kind == KName && d.Kids[0].Name == "array" {
					return n, d.Kids[1], true
				}
				return n, Name("int"), true
			}
		}
		return v.Name, nil, true
	}
	p.open(true)
	kids := []*Term{Name("callback-set"), Name(cname)}
	var elems []string
	for !p.is(")") {
		n := p.name()
		if err := p.expect("∈"); err != nil {
			p.close()
			return nil, nil, nil, err
		}
		s, err := p.expr()
		if err != nil {
			p.close()
			return nil, nil, nil, err
		}
		if tab, set, ok := elemOf(s); ok {
			if set == nil {
				p.close()
				return nil, nil, nil, p.errorf("`elems(%s)` names no earlier parameter of this declaration", tab)
			}
			elems = append(elems, tab)
			kids = append(kids, app(Name(n), set))
		} else {
			elems = append(elems, "")
			kids = append(kids, app(Name(n), p.setDatum(s, "")))
		}
		if !p.accept(",") {
			break
		}
	}
	p.close()
	if err := p.expect(")"); err != nil {
		return nil, nil, nil, err
	}
	if err := p.expect("("); err != nil {
		return nil, nil, nil, p.errorf("a claim states its result, `fn(x ∈ S, …) (r ∈ R)` (ADR 0053)")
	}
	if p.accept(")") {
		kids = append(kids, app(Name("#result"), Name("prod()")))
	} else {
		p.open(true)
		r := "#result"
		if t := p.peek(); t.kind == tIdent && p.peekN(1).text == "∈" {
			r = p.name()
			p.next()
		}
		s, err := p.claimAnswer()
		p.close()
		if err != nil {
			return nil, nil, nil, err
		}
		if err := p.expect(")"); err != nil {
			return nil, nil, nil, p.errorf("a claim states its result, `(r ∈ R)`, or each of several, `(R, S)`")
		}
		kids = append(kids, app(Name(r), s))
	}
	bEnd := len(kids) // the binders and the result end here; the markers follow
	// THE MARKERS, `calls K` with K's upper end a table's length among them
	var counts []string
	for !p.peek().nl && !p.is(",") && !p.is(")") {
		switch {
		case p.is("calls"):
			p.next()
			k, err := p.exprAt(pCmp + 1)
			if err != nil {
				return nil, nil, nil, err
			}
			if ap, ok := k.(*Apply); ok && len(ap.Args) == 2 {
				if f, ok := ap.Fn.(*Var); ok && f.Name == ".." {
					if lap, ok := ap.Args[1].(*Apply); ok && len(lap.Args) == 1 {
						if lf, ok := lap.Fn.(*Var); ok && lf.Name == "len" {
							if v, ok := lap.Args[0].(*Var); ok {
								// the count's lower end is the default's, 0, so only the
								// bound is recorded; another lower end waits on a host
								// that promises one
								if lo, ok := ap.Args[0].(*Lit); !ok || lo.T.Kind != KInt || lo.T.Int != 0 {
									return nil, nil, nil, p.errorf("a count bounded by a table's length is `calls 0..len(%s)`", v.Name)
								}
								counts = append(counts, v.Name)
								continue
							}
						}
					}
				}
			}
			kids = append(kids, app(Name("calls"), p.setDatum(k, "")))
		case p.is("ordered"):
			p.next()
			kids = append(kids, app(Name("ordered")))
		default:
			if p.is("kept") {
				return nil, nil, nil, p.gone()
			}
			return nil, nil, nil, p.errorf("a claim's marker is `ordered` or `calls K`, not %s", p.peek())
		}
	}
	allNone := true
	for _, e := range elems {
		if e != "" {
			allNone = false
		}
	}
	if allNone {
		elems = nil
	}
	return ClaimForm{Name: cname, Binders: binders(kids[2:bEnd]), Markers: kids[bEnd:]}, elems, counts, nil
}

// claimSet reads a named claim's header after `set Q =`: its parameters,
// each with its set, and its one result, `(r ∈ R)` or `(R)`.
func (p *parser) claimSet(name *Term) (TargetForm, error) {
	p.next() // fn
	if err := p.expect("("); err != nil {
		return nil, err
	}
	if p.claims == nil {
		p.claims = map[string]bool{}
	}
	p.claims[name.Name] = true
	p.open(true)
	kids := []*Term{Name("callback-set"), name}
	for !p.is(")") {
		n := p.name()
		if err := p.expect("∈"); err != nil {
			p.close()
			return nil, err
		}
		s, err := p.expr()
		if err != nil {
			p.close()
			return nil, err
		}
		kids = append(kids, app(Name(n), p.setDatum(s, "")))
		if !p.accept(",") {
			break
		}
	}
	p.close()
	if err := p.expect(")"); err != nil {
		return nil, err
	}
	if err := p.expect("("); err != nil {
		return nil, p.errorf("a claim states its result, `fn(x ∈ S, …) (r ∈ R)` (ADR 0053)")
	}
	// THE UNIT RESULT, `fn(x ∈ S) ()`: a callback whose value its host ignores
	// (forEach, LineDDAProc's VOID) answers 1's one value (data.md §3.6)
	if p.accept(")") {
		kids = append(kids, app(Name("#result"), Name("prod()")))
		return p.claimMarkers(name.Name, kids[2:])
	}
	p.open(true)
	r := "#result"
	if t := p.peek(); t.kind == tIdent && p.peekN(1).text == "∈" {
		r = p.name()
		p.next()
	}
	s, err := p.claimAnswer()
	p.close()
	if err != nil {
		return nil, err
	}
	if err := p.expect(")"); err != nil {
		return nil, p.errorf("a claim states its result, `(r ∈ R)`, or each of several, `(R, S)`")
	}
	kids = append(kids, app(Name(r), s))
	return p.claimMarkers(name.Name, kids[2:])
}

// claimAnswer reads a claim's result after its name, and what follows it: `(R, S)` and `(r ∈ R, s ∈ S)` are the product R × S, as a definition's results are.
func (p *parser) claimAnswer() (*Term, error) {
	var sets []*Term
	for {
		s, err := p.expr()
		if err != nil {
			return nil, err
		}
		sets = append(sets, p.setDatum(s, ""))
		if !p.accept(",") {
			break
		}
		if t := p.peek(); t.kind == tIdent && p.peekN(1).text == "∈" {
			p.name()
			p.next()
		}
	}
	if len(sets) == 1 {
		return sets[0], nil
	}
	return Fn([]string{TupleBinder}, App(Name(TupleBinder), sets...)), nil
}

// claimMarkers reads THE HOST'S PROMISES ABOUT ITS CALLS (ADR 0143), after the
// result as `pure` follows an arrow: `calls K`, K a set of naturals written as
// a range (`1`, `0..1`, `0..`), and `ordered`, read (calls "K") and (ordered)
// after the result.
//
// And first A CLAIM'S `where` (ADR 0200): the host calls the λ only where φ holds
// of what it gives it, so it is assumed there, as a definition's is in its body.
func (p *parser) claimMarkers(name string, bs []*Term) (TargetForm, error) {
	c := ClaimForm{Name: name, Binders: binders(bs)}
	if p.accept("where") {
		e, err := p.rawExprTerm()
		if err != nil {
			return nil, err
		}
		c.Where = e
	}
	for !p.peek().nl {
		switch {
		case p.is("calls"):
			p.next()
			k, err := p.exprAt(pCmp + 1)
			if err != nil {
				return nil, err
			}
			c.Markers = append(c.Markers, app(Name("calls"), p.setDatum(k, "")))
		case p.is("ordered"):
			p.next()
			c.Markers = append(c.Markers, app(Name("ordered")))
		default:
			return c, nil
		}
	}
	return c, nil
}

// hostConst reads `N ∈ set { v } = host "s" clauses` into today's `const`.
func (p *parser) hostConst() (*Term, error) {
	name := p.rawName(p.next())
	p.next() // ∈
	if err := p.expect("set"); err != nil {
		return nil, err
	}
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	v, err := p.expr()
	if err != nil {
		return nil, err
	}
	if err := p.expect("}"); err != nil {
		return nil, err
	}
	if err := p.expect("="); err != nil {
		return nil, err
	}
	h, err := p.hostBodyDatum(nil, nil, "")
	if err != nil {
		return nil, err
	}
	return app(Name("const"), name, datum(v), h), nil
}

// modelForm reads one of the model's own forms, its word and its operands
// (spec/j.md §2.12), into today's datum.
func (p *parser) modelForm() (*Term, error) {
	word := Unspell(p.next().text)
	out := []*Term{Name(word)}
	for !p.lineEnds() && !p.is("}") {
		switch {
		case p.is("host") && (p.peekN(1).kind == tString || p.peekN(1).text == "expr" || p.peekN(1).text == "stmt"):
			p.next()
			h := []*Term{Name("host")}
			for p.peek().kind == tString || p.is("expr") || p.is("stmt") {
				t := p.next()
				if t.kind == tString {
					h = append(h, Str(t.text))
				} else {
					h = append(h, Name(t.text))
				}
			}
			// A SECOND READING of the host type (ADR 0083): how a value is read
			// out of it and written into it, `read "(${x} & 0xFF)"`.
			for (p.is("read") || p.is("write")) && p.peekN(1).kind == tString {
				w := p.next().text
				h = append(h, app(Name(w), Str(p.next().text)))
			}
			out = append(out, app(h...))
		case p.accept("niche"):
			p.next() // host
			h := []*Term{Name("host")}
			for p.peek().kind == tString || p.is("expr") || p.is("stmt") {
				t := p.next()
				if t.kind == tString {
					h = append(h, Str(t.text))
				} else {
					h = append(h, Name(t.text))
				}
			}
			out = append(out, app(Name("niche"), app(h...)))
		case word == "repr" && len(out) == 3 && p.accept("by"):
			// `repr shift N by SHR, AND`: the two host operations a quotient and a remainder by 2^k are computed by (ADR 0226)
			by := []*Term{Name("by"), p.declName()}
			for p.accept(",") {
				by = append(by, p.declName())
			}
			out = append(out, app(by...))
		case p.peek().kind == tString:
			out = append(out, Str(p.next().text))
		case p.peek().kind == tQuoted &&
			p.peekN(1).text != ".." && p.peekN(1).text != "(" && p.peekN(1).text != ".":
			// A quoted name is the name itself, and an operand alone: the
			// operand after it is not subtracted from it.
			out = append(out, Name(p.next().text))
		case p.peek().kind == tIdent && !strings.Contains("0123456789", p.peek().text[:1]) &&
			p.peekN(1).text != ".." && p.peekN(1).text != "(":
			if word == "repr" && len(out) == 1 {
				// A REPR'S SUBJECT IS A SET, named as a set is: `String` the language's string (setName), as at a binder;
				// read as the bare word it was a name no lookup found, so `repr String niche` registered a niche nothing
				// asked for (fraghost-research)
				out = append(out, Name(p.setName(p.next().text)))
				break
			}
			out = append(out, Name(Unspell(p.next().text)))
		default:
			e, err := p.exprAt(pCmp + 1)
			if err != nil {
				return nil, err
			}
			out = append(out, p.setDatum(e, ""))
		}
	}
	return app(out...), nil
}

// axiomForm reads an axiom that is a formula, `∀ a ∈ S : φ` (ADR 0268 item 4), what the target's theory says of every element of a set.
func (p *parser) axiomForm() (*Term, error) {
	p.next()
	n := p.name()
	if err := p.expect("∈"); err != nil {
		return nil, err
	}
	s, err := p.expr()
	if err != nil {
		return nil, err
	}
	if err := p.expect(":"); err != nil {
		return nil, err
	}
	e, err := p.rawExprTerm()
	if err != nil {
		return nil, err
	}
	return app(Name("axiom"), app(app(Name(n), p.setDatum(s, ""))), e), nil
}

// realizeForm reads `realize OP = A, B … [wrap W] [checked C]` (ADR 0088, 0226):
// the declarations that realize the language's name OP on this target, in order,
// its residue's and its checked form, as `(realize OP A B … (wrap W) (checked C))`.
func (p *parser) realizeForm() (*Term, error) {
	p.next()
	t := p.next()
	op := t.text
	if t.kind != tQuoted {
		op = Unspell(op)
	}
	if err := p.expect("="); err != nil {
		return nil, err
	}
	out := []*Term{Name("realize"), Name(op)}
	for {
		if k := p.peek().kind; k != tIdent && k != tQuoted {
			return nil, p.errorf("`realize %s = …` names a declaration, got %s", op, p.peek())
		}
		out = append(out, p.declName())
		if !p.accept(",") {
			break
		}
	}
	for _, clause := range []string{"wrap", "checked"} {
		if p.accept(clause) {
			out = append(out, app(Name(clause), p.declName()))
		}
	}
	return app(out...), nil
}

// declName reads a target declaration's name, its module's path then the
// member, `win/str.string_of`, as the declaration is keyed.
func (p *parser) declName() *Term {
	path := Unspell(p.next().text)
	for p.is("/") && !p.peek().nl {
		p.next()
		path += "/" + Unspell(p.next().text)
	}
	if p.is(".") && !p.peek().nl {
		p.next()
		m := p.next()
		if m.kind == tQuoted {
			return Name(path + "." + m.text)
		}
		return Name(path + "." + Unspell(m.text))
	}
	return Name(path)
}

// suffixOf is a name's prime, "'" or "".
func suffixOf(n string) string {
	if strings.HasSuffix(n, "'") {
		return "'"
	}
	return ""
}

// isBufferSet reports a result written `buffer(…)`, the old threaded spelling
// of a borrowed buffer handed back.
func isBufferSet(e Expr) bool {
	a, ok := e.(*Apply)
	if !ok {
		return false
	}
	v, ok := a.Fn.(*Var)
	return ok && v.Name == "buffer"
}

// cLayout reads `repr NAME c(f₁, …, fₙ) [pack(…)]` into (c-layout NAME "pack"
// f…): the layout is data the target loader keeps by the set's name, its order
// and packing the C definition's (llvm.md §6b). A field is the record's label,
// "l", or a field the declaration determines (Theorem F, ADR 0128 item 12),
// `l ∈ S = size`, `= 0` or `= len(m)`, read (det "l" S "size"|"0"|"len" "m"):
// not data, so not in the record; or a label with C's declarator, `l[N]`, an
// inline array (ADR 0136 item 3), read (arr "l" N); or `&l`, a nested struct by
// pointer (item 2), read (ptr-to "l"). The packing is `pack(p)`, or a function of
// the data model, `pack(ILP32 : 1)` (commdlg.h's `#if !defined(_WIN64)`),
// written "ILP32:1".
func (p *parser) cLayout() (*Term, error) {
	p.next() // repr
	name := Name(p.setName(Unspell(p.next().text)))
	p.next() // c
	if err := p.expect("("); err != nil {
		return nil, err
	}
	p.open(true)
	kids := []*Term{Name("c-layout"), name, Str("")}
	for !p.is(")") {
		amp := p.accept("&")
		t := p.next()
		if t.kind != tIdent {
			p.close()
			return nil, p.errorf("a C layout lists its fields in the C definition's order, not %s", t)
		}
		l := Unspell(t.text)
		if amp {
			// `&l`, a nested struct by pointer (ADR 0136 item 2)
			kids = append(kids, app(Name("ptr-to"), Str(l)))
		} else if p.accept("[") {
			n := p.next()
			k, ok := new(big.Int).SetString(n.text, 10)
			if n.kind != tInt || !ok || !k.IsInt64() || k.Sign() <= 0 || !p.accept("]") {
				p.close()
				return nil, p.errorf("an inline array is `l[N]`, N its C declarator's length (ADR 0136 item 3)")
			}
			kids = append(kids, app(Name("arr"), Str(l), Int(k.Int64())))
		} else if !p.accept("∈") {
			kids = append(kids, Str(l))
		} else {
			set, err := p.exprAt(pCmp + 1)
			if err != nil {
				p.close()
				return nil, err
			}
			if err := p.expect("="); err != nil {
				p.close()
				return nil, err
			}
			d := p.next()
			det := []*Term{Name("det"), Str(l), p.setDatum(set, "")}
			switch {
			case d.kind == tIdent && d.text == "size":
				det = append(det, Str("size"), Str(""))
			case d.kind == tInt && d.text == "0":
				det = append(det, Str("0"), Str(""))
			case d.kind == tIdent && d.text == "len" && p.is("("):
				p.next()
				m := p.next()
				if m.kind != tIdent || !p.accept(")") {
					p.close()
					return nil, p.errorf("a determined length is `len(m)`, m a field of the record")
				}
				det = append(det, Str("len"), Str(Unspell(m.text)))
			default:
				p.close()
				return nil, p.errorf("a field the declaration determines is `= size`, `= 0` or `= len(m)` "+
					"(Theorem F, ADR 0128 item 12), not %s", d)
			}
			kids = append(kids, app(det...))
		}
		if !p.accept(",") {
			break
		}
	}
	p.close()
	if err := p.expect(")"); err != nil {
		return nil, err
	}
	if p.is("pack") && !p.peek().nl {
		p.next()
		if err := p.expect("("); err != nil {
			return nil, err
		}
		var specs []string
		for !p.is(")") {
			first := p.next()
			spec := first.text
			if first.kind == tIdent && p.accept(":") {
				n := p.next()
				if n.kind != tInt {
					return nil, p.errorf("a model's packing is `MODEL : p`, p a power of two")
				}
				spec += ":" + n.text
			} else if first.kind != tInt {
				return nil, p.errorf("a C layout's packing is `pack(p)` or `pack(MODEL : p, …)`, not %s", first)
			}
			specs = append(specs, spec)
			if !p.accept(",") {
				break
			}
		}
		kids[2] = Str(strings.Join(specs, ","))
		if err := p.expect(")"); err != nil {
			return nil, err
		}
	}
	// A CALLBACK'S C SIGNATURE, `repr Q c(x, …) stdcall` (llvm.md §6c): its
	// convention after the parameters, read (conv "stdcall") last. Q a claim
	// this file declares is a callback whatever follows, so a signature with
	// no convention has C's default (ADR 0174): the kind of Q says signature
	// or layout, where the convention's presence said it before
	if p.is("cdecl") && !p.peek().nl {
		return nil, p.errorf("`cdecl` is C's default convention, which a callback's C signature states by "+
			"naming none: write `repr %s c(…)` (ADR 0174)", ShowName(name.Name))
	}
	if p.is("stdcall") && !p.peek().nl {
		kids = append(kids, app(Name("conv"), Str(p.next().text)))
	} else if p.claims[name.Name] {
		kids = append(kids, app(Name("conv"), Str("cdecl")))
	}
	return app(kids...), nil
}

// cOutsAhead is the set of names a C call's arguments write `&r` that are not
// parameters: the results the call fills (ADR 0131). It reads ahead to the
// body's `call F(…)`, before the header's result is built.
func (p *parser) cOutsAhead(params []string) map[string]bool {
	isParam := map[string]bool{}
	for _, n := range params {
		isParam[Unspell(n)] = true
	}
	out := map[string]bool{}
	for k := 0; ; k++ {
		t := p.peekN(k)
		if t.kind == tEOF || k > 0 && t.nl && declWords[t.text] {
			return out // the next declaration: this one has no C call
		}
		if t.text != "call" || p.peekN(k+1).kind != tIdent || p.peekN(k+2).text != "(" {
			continue
		}
		depth := 1
		for j := k + 3; ; j++ {
			a := p.peekN(j)
			switch {
			case a.kind == tEOF:
				return out
			case a.text == "(" || a.text == "[":
				depth++
			case a.text == ")" || a.text == "]":
				depth--
				if depth == 0 {
					return out
				}
			case a.text == "&" && p.peekN(j+1).kind == tIdent && p.peekN(j+2).text != "[":
				if n := Unspell(p.peekN(j + 1).text); !isParam[n] {
					out[n] = true
				}
			}
		}
	}
}

// declWords begin a declaration at a line's start in a target file.
var declWords = map[string]bool{"fn": true, "pub": true, "set": true, "repr": true, "module": true, "use": true,
	"provides": true, "realize": true, "}": true}

// ReadTarget reads a target file in J into today's raw forms. target is the
// target its directory names (ADR 0064 item 2), "" for a library's fragment
// file, whose `provides` names its own.
// dir is the file's directory and root the repository: an imported module
// is read from beside the file or from root/lib, to know which of its names are
// sets.
func ReadTarget(src, target, dir, root string) ([]*Term, error) {
	return readTarget(nil, src, target, dir, root)
}
