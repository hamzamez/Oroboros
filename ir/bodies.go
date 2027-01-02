package ir

import (
	"errors"
	"maps"
	"math"
	"math/big"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"

	"github.com/hamzamez/oroboros/emit"
)

// What a definition staged once is given and answers (eval/bodies.go): its types before it is finished, and the sets its calls' facts give.

// Kinds are the types of what is staged so far, over params, and of what it yields; "any" where nothing says. asked says whether what a value is used as may say it, as it does of a function by itself.
func (b *Builder) Kinds(params []V, body *Region, asked bool) (types, results []string) {
	f := &Func{unasked: !asked, Params: params, Body: body, Types: make([]string, b.l.nv), Process: b.Process, rows: b.rows, makes: b.sorts}
	typeFunc(b.tg, f, b.decl, nil)
	if asked { // compared with what is known, it is of its kind
		is := namesOf(f)
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if s.Op == OIndex || s.Op == OLen || s.Op == ORestrict { // what is read as a table is one, of what it does not say
					if w := is.root(s.Args[0]); f.Types[w] == "" || f.Types[w] == "any" {
						f.Types[w] = "array any"
					}
				}
				if (s.Op == OEq || s.Op == ONe) && len(s.Args) == 2 {
					for k, v := range s.Args {
						if w, t := is.root(v), KindOf(f.Types[s.Args[1-k]]); !Typed_(f.Types[w]) && Typed_(t) {
							f.Types[w] = t
						}
					}
				}
			}
		})
	}
	return f.Types, f.Results
}

// Clone is b, whose declarations from here are its own.
func (b *Builder) Clone() *Builder {
	c, l := *b, *b.l
	c.decl = map[V]string{}
	for v, t := range b.decl {
		c.decl[v] = t
	}
	l.decl = c.decl
	c.rows, c.forClaim, c.sorts, c.copies = maps.Clone(b.rows), maps.Clone(b.forClaim), slices.Clone(b.sorts), nil
	c.lent = maps.Clone(b.lent)
	c.l = &l
	return &c
}

// Typed_ says a type says what its values are: no part of it is what nothing typed.
func Typed_(ty string) bool {
	return ty != "" && !slices.Contains(strings.FieldsFunc(ty, func(r rune) bool { return strings.ContainsRune(" (),;", r) }), "any")
}

// KindOf is a type with its integers' ends left out.
func KindOf(ty string) string {
	switch {
	case strings.HasPrefix(ty, "int "):
		return "int"
	case strings.HasPrefix(ty, "array "):
		return "array " + KindOf(ty[len("array "):])
	case strings.HasPrefix(ty, "buffer ") && !strings.HasPrefix(ty, "buffer map "): // a table still written, to who reads it
		return "array " + KindOf(ty[len("buffer "):])
	}
	return ty
}

// setOfFact is the set a value of type ty is known to be in: ty with the ends its fact gives.
func setOfFact(tg *emit.Target, ty string, x fact) string {
	ends := func(v iv) string {
		if v.bot || v.nlo && v.phi {
			return ""
		}
		lo, hi := "-inf", "+inf"
		if !v.nlo {
			lo = v.lo.big().String()
		}
		if !v.phi {
			hi = v.hi.big().String()
		}
		return "int " + lo + " " + hi
	}
	switch {
	case ty == "int" || strings.HasPrefix(ty, "int "):
		if t := ends(x.v); t != "" {
			return t
		}
	case ty == "array int" || strings.HasPrefix(ty, "array int "):
		if x.hasEl {
			if t := ends(x.el); t != "" {
				return "array " + t
			}
		}
	}
	return ty
}

// AnswerSets are the sets of what f yields, by its own analysis; of what it never yields, none is known.
func AnswerSets(tg *emit.Target, f *Func) []string {
	out := answerSets(tg, f, analyse(tg, f))
	for j := range out {
		if out[j] == Unmade(KindOf(f.Results[j])) {
			out[j] = f.Results[j]
		}
	}
	return out
}

