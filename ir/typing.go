package ir

import (
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// TYPING (spec §2.2): every value is typed where it is defined, by the compiler,
// once. The residual is monomorphic and first-order, so this is Robinson
// unification with no generalisation: the most general unifier of a set of
// equations over the free algebra of type constructors
//
//	int, f64, bool, string, host atoms   (arity 0)
//	table                                 (arity 1: the element)
//	map                                   (arity 2: key, value)
//
// computed by union-find. Two refinements, each a quotient of that algebra:
//
//   - A HOST ALIAS OF A LANGUAGE TYPE is read as the language type. Go declares
//     `slice-float64`, which ρ_T realizes exactly as `(array f64)`; the equation
//     slice-float64 = table(f64) is ρ_T's kernel on that pair. The alias is
//     inverted over a finite candidate set, and only when the inverse is unique.
//   - `any` is the top of the language's type relation (types.md), not a
//     constructor: it satisfies every equation and fixes nothing.
//
// A buffer and a table are ONE sort, `table` (ADR 0020: a buffer is a table for
// every purpose but aliasing); which one a value is, is a separate property,
// computed by `buffers` below and rendered into its type.
//
// Ranges are not unified. A value's range is what its definition DECLARES (a
// signature, a primitive's result, an ascription); every other integer is
// `int`, the target's word, until the analyses write the final range (IR_P,
// spec §7). A clash between two constructors is not an error here: the program
// passed the type checker, whose relation is looser than equality, and the
// verifier judges each flow edge with that relation (W5).

type tnode struct {
	parent int
	con    string // "" a variable; "any"; "int" "f64" "bool" "string"; "table"; "map"; "@NAME" a host atom
	kids   []int
}

type unifier struct {
	tg      *emit.Target
	n       []tnode
	pending [][2]int
	aliases *aliases   // what a host atom inverts to (aliasOf)
	nsort   map[V]bool // the values whose least sort is N (numSorts)
	konst   map[V]bool // an integer written there
	dbl     map[V]bool // the values held as doubles (numSorts)
	chosen  map[V]bool // the integers a choice or a loop made, of constants too (chosenInts)
	decimal []int      // the numerals that are no double, whose sort is N where nothing says another
	process bool       // the function is a process, whose numbers are numerals of any length where it is begun with one, and are chosen after it is typed
}

// PlantBegunWithATable types a loop begun with a process's own big number as a table of limbs, as an entry point's is: its arithmetic is refused as a table's (TestAMessagesNumberIsHeldBySet).
var PlantBegunWithATable bool

func newUnifier(tg *emit.Target) *unifier {
	return &unifier{tg: tg, aliases: aliasesOf(tg)}
}

// aliases is ρ_T on the tables of one element, inverted: of each spelling of a target, the elements e whose `(array e)` it realizes, the language's sorts first and
// then the target's types by name. It is a function of the target, made once: searched at each question, every type of Go's library was spelled for every value of
// a function, a quarter of a large program's compile (bigcompile-2026-12-22).
type aliases struct {
	version int64
	elems   map[string][]string
}

type aliasesKey struct{}

func aliasesOf(tg *emit.Target) *aliases {
	if v, ok := tg.Cache().Load(aliasesKey{}); ok && v.(*aliases).version == tg.Version() {
		return v.(*aliases)
	}
	a := &aliases{version: tg.Version(), elems: map[string][]string{}}
	hosts := make([]string, 0, len(tg.Types))
	for k := range tg.Types {
		hosts = append(hosts, k)
	}
	sort.Strings(hosts)
	for _, e := range append([]string{"int", "f64", "bool", "string"}, hosts...) {
		h := tg.HostType("array " + e)
		a.elems[h] = append(a.elems[h], e)
	}
	tg.Cache().Store(aliasesKey{}, a)
	return a
}

func (u *unifier) mk(con string, kids ...int) int {
	u.n = append(u.n, tnode{parent: len(u.n), con: con, kids: kids})
	return len(u.n) - 1
}

func (u *unifier) fresh() int { return u.mk("") }

func (u *unifier) find(i int) int {
	for u.n[i].parent != i {
		u.n[i].parent = u.n[u.n[i].parent].parent
		i = u.n[i].parent
	}
	return i
}

// node builds the term a canonical type denotes.
func (u *unifier) node(ty string) int {
	switch {
	case ty == "" || ty == "any":
		return u.mk("any")
	case ty == "int":
		return u.mk("int")
	case ty == "f64" || ty == "bool" || ty == "string":
		return u.mk(ty)
	case ty == core.NumType || u.tg.ValueType(ty) == core.NumType:
		return u.mk(core.NumType) // N, a decimal grid's sort (ADR 0086)
	case core.IsF64Set(ty):
		return u.mk(core.F64Name) // F64 ∩ [lo, hi], held as F64 is (doubles.go)
	}
	if _, _, ok := core.IntRangeBig(ty); ok || ty == core.BigType {
		s := sortOf(u.tg, ty)
		if s == "array int" && u.process && !PlantBegunWithATable {
			s = core.BigType // ℤ's own: a loop begun with it counts, and no limb of it is read yet
		}
		switch s {
		case "int":
			return u.mk("int")
		case "array int":
			return u.mk("table", u.mk("int")) // big as limbs (sortOf)
		default:
			return u.mk("@" + s) // u64, or big held by the host
		}
	}
	if strings.HasPrefix(ty, "array ") || strings.HasPrefix(ty, "buffer ") {
		return u.mk("table", u.node(ty[strings.IndexByte(ty, ' ')+1:]))
	}
	if k, v, ok := core.MapTypes(ty); ok {
		return u.mk("map", u.node(k), u.node(v))
	}
	// A MAP'S PRODUCT VALUE (emit/mapprod.go): a node per component.
	if parts := core.ProdTypes(ty); len(parts) >= 2 {
		kids := make([]int, len(parts))
		for i, c := range parts {
			kids[i] = u.node(c)
		}
		return u.mk("prod", kids...)
	}
	if e := core.CellElem(ty); e != "" {
		return u.mk("cell", u.node(e))
	}
	if e, ok := u.aliasOf(ty); ok {
		return u.mk("table", u.node(e))
	}
	return u.mk("@" + ty)
}

// aliasOf inverts ρ_T on a host atom that realizes `(array E)`: the element E,
// when exactly one candidate realizes it.
func (u *unifier) aliasOf(atom string) (string, bool) {
	h := u.tg.HostType(atom)
	if h == "" || strings.HasPrefix(h, "/*") {
		return "", false
	}
	// A HANDLE KIND IS NO TABLE'S REALIZATION (ADR 0146): every table is `ptr`
	// on LLVM and a kind `HWND__*`, so the search below cannot succeed, and it
	// cost windowtext's compile 3× (handle-2026-11-20)
	if u.tg.HandleKind(atom) {
		return "", false
	}
	found := ""
	for _, e := range u.aliases.elems[h] {
		if e == atom {
			continue
		}
		if found != "" && u.tg.HostType(found) != u.tg.HostType(e) {
			return "", false // not unique: two readings
		}
		if found == "" {
			found = e
		}
	}
	return found, found != ""
}

// unify adds the equation a = b.
func (u *unifier) unify(a, b int) {
	a, b = u.find(a), u.find(b)
	if a == b {
		return
	}
	ca, cb := u.n[a].con, u.n[b].con
	// A LITERAL'S SORT IS ITS CONTEXT'S, AT OR ABOVE ITS LEAST (ADR 0086,
	// numbers.md §1): an integer literal is declared at ℤ and so at N, and a
	// numeral at N and so at the host's double, which holds it (lower.go). So
	// `#int` becomes `num` where it meets N, and `#dec` becomes `num` or `f64`;
	// met by anything else, each is the sort it was before N existed, `int`
	// and `f64`, and clashes as it did.
	if ca == litInt || ca == litDec || cb == litInt || cb == litDec {
		// beside the host's double a literal is F64's, which is below it, and a join takes the host's (joinFlows)
		for _, p := range [][2]int{{a, b}, {b, a}} {
			if o := strings.TrimPrefix(u.n[p[1]].con, "@"); (u.n[p[0]].con == litInt || u.n[p[0]].con == litDec) && u.tg.IsHostDouble(o) {
				u.n[p[0]].con = core.F64Name
				return
			}
		}
		if lit, other := absorb(ca, cb); lit != "" {
			if ca == lit && cb == lit {
				u.n[b].parent = a
				return
			}
			win, lose := a, b
			if ca == lit {
				win, lose = b, a
			}
			if other == "" {
				win, lose = lose, win // a variable takes the literal's sort
			}
			u.n[lose].parent = win
			return
		}
		for _, x := range []int{a, b} {
			switch u.n[x].con {
			case litInt:
				u.n[x].con = "int"
			case litDec:
				u.n[x].con = "f64"
			}
		}
		u.unify(a, b)
		return
	}
	switch {
	case ca == "any" || cb == "any":
		return
	case ca == "":
		u.n[a].parent = b
		return
	case cb == "":
		u.n[b].parent = a
		return
	case ca == cb && len(u.n[a].kids) == len(u.n[b].kids) && u.unifiable(a, b):
		u.n[b].parent = a
		ka, kb := u.n[a].kids, u.n[b].kids
		for i := range ka {
			u.unify(ka[i], kb[i])
		}
		return
	}
	// A clash: left to the verifier, which judges it with the checker's own
	// relation (W5). Recorded so a second round can retry it once a variable
	// under it is known.
	u.pending = append(u.pending, [2]int{a, b})
}

// unifiable reports whether a and b have a unifier: no two constructors
// below them differ. Merging first and unifying the arguments after made a
// clash among the arguments corrupt one side: the list (array r₁ r₂) of a
// `cell int` and a `cell string` typed the second `cell int`
// (outcells-2026-10-09).
func (u *unifier) unifiable(a, b int) bool {
	a, b = u.find(a), u.find(b)
	if a == b {
		return true
	}
	na, nb := u.n[a], u.n[b]
	if na.con == "" || nb.con == "" || na.con == "any" || nb.con == "any" {
		return true
	}
	if lit, _ := absorb(na.con, nb.con); lit != "" {
		return true
	}
	if na.con != nb.con || len(na.kids) != len(nb.kids) {
		return false
	}
	for i := range na.kids {
		if !u.unifiable(na.kids[i], nb.kids[i]) {
			return false
		}
	}
	return true
}

// render is a node's canonical type; buffer says whether a table is one.
func (u *unifier) render(i int, buffer bool) string {
	r := u.find(i)
	nd := u.n[r]
	switch nd.con {
	case "", "any":
		return "any"
	case "table":
		e := u.render(nd.kids[0], false)
		if buffer {
			return "buffer " + e
		}
		return "array " + e
	case "map":
		return "map " + u.render(nd.kids[0], false) + " " + u.render(nd.kids[1], false)
	case "cell":
		return "cell " + u.render(nd.kids[0], false)
	case "prod":
		parts := make([]string, len(nd.kids))
		for j, k := range nd.kids {
			parts[j] = u.render(k, false)
		}
		return "prod(" + strings.Join(parts, ", ") + ")"
	case litInt:
		return "int" // a literal nothing typed is an integer, or the double it was
	case litDec:
		return "f64"
	}
	return strings.TrimPrefix(nd.con, "@")
}

// PlantDecimalByDefaultADouble holds a decimal that nothing reads as a double, whether it is one or not, as before (TestATableOfPricesIsSorted).
var PlantDecimalByDefaultADouble bool

// typeFunc assigns every value of f its type. decl holds the declared types
// lowering found, and results the signature's; the rest are solved for.
func typeFunc(tg *emit.Target, f *Func, decl map[V]string, results []string) {
	partOf := PartsOf(tg, f)
	u := newUnifier(tg)
	u.process = f.Process || !PlantWideTableInTheWords && hasWideMessage(tg, f) // and what a process has received, main's too, is no table of limbs yet
	nv := f.NV()
	node := make([]int, nv)
	for v := range node {
		node[v] = u.fresh()
	}
	for v, ty := range decl {
		u.unify(node[v], u.node(ty))
	}
	eq := func(a, b V) { u.unify(node[a], node[b]) }
	is := func(v V, ty string) {
		if ty != "" && ty != "any" {
			u.unify(node[v], u.node(ty))
		}
	}
	// A PARAMETER'S TYPE IS AN UPPER BOUND on its argument, σ ≤ ω, and the
	// unifier has only equality. Taken as one where it is met, the first call
	// walked fixed a table's element: a read handed to strings.Compare, whose
	// parameter is `bytestring`, made a table of `string`s a table of
	// `bytestring`s, which then could not go to `concat` (sumofsums-2026-10-06).
	// So the demands wait until every defining constraint (constants, results,
	// stores, a build's buffer) has given its lower bound, and then fill only
	// what is still unknown; a known type meets its demand at W5, which judges
	// the flow by subsumption.
	var demands []struct {
		v  V
		ty string
	}
	takers := map[int]string{}
	elem := func(t V) int {
		e := u.fresh()
		u.unify(node[t], u.mk("table", e))
		return e
	}
	// A BUILD'S ELEMENT, for the default below.
	var zeroFilled []int
	// A MAP'S VALUE is one slot, or a product of several (emit/mapprod.go).
	slotsOf := func(vs []V) int {
		if len(vs) == 1 || PlantSlotsUntyped {
			return node[vs[0]]
		}
		kids := make([]int, len(vs))
		for j, v := range vs {
			kids[j] = node[v]
		}
		return u.mk("prod", kids...)
	}
	mapOf := func(m V) (int, int) {
		k, v := u.fresh(), u.fresh()
		u.unify(node[m], u.mk("map", k, v))
		return k, v
	}
	yields := func(r *Region, k Term, res []V) {
		var walk func(r *Region)
		walk = func(r *Region) {
			if r.T == k {
				for j, a := range r.Args {
					if j < len(res) {
						if u.dbl[res[j]] && u.chosen[a] && !u.dbl[a] {
							is(a, "int")
						} else {
							eq(res[j], a)
						}
					}
				}
			}
			if r.T == TBranch {
				walk(r.Then)
				walk(r.Else)
			}
		}
		walk(r)
	}
	// IN PROGRAM ORDER: each statement's sub-regions are typed right after the
	// statement, before the statements that follow it. Unification is order-free
	// except at a clash, which keeps the side met first; typed outermost region
	// first, a loop's results nested in a scope were first met at a later use,
	// a variadic list of boxes, and took its strings, so the loop's own ints
	// clashed in the verifier (examples/os/du.oro). In program order a value is
	// typed where it is defined, before any use can clash with it.
	u.nsort, u.dbl = numSorts(tg, f, decl)
	if len(u.dbl) > 0 && !PlantChosenIsItsPlaces {
		u.chosen = chosenInts(tg, f, decl)
	}
	// a flow of v into x, held as at: an equation, but of an integer into a double's place, which is the inclusion includeIntegers writes
	flows := func(v, x V, at int) {
		if u.dbl[x] && u.chosen[v] && !u.dbl[v] {
			is(v, "int")
			return
		}
		u.unify(node[v], at)
	}
	u.konst = map[V]bool{}
	var visit func(r *Region)
	visit = func(r *Region) {
		for _, pi := range r.Pis {
			eq(pi.V, pi.Of)
		}
		if r.T == TBranch {
			is(r.Cond, "bool")
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch s.Op {
			case OConst:
				switch s.Lit.Kind {
				case core.KInt:
					u.unify(node[s.Res[0]], u.mk(litInt))
					u.konst[s.Res[0]] = true
				case core.KDec:
					u.unify(node[s.Res[0]], u.mk(litDec))
					if _, exact := s.Lit.Dec.Float64(); !exact && !PlantDecimalByDefaultADouble {
						u.decimal = append(u.decimal, node[s.Res[0]])
					}
				case core.KBool:
					is(s.Res[0], "bool")
				case core.KStr:
					is(s.Res[0], "string")
				}
			case OAdd, OSub, OMul, ONeg, ODiv, ORem, OAnd, OOr, OXor, ONot, OShl, OShr, OMod, OPow:
				if numberOp(s) && u.numeric(node, s.Args) {
					is(s.Res[0], core.NumType)
					break
				}
				for _, a := range s.Args {
					is(a, "int")
				}
				is(s.Res[0], "int")
			case OEq, ONe, OLt, OLe, OGt, OGe:
				if (s.Op == OEq || s.Op == ONe) && u.diagonal(node, s.Args) {
					// Δ_S ON ONE SORT (ADR 0186): the operands are of one type,
					// whatever S is; diagonals then chooses S's realization
					eq(s.Args[0], s.Args[1])
				} else if !u.numeric(node, s.Args) {
					for _, a := range s.Args {
						is(a, "int")
					}
				}
				is(s.Res[0], "bool")
			case OQuo:
				u.numeric(node, s.Args)
				is(s.Res[0], core.NumType)
			case ORound:
				// A ROUNDING ONTO A SET OF INTEGERS IS AN INTEGER (numbers.md
				// §3, least sort), and onto any other set, a number of N. One
				// the scope wrote, of an operand of sort ℤ, is that operand.
				if s.Scoped && len(s.Args) == 1 && !u.nsort[s.Args[0]] {
					eq(s.Res[0], s.Args[0])
					break
				}
				u.numeric(node, s.Args)
				switch {
				case roundsToZ(s.Type):
					is(s.Res[0], "int")
				case core.IsF64Set(s.Type):
					// ONTO F64 the value is a double, its representation
					// (numbers.md §5): what a realization returns (doubles.go).
					is(s.Res[0], "f64")
				default:
					is(s.Res[0], core.NumType)
				}
			case OCall:
				p := tg.Prims.At(s.Name)
				if held := heldInMessages(tg, p); wideMessage(tg, s) { // a message's table of numbers past the word, whose entries are no limbs yet
					p.Args = slices.Clone(p.Args)
					for j, ty := range held.Args {
						if ty == "array "+core.BigType {
							p.Args[j] = ty
						}
					}
				}
				for j, a := range s.Args {
					// a lending variant's buffer is the λ's, its type the
					// operand's own: `buffer any` demands nothing (lend.go)
					if p.LendOf != "" && j >= p.LendArg && j < p.LendArg+p.Lends() {
						continue
					}
					if j < len(p.Args) {
						demands = append(demands, struct {
							v  V
							ty string
						}{a, p.Args[j]})
						takers[len(demands)-1] = core.ShowName(p.Name)
					}
				}
				switch {
				case p.Lends() > 0 && p.LendArg+p.Lends() <= len(s.Args) && len(s.Res) >= p.Lends():
					// each b′ is its lent buffer's last version, of its type; the
					// host's own results follow them
					k := p.Lends()
					for i := 0; i < k; i++ {
						eq(s.Res[i], s.Args[p.LendArg+i])
					}
					for j := k; j < len(s.Res) && j < len(p.Results); j++ {
						is(s.Res[j], p.Results[j])
					}
					// a host statement's value is its argument, as before
					if p.Kind == "stmt" && len(s.Res) > k && len(s.Args) > p.Value {
						eq(s.Res[k], s.Args[p.Value])
					}
				case p.Kind == "stmt" && len(s.Args) > p.Value:
					eq(s.Res[0], s.Args[p.Value]) // a statement's value is its argument
				case len(p.Results) >= 2:
					for j, v := range s.Res {
						if j < len(p.Results) {
							is(v, p.Results[j])
						}
					}
				case len(s.Res) == 1:
					is(s.Res[0], p.Result)
				}
			case OFn:
				// a lending variant's λ: its last parameter is the lent
				// buffer, of the operand's type (lend.go)
				if k := len(s.Args); k > 0 && len(s.Sub) == 1 && len(s.Sub[0].Params) >= k {
					ps := s.Sub[0].Params
					for i, a := range s.Args {
						eq(ps[len(ps)-k+i], a)
					}
				}
				// A λ'S RESULT FLOWS INTO ITS CLAIM'S, as a function's into its
				// signature's: a yield of the zero, an Option's absent point
				// (ADR 0190 item 2), has no other type
				if d, c, ok := tg.CallbackDecl(strings.TrimPrefix(s.Type, core.CallbackPrefix)); ok && len(s.Sub) == 1 && !PlantClaimResultUndemanded {
					for _, y := range exitsOf(s.Sub[0], TYield) {
						if k := c.Lends(); k > 0 && len(y) >= k {
							y = y[k:]
						}
						if ts := emit.AnswerSets(d.Result); len(y) == len(ts) {
							for i, t := range ts {
								demands = append(demands, struct {
									v  V
									ty string
								}{y[i], t})
							}
						}
					}
				}
			case OIndex:
				u.unify(node[s.Res[0]], elem(s.Args[0]))
				is(s.Args[1], "int")
			case OLen:
				is(s.Res[0], "int")
			case OStorage:
				is(s.Res[0], "ptr")
			case OArray:
				e := u.fresh()
				for _, a := range s.Args {
					flows(a, s.Res[0], e)
				}
				u.unify(node[s.Res[0]], u.mk("table", e))
			case OMap:
				k, v := mapOf(s.Res[0])
				for j := 0; j+1 < len(s.Args); j += 2 {
					u.unify(node[s.Args[j]], k)
					u.unify(node[s.Args[j+1]], v)
				}
			case ORead:
				k, v := mapOf(s.Args[0])
				u.unify(node[s.Args[1]], k)
				is(s.Res[0], "int")
				u.unify(v, slotsOf(s.Res[1:]))
			case OKeys:
				k, _ := mapOf(s.Args[0])
				u.unify(node[s.Res[0]], u.mk("table", k))
			case OSet:
				flows(s.Args[2], s.Args[0], elem(s.Args[0]))
				is(s.Args[1], "int")
				eq(s.Res[0], s.Args[0])
			case OInsert:
				k, v := mapOf(s.Args[0])
				u.unify(node[s.Args[1]], k)
				if !s.Removes() {
					u.unify(v, slotsOf(s.Args[2:]))
				}
				eq(s.Res[0], s.Args[0])
			case OIf:
				is(s.Args[0], "bool")
				yields(s.Sub[0], TYield, s.Res)
				yields(s.Sub[1], TYield, s.Res)
			case OLoop:
				body := s.Sub[0]
				for j, p := range body.Params {
					flows(s.Args[j], p, node[p])
				}
				yields(body, TContinue, body.Params)
				yields(body, TBreak, s.Res)
			case ONew:
				is(s.Args[0], "int")
				zeroFilled = append(zeroFilled, elem(s.Res[0]))
			case ONewMap:
				is(s.Args[0], "int")
				mapOf(s.Res[0])
			case OFreeze, OCopyMap:
				u.unify(node[s.Res[0]], node[s.Args[0]])
			case OTabulate:
				is(s.Args[0], "int")
				is(s.Sub[0].Params[0], "int")
				e := u.fresh()
				var walk func(r *Region)
				walk = func(r *Region) {
					if r.T == TYield && len(r.Args) == 1 {
						flows(r.Args[0], s.Res[0], e)
					}
					if r.T == TBranch {
						walk(r.Then)
						walk(r.Else)
					}
				}
				walk(s.Sub[0])
				u.unify(node[s.Res[0]], u.mk("table", e))
			case OThe:
				eq(s.Res[0], s.Args[0])
			case OCellRef:
				if s.Type != "" {
					is(s.Res[0], "cell "+s.Type) // a struct's: its leaves are its own
					// A TABLE FIELD IS C's char * (ADR 0136 item 1): its copy is a
					// table of its field's set, bytes, as a C parameter's argument is
					if _, rec, ok := tg.CStruct(s.Type); ok && !PlantTableFieldWide {
						ts := tg.StoredLeaves(rec)
						for j, a := range s.Args {
							if j < len(ts) && core.ArrayElem(ts[j]) != "" && !core.IsCStringList(ts[j]) {
								demands = append(demands, struct {
									v  V
									ty string
								}{a, ts[j]})
							}
						}
					}
				} else {
					u.unify(node[s.Res[0]], u.mk("cell", node[s.Args[0]]))
				}
			case OCellFresh:
				is(s.Res[0], "cell "+s.Type)
			case OCellGet:
				if s.Lit != nil {
					// a struct cell's leaf, the leaf's set (llvm.md §6b)
					if lt := partOf(s); lt != "" {
						is(s.Res[0], lt)
					}
				} else {
					u.unify(node[s.Args[0]], u.mk("cell", node[s.Res[0]]))
				}
			case OCellSet:
				// the value written is of the cell's element (ADR 0143)
				u.unify(node[s.Args[0]], u.mk("cell", node[s.Args[1]]))
			case ORequire, OAssume:
				if s.Claim != nil {
					break
				}
				is(s.Args[0], "bool")
			case ORestrict:
				eq(s.Res[0], s.Args[0])
				is(s.Args[1], "int")
			}
			for _, sub := range s.Sub {
				visit(sub)
			}
		}
		if r.T == TBranch {
			visit(r.Then)
			visit(r.Else)
		}
	}
	visit(f.Body)
	// THE FUNCTION'S OWN RESULTS carry no equation: a yield flows into the
	// declared result, σ ≤ ω, as an argument flows into a parameter. So the
	// signature is a demand on each yield, met last with the parameters'
	// (types.md §3.1, "the demand on an element that is read"). Without it a
	// table's element fixed only by a read the function returns was never
	// fixed, and a Go program failed W9 with `array any` (localtab-2026-10-14).
	if !plantResultDemandFault {
		for _, y := range exitsOf(f.Body, TYield) {
			for j, v := range y {
				if j < len(results) {
					demands = append(demands, struct {
						v  V
						ty string
					}{v, results[j]})
				}
			}
		}
	}
	if !f.unasked {
		for _, d := range demands {
			is(d.v, d.ty)
		}
	}
	// A ZERO-FILLED ELEMENT NOTHING FIXES is an integer. No store writes the
	// buffer and no read of it is demanded at a sort, so no element is
	// observed at one; every sort's zero gives the same observations, and the
	// one `(table n 0)` writes is the integer's. This is the defaulting rule
	// for an unconstrained type variable (the Haskell Report §4.3.4), and the
	// rule settleZeros applies to the zero of a slot (lower.go).
	// UNLESS WHAT IT WAS MADE OF SAYS ONE: a table of `false` that only its length is read of is one of truths, and the program's own word
	// was refused for the default (writtenkinds-2027-01-01).
	for _, c := range f.makes {
		if PlantDefaultIsAFact || c.made == "" || int(c.v) >= nv || inKind(core.ArrayElem(c.ty)) == core.NumType { // a number's default is an integer, whatever number it was
			continue
		}
		if n := u.n[u.find(node[c.v])]; n.con == "table" && u.n[u.find(n.kids[0])].con == "" {
			u.unify(node[c.v], u.node(c.ty))
		}
	}
	if !plantZeroFillFault {
		for _, e := range zeroFilled {
			if u.n[u.find(e)].con == "" {
				u.unify(e, u.mk("int"))
			}
		}
	}
	// Retry the clashes once more: a variable below one may be known now.
	for round := 0; round < 2 && len(u.pending) > 0; round++ {
		p := u.pending
		u.pending = nil
		for _, e := range p {
			u.unify(e[0], e[1])
		}
	}
	if !PlantLentUnseeded { // what it is lent is a buffer before anything here stores into it: one that is only handed on was none
		f.Types = make([]string, nv)
		for v, ty := range decl {
			if strings.HasPrefix(ty, "buffer ") {
				f.Types[v] = ty
			}
		}
	}
	buf := buffers(tg, f)
	handedBack := map[V]bool{} // by a call of a function of the program that was lent it
	f.Walk(func(r *Region) {
		for i := range r.Stmts {
			if s := &r.Stmts[i]; s.Op == OCall {
				if p := tg.Prims.At(s.Name); p.Program {
					for j := 0; j < p.Lends() && j < len(s.Res); j++ {
						handedBack[s.Res[j]] = true
					}
				}
			}
		}
	})
	f.Types = make([]string, nv)
	for _, d := range u.decimal { // A NUMERAL NOTHING HELD IS ONE OF N, and where it is no double it cannot be held as one: 12.30, of a table that a proof alone reads
		if r := u.find(d); u.n[r].con == litDec {
			u.n[r].con = core.NumType
		}
	}
	for v := 0; v < nv; v++ {
		if ty, ok := decl[V(v)]; ok {
			// WHAT IT HOLDS IS SAID, AND THAT IT IS WRITTEN IS FOUND: a table lent to one function of the program and handed back is its lender's buffer still, whatever set the function says of it. Typed a table, it was a frozen one to the function
			// made of the block that stores into it next (raylib's wall 68)
			if el, table := strings.CutPrefix(ty, "array "); table && buf[v] && handedBack[V(v)] && !PlantHandedBackFrozen {
				ty = "buffer " + el
			}
			f.Types[v] = ty
			continue
		}
		f.Types[v] = u.render(node[v], buf[v])
	}
	// A π is its source renamed (L9): in IR_A it has its source's type, and only
	// the analyses narrow it (IR_P). Outer regions are visited first, so a π of
	// a π takes the already-copied type.
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			f.Types[pi.V] = f.Types[pi.Of]
		}
	})
	joinHostWrites(tg, f, decl)
	joinFlows(tg, f)
	// The function's results are the types of what its body yields.
	f.Results = nil
	var first func(r *Region) []V
	first = func(r *Region) []V {
		switch r.T {
		case TYield:
			return r.Args
		case TBranch:
			if y := first(r.Then); y != nil {
				return y
			}
			return first(r.Else)
		}
		return nil
	}
	for _, v := range first(f.Body) {
		f.Results = append(f.Results, f.Types[v])
	}
	// A result is what EVERY yield flows into, so it is their join where they
	// are comparable (joinFlows); the first yield's type otherwise, and W5
	// judges the others against it.
	var all func(r *Region)
	all = func(r *Region) {
		switch r.T {
		case TYield:
			for j, v := range r.Args {
				if j < len(f.Results) {
					if t, ok := tg.JoinSameRepr(f.Results[j], f.Types[v]); ok {
						f.Results[j] = t
					}
				}
			}
		case TBranch:
			all(r.Then)
			all(r.Else)
		}
	}
	all(f.Body)
	uses := make([]taking, len(demands))
	for i, d := range demands {
		if uses[i] = (taking{d.v, d.ty, takers[i]}); uses[i].by == "" {
			uses[i].by = "what it is claimed to be"
		}
	}
	joinHosts(tg, f, decl, uses)
}

