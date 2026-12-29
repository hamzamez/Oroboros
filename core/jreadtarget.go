package core

import (
	"fmt"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

// READING A TARGET FILE OR FRAGMENT IN J (spec/j.md §2.1–2.5, §2.11–2.12), into the forms the target loader folds over (targetforms.go, emit/target.go): a host declaration or a constant a HostDecl, a set's a SetForm, a claim's a ClaimForm, a definition a program's
// with D's trees, a form of the model the node of its word.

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
	if err == nil {
		err = p.wholeFile()
	}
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
		out = append(out, f)
	}
}

// liftAxioms takes each inclusion out of the module J writes it in, to the
// file's top level with its type's whole name, P.T, where the loader reads it:
// one law, ADR 0064 item 9, an inclusion is an axiom of the model, wherever it is written.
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
			case InclusionForm:
				k.Sub = p + "." + k.Sub
				lifted = append(lifted, k)
				continue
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
	if err == nil && p.pubStarts != nil && !marked && p.inModule > 0 && len(f.Names()) > 0 {
		*p.pubStarts = append(*p.pubStarts, start)
	}
	return f, err
}

// A TARGET MODULE'S INTERFACE IS WHAT IT MARKS `pub` (ADR 0078, as every module's; set-aside-2026-12-07 item 1, hamza:
// "I like pub better it is consistent"): `pub` before a declaration a program may name puts it in the module's
// interface, a PubForm beside it, which the loader reads per module (emit's declareModule). An unmarked one is
// the target's own: its definitions may use it, a program may not name it.
func (p *parser) pubItem() (TargetForm, error) {
	if p.inModule == 0 {
		return nil, p.errorf("`pub` marks a module's member: a declaration outside a module is the target's realization, " +
			"no program's to name. (Every file in a target's folder declares the target: a program, as its printer is, stands beside the folder.)")
	}
	f, err := p.targetItemAt()
	if err != nil {
		return nil, err
	}
	names := f.Names()
	if len(names) == 0 {
		return nil, p.errorf("`pub` marks a declaration a program may name (a function, a definition, a set or a constant), not this one")
	}
	g, ok := f.(formGroup) // a definition's forms
	if !ok {
		g = formGroup{f}
	}
	return append(append(formGroup(nil), g...), PubForm{Of: names}), nil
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
		d, err := p.hostFn()
		if err != nil {
			return nil, err
		}
		return d, nil
	case (p.peek().kind == tIdent || p.peek().kind == tQuoted) && p.peekN(1).text == "∈":
		d, err := p.hostConst()
		if err != nil {
			return nil, err
		}
		return d, nil
	}
	return p.modelItem()
}

// modelItem reads a form of the model, or a module's `use`.
func (p *parser) modelItem() (TargetForm, error) {
	switch {
	case p.accept("use"):
		path := p.path()
		// the path is a file's name, as written, and what a module calls it an identifier, spelled as each reference to it is (a program's `use` is so, jparse.go)
		f := Form{Kind: "use", Name: path, Alias: lastSegment(path)}
		if p.accept("as") {
			f.Alias = Unspell(p.next().text)
		} else if !PlantAliasRaw {
			f.Alias = Unspell(f.Alias)
		}
		return UseForm{F: f}, nil
	case goneWord[p.peek().text] != "" && (p.peekN(1).kind == tIdent || p.peekN(1).kind == tQuoted):
		return nil, p.gone()
	case p.accept("axiom"):
		if p.is("∀") {
			return p.lengthAxiom()
		}
		f := InclusionForm{Sub: p.rawName(p.next()).Name}
		of, err := p.formerSets() // a set of each T: `axiom Chan(T) ⊆ Shared ∩ RecvChan(T)`, ∀T
		if err != nil {
			return nil, err
		}
		if err := p.expect("⊆"); err != nil {
			return nil, err
		}
		for {
			if k := p.peek().kind; k != tIdent && k != tQuoted {
				return nil, p.errorf("`axiom T ⊆ A ∩ …` names sets, got %s", p.peek())
			}
			f.Of = append(f.Of, p.rawName(p.next()).Name)
			up, err := p.formerSets()
			if err != nil {
				return nil, err
			}
			if up != of && !(up == "" && f.Of[len(f.Of)-1] == "Shared") {
				return nil, p.errorf("`axiom F(T) ⊆ G(T)` is of every T, so both are of the same sets, in one order")
			}
			if !p.accept("∩") {
				return f, nil
			}
		}
	}
	t := p.peek()
	if t.kind == tIdent {
		switch _, setting := settings[t.text]; {
		case t.text == "repr":
			if p.peekN(1).kind == tIdent && p.peekN(2).text == "c" && p.peekN(3).text == "(" {
				return p.cLayout()
			}
			return p.reprForm()
		case t.text == "realize":
			return p.realizeForm()
		case t.text == "underlying":
			p.next()
			f := UnderlyingForm{Type: p.rawName(p.next()).Name}
			s, err := p.setHere()
			if err != nil {
				return nil, err
			}
			if _, _, ok := IntRangeBig(s); !ok {
				return nil, p.errorf("`underlying %s …` names a range of integers, got %s", ShowName(f.Type), ShowSet(s))
			}
			f.Set = s
			return f, nil
		case setting:
			return p.setting()
		}
	}
	return nil, p.errorf("%s begins no form of a target file", t)
}

