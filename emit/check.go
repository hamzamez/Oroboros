package emit

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strings"

	"oroboros/core"
)

// The type checker, specified in docs/spec/types.md.
//
// It runs on the RESIDUAL, before emission. That is the cheap place: reduction
// has already specialised every generic definition and every backend refuses an
// escaping closure, so the term is monomorphic, first-order and closed. No type
// schemes, no generalisation, no unification beyond the trivial.
//
// It is not a backend. `targets/js.oro` declares argument types it never uses,
// and said why: "they document the primitive and a future checker could use
// them regardless of target". That is what lets one checker serve three targets
// — including the one that would otherwise catch nothing at all, and which today
// compiles `(f64.add "hello" 1.0)` into a program that prints `hello1`.

type checker struct {
	tails []*productTails // the producers being walked (componentTypes); nil for a walk that is none of their tails
	tgt   *Target
	types map[string]string // name -> the type demanded of it
	// widened is set when an `again` passed a value larger than its loop
	// variable's type, which then takes the join (iterate).
	widened bool
	// nums, when not nil, collects every name a binder or a demand gives sort N
	// (NumNames): the names the refinement layer's ℤ must not reason about.
	nums map[string]bool
	// maybe caches maybeNum on an application, so the test is linear in the
	// term however deep its arithmetic nests.
	maybe map[*core.Term]bool
	// cbuf, when not nil, collects each call of a C declaration whose C-string
	// argument is a byte table, by the arguments' mask, keyed by the call's head:
	// opening a binder copies the applications under it and keeps each name's
	// node, so the head is what the residual and the walk share (CStringBuffers,
	// ADR 0168)
	cbuf map[*core.Term]uint
}

// bind gives a binder's names their types for the walk of ITS body, and returns
// what puts the previous entries back.
//
// `types` is keyed by name, so without this a binder's type outlived its body:
// a later binder with the same hint — a sibling, or one the reducer made while
// let-binding an argument — found the stale entry and was checked against it.
// Every program that read bytes got away with it, because every leaked type was
// `int` and happened to be right; the first program to pass a STRING table read
// into an impure host call was told "s is int, but string is required"
// (tally-2026-09-11). An unknown type CLEARS the name rather than leaving the old
// entry, so inference starts fresh instead of reading a stranger's demand.
func (c *checker) bind(names, tys []string) func() {
	type prev struct {
		ty string
		ok bool
	}
	old := make([]prev, len(names))
	for i, n := range names {
		ty, ok := c.types[n]
		old[i] = prev{ty, ok}
		if c.nums != nil && isNSorted(c.tgt, tys[i]) {
			c.nums[n] = true
		}
		if tys[i] == "" {
			delete(c.types, n)
		} else {
			c.types[n] = tys[i]
		}
	}
	return func() {
		for i := len(names) - 1; i >= 0; i-- {
			if old[i].ok {
				c.types[names[i]] = old[i].ty
			} else {
				delete(c.types, names[i])
			}
		}
	}
}

// Check verifies a residual against the target's declared types. It reports the
// first conflict, naming both demands.
func Check(tgt *Target, what string, t *core.Term) error {
	c := &checker{tgt: tgt, types: map[string]string{}}
	// Two passes: the first learns parameter types from use, the second checks
	// with everything known. Without this a conflict is reported or missed
	// depending on the order the term happens to be written in.
	_, _ = c.walk(t, "")
	c.maybe = nil // the second pass knows more names' types (maybeNum)
	if _, err := c.walk(t, ""); err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	return nil
}

// claimAtName is a call's claim as the checker reads it, (#claim-at "S" a "def"
// "i") (TypingMarksAsLets): the checker's alone, made just before it runs.
const claimAtName = "#claim-at"

// PlantArgumentErrorBare reports what is wrong inside a call's argument with no call
// (TestAnArgumentsErrorIsItsCalls).
var PlantArgumentErrorBare bool

// ClaimAtError is a call's sort claim refused at the call (ADR 0154): in
// argument i of the definition, its argument not in its parameter's set.
type ClaimAtError struct{ Err error }

func (e *ClaimAtError) Error() string { return e.Err.Error() }
func (e *ClaimAtError) Unwrap() error { return e.Err }

