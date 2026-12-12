package core

// MEMBERSHIP IS A TEST, AND A TEST IS A CHARACTERISTIC FUNCTION (ADR 0061). A set
// has no representation (ADR 0049), but `e ∈ S` is no set: it is χ_S(e), a
// Boolean, and χ of a set of integers is a term over comparisons,
//
//	χ_{a..b}(v) = a ≤ v ∧ v ≤ b      χ_{S ∪ T} = χ_S ∨ χ_T
//	χ_{S ∩ T} = χ_S ∧ χ_T            χ_{S ∖ T} = χ_S ∧ ¬χ_T       χ_ℤ = ⊤
//
// the same χ a pattern `x ∈ S` is tested by (pattern.go). The value is bound once,
// (fn (#m) χ_S(#m)) e, so e is evaluated once whatever χ reads it, and β then
// substitutes a pure e or keeps an impure one bound (ADR 0071). In a claim's
// formula the same term is an atom the logic decides: `where x ∈ 0..9` is
// 0 ≤ x ∧ x ≤ 9. A set χ cannot test, a variant's tags or a product, is left as
// written, and refused as what it is (setInTerm).

// ElemsOf is the table a set elems(t) is of.
func ElemsOf(s *Term) (string, bool) {
	if s != nil && s.Kind == KApp && len(s.Kids) == 2 && s.Kids[0].Kind == KName && (s.Kids[0].Name == "elems" || s.Kids[0].Name == ElemsName) && s.Kids[1].Kind == KName {
		return s.Kids[1].Name, true
	}
	return "", false
}

// SpeaksOfElems is whether a condition speaks of elems(t).
func SpeaksOfElems(c *Term, t string) bool {
	if c == nil {
		return false
	}
	if c.Kind == KApp && len(c.Kids) >= 2 && c.Kids[0].Kind == KName && (c.Kids[0].Name == "elems" || c.Kids[0].Name == ElemsName) &&
		c.Kids[1].Kind == KName && c.Kids[1].Name == t {
		return true
	}
	for _, k := range c.Kids {
		if SpeaksOfElems(k, t) {
			return true
		}
	}
	return false
}

// membership is D of e ∈ S, or of e ∉ S when not.
func membership(not bool, e, s *Term) *Term {
	if s.Kind == KApp && len(s.Kids) == 2 && s.Kids[0].Kind == KName && (s.Kids[0].Name == "elems" || s.Kids[0].Name == ElemsName) {
		t := App(s.Kids[0], s.Kids[1], e) // of a table's own elements: the logic's
		if not {
			t = App(Name("if"), t, Bool(false), Bool(true))
		}
		return t
	}
	// a name or a literal is read where χ reads it: no binding, so a claim's
	// formula keeps the atoms the logic decides, 0 ≤ x ∧ x ≤ 9
	if e.Kind == KName || e.Kind == KInt {
		t, err := chi(s, e)
		if err != nil {
			return App(Name(map[bool]string{false: "∈", true: "∉"}[not]), e, s)
		}
		if t == nil {
			t = Bool(true)
		}
		if not {
			t = App(Name("if"), t, Bool(false), Bool(true))
		}
		return t
	}
	seen := map[string]bool{}
	namesIn(e, seen)
	namesIn(s, seen)
	m := "#m"
	for k := 1; seen[m]; k++ {
		m = "#m-" + itoa(k)
	}
	t, err := chi(s, Name(m))
	if err != nil {
		op := "∈"
		if not {
			op = "∉"
		}
		return App(Name(op), e, s)
	}
	if t == nil {
		t = Bool(true)
	}
	if not {
		t = App(Name("if"), t, Bool(false), Bool(true))
	}
	return App(Fn([]string{m}, t), e)
}
