package eval

import (
	"fmt"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/tally"
)

// Program is a program being staged for a target.
type Program struct {
	all        *refusals               // where every refusal is kept, of a program being asked for all of them (others.go)
	begunText  int                     // how much text those are
	suspended  map[string]string       // the definitions a started function is, by its text and what it holds (suspend.go)
	machine    *emit.Target            // what a notation's run is declared by where the target has no texts (ev.machine)
	blockOf    map[int]block           // what the notations of constants gave, by the application (notation)
	equation   map[string]bool         // whether a function of the logic has an equation at sets it was tried at (hasEquation)
	atSort     map[string]string       // the sorts of a member a call named by leaving its sets out (setLeftOut)
	madeAt     map[string]madeAt       // what each member of a family was made of (family.go)
	families   map[string][]int        // the parameters of each definition that are sets its header names (family.go)
	staged     map[string]bool         // whether a member's body has a meaning at its sets (movesAlone)
	asksSets   map[string]bool         // whether a definition asks what a set it is given is a part of (inclusion.go)
	reach      map[string]bool         // what the entry points name, themselves or through what they name (reached)
	coded      map[string]bool         // the definitions a call of constants to which was code (ofConstants)
	choosing   map[string]bool         // the definitions that choose or loop, or call one that does (chooses)
	run        map[string]bool         // -checked: the claims found open when the program was staged before, run now (runclaim.go)
	plainSlots map[string]string       // the slots whose set nothing says, by name, each with its place's
	checked    bool                    // -checked: an unproven operation traps at run time (ADR 0217 item 7: no loop is run by staging)
	costly     map[int]bool            // the loops whose run cost more than staticLoopSteps, left as code since
	ran        map[string]map[int]bool // each IR function's loops staging ran (ADR 0217), counted proven at its finish
	*core.Resolved
	Target      *emit.Target
	led         *ledger // the ends of the claims written (ledger.go), nil where no compile asks
	rd          *reader
	graphs      map[ruleKey]ruleMemo // the graph of each static rule that stands in no environment, a constant's, once a program (ruleGraph)
	claimed     map[string]status
	unfolded    map[string]string         // each set read through its names (denotes)
	specs       map[string]*ir.Spec       // the logic's functions, each with its equation (lemma.go)
	specSort    map[string]string         // what the values of each are
	ofVar       map[string]string         // the types of the parameters of the one whose equation is being read (claimsort.go)
	laws        map[string]*ir.Law        // the host's, each with its promise (logic.go)
	inProof     map[string]bool           // the lemmas being proven
	notProven   map[string]refusal        // why a definition's claims were not
	speaks      map[string]bool           // whether a definition speaks of one
	asksSet     map[string]bool           // whether a function of the logic asks of the set it is given (conditioned.go)
	consequence map[string]bool           // whether a definition at a set with a condition is a call of the one at its base (conditioned.go)
	standingAt  map[string]bool           // whether its body's claims are at its calls' sets (copies.go)
	standing    map[string]bool           // whether a definition's claim stands with its body's, where asked (logic.go)
	pathsOf     map[string]map[string]int // how many call paths come to a definition, from the entries and from each definition proven (shared.go)
	proving     string                    // the definition whose proof this is, "" where it is the program
	ends        map[string][]byte         // of each definition proven, which of its loops end, in order (endsof.go)
	endsAt      map[int]bool              // and by their nodes, of every copy
	wholes      map[string]bool           // the definitions proven whole, their bodies' claims with them (element.go)
	owing       bool                      // one is being
	tags        map[string]string
	tagOf       map[*core.Term]string
	env         *core.Env
	hostAt      map[int]string
	staticAt    map[int]slot    // a place a function the host keeps uses: a slot from where it is made  // the C struct a place is held as, from its beginning
	applied     map[string]bool // the definitions something calls
	prefix      string          // of its functions' names, the printer's
	makers      []string        // the definitions whose objects are made while the program runs, in the order they are met (maker.go)
	started     []string        // the definitions a process is begun with, in the order they are met (process.go)
	untold      bool            // its refusal is told to nobody (untoldWith)
	alone       bool            // each definition is asked whether it stands by itself, one called once too (attempt)
	general     bool            // a block's integer arguments are values (general)
	probe       bool            // an entry of CloseFrom statements is left for the closed attempt (attempts)
	blocks      bool            // a definition's call a block of its own (ir.Outline)
	theory      bool            // a theory's instance (theory.go): its header the plan's carrier as written, no host's interface
	normal      bool            // a normal form (ADR 0212): staged and read back, nothing decided or represented
	slots, cbs  int             // how many there are
	keep        func(e *ev, name, q string, f Val, d core.CallbackDecl, cs emit.CallbackSig, held map[int]slot) error
	closing     *closing        // what the entry being staged calls, each body once (bodies.go)
	bodyNames   map[string]bool // how many bodies of each name
	// fixed are the entry's parameters given a constant, a realization staged at its call's static arguments (ir.InstanceAt)
	fixed   map[int]int64
	fixedOf string
	counted map[string]bool // the storage terms' functions an entry's count holds
	counts  []entryCount    // each entry's legality, said once the program is decided (5(c), noteCounts)
	// cbKept are the functions the host keeps that are kept already, by their name, λ and slots (slots.go's kept)
	cbKept   map[string]bool
	unstaged map[string]bool    // the entries refused by their own claim, where the others are staged all the same (stageOnly)
	lentMaps map[*core.Sig]bool // the headers whose definitions are lent a map (define.go)
}

// byBlocks says a target's functions are by shape (ir.Outline): LLVM's, where the code is the program's own and its size is the
// measure; the hosts' printers are given every block spliced back for now. ORO_NOBLOCKS says no.
func byBlocks(tg *emit.Target) bool {
	b, _ := tg.ResolveBackend()
	return b == "llvm" && os.Getenv("ORO_NOBLOCKS") == ""
}

// ofTheirModules is a program's headers with what a target's definition answers in its own module's sets, their names being its module's: `(CODE)` in windows/near is
// windows/near's CODE. Read bare it was no set at all, and the claim was asked of nobody: a definition said to answer 0..9 answered 100, and one said to answer an integer a text
// (claimends-2026-12-25). What a parameter is in was read so where it is owed (in).
func ofTheirModules(tg *emit.Target, sigs map[string]*core.Sig) map[string]*core.Sig {
	if PlantAnswerInNoModule {
		return sigs
	}
	var out map[string]*core.Sig
	for n, s := range sigs {
		mod := n[:max(strings.LastIndexByte(n, '.'), 0)]
		if s == nil || s.Unstated || mod == "" || len(tg.Defs[mod]) == 0 || !tg.IsDefinition(n) {
			continue
		}
		c := *s
		same := true
		in := func(ty string) string {
			r := tg.SetIn(mod, ty)
			same = same && r == ty
			return r
		}
		c.Result = in(s.Result)
		c.Results, c.Whole = slices.Clone(s.Results), slices.Clone(s.Whole)
		for i, ty := range c.Results {
			c.Results[i] = in(ty)
		}
		for i, ty := range c.Whole {
			c.Whole[i] = in(ty)
		}
		if !PlantCellInNoModule {
			c.Params = slices.Clone(s.Params)
			for i, p := range c.Params {
				if el := core.CellElem(p.Type); el != "" { // a place, whose set is asked where the place is lent and not by `in` (wall56-2026-12-30)
					c.Params[i].Type = tg.UnfoldType(mod, p.Type)
					same = same && c.Params[i].Type == p.Type
				}
			}
		}
		if same {
			continue
		}
		if out == nil {
			out = maps.Clone(sigs)
		}
		out[n] = &c
	}
	if out == nil {
		return sigs
	}
	return out
}