// PlantHandedBackFrozen types a table that a function of the program was lent and hands back as a frozen one, as before (TestABlockStoresIntoATableHandedBack).
var PlantHandedBackFrozen bool

// PlantLentUnseeded finds no buffer in a function that is lent one and only hands it on, as before: its loop's table was a frozen one, and an owner was counted for it (TestATableHandedOnInALoopIsCountedByNobody).
var PlantLentUnseeded bool

// joinFlows raises each value that several values flow into to the join of
// their types (emit.Target.JoinSameRepr, types.md §3.2).
//
// Unification solves EQUATIONS, and a join point is not one: into an `if`'s
// result, a loop's parameter or its result, the incoming values FLOW, and the
// constraint is ty(source) ≤ ty(join). Where two sources' atoms clash,
// unification leaves the join with whichever it met first, and W5 then judges
// the other against it. With string ≤ go.bytestring that refused
// `(if c "" b)` as a result whenever the literal came first.
//
// So the least solution of the flow inequalities is taken over the declared
// order: each join starts at its unified type and is raised while a source is
// strictly larger. Types only move up a finite order, so the iteration ends.
// Nothing is lowered, and a source keeps its own type: the literal is still a
// `string`.
//
// A TABLE'S ELEMENT IS A JOIN TOO, of its entries and of what is stored, and a read of it is of that (hostdouble-2026-12-24). It was its first entry's, so
// `array { s, h }[i]` of a String and a host's string was a String. A store makes another version, of what the table held and what is stored; the table
// before it, a parameter's perhaps, keeps its own. PlantElementFirst (TestATablesElementHoldsItsEntries).
func joinFlows(tg *emit.Target, f *Func) {
	for changed := true; changed; {
		changed = false
		raiseTo := func(dst V, ty string) {
			if t := joinTypes(tg, f.Types[dst], ty); t != f.Types[dst] {
				f.Types[dst], changed = t, true
			}
		}
		raise := func(dst, src V) {
			if dst >= 0 && src >= 0 {
				raiseTo(dst, f.Types[src])
			}
		}
		// holds raises a table's element by a value it is given, entry its value's part; read is what the element gives.
		holds := func(table V, vs ...V) {
			if pre, el := elementOf(f.Types[table]); len(vs) == 1 && el != "" && !PlantElementFirst {
				raiseTo(table, pre+f.Types[vs[0]])
			}
		}
		read := func(dst, table V) {
			if _, el := elementOf(f.Types[table]); el != "" && !PlantElementFirst {
				raiseTo(dst, el)
			}
		}
		flowTo := func(r *Region, k Term, res []V) {
			var walk func(r *Region)
			walk = func(r *Region) {
				if r.T == k {
					for j, a := range r.Args {
						if j < len(res) {
							raise(res[j], a)
						}
					}
				}
				if r.T == TBranch {
					walk(r.Then)
					walk(r.Else)
				}
			}
			walk(r)
		}
		f.Walk(func(r *Region) {
			for _, pi := range r.Pis {
				raise(pi.V, pi.Of)
			}
			for i := range r.Stmts {
				s := &r.Stmts[i]
				switch s.Op {
				case OIf:
					flowTo(s.Sub[0], TYield, s.Res)
					flowTo(s.Sub[1], TYield, s.Res)
				case OLoop:
					body := s.Sub[0]
					for j, p := range body.Params {
						if j < len(s.Args) {
							raise(p, s.Args[j])
						}
					}
					flowTo(body, TContinue, body.Params)
					flowTo(body, TBreak, s.Res)
				case OThe, ORestrict, OFreeze, OCopyMap:
					if len(s.Res) == 1 && len(s.Args) >= 1 {
						raise(s.Res[0], s.Args[0])
					}
				case OArray:
					for _, a := range s.Args {
						holds(s.Res[0], a)
					}
				case OMap:
					for j := 1; j < len(s.Args); j += 2 {
						holds(s.Res[0], s.Args[j])
					}
				case OTabulate:
					for _, y := range exitsOf(s.Sub[0], TYield) {
						holds(s.Res[0], y...)
					}
				case OSet, OInsert:
					raise(s.Res[0], s.Args[0])
					holds(s.Res[0], s.Args[2:]...)
				case OIndex:
					read(s.Res[0], s.Args[0])
				case ORead:
					if len(s.Res) == 2 {
						read(s.Res[1], s.Args[0])
					}
				}
			}
		})
	}
}