// walk checks a term and returns its type, or "" for unknown.
func (c *checker) walk(t *core.Term, want string) (string, error) {
	// A PROVEN FACT KEPT ON A VALUE (core.ProvenFactDef) is logic, decided and
	// never run (ADR 0049): its type is its body's, and its formula is no term
	// the checker types. Typed, `path(k) <= 255` unified a C-string buffer's
	// elements with an unranged int, and ADR 0168's variant was not chosen.
	// An obligation's mark is its value too, and its formula is decided elsewhere: unread, a value under a
	// `where` had no type, and a C string's buffer was taken for a string (the document module, 2026-12-01).
	if core.IsProvenFact(t) && !core.IsProvenInvariant(t) || core.IsRequireWhere(t) && !PlantMarkUntyped {
		return c.walk(t.Kids[3], want)
	}
	switch t.Kind {
	case core.KInt:
		// AN INTEGER LITERAL IS DECLARED AT ℤ AND SO AT N (numbers.md §1), and
		// where a double is wanted it is the double it is, which the IR decides
		// (ir/doubles.go, literals).
		if c.tgt.ValueType(want) == core.F64Name {
			return want, nil
		}
		return "int", c.agree("an integer literal", "int", want)
	case core.KDec:
		// A NUMERAL IS TYPED AS THE DOUBLE IT WAS BEFORE N, and the double and
		// N agree in both directions here (agree): only the IR's typing tells a
		// numeral (`#dec`, typing.go) from a host's double, and it refuses a
		// real mix. NumNames marks a name bound to a numeral N's.
		return "f64", c.agree("a float literal", "f64", want)
	case core.KBool:
		return "bool", c.agree("a boolean literal", "bool", want)
	case core.KStr:
		return "string", c.agree("a string literal", "string", want)

	case core.KName:
		// THE UNCONSTRAINED VALUE, a constructor's unselected slot, is a value
		// of every type, ∀α. α (ADR 0042, Theorem R): like abandon's 0 it
		// agrees with every demand, and learns nothing. Taken for a name, it
		// took its first demand's type for every later slot of the program.
		if t.Name == core.AnyName {
			return "", nil
		}
		got := c.types[t.Name]
		if got == bottom {
			return "", nil
		}
		if got == "" {
			// THE INFERENCE HALF: an unknown name takes the demanded type, which
			// is sound only where nothing else may stand there. A demand with a
			// type below it (an interface, or the empty interface every
			// one-value type enters, types.md §3.3) says nothing about the
			// name's own type, so nothing is learned.
			if want != "" && want != "any" && !c.tgt.HasSubtypes(c.tgt.ValueType(want)) {
				c.types[t.Name] = want
				if c.nums != nil && isNSorted(c.tgt, want) {
					c.nums[t.Name] = true
				}
			}
			return want, nil
		}
		return got, c.agree(core.ShowName(t.Name), got, want)

	case core.KFn:
		// THE UNIT IS 1's ONE VALUE, the empty tuple λk. k (data.md §3.6): its
		// type is the terminal object, which no other sort's demand agrees
		// with. Typed unknown, it agreed with every demand, so a one-armed
		// `if c { 1 }`, `if c {1} else {()}`, joined to Int and returned 0
		// (book finding 19), and a body `()` passed a declared Int.
		if !PlantUnitUnknown && len(t.Params) == 1 {
			if b := t.Body(); b.Kind == core.KApp && len(b.Kids) == 1 && b.Kids[0].Kind == core.KName && b.Kids[0].Name == t.Params[0] {
				return core.UnitType, c.agree("the unit ()", core.UnitType, want)
			}
		}
		// a tail of the producer componentTypes walks
		if n := len(c.tails); n > 0 && c.tails[n-1] != nil && len(t.Params) == 1 && core.IsTupleBinder(t.Params[0]) {
			return "", c.tailTypes(t, c.tails[n-1])
		}
		// Walk the body. The top-level term of every residual is an
		// abstraction, so skipping these checked nothing at all — which is
		// what the first run of this checker did.
		//
		// A λ in ARGUMENT position is a different thing: either a structural
		// primitive's step function, handled below, or an escaping closure the
		// emitter refuses for a better reason than a type error.
		return c.walk(t.Body(), want)
	}

	op := t.Op()
	if op.Kind != core.KName {
		// A HOST CALL WITH SEVERAL RESULTS, under its eliminator. The operator
		// is legitimately not a name here, and skipping it meant the ARGUMENTS
		// of every such call went unchecked — which is precisely the job
		// types.md says this checker exists to do, since on JavaScript nothing
		// else would. `(os.ReadFile 42)` was caught by the Go compiler and
		// would not have been caught at all on a target that types everything
		// `any`.
		if p, as, k, ok := multiPrimCall(c.tgt, t); ok {
			res, err := c.callArgs(p, as)
			if err != nil {
				return "", err
			}
			// The continuation's parameters are the declared results, and the
			// whole term has the type of its body.
			body, raw, _ := openFresh(k, map[string]bool{},
				func(s string) string { return s })
			defer c.bind(raw, res[:len(raw)])()
			return c.walk(body, want)
		}
		// A TUPLE FROM A LOOP OR A SCOPE, under its eliminator (prodresult.go,
		// tables.md §2.5). Each projection Pⱼ is walked: it is the producer with
		// its tails replaced by their j-th components, so walking it checks the
		// whole producer and types component j, and its type is xⱼ's. Walking the
		// producer itself would check nothing past its tails, whose operator `#k`
		// is no primitive.
		if prod, k, ok := tupleElim(c.tgt, t); ok {
			if got, ok := c.componentTypes(prod, len(k.Params)); ok {
				body, raw, _ := openFresh(k, map[string]bool{}, func(s string) string { return s })
				defer c.bind(raw, got)()
				return c.walk(body, want)
			}
			tys := make([]string, len(k.Params))
			for j, pj := range projections(c.tgt, prod, len(k.Params)) {
				ty, err := c.walk(pj, "")
				if err != nil {
					return "", err
				}
				if ty == "" && unselected(c.tgt, pj, false) {
					// a component no tail selects: xⱼ is never the value an
					// arm reads, and has every type
					ty = bottom
				}
				tys[j] = ty
			}
			body, raw, _ := openFresh(k, map[string]bool{}, func(s string) string { return s })
			defer c.bind(raw, tys)()
			return c.walk(body, want)
		}
		// A `case` ON A VALUE THAT IS NO VARIANT: (e (fn (#t #p) …)) applies e,
		// the sum being its own eliminator, to a tag and a payload, and a
		// scalar or a host's value has neither (x.null() where an Option is
		// wanted, ADR 0146)
		if err := c.caseOnNoVariant(op, t); err != nil {
			return "", err
		}
		return "", nil // the emitter reports this better than the checker can
	}
	// A CALL'S CLAIM ON ITS ARGUMENT (ADR 0154), (#claim-at "S" a "def" "i"),
	// a call's typing mark as TypingMarksAsLets reads it: f(a) owes a ∈ S at the call, so
	// what is wrong inside a is that call's argument's, as its type's not being S is
	// (ADR 0195), and the refusal is reported there, where ADR 0028 puts the obligation.
	if op.Name == claimAtName && len(t.Args()) == 4 && t.Args()[0].Kind == core.KStr && t.Args()[2].Kind == core.KStr {
		as := t.Args()
		// DECIDED AS THE ASCRIPTION IT IS, a walked against S, so a literal takes
		// the sort demanded of it as it does anywhere (a table of string literals
		// is a table of the host's strings); the message is a's own type against S
		if _, err := c.walk(as[1], as[0].Str); err == nil {
			return as[0].Str, nil
		}
		at := func(err error) error {
			return atCall(t, err)
		}
		got, err := c.walk(as[1], "")
		if err != nil {
			if PlantArgumentErrorBare {
				return "", err
			}
			return "", at(err)
		}
		// A LIVE BUFFER IS THE ARRAY IT IS AT THE CALL (ADR 0069): an observer
		// reads its contents, a table, so Array(V)'s claim is its element's.
		if core.IsBuffer(got) && strings.HasPrefix(as[0].Str, "array ") {
			got = "array " + core.BufferElem(got)
		}
		if err := c.agree(core.ShowTerm(as[1]), got, as[0].Str); err != nil {
			return "", at(err)
		}
		return as[0].Str, nil
	}
	// A ROUNDING (ADR 0086, numbers.md §3): its term is checked, a real
	// quotient's operands as N's, and its sort is ℤ's onto a set of integers
	// and N's onto any other.
	if op.Name == core.RoundName && (len(t.Args()) == 3 || len(t.Args()) == 4) && t.Args()[0].Kind == core.KStr {
		e := t.Args()[1]
		operands := []*core.Term{e}
		if e.Kind == core.KApp && e.Kids[0].Kind == core.KName && e.Kids[0].Name == core.QuoName && len(e.Kids) == 3 {
			operands = e.Kids[1:]
		}
		var opTy string
		for _, a := range operands {
			if ty, err := c.walk(a, ""); err != nil {
				return "", fmt.Errorf("in a rounding: %w", err)
			} else if ty != "" && !numeric(c.tgt, ty) && c.tgt.ValueType(ty) != "f64" && !(a.Kind == core.KDec) {
				return "", fmt.Errorf("in a rounding: %s is %s, not a number", core.ShowTerm(a), core.ShowSet(ty))
			} else {
				opTy = ty
			}
		}
		// A ROUNDING THE SCOPE WROTE IS THE IDENTITY ON AN INTEGER (numbers.md
		// §3): the scope rounds N's operations, and ℤ's are exact.
		if len(t.Args()) == 4 && len(operands) == 1 && e.Kind != core.KDec && opTy != "" &&
			numeric(c.tgt, opTy) && c.tgt.ValueType(opTy) != core.NumType {
			return opTy, c.agree("an integer", opTy, want)
		}
		res := core.NumType
		switch set := t.Args()[0].Str; {
		case set == "int" || c.tgt.ValueType(set) == "int" || core.UnboundedRange(set):
			res = "int"
		case core.IsF64Set(set):
			// ONTO F64 the value is an element of F64, which a double holds
			// (numbers.md §5): the sort is N's, and the checker's type for
			// F64's elements is the double's.
			res = core.F64Name
		}
		return res, c.agree("a rounding", res, want)
	}
	// ÷ IS N'S AT EVERY OPERAND (ADR 0188): ℤ has no quotient of its own, so 6 ÷ 2
	// is the number 3 at sort N.
	if op.Name == core.QuoName && len(t.Args()) == 2 {
		for i, a := range t.Args() {
			ty, err := c.walk(a, "")
			if err != nil {
				return "", err
			}
			if ty != "" && !numeric(c.tgt, ty) && c.tgt.ValueType(ty) != "f64" && a.Kind != core.KDec {
				return "", fmt.Errorf("in argument %d of ÷: %s is %s, and ÷ is N's (ADR 0188)",
					i+1, core.ShowTerm(a), core.ShowSet(ty))
			}
		}
		return core.NumType, c.agree("÷", core.NumType, want)
	}
	// N'S ARITHMETIC (ADR 0086, numbers.md §1): the language's +, −, ·, order and
	// equality are N's when an operand is a number of N or a numeral, and an
	// integer operand is N's too, ℤ ≤ N. Otherwise they are ℤ's, as declared.
	if numberOps[op.Name] && c.maybeNum(t) {
		var tys []string
		isNum := false
		for _, a := range t.Args() {
			ty, err := c.walk(a, "")
			if err != nil {
				return "", err
			}
			if ty == core.NumType || c.tgt.ValueType(ty) == core.NumType || a.Kind == core.KDec {
				isNum = true
			}
			// A NAME TYPED AS THE DOUBLE may be a numeral's (`sum = 0.0`): the
			// operation is N's here, and the IR refuses it if the double is a host's.
			if c.tgt.ValueType(ty) == "f64" {
				isNum = true
			}
			tys = append(tys, ty)
		}
		if isNum {
			for i, ty := range tys {
				if ty != "" && !numeric(c.tgt, ty) && c.tgt.ValueType(ty) != "f64" && t.Args()[i].Kind != core.KDec {
					return "", fmt.Errorf("in argument %d of %s: %s is %s, and the operation is N's "+
						"(ADR 0086)", i+1, core.ShowName(spelled(op.Name)), core.ShowTerm(t.Args()[i]), core.ShowSet(ty))
				}
			}
			res := core.NumType
			if op.Name != "+" && op.Name != "-" && op.Name != "*" {
				res = "bool"
			}
			return res, c.agree(core.ShowName(op.Name), res, want)
		}
	}
	p, ok := c.tgt.Prims[op.Name]
	if !ok {
		// AN APPLICATION OF A TABLE IS A READ, (a i) : σ (types.md §3.1).
		if ty, bound := c.types[op.Name]; bound && len(t.Args()) == 1 {
			if e, table := c.tgt.tableElem(ty); table {
				return c.read(op.Name, e, t.Args()[0], want)
			}
			// and text is no table: s[i] is no read (book finding 1)
			if isText(c.tgt, ty) && !PlantStringIsTable {
				return "", textIsNoTable("indexing, " + core.ShowName(op.Name) + "[…],")
			}
			if err := c.caseOnNoVariant(op, t); err != nil {
				return "", err
			}
		}
		return "", nil // not a primitive, so no signature fixes the type
	}
	args := t.Args()

	switch p.Kind {
	case "loop":
		return c.loop(args, want)
	case "loop2":
		return c.loop2(args, want)
	case "cond":
		return c.cond(args, want)
	case "iterate":
		return c.iterate(args, want)
	case "let":
		return c.let(args, want)
	case "build":
		return c.build(args, want)
	case "array", "table", "table-alloc", "table-build", "table-set",
		"map", "map-build", "map-insert", "map-keys", "len":
		if ty, handled, err := c.tableForm(p.Kind, args, want); handled {
			return ty, err
		}
	case "cell-ref", "cell-get":
		// A STRUCT'S CELL (llvm.md §6b): (#ref "S" v…) : cell S, its leaves
		// checked against S's leaves' sets, and (#deref r j) : S's leaf j.
		if p.Kind == "cell-ref" && len(args) == 2 && args[0].Kind == core.KStr {
			// A SCALAR'S CELL OF A RANGE, (#ref "T" v): a fresh copy of v, claimed
			// in T (core/outcell.go), the cell the host wants.
			if _, _, isRange := core.IntRangeBig(args[0].Str); isRange {
				if _, err := c.walk(args[1], ""); err != nil {
					return "", err
				}
				res := "cell " + args[0].Str
				return res, c.agree(core.ShowName(op.Name), res, want)
			}
		}
		if p.Kind == "cell-ref" && len(args) >= 2 && args[0].Kind == core.KStr {
			_, rec, ok := c.tgt.CStruct(args[0].Str)
			if !ok {
				return "", fmt.Errorf("a struct cell of %s, which has no C layout", core.ShowSet(args[0].Str))
			}
			st := args[0].Str
			ts := core.RecordLeafTypes(rec)
			if len(ts) != len(args)-1 {
				return "", fmt.Errorf("a struct cell of %s written with %d values, and it has %d leaves",
					core.ShowSet(st), len(args)-1, len(ts))
			}
			for i, a := range args[1:] {
				if _, err := c.walk(a, ""); err != nil {
					return "", err
				}
				_ = ts[i]
			}
			res := "cell " + st
			return res, c.agree(core.ShowName(op.Name), res, want)
		}
		if p.Kind == "cell-get" && len(args) == 2 && args[1].Kind == core.KInt {
			ty, err := c.walk(args[0], "")
			if err != nil {
				return "", err
			}
			_, rec, _ := c.tgt.CStruct(core.CellElem(ty))
			ts := core.RecordLeafTypes(rec)
			if j := int(args[1].Int); j >= 0 && j < len(ts) {
				lt := core.CLeafType(ts[j])
				return lt, c.agree(core.ShowName(op.Name), lt, want)
			}
			return "", nil
		}
		// A CELL A HOST WRITES (spec/local.md §5): (#ref v) : cell T for
		// v : T, and (#deref r) : T for r : cell T.
		if len(args) == 1 {
			ty, err := c.walk(args[0], "")
			if err != nil {
				return "", err
			}
			res := ""
			switch {
			case p.Kind == "cell-ref" && ty != "":
				res = "cell " + c.tgt.ValueType(ty)
			case p.Kind == "cell-get":
				res = core.CellElem(ty)
			}
			if res == "" {
				return "", nil
			}
			return res, c.agree(core.ShowName(op.Name), res, want)
		}
	case "cell-set":
		// A WRITE THROUGH A REFERENCE (ADR 0143): (#store-ref r v), v of the
		// cell's element, its value the unit
		if len(args) == 2 {
			ty, err := c.walk(args[0], "")
			if err != nil {
				return "", err
			}
			if _, err := c.walk(args[1], core.CellElem(ty)); err != nil {
				return "", err
			}
			return core.UnitType, c.agree(core.ShowName(op.Name), core.UnitType, want)
		}
	case "cell-fresh":
		if len(args) == 1 && args[0].Kind == core.KStr {
			// `out S` names S as written; a target's manifest set is its
			// definition (ADR 0112: kernel32's DWORD is 0..2^32-1).
			// a C type with a layout keeps its name, as a cell's element (llvm.md §6b)
			res := c.tgt.UnfoldType("", "cell "+args[0].Str)
			return res, c.agree(core.ShowName(op.Name), res, want)
		}
	case "ascribe":
		// `(the T e)` says e is in T (core.AscribeName): e is checked against
		// T, and the term has type T. Typed as unknown, a declared result of ℤ
		// agreed with a target that cannot hold ℤ at all.
		if len(args) == 2 && args[0].Kind == core.KStr {
			ty := args[0].Str
			if _, err := c.walk(args[1], ty); err != nil {
				return "", err
			}
			return ty, c.agree(core.ShowName(op.Name), ty, want)
		}
	}

	// AN ORDINARY PRIMITIVE TAKES EXACTLY ITS DECLARED ARGUMENTS. An extra one had
	// no declared type, so it was walked against nothing and then DROPPED by the
	// template, which fills only its own holes: `(fmt.Println a b c d)` against
	// `(sig Println (any) any)` emitted `fmt.Println(a)` — a program printing less
	// than it says, found by math/bits' acceptance program (mathbits-2026-09-23).
	// A missing one leaves a hole the template fills with a cycled operand.
	if len(p.Args) > 0 && len(args) != len(p.Args) {
		return "", fmt.Errorf("%s takes %d argument(s), given %d; a primitive is applied to "+
			"exactly what it declares (an extra argument would be dropped by its template)",
			core.ShowName(spelled(op.Name)), len(p.Args), len(args))
	}
	// A HANDLE'S EQUALITY IS ITS KIND'S (ADR 0146 item 2, hamza: "a"): h == g
	// between two handles of one kind, a host pointer type, is a Bool; two
	// kinds, or a kind and an integer, are refused below, as `==` is integer
	// equality everywhere else.
	if op.Name == "=" && len(args) == 2 && !PlantHandleEqualityRefused {
		ta, _ := c.walk(args[0], "")
		tb, _ := c.walk(args[1], "")
		if ta != "" && ta == tb && c.tgt.HandleKind(ta) {
			return "bool", c.agree("`==` between two handles", "bool", want)
		}
		// EQUALITY IS THE DIAGONAL (ADR 0186): Δ_S at every first-order sort,
		// defined by the sort's construction, a function excepted, where it
		// is extensional and undecidable. A product never reaches here: the
		// reducer takes it apart into its components' equalities.
		for i, a := range args {
			if a.Kind == core.KFn && !isProductTerm(a) {
				return "", fmt.Errorf("in argument %d of `==`: %s is a function, and equality of functions is "+
					"extensional, f = g iff f(x) = g(x) for every x, which no procedure decides (Rice): "+
					"`==` is the diagonal of every first-order sort, and a function's is not computable",
					i+1, core.ShowTerm(a))
			}
		}
		// TWO PRODUCTS: Δ componentwise, typed so where the reducer has not
		// taken them apart, a typing mark's copy of the argument (ADR 0154)
		if isProductTerm(args[0]) && isProductTerm(args[1]) && !PlantDiagonalRefused {
			xs, ys := args[0].Body().Args(), args[1].Body().Args()
			if len(xs) != len(ys) {
				return "", fmt.Errorf("`==` between a %d-tuple and a %d-tuple: Δ_S is a relation on one sort S, "+
					"and these are two (ADR 0186)", len(xs), len(ys))
			}
			for j := range xs {
				if _, err := c.walk(core.App(core.Name("="), xs[j], ys[j]), "bool"); err != nil {
					return "", fmt.Errorf("in component %d of `==`: %w", j+1, err)
				}
			}
			return "bool", c.agree("`==`", "bool", want)
		}
		if !PlantDiagonalRefused {
			if s, ok := c.diagonalSort(ta, tb); ok {
				return "bool", c.agree("`==`", "bool", want)
			} else if s != "" {
				return "", fmt.Errorf("`==` between %s and %s: %s", core.ShowTerm(args[0]), core.ShowTerm(args[1]), s)
			}
		}
		if c.tgt.HandleKind(ta) || c.tgt.HandleKind(tb) {
			return "", fmt.Errorf("`==` between %s and %s: a handle's one operation is equality with a "+
				"handle of its own kind, and %s is %s and %s is %s (ADR 0146)",
				core.ShowTerm(args[0]), core.ShowTerm(args[1]), core.ShowTerm(args[0]), core.ShowSet(ta), core.ShowTerm(args[1]), core.ShowSet(tb))
		}
	}
	// An ordinary primitive: demand each declared argument type.
	for i, a := range args {
		d := ""
		if i < len(p.Args) {
			d = p.Args[i]
		}
		// AN OBSERVER'S TABLE PARAMETER TAKES A LIVE BUFFER as the frozen array
		// it would be at the call (ADR 0069, observer.go): Buffer(V) meets
		// Array(V), element for element. Only a NAME is asked first, which is the
		// only form a live buffer takes in a residual; anything else is walked
		// against its declaration once, as before.
		if c.tgt.observes(p, i) && a.Kind == core.KName {
			if got, err := c.walk(a, ""); err == nil && core.IsBuffer(got) {
				if err := c.agree(core.ShowTerm(a), "array "+core.BufferElem(got), d); err != nil {
					return "", fmt.Errorf("in argument %d of %s: %w", i+1, core.ShowName(spelled(op.Name)), err)
				}
				continue
			}
		}
		// A PRODUCT AT `==` AGAINST ONE VALUE (two products are their
		// components' equalities, above): two sorts, said so, where the walk let
		// a λ through and the lowering refused it in its own words
		// (book-2026-11-20)
		if op.Name == "=" && isProductTerm(a) && !PlantProductEqualityUnsaid {
			return "", fmt.Errorf("in argument %d of `==`: %s is a tuple or a record, several values, and the "+
				"other side is one value: Δ_S is a relation on one sort S (ADR 0186)", i+1, core.ShowTerm(a))
		}
		// A BUFFER HOLDING A C STRING AT A C-STRING PARAMETER (ADR 0168): the
		// call is the declaration's buffer variant, which CStringBuffers puts at
		// its head; here it is only found
		if c.cbuf != nil && d == "string" && c.tgt.cstrParam(op.Name, i) {
			// never demanded a String here: the demand would give a name not yet
			// typed the sort this walk is finding out, and the second walk read it
			// a byte table, or a table the byte table's type agrees with (a
			// literal's, its elements' range the IR's to decide)
			if got, err := c.walk(a, ""); err == nil && core.ArrayElem(got) != "" &&
				(isByteTable(got) || c.agree(core.ShowTerm(a), got, "array int 0 255") == nil) {
				c.cbuf[op] |= 1 << uint(i)
			}
			continue
		}
		// A λ AT A CALLBACK PARAMETER IS CHECKED UNDER ITS CLAIM (ADR 0053
		// item 4, ADR 0143): its parameters are the claim's sets, assumed, and
		// its body is demanded the claim's result.
		if strings.HasPrefix(d, CallbackPrefix) && a.Kind == core.KFn {
			if err := c.callbackArg(strings.TrimPrefix(d, CallbackPrefix), a); err != nil {
				return "", fmt.Errorf("in argument %d of %s: %w", i+1, core.ShowName(spelled(op.Name)), err)
			}
			continue
		}
		if _, err := c.walk(a, d); err != nil {
			// `=` is the LANGUAGE's equality, the diagonal of every first-order
			// sort (ADR 0186), so a refusal here says which sorts are built: the
			// others are taken before this, and this is ℤ's demand
			if op.Name == "=" {
				return "", fmt.Errorf("in argument %d of `==`: %w.\n"+
					"`==` is the diagonal Δ_S of a first-order sort S (ADR 0186): built for integers, "+
					"numbers, Booleans, strings, tuples, records, variants, tables of integers, "+
					"Booleans or strings, and maps of them; a function's is undecidable", i+1, err)
			}
			return "", fmt.Errorf("in argument %d of %s: %w", i+1, core.ShowName(spelled(op.Name)), err)
		}
	}
	// ABANDON HAS NO VALUE (spec/errors.md §8): crash : E → 0, and 0 is the
	// initial object, with exactly one arrow 0 → Y into every Y. So its type is
	// the unknown, which agrees with every demand, and a conditional's other
	// branch types it.
	if c.tgt.IsBottom(op.Name) {
		return "", nil // any operation into ∅ (ADR 0090), as abandon
	}
	// A statement's value is its argument Value (target-files.md §3), except a
	// variadic one's, which is the unit: its argument 0 is the list
	// (spec/variadic.md §3).
	res := p.Result
	if p.UnitValue() || p.Unit && !PlantKeptUnitIsZero {
		res = core.UnitType
	} else if p.Kind == "stmt" && len(args) > p.Value {
		if ty, _ := c.walk(args[p.Value], ""); ty != "" {
			res = ty
		}
	}
	return res, c.agree(core.ShowName(op.Name), res, want)
}