func answerSets(tg *emit.Target, f *Func, fs []fact) []string {
	out := append([]string(nil), f.Results...)
	for j := range out {
		k := KindOf(out[j])
		if k != "int" && k != "array int" {
			continue
		}
		var x fact
		first := true
		for _, y := range exitsOf(f.Body, TYield) {
			if j >= len(y) || fs[y[j]].v.bot && k == "int" || fs[y[j]].hasEl && fs[y[j]].el.bot && k != "int" {
				continue
			}
			if first {
				x, first = fs[y[j]], false
			} else {
				x.v = joinIV(x.v, fs[y[j]].v)
				x.hasEl = x.hasEl && fs[y[j]].hasEl
				x.el = joinIV(x.el, fs[y[j]].el)
			}
		}
		if out[j] = Unmade(k); !first {
			out[j] = setOfFact(tg, k, x)
		}
	}
	return out
}

const unmade = "int 1 0"

// Unmade is the set of kind of what no call has made yet: no integer.
func Unmade(kind string) string {
	if kind == "int" || kind == "array int" {
		return kind + " 1 0"
	}
	return kind
}

// SetsIn is the sets of what f answers, and says of each call of a function of the program in f the sets of what it is given, by one analysis of f; a call no value reaches is not said.
func SetsIn(tg *emit.Target, f *Func, to func(name string, sets, lens []string)) (answers, lens []string) {
	fs := analyse(tg, f)
	lensOf := func(vs []V) []string {
		out := make([]string, len(vs))
		for j, v := range vs {
			if out[j] = ""; strings.HasPrefix(KindOf(f.Types[v]), "array ") {
				if out[j] = "int 0 +inf"; fs[v].hasLn {
					if out[j] = setOfFact(tg, "int", fact{v: fs[v].ln}); fs[v].ln.bot && !PlantNoLengthIsAny {
						out[j] = Unmade("int") // of no table that is there yet
					}
				}
			}
		}
		return out
	}
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != OCall || !tg.Prims.At(s.Name).Program {
				continue
			}
			sets := make([]string, len(s.Args))
			dead := false
			for j, a := range s.Args {
				ty := f.Types[a]
				if t, open := strings.CutPrefix(ty, "buffer "); open && !strings.HasPrefix(t, "map ") { // read as it is now, a table as another
					ty = "array " + t
				}
				if ty == "u64" || ty == "big" { // held in the unsigned word or in limbs, and a number as another
					ty = "int"
				}
				k := KindOf(ty)
				if k == "int" && fs[a].v.bot || k == "array int" && fs[a].hasEl && fs[a].el.bot {
					dead = dead || k == "int"
					sets[j] = Unmade(k)
					continue
				}
				sets[j] = setOfFact(tg, ty, fs[a])
			}
			if !dead {
				to(s.Name, sets, lensOf(s.Args))
			}
		}
	})
	lens = make([]string, len(f.Results))
	for _, y := range exitsOf(f.Body, TYield) {
		for j, l := range lensOf(y) {
			if j >= len(lens) || l == "" {
				continue
			}
			if lens[j] == "" {
				lens[j] = Unmade("int")
			}
			lens[j], _ = JoinSets(tg, lens[j], l, 0)
		}
	}
	return answerSets(tg, f, fs), lens
}

// PlantNoLengthIsAny says of the length of a table no run has made yet that it is any (TestALengthNotReachedIsNone).
var PlantNoLengthIsAny bool