// PlantElementFirst gives a table its first entry's set (TestATablesElementHoldsItsEntries).
var PlantElementFirst bool

// elementOf is a table's or a map's type before its element's, and that, or "" and "".
func elementOf(ty string) (string, string) {
	if k, v, ok := core.MapTypes(ty); ok {
		return "map " + k + " ", v
	}
	for _, pre := range []string{"buffer ", "array "} {
		if el, ok := strings.CutPrefix(ty, pre); ok {
			return pre, el
		}
	}
	return "", ""
}

// joinTypes is a raised to hold b's values, at a table its element's, or a where the order gives no type above both of one representation.
func joinTypes(tg *emit.Target, a, b string) string {
	if a == b {
		return a
	}
	if t, ok := tg.JoinSameRepr(a, b); ok {
		return t
	}
	pre, ea := elementOf(a)
	if _, eb := elementOf(b); ea != "" && eb != "" && !PlantElementFirst {
		return pre + joinTypes(tg, ea, eb)
	}
	return a
}

// buffers is which values are buffers (ADR 0018, 0020): a build's parameter,
// what a store returns, and whatever one flows into inside its scope — a loop's
// parameter, an if's result, a π, a statement's value. A build's RESULT is not:
// leaving the scope freezes it (ADR 0031). The least solution of those rules,
// by iteration from no buffers.
func buffers(tg *emit.Target, f *Func) []bool {
	b := make([]bool, f.NV())
	for v, ty := range f.Types {
		if strings.HasPrefix(ty, "buffer ") {
			b[v] = true
		}
	}
	for changed := true; changed; {
		changed = false
		set := func(v V, x bool) {
			if x && !b[v] {
				b[v], changed = true, true
			}
		}
		flowTo := func(r *Region, k Term, res []V) {
			var walk func(r *Region)
			walk = func(r *Region) {
				if r.T == k {
					for j, a := range r.Args {
						if j < len(res) {
							set(res[j], b[a])
						}
					}
				}
				if r.T == TBranch {
					walk(r.Then)
					walk(r.Else)
				}
			}
			walk(r)
		}
		f.Walk(func(r *Region) {
			for _, pi := range r.Pis {
				set(pi.V, b[pi.Of])
			}
			for i := range r.Stmts {
				s := &r.Stmts[i]
				switch s.Op {
				case OSet, OInsert, ONew, ONewMap, OCopyMap:
					set(s.Res[0], true)
				case OCall:
					if strings.HasPrefix(s.Name, TakenOut) { // a process's buffer, out of its row to be written (schedule.go)
						set(s.Res[0], true)
						break
					}
					// A MAP'S GROWTH (ADR 0215): the table's successor, a buffer where the table is one
					if grows(storageOp(tg, s.Name)) && len(s.Args) == 2 && len(s.Res) == 1 {
						set(s.Res[0], b[s.Args[0]])
						break
					}
					if p := tg.Prims.At(s.Name); p.Lends() > 0 && p.LendArg+p.Lends() <= len(s.Args) && len(s.Res) >= p.Lends() {
						// each b′, its lent buffer's last version, is the buffer
						// still, in the scope that lent it (lend.go)
						for i := 0; i < p.Lends(); i++ {
							set(s.Res[i], b[s.Args[p.LendArg+i]])
						}
					} else if len(s.Args) > p.Value && len(s.Res) == 1 {
						set(s.Res[0], b[s.Args[p.Value]] && p.Kind == "stmt")
					}
				case OFn:
					// a lent region's parameter is the buffer, lent (lend.go)
					if k := len(s.Args); k > 0 && len(s.Sub[0].Params) >= k {
						ps := s.Sub[0].Params
						for i, x := range s.Args {
							set(ps[len(ps)-k+i], b[x])
						}
					}
				case OThe:
					set(s.Res[0], b[s.Args[0]])
				case OIf:
					flowTo(s.Sub[0], TYield, s.Res)
					flowTo(s.Sub[1], TYield, s.Res)
				case OLoop:
					for j, p := range s.Sub[0].Params {
						set(p, b[s.Args[j]])
					}
					flowTo(s.Sub[0], TContinue, s.Sub[0].Params)
					flowTo(s.Sub[0], TBreak, s.Res)
				}
			}
		})
	}
	return b
}

