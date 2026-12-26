package eval

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// Written is the program's expression at A..E - 1 of a notation's text, over the names the text writes that are in scope where it stands (ADR 0304, core/written.go).
type Written struct {
	jump
	First, Indent int
	Text          string
	A, E          Exp
	Names         []string
	Xs            []Exp
}

// written reads that part as J and evaluates it closed over those names: an argument of the notation's meaning, worked out where the meaning asks for it. What it says wrong is said at its place in the text.
func (e *ev) written(t Written, en *env) Val {
	at := func(x Exp) int64 {
		n, ok := intOf(e.eval(x, en))
		if !ok || !n.IsInt64() {
			e.refuse("a notation's meaning asks for an expression of its text at a place that is not known while compiling")
		}
		return n.Int64()
	}
	a, z := at(t.A), at(t.E)
	if a < 0 || a > z || z > int64(len(t.Text)) {
		e.refuse("a notation's meaning asks for the expression at %d..%d - 1 of its text, which has %d bytes", a, z, len(t.Text))
	}
	f, over, err := core.WrittenExpr(t.Text[a:z], t.Names)
	if err != nil {
		why := err.Error()
		if l, rest, ok := strings.Cut(why, ": "); ok && strings.HasPrefix(l, "line ") {
			why = rest
		}
		e.refuse("the notation's text is refused%s: %s", placeIn(t.Text, a, t.First, t.Indent), why)
	}
	// A DEFINITION THAT IS ASKED FOR IN ITS OWN TEXT is recursion (ADR 0014), which no reading of the definitions sees, a text's words being no calls
	if e.writing++; e.writing > 400 {
		e.refuse("the expression `%s` of a notation's text is asked for inside itself: recursion is not in the language (ADR 0014)", strings.TrimSpace(t.Text[a:z]))
	}
	defer func() { e.writing-- }()
	xs := make([]Val, len(over))
	for i, k := range over {
		if _, global := t.Xs[k].(Glob); global {
			e.textAt = placeIn(t.Text, a+int64(max(0, strings.Index(t.Text[a:z], core.ShowName(t.Names[k])))), t.First, t.Indent)
		}
		xs[i] = e.eval(t.Xs[k], en)
		e.textAt = ""
	}
	if len(xs) == 0 {
		return e.eval(e.rd.exp(f.Body()), nil)
	}
	return e.apply(e.eval(e.rd.exp(f), nil), slices.Clip(xs))
}
