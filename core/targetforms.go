package core

// A TARGET FILE'S ABSTRACT SYNTAX (ADR 0050 for targets; ADR 0220 step 4). A target file is a list of forms, the free monoid over them, and loading it is the monoid homomorphism into fragments under glue, load(F₁ ++ F₂) = load(F₁) ⊔ load(F₂) (emit's parseTarget).
// Its domain was the old notation's datums, which J's reader built and the loader took apart shape by shape; it is this syntax's own initial algebra, one constructor a form. The model's own data has no node yet, and travels as its datum (Datum).

import "slices"

// TargetForm is one form of a target file.
type TargetForm interface {
	// Names are what it declares that a program may name: its module's members (ADR 0078).
	Names() []string
}

// Datum is a form not yet given a node of its own.
type Datum struct{ T *Term }

func (Datum) Names() []string { return nil }

// ModuleForm is `module PATH { … }`, and `provides T PATH { … }` where Target is T: a module's forms, in order.
type ModuleForm struct {
	Target string // the target a fragment provides for; "" for a module
	Path   string
	Items  []TargetForm
}

func (ModuleForm) Names() []string { return nil } // its own are its module's

// SetForm is a set's declaration: `set S = host "…"` a host set, `set F(A, …) = host "…${A}…"` a former (ADR 0220 item 4), Host
// the host body; `set S = T` a definition, Set its set as written. Name is the set's name as the reader spells it, Params a
// former's.
type SetForm struct {
	Name    *Term
	Params  []string
	Applied bool // written with its parameters' parentheses, `set F(…)`, a former even of none
	Host    *HostBody
	Set     *Term // a definition's set
}

func (f SetForm) Names() []string { return []string{f.Name.Name} }

// formGroup is the forms one item reads as, a `pub` declaration and its marker: targetItems takes it apart.
type formGroup []TargetForm

func (g formGroup) Names() []string {
	var out []string
	for _, f := range g {
		for _, n := range f.Names() {
			if !slices.Contains(out, n) {
				out = append(out, n)
			}
		}
	}
	return out
}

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

func (c ClaimForm) Names() []string { return []string{c.Name} }

// binders is a claim's binders from the reader's `(x S)` terms.
func binders(ts []*Term) []Binder {
	out := make([]Binder, len(ts))
	for i, t := range ts {
		out[i] = Binder{t.Kids[0].Name, t.Kids[1]}
	}
	return out
}

// DefForm is one form of a program's definition in a target, D_T (target-system.md §6): read by the program reader into its
// trees and given by D as a program's are, its form with its tree (Form.Tree). T is the term, the projection.
type DefForm struct {
	T *Term
	F Form
}

func (d DefForm) Names() []string {
	switch hostWord(d.T) {
	case "sig", "def", "const", "type", "callback-set":
		if len(d.T.Kids) > 1 {
			head := d.T.Kids[1]
			if head.Kind == KApp && len(head.Kids) > 0 { // its static parameters aside
				head = head.Kids[0]
			}
			if head.Name != "" {
				return []string{head.Name}
			}
		}
	}
	return nil
}