// bottom is the type of a binder no tail gives a value: a component every tail
// fills with the unconstrained value (or leaves by a crash or a back edge).
// It agrees with every demand and learns nothing, so a conditional's other
// branch types it, as abandon's 0 is typed. A name the checker knows nothing of
// is another thing: a parameter, whose demand is its type.
const bottom = "#0"

// unselected reports whether every tail of t is the unconstrained value, a
// crash, or (inLoop) a back edge, through the forms projectTail walks.
func unselected(tg *Target, t *core.Term, inLoop bool) bool {
	if t.Kind == core.KName {
		return t.Name == core.AnyName
	}
	if t.Kind != core.KApp || len(t.Kids) == 0 {
		return false
	}
	if kk, ok := continuation(tg, t); ok {
		return unselected(tg, kk.Closed(), inLoop)
	}
	op := t.Kids[0]
	if op.Kind != core.KName {
		return false
	}
	switch {
	case op.Name == "again":
		return inLoop
	case tg.IsBottom(op.Name):
		return true
	case op.Name == core.RequireWhereName && len(t.Kids) == 4:
		return unselected(tg, t.Kids[3], inLoop)
	}
	p, known := tg.Prims[op.Name]
	if !known {
		return false
	}
	switch {
	case p.Kind == "cond" && len(t.Kids) == 4:
		return unselected(tg, t.Kids[2], inLoop) && unselected(tg, t.Kids[3], inLoop)
	case (p.Kind == "let" || p.Kind == "table-build" || p.Kind == "map-build") &&
		len(t.Kids) == 3 && t.Kids[2].Kind == core.KFn:
		return unselected(tg, t.Kids[2].Closed(), inLoop)
	case p.Kind == "iterate" && len(t.Kids) >= 3 && t.Kids[1].Kind == core.KFn:
		return unselected(tg, t.Kids[1].Closed(), true)
	}
	return false
}