// PlantCellInNoModule reads the set of a target's own function's `inout` parameter bare, as before (TestALibrarysOwnFunctionTakesACellOfItsSet).
var PlantCellInNoModule bool

// PlantAnswerInNoModule reads the set a target's definition says it answers in as the program's names are read, as before (TestADefinitionsAnswerIsInItsModulesSet).
var PlantAnswerInNoModule bool

// New is a resolved program for its target.
func New(tg *emit.Target, p *core.Resolved) *Program {
	if sigs := ofTheirModules(tg, p.Sigs); len(sigs) > 0 {
		q := *p
		q.Sigs = sigs
		p = &q
	}
	return &Program{Resolved: p, Target: tg, rd: &reader{memo: map[*core.Term]Exp{}}, claimed: map[string]status{}, hostAt: map[int]string{}, staticAt: map[int]slot{}, applied: map[string]bool{}, blocks: byBlocks(tg), general: byBlocks(tg) && os.Getenv("ORO_NOGEN") == ""}
}

// flat is a header whose records and products are their components, in order: a boundary's are a value's atoms.
func (pr *Program) flat(tg *emit.Target, sig *core.Sig) *core.Sig {
	if sig == nil {
		return nil
	}
	s := *sig
	s.Params, s.Results = nil, nil
	for _, p := range sig.Params {
		for k, ty := range leaves(p.Type) {
			n := p.Name
			if k > 0 || ty != p.Type {
				n = fmt.Sprintf("%s.%d", p.Name, k)
			}
			q := p
			q.Name, q.Type = n, ty
			s.Params = append(s.Params, q)
		}
	}
	rs := sig.Results
	if len(rs) == 0 && sig.Result != "" {
		rs = []string{sig.Result}
	}
	var out []string
	for _, r := range rs {
		out = append(out, pr.resultLeaves(r)...)
	}
	s.Result, s.Results = "", nil
	if len(out) == 1 {
		s.Result = out[0]
	} else {
		s.Results = out
	}
	return &s
}

// parts are the sets of a composite value's components, nil for a set whose values are one atom: a record's fields', a product's
// factors', and a variant's, its tag's and its slots' (ADR 0042), whose payload may be any of these again.
func (pr *Program) parts(ty string) []string {
	if core.IsRecord(ty) {
		_, ts := core.RecordFields(ty)
		return ts
	}
	if cs := core.ProdTypes(ty); cs != nil {
		return cs
	}
	if PlantPayloadOneSlot {
		return nil
	}
	if v, ok := pr.variant(ty); ok {
		return append([]string{"int"}, v.slots...)
	}
	return nil
}

// PlantAnswerMiscounted counts an entry point's results where its header declares one, as before (TestAnEntrysAnswerIsItsHeaders).
var PlantAnswerMiscounted bool

// PlantPayloadOneSlot gives a variant inside a variant one result, as before (TestAVariantInAVariantCrossesAsItsParts).
var PlantPayloadOneSlot bool

// payloadParts is whether a declared variant's slot is of several parts.
func (pr *Program) payloadParts(tys []string) bool {
	for i, ty := range tys {
		if i > 0 && pr.parts(ty) != nil {
			return true
		}
	}
	return false
}

// PlantOtherNameDeclared declares what an entry point is given by the name its header writes, `RAS_SERVER_HANDLE = winnt.HANDLE`, which the verifier has for no handle (TestAnEntryTakesAHandleByAnotherName).
var PlantOtherNameDeclared bool

// PlantRowsUnflattened declares a table of products that an entry point answers as such, which nothing it yields is (TestAnEntryAnswersATableOfPairs).
var PlantRowsUnflattened bool

// rowsOf is whether a set is of tables, or maps to values, that are products.
func rowsOf(u string) bool {
	el := core.ArrayElem(u)
	if _, v, ok := core.MapTypes(u); ok {
		el = v
	}
	return el != "" && (core.ProdTypes(el) != nil || core.IsRecord(el))
}

// resultLeaves are the sets of a result's atoms, in order.
func (pr *Program) resultLeaves(ty string) []string {
	ts := pr.parts(ty)
	if ts == nil {
		if u := pr.Target.UnfoldType("", ty); rowsOf(u) && !PlantRowsUnflattened { // a table of products leaves as one comes in, its numbers beside each other
			return []string{flatTable(u, ty)}
		}
		return []string{ty}
	}
	var out []string
	for _, t := range ts {
		out = append(out, pr.resultLeaves(t)...)
	}
	return out
}

// answers are the atoms an entry point gives for a value of its declared results (data.md §5.5.5): a slot the tag does not select holds
// one atom whatever its set, the zero, and a payload of several parts is several results, each its own zero. Counted by the value alone,
// `(Option(Option(Int)))` was refused for giving 3 of 2, or at 'none printed a Go file that does not build.
func (e *ev) entryAnswers(v Val, tys []string) []Val {
	i := 0
	var of func(v Val, ty string) []Val
	of = func(v Val, ty string) []Val {
		ts := e.prog.parts(ty)
		if ts == nil {
			return e.results(tup{vs: []Val{v}})
		}
		var vs []Val
		switch w := e.read(v).(type) {
		case tup:
			vs = w.vs
		case rec:
			vs = w.vs
		}
		if len(vs) == 0 { // the slot's one zero
			out := make([]Val, len(e.prog.resultLeaves(ty)))
			for j := range out {
				out[j] = v
				if u, ok := v.(tup); ok && len(u.vs) == 0 {
					out[j] = integer(0)
				}
			}
			return out
		}
		if len(vs) != len(ts) {
			return e.results(v)
		}
		var out []Val
		for j, x := range vs {
			out = append(out, of(x, ts[j])...)
		}
		return out
	}
	var walk func(v Val) []Val
	walk = func(v Val) []Val {
		if i >= len(tys) {
			return e.results(v)
		}
		if e.prog.parts(tys[i]) == nil {
			if t, ok := e.read(v).(tup); ok && len(t.vs) > 0 { // a product's factor that is a variant, its tag and slots declared in place
				var out []Val
				for _, x := range t.vs {
					out = append(out, walk(x)...)
				}
				return out
			}
		}
		i++
		return of(v, tys[i-1])
	}
	if len(tys) == 1 {
		return of(v, tys[0])
	}
	if t, ok := e.read(v).(tup); ok {
		var out []Val
		for _, x := range t.vs {
			out = append(out, walk(x)...)
		}
		return out
	}
	return e.results(v)
}

func leaves(ty string) []string {
	if core.IsRecord(ty) {
		_, ts := core.RecordFields(ty)
		var out []string
		for _, t := range ts {
			out = append(out, leaves(t)...)
		}
		return out
	}
	if cs := core.ProdTypes(ty); cs != nil {
		var out []string
		for _, t := range cs {
			out = append(out, leaves(t)...)
		}
		return out
	}
	return []string{ty}
}