// PlantClaimResultUndemanded leaves a λ's result undemanded, as before: a 'none
// a callback answers is the integer 0 (TestACallbacksOptionIsItsHostsPoint).
var PlantClaimResultUndemanded bool

// Planted faults for TestATableNothingStoresIsTyped: the declared result read
// as no demand, and a zero-filled element left open.
var plantResultDemandFault, plantZeroFillFault = false, false

// The literal sorts (ADR 0086): an integer literal's and a numeral's, each
// absorbed by the sort of the context it meets (unify).
const (
	litInt = "#int"
	litDec = "#dec"
)

// absorb is the literal sort of a pair one of whose sides absorbs the other,
// and that other side: #int into int or N, #dec into the double or N, either
// into a variable, and #int into #dec (a loop begun at 0 and stepped by 0.5).
func absorb(ca, cb string) (lit, other string) {
	for _, p := range [][2]string{{ca, cb}, {cb, ca}} {
		l, o := p[0], p[1]
		switch {
		case l == litInt && (o == "int" || o == core.NumType || o == litInt || o == ""):
			return l, o
		case l == litDec && (o == "f64" || o == core.NumType || o == litDec || o == ""):
			return l, o
		case l == litInt && o == litDec:
			return l, o
		case l == litInt && o == "f64":
			// an integer literal in F64 is that double (doubles.go decides it)
			return l, o
		}
	}
	return "", ""
}