// agree is the whole of conflict detection: two different CONCRETE demands on
// the same thing. Unknown agrees with everything, and `any` demands nothing.
func (c *checker) agree(what, got, want string) error {
	if compatible(c.tgt, got, want) {
		return nil
	}
	// THE ORDER OF THE NUMBERS (ADR 0086, numbers.md §1), in the direction a
	// value flows: an integer goes where a number of N is wanted (ℤ ≤ N), and
	// a number of N where the host's double is, which the IR's typing decides
	// (only it tells a numeral, which a double may hold, from a decimal, which
	// none does). Here and not in `compatible`, which is symmetric and which W5
	// reads.
	gv, wv := c.tgt.ValueType(got), c.tgt.ValueType(want)
	if (wv == core.NumType && (gv == "int" || gv == "f64" || numeric(c.tgt, got))) || (gv == core.NumType && wv == "f64") {
		return nil
	}
	// AND A DECLARED SUBSUMPTION EDGE, which is the ONE direction `compatible`
	// cannot have: it is symmetric, and `*os.File` goes where an `io.Reader` is
	// wanted while the reverse is false. `agree` is where the direction exists
	// -- `got` flows into `want` -- so this is the only site that can ask.
	//
	// The coercion is the host's and its denotation is the identity, so nothing
	// downstream of here learns that it happened (docs/interfaces.md 3).
	// ONE HOST TYPE, TWO KEYS. A type is owned by its module now, so a hand file
	// and a generated one may name the same host type differently; what they
	// realize is what they mean (Target.SameHostType).
	if c.tgt.SameHostType(c.tgt.ValueType(got), c.tgt.ValueType(want)) {
		return nil
	}
	if c.tgt.Subsumes(c.tgt.ValueType(got), c.tgt.ValueType(want)) {
		return nil
	}
	// A TABLE OF INTEGERS GOES WHERE A TABLE OF INTEGERS IS WANTED: a table's
	// set is the formula ∀k : t(k) ∈ A (ADR 0170), so Array(A) ⊆ Array(B) iff
	// A ⊆ B, an element claim the call owes and the IR decides, not a sort
	// question; the storage is the class's, Theorem D′'s (a string's bytes,
	// Array(0..255), at order.compare's Array(Int), ADR 0187)
	if ge, we := core.ArrayElem(got), core.ArrayElem(want); ge != "" && we != "" && !strings.HasPrefix(got, "buffer ") &&
		isIntSort(c.tgt, ge) && isIntSort(c.tgt, we) && c.elemWithin(ge, we) && !PlantTableInvariant {
		return nil
	}
	// THE INTEGER SORT IS ℤ (ADR 0033). The signed word and the unsigned one are
	// two realizations of integers, and which one a value is held in is a
	// representation, chosen on the IR by ρ of its interval; that a value lies
	// in U where U is declared, or in S where `int` is, is an obligation the
	// IR's facts discharge or refuse (ir.SelectWords). Here there are no facts,
	// only sorts, so the two agree.
	if isWordSort(c.tgt, got) && isWordSort(c.tgt, want) {
		return nil
	}
	// AND ABOVE THE WORD (ADR 0033, ir/big.go): that a value is held exactly is
	// a representation too, chosen on the IR by its fact, and a value held
	// exactly reaching a word position is refused there. Only the capability
	// is a fact about sorts: a target with no bignum cannot hold ℤ at all.
	if intSortsAgree(c.tgt, got, want) {
		return nil
	}
	// A RANGE WIDER THAN THE WORD gets its own message, because "but int is
	// required here" is true and explains nothing. This is the rung above the
	// host's word, and two different things can go wrong there.
	//
	// THE TARGET HAS NO BIGNUM. Then it is not the program that is wrong; it is
	// the capability model answering, exactly as JavaScript answers for the
	// CHECKED primitive it does not declare. Naming the target is the whole value
	// of the message.
	// A FINITE range is served by the fixed-limb rung on EVERY target, including
	// the one with no bignum — that is what the rung is for. ℤ needs the host's
	// own or, where the target declares the limb rung, K(ℕ*) (ADR 0099), so only
	// a target with neither is refused for its absence.
	if c.tgt.ValueType(want) == core.BigType && !c.tgt.HoldsZ() &&
		(core.UnboundedRange(want) || want == core.BigType) {
		return fmt.Errorf("%s needs arbitrary precision — %s is above the word of "+
			"target %s, %s — and the target declares none.\n"+
			"  Go has math/big, the JVM has BigInteger and V8 has BigInt, so those three "+
			"parasitize the host's own. A target without one needs a bignum WRITTEN, in "+
			"Oroboros, the way win/map is (ADR 0019, docs/unbounded-rung.md).",
			what, core.ShowSet(want), c.tgt.Name, c.tgt.Word)
	}
	// THE UNSIGNED WORD WHERE THE SIGNED ONE IS REQUIRED (ADR 0026 (10)). The
	// value is a machine word on this target — just the other one, and the two
	// agree only modulo 2^64, so the program has to say which integer it means.
	if c.tgt.ValueType(got) == core.U64Type && c.tgt.ValueType(want) == "int" {
		return fmt.Errorf("%s is %s, which is outside target %s's signed word [%d, %d] and inside "+
			"[0, 18446744073709551615], so it is held in the UNSIGNED word, not an `Int` (ADR 0026).\n"+
			"  The two realizations agree only modulo 2^64: +, − and · convert freely where the result "+
			"is proven in one of them, and nothing else does. Prove the value back inside the signed "+
			"word (narrow it, or divide it down), or declare the destination 0..2^64-1.",
			what, core.ShowSet(got), c.tgt.Name, c.tgt.Word.Lo, c.tgt.Word.Hi)
	}
	if openTable(got) {
		return fmt.Errorf("%s is a %s, but %s is required here", what, constructorWord(got), core.ShowSet(want))
	}
	return fmt.Errorf("%s is %s, but %s is required here", what, core.ShowSet(got), core.ShowSet(want))
}

func (c *checker) loop(args []*core.Term, want string) (string, error) {
	if len(args) != 3 {
		return "", nil
	}
	acc, err := c.walk(args[0], "")
	if err != nil {
		return "", err
	}
	if _, err := c.walk(args[1], "int"); err != nil {
		return "", fmt.Errorf("in a loop count: %w", err)
	}
	step := args[2]
	if step.Kind == core.KFn && len(step.Params) == 2 {
		restore := c.bind(step.Params, []string{acc, "int"})
		_, err := c.walk(step.Body(), acc)
		restore()
		if err != nil {
			return "", fmt.Errorf("in a loop body: %w", err)
		}
	}
	return acc, c.agree("a loop", acc, want)
}

func (c *checker) loop2(args []*core.Term, want string) (string, error) {
	if len(args) != 6 {
		return "", nil
	}
	for _, i := range []int{0, 1} {
		if _, err := c.walk(args[i], "f64"); err != nil {
			return "", fmt.Errorf("in a loop2 accumulator: %w", err)
		}
	}
	if _, err := c.walk(args[2], "int"); err != nil {
		return "", fmt.Errorf("in a loop2 count: %w", err)
	}
	for _, s := range []*core.Term{args[3], args[4]} {
		if s.Kind == core.KFn && len(s.Params) == 3 {
			restore := c.bind(s.Params, []string{"f64", "f64", "int"})
			_, err := c.walk(s.Body(), "f64")
			restore()
			if err != nil {
				return "", fmt.Errorf("in a loop2 step: %w", err)
			}
		}
	}
	fin := args[5]
	if fin.Kind == core.KFn && len(fin.Params) == 2 {
		defer c.bind(fin.Params, []string{"f64", "f64"})()
		return c.walk(fin.Body(), want)
	}
	return "", nil
}