// Entry is an entry point as a function of the IR.
func (p *Program) Entry(name, irName string) (f *ir.Func, sig *core.Sig, err error) {
	p.hostAt = map[int]string{}
	p.staticAt = map[int]slot{}
	for again := 0; ; again++ {
		slots, cbs, more := p.slots, p.cbs, false
		f, sig, more, err = p.entry(name, irName)
		if !more {
			if f != nil {
				f.Process, f.Unsaid = slices.Contains(p.started, name), p.untold
				f.Within = func(line int32) string {
					if in := p.Resolved.Within(line, name); in != name {
						return in
					}
					return ""
				}
			}
			return f, sig, err
		}
		if again > 20 { // never seen but where a rule is missing, and an answer all the same
			return nil, nil, fmt.Errorf("%s: a cell a function the host keeps touches is not placed after %d stagings, a fault of the compiler's", core.ShowName(name), again)
		}
		if len(p.staticAt) == 0 {
			p.slots = slots // a slot's name stands once given
		}
		p.cbs = cbs
	}
}

func (p *Program) entry(name, irName string) (f *ir.Func, sig *core.Sig, more bool, err error) {
	def := p.Defs[name]
	if def == nil {
		return nil, nil, false, fmt.Errorf("%s is not defined", core.ShowName(name))
	}
	// AN ENTRY POINT'S HEADER IS ITS HOST'S INTERFACE (ADR 0147, 0189 item 3: an `Array(Int)` from outside a table of ℤ); a
	// theory's instance has no host, only the plan that calls it, which hands it the representation's own carrier, a table of
	// digits held in words (tables.md §2.3), so its header is taken as written, as the reducer's instances were
	// (PlantTheoryHeaderIsHosts: a limb instance's table ℤ's, and its class two types, W5)
	if p.theory && !PlantTheoryHeaderIsHosts {
		sig = p.flat(p.Target, p.Sigs[name])
	} else {
		sig = emit.EntrySig(p.Target, p.flat(p.Target, p.Sigs[name]))
	}
	e := p.ev(sig)
	defer func() {
		switch x := recover().(type) {
		case nil:
		case restart:
			more = true
		case already:
			f, err = nil, said_{}
		case refusal:
			// A REFUSAL SAYS ITS LINE, the line of the node it was raised in (D's attribute, read into syn's nodes), as resolution's
			// does (c594a765); a refusal of no node's says none
			if x.claim { // a family's member's, met at a call of it first: a definition's own claim, which says where it is (family.go)
				f, err = nil, fmt.Errorf("%s", x.msg)
			} else if e.line > 0 && !PlantRefusalLineDropped {
				in := p.Resolved.Within(e.line, name)
				f, err = nil, fmt.Errorf("%s, %s: %s", core.ShowName(in), core.Where(e.line, in), x.msg)
			} else {
				f, err = nil, fmt.Errorf("%s: %s", core.ShowName(name), x.msg)
			}
		case ir.Refused:
			f, err = nil, fmt.Errorf("%s: lowering: %s", core.ShowName(name), x.Msg)
		case reshape:
			f, err = nil, fmt.Errorf("%s: a table of elements of one shape is given %s", core.ShowName(name), kind(x.shape))
		default:
			panic(x)
		}
	}()
	body := &region{Region: &ir.Region{T: ir.TYield}}
	e.cur = body
	e.fname, e.entryOf = irName, name
	if s := e.p.Sigs[name]; s != nil {
		e.messages = s.Takes
	}
	if e.all, e.ofEntry = p.all, name; p.all != nil {
		p.all.rests = false
	}
	var params []ir.V
	var val Val
	lentBack := 0 // what it hands back of what it was lent, before its value
	run := func() {
		v := e.eval(p.rd.exp(def), nil)
		if c, ok := v.(clo); ok {
			var as []Val
			for i := range c.lam.Params {
				ty := ""
				if orig := p.Sigs[name]; orig != nil && i < len(orig.Params) {
					ty = orig.Params[i].Type
				}
				if k, ok := p.fixed[i]; ok && name == p.fixedOf {
					as = append(as, integer(k))
					continue
				}
				// AN ENTRY POINT'S PARAMETER IS ITS HOST'S VALUE (ADR 0178, the book's finding 321): a function's set is a definition's parameter, given a λ at each call,
				// and a host has no function of the language to give. Its unknown was a table's, and `k(n)` was refused as an indexing. PlantEntryArrowATable.
				if orig := p.Sigs[name]; orig != nil && orig.Entry && i < len(orig.Params) && core.IsArrowSet(orig.Params[i].Arrow) && !PlantEntryArrowATable {
					panic(refusal{fmt.Sprintf("%s's parameter %s is a function, and an entry point's parameters are given by its host, which has no function of the "+
						"language to give: a function is a definition's parameter, given at each call (ADR 0178)", name, core.ShowName(orig.Params[i].Name)), true, false, 0, false})
				}
				from := len(params)
				as = append(as, e.unknown(ty, &params))
				// A PARAMETER IS CALLED WHAT ITS HEADER CALLS IT, before anything is staged: a value goes by the first name it is given, and the first was the inside's, sort.Ints' own x for
				// the b handed to it. One of several parts, a record's, is its fields'. PlantParameterNamedInside.
				if len(params) == from+1 && !PlantParameterNamedInside {
					e.nameBound(params[from], c.lam.Params[i])
				}
			}
			if p.led != nil {
				p.led.believed[name] = true
				e.clauseKept(p.Sigs[name])
			}
			e.places(name, v, as)
			lent := e.modes(name, v)
			e.given(name, as)
			// AN EXPORT'S OWN CLAIM IS ITS HOST CALL'S (the book's finding 317, ADR 0232 items 2 and 4): under -checked a claim its body does not establish at its unknowns is each call's, and run
			// there; an export's call is its host's, which no call of the program stands for, so it is owed here, at the entry, where its body was staged as an anonymous λ and owed
			// nothing. `export fn r(n ∈ 0..1000) (0..255) { n }` was `return v0` under -checked, with no note. PlantExportClaimLost.
			// AND WITHOUT IT: a claim left to each call for any other cause, a map's values among the parameters, a claim false of a constant, which the evaluator refuses before there is a function to ask, a name nothing binds, was owed by no one,
			// and `export fn f(n ∈ 0..9) (r ∈ Int) ensure r == 7 { 1 }` compiled (exportclaim-2026-12-22). PlantExportClaimUnasked.
			own := c
			own.def = name
			var before []Val
			owes := (p.checked || !PlantExportClaimUnasked) && !PlantExportClaimLost && p.Sigs[name] != nil && p.claimsOf(p.Sigs[name]) && p.claim(name) == each
			if owes {
				before = e.before(own, as)
			}
			v = e.apply(v, as)
			if s := p.Sigs[name]; s != nil {
				e.notReached(s.ResultNo)
				e.notReached(s.EnsureNo)
			}
			e.answersKind(name, p.Sigs[name], as, v)
			if sg := p.Sigs[name]; sg != nil && !e.cur.closed {
				v = e.made(sg, v)
			}
			if owes && !e.cur.closed {
				e.owesResult(c.lam.Body, func() { e.leavingAt(name, func() { e.owesOwn(name, p.Sigs[name], as, before, v) }) })
			} else if sg := p.Sigs[name]; sg != nil && sg.Stated() != nil && !e.cur.closed {
				e.ofMemory(name, sg, sg.Stated(), as, v, false) // proven of the body, and owed of the entry too: the passes after choose what its tables are made of (ir's RunClosed)
			}
			if p.normal && !PlantNormalFormNoEta {
				v = e.eta(v)
			}
			if s := p.Sigs[name]; s != nil && s.Result == core.UnitType && !e.cur.closed {
				was := e.asks(s.ResultNo, "")
				e.owesResult(c.lam.Body, func() { e.in(v, core.UnitType, "", "") }) // the entry's own `()`, 1 = {()} (claim.go)
				e.on = was
			}
			var back []Val
			for i := range as {
				if lent != nil && lent(i) {
					back = append(back, e.read(as[i]))
				}
			}
			lentBack = len(back)
			if len(back) > 0 {
				u, unit := v.(tup)
				if unit && len(u.vs) == 0 {
					v = tup{vs: back} // what is left in what it was lent is all it answers
				} else {
					v = tup{vs: append(back, v)}
				}
				// WHAT AN ENTRY HANDS BACK OF A LENT BUFFER IS OF ITS PARAMETER'S SET, stated or not: a header `()` over a written
				// `w ∈ Array(0..255) linear` declares no primed result (ADR 0140), and the buffer handed back took the word's type
				// by inference, one class fixed as bytes and as words (Theorem D′), and over `Array(Int)` a Go store of 1 into a
				// []*big.Int. Its result is declared as its parameter is (emitstaged-2026-12-06). PlantEntryBackUndeclared.
				declared := len(sig.Results)
				if declared == 0 && sig.Result != "" && sig.Result != core.UnitType {
					declared = 1
				}
				// AND OF A PLACE'S SET, each part of it (ADR 0335): `n ∈ 0..9 inout` is answered as its new value, as a record's fields are. PlantEntryPlaceUndeclared.
				var ts []string
				ps := sig.Params
				if own := p.Sigs[name]; own != nil && !PlantEntryPlaceUndeclared {
					ps = own.Params // by the header's own, sig's being each a part of one
				}
				for i := range as {
					if lent == nil || !lent(i) || i >= len(ps) {
						continue
					}
					if el := core.CellElem(ps[i].Type); el != "" && !PlantEntryPlaceUndeclared {
						ts = append(ts, p.resultLeaves(el)...)
					} else {
						ts = append(ts, p.Target.UnfoldType("", ps[i].Type)) // its class is its parameter's, which fixes it
					}
				}
				if produced := len(e.results(v)); produced == declared+len(ts) && !PlantEntryBackUndeclared {
					{
						rest := sig.Results
						if len(rest) == 0 && declared == 1 {
							rest = []string{sig.Result}
						}
						sig.Result, sig.Results = "", append(ts, rest...)
						if len(sig.Results) == 1 {
							sig.Result, sig.Results = sig.Results[0], nil
						}
					}
				}
			}
		}
		val = v
	}
	run()
	if body.closed {
		body.T = ir.TUnreachable
	} else {
		vals := e.results(val)
		if s := p.Sigs[name]; s != nil && !p.theory && !PlantPayloadOneSlot {
			tys := s.Results
			if len(tys) == 0 && s.Result != "" {
				tys = []string{s.Result}
			}
			// only where a declared result is a variant in another, whose parts a value alone does not say
			if pr := p.payloadParts(tys); pr {
				vals = e.entryAnswers(val, tys)
			}
		}
		// SEVERAL VALUES WHERE ONE IS DECLARED, said of the header and not of the count of results
		if s := p.Sigs[name]; s != nil && !p.theory && !s.Unstated && len(s.Results) == 0 && s.Result != "" && p.parts(s.Result) == nil &&
			s.Result != core.UnitType && !PlantAnswerMiscounted {
			if t, ok := e.read(val).(tup); ok && len(t.vs) > 1 && lentBack == 0 {
				e.refuse("its header says it answers %s, and its body gives %s", core.ShowSet(s.Result), e.armSaid(t))
			}
		}
		for _, a := range vals {
			body.Args = append(body.Args, e.atom(a))
		}
	}
	e.top(body.Region)
	e.binders(body.Region)
	e.b.Process = slices.Contains(p.started, name)
	tail := func(r *ir.Region) (*ir.Func, error) { return p.finished(e, irName, params, r) }
	if n, _ := ir.SizeOf(body.Region); p.probe && n >= CloseFrom {
		return nil, nil, false, errLarge
	}
	if p.closing != nil {
		f, err = p.closed(rootBody(name, irName, e, body, params), tail)
	} else {
		f, err = tail(body.Region)
	}
	if f == nil && err != nil {
		return nil, nil, false, err
	}
	if w := os.Getenv("ORO_IRA"); w != "" && f != nil {
		os.WriteFile(w, []byte(ir.Print(&ir.Program{Target: p.Target.Name, Stage: ir.StageA, Funcs: []*ir.Func{f}})), 0o644)
	}
	// EACH ENTRY'S IR_A, a file of its own (ir's tests read what the compiler stages through the IR's text, ADR 0038)
	if d := os.Getenv("ORO_IRA_DIR"); d != "" && f != nil && irName != "" {
		os.WriteFile(filepath.Join(d, irName+".ir"), []byte(ir.Print(&ir.Program{Target: p.Target.Name, Stage: ir.StageA,
			Funcs: []*ir.Func{f}})), 0o644)
	}
	return f, sig, false, err
}