// numberOp is an operation N has as ℤ has it: +, −, ·, negation. The others
// (/, %, the Boolean operations, mod) are ℤ's alone (numbers.md §1).
func numberOp(s *Stmt) bool {
	return (s.Op == OAdd || s.Op == OSub || s.Op == OMul || s.Op == ONeg) && s.Name == ""
}

// numeric reports whether an operation's operands have sort N: some operand is
// N's, or a numeral. The literals among them are N's then, and an integer
// operand stays an integer, the inclusion ℤ ↪ N realized by SelectNumbers
// (numbers.go), coherent because it is a ring homomorphism.
// diagonal reports an equality whose operands include one already known to be
// a Boolean, a string, a table or a map: Δ at that sort (ADR 0186), not ℤ's.
func (u *unifier) diagonal(node []int, args []V) bool {
	if len(args) != 2 || PlantDiagonalAsInteger {
		return false
	}
	for _, a := range args {
		switch u.n[u.find(node[a])].con {
		case "bool", "string", "table", "map":
			return true
		}
	}
	return false
}

// PlantDiagonalAsInteger types every `=`'s operands as integers, as before ADR
// 0186, and the verifier refuses a string flowing into it.
var PlantDiagonalAsInteger bool

func (u *unifier) numeric(node []int, args []V) bool {
	num := false
	for _, a := range args {
		// A DOUBLE IS AN ELEMENT OF F64 ⊂ N (numbers.md §2), so an operation
		// of one is N's: exact, its value no double in general, and realized
		// only under a rounding (doubles.go).
		if c := u.n[u.find(node[a])].con; c == core.NumType || c == litDec || c == "f64" || u.nsort[a] {
			num = true
		}
	}
	if !num {
		return false
	}
	for _, a := range args {
		if c := u.n[u.find(node[a])].con; c == litInt || c == litDec {
			// WHAT ONLY INTEGERS FLOW INTO IS AN INTEGER, `if c { -7 } else { 7 }`, a loop's or a table's of constants, for nsort is the least set closed under the flow; so it is included in N where it stands, as an integer
			// the program names is. A constant written there is its own value, read at any sort.
			if c == litInt && !u.nsort[a] && !u.konst[a] && !PlantChosenConstantOfN {
				continue
			}
			// A literal's class that a double also flows into is the
			// double's: `loop s = 0` stepped by roundings onto F64.
			if u.dbl[a] {
				u.unify(node[a], u.mk(core.F64Name))
			} else {
				u.unify(node[a], u.mk(core.NumType))
			}
		}
	}
	return true
}