// iterate checks (loop (fn (x…) body) z…) — docs/spec/iteration.md.
//
// Each loop variable takes its initial value's type; every `again` argument
// must agree with the variable it feeds; every exit clause must agree with the
// loop's own type. `loop` had NO case here at all until targets/js/ was written
// and nothing complained about a mistyped one.
func (c *checker) iterate(args []*core.Term, want string) (string, error) {
	if len(args) < 2 || args[0].Kind != core.KFn {
		return "", nil
	}
	lam := args[0]
	inits := args[1:]
	if len(lam.Params) != len(inits) {
		return "", fmt.Errorf("loop has %d variable(s) and %d initial value(s)",
			len(lam.Params), len(inits))
	}
	tys := make([]string, len(inits))
	for i, z := range inits {
		ty, err := c.walk(z, "")
		if err != nil {
			return "", fmt.Errorf("in a loop's initial value: %w", err)
		}
		tys[i] = ty
	}
	// Bound only once every initial value is walked: the inits are OUTSIDE the
	// loop's scope, and binding each variable before the next init was checked
	// let a loop variable's type leak into its sibling's initialiser.
	//
	// A LOOP VARIABLE'S TYPE IS THE JOIN OF ITS INITIAL VALUE AND EVERY VALUE
	// ITS BACK EDGES PASS, the least fixed point, as a conditional's is the
	// join of its branches (types.md §3.2) and as the IR's typing raises it:
	// a cell started with "" and written a host string is a host string
	// (spec/local.md §3, outcells-2026-10-09). The joins of one representation
	// have finite height, so the walk is repeated only while one widens.
	// One binding for the whole loop: a store solves an open element on the
	// variable's name, and the walks after it read what it solved.
	defer c.bind(lam.Params, tys)()
	var ty string
	var err error
	for round := 0; ; round++ {
		c.widened = false
		ty, err = c.loopBody(lam.Body(), lam.Params, tys, want)
		// A ROUND THAT WIDENED IS WALKED AGAIN, refused or not: an exit listed
		// before the `again` that widened its variable was checked at the old
		// sort (`i >= n -> acc` before `again(acc + x, …)`, ℤ ≤ N).
		if !c.widened || round == 8 {
			break
		}
		for i, p := range lam.Params {
			if j, ok := c.tgt.JoinSameRepr(c.types[p], tys[i]); ok {
				c.types[p] = j
			} else if j, ok := numJoin(c.tgt, c.types[p], tys[i]); ok {
				c.types[p] = j
			} else if c.types[p] == "" {
				c.types[p] = tys[i]
			}
		}
	}
	// A LOOP VARIABLE'S TYPE IS ONE THING ACROSS THE LOOP. Its open element is
	// solved by a store, and a clause chain lists its exits first, so an exit
	// returning the variable was typed before the store that solved it, and
	// the loop's value left with the element still open: a `build` filling a
	// buffer froze to `array ?`, and the table was then typed by whichever of
	// its reads the checker met first (tally, sumofsums-2026-10-06). Walking
	// the chain again, with the variables' solved types in scope, gives the
	// exits those types. Typing is idempotent, so the second walk only reads
	// what the first learned, and it runs only when the value is still open.
	if err == nil && openTable(ty) {
		ty, err = c.loopBody(lam.Body(), lam.Params, tys, want)
	}
	return ty, err
}

// callArgs checks a multi-result call's arguments against its parameters and
// gives the results its continuation binds: the declared ones, but for a
// lending variant (lend.go) whose first result, b′, is its lent buffer's last
// version, of that buffer's type, which `buffer any` neither demands nor states.
func (c *checker) callArgs(p Prim, as []*core.Term) ([]string, error) {
	res := p.Results
	for i, a := range as {
		d := ""
		if i < len(p.Args) && !(p.LendOf != "" && i == p.LendArg) {
			d = p.Args[i]
		}
		// A λ AT A CALLBACK PARAMETER IS CHECKED UNDER ITS CLAIM (ADR 0143), at
		// a call of several results as at a call of one: walked against the
		// callback type, a λ whose body is an application was refused, and one
		// whose body is a name had its claim checked by nothing (sort.Find,
		// golib-sort-2026-11-28)
		if strings.HasPrefix(d, CallbackPrefix) && a.Kind == core.KFn && !PlantMultiCallbackUnchecked {
			if err := c.callbackArg(strings.TrimPrefix(d, CallbackPrefix), a); err != nil {
				return nil, fmt.Errorf("in %s's argument %d: %w", core.ShowName(spelled(p.Name)), i+1, err)
			}
			continue
		}
		ty, err := c.walk(a, d)
		if err != nil {
			return nil, fmt.Errorf("in %s's argument %d: %w", core.ShowName(spelled(p.Name)), i+1, err)
		}
		if p.LendOf != "" && i == p.LendArg && len(res) > 0 && ty != "" {
			res = append([]string{ty}, res[1:]...)
		}
	}
	return res, nil
}

// loopBody walks the clause chain: `again` leaves check their arguments, other
// leaves are the loop's value.
//
// A BINDING WRAPS A CLAUSE BODY, with one name or several (ADR 0015, ADR 0027),
// and the clause chain goes on inside it. Before the two cases below, a `let`
// sent its body to `walk`, where `again` is no primitive — so every `again`
// under a `let` had its arguments go unchecked — and a host call's continuation
// could not hold an `again` at all.
func (c *checker) loopBody(t *core.Term, params, tys []string, want string) (string, error) {
	if p, as, k, ok := multiPrimCall(c.tgt, t); ok {
		res, err := c.callArgs(p, as)
		if err != nil {
			return "", err
		}
		body, raw, _ := openFresh(k, map[string]bool{}, func(s string) string { return s })
		defer c.bind(raw, res[:len(raw)])()
		return c.loopBody(body, params, tys, want)
	}
	// A TUPLE PATTERN OVER A LOOP WHOSE BODY JUMPS OUT (ADR 0139): the loop is
	// checked as a value, its components bound unknown (learned from use), and
	// the clause chain goes on in the body, so its `again`s are checked as the
	// enclosing loop's.
	if k, ok := joinLet(c.tgt, t); ok {
		c.tails = append(c.tails, nil)
		_, err := c.walk(t.Kids[0], "")
		c.tails = c.tails[:len(c.tails)-1]
		if err != nil {
			return "", err
		}
		body, raw, _ := openFresh(k, map[string]bool{}, func(s string) string { return s })
		defer c.bind(raw, make([]string, len(raw)))()
		return c.loopBody(body, params, tys, want)
	}
	if t.Kind == core.KApp && t.Op().Kind == core.KName {
		if p, ok := c.tgt.Prims[t.Op().Name]; ok && p.Kind == "let" && len(t.Args()) == 2 {
			if k := t.Args()[1]; k.Kind == core.KFn && len(k.Params) == 1 {
				v, err := c.walk(t.Args()[0], "")
				if err != nil {
					return "", err
				}
				body, raw, _ := openFresh(k, map[string]bool{}, func(s string) string { return s })
				defer c.bind(raw, []string{v})()
				return c.loopBody(body, params, tys, want)
			}
		}
		if t.Op().Name == "again" {
			as := t.Args()
			if len(as) != len(params) {
				return "", fmt.Errorf("again takes %d argument(s), given %d", len(params), len(as))
			}
			for i, a := range as {
				if got, err := c.walk(a, ""); err == nil && got != "" {
					if j, ok := c.tgt.JoinSameRepr(tys[i], got); ok && j != tys[i] {
						tys[i], c.widened = j, true
					} else if j, ok := numJoin(c.tgt, tys[i], got); ok && j != tys[i] {
						// bound now: an exit after this `again` reads the
						// variable at its joined sort in this same round
						tys[i], c.widened = j, true
						c.types[params[i]] = j
						c.maybe = nil // its answers read the old sort
					}
				}
				if _, err := c.walk(a, tys[i]); err != nil {
					return "", fmt.Errorf("in again's argument %d: %w", i+1, err)
				}
			}
			return "", nil // not a value
		}
		if p, ok := c.tgt.Prims[t.Op().Name]; ok && p.Kind == "cond" && len(t.Args()) == 3 {
			if _, err := c.walk(t.Args()[0], "bool"); err != nil {
				return "", fmt.Errorf("in a loop's guard: %w", err)
			}
			// BOTH ARMS ARE WALKED BEFORE EITHER'S REFUSAL IS REPORTED: an
			// `again` in the second may widen a variable the first returns,
			// and iterate walks the chain again when one did.
			a, errA := c.loopBody(t.Args()[1], params, tys, want)
			b, errB := c.loopBody(t.Args()[2], params, tys, want)
			if errA != nil {
				return "", errA
			}
			if errB != nil {
				return "", errB
			}
			// Same rule as `cond`: `any` demands nothing, so a host that
			// declares everything `any` does not turn a loop with one known
			// exit into a type error (json-2026-08-26).
			if !compatible(c.tgt, a, b) {
				return "", fmt.Errorf("a loop's exits are %s and %s", core.ShowSet(a), core.ShowSet(b))
			}
			return joinOf(a, b), nil
		}
	}
	return c.walk(t, want)
}

func (c *checker) cond(args []*core.Term, want string) (string, error) {
	if len(args) != 3 {
		return "", nil
	}
	if _, err := c.walk(args[0], "bool"); err != nil {
		return "", fmt.Errorf("in a condition: %w", err)
	}
	a, err := c.walk(args[1], want)
	if err != nil {
		return "", err
	}
	b, err := c.walk(args[2], want)
	if err != nil {
		return "", err
	}
	// `any` demands nothing (§3), and that rule belongs here too. A host that
	// declares everything `any` — targets/js does, deliberately — otherwise
	// makes `(if c (js.+ sp 1) mx)` a type error against a branch the checker
	// happened to know more about. Found by the JSON tokeniser, whose depth
	// counter is exactly that shape (json-2026-08-26).
	// TWO INTEGER BRANCHES JOIN in ℤ (ADR 0033): which realization holds the
	// value is the IR's choice, and the rung above the word absorbs, so the
	// wider branch types the conditional.
	if isIntSort(c.tgt, a) && isIntSort(c.tgt, b) && !compatible(c.tgt, a, b) {
		if c.tgt.ValueType(b) == core.BigType {
			a = b
		}
		return a, c.agree("a conditional", a, want)
	}
	// N JOINS ITS SUBSORTS (ADR 0086, numJoin): a branch of N and one of ℤ or
	// of a double is N's, and one of ℤ and one of a double is the double's.
	if j, ok := numJoin(c.tgt, a, b); ok {
		return j, c.agree("a conditional", j, want)
	}
	// TWO COMPARABLE BRANCHES OF ONE REPRESENTATION JOIN AT THE LARGER
	// (types.md §3.2, Target.JoinSameRepr): by subsumption each branch has the
	// larger type, so the conditional does.
	if !compatible(c.tgt, a, b) {
		if j, ok := c.tgt.JoinSameRepr(a, b); ok {
			return j, c.agree("a conditional", j, want)
		}
		return "", fmt.Errorf("the branches of a conditional are %s and %s", core.ShowSet(a), core.ShowSet(b))
	}
	// The more informative of the two survives, so a known branch still
	// constrains what the conditional is used as.
	a = joinOf(a, b)
	return a, c.agree("a conditional", a, want)
}