// finished is what e staged over params as a function of the IR.
func (p *Program) finished(e *ev, name string, params []ir.V, body *ir.Region) (*ir.Func, error) {
	reads, told, written := e.b.ReadsOf(params, body), e.b.Told(params, body), e.b.Written(params, body)
	ir.Prune(p.Target, body, params)
	if err := e.b.ReadsKept(reads, params, body); err != nil {
		return nil, err
	}
	if err := e.b.ToldStill(name, told, params, body); err != nil {
		return nil, err
	}
	e.tellCopies()
	f, err := e.b.Finish(name, params, body)
	if err == nil {
		if err = e.b.KindsOfTheGone(f, written); err != nil {
			return nil, err
		}
	}
	if f != nil {
		f.ParamNames = e.paramNames(params)
		if p.all != nil {
			f.Every = func(err error) { p.all.takes(err) }
		}
		ir.DifferenceCompared(f) // what the reducer's staging did, a law of ℤ's order (ir/difference.go)
		ir.TailBranches(f)       // a choice in a tail is a tail (ADR 0202, ir/tailbranch.go)
		p.endsMarked(f)          // what its definition has proven to end (endsof.go)
	}
	return f, err
}

// ev is an evaluator of the program, of a function of its own.
func (p *Program) ev(sig *core.Sig) *ev {
	return &ev{tg: p.Target, p: p.Resolved, prog: p, rd: p.rd, b: ir.NewBuilder(p.Target, sig), store: map[int]Val{}, ren: map[ir.V]ir.V{}, hostTy: map[ir.V]string{}, madeOf: map[ir.V]made{},
		said: map[ir.V]says{}, lenOf: map[ir.V]ir.V{}, shape: map[int]Val{}, names: map[ir.V]*core.Term{}, conds: map[string]clo{},
		sorts: map[ir.V]string{}, tagsOf: map[ir.V]string{}}
}