// PlantChosenConstantOfN takes an integer that an `if` chose among constants for a number of N beside a double, which no operation of the target's reads (TestAnIntegerBesideAFloat).
var PlantChosenConstantOfN bool

// numSorts is the set of values whose least sort is N (numbers.md §1), and of
// those held as doubles, so that
// an operation's sort does not depend on the order the typing meets its
// operands: `loop s = 0 { … again(round(F64, s + i)) }` makes s N's at its
// continue, after `s + i` was met. It is the least fixed point of: a numeral;
// a rounding onto a set not inside ℤ; a value declared a double, N or a grid
// of N; and, closed under the dataflow, an operation of N with an operand in
// the set, a π or an ascription of one, and a loop's or a conditional's value
// that one of its sources is. A value is held as a double when a double flows
// into it by those joins alone (a rounding onto F64, a value declared in F64):
// N's operations on doubles are exact and are not.
func numSorts(tg *emit.Target, f *Func, decl map[V]string) (map[V]bool, map[V]bool) {
	in := map[V]bool{}
	dbl := map[V]bool{}
	double := func(ty string) bool { return tg.ValueType(ty) == core.F64Name || core.IsF64Set(ty) }
	for v, ty := range decl {
		if double(ty) || double(core.ArrayElem(ty)) {
			dbl[v] = true
		}
	}
	for _, p := range f.Params {
		if double(f.Types[p]) || double(core.ArrayElem(f.Types[p])) {
			dbl[p] = true
		}
	}
	// integer: v is one by its set or by its operation, whatever it flows into
	var def map[V]*Stmt
	integer := func(v V) bool {
		if def == nil {
			def = map[V]*Stmt{}
			f.Walk(func(r *Region) {
				for i := range r.Stmts {
					for _, v := range r.Stmts[i].Res {
						def[v] = &r.Stmts[i]
					}
				}
			})
		}
		ty := decl[v]
		if ty == "" && def[v] == nil {
			ty = f.Types[v]
		}
		if _, _, ok := core.IntRangeBig(ty); ok || ty == "int" {
			return true
		}
		s := def[v]
		return s != nil && !in[v] && (s.Op == OLen || s.Op.IsArith())
	}
	addD := func(v V) bool {
		if dbl[v] {
			return false
		}
		dbl[v] = true
		return true
	}
	var picked map[V]bool
	chosen := func(v V) bool {
		if picked == nil {
			picked = chosenInts(tg, f, decl)
		}
		return picked[v]
	}
	joinD := func(res []V, exits [][]V) bool {
		changed := false
		for _, e := range exits {
			for j, a := range e {
				if j < len(res) && dbl[a] {
					changed = addD(res[j]) || changed
				}
			}
		}
		return changed
	}
	nsorted := func(ty string) bool {
		v := tg.ValueType(ty)
		_, _, _, dec := core.GridRange(ty)
		return v == core.F64Name || v == core.NumType || core.IsF64Set(ty) || dec
	}
	// A TABLE is in the sets when its elements are: what an index of it reads.
	for v, ty := range decl {
		if nsorted(ty) || nsorted(core.ArrayElem(ty)) {
			in[v] = true
		}
	}
	for _, p := range f.Params {
		if nsorted(f.Types[p]) || nsorted(core.ArrayElem(f.Types[p])) {
			in[p] = true
		}
	}
	add := func(v V) bool {
		if in[v] {
			return false
		}
		in[v] = true
		return true
	}
	joinFrom := func(res []V, exits [][]V) bool {
		changed := false
		for _, e := range exits {
			for j, a := range e {
				if j < len(res) && in[a] {
					changed = add(res[j]) || changed
				}
			}
		}
		return changed
	}
	for changed := true; changed; {
		changed = false
		f.Walk(func(r *Region) {
			for _, pi := range r.Pis {
				if in[pi.Of] {
					changed = add(pi.V) || changed
				}
				if dbl[pi.Of] {
					changed = addD(pi.V) || changed
				}
			}
			for i := range r.Stmts {
				s := &r.Stmts[i]
				switch {
				case s.Op == OConst && s.Lit.Kind == core.KDec:
					changed = add(s.Res[0]) || changed
				case (s.Op == OIndex || s.Op == ORestrict) && len(s.Res) == 1 && len(s.Args) > 0:
					if in[s.Args[0]] {
						changed = add(s.Res[0]) || changed
					}
					if dbl[s.Args[0]] {
						changed = addD(s.Res[0]) || changed
					}
				case s.Op == OCall && len(s.Res) == 1 && double(tg.Prims.At(s.Name).Result):
					changed = add(s.Res[0]) || changed
					changed = addD(s.Res[0]) || changed
				case s.Op == OFreeze:
					if in[s.Args[0]] {
						changed = add(s.Res[0]) || changed
					}
					if dbl[s.Args[0]] {
						changed = addD(s.Res[0]) || changed
					}
				case s.Op == OSet && len(s.Res) == 1 && len(s.Args) == 3:
					// a store's table holds what it held and what is stored
					for _, a := range []V{s.Args[0], s.Args[2]} {
						if in[a] {
							changed = add(s.Res[0]) || changed
						}
						if dbl[a] {
							changed = addD(s.Res[0]) || changed
						}
					}
				case s.Op == OArray && len(s.Res) == 1:
					for _, a := range s.Args {
						if in[a] {
							changed = add(s.Res[0]) || changed
						}
						if dbl[a] {
							changed = addD(s.Res[0]) || changed
						}
					}
				case s.Op == OTabulate && len(s.Res) == 1 && len(s.Sub) == 1:
					changed = joinFrom(s.Res, exitsOf(s.Sub[0], TYield)) || changed
					changed = joinD(s.Res, exitsOf(s.Sub[0], TYield)) || changed
				case s.Op == ORound && s.Scoped && len(s.Args) == 1 && !in[s.Args[0]]:
					// the scope's identity on an integer: not N's, unless its operand is
				case s.Op == ORound && !roundsToZ(s.Type):
					changed = add(s.Res[0]) || changed
					if core.IsF64Set(s.Type) {
						changed = addD(s.Res[0]) || changed
					}
				case s.Op == OQuo:
					changed = add(s.Res[0]) || changed
				case numberOp(s) || s.Op == OThe:
					for _, a := range s.Args {
						if in[a] {
							changed = add(s.Res[0]) || changed
							break
						}
					}
					if s.Op == OThe && dbl[s.Args[0]] {
						changed = addD(s.Res[0]) || changed
					}
				case s.Op == OLoop:
					body := s.Sub[0]
					changed = joinFrom(body.Params, [][]V{s.Args}) || changed
					changed = joinFrom(body.Params, exitsOf(body, TContinue)) || changed
					changed = joinFrom(s.Res, exitsOf(body, TBreak)) || changed
					changed = joinD(body.Params, exitsOf(body, TContinue)) || changed
					changed = joinD(s.Res, exitsOf(body, TBreak)) || changed
					// and a loop's initial literal with its parameter's class; an integer that is none is included there (includeIntegers), and stays an integer to what else reads it
					for j, a := range s.Args {
						if j < len(body.Params) && dbl[body.Params[j]] && (dbl[a] || !integer(a) && (PlantChosenIsItsPlaces || !chosen(a))) {
							changed = addD(a) || changed
						}
					}
				case s.Op == OIf:
					for _, sub := range s.Sub {
						changed = joinFrom(s.Res, exitsOf(sub, TYield)) || changed
						changed = joinD(s.Res, exitsOf(sub, TYield)) || changed
					}
				}
			}
		})
	}
	return in, dbl
}

