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