// JoinSets is the least set that holds two of one kind, and whether it is larger than was. Where it has grown so often as n says, its end that moves goes to the word's, and then has none.
func JoinSets(tg *emit.Target, was, now string, n int) (string, bool) {
	k := KindOf(was)
	if k != "int" && k != "array int" || was == k || now == Unmade(k) || was == now {
		return was, false
	}
	if KindOf(now) != k { // of something nobody types: the slot of a constructor not made
		return k, true
	}
	if was == Unmade(k) {
		return now, true
	}
	a, b := strings.Fields(strings.TrimPrefix(was, "array ")), strings.Fields(strings.TrimPrefix(now, "array "))
	if len(b) != 3 {
		return k, true
	}
	grew := false
	for i, sign := range []int{1: -1, 2: 1} {
		x, okx := new(big.Int).SetString(a[i], 10)
		y, oky := new(big.Int).SetString(b[i], 10)
		if sign == 0 || !okx || oky && y.Cmp(x)*sign <= 0 {
			continue
		}
		grew = true
		if n > 3 && oky {
			if e := big.NewInt([]int64{1: tg.Word.Lo, 2: tg.Word.Hi}[i]); n < 8 && y.Cmp(e)*sign <= 0 {
				y = e
			} else {
				oky = false
			}
		}
		if a[i] = []string{1: "-inf", 2: "+inf"}[i]; oky {
			a[i] = y.String()
		}
	}
	if a[1] == "-inf" && a[2] == "+inf" {
		return k, grew
	}
	return strings.TrimSuffix(k, "int") + strings.Join(a, " "), grew
}

// KeepBody makes f, completed, a function of the program its callers call; answers says that as it was written it does nothing but answer: a text joined to another stops where it would be too long for any, and a
// table is asked of the heap, and neither is what the function does.
func KeepBody(tg *emit.Target, f *Func, answers bool) {
	calleeMu.Lock()
	regOf(tg).callees[calleeKey{f.Name, false}] = f
	calleeMu.Unlock()
	f.pure = answers && endlessAt(tg, f) == "" || funcPure(tg, f) // two calls of it at one argument are one value, which a claim says again by a call
	registerProgramFunc(tg, f)
}

// SizeOf is how many statements r has, but those that only say something, and whether one is a loop.
func SizeOf(r *Region) (n int, loops bool) {
	(&Func{Body: r}).Walk(func(r *Region) {
		for i := range r.Stmts {
			switch s := &r.Stmts[i]; s.Op {
			case ORequire, OAssume, OConst:
			case OLoop: // and a table's rule is none: it is what every analysis reads of the table, and a call hides it
				n, loops = n+1, true
			default:
				n++
			}
		}
	})
	return
}

// Within is a set of integers, or a table of them, met with what a header says of it.
func Within(ty, said string) string {
	a, b := strings.Fields(strings.TrimPrefix(ty, "array ")), strings.Fields(strings.TrimPrefix(said, "array "))
	if len(b) != 3 || b[0] != "int" || len(a) == 0 || a[0] != "int" || strings.HasPrefix(ty, "array ") != strings.HasPrefix(said, "array ") {
		return ty
	}
	if len(a) != 3 {
		return said
	}
	for i, sign := range []int{1: -1, 2: 1} {
		x, okx := new(big.Int).SetString(a[i], 10)
		y, oky := new(big.Int).SetString(b[i], 10)
		if sign != 0 && oky && (!okx || x.Cmp(y)*sign > 0) {
			a[i] = b[i]
		}
	}
	if strings.HasPrefix(ty, "array ") {
		return "array " + strings.Join(a, " ")
	}
	return strings.Join(a, " ")
}

// PlantLentLengthUntold tells a body the length of a table it is given and not of one it is lent, as before (TestALentTableStaysInItsHeadersSet).
var PlantLentLengthUntold bool