// PlantChosenIsItsPlaces takes an integer chosen among constants for a double where one use of it is one, as before: `n = if c { 1 } else { 3 }; b[1] := n; n + 1` was refused, n a number of N (TestAChosenIntegerIsOneBesideADouble).
var PlantChosenIsItsPlaces bool

// chosenInts is the integers that an `if` or a loop made: what every way there gives is an integer, a constant among them. A constant alone is not in it, a literal of whatever kind its place is; one that was chosen is a value of the
// program's, which has one kind wherever it goes. It is the greatest set closed so: what flows from anything else is taken out until none is.
func chosenInts(tg *emit.Target, f *Func, decl map[V]string) map[V]bool {
	ints, made := map[V]bool{}, map[V][]V{}
	of := func(ty string) bool {
		_, _, ok := core.IntRangeBig(ty)
		return ok || ty == "int"
	}
	for _, p := range f.Params {
		ints[p] = of(f.Types[p])
	}
	from := func(res []V, exits ...[]V) {
		for _, e := range exits {
			for j, a := range e {
				if j < len(res) {
					made[res[j]] = append(made[res[j]], a)
				}
			}
		}
	}
	f.Walk(func(r *Region) {
		for _, pi := range r.Pis {
			from([]V{pi.V}, []V{pi.Of})
		}
		for i := range r.Stmts {
			s := &r.Stmts[i]
			switch {
			case s.Op == OConst:
				ints[s.Res[0]] = s.Lit.Kind == core.KInt
			case s.Op == OIf:
				for _, sub := range s.Sub {
					from(s.Res, exitsOf(sub, TYield)...)
				}
			case s.Op == OLoop:
				from(s.Sub[0].Params, s.Args)
				from(s.Sub[0].Params, exitsOf(s.Sub[0], TContinue)...)
				from(s.Res, exitsOf(s.Sub[0], TBreak)...)
			case s.Op == OThe && s.Type == "":
				from(s.Res, s.Args)
			default:
				for _, v := range s.Res {
					ints[v] = of(decl[v]) || s.Op == OLen || s.Op == OThe && of(s.Type) || s.Op == ORound && roundsToZ(s.Type)
				}
			}
		}
	})
	out := map[V]bool{}
	for v := range made {
		out[v] = true
	}
	for changed := true; changed; {
		changed = false
		for v := range out {
			for _, a := range made[v] {
				if !ints[a] && !out[a] {
					delete(out, v)
					changed = true
					break
				}
			}
		}
	}
	return out
}