// setHere reads a set where a form of the model names one, as the loader holds it.
func (p *parser) setHere() (string, error) {
	e, err := p.exprAt(pCmp + 1)
	if err != nil {
		return "", err
	}
	return TypeName(p.setDatum(e, "")), nil
}

func (p *parser) bracedItems() ([]TargetForm, error) {
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	p.open(false)
	defer func(was map[string]string) { p.hostSets = was }(p.hostSets)
	p.hostSets = nil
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

// hostFn reads a host declaration, `fn NAME(params) (result) clauses { host … }`, or a λ returning one, `fn NAME(E ⊆ B) { fn(params) … { host … } }` (ADR 0066).
func (p *parser) hostFn() (*HostDecl, error) {
	p.next()
	nt := p.next()
	d := &HostDecl{Name: Unspell(nt.text)}
	if nt.kind == tQuoted {
		d.Name = nt.text
	}
	if !p.peekStatic() {
		return d, p.hostSigRest(d, nil)
	}
	p.next()
	var statics []string
	for !p.is(")") {
		n := p.next().text
		sp := StaticParam{Name: n}
		if p.is("⊆") || p.is("∈") {
			of := p.next().text
			b, err := p.expr()
			if err != nil {
				return nil, err
			}
			set := p.setDatum(b, "")
			if of != "⊆" || set.Kind != KName {
				return nil, p.errorf("%s: a static parameter is a name, ranging over every set, or `E ⊆ T`, ranging over the subsets of T; got `%s %s %s` (spec/typevalues.md §4)", ShowName(d.Name), n, of, ShowTerm(set))
			}
			sp.SubsetOf = set.Name
		}
		for _, m := range statics {
			if m == n {
				return nil, p.errorf("%s binds %s twice", ShowName(d.Name), n)
			}
		}
		statics, d.Static = append(statics, n), append(d.Static, sp)
		p.accept(",")
	}
	p.next()
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	p.open(false)
	if err := p.expect("fn"); err != nil {
		return nil, err
	}
	if err := p.hostSigRest(d, statics); err != nil {
		return nil, err
	}
	p.close()
	return d, p.expect("}")
}

// formerSets is the parentheses a constructor's name has in an axiom, the names of the sets it is of, or "" where there is none.
func (p *parser) formerSets() (string, error) {
	if !p.accept("(") {
		return "", nil
	}
	var ns []string
	for {
		if p.peek().kind != tIdent {
			return "", p.errorf("an axiom of a set for each T names the T, got %s", p.peek())
		}
		ns = append(ns, p.next().text)
		if p.accept(")") {
			return strings.Join(ns, ","), nil
		}
		if err := p.expect(","); err != nil {
			return "", err
		}
	}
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

// hostSigRest reads the rest of a declaration after its name, into d.
func (p *parser) hostSigRest(d *HostDecl, statics []string) error {
	if err := p.expect("("); err != nil {
		return err
	}
	p.open(true)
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
	optional := -1 // the first parameter a call may leave out
	for !p.is(")") {
		n := p.name()
		names = append(names, n)
		if err := p.expect("∈"); err != nil {
			return err
		}
		var s Expr
		if p.is("fn") && p.peekN(1).text == "(" {
			cname := d.Name + "~" + Unspell(n) // `~` is no J name's character, and an IR identifier's
			claim, elems, counts, err := p.inlineClaim(cname, names[:len(names)-1], d.Params)
			if err != nil {
				return err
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
				return err
			}
			s = e
		}
		if err := p.coreFormer(s); err != nil {
			return err
		}
		mode := ""
		if p.is("linear") || p.is("kept") && !p.peek().nl {
			return p.gone()
		}
		if p.is("inout") {
			mode = p.next().text
		}
		if mode == "inout" && isLent(p.toSet(s, "linear")) {
			mode = "linear" // a host's `inout` table is the table (ADR 0268 item 2): that it wants the table's address is its host text's to say
		}
		if p.is("kept") && !p.peek().nl {
			return p.gone()
		}
		if mode == "linear" {
			linear = append(linear, borrowed{n, p.toSet(s, "linear"), len(names) - 1})
		}
		if p.is("over") {
			return p.errorf("`over a` is j.md §2.4's arrow, the parameter's set: write " +
				"`f ∈ fn(x ∈ elems(a)) (…) calls 0..len(a)` (ADR 0175)")
		}
		// A PARAMETER A CALL MAY LEAVE OUT (ADR 0280), and every one after it
		switch opt := p.is("optional") && !p.peek().nl && p.next().text != ""; {
		case opt && mode != "":
			return p.errorf("%s is lent, `inout`, and a call may not leave out what it lends: `optional` is of a value given (ADR 0280)", n)
		case opt && optional < 0:
			optional = len(names) - 1
		case !opt && optional >= 0:
			return p.errorf("%s stands after `%s`, which a call may leave out, so it is `optional` too: what is left out is the last of the arguments (ADR 0280)", n, names[optional])
		}
		// AN OBJECT WHOSE METHODS ARE CALLED ONE AFTER ANOTHER on the caller's thread (ADR 0284), said where it is given: who calls it knows, and its interface does not
		if p.is("ordered") && !p.peek().nl {
			p.next()
			if mode != "" {
				return p.errorf("%s is lent, `inout`: `ordered` is of an object whose methods the host calls (ADR 0284)", n)
			}
			d.InTurn = append(d.InTurn, len(names)-1)
		}
		d.Params = append(d.Params, Binder{n, p.setDatum(s, mode)})
		if !p.accept(",") {
			break
		}
	}
	p.close()
	if err := p.expect(")"); err != nil {
		return err
	}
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
	if err := p.expect("("); err != nil {
		return err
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
				return err
			}
			if err := p.coreFormer(s); err != nil {
				return err
			}
			// A PRIMED RESULT, `b' ∈ Array(V)`, is a buffer the host hands back, the core's (buffer V): the prime says it, and a
			// result takes no mode (ADR 0140, 0268)
			if p.is("linear") && !p.peek().nl {
				return p.gone()
			}
			if strings.HasSuffix(name, "'") {
				if p.is("inout") && !p.peek().nl {
					return p.errorf("`inout` on the result %s: a result takes no mode, and the prime says it is the parameter the host hands back, `(%s ∈ S)` (ADR 0268)", name, name)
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
		for k := 0; k < len(parts) && k < len(rnames) && outs[Unspell(rnames[k])]; k++ {
			names = append(names, Unspell(rnames[k]))
			d.Params = append(d.Params, Binder{Unspell(rnames[k]), p.setDatum(parts[k], "inout")})
			d.Outs = append(d.Outs, len(d.Params)-1)
		}
		if len(d.Outs) != len(outs) {
			return p.errorf("the results a C call writes `&r` lead the result tuple, in order, before the C function's own (ADR 0131 item 3)")
		}
		parts, rnames = parts[len(d.Outs):], rnames[len(d.Outs):]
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
	// its own storage (a write-borrow), recorded in InPlace for the IR.
	var threaded []Expr
	var tnames []string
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
		d.InPlace = append(d.InPlace, [2]int{len(threaded), b.at})
		threaded, tnames = append(threaded, b.set), append(tnames, b.name+"'")
	}
	for k, part := range parts {
		if used[k] {
			continue
		}
		if strings.HasSuffix(rnames[k], "'") {
			return p.errorf("the result %s names no `inout` parameter's storage", rnames[k])
		}
		if len(linear) > 0 && rnames[k] == "" && isBufferSet(part) {
			return p.errorf("a buffer among the results of a declaration that borrows one: the header " +
				"is the caller's view (ADR 0070), so name it `p'` when the host hands back storage, " +
				"or leave it out when the host writes p in place")
		}
		threaded, tnames = append(threaded, part), append(tnames, rnames[k])
	}
	switch len(threaded) {
	case 0:
		d.Result = app()
	case 1:
		result = tnames[0]
		d.Result = p.setDatum(threaded[0], "")
	default:
		components = map[string]string{}
		p.resultHoles = map[string]string{}
		// A BUFFER WRITTEN IN PLACE HAS NO HOST VALUE (ADR 0070): the host's
		// destinations count only the other components.
		inPlaceAt := map[int]bool{}
		for _, ip := range d.InPlace {
			inPlaceAt[ip[0]] = true
		}
		host := 0
		for j, n := range tnames {
			if n != "" {
				components[Unspell(strings.TrimSuffix(n, "'"))+suffixOf(n)] = ResultComponent(j)
				if d.Said == nil {
					d.Said = map[string]string{}
				}
				d.Said[ResultComponent(j)] = n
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
		d.Result = p.setDatum(&Apply{Fn: &Var{Name: "×"}, Args: threaded}, "")
	}
	for _, w := range []struct {
		into *map[int][]int
		of   []overs
	}{{&d.Over, over}, {&d.CallsLen, callsLen}} {
		for _, o := range w.of {
			var at []int
			for _, tn := range o.tables {
				k := -1
				for j, n := range names {
					if n == tn {
						k = j
					}
				}
				if k < 0 && tn != "" {
					return p.errorf("`elems(%s)` or `len(%s)` names no earlier parameter of this declaration", tn, tn)
				}
				at = append(at, k)
			}
			if *w.into == nil {
				*w.into = map[int][]int{}
			}
			(*w.into)[o.at] = at
		}
	}
	p.close()
	if err := p.expect(")"); err != nil {
		return err
	}
	for {
		switch {
		case p.accept("pure"):
			d.Pure = true
			continue
		case p.accept("index"):
			d.Index = true
			continue
		case p.accept("variadic"):
			d.Variadic = true
			continue
		case p.accept("throws"):
			// the host signals failure by throwing, the declaration a Kleisli arrow whose run is the target's (ADR 0222)
			d.Throws = true
			continue
		case p.accept("implicit"):
			// THE COMPILER MAY WRITE THE CALL, where a value of the kind is used for the last time, or is had twice (ADR 0292; emit/implicit.go)
			d.Implicit = true
			continue
		case p.accept("where"):
			if err := p.oneClause(d.Name, "where", d.Where != nil, "write one, `where a && b`"); err != nil {
				return err
			}
			p.taking = true
			e, err := p.rawExprTerm()
			p.taking = false
			if err != nil {
				return err
			}
			d.Where = e
			continue
		case p.accept("ensure"):
			if err := p.oneClause(d.Name, "ensure", d.Ensures != nil, "write one, `ensure a && b`"); err != nil {
				return err
			}
			p.ensures = true
			e, err := p.expr()
			p.ensures = false
			if err != nil {
				return err
			}
			if result != "" {
				if d.Said == nil {
					d.Said = map[string]string{ResultName: result}
				}
				e = renameExpr(e, map[string]string{Unspell(strings.TrimSuffix(result, "'")) + suffixOf(result): ResultName})
			}
			if components != nil {
				e = renameExpr(e, components)
			}
			d.Ensures = datum(e)
			continue
		}
		break
	}
	if !p.is("{") { // an operation symbol (ADR 0093)
		if optional >= 0 {
			return p.errorf("%s has no body, and what a call leaves out is left out of the host's text (ADR 0280)", d.Name)
		}
		return nil
	}
	if err := p.expect("{"); err != nil {
		return err
	}
	p.open(false)
	host, err := p.hostBody(d.Name, names, statics, result)
	if err != nil {
		return err
	}
	if said := host.bodySaid(d.Name); said != "" {
		return p.errorf("%s", said)
	}
	if d.Pure && d.Implicit {
		return p.errorf("%s is `pure` and `implicit`: `pure` says that nothing of the call can be watched, and `implicit` that the compiler may write it, of a call that takes or gives an object. It is one or the other (ADR 0292)", d.Name)
	}
	d.Body = host
	if optional >= 0 {
		if err := p.fewer(d, names, statics, result, optional); err != nil {
			return err
		}
	}
	p.close()
	return p.expect("}")
}

// hostBody reads `host [KIND] "template" clauses…`, its named holes made positional; name is what it is the body of.
func (p *parser) hostBody(name string, params, statics []string, result string) (*HostBody, error) {
	if err := p.expect("host"); err != nil {
		return nil, err
	}
	h := &HostBody{}
	if p.is("expr") || p.is("stmt") {
		h.Kind = p.next().text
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
	if p.accept("call") {
		if p.peek().kind == tString {
			return nil, p.errorf("a C function is called as C writes it, `call %s(…)` (ADR 0131), not `call \"%s\"`", p.peek().text, p.peek().text)
		}
		if p.peek().kind != tIdent {
			return nil, p.errorf("`host expr call F(…)` names the C function, got %s", p.peek())
		}
		c := &CCall{Sym: p.next().text}
		// THROUGH AN ADDRESS, `call p[0][12](p, …)`: the function is the twelfth word of the table that is the first word at p, as C writes a call through an object's table (com-research §4)
		for p.is("[") {
			p.next()
			k, err := strconv.Atoi(p.peek().text)
			if p.peek().kind != tInt || err != nil {
				return nil, p.errorf("`%s[k]` in a call reads the k-th word there, k a number that is written, got %s", c.Sym, p.peek())
			}
			p.next()
			if !p.accept("]") {
				return nil, p.errorf("`%s[%d]` closes with `]`, got %s", c.Sym, k, p.peek())
			}
			c.Path = append(c.Path, k)
		}
		if c.Path != nil {
			if c.Sym = Unspell(c.Sym); !slices.ContainsFunc(params, func(x string) bool { return x == c.Sym }) {
				return nil, p.errorf("`call %s[…]` reads the function's address from a parameter, and %s is none: its header has %s", c.Sym, c.Sym, saidNames(params))
			}
			if !p.is("(") {
				return nil, p.errorf("a call through an address writes its arguments, `call %s[…](…)`, got %s", c.Sym, p.peek())
			}
		}
		if p.accept("(") {
			c.Written = true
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
						c.Args = append(c.Args, app(Name("elem"), Name(x), Name(lo)))
					} else {
						c.Args = append(c.Args, app(Name("amp"), Name(x)))
					}
				case p.accept("NULL"):
					c.Args = append(c.Args, Name("null"))
				case p.accept("..."):
					// ANY NUMBER OF ARGUMENTS FROM HERE ON, as C's prototype has it: `call _snprintf(buffer, count, format, ..., x)`
					c.Args = append(c.Args, Name("..."))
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
					c.Args = append(c.Args, app(Name("len"), Name(x)))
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
					c.Args = append(c.Args, app(Name("size"), Name(x)))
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
					c.Args = append(c.Args, app(Name("ctx"), Name(f)))
				case p.is("elem") && p.peekN(1).text == "(":
					return nil, p.errorf("an element's address is written as C writes it, `&b[lo]` (ADR 0131), not `elem(b, lo)`")
				case p.is("ref") && p.peekN(1).text == "(":
					return nil, p.errorf("a struct's const T* is written as C writes it, `&x` (ADR 0131), not `ref(x)`")
				case p.is("null"):
					return nil, p.errorf("C's null pointer is written `NULL` (ADR 0131)")
				case p.peek().kind == tIdent:
					c.Args = append(c.Args, Name(Unspell(p.next().text)))
				case p.peek().kind == tString:
					// A C STRING CONSTANT, the member a C function indexes by a name:
					// CreateWindowExA's class (ADR 0201)
					c.Args = append(c.Args, Str(p.next().text))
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
					c.Args = append(c.Args, Int(v))
				default:
					return nil, p.errorf("a C argument is a parameter, a constant, a string, &x, &b[lo], len(s), size(r), ctx(f), NULL or the prototype's `...`, got %s", p.peek())
				}
				if !p.accept(",") {
					break
				}
			}
			if !p.accept(")") {
				return nil, p.errorf("a C call's arguments end with `)`, got %s", p.peek())
			}
		}
		if p.is("cdecl") {
			return nil, p.errorf("`cdecl` is C's default convention, which a C call states by naming none: " +
				"write `call F(…)` (the words audit's second pass, ADR 0174)")
		}
		if p.is("stdcall") {
			c.Conv = p.next().text
		}
		h.Call = c
	} else if p.peek().kind == tString {
		tpl := p.next().text
		if x := strayHole(tpl, params, statics, result, p.resultHoles); x != "" && !PlantStrayHoleKept {
			return nil, p.errorf("the template's ${%s} is no parameter's place: its header has %s; a `${` of the host's own is written `$${`", x, saidNames(params))
		}
		p.written = tpl
		h.Template = positionalHoles(tpl, params, statics, result, p.x86, p.resultHoles)
	}
	for !p.is("}") && !p.lineEnds() {
		switch {
		case p.is("jump"):
			return nil, p.errorf("`jump` was the MASM backend's branching predicate, retired with it " +
				"(ADR 0080; ADR 0174): no target reads it")
		case p.accept("import"):
			// ONE PACKAGE PER TEMPLATE, a second refused rather than replacing the first
			if h.Import != "" {
				return nil, p.errorf("%s has a second `import`; a template names one package, so spell anything else structurally (an interface literal, not io.ByteReader)", ShowName(name))
			}
			if p.peek().kind != tString {
				return nil, p.errorf("`import \"PACKAGE\"` names the host's package, got %s", p.peek())
			}
			h.Import = p.next().text
			for !p.lineEnds() && p.peek().kind == tString {
				h.Externs = append(h.Externs, p.next().text)
			}
		case p.accept("lib"):
			if p.peek().kind != tString {
				return nil, p.errorf("`lib \"LIBRARY\"` names the library a symbol is of, got %s", p.peek())
			}
			h.Lib = p.next().text
		case p.accept("checked"):
			if p.peek().kind != tIdent {
				return nil, p.errorf("`checked OP` names the operation that is this one's checked form, got %s", p.peek())
			}
			// it may be another module's, `checked lang.add_exact`: a term over this module's operations (templates-research §3)
			h.Checked = Unspell(p.next().text)
			for p.is(".") && p.peekN(1).kind == tIdent {
				p.next()
				h.Checked += "." + Unspell(p.next().text)
			}
		case p.accept("comma_ok"):
			h.CommaOk = true
		case p.accept("segment"):
			// THE CALL OVER A SEGMENT of the one parameter whose ends it names, where the
			// host has no value for b[lo:hi] (ADR 0190 item 1): `${b.lo}` and `${b.hi}`
			// are the segment's ends in the whole table `${b}`.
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
			if x := strayHole(tpl, ps, statics, result, p.resultHoles); x != "" && !PlantStrayHoleKept {
				return nil, p.errorf("the template's ${%s} is no parameter's place: its header has %s; a `${` of the host's own is written `$${`", x, saidNames(params))
			}
			h.Segment = &SegmentCall{at, positionalHoles(tpl, ps, statics, result, p.x86, p.resultHoles)}
		case p.accept("niche"):
			// A FAILED CALL'S VALUE, the declaration's own (ADR 0146 item 4):
			// `niche NULL` or `niche -1`, the point of the host's set its
			// `Option` result's none is
			switch {
			case p.accept("NULL"):
				h.Niche = "NULL"
			case p.is("-") && p.i+1 < len(p.toks) && p.toks[p.i+1].text == "1":
				p.next()
				p.next()
				h.Niche = "-1"
			default:
				return nil, p.errorf("a declaration's niche is NULL or -1 (ADR 0146), got %s", p.peek())
			}
		default:
			return nil, p.errorf("%s in a host body", p.peek())
		}
	}
	return h, nil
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

// PlantHostSetTwice takes the last of two sets of one name, as before (TestASetIsDefinedOnce).
var PlantHostSetTwice bool

// hostSet reads `set N = host "s"`, `set F(A…) = host "…${A}…"` or `set N = S`.
//
// ONE SCOPE DEFINES A SET ONCE, a target's as a program's: of two, the last was taken and nothing was said (the raylib session's wall 45). Said twice alike it is one, as in two files, which glue takes for the
// agreement they are (theories.md §4). PlantHostSetTwice.
func (p *parser) hostSet() (TargetForm, error) {
	from := p.i + 1
	form, err := p.aHostSet()
	if err != nil {
		return nil, err
	}
	var said []string
	for _, t := range p.toks[from:p.i] {
		said = append(said, t.text)
	}
	is, name := strings.TrimRight(strings.Join(said, " "), "\n; "), p.toks[from].text
	if was, two := p.hostSets[name]; two && was != is && !PlantHostSetTwice {
		return nil, fmt.Errorf("line %d: set %s is declared twice in one module, as `%s` and as `%s`: a type has one definition", p.toks[from].line, p.toks[from].text, was, is)
	}
	if p.hostSets == nil {
		p.hostSets = map[string]string{}
	}
	p.hostSets[name] = is
	return form, nil
}

func (p *parser) aHostSet() (TargetForm, error) {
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
		if p.peekN(1).kind != tString {
			return nil, p.errorf("a host's set is its spelling, `set %s = host \"spelling\"`, got %s", nameTok.text, p.peekN(1))
		}
		h, err := p.hostBody(name.Name, params, nil, "")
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
func (p *parser) inlineClaim(cname string, earlier []string, params []Binder) (TargetForm, []string, []string, error) {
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
				if d := params[j].Set; d.Kind == KApp && len(d.Kids) == 2 && d.Kids[0].Kind == KName && d.Kids[0].Name == "array" {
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
	var where *Term   // as a named claim's, before its markers; it may speak of the declaration's other parameters too, `Shuffle(n, swap ∈ fn(i, j) () where i < n && j < n)`
	if p.accept("where") {
		e, err := p.rawExprTerm()
		if err != nil {
			return nil, nil, nil, err
		}
		where = e
	}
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
	return ClaimForm{Name: cname, Binders: binders(kids[2:bEnd]), Where: where, Markers: kids[bEnd:]}, elems, counts, nil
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

// hostConst reads `N ∈ set { v } = host "s" clauses`. ONLY AN INTEGER IS A CONSTANT HERE, and that is the definition, not a gap: a constant is a declaration with a value the compiler may USE. An integer's is used, it proves arithmetic on the name; a float's may not be
// folded (ADR 0009), and nothing analyses a string or a bool, so for them a declaration of no parameter already says everything true (theories.md §8.3).
func (p *parser) hostConst() (*HostDecl, error) {
	name := p.rawName(p.next())
	p.next() // ∈
	if err := p.expect("set"); err != nil {
		return nil, err
	}
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	e, err := p.expr()
	if err != nil {
		return nil, err
	}
	if err := p.expect("}"); err != nil {
		return nil, err
	}
	if err := p.expect("="); err != nil {
		return nil, err
	}
	v := datum(e)
	set := app(Name("int"), v, v)
	// (a literal past int64 is an integer too, `math.MaxUint64`, held as a term its range evaluates in full)
	if _, _, whole := IntRangeBig(TypeName(set)); v.Kind != KInt && !whole {
		return nil, p.errorf("const %s: %s is not an integer literal. A constant's value is a fact the analysis uses, and only an integer's is one; for any other value write `fn %s() (S) pure { host expr \"spelling\" }`", ShowName(name.Name), ShowTerm(v), ShowName(name.Name))
	}
	if p.is("host") && p.peekN(1).kind != tString {
		return nil, p.errorf("constant %s: `host \"spelling\" …`: a constant is a value, so its host clause has no kind; got %s", ShowName(name.Name), p.peekN(1))
	}
	h, err := p.hostBody(name.Name, nil, nil, "")
	if err != nil {
		return nil, err
	}
	h.Kind = "expr"
	return &HostDecl{Name: name.Name, Result: set, Pure: true, Body: h}, nil
}

// modelForm reads one of the model's own forms, its word and its operands
// (spec/j.md §2.12), into today's datum.
// settings are the words of the model's record, each with what it is given: 'n' one name, 'N' names, 's' one text, 'S' texts.
var settings = map[string]byte{"backend": 'n', "printer": 's', "glue": 'N', "window": 'N', "console": 'N', "artifact": 's', "build": 's', "data": 's', "triple": 's', "cpu": 's', "runtime": 's', "link": 'S'}

func (p *parser) setting() (TargetForm, error) {
	f := SettingForm{Word: p.next().text}
	want, kind := "a text", settings[f.Word]
	if kind == 'n' || kind == 'N' {
		want = "a name"
	}
	for {
		t := p.peek()
		if ok := t.kind == tString; t.nl && len(f.Args) == 0 || (want == "a text") != ok || !ok && t.kind != tIdent && t.kind != tQuoted {
			return nil, p.errorf("`%s` is given %s, got %s", f.Word, want, t)
		}
		if want == "a text" {
			f.Args = append(f.Args, p.next().text)
		} else {
			f.Args = append(f.Args, p.declName())
		}
		if p.lineEnds() || p.is("}") {
			return f, nil
		}
		// a symbol a DLL defines, `runtime "SYMBOL" lib "DLL"` (ADR 0194)
		if f.Word == "runtime" && len(f.Args) == 1 && p.accept("lib") && p.peek().kind == tString {
			return SettingForm{Word: f.Word, Args: append(f.Args, p.next().text)}, nil
		}
		if kind == 'n' || kind == 's' {
			return nil, p.errorf("`%s` is given %s alone, got %s after it", f.Word, want, p.peek())
		}
	}
}

// hostText reads `host [expr|stmt] "…"`, and the readings after it.
func (p *parser) hostText() (h HostText, err error) {
	if err = p.expect("host"); err != nil {
		return h, err
	}
	if p.is("expr") || p.is("stmt") {
		h.Kind = p.next().text
	}
	t := p.next()
	if t.kind != tString {
		return h, p.errorf("a host's text is wanted here, `host %s\"…\"`, got %s", strings.TrimLeft(h.Kind+" ", " "), t)
	}
	h.Text = t.text
	// A SECOND READING of the host type (ADR 0083): how a value is read out of it and written into it, `read "(${x} & 0xFF)"`.
	for (p.is("read") || p.is("write")) && p.peekN(1).kind == tString {
		if p.next().text == "read" {
			h.Read = p.next().text
		} else {
			h.Write = p.next().text
		}
	}
	return h, nil
}

// reprForm reads a choice of representation.
func (p *parser) reprForm() (TargetForm, error) {
	p.next()
	t := p.peek()
	oneOf := func(f ReprForm, options ...string) (TargetForm, error) {
		if c := p.next().text; slices.Contains(options, c) {
			f.Choice = c
			return f, nil
		}
		of := f.Of
		if of == "int" {
			of = f.Lo.String() + ".." + f.Hi.String()
		}
		return nil, p.errorf("`repr %s` is `repr %s %s`", of, of, strings.Join(options, "` or `repr "+of+" "))
	}
	width := func(f ReprForm, lo, hi int64, want string) (TargetForm, error) {
		n, ok := new(big.Int).SetString(p.next().text, 10)
		if !ok || !n.IsInt64() || n.Int64() < lo || n.Int64() > hi || f.Of == "wrap" && n.Int64() != 32 && n.Int64() != 64 {
			return nil, p.errorf("`repr %s N`, N %s", f.Of, want)
		}
		f.N = n.Int64()
		return f, nil
	}
	hosted := func(f ReprForm) (TargetForm, error) {
		h, err := p.hostText()
		f.Host = h
		return f, err
	}
	next := p.peekN(1)
	if t.kind == tQuoted && t.text == "map" { // `map` is a word of the language, so its name is quoted
		// RETIRED (ADR 0120): a target realizes the map by its `realize` lines, terms substituted after the decision, so there is no second statement of it to keep in agreement
		return nil, p.errorf("a map is realized by `realize` lines (ADR 0120): `repr map` is retired")
	}
	if t.kind == tIdent && next.text != ".." && next.text != "." && next.text != "(" && next.text != "niche" {
		switch f := (ReprForm{Of: t.text}); t.text {
		case "big", "divide", "wrap", "double", "scalar", "shift", "narrow", "segment", "throws":
			p.next()
			switch f.Of {
			case "big":
				return oneOf(f, "host", "limbs")
			case "divide":
				// the double word's 2-by-1 division, the printer's own (DoubleDivide): the host's (Go's bits.Div64, a DIVQ), or emulated (the JVM's Knuth in base 2^32), where a quotient by a constant is its reciprocal's product instead
				return oneOf(f, "host", "emulated")
			case "wrap": // the width the host's operators wrap at (ADR 0082 item 3): the word's, 64, or JavaScript's int32 forms
				return width(f, 32, 64, "32 or 64")
			case "double": // the double word (ADR 0103), the width in which the decision's E is exact
				return width(f, 128, 128, "128")
			case "scalar": // a scalar's preferred register width, narrower than the word (ADR 0127): the width where S₃₂ is a system of representatives
				return width(f, 32, 32, "32")
			case "shift":
				// N is a number of bits, and the upper limit is the portable window's own: a host that claimed to shift values it cannot represent exactly would be claiming something ADR 0012 already denies
				g, err := width(f, 1, 63, "from 1 to 63")
				if err != nil {
					return nil, err
				}
				f = g.(ReprForm)
				if !p.accept("by") {
					return nil, p.errorf("`repr shift N by SHR, AND`: the host operations x / 2^k and x %% 2^k are computed by (ADR 0226)")
				}
				f.By[0] = p.declName()
				if err := p.expect(","); err != nil {
					return nil, err
				}
				f.By[1] = p.declName()
				return f, nil
			}
			return hosted(f)
		}
	}
	if (t.text == "ref" || t.text == "segment") && next.text == "(" {
		f := ReprForm{Of: p.next().text}
		p.next()
		s, err := p.setHere()
		if err != nil {
			return nil, err
		}
		if f.Name = s; f.Of == "segment" && s != "narrow" && s != "read" {
			return nil, p.errorf("a segment is said of every table, `repr segment`, of those held narrow, `repr segment(narrow)`, or as a host that only reads it is given it, `repr segment(read)`")
		}
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		return hosted(f)
	}
	s, err := p.setHere()
	if err != nil {
		return nil, err
	}
	if s == "" { // a set with no name, which `5..1` is
		return nil, p.errorf("what `repr` chooses a representation of is no set, or is empty")
	}
	if p.accept("niche") { // the host's type is 1 + E, its absent point inside its own values (spec/errors.md §4.1)
		return hosted(ReprForm{Of: "niche", Name: s})
	}
	if p.accept("record") { // an interface a program may be: a record of functions, its methods (ADR 0284)
		f := ReprForm{Of: "record", Name: s}
		if !p.is("{") { // a product of the host's: a record of its members (ADR 0285)
			return f, nil
		}
		p.next()
		for !p.is("}") {
			m := p.name()
			if slices.Contains(f.Methods, m) {
				return nil, p.errorf("`repr %s record { … }` names %s twice", s, m)
			}
			f.Methods = append(f.Methods, m)
			if !p.accept(",") {
				break
			}
		}
		if err := p.expect("}"); err != nil {
			return nil, err
		}
		if len(f.Methods) == 0 {
			return nil, p.errorf("`repr %s record { m, … }` names the methods a program's own %s has, and here there are none", s, s)
		}
		return f, nil
	}
	lo, hi, ok := IntRangeBig(s)
	if !ok && p.is("host") { // a set of numbers held as a double, and otherwise in memory and at a C call (ADR 0291)
		return hosted(ReprForm{Of: "memory", Name: s})
	}
	if !ok || lo == nil || hi == nil {
		return nil, p.errorf("`repr` chooses how a range, `ref(T)`, `T niche`, `T record { m }`, `throws`, `big`, `shift`, `wrap`, `double`, `divide`, `scalar`, `narrow` or `segment` is held, and %s is none", ShowSet(s))
	}
	f := ReprForm{Of: "int", Lo: lo, Hi: hi}
	if !p.is("host") {
		return oneOf(f, "word", "pair")
	}
	return hosted(f)
}

// lengthAxiom reads the one axiom that is a formula a target may state (ADR 0268 item 4), the bound of every table's length.
func (p *parser) lengthAxiom() (TargetForm, error) {
	bad := func() error {
		return p.errorf("an axiom that is a formula is specified (theories.md §7) and one is built: what a target may state today is `axiom ∀ a ∈ Array(A) : len(a) <= N`")
	}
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
	b, err := p.rawExprTerm()
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(TypeName(p.setDatum(s, "")), "array ") || head(b) != "<=" || len(b.Kids) != 3 || b.Kids[2].Kind != KInt {
		return nil, bad()
	}
	if l := b.Kids[1]; head(l) != "len" || len(l.Kids) != 2 || l.Kids[1].Kind != KName || l.Kids[1].Name != n {
		return nil, bad()
	}
	if b.Kids[2].Int < 1 {
		return nil, p.errorf("an array bound must be at least 1, got %d", b.Kids[2].Int)
	}
	return LengthForm{Max: b.Kids[2].Int}, nil
}

// realizeForm reads `realize OP = A, B … [wrap W] [checked C]`.
func (p *parser) realizeForm() (TargetForm, error) {
	p.next()
	t := p.next()
	f := RealizeForm{Op: t.text}
	if t.kind != tQuoted {
		f.Op = Unspell(f.Op)
	}
	switch f.Op { // two whose own names no program can write
	case "++":
		f.Op = ConcatName
	case "insert":
		f.Op = InsertName
	}
	if err := p.expect("="); err != nil {
		return nil, err
	}
	for {
		if k := p.peek().kind; k != tIdent && k != tQuoted {
			return nil, p.errorf("`realize %s = …` names a declaration, got %s", f.Op, p.peek())
		}
		f.By = append(f.By, p.declName())
		if !p.accept(",") {
			break
		}
	}
	if p.accept("wrap") {
		f.Wrap = p.declName()
	}
	if p.accept("checked") {
		f.Checked = p.declName()
	}
	return f, nil
}

// declName reads a target declaration's name, its module's path then the
// member, `win/str.string_of`, as the declaration is keyed.
func (p *parser) declName() string {
	path := Unspell(p.next().text)
	for p.is("/") && !p.peek().nl {
		p.next()
		path += "/" + Unspell(p.next().text)
	}
	if p.is(".") && !p.peek().nl {
		p.next()
		m := p.next()
		if m.kind == tQuoted {
			return path + "." + m.text
		}
		return path + "." + Unspell(m.text)
	}
	return path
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
func (p *parser) cLayout() (TargetForm, error) {
	p.next() // repr
	f := LayoutForm{Name: p.setName(Unspell(p.next().text))}
	p.next() // c
	if err := p.expect("("); err != nil {
		return nil, err
	}
	p.open(true)
	for !p.is(")") {
		amp := p.accept("&")
		t := p.next()
		if t.kind != tIdent {
			p.close()
			return nil, p.errorf("a C layout lists its fields in the C definition's order, not %s", t)
		}
		l := LayoutField{Name: Unspell(t.text)}
		if amp {
			// `&l`, a nested struct by pointer (ADR 0136 item 2)
			l.ByPtr = true
		} else if p.accept("[") {
			n := p.next()
			k, ok := new(big.Int).SetString(n.text, 10)
			if n.kind != tInt || !ok || !k.IsInt64() || k.Sign() <= 0 || !p.accept("]") {
				p.close()
				return nil, p.errorf("an inline array is `l[N]`, N its C declarator's length (ADR 0136 item 3)")
			}
			l.N = k.Int64()
		} else if p.accept("∈") {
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
			l.Set = TypeName(p.setDatum(set, ""))
			switch {
			case d.kind == tIdent && d.text == "size":
				l.Is = "size"
			case d.kind == tInt && d.text == "0":
				l.Is = "0"
			case d.kind == tIdent && d.text == "len" && p.is("("):
				p.next()
				m := p.next()
				if m.kind != tIdent || !p.accept(")") {
					p.close()
					return nil, p.errorf("a determined length is `len(m)`, m a field of the record")
				}
				l.Is, l.Of = "len", Unspell(m.text)
			default:
				p.close()
				return nil, p.errorf("a field the declaration determines is `= size`, `= 0` or `= len(m)` "+
					"(Theorem F, ADR 0128 item 12), not %s", d)
			}
		}
		f.Fields = append(f.Fields, l)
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
		for !p.is(")") {
			first := p.next()
			if first.kind == tIdent && p.accept(":") {
				n := p.next()
				if n.kind != tInt {
					return nil, p.errorf("a model's packing is `MODEL : p`, p a power of two")
				}
				if f.ModelPack == nil {
					f.ModelPack = map[string]int{}
				}
				f.ModelPack[first.text], _ = strconv.Atoi(n.text)
			} else if first.kind != tInt {
				return nil, p.errorf("a C layout's packing is `pack(p)` or `pack(MODEL : p, …)`, not %s", first)
			} else {
				f.Pack, _ = strconv.Atoi(first.text)
			}
			if !p.accept(",") {
				break
			}
		}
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
			"naming none: write `repr %s c(…)` (ADR 0174)", ShowName(f.Name))
	}
	if p.is("stdcall") && !p.peek().nl {
		f.Conv = p.next().text
	} else if p.claims[f.Name] {
		f.Conv = "cdecl"
	}
	return f, nil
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
		if t.text != "call" || p.peekN(k+1).kind != tIdent {
			continue
		}
		at := k + 2
		for p.peekN(at).text == "[" && p.peekN(at+2).text == "]" { // through an address, `call p[0][12](…)`
			at += 3
		}
		if p.peekN(at).text != "(" {
			continue
		}
		depth := 1
		for j := at + 1; ; j++ {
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