// places makes each argument a definition is lent a place that holds it.
func (e *ev) places(name string, v Val, as []Val) {
	lent := e.modes(name, v)
	for i := range as {
		if lent != nil && lent(i) {
			e.nloc++
			w := as[i]
			if t, ok := w.(tab); ok {
				t.live = true
				w = t
			}
			if m, ok := w.(mapv); ok {
				m.live = true
				w = m
			}
			e.store[e.nloc] = w
			as[i] = place{l: e.nloc}
		}
	}
}

// results are the values an entry point answers: its value's atoms, a unit's the integer 0 alone.
func (e *ev) results(v Val) []Val {
	switch w := v.(type) {
	case tup:
		var out []Val
		for _, x := range w.vs {
			if u, ok := x.(tup); ok && len(u.vs) == 0 {
				out = append(out, integer(0)) // 1 is represented by {0} (data.md §3.6)
				continue
			}
			out = append(out, e.results(x)...)
		}
		return out
	case rec:
		var out []Val
		for _, x := range w.vs {
			out = append(out, e.results(x)...)
		}
		return out
	case graph, rule, seg:
		return e.results(e.table(w))
	case tab:
		if len(w.cols) > 1 {
			return []Val{e.interleave(w, nil)}
		}
		// A THEORY'S INSTANCE HANDS A LENT BUFFER BACK LIVE: its caller is the plan, which goes on writing the buffer it lent
		// (a map's cells, ADR 0120), where an entry point's answer is frozen, the program's last word on it. Frozen, a string
		// map's insert had its cells stored into as a frozen table (W7). PlantTheoryBufferFrozen freezes it again.
		if w.live && e.prog.theory && !PlantTheoryBufferFrozen {
			return w.cols
		}
		return e.freeze(w).cols
	}
	return []Val{v}
}

// unknown is a parameter's value: what the host gives, whatever its set says it is.
// PlantUnknownNameOpaque makes a target definition's set named in its module one opaque unknown again (TestANamedSetsUnknownIsItsSet).
var PlantUnknownNameOpaque bool

func (e *ev) unknown(ty string, params *[]ir.V) Val {
	ty = strings.TrimSpace(ty)
	// A SET'S NAME DENOTES ITS SET (ADR 0073), and its unknown is the set's: a record's the record of its fields' unknowns. A target
	// definition's header names its sets in its own module, `template(d ∈ DIALOG)`, which unfolded nowhere else was one opaque
	// value; `.style` of it was no term, its claim fell back to each call, and `tq.f(p ∈ P) (0..9) { p.x }` with x ∈ 0..20 was
	// accepted at f(record { x : 5 }) (appendlen's census, windows/dialog's `where` dropped). PlantUnknownNameOpaque.
	if e.unkMod != "" && !PlantUnknownNameOpaque && !strings.ContainsAny(ty, " ()") {
		if u := e.tg.UnfoldType(e.unkMod, ty); u != ty {
			ty = strings.TrimSpace(u)
		}
	}
	if core.IsRecord(ty) {
		ls, ts := core.RecordFields(ty)
		vs := make([]Val, len(ts))
		for i, t := range ts {
			vs[i] = e.unknown(t, params)
		}
		return rec{ls, vs}
	}
	if ty == core.UnitType && !PlantUnitUnknownOpaque { // the product of nothing has one value, and nothing of it is unknown
		return tup{}
	}
	if cs := core.ProdTypes(ty); cs != nil {
		vs := make([]Val, len(cs))
		for i, t := range cs {
			vs[i] = e.unknown(t, params)
		}
		return tup{vs: vs}
	}
	if strings.HasPrefix(ty, "cell ") {
		return e.unknown(ty[5:], params)
	}
	// AN UNKNOWN OF A VARIANT IS ITS TAG AND ITS SLOTS (ADR 0042, 0196), a program's and Option: the tag one of its constructors', each slot an unknown of its type. A plain value there was applied to a `case`'s arms, so the definition
	// was not decided at its unknowns and its claim fell back to each call's own argument: `f(m ∈ Option(0..9)) (1..9)` answering 0 for 'none was accepted, and `f(s ∈ S, n ∈ 0..9) (0..9)` answering 10 − n for 'c at f('b, n).
	// PlantUnknownSumPlain makes it plain.
	if tag, slots, ok := e.sumApart(ty); ok {
		t := e.b.Fresh()
		*params = append(*params, t)
		e.b.Declare(t, tag.set)
		e.sorts[t], e.tagsOf[t] = "int", tag.name
		vs := []Val{dyn{t}}
		for _, st := range slots {
			vs = append(vs, e.unknown(st, params))
		}
		return tup{vs: vs}
	}
	if v, ok := e.rowsApart(ty, params); ok {
		return v
	}
	v := e.b.Fresh()
	*params = append(*params, v)
	if u := e.tg.UnfoldType("", ty); e.prog.theory && !PlantTheoryHeaderIsHosts && (u == "array int" || u == "buffer int") {
		e.b.Declare(v, u) // the carrier's table of words, not ℤ's (entry's)
	} else {
		d := flatTable(u, ty)
		// A SET UNDER A NAME OF THE TARGET'S IS THAT SET, as everywhere else it is met: `go.Word` is -2^63..2^63-1 and no host type, and declared by its name it reached the IR's verifier as one (W5 at go.wadd, the book's no-add); so is a table of one, and `RAS_SERVER_HANDLE` is winnt.HANDLE.
		if d == ty && !PlantOtherNameDeclared {
			d = u
		}
		e.b.Declare(v, d)
		e.b.Rows(v, rowSets(u))
	}
	e.sorts[v] = sortIn(e.tg.UnfoldType("", ty))
	return e.known(v, ty)
}

// PlantMixedRowsOneColumn leaves an unknown table of rows that are not all numbers one column, as a host's is, before (TestAFieldOfAMixedRowIsKnown).
var PlantMixedRowsOneColumn bool

// rowsApart is a definition's unknown table of rows of several kinds: a table to each part, all of one length, since a function into a product is a function into each of its parts
// (Array(A × B) ≅ Array(A) × Array(B) over one index set). One column of them all has no kind, so what was read from it was no number and no text, and nothing was proven of either.
// A host's table is laid out as the host has it, and stays one.
func (e *ev) rowsApart(ty string, params *[]ir.V) (Val, bool) {
	u := e.tg.UnfoldType("", ty)
	kind, el := "array ", core.ArrayElem(u)
	if x, live := strings.CutPrefix(u, "buffer "); live {
		kind, el = "buffer ", x
	}
	if _, _, sum := e.sumApart(el); !e.defining || PlantMixedRowsOneColumn || core.ProdTypes(el) == nil && !core.IsRecord(el) && !sum || flatTable(u, ty) != ty {
		return nil, false
	}
	sh, ls, ok := e.rowShape(el)
	if !ok || len(ls) < 1 || len(atoms(sh)) != len(ls) {
		return nil, false
	}
	out := tab{shape: sh, live: kind == "buffer "}
	for i, l := range ls {
		c, ok := e.unknown(kind+l, params).(tab)
		if !ok || len(c.cols) != 1 {
			return nil, false
		}
		out.cols = append(out.cols, c.cols[0])
		if i > 0 {
			e.sameLen(tab{shape: dyn{-1}, cols: out.cols[:1]}, tab{shape: dyn{-1}, cols: out.cols[i:]})
		}
	}
	return out, true
}