// argumentOf is the call's claim that value v, bound by k, is the argument of: β binds an
// argument used more than once, or with an effect, above the claims of its call, so a claim
// stands at the head of what k's λ binds, under the call's other arguments' bindings. It is
// the claim of v's copy, and where the copy was reduced apart from v (a record taken to its
// components), the claim at v's place among them.
func argumentOf(v, k *core.Term) *core.Term {
	var claims []*core.Term
	binds := 1
	for n := 0; k != nil && k.Kind == core.KFn && len(k.Params) == 1 && n < 32; n++ {
		b := k.Body()
		if b.Kind != core.KApp || b.Op().Kind != core.KName || b.Op().Name != "let" || len(b.Args()) != 2 {
			break
		}
		x := b.Args()[0]
		if x.Kind == core.KApp && x.Op().Kind == core.KName && x.Op().Name == claimAtName && len(x.Args()) == 4 {
			claims = append(claims, x)
		} else if len(claims) == 0 {
			binds++
		} else {
			break
		}
		k = b.Args()[1]
	}
	for _, c := range claims {
		if c.Args()[1].Equal(v) {
			return c
		}
	}
	if len(claims) == binds {
		return claims[0]
	}
	return nil
}

// atCall is err as the argument's of the call claim is of: the innermost call's, where the
// argument is itself a call whose own argument it is.
func atCall(claim *core.Term, err error) error {
	var inner *ClaimAtError
	if errors.As(err, &inner) {
		return inner
	}
	def := claim.Args()[2].Str
	if d, ok := DeclaredName(def); ok {
		def = d
	}
	if strings.HasPrefix(def, core.BinderClaim) {
		return &ClaimAtError{Err: fmt.Errorf("in %s: %w", def, err)}
	}
	return &ClaimAtError{Err: fmt.Errorf("in argument %s of %s: %w", claim.Args()[3].Str, showDef(def), err)}
}

func (c *checker) let(args []*core.Term, want string) (string, error) {
	if len(args) != 2 {
		return "", nil
	}
	k := args[1]
	v, err := c.walk(args[0], "")
	if err != nil {
		if at := argumentOf(args[0], k); at != nil && !PlantArgumentErrorBare {
			return "", atCall(at, err)
		}
		return "", err
	}
	if k.Kind == core.KFn && len(k.Params) == 1 {
		defer c.bind(k.Params, []string{v})()
		return c.walk(k.Body(), want)
	}
	return "", nil
}

func (c *checker) build(args []*core.Term, want string) (string, error) {
	if len(args) != 2 {
		return "", nil
	}
	if _, err := c.walk(args[0], "int"); err != nil {
		return "", fmt.Errorf("in a make-vec length: %w", err)
	}
	elem := args[1]
	if elem.Kind == core.KFn && len(elem.Params) == 1 {
		restore := c.bind(elem.Params, []string{"int"})
		_, err := c.walk(elem.Body(), "f64")
		restore()
		if err != nil {
			return "", fmt.Errorf("in a make-vec element: %w", err)
		}
	}
	return "vec-f64", c.agree("make-vec", "vec-f64", want)
}

// CheckSignatures compares every declared signature against the target's native
// implementation of the same name.
//
// **This is the job no host compiler can do.** A library defines num/vec.dot and
// a target may provide it natively; the two are compared against one statement,
// and they live on different targets, so no single host compiler ever sees both.
// It is modules.md T2's substitution soundness becoming machine-checked instead
// of asserted — and until now the only evidence for it was a conformance suite
// that runs the code.
func CheckSignatures(tgt *Target, prog *core.Program, env *core.Env,
	claim func(name string, sig *core.Sig, nf *core.Term) error) error {
	names := make([]string, 0, len(prog.Sigs))
	for n := range prog.Sigs {
		names = append(names, n)
	}
	sort.Strings(names)

	for _, n := range names {
		sig := prog.Sigs[n]
		p, native := tgt.Prims[n]
		if !native {
			// This target derives the name, so the claim is about the
			// DEFINITION. Normalising it is bounded by the number of
			// signatures, which is small, and it is the only way to check a
			// library export that the program never reaches directly.
			body, ok := prog.Defs[n]
			if !ok || env == nil || sig.Derived {
				continue
			}
			nf, err := core.NormalizeUnder(sig, body, env, core.DefaultFuel)
			if err != nil {
				if sig.Claim != nil {
					// what its callers assume is decided or the program is refused
					return fmt.Errorf("%s: its `ensure` is not decided: %w", core.ShowLifted(n), err)
				}
				continue // reduction already reports this better
			}
			nf = EtaTails(tgt, nf) // η for products (tables.md §2.5)
			// A TARGET'S MANIFEST SETS ARE THEIR DEFINITIONS here too (ADR 0112).
			tgt.unfoldSig(n, sig)
			// EVERY SET THE HEADER NAMES DENOTES ONE (ADR 0073), decided before
			// the claim is compared with the body: a claim about a name that is
			// no set says nothing. After the body normalizes, so a body's own
			// unbound name is refused first, as it always was.
			if err := tgt.headerSets(n, sig, prog.Sums); err != nil {
				return err
			}
			// THE CLAIM'S TYPING is checked on the residual as written: the
			// integer sort is ℤ (ADR 0033), so a range, the unsigned word and
			// the rung above it agree. Whether a value is HELD in the word the
			// claim declares is representation, chosen on the IR: `claim`,
			// when given, lowers the definition and takes its rung, refusing a
			// value held exactly where the claim says a word (ADR 0034, 0035).
			if err := CheckAgainstSig(tgt, n, sig, nf); err != nil {
				return err
			}
			if err := env.CheckResultTags(n, sig, nf); err != nil {
				return err
			}
			if claim != nil {
				if err := claimByCases(prog, env, n, sig, body, nf, claim); err != nil {
					return fmt.Errorf("%s: %w", core.ShowLifted(n), err)
				}
			}
			continue
		}
		if err := tgt.headerSets(n, sig, prog.Sums); err != nil {
			return err
		}
		if len(p.Args) != len(sig.Params) {
			return fmt.Errorf("%s: target %s provides it with %d argument(s), "+
				"but its header declares %d", core.ShowName(n), tgt.Name, len(p.Args), len(sig.Params))
		}
		for i, want := range sig.Params {
			if got := p.Args[i]; !compatible(tgt, got, want.Type) {
				return fmt.Errorf("%s: argument %d is %s in target %s, but %s in its header",
					core.ShowName(n), i+1, core.ShowSet(got), tgt.Name, core.ShowSet(want.Type))
			}
		}
		if !compatible(tgt, p.Result, sig.Result) {
			return fmt.Errorf("%s: target %s returns %s, but its header declares %s",
				core.ShowName(n), tgt.Name, core.ShowSet(p.Result), core.ShowSet(sig.Result))
		}
	}
	return nil
}

// compatible treats `any` and the unknown type as agreeing with anything, which
// is the same rule the term checker uses.
//
// AND A RANGE IS AN INT. `(int LO HI)` says which values the thing can take, not
// which operations accept it — `core.ValueType` is that distinction and this is
// the second site to consult it. Without this, `(sig sq ((n (int 0 1000))) int)`
// parses and is then refused at every use of `n`: a legal program rejected by
// its own declaration, which is what ADR 0019 recorded as owed.
//
// Normalising HERE is what makes it complete. This is the only place two types
// are compared — `agree` is defined in terms of it — so there is no second site
// to forget, which is the failure mode three separate bugs in this repository
// have had (a `compatible` that existed and was not called).
//
// `core.ValueType` strips only a TOP-LEVEL range, and that is load-bearing
// rather than incidental: `array int 0 255` does not begin with `int ` and so
// passes through unchanged, which keeps `(array (int 0 255))` and `(array int)`
// distinct. A target that declares `[]byte` still refuses an `[]int` program.
func compatible(tg *Target, a, b string) bool {
	a, b = tg.ValueType(a), tg.ValueType(b)
	if a == "" || b == "" || a == "any" || b == "any" || a == b {
		return true
	}
	// A TABLE WHOSE ELEMENT IS OPEN agrees with its own constructor, element
	// by element, and with nothing else; a language table agrees with a host
	// type that realizes it (types.md §3.1, tabletype.go). The IR's types never
	// carry an open element, and W5 compares host types itself, so W5, which
	// reads this relation, is unchanged.
	if openTable(a) || openTable(b) {
		return tg.openAgrees(a, b)
	}
	return tg.realizesTable(a, b) || tg.realizesTable(b, a)
}

// CheckAgainstSig checks a residual against its declared signature: the
// parameters take their declared types and the body must produce the declared
// result. This is what makes a signature a claim about the DEFINITION rather
// than only about the target.
func CheckAgainstSig(tgt *Target, name string, sig *core.Sig, t *core.Term) error {
	if t.Kind != core.KFn {
		return nil
	}
	if len(t.Params) != len(sig.Params) {
		return fmt.Errorf("%s takes %d argument(s), but its header declares %d",
			core.ShowName(name), len(t.Params), len(sig.Params))
	}
	// a byte table at a C-string parameter is taken, unretargeted here: the
	// call is its buffer variant once the residual is typed (ADR 0168), and the
	// pipeline's check of that call is the one that decides it
	c := &checker{tgt: tgt, types: map[string]string{}, cbuf: map[*core.Term]uint{}}
	for i, p := range t.Params {
		if ty := sig.Params[i].Type; ty != "" && ty != "any" {
			c.types[p] = ty
		}
	}
	for pass := 0; pass < 2; pass++ {
		got, err := c.walk(t.Body(), sig.Result)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		// `compatible`, for the third time today: a body the checker typed
		// `any` carries no information, and refusing it would mean a target
		// that declares everything `any` — targets/js, on purpose — can never
		// carry a `sig` with a concrete result (json-tree-2026-08-26).
		// The integer sort is ℤ (ADR 0033): a body typed `int` against a result
		// declared in U is a membership claim the IR decides, not a mismatch.
		// So is a body whose type is a claim above the word against a result in
		// the word (ADR 0079): a declared set names no representation, and the
		// IR refuses a value held exactly where a word is required, by its fact
		// (ir/big.go). This checker refused it by the declared type, a rule
		// whose premise, that the residual's representation was chosen
		// (PromoteBig), went with the term promotion in irstep4j.
		if pass == 1 && !compatible(tgt, got, sig.Result) &&
			!tgt.Subsumes(tgt.ValueType(got), tgt.ValueType(sig.Result)) &&
			!intSortsAgree(tgt, got, sig.Result) {
			return fmt.Errorf("%s returns %s, but its header declares %s",
				core.ShowName(name), core.ShowSet(got), core.ShowSet(sig.Result))
		}
	}
	return nil
}

