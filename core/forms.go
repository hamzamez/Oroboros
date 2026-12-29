package core

import "strconv"

// FormsOf is D of a module's declarations as the forms the compiler reads.
func FormsOf(decls []Decl) ([]Form, error) {
	decls, err := unpacked(carryClaims(decls))
	if err != nil {
		return nil, err
	}
	return newDesugarer().forms(decls)
}

// IntLiteral is the term a decimal integer is: an int64,
// or past it Horner's form over 10¹⁵ (bigLiteral).
func IntLiteral(text string) *Term {
	if v, err := strconv.ParseInt(text, 10, 64); err == nil {
		return Int(v)
	}
	return bigLiteral(text)
}

// Desugar is D of one tree: the core term it means, for a rendering's messages
// and checks.
func Desugar(a Tail) *Term { return newDesugarer().term(a) }

// DeclForms is D of a module's declarations, each a term and the form it is, its tree with it: what FormsOf gives a
// program's, and DeclTerms a target's before its definitions carried their trees (ADR 0220 step 4.5).
func DeclForms(decls []Decl) ([]*Term, []Form, error) {
	d := newDesugarer()
	decls, err := unpacked(carryClaims(decls)) // a target's definition may be given a record of functions too (ADR 0298)
	if err != nil {
		return nil, nil, err
	}
	nos := numbered(decls)
	terms, err := d.placed(decls)
	if err != nil {
		return nil, nil, err
	}
	forms := make([]Form, len(terms))
	for i, t := range terms {
		f, err := toForm(t)
		if err != nil {
			return nil, nil, err
		}
		f.Tree = d.treeOf[t]
		f.Claims = d.claimsOf(t, nos)
		if dc, ok := d.declOf[t].(*DefDecl); ok {
			f.OfSet = dc.OfSet
		}
		forms[i] = f
	}
	return terms, forms, nil
}

// DeclTerms is D of a module's declarations: the declaration terms, in the
// order D gives them (decl.go, placed), as a target file's D_T reads them.
func DeclTerms(decls []Decl) []*Term {
	ts, _ := newDesugarer().placed(carryClaims(decls))
	return ts
}