// KnowLens says in f how long its table parameters are, and what the calls of the program's functions answer: true of each run, since the sets are of every call.
func KnowLens(tg *emit.Target, f *Func, params []string, of func(name string) []string) {
	say := func(v V, set string) (out []Stmt) {
		w := strings.Fields(set)
		lent := strings.HasPrefix(f.Types[v], "buffer ") && !strings.HasPrefix(f.Types[v], "buffer map ") && !PlantLentLengthUntold // as long as it was, whatever is stored in it
		if len(w) != 3 || !strings.HasPrefix(f.Types[v], "array ") && !lent {
			return nil
		}
		lo, okl := new(big.Int).SetString(w[1], 10)
		hi, okh := new(big.Int).SetString(w[2], 10)
		if okl = okl && lo.Sign() > 0 && lo.IsInt64(); okh && (!hi.IsInt64() || hi.Int64() >= tg.Word.Hi) {
			okh = false
		}
		if !okl && !okh {
			return nil
		}
		n := f.fresh("int")
		out = append(out, Stmt{Op: OLen, Args: []V{v}, Res: []V{n}})
		end := func(op Op, at *big.Int) {
			k, b := f.fresh("int"), f.fresh("bool")
			out = append(out, Stmt{Op: OConst, Lit: core.Int(at.Int64()), Res: []V{k}}, Stmt{Op: op, Args: []V{n, k}, Res: []V{b}}, Stmt{Op: OAssume, Args: []V{b}})
		}
		if okl {
			end(OGe, lo)
		}
		if okh {
			end(OLe, hi)
		}
		return out
	}
	f.Walk(func(r *Region) {
		var out []Stmt
		if r == f.Body {
			for j, l := range params {
				out = append(out, say(f.Params[j], l)...)
			}
		}
		said := len(out)
		for _, s := range r.Stmts {
			out = append(out, s)
			if s.Op == OCall {
				for j, l := range of(s.Name) {
					if j < len(s.Res) {
						more := say(s.Res[j], l)
						out, said = append(out, more...), said+len(more)
					}
				}
			}
		}
		if said > 0 {
			r.Stmts = out
			f.facts = nil
		}
	})
}

// SetIn is whether every value of the set a is of b, of two of one kind; what nothing types is of any.
func SetIn(a, b string) bool {
	k := KindOf(b)
	if a == b || b == k || a == Unmade(k) || KindOf(a) != k && a != "" {
		return b == k || KindOf(a) == k || !Typed_(a)
	}
	x, y := strings.Fields(strings.TrimPrefix(a, "array ")), strings.Fields(strings.TrimPrefix(b, "array "))
	if len(x) != 3 || len(y) != 3 {
		return false
	}
	for i, sign := range []int{1: -1, 2: 1} {
		p, okp := new(big.Int).SetString(x[i], 10)
		q, okq := new(big.Int).SetString(y[i], 10)
		if sign != 0 && okq && (!okp || p.Cmp(q)*sign > 0) {
			return false
		}
	}
	return true
}

// NotFollows is that a claim of a function does not follow, with the functions of the program whose answers it reads: what is known inside one may be what it needs. "" is the function itself, by what it is given.
type NotFollows struct {
	Err   error
	Calls []string
	Near  []string        // of Calls those whose answer it reads with no other between
	Open  map[*Claim]bool // the claims that do not, as the text has them; every other of the function's was found to
	// Unrooted is that one of them is a claim of a pass's own, and no claim of the text is known not to be it
	Unrooted bool
}

// OfText has each claim of r, a copy of a body's text, say which of the text's it is.
//
// A CLAIM IS THE CLAIM OF THE TEXT IT WAS WRITTEN IN, whatever a pass writes in its place. The choice of a representation writes a claim about a number with places again, of its numerators, and one that did
// not follow was then looked for by where the first lay: it was not found among those that do not, so it was taken with the others for proven, and a `where` nobody showed was believed: `places ∈ 0..2` of a
// count no one bounds (closedwin-2026-12-27, docs/wrong-answers.md).
func OfText(r *Region) {
	(&Func{Body: r}).Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil {
				c := *s.Claim
				c.Root = s.Claim
				s.Claim = &c
			}
		}
	})
}

// PlantOpenByItsPlace looks for the claims that did not follow by where they lie, as before (TestAClaimWrittenAgainIsOwed).
var PlantOpenByItsPlace bool

// Proven is r with its claims, but those that n says do not follow, facts: each was found to follow, of every value that the function is given (closed calls, eval/bodies.go).
func Proven(r *Region, n *NotFollows) {
	var open map[*Claim]bool
	if n != nil && n.Unrooted {
		return
	}
	if n != nil && !PlantOpenTaken {
		open = n.Open
	}
	(&Func{Body: r}).Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == ORequire && s.Claim != nil && !s.Claim.Assumed && !s.Claim.Asked && s.Claim.Memory == 0 && !open[s.Claim] {
				c := *s.Claim
				c.Assumed, c.Theorem = true, true
				s.Claim = &c
			}
		}
	})
}