// rowShape is the shape of a row of the set ty and the sets of its columns, a variant's its tag's and then its slots', as a table the program makes of them has (columnsOf): a row of one column for the whole of a variant had no tag to be told apart by, and a
// definition of a table of such rows was proven by nobody but its calls (verdicts-2027-01-01). Not ok where a part is a table or a map, which a column holds none of.
func (e *ev) rowShape(ty string) (sh Val, cols []string, ok bool) {
	ty = strings.TrimSpace(ty)
	if !strings.ContainsAny(ty, " ()") {
		ty = strings.TrimSpace(e.tg.UnfoldType("", ty))
	}
	each := func(tys []string) ([]Val, bool) {
		vs := make([]Val, len(tys))
		for i, t := range tys {
			v, cs, ok := e.rowShape(t)
			if !ok {
				return nil, false
			}
			vs[i], cols = v, append(cols, cs...)
		}
		return vs, true
	}
	if core.IsRecord(ty) {
		ls, ts := core.RecordFields(ty)
		vs, ok := each(ts)
		return rec{ls, vs}, cols, ok
	}
	if cs := core.ProdTypes(ty); cs != nil {
		vs, ok := each(cs)
		return tup{vs: vs}, cols, ok
	}
	if tag, slots, ok := e.sumApart(ty); ok && !PlantRowsOfVariantsOneColumn {
		t := e.b.Fresh()
		e.sorts[t], e.tagsOf[t] = "int", tag.name
		cols = append(cols, tag.set)
		vs, ok := each(slots)
		return tup{vs: append([]Val{dyn{t}}, vs...)}, cols, ok
	}
	_, _, isMap := core.MapTypes(ty)
	_, sum := e.prog.variant(ty)
	return e.ofSet(ty), []string{ty}, !isMap && !sum && core.ArrayElem(ty) == ""
}

// tagSet is a variant's tags: its name, and the range they lie in.
type tagSet struct{ name, set string }

// PlantRowsOfVariantsOneColumn leaves an unknown table of rows that hold a variant one column, as before (TestATableOfRecordsIsHandedOn).
var PlantRowsOfVariantsOneColumn bool

// sumApart is the set of a variant's tags and those of its slots, of one a program declares and of Option.
func (e *ev) sumApart(ty string) (tag tagSet, slots []string, ok bool) {
	if PlantUnknownSumPlain {
		return tagSet{}, nil, false
	}
	ends := func(tags ...string) string {
		var lo, hi *big.Int
		for _, g := range tags {
			t, ok := intOf(e.global(g))
			if !ok {
				return ""
			}
			if lo == nil || t.Cmp(lo) < 0 {
				lo = t
			}
			if hi == nil || t.Cmp(hi) > 0 {
				hi = t
			}
		}
		return "int " + lo.String() + " " + hi.String()
	}
	name, args := ty, []string(nil)
	if f, as, ok := core.Applied(ty); ok {
		name, args = f, as
	}
	if name == "option" && len(args) == 1 {
		set := ends(core.SomeTag(), core.NoneTag())
		return tagSet{e.prog.tagSets()[core.SomeTag()], set}, args, set != ""
	}
	s := e.p.Sums[name]
	if s == nil || len(s.Variants) == 0 {
		return tagSet{}, nil, false
	}
	var tags []string
	for _, v := range s.Variants {
		tags = append(tags, core.WordsOf(name)+core.TagSym(v.Name)+"#tag")
	}
	set := ends(tags...)
	return tagSet{name, set}, s.SlotTypes(args), set != ""
}

// PlantUnknownSumPlain makes an unknown of Option(T) a plain value, as before (TestAnOptionsUnknownIsAVariant).
var PlantUnknownSumPlain bool

// Run is the program's run as a function: its entry point `main`, and on a target printed as LLVM IR the process's end after it
// (ADR 0093), decided, and the functions beside it that make objects while it runs.
func Run(tg *emit.Target, r *core.Resolved, checked bool, note func(string)) (*ir.Func, []*ir.Func, *ir.Legality, string, error) {
	var f *ir.Func
	var beside []*ir.Func
	var leg *ir.Legality
	var entry string
	err := drafted(r.Draft, checked, note, func(checked bool, note func(string), open map[string]bool) error {
		return attempts(tg, r.Draft, checked, note, open, func(how attempt, note func(string)) error {
			g, others, l, e, err := run(tg, r, checked, note, how, open)
			if err == nil {
				f, beside, leg, entry = g, others, l, e
			}
			return err
		})
	})
	// the IR's name for the entry, `oro-main`, is the program's `main` in what it says (its claims, decided there)
	err = renamed(err, "oro-main", "main")
	return f, beside, leg, entry, err
}

// KindsAsked counts the times a program's definitions that nothing calls were asked their kinds, and PlantKindsAtEachBody asks at each body compiled apart (TestTheKindsAreAskedOnce).
var (
	KindsAsked           tally.N
	PlantKindsAtEachBody bool
)