// intSortsAgree is the integer sort's agreement (ADR 0033): two integer types
// agree, since which realization holds a value is chosen on the IR, except
// where the target cannot hold the wanted one at all: ℤ on a target with no
// bignum, which is a capability and not a representation.
func intSortsAgree(tg *Target, got, want string) bool {
	return isIntSort(tg, got) && isIntSort(tg, want) &&
		!(tg.ValueType(want) == core.BigType && !tg.HoldsZ() &&
			(core.UnboundedRange(want) || want == core.BigType))
}

// isIntSort reports a type of the integer sort ℤ, in any realization: a word,
// or above it (ADR 0033).
func isIntSort(tg *Target, ty string) bool {
	return isWordSort(tg, ty) || (ty != "" && tg.ValueType(ty) == core.BigType)
}

// isWordSort reports an integer type realized at word width, in either
// realization: `int`, a range inside the signed word, or one in U.
func isWordSort(tg *Target, ty string) bool {
	switch tg.ValueType(ty) {
	case "int", core.U64Type:
		return ty != "" && ty != core.BigType
	}
	return false
}

// numJoin is the join of two sorts under ℤ ≤ N (ADR 0086, numbers.md §1): a
// value of N with an integer's or a double's is N's, and an integer's with a
// double's is the double's, which the IR's typing allows only for an integer
// literal in F64 (#int, typing.go) and refuses for any other integer.
func numJoin(tg *Target, a, b string) (string, bool) {
	va, vb := tg.ValueType(a), tg.ValueType(b)
	switch {
	case va == vb:
		return "", false
	case va == core.NumType && (numeric(tg, b) || vb == core.F64Name), vb == core.NumType && (numeric(tg, a) || va == core.F64Name):
		return core.NumType, true
	case va == core.F64Name && numeric(tg, b):
		return a, true
	case vb == core.F64Name && numeric(tg, a):
		return b, true
	}
	return "", false
}

// numberOps are the language's operations N has as ℤ has them (numbers.md §1):
// +, −, · and the order and equality. `/`, `%` and the Boolean operations are
// ℤ's alone.
var numberOps = map[string]bool{"+": true, "-": true, "*": true,
	"=": true, "<": true, "<=": true, ">": true, ">=": true}

// numeric reports a sort at or below N: ℤ (any integer sort), or N.
func numeric(tg *Target, ty string) bool {
	switch v := tg.ValueType(ty); {
	case ty == core.NumType || v == core.NumType || v == "int" || ty == "int":
		return true
	case v == core.U64Type || v == core.BigType:
		return true
	}
	_, _, ok := core.IntRangeBig(ty)
	return ok
}

// PlantMarkedNumber reads no number through a where-mark, as before: a numeral in a base printed where it is
// made is refused as no integer (TestANumeralInABase).
var PlantMarkedNumber bool

// maybeNum reports, without walking, whether an operation of numberOps may be
// N's: some operand is a numeral, a rounding, a quotient, or a name typed N or
// the double, or is such an operation itself. Only then are the operands
// walked twice; an integer program's arithmetic is walked once, as before.
func (c *checker) maybeNum(t *core.Term) bool {
	switch t.Kind {
	case core.KDec:
		return true
	case core.KName:
		v := c.tgt.ValueType(c.types[t.Name])
		return v == core.NumType || v == "f64"
	case core.KFn:
		return c.maybeNum(t.Body())
	case core.KApp:
		if len(t.Kids) == 0 {
			return false
		}
		if r, ok := c.maybe[t]; ok {
			return r
		}
		out := false
		op := t.Op()
		switch {
		case op.Kind == core.KFn:
			out = c.maybeNum(op.Body())
		case op.Kind != core.KName:
		case op.Name == core.RoundName || op.Name == core.QuoName:
			out = true
		case c.tgt.ValueType(core.ArrayElem(c.types[op.Name])) == core.F64Name ||
			c.tgt.ValueType(core.ArrayElem(c.types[op.Name])) == core.NumType:
			out = true // a read of a table of doubles or of N
		case c.tgt.ValueType(c.tgt.Prims[op.Name].Result) == core.F64Name:
			out = true // a host's double, which the IR refuses where N's order reads it
		case numberOps[op.Name] || op.Name == "if" || op.Name == "cond" || op.Name == "let" || op.Name == "loop" ||
			op.Name == core.AscribeName || op.Name == core.RequireName || op.Name == core.RequireWhereName && !PlantMarkedNumber ||
			op.Name == core.TypingName:
			// N's arithmetic, or a form whose value is one of its operands'
			for _, a := range t.Args() {
				if c.maybeNum(a) {
					out = true
					break
				}
			}
		}
		if c.maybe == nil {
			c.maybe = map[*core.Term]bool{}
		}
		c.maybe[t] = out
		return out
	}
	return false
}

// ParamTypes are the types a residual λ's parameters take from their use, the
// checker's first pass, "" where use says nothing: what Proposition D reads to
// know an unannotated parameter is an integer (ADR 0113).
func ParamTypes(tgt *Target, t *core.Term) []string {
	if t == nil || t.Kind != core.KFn {
		return nil
	}
	c := &checker{tgt: tgt, types: map[string]string{}}
	_, _ = c.walk(t, "")
	out := make([]string, len(t.Params))
	for i, p := range t.Params {
		out[i] = c.types[p]
	}
	return out
}

// PlantUnitUnknown types the unit as the unknown, as before: a one-armed
// `if c { 1 }` returned as an Int must then be accepted (TestTheUnitIsNoInteger).
var PlantUnitUnknown bool

// isProductTerm is a tuple's or an erased record's eliminator,
// (fn (k) (k c…)) with at least two components.
func isProductTerm(t *core.Term) bool {
	if t == nil || t.Kind != core.KFn || len(t.Params) != 1 {
		return false
	}
	b := t.Body()
	if b.Kind != core.KApp || len(b.Kids) < 3 {
		return false
	}
	h := b.Kids[0]
	return h.Kind == core.KBound || h.Kind == core.KName && h.Name == t.Params[0]
}

// diagonalSort reports whether `==` between sorts ta and tb is a diagonal the
// checker types here, Δ_S on one non-integer sort S (ADR 0186): Bool, String,
// a table or a map whose elements' equality is a scalar's. An integer's is
// the primitive's, left to the ordinary path, as is a sort not known yet. why
// is the reason two known sorts have no one diagonal.
func (c *checker) diagonalSort(ta, tb string) (why string, ok bool) {
	if ta == "" || tb == "" || numeric(c.tgt, ta) && numeric(c.tgt, tb) {
		return "", false // ℤ's, or N's, by the ordinary path
	}
	kind := func(t string) string {
		if len(t) > 1 && t[0] == '?' {
			t = t[1:] // a literal's sort, `?int`, not yet ranged
		}
		switch {
		case t == "bool":
			return "Bool"
		case t == "string":
			return "String"
		case core.ArrayElem(t) != "":
			return "table"
		case strings.HasPrefix(t, "map "):
			return "map"
		case isIntSort(c.tgt, t):
			return "integer"
		case numeric(c.tgt, t):
			return "number"
		}
		return ""
	}
	ka, kb := kind(ta), kind(tb)
	if ka == "" || kb == "" {
		return "", false
	}
	if ka != kb {
		an := func(k string) string {
			if k == "integer" {
				return "an " + k
			}
			return "a " + k
		}
		return fmt.Sprintf("Δ_S is a relation on one sort S, and these are %s and %s, which no value is "+
			"both of (ADR 0186)", an(ka), an(kb)), false
	}
	// a component not yet typed (a map buffer before its stores, `map ? ?`) is
	// the IR's to know, where the sort's realization is chosen (DiagonalKey)
	unknown := func(t string) bool { return t == "" || t == "?" }
	scalar := func(t string) bool {
		k := kind(t)
		return unknown(t) || k == "Bool" || k == "String" || k == "integer"
	}
	agree := func(a, b string) bool { return unknown(a) || unknown(b) || kind(a) == kind(b) }
	switch ka {
	case "table":
		ea, eb := core.ArrayElem(ta), core.ArrayElem(tb)
		if !scalar(ea) || !scalar(eb) || !agree(ea, eb) {
			return fmt.Sprintf("a table's equality is its length's and its elements', Δ_{Array(V)} = "+
				"⋃ₙ Δ_V^n, and these tables hold %s and %s: built for tables of integers, Booleans and "+
				"strings, a table of tables or of maps owed (ADR 0186)", core.ShowSet(ea), core.ShowSet(eb)), false
		}
	case "map":
		ka2, va, _ := core.MapTypes(ta)
		kb2, vb, _ := core.MapTypes(tb)
		if !(unknown(ka2) || kind(ka2) == "integer") || !(unknown(kb2) || kind(kb2) == "integer") || !scalar(va) || !scalar(vb) || !agree(va, vb) {
			return fmt.Sprintf("a map's equality is its domain's and its values', and these maps hold %s and "+
				"%s: built for values that are integers, Booleans or strings (ADR 0186)", core.ShowSet(va), core.ShowSet(vb)), false
		}
	}
	return "", true
}

// PlantDiagonalRefused refuses `==` at every sort but ℤ's, as before ADR 0186
// (TestEqualityIsTheDiagonal).
var PlantDiagonalRefused bool

// PlantProductEqualityUnsaid lets a product through `==` to the lowering, as
// before (TestAClaimOnARecordKeepsItsLabels).
var PlantProductEqualityUnsaid bool