// OnRung says that f holds an integer past every word: what it is given may be all words, its product of three held so on the way to a quotient.
func OnRung(f *Func) bool { return f.onRung }

// PlantOpenTaken takes the claims that did not follow with the others (TestAClosedBodyOwesItsAnswer).
var PlantOpenTaken bool

// Of is err with the functions whose answers what l did not prove is made of: an operation past the word, a table too long.
func (l *Legality) Of(err error) error {
	if n := (*NotFollows)(nil); err == nil || len(l.behind) == 0 || errors.As(err, &n) {
		return err
	}
	return &NotFollows{Err: err, Calls: l.behind, Near: l.near}
}

// PlantOverflowOfAllCalls has an operation that is not proven be of every function that its own calls (TestWhatOverflowsNamesItsCalls).
var PlantOverflowOfAllCalls bool

func (n *NotFollows) Error() string { return n.Err.Error() }
func (n *NotFollows) Unwrap() error { return n.Err }

// behind is what the claims' values are made of: each call of the program's functions, and "" for a parameter.
//
// And near is those of them that are reached with no other call between, by what each element is made of: `mx - menu[5]` reads what the last function to be lent the menu left there, and nothing that was stored at menu[7].
func behind(tg *emit.Target, f *Func, open []*Stmt) (all, near []string) {
	made, pis, exits := map[V]*Stmt{}, map[V]Pi{}, map[V][]V{}
	join := func(to []V, sub *Region, k Term) {
		for _, y := range exitsOf(sub, k) {
			for j, v := range y {
				if j < len(to) {
					exits[to[j]] = append(exits[to[j]], v)
				}
			}
		}
	}
	f.Walk(func(r *Region) {
		for _, p := range r.Pis {
			pis[p.V] = p
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			for _, v := range s.Res {
				made[v] = s
			}
			switch s.Op {
			case OIf:
				join(s.Res, s.Sub[0], TYield)
				join(s.Res, s.Sub[1], TYield)
			case OLoop:
				join(s.Res, s.Sub[0], TBreak)
				join(s.Sub[0].Params, s.Sub[0], TContinue)
				for j, v := range s.Sub[0].Params {
					if j < len(s.Args) {
						exits[v] = append(exits[v], s.Args[j])
					}
				}
			case OTabulate:
				join(s.Res, s.Sub[0], TYield)
			}
		}
	})
	param := map[V]bool{}
	for _, v := range f.Params {
		param[v] = true
	}
	seen, out := map[V]bool{}, map[string]bool{}
	var see func(v V)
	see = func(v V) {
		if v < 0 || seen[v] {
			return
		}
		seen[v] = true
		if param[v] {
			out[""] = true
		}
		if p, ok := pis[v]; ok {
			see(p.Of)
			see(p.Other)
		}
		for _, x := range exits[v] {
			see(x)
		}
		if s := made[v]; s != nil {
			if s.Op == OCall && tg.Prims.At(s.Name).Program {
				out[s.Name] = true
			}
			if s.Op != OLoop {
				for _, x := range s.Args {
					see(x)
				}
			}
		}
	}
	for _, s := range open {
		for _, v := range s.Args {
			see(v)
		}
	}
	constant := func(v V) int64 { // an index, where it is a number, and else anyPlace
		for {
			if p, ok := pis[v]; ok {
				v = p.Of
				continue
			}
			if s := made[v]; s != nil && s.Op == OConst && s.Lit.Kind == core.KInt {
				return s.Lit.Int
			}
			return anyPlace
		}
	}
	type part struct {
		v  V
		at int64
	}
	found, been := map[string]bool{}, map[part]bool{}
	var reach func(v V, at int64) // what v, or its element there, is made of
	reach = func(v V, at int64) {
		if v < 0 || been[part{v, at}] {
			return
		}
		been[part{v, at}] = true
		if p, ok := pis[v]; ok {
			reach(p.Of, at)
			reach(p.Other, anyPlace)
		}
		for _, x := range exits[v] {
			reach(x, at)
		}
		s := made[v]
		if s == nil || s.Op == OLoop {
			return
		}
		switch {
		case s.Op == OCall && tg.Prims.At(s.Name).Program:
			found[s.Name] = true
			p := tg.Prims.At(s.Name)
			if j := slices.Index(s.Res, v); j >= 0 && j < p.Lends() && p.LendArg+j < len(s.Args) { // it was lent, and another may have stored there before
				reach(s.Args[p.LendArg+j], at)
			}
		case s.Op == OIndex && len(s.Args) == 2:
			reach(s.Args[0], constant(s.Args[1]))
			reach(s.Args[1], anyPlace)
		case s.Op == OSet && len(s.Args) == 3:
			reach(s.Args[0], at)
			if k := constant(s.Args[1]); at == anyPlace || k == anyPlace || k == at {
				reach(s.Args[1], anyPlace)
				reach(s.Args[2], anyPlace)
			}
		case s.Op == OFreeze && len(s.Args) == 1:
			reach(s.Args[0], at)
		default:
			for _, x := range s.Args {
				reach(x, anyPlace)
			}
		}
	}
	for _, s := range open {
		for _, v := range s.Args {
			reach(v, anyPlace)
		}
	}
	return slices.Sorted(maps.Keys(out)), slices.Sorted(maps.Keys(found))
}