func run(tg *emit.Target, r *core.Resolved, checked bool, note func(string), how attempt, open map[string]bool) (*ir.Func, []*ir.Func, *ir.Legality, string, error) {
	entry := ""
	for _, q := range r.Exports {
		if q == "main" || strings.HasSuffix(q, ".main") {
			entry = q
			break
		}
	}
	// A PROGRAM WITH NO ENTRY POINT still says what its lines owe (ADR 0204): its claims and its definitions' sorts are decided
	// first, as the old compiler checked every definition, and its want of a `main` is said after. `export fn same(…) { f == g }`
	// was refused for its missing main where its comparison of two functions is the error. PlantNoEntryFirst says it first.
	noEntry := func() error { return fmt.Errorf("the program has no entry point: it needs `export fn main() { … }`") }
	if entry == "" && PlantNoEntryFirst {
		return nil, nil, nil, "", noEntry()
	}
	env, err := tg.EnvResolved(r)
	if err != nil {
		return nil, nil, nil, "", loading(err)
	}
	if err := env.CheckProgram(nil); err != nil {
		return nil, nil, nil, "", loading(err)
	}
	if err := r.CheckProcesses(); err != nil {
		return nil, nil, nil, "", loading(err)
	}
	if err := r.CheckAddresses(tg); err != nil {
		return nil, nil, nil, "", loading(err)
	}
	if err := r.CheckSpread(); err != nil {
		return nil, nil, nil, "", loading(err)
	}
	p := New(tg, r)
	p.checked, p.run = checked, open
	if !how.closed {
		p.led = newLedger(p)
	}
	p.env, p.prefix = env, "oro"
	p.general, p.alone, p.probe = p.general && how.general, how.alone, how.probe
	p.untold = p.untoldWith(how.general, checked) || how.closed
	if entry == "" {
		var sigs []*core.Sig
		for _, s := range r.Sigs {
			sigs = append(sigs, s)
		}
		p.keeping(sigs, note)
		if err := p.Claims(); err != nil {
			return nil, nil, nil, "", err
		}
		if err := p.Kinds(); err != nil {
			return nil, nil, nil, "", err
		}
		return nil, nil, nil, "", noEntry()
	}
	def := r.Defs[entry]
	if def.Kind != core.KFn || len(def.Params) != 0 {
		return nil, nil, nil, "", fmt.Errorf("main takes no arguments")
	}
	program := entry // what a message calls the entry: the program's, not its wrapper's
	if b, _ := tg.ResolveBackend(); b == "llvm" {
		r.Defs["#run"] = core.Fn(nil, core.App(core.Fn([]string{"_"}, core.App(core.Name("llvm/os.exit"), core.Int(0))), core.App(core.Name(entry))))
		r.Sigs["#run"] = r.Sigs[entry]
		entry = "#run"
	}
	named := func(err error) error {
		if entry != program {
			return renamed(err, core.ShowName(entry), core.ShowName(program))
		}
		return err
	}
	var sigs []*core.Sig
	for _, s := range r.Sigs {
		sigs = append(sigs, s)
	}
	p.keeping(sigs, note)
	if err := p.Claims(); err != nil {
		return nil, nil, nil, "", err
	}
	// what a verdict of its own an error is: a refusal of the entry is said as the program's, a staging error too
	type said struct{ error }
	//
	// THE DEFINITIONS NOTHING CALLS are asked their kinds once the entry is compiled, when what it calls is known (whole). Asked of each body compiled apart they were every one not called yet, forty times over: 31 of 38 seconds of a
	// program that reads JSON (kindsonce-2026-12-29). PlantKindsAtEachBody.
	stands := func(f *ir.Func, leg *ir.Legality, whole bool) error {
		if err := leg.RefusalUnder(entry, tg, checked); err != nil {
			return said{named(err)}
		}
		if err := leg.SizeRefusal(entry, tg); err != nil && !(PlantBodysSizeUnasked && !whole) && !(PlantSizeAskedLast && whole) {
			return said{named(err)}
		}
		if whole || PlantKindsAtEachBody {
			KindsAsked.Inc()
			if err := p.Kinds(); err != nil {
				return err
			}
		}
		ir.SelectShifts(tg, f)
		if p.blocks {
			return ir.Final(tg, f)
		}
		return nil
	}
	finish := func(f *ir.Func, leg *ir.Legality, _ func(string)) error { return stands(f, leg, true) }
	var beside []*ir.Func
	sum := &ir.Legality{}
	closes := func() {
		if how.closed {
			p.closing = &closing{of: map[string]*body{}, first: map[string]string{}, fails: map[string]int{}, sigs: sigs, finish: func(b *body) error { return stands(b.f, b.leg, false) }}
		}
	}
	// closed takes the bodies of the function compiled last
	closed := func(name string, err error) error {
		if p.closing == nil {
			return err
		}
		if err != nil {
			return err
		}
		p.closing.tellNotes(name, note)
		for _, b := range p.closing.order {
			beside = append(beside, b.f)
			sum.Add(*b.leg)
		}
		p.closing = nil
		return nil
	}
	closes()
	f, leg, staging, err := p.completed(entry, "oro-main", sigs, checked, note, finish)
	if err = closed("oro-main", err); err != nil {
		if s, ok := err.(said); ok {
			return nil, nil, nil, "", s.error
		}
		if staging {
			return nil, nil, nil, "", named(err)
		}
		return nil, nil, nil, "", err
	}
	// WHAT IT STARTS is a function beside it, and may start others; the program is the one they are made into (process.go)
	us := []Unit{{Name: "oro-main", Local: "main", def: entry, entry: true, Func: f}}
	unit := func(q string) (*ir.Func, error) {
		closes()
		f, l, _, err := p.completed(q, "oro-"+q[strings.LastIndex(q, ".")+1:], sigs, checked, note, func(f *ir.Func, l *ir.Legality, _ func(string)) error {
			if err := l.RefusalUnder(q, tg, checked); err != nil {
				return err
			}
			if err := l.SizeRefusal(q, tg); err != nil {
				return err
			}
			ir.SelectShifts(tg, f)
			if p.blocks {
				return ir.Final(tg, f)
			}
			return nil
		})
		if err = closed("oro-"+q[strings.LastIndex(q, ".")+1:], err); err != nil {
			return nil, renamed(err, "oro-"+q[strings.LastIndex(q, ".")+1:], core.ShowName(q))
		}
		leg.Add(*l)
		return f, nil
	}
	for i := 0; i < len(p.started); i++ {
		q := p.started[i]
		f, err := unit(q)
		if err != nil {
			return nil, nil, nil, "", err
		}
		us = append(us, Unit{Name: f.Name, Local: q, def: q, Func: f})
	}
	if tg.Orders != nil && !slices.ContainsFunc(us, func(u Unit) bool { return ir.HasProcesses(u.Func) }) {
		ir.Unyielded(f)
	}
	if slices.ContainsFunc(us, func(u Unit) bool { return ir.HasProcesses(u.Func) }) {
		if us, err = scheduled(tg, "main", us); err != nil {
			return nil, nil, nil, "", err
		}
		f = us[0].Func
		ir.Canonicalize(f)
	}
	// AND WHAT MAKES AN OBJECT WHILE THE PROGRAM RUNS, a function of its own (maker.go)
	for i := 0; i < len(p.makers); i++ {
		g, err := unit(p.makers[i])
		if err != nil {
			return nil, nil, nil, "", err
		}
		beside = append(beside, g)
	}
	if b, _ := tg.ResolveBackend(); p.blocks {
		if _, err := ir.Outline(tg, p.outlineAt(b)); err != nil {
			return nil, nil, nil, "", err
		}
	}
	if err := p.led.balance(); err != nil {
		return nil, nil, nil, "", err
	}
	if how.closed && !p.blocks && !PlantRunNotFinal { // what refuses it once its representations are fixed is asked here too, where it may yet be compiled whole
		for _, g := range append([]*ir.Func{f}, beside...) {
			if err := ir.ToP(tg, g.Clone()); err != nil {
				return nil, nil, nil, "", err
			}
		}
	}
	leg.Add(*sum)
	if PlantSizeAskedLast {
		return f, beside, leg, strings.TrimPrefix(entry, "#"), leg.SizeRefusal(entry, tg)
	}
	return f, beside, leg, strings.TrimPrefix(entry, "#"), nil
}

// flatTable is a table of products as its host gives it: the components beside each other, in the set that holds them all.
func flatTable(unfolded, ty string) string {
	// A TABLE OF ANY INTEGERS IS ONE (ADR 0189, ρ position by position): `Array(Int)` is [0, n) → ℤ, its elements no words by
	// storage. Declared a table of words, half(t ∈ Array(Int)) (-2^62..2^62) was proven of t[0] / 2, and answered past it for
	// 10^30 (TestAClaimHoldsOfATableOfAnyIntegers); an export's took the host's words. PlantTableOfIntWords.
	if (unfolded == "array int" || unfolded == "buffer int") && !PlantTableOfIntWords {
		return strings.TrimSuffix(unfolded, "int") + core.ZRange
	}
	if m, live := strings.CutPrefix(unfolded, "buffer "); strings.HasPrefix(m, "map ") { // a map of products, its values' numbers in a row
		if k, x, ok := core.MapTypes(m); ok && (core.IsRecord(x) || core.ProdTypes(x) != nil) {
			if live {
				k = "buffer map " + k
			} else {
				k = "map " + k
			}
			if xs := leaves(x); len(xs) > 1 {
				return k + " prod(" + strings.Join(xs, ", ") + ")"
			} else if len(xs) == 1 {
				return k + " " + xs[0]
			}
		}
		return ty
	}
	for _, p := range []string{"array ", "buffer "} {
		el := strings.TrimPrefix(unfolded, p)
		if el == unfolded || core.ProdTypes(el) == nil && !core.IsRecord(el) {
			continue
		}
		var lo, hi *big.Int
		open := false
		for _, t := range leaves(el) {
			l, h, ok := core.RangeEnds(t)
			if !ok && t != "int" {
				return ty
			}
			open = open || l == nil || h == nil
			if l != nil && (lo == nil || l.Cmp(lo) < 0) {
				lo = l
			}
			if h != nil && (hi == nil || h.Cmp(hi) > 0) {
				hi = h
			}
		}
		if open {
			return p + "int"
		}
		return p + "int " + lo.String() + " " + hi.String()
	}
	return ty
}

