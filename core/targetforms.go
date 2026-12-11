package core

// A TARGET FILE'S ABSTRACT SYNTAX (ADR 0050 for targets; ADR 0220 step 4). A target file is a list of forms, the free monoid
// over them, and loading it is the monoid homomorphism into fragments under glue, load(F₁ ++ F₂) = load(F₁) ⊔ load(F₂)
// (emit's parseTarget). Its domain was the old notation's datums, which J's target reader built and the loader took apart
// shape by shape; it becomes this syntax's own initial algebra, one constructor a form, form by form. A form that has no node
// yet travels as its datum (Datum), and every node projects back to the datum it replaces (Datum()), so a reader of the old
// notation (the coverage tool, a test) reads the same terms until the last one is converted and the projection deleted.

// TargetForm is one form of a target file.
type TargetForm interface {
	// Datum is the form in the old notation, as J's target reader wrote it before this form had a node.
	Datum() *Term
}

// Datum is a form not yet given a node of its own.
type Datum struct{ T *Term }

func (d Datum) Datum() *Term { return d.T }

// ModuleForm is `module PATH { … }`, and `provides T PATH { … }` where Target is T: a module's forms, in order.
type ModuleForm struct {
	Target string // the target a fragment provides for; "" for a module
	Path   string
	Items  []TargetForm
}

func (m ModuleForm) Datum() *Term {
	head := []*Term{Name("module"), Name(m.Path)}
	if m.Target != "" {
		head = []*Term{Name("provides"), Name(m.Target), Name(m.Path)}
	}
	return app(append(head, Data(m.Items)...)...)
}

// Data is each form's datum, in order.
func Data(fs []TargetForm) []*Term {
	out := make([]*Term, len(fs))
	for i, f := range fs {
		out[i] = f.Datum()
	}
	return out
}

// datumOf is a form's datum where it is one, and nil where it is a node.
func datumOf(f TargetForm) *Term {
	if d, ok := f.(Datum); ok {
		return d.T
	}
	return nil
}

// SetForm is a set's declaration: `set S = host "…"` a host set, `set F(A, …) = host "…${A}…"` a former (ADR 0220 item 4), Host
// the host body; `set S = T` a definition, Set its set as written. Name is the set's name as the reader spells it, Params a
// former's.
type SetForm struct {
	Name    *Term
	Params  []string
	Applied bool  // written with its parameters' parentheses, `set F(…)`, a former even of none
	Host    *Term // the host body's datum: `host "…"` with its clauses
	Set     *Term // a definition's set
}

func (f SetForm) Datum() *Term {
	var head *Term = f.Name
	if f.Applied {
		hs := []*Term{f.Name}
		for _, p := range f.Params {
			hs = append(hs, Name(p))
		}
		head = app(hs...)
	}
	if f.Host != nil {
		return app(Name("type"), head, f.Host)
	}
	return app(Name("type"), head, f.Set)
}

// formGroup is the forms one item reads as, a `pub` declaration and its marker: targetItems takes it apart.
type formGroup []TargetForm

func (g formGroup) Datum() *Term { return app(append([]*Term{Name(programGroup)}, Data(g)...)...) }

// ClaimForm is a named claim (ADR 0053, 0133, 0143): `set Q = fn(x ∈ S, …) (r ∈ R) where φ calls K ordered`, or the claim an arrow
// written as a parameter's set is, named by the reader. It is an arrow-set, Π over its binders into its result, and the host's
// promises: where the datum held binders and markers in one list, which the loader took apart from its end, the node holds them
// apart.
type ClaimForm struct {
	Name    string
	Binders []Binder // the parameters, then the result, `#result` where it is unnamed
	Where   *Term    // the claim's `where`, nil for none
	Markers []*Term  // `calls K` and `ordered`, in the order written
}

// Binder is `x ∈ S`, its set as written.
type Binder struct {
	Name string
	Set  *Term
}

func (c ClaimForm) Datum() *Term {
	kids := []*Term{Name("callback-set"), Name(c.Name)}
	for _, b := range c.Binders {
		kids = append(kids, app(Name(b.Name), b.Set))
	}
	if c.Where != nil {
		kids = append(kids, app(Name("where"), c.Where))
	}
	return app(append(kids, c.Markers...)...)
}

// binders is a claim's binders from the reader's `(x S)` terms.
func binders(ts []*Term) []Binder {
	out := make([]Binder, len(ts))
	for i, t := range ts {
		out[i] = Binder{t.Kids[0].Name, t.Kids[1]}
	}
	return out
}

// HostDeclForm is a host declaration, `fn f(x ∈ S, …) (R) clauses { host … }`: a definition with a host body (abstract.md §2.6,
// ADR 0051). Def is its tree, which the loader reads the primitive off (D's image, HostSig, once); Sig its datum as the reader
// wrote it, the projection, and what the loader reads where Def is nil (a datum the tree could not be read from, so its
// refusal is where it always was).
type HostDeclForm struct {
	Sig *Term
	Def *DefDecl
}

func (h HostDeclForm) Datum() *Term { return h.Sig }

// hostDeclOf is a `sig` with a host body as a node: its tree read by HostDefOf from the datum's own facts, the parameters'
// names by the loader's rule (a bare or compound set positional, `(x S)` named, `none` none).
func hostDeclOf(sig *Term) HostDeclForm {
	n := HostDeclForm{Sig: sig}
	if len(sig.Kids) < 4 {
		return n
	}
	head := sig.Kids[1]
	static, err := StaticParamsOf(head)
	if err != nil {
		return n
	}
	name := head
	if static != nil {
		name = head.Kids[0]
	}
	if name.Kind != KName {
		return n
	}
	var names []string
	switch a := sig.Kids[2]; {
	case a.Kind == KApp:
		for _, k := range a.Kids {
			switch {
			case k.Kind == KName:
				if k.Name != "none" {
					names = append(names, "")
				}
			case k.Kind == KApp && TypeName(k) != "":
				names = append(names, "")
			case k.Kind == KApp && len(k.Kids) == 2 && k.Kids[0].Kind == KName:
				names = append(names, k.Kids[0].Name)
			default:
				return n
			}
		}
	case a.Kind == KName && a.Name != "none":
		names = []string{""}
	}
	variadic := false
	for _, k := range sig.Kids[4:] {
		variadic = variadic || k.Kind == KName && k.Name == "variadic"
	}
	if def, err := HostDefOf(sig, name.Name, names, len(names), static, variadic, ""); err == nil {
		n.Def = def
	}
	return n
}

// HasHostBody reports a `sig` form carrying a `host` body: a declaration of a host's, as against a definition's header.
func HasHostBody(sig *Term) bool {
	for _, k := range sig.Kids {
		if hostWord(k) == "host" {
			return true
		}
	}
	return false
}

// DefForm is one form of a program's definition in a target, D_T (target-system.md §6): read by the program reader into its
// trees and given by D as a program's are, its form with its tree (Form.Tree). T is the term, the projection.
type DefForm struct {
	T *Term
	F Form
}

func (d DefForm) Datum() *Term { return d.T }