// callbackArg checks a λ at a parameter of the callback type q under q's claim
// (ADR 0053 item 4, ADR 0143): the λ takes q's arity, its parameters are q's
// sets, the host's promise and assumed, and its body is demanded q's result,
// our obligation.
func (c *checker) callbackArg(q string, lam *core.Term) error {
	d, _, ok := c.tgt.CallbackDecl(q)
	if !ok {
		return fmt.Errorf("%s is a callback type no declaration states", core.ShowSet(q))
	}
	if len(lam.Params) != len(d.Params) {
		return fmt.Errorf("a %s takes %d parameter(s), and this λ takes %d", core.ShowSet(q), len(d.Params), len(lam.Params))
	}
	defer c.bind(lam.Params, d.Params)()
	_, err := c.walk(lam.Body(), d.Result)
	return err
}

// caseOnNoVariant refuses a `case`'s eliminator applied to e, (e (fn (#t #p)
// …)), when e's type is a scalar or a host type: a variant's value is its tag
// and its payload (ADR 0042), and these have neither. Before, the lowering
// refused it in its own words ("an application of 3", "a producer of 1 values
// bound to 2 names", handle-2026-11-20).
func (c *checker) caseOnNoVariant(op, t *core.Term) error {
	if PlantCaseOnNoVariant || len(t.Args()) != 1 {
		return nil
	}
	k := t.Args()[0]
	if k.Kind != core.KFn || len(k.Params) != 2 || !strings.HasPrefix(k.Params[0], "#t") {
		return nil
	}
	ty, err := c.walk(op, "")
	if err != nil || ty == "" {
		return nil
	}
	_, _, isRange := core.IntRangeBig(ty)
	v := c.tgt.ValueType(ty)
	_, host := c.tgt.Types[ty]
	if !isRange && !host && v != "int" && v != "bool" && v != "f64" && v != "string" && v != "ptr" {
		return nil
	}
	return fmt.Errorf("a `case` reads a variant's tag and its payload, and %s is %s, which is no variant: "+
		"a value of `Option(T)` is 'some(x) or 'none, written as such (ADR 0040, 0146)",
		core.ShowTerm(op), core.ShowSet(ty))
}

// PlantCaseOnNoVariant leaves a `case` on a scalar to the lowering, as before:
// x.null() passed where CreateWindowExA wants an Option(HWND) is then refused
// as "a producer of 1 values bound to 2 names" (TestAHandleIsAHostTypeAndItsFailureANiche).
var PlantCaseOnNoVariant bool

// PlantHandleEqualityRefused refuses `==` between two handles of one kind, as
// before ADR 0146: eq.oro's same(w, w) is then refused as integer equality.
var PlantHandleEqualityRefused bool

// PlantTableInvariant refuses a table of narrower integers where a table of
// integers is wanted, as before ADR 0187 (TestUTF8IsAnIsomorphism).
var PlantTableInvariant bool

// elemWithin reports A ⊆ B for two tables' integer element sets, a table's
// element being stored in a word (integers.md §1a): `int` is the signed word S,
// U (`u64`) the unsigned one, a range its own ends. U is not inside S, so a
// K(ℕ*) numeral's digits are no table of `Int`.
func (c *checker) elemWithin(a, b string) bool {
	ends := func(t string) (*big.Int, *big.Int, bool) {
		if len(t) > 1 && t[0] == '?' {
			t = t[1:]
		}
		switch {
		case t == "int":
			return big.NewInt(c.tgt.Word.Lo), big.NewInt(c.tgt.Word.Hi), true
		case c.tgt.ValueType(t) == core.U64Type:
			return new(big.Int), new(big.Int).SetUint64(math.MaxUint64), true
		}
		if lo, hi, ok := core.IntRangeBig(t); ok && lo != nil && hi != nil {
			return lo, hi, true
		}
		return nil, nil, false
	}
	// ℤ IS ℤ: an entry point's `Array(Int)` is the host's integers of any size (ADR 0189
	// item 3), and a definition's takes any table of integers, an element held in a word
	// where the class holds it there, which Theorem D′ decides
	if core.UnboundedRange(a) && b == "int" {
		return true
	}
	alo, ahi, ok1 := ends(a)
	blo, bhi, ok2 := ends(b)
	return ok1 && ok2 && alo.Cmp(blo) >= 0 && ahi.Cmp(bhi) <= 0
}

// PlantMultiCallbackUnchecked walks a λ at a callback parameter of a call of
// several results against the callback type, as before the claim was checked
// there.
var PlantMultiCallbackUnchecked bool

// THE TYPES OF A PRODUCT'S COMPONENTS IN ONE WALK of the producer, each tail's components joined with the tails' before it. A
// projection walked for each component walks the producer m times, and n patterns one in another mⁿ times. It answers where the
// tails agree at once; where one does not, the projections say what is wrong.
type productTails struct {
	tys  []string
	seen int
	ok   bool
	// how many scopes the walk is inside of, whose value is frozen at its exit: a component there is a table, no buffer
	scopes int
}

// PlantTailNotFrozen leaves a component a scope hands back the live buffer it was inside (TestALoopsTailsAgree).
var PlantTailNotFrozen bool

// scopeTails is said where a scope's body is walked, and what it answers where it ends.
func (c *checker) scopeTails() func() {
	n := len(c.tails)
	if n == 0 || c.tails[n-1] == nil || PlantTailNotFrozen {
		return func() {}
	}
	p := c.tails[n-1]
	p.scopes++
	return func() { p.scopes-- }
}

// PlantTailTypesFirst takes the first tail's types for every tail's: a loop that answers a string in one exit and an integer in
// another is accepted (TestALoopsTailsAgree).
var PlantTailTypesFirst bool

func (c *checker) componentTypes(prod *core.Term, m int) ([]string, bool) {
	p := &productTails{tys: make([]string, m), ok: true}
	c.tails = append(c.tails, p)
	_, err := c.walk(prod, "")
	c.tails = c.tails[:len(c.tails)-1]
	if err != nil || !p.ok || p.seen == 0 {
		return nil, false
	}
	for j, ty := range p.tys {
		if ty != "" {
			continue
		}
		if pj, ok := projectTail(c.tgt, prod, j, m); ok && unselected(c.tgt, pj, false) {
			p.tys[j] = bottom
		}
	}
	return p.tys, true
}

// tailTypes joins a tail's components' types into p's.
func (c *checker) tailTypes(t *core.Term, p *productTails) error {
	if n, ok := tupleArity(t); !ok || n != len(p.tys) {
		p.ok = false
		return nil
	}
	p.seen++
	c.tails = append(c.tails, nil) // a component's own tails are not the producer's
	defer func() { c.tails = c.tails[:len(c.tails)-1] }()
	for j, x := range t.OpenWith([]*core.Term{core.Name(core.TupleBinder)}).Kids[1:] {
		ty, err := c.walk(x, "")
		if err != nil {
			return err
		}
		if p.scopes > 0 {
			ty = frozen(ty)
		}
		if PlantTailTypesFirst && p.seen > 1 {
			continue
		}
		switch {
		case p.tys[j] == "":
			p.tys[j] = ty
		case ty != "" && ty != p.tys[j]:
			p.ok = false
		}
	}
	return nil
}

// PlantMarkUntyped gives a value under an obligation's mark no type: a definition with a `where` that answers a buffer holding a C
// string is a string at a C parameter, and refused (TestTinyRetroPadsDocument).
var PlantMarkUntyped bool

// PlantKeptUnitIsZero types a kept definition's unit as 0..0, the IR's, as before: called in one arm of a conditional, the other
// the unit, it is refused and the program inlined (TestAKeptCallIsTested).
var PlantKeptUnitIsZero bool

// FunctionClaimError refuses a result's claim on a definition whose parameter is a function.
type FunctionClaimError struct{ Param string }

func (e *FunctionClaimError) Error() string {
	return fmt.Sprintf("its declared result is a claim for every function its parameter %s may be, "+
		"and a function has no set to decide it over (ADR 0053, not built); a result claim on a "+
		"definition over a function is decided per instance, which is not built either (ADR 0072). "+
		"Drop the claim, or state it on a first-order definition", core.ShowName(e.Param))
}

// claimByCases decides a definition's claim, and where its parameter is a value of a variant's set, which is taken apart by applying
// it, the claim of each case: ∀ m ∈ 1 + X : R(f(m)) is R(f('none)) ∧ ∀ p ∈ X : R(f('some(p))) (the book's finding 180). A formula of
// the header that names the parameter is of the value, which no case's parameters are, and the claim is refused as it was.
func claimByCases(prog *core.Program, env *core.Env, n string, sig *core.Sig, body, nf *core.Term,
	claim func(string, *core.Sig, *core.Term) error) error {
	err := claim(n, sig, nf)
	var fe *FunctionClaimError
	if !errors.As(err, &fe) || PlantSumClaimRefused || body.Kind != core.KFn || len(body.Params) != len(sig.Params) {
		return err
	}
	for i, p := range sig.Params {
		if body.Params[i] != fe.Param {
			continue
		}
		cases, ok := env.SumCases(p.Name, p.Type)
		if !ok || mentionsName(sig.Where, p.Name) || mentionsName(sig.Ensures, p.Name) {
			return err
		}
		for _, c := range cases {
			cs := *sig
			cs.Params = append(append(append([]core.SigParam(nil), sig.Params[:i]...), c.Params...), sig.Params[i+1:]...)
			var names []string
			for _, q := range cs.Params {
				names = append(names, q.Name)
			}
			var args []*core.Term
			for j, q := range sig.Params {
				if j == i {
					args = append(args, c.Arg)
				} else {
					args = append(args, core.Name(q.Name))
				}
			}
			whole := core.Fn(names, core.App(body, args...))
			cnf, err := core.NormalizeUnder(&cs, whole, env, core.DefaultFuel)
			if err != nil {
				return err
			}
			if err := claimByCases(prog, env, n, &cs, whole, cnf, claim); err != nil {
				return fmt.Errorf("where %s is '%s: %w", core.ShowName(p.Name), core.Spell(c.Tag), err)
			}
		}
		return nil
	}
	return err
}

// PlantSumClaimRefused decides no claim by a sum's cases, as before: a definition over an Option that declares its result's set is
// refused as one over a function (TestAClaimOverASumIsItsCases).
var PlantSumClaimRefused bool