// anyPlace is the index that is no number.
const anyPlace = math.MinInt64

// CopiesOf are the copies b was told of, and those of the bodies put in what it made.
func (b *Builder) CopiesOf() []Copy {
	if b.copies == nil {
		return nil
	}
	return b.copies.All
}

// PutBody puts the statements of a body, made by from over params, in the place of each call of name in r, and says how many there were. What the body makes is numbered past what b has made, its parameters are what the call
// gives them, and what the call answered is what the body yields (β, on the IR). The body is as staged: no pass has read it.
func (b *Builder) PutBody(r *Region, name string, from *Builder, params []V, body *Region) int {
	n, as := 0, names{}
	var known *folder
	r0 := r
	var put func(r *Region)
	put = func(r *Region) {
		if r == nil {
			return
		}
		var out []Stmt
		for i := range r.Stmts {
			s := r.Stmts[i]
			for _, sub := range s.Sub {
				put(sub)
			}
			if s.Op != OCall || s.Name != name {
				if out != nil {
					out = append(out, s)
				}
				continue
			}
			if out == nil {
				out = append(make([]Stmt, 0, len(r.Stmts)+len(body.Stmts)), r.Stmts[:i]...)
			}
			n++
			at := b.l.nv
			b.l.nv += from.l.nv
			num := func(v V) V {
				if v < 0 {
					return v
				}
				if k := slices.Index(params, v); k >= 0 {
					return s.Args[k]
				}
				return v + V(at)
			}
			for v, ty := range from.decl {
				if !slices.Contains(params, v) {
					b.decl[num(v)] = ty
				}
			}
			for v, sets := range from.rows {
				b.Rows(num(v), sets)
			}
			for v := range from.forClaim {
				b.ReadForClaim(num(v))
			}
			for _, c := range from.sorts {
				c.v = num(c.v)
				b.sorts = append(b.sorts, c)
			}
			past := 0
			if from.copies != nil { // the copies of definitions in it are its caller's now, after the caller's own
				if b.copies == nil {
					b.copies = &Copies{ProveAt: from.copies.ProveAt}
				}
				past = len(b.copies.All)
				for _, k := range from.copies.renumbered(func(v V) (V, bool) { return num(v), true }).All {
					if k.In > 0 {
						k.In += past
					}
					b.copies.All = append(b.copies.All, k)
				}
			}
			c := cloneRegion(body)
			if !PlantFoundClaimsStay { // of the body as a function, whose caller has its statements now
				c.Stmts = slices.DeleteFunc(c.Stmts, func(s Stmt) bool { return s.Op == ORequire && s.Claim != nil && s.Claim.Found })
			}
			(&Func{Body: c}).Walk(func(r *Region) {
				all := func(vs []V) {
					for i := range vs {
						vs[i] = num(vs[i])
					}
				}
				all(r.Params)
				all(r.Args)
				for i, p := range r.Pis {
					r.Pis[i].V, r.Pis[i].Of, r.Pis[i].Other = num(p.V), num(p.Of), num(p.Other)
				}
				if r.T == TBranch {
					r.Cond = num(r.Cond)
				}
				for i := range r.Stmts {
					t := &r.Stmts[i]
					all(t.Args)
					all(t.Res)
					all(t.Store)
					if t.Claim != nil {
						q := *t.Claim
						if q.Copy > 0 {
							q.Copy += past
						}
						t.Claim = &q
					}
				}
			})
			if !PlantPutUnfolded {
				if known == nil {
					known = constantsIn(r0)
					known.as = as
				}
				known.region(c)
			}
			for j, v := range s.Res {
				as[v] = c.Args[j]
			}
			out = append(out, c.Stmts...)
		}
		if out != nil {
			r.Stmts = out
		}
		put(r.Then)
		put(r.Else)
	}
	put(r)
	(&Func{Body: r}).rename(as)
	for i := range b.sorts {
		b.sorts[i].v = as.root(b.sorts[i].v)
	}
	return n
}

