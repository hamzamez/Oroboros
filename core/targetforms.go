package core

// A TARGET FILE'S ABSTRACT SYNTAX (ADR 0050 for targets; ADR 0220 step 4). A target file is a list of forms, the free monoid over them, and loading it is the monoid homomorphism into fragments under glue, load(F₁ ++ F₂) = load(F₁) ⊔ load(F₂) (emit's parseTarget).
// Its domain was the old notation's datums, which J's reader built and the loader took apart shape by shape; it is this syntax's own initial algebra, one constructor a form.

import (
	"math/big"
	"slices"
)

// TargetForm is one form of a target file.
type TargetForm interface {
	// Names are what it declares that a program may name: its module's members (ADR 0078).
	Names() []string
}

// modelForm is a form of the target's model, or a note of its module's, that names nothing a program may.
type modelForm struct{}

func (modelForm) Names() []string { return nil }

// PubForm marks what a module's interface is, beside the declarations it marks (ADR 0078).
type PubForm struct {
	modelForm
	Of []string
}

// UseForm is a module's `use P as A`, its target library's (target-system.md §6).
type UseForm struct {
	modelForm
	F Form
}

// InclusionForm is `axiom T ⊆ A ∩ B`: every value of T is of each. SEVERAL ON ONE LINE because the relation is a set and a concrete type usually satisfies a family: *os.File is a Reader, a Writer,
// a Closer and a ReaderAt, and four lines would suggest four independent facts.
type InclusionForm struct {
	modelForm
	Sub string
	Of  []string
}

// LengthForm is the one axiom that is a formula a target may state today, `axiom ∀ a ∈ Array(A) : len(a) <= N` (theories.md §7).
type LengthForm struct {
	modelForm
	Max int64
}

// SettingForm is a word of the model's record with what it is given: `backend go`, `glue llvm`, `triple "…"`, `runtime "S" lib "D.dll"`.
type SettingForm struct {
	modelForm
	Word string
	Args []string
}

// UnderlyingForm is `underlying T LO..HI`, a host's type over integers.
type UnderlyingForm struct {
	modelForm
	Type, Set string
}

// RealizeForm is `realize OP = A, B … [wrap W] [checked C]` (ADR 0088, 0226): the declarations that realize the language's name OP on this target, in order, its residue's and its checked form.
type RealizeForm struct {
	modelForm
	Op            string
	By            []string
	Wrap, Checked string
}

// HostText is a host's text as a choice of representation gives it: its kind, "" or `expr` or `stmt`, and the two readings of a type (ADR 0083), `read "(${x} & 0xFF)"`.
type HostText struct{ Kind, Text, Read, Write string }

// ReprForm is a choice of representation (theories.md §5.5–§5.9). It declares no name: it chooses how this model realizes something the language already has. Of says what: `int`, the range Lo..Hi held as a word,
// as a pair or as a host's type; `ref` and `niche`, the box and the absent point of the type Name; `segment`, of the tables Name says; `throws`, `narrow`, a host's text; `big`, `divide`, a Choice; `shift`, `wrap`, `double`,
// `scalar`, a width N.
type ReprForm struct {
	modelForm
	Of     string
	Name   string
	Lo, Hi *big.Int
	Choice string
	N      int64
	By     [2]string
	Host   HostText
	// Methods are those of `repr I record { m, … }`: a program may be an I, a record of functions, one for each (ADR 0284).
	Methods []string
}

// LayoutForm is `repr NAME c(l₁, …, lₙ) [pack(p)]` (llvm.md §6b, ADR 0128 item 8): the layout of the record set NAME at a C boundary, its fields in the C definition's order; or, where NAME is a callback's claim, its C signature
// with its convention Conv (§6c).
type LayoutForm struct {
	modelForm
	Name      string
	Fields    []LayoutField
	Pack      int
	ModelPack map[string]int // a model's own packing, `pack(ILP32 : 4)`
	Conv      string         // "" for a layout
}

// LayoutField is one field of a layout: N elements in the struct itself where `l[N]`, by its address where `&l`, and where the declaration determines it, `l ∈ Set = Is`, Is `size`, `0`, or `len` of the field Of.
type LayoutField struct {
	Name        string
	N           int64
	ByPtr       bool
	Set, Is, Of string
}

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