// rowSets are the sets of a table of products' columns, where each is one of integers: what flatTable has as their hull.
func rowSets(unfolded string) []string {
	el, ok := strings.CutPrefix(unfolded, "buffer ")
	if !ok {
		el = core.ArrayElem(unfolded)
	}
	if core.ProdTypes(el) == nil && !core.IsRecord(el) {
		return nil
	}
	sets := leaves(el)
	for _, t := range sets {
		if _, _, ok := core.RangeEnds(t); !ok && t != "int" {
			return nil // rows of several kinds are a table to each part (rowsApart)
		}
	}
	return sets
}

// PlantNoEntryFirst says a program's want of a main before deciding what it says (TestEqualityIsTheDiagonal).
var PlantNoEntryFirst bool

// PlantTableOfIntWords declares an unknown table of Int a table of words (TestAClaimHoldsOfATableOfAnyIntegers).
var PlantTableOfIntWords bool

// eta is a value read back at its type (ADR 0212): a function, which no residual holds, is λx̄. f(x̄), its body staged with its
// parameters unknowns in a λ region of its own (the IR's `fn`, as a callback's), η-expansion, NbE's reify at an arrow; a primitive
// given as a value is its name. Anything else is itself.
func (e *ev) eta(v Val) Val {
	if e.cur.closed {
		return v
	}
	switch f := v.(type) {
	case glob:
		if _, prim := e.tg.Prims.Get(f.name); prim {
			return e.one(ir.Stmt{Op: ir.OGlobal, Name: f.name})
		}
	case clo:
		body := &region{Region: &ir.Region{T: ir.TYield}, many: true, fn: true}
		e.within(body, func() {
			var ps []ir.V
			args := make([]Val, len(f.lam.Params))
			for i := range args {
				args[i] = e.unknown("", &ps)
			}
			body.Params = ps
			w := e.eta(e.apply(f, args))
			if e.cur.closed {
				body.T = ir.TUnreachable
				return
			}
			for _, a := range e.results(w) {
				body.Args = append(body.Args, e.atom(a))
			}
		})
		return e.one(ir.Stmt{Op: ir.OFn, Sub: []*ir.Region{body.Region}})
	case choice:
		return e.branch(f.c, func() Val { return e.eta(f.a) }, func() Val { return e.eta(f.b) })
	}
	return v
}

// PlantNormalFormNoEta reads a function-valued definition back as it was, refused as a value of staging (TestANormalForm).
var PlantNormalFormNoEta bool

// PlantTheoryBufferFrozen freezes a lent buffer a theory's instance hands back (TestTheRealizationsByTheEvaluator).
var PlantTheoryBufferFrozen bool

// PlantEntryPlaceUndeclared declares a place that an entry point is lent as the place and not what is in it, as before (TestAnExportAnswersItsPlaces).
var PlantEntryPlaceUndeclared bool

// PlantEntryBackUndeclared leaves what an entry hands back of a lent buffer its header does not state to inference, and a result's
// `Array(Int)` the word's, as before (emit's TestAnEntrysLentBufferIsHandedBackInItsSet).
var PlantEntryBackUndeclared bool

// paramNames are an entry's parameters by the names the program bound them to, "" where none: a refusal's `known:` says its
// facts in them (ir/known.go).
func (e *ev) paramNames(params []ir.V) []string {
	out := make([]string, len(params))
	for i, v := range params {
		if t := e.names[v]; t != nil && t.Kind == core.KName {
			out[i] = t.Name
		}
	}
	return out
}

// PlantRefusalLineDropped formats an entry point's refusal without its line (TestARefusalSaysItsLine).
var PlantRefusalLineDropped bool

// renamed is err said of `to` where it is of `from`: its subject, before `: ` or before its line, `, line N: `.
// toldAs is an error said in other words, and still the error it is.
type toldAs struct {
	msg string
	err error
}

func (t *toldAs) Error() string { return t.msg }
func (t *toldAs) Unwrap() error { return t.err }

func renamed(err error, from, to string) error {
	if err == nil {
		return nil
	}
	msg := err.Error()
	if strings.HasPrefix(msg, from+": ") || strings.HasPrefix(msg, from+", line ") {
		// EVERY OCCURRENCE: a message that names the function again inside it, the double word's theory's, kept the second
		// (programnames-2026-12-21). PlantRenamedHeadOnly.
		if PlantRenamedHeadOnly {
			return &toldAs{to + msg[len(from):], err}
		}
		// and a name said twice in a row, the command's and the message's, once: `main: main: round(…)` said nothing more
		return &toldAs{strings.ReplaceAll(strings.ReplaceAll(msg, from, to), to+": "+to+": ", to+": "), err}
	}
	return err
}

// Renamed is a refusal of the function from said as the program's to, wherever it is said: what a command does with the IR after
// Run (cmd/build's printers, which verify it) names the IR's function, `oro-main`, as Run's own refusals no longer do.
func Renamed(err error, from, to string) error { return renamed(err, from, to) }

// PlantRenamedHeadOnly renames a message's head alone, as before (TestARenamedRefusalSaysTheProgramsNameThroughout).
var PlantRenamedHeadOnly bool

// PlantEntryArrowATable makes an entry point's function parameter a table's unknown, as before (TestAnEntryPointsArrowIsRefusedSayingSo).
var PlantEntryArrowATable bool

// PlantExportClaimLost owes an export's own result claim nowhere under -checked, as before: false, it was neither run nor refused (TestAnExportsClaimIsItsHostCalls).
var PlantExportClaimLost bool

// PlantExportClaimUnasked owes an export's claim at its entry under -checked alone (TestAnExportsClaimIsOwed).
var PlantExportClaimUnasked bool

// PlantParameterNamedInside leaves an entry's parameter to the first binder it meets, as before (TestATableHeldInTwoWaysSaysWhoAsks).
var PlantParameterNamedInside bool

// PlantUnitUnknownOpaque makes the unknown of () one opaque value, which no pattern `()` takes apart: a process whose one message is () was refused as a value applied to a function (TestAMessageMayBeNothing).
var PlantUnitUnknownOpaque bool

// PlantRunNotFinal leaves what refuses a program whose bodies are apart, once its representations are fixed, to its printing, where nothing compiles it again (TestABodyIsOfTheKindsItSays).
var PlantRunNotFinal bool

// PlantBodysSizeUnasked asks a size of the entry alone, as before: a program that is run was built with a table of unproven size in a body compiled apart, and `gen` refused it (TestABodysSizeIsAskedOfAProgramThatRuns).
var PlantBodysSizeUnasked bool

// PlantSizeAskedLast asks the entry's sizes when its bodies can no longer be opened, as before, so the whole way was given up for one of them (the same test).
var PlantSizeAskedLast bool