// roundsToZ reports a rounding's set inside ℤ: a range, or `int` itself.
func roundsToZ(ty string) bool {
	if _, _, ok := core.IntRangeBig(ty); ok {
		return true
	}
	return ty == "int"
}

// PlantTableFieldWide leaves a table field's copy untyped by its field, so
// the copy is laid out as its numbers ask: small ones of C's ints as bytes, which C reads four to a number (TestATableFieldIsCopiedWithItsStruct).
var PlantTableFieldWide bool

// PartsOf says the set leaf Lit of a struct cell of f holds, read off the statement that made the cell's reference: the cells are found once. Found again at each, by a walk of the function, they were an eighth of a game's compile (takenways-2026-12-29).
func PartsOf(tg *emit.Target, f *Func) func(s *Stmt) string {
	var of map[V]string
	return func(s *Stmt) string {
		if of == nil {
			of = map[V]string{}
			structCells(tg, f, func(v V, ty string) { of[v] = ty })
		}
		return partOf(tg, of[s.Args[0]], s)
	}
}

func partOf(tg *emit.Target, st string, s *Stmt) string {
	if st == "" || s.Lit == nil {
		return ""
	}
	_, rec, _ := tg.CStruct(st)
	ts := tg.StoredLeaves(rec)
	if j := int(s.Lit.Int); j >= 0 && j < len(ts) {
		return core.CLeafType(ts[j])
	}
	return ""
}

// structCells says each struct cell of f, and its struct: in any region of f, a branch's arms among them (Func.Walk). A walk that followed statements' regions only lost the leaves' sets of a struct cell made in an arm, a `case` on
// CreateWindowExA's Option (ADR 0146), and status-win's cpMax − start was refused (handle-2026-11-20).
func structCells(tg *emit.Target, f *Func, say func(v V, ty string)) {
	visit := func(r *Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if (s.Op == OCellRef || s.Op == OCellFresh) && len(s.Res) == 1 && s.Type != "" {
				if _, _, ok := tg.CStruct(s.Type); !ok {
					continue
				}
				say(s.Res[0], s.Type)
			}
		}
	}
	if PlantStructCellArmsUnread {
		var walk func(r *Region)
		walk = func(r *Region) {
			visit(r)
			for i := range r.Stmts {
				for _, sub := range r.Stmts[i].Sub {
					walk(sub)
				}
			}
		}
		walk(f.Body)
		return
	}
	f.Walk(visit)
}

// PlantStructCellArmsUnread finds a struct cell by the walk first built, which
// does not enter a branch's arms (TestAStructCellInAnArmKeepsItsLeaves).
var PlantStructCellArmsUnread bool

// PlantSlotsUntyped types a map's value by its first slot alone, so a map of
// products is typed a map of one: the verifier's W4 must refuse its reads
// and inserts (TestAProductIsAMapsValue).
var PlantSlotsUntyped bool

// PlantUClassWord leaves a table class whose hull lies in U past S at the
// word's element (Theorem D′'s third item as it was), and Go refuses the
// `uint64` its elements are held in, stored into an `[]int`.
var PlantUClassWord bool
