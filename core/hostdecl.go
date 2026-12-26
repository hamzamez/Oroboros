package core

import "strings"

// A HOST DECLARATION, `fn f(x ∈ S, …) (R) clauses { host … }` (docs/spec/abstract.md §2.6, ADR 0051, 0220), read once: a definition whose claim is an axiom, checked against the host (ADR 0022), and whose body is the host's. J's target reader fills it as it reads,
// and the loader makes the primitive of it (emit's primOf). It was a list in the old notation, read into a tree, written back as the list and read again.
//
// A HEADER WITH NO BODY, Body nil, is an operation symbol (ADR 0093): f ∈ (S → R) and nothing more, which a glued fragment defines under the same header, or a symbol of the logic (ADR 0268).
//
// A CONSTANT, `N ∈ set { v } = host "s"`, is the declaration of no parameter whose result is set { v }: its value is what the analysis reads, its spelling what the printer writes (theories.md §8.3).
type HostDecl struct {
	Name   string
	Static []StaticParam // the λ's that binds sets, `fn f(E ⊆ T) { fn … }` (ADR 0066)
	// Params are the parameters as the core's threaded state has them, a table lent `(buffer V)`, a cell by reference `(cell T)`, and after the declared ones the results a C call fills (Outs).
	Params []Binder
	// Result is the result as the core threads it (ADR 0070): each table lent handed back first, then the host's own.
	Result                        *Term
	Pure, Index, Variadic, Throws bool
	Implicit                      bool // the compiler may write the call (ADR 0292)
	Where, Ensures                *Term
	InPlace                       [][2]int          // the result's components that are a table written in place, each (component, parameter)
	Said                          map[string]string // the program's name for each of its results, by the claim's (Sig.Said)
	InTurn                        []int             // the parameters that are objects whose methods the host calls one after another, on the caller's thread (ADR 0284)
	Outs                          []int             // a C call's out-results, cell parameters a caller omits (ADR 0131)
	// Over are the callbacks whose parameters are a table's elements, by index, each claim parameter's table or −1 (`x ∈ elems(a)` in an arrow, ADR 0175), and CallsLen those whose count is at most a table's length.
	Over, CallsLen map[int][]int
	Body           *HostBody
}

// StaticParam is one static parameter of a declaration: its name, and the set T when it ranges over T's subsets (`E ⊆ T`).
type StaticParam struct {
	Name     string
	SubsetOf string
}

// HostBody is `host [KIND] "template" clauses…`, or a C function by its call (ADR 0094, 0131).
type HostBody struct {
	Kind     string // "expr" or "stmt"; "" for a set's and a constant's, which are values
	Template string // its named holes positional
	Call     *CCall
	Import   string
	Externs  []string // what else of the package its text names
	Lib      string
	Checked  string // the checked form's operation
	CommaOk  bool   // the host gives the option as (v, ok)
	Niche    string // "NULL" or "-1", a failed call's value (ADR 0146)
	Segment  *SegmentCall
}

// CCall is `call F(a…) [stdcall]`: the symbol, its convention, and its arguments, terms over the parameters and results; nil where none are written.
type CCall struct {
	Sym, Conv string
	Path      []int // `p[0][12](…)`, a function whose address is read from the parameter Sym: the words of memory followed, each by its place
	Args      []*Term
	Written   bool // the arguments are written, `F()` too
}

// SegmentCall is the call over a segment of parameter At, where the host has no value for b[lo:hi] (ADR 0190 item 1).
type SegmentCall struct {
	At       int
	Template string
}

// Spelling is a host body that is a spelling alone, a set's.
func (h *HostBody) Spelling() (string, bool) {
	if h == nil || h.Kind != "" || h.Call != nil || h.Import != "" || h.Lib != "" || h.Checked != "" || h.CommaOk || h.Niche != "" || h.Segment != nil {
		return "", false
	}
	return h.Template, true
}

func (h *HostDecl) Names() []string { return []string{h.Name} }

// Header is a header with no body as the form its definition's header is, `(sig f ((x S)…) R clause…)` (ToForm).
func (h *HostDecl) Header() *Term {
	ps := &Term{Kind: KApp}
	for _, b := range h.Params {
		ps.Kids = append(ps.Kids, App(Name(b.Name), b.Set))
	}
	t := &Term{Kind: KApp, Kids: []*Term{Name("sig"), Name(h.Name), ps, h.Result}}
	for _, m := range []struct {
		word string
		on   bool
	}{{"pure", h.Pure}, {"index", h.Index}, {"variadic", h.Variadic}, {"throws", h.Throws}, {"implicit", h.Implicit}} {
		if m.on {
			t.Kids = append(t.Kids, Name(m.word))
		}
	}
	if h.Where != nil {
		t.Kids = append(t.Kids, App(Name("where"), h.Where))
	}
	if h.Ensures != nil {
		t.Kids = append(t.Kids, App(Name("ensures"), h.Ensures))
	}
	return t
}

// hostWord is the head of `(word …)`, or a bare word itself, or "".
func hostWord(t *Term) string {
	switch {
	case t.Kind == KName:
		return t.Name
	case t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName:
		return t.Kids[0].Name
	}
	return ""
}

// bodySaid is why a host body is none of a function's, "" where it is one.
func (h *HostBody) bodySaid(name string) string {
	switch {
	case h.Kind == "":
		return ShowName(name) + "'s host body says no kind: `host expr \"template\" …`, `host stmt \"template\" …` or `host expr call SYMBOL(…)`"
	case h.Template == "" && h.Call == nil:
		return ShowName(name) + " is " + h.Kind + " and needs an emission template"
	}
	return ""
}

// oneClause refuses a clause written a second time, where the second replaced the first and what the author wrote vanished.
func (p *parser) oneClause(name, word string, twice bool, say string) error {
	if !twice {
		return nil
	}
	return p.errorf("%s gives `%s` twice, and one would be dropped; %s", ShowName(name), word, strings.TrimSpace(say))
}