// PlantFoundClaimsStay leaves in a caller what a body put there was told of its own parameters, and the caller is refused for it, with all it calls (TestABodyTellsWhatItsTextSays).
var PlantFoundClaimsStay bool

// MayCrash says that r may crash.
func MayCrash(r *Region) bool {
	of := false
	(&Func{Body: r}).Walk(func(r *Region) {
		for i := range r.Stmts {
			of = of || r.Stmts[i].Op == OCall && r.Stmts[i].Name == "abandon"
		}
	})
	return of
}

// HostSet reports a set of the host's own, whose values only the host makes.
func HostSet(tg *emit.Target, ty string) bool { return hostSet(tg, ty) }

// CloneRegion is a deep copy of r.
func CloneRegion(r *Region) *Region { return cloneRegion(r) }

// Copy is a copy of f that shares nothing with it: Clone's, and the maps a pass writes in place (exactDemand, marks, same, …), so a
// pass run on the copy leaves f as it was.
func (f *Func) Copy() *Func {
	g := f.Clone()
	g.facts = append([]fact(nil), f.facts...)
	g.exactDemand = copyMap(f.exactDemand)
	g.keyStride, g.rows = copyMap(f.keyStride), copyMap(f.rows)
	g.exactResults = copyMap(f.exactResults)
	g.same = copyMap(f.same)
	g.predictedE = copyMap(f.predictedE)
	g.origin = append([]V(nil), f.origin...)
	g.ResultTok = append([]V(nil), f.ResultTok...)
	if f.marks != nil {
		g.marks = map[*core.Term][]V{}
		for k, v := range f.marks {
			g.marks[k] = append([]V(nil), v...)
		}
	}
	if f.elemMarks != nil {
		g.elemMarks = map[*core.Term][]V{}
		for k, v := range f.elemMarks {
			g.elemMarks[k] = append([]V(nil), v...)
		}
	}
	return g
}

// ForgetDefinition removes a body compiled apart, of a compile begun again.
func ForgetDefinition(tg *emit.Target, name string) {
	calleeMu.Lock()
	delete(regOf(tg).callees, calleeKey{name, false})
	calleeMu.Unlock()
	tg.DeletePrim(name)
	reg := regOf(tg)
	var keep []*Func
	for _, g := range reg.blocked {
		if g.Name != name {
			keep = append(keep, g)
		}
	}
	reg.blocked = keep
}
