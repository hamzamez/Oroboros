package core

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// WHAT A NOTATION'S TEXT WRITES OF THE PROGRAM (ADR 0304). A notation may take, after its text, what gives the program's expressions, `pub notation formula(w ∈ String, of) { … }`, and `formula { l * w }` is
//
//	formula("l * w", fn(a, e) { ⟨the expression written at a..e - 1, in the block's scope⟩ })
//
// a call of a function given a function. Which parts are expressions is known when the text has been read, by the notation while compiling; the scope is known where the block stands, before. So the block
// holds every name its text writes beside what that name is there, those that are nothing there left out by the resolution, and the evaluator reads a part when it is asked for it and closes it over them. The
// names are the text's own and the substitution a λ's application, so none is captured.

// AsksMark is after the name of a notation that takes them, among those a file may write.
const AsksMark = "#of"

// asksOf is whether a notation's header takes them: a last parameter with no set, after the text, whose set is said.
func asksOf(l *Lam) bool {
	n := len(l.Params)
	if l.Claim == nil || n < 2 || len(l.Claim.Params) != n || l.Claim.Params[n-1].Set != nil {
		return false
	}
	v, ok := l.Claim.Params[n-2].Set.(*Var)
	return ok && (v.Name == "string" || v.Name == "String")
}

// WrittenName is the form in that λ: (#written first indent text a e "l" l "w" w …).
const WrittenName = "#written"

// writtenNames is where its names begin, among its arguments.
const writtenNames = 5

var aName = regexp.MustCompile(`[\p{L}_][\p{L}\p{N}_]*(?:\.[\p{L}_][\p{L}\p{N}_]*)*`)

var aTag = regexp.MustCompile(`(?:[\p{L}_][\p{L}\p{N}_]*\.)*'[\p{L}_][\p{L}\p{N}_]*`)

// PlantWrittenTagUnread takes no tag of a text, and one written there is no name, as before (TestATextHoldsTheProgramsExpressions).
var PlantWrittenTagUnread bool

// writtenOf is the λ of a text's parts, over every name the text writes: `r.v` with `r`, since either may be all that its notation asks for.
func writtenOf(text string, first, indent int) Expr {
	args := []Expr{&Lit{T: Int(int64(first))}, &Lit{T: Int(int64(indent))}, &Lit{T: Str(text)}, &Var{Name: "#a"}, &Var{Name: "#e"}}
	seen := map[string]bool{}
	for _, n := range aName.FindAllString(text, -1) {
		var ls []string
		for _, l := range strings.Split(n, ".") {
			ls = append(ls, Unspell(l))
			q := strings.Join(ls, ".")
			if seen[q] || LanguageSignature[q] || formWords[l] {
				continue
			}
			seen[q] = true
			args = append(args, &Lit{T: Str(q)}, &Var{Name: q})
		}
	}
	// a tag, `'some` or `m.'some`, whose name is no name's (tagsym.go)
	for _, n := range aTag.FindAllString(text, -1) {
		at := strings.LastIndexByte(n, '\'')
		q := Unspell(n[at+1:])
		if at > 0 {
			q = n[:at] + q
		}
		if t := TagSym(q); !seen[t] && !PlantWrittenTagUnread {
			seen[t] = true
			args = append(args, &Lit{T: Str(t)}, &Var{Name: q, Tag: true})
		}
	}
	return &Lam{Params: []string{"#a", "#e"}, Body: &Apply{Fn: &Var{Name: WrittenName}, Args: args}}
}

// WrittenParts are a WrittenName form's.
type WrittenParts struct {
	First, Indent int
	Text          string
	A, E          *Term
	Names         []string
	Values        []*Term
}

// IsWritten is whether t is such a form.
func IsWritten(t *Term) bool {
	return t.Kind == KApp && len(t.Kids) > writtenNames && t.Kids[0].Kind == KName && t.Kids[0].Name == WrittenName
}

// WrittenOf is t's parts.
func WrittenOf(t *Term) (WrittenParts, bool) {
	if !IsWritten(t) {
		return WrittenParts{}, false
	}
	a := t.Kids[1:]
	w := WrittenParts{First: int(a[0].Int), Indent: int(a[1].Int), Text: a[2].Str, A: a[3], E: a[4]}
	for i := writtenNames; i+1 < len(a); i += 2 {
		w.Names, w.Values = append(w.Names, a[i].Str), append(w.Values, a[i+1])
	}
	return w, true
}

// PlantWrittenAllAsked asks every word of a text to be a name of the program, whoever asks for it, and PlantWrittenUnresolved leaves each as it is written, a name of the program's main module or none
// (TestATextHoldsTheProgramsExpressions).
var PlantWrittenAllAsked, PlantWrittenUnresolved bool

// resolveWritten is the form with each of its names resolved, those that name nothing here left out: a text is not J, and most of its words are its own.
func (m *Module) resolveWritten(t *Term, bound map[string]bool, mods []*Module) (*Term, error) {
	kids := append([]*Term(nil), t.Kids[:1+writtenNames]...)
	for i := 1 + writtenNames; i+1 < len(t.Kids); i += 2 {
		r, err := m.resolve(t.Kids[i+1], bound, mods)
		if PlantWrittenUnresolved {
			r, err = t.Kids[i+1], nil
		}
		if err != nil {
			continue
		}
		kids = append(kids, t.Kids[i], r)
	}
	return &Term{Kind: KApp, Kids: kids, Line: t.Line}, nil
}

// WrittenExpr is an expression of J, a part of a notation's text, as a λ over those of names that it says.
func WrittenExpr(src string, names []string) (f *Term, over []int, err error) {
	toks, err := lexWith(src, nil)
	if err != nil {
		return nil, nil, err
	}
	p := &parser{toks: toks, sets: map[string]string{"Option": "option", AddressSet: AddressType, EndingSet: EndingType}, folded: map[Expr]*big.Int{}, indexed: map[Expr]bool{}}
	x, err := p.expr()
	if err == nil && p.peek().kind != tEOF {
		err = p.errorf("%s after an expression", p.peek())
	}
	if err != nil {
		return nil, nil, err
	}
	t := newDesugarer().term(x)
	in := map[string]bool{}
	var said []string // in the order they are written, for one text has one refusal
	var walk func(t *Term)
	walk = func(t *Term) {
		if t.Kind == KName && !in[t.Name] {
			in[t.Name], said = true, append(said, t.Name)
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(t)
	var ps []string
	for i, n := range names {
		if in[n] {
			ps, over = append(ps, n), append(over, i)
			delete(in, n)
		}
	}
	for _, n := range said {
		if in[n] && formWords[n] && n != "again" { // the forms that a program's load expands, which has gone by
			return nil, nil, fmt.Errorf("a `%s` cannot stand in a notation's text: name what it answers before the block, and write the name", n)
		}
	}
	for _, n := range said {
		if in[n] && !LanguageSignature[n] && !strings.HasPrefix(n, "#") && n != "again" { // the reader keeps `again` in a loop's tail
			return nil, nil, fmt.Errorf("%s is no name in scope here", ShowName(n))
		}
	}
	return Fn(ps, t), over, nil
}
