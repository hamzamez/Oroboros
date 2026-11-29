package core

import (
	"fmt"
	"strings"
)

// A TAG IS AN ELEMENT OF ITS VARIANT'S SET (ADR 0196). A declared variant S =
// 'c₀ ∪ 'c₁(T) ∪ … has the finite set T_S = {c₀, c₁, …} of its tags, and a value
// of S is a pair of a tag in T_S and the payload it selects. The integer i that
// represents cᵢ (ADR 0042) is its place in S and says nothing of S: read as an
// integer, 'x(5) of S is Option's some(5) or none by its place alone. So a tag's
// literal keeps T_S beside the integer, as an annotation that no rule of the
// reducer reads and every rule carries, and T_S meets another T_R only where an
// eliminator tests it, `(= t c)`: every case has such a test, a variant having
// two constructors or more. There
//
//   - of two literals, `=` is Δ on one set (ADR 0186), and two sets' is refused;
//   - of a tag known only at run time, the test is left in the residual, and its
//     set is found there by unification: the sets are constants, every flow of a
//     first-order residual (a binding, a conditional, a loop's variable, a
//     table's element) an equation, and the program is well sorted iff the
//     equations have a solution (Robinson 1965, with no function symbols).

// TagSet is T_S: S's qualified name, and its constructors in order.
type TagSet struct {
	Key   string
	Names []string
}

func (s *TagSet) String() string {
	names := make([]string, len(s.Names))
	for i, n := range s.Names {
		names[i] = tagJ(n)
	}
	return ShowSet(s.Key) + " (" + strings.Join(names, ", ") + ")"
}

// tag is the literal of S's constructor i.
func (s *TagSet) tag(i int) *Term { return &Term{Kind: KInt, Int: int64(i), Tag: s} }

// PlantTagSetsForgotten reads every tag as its integer, as before: a program's
// own 'x(5) is then Option's some or none by its place
// (TestAVariantsTagIsNoOthers).
var PlantTagSetsForgotten bool

// PlantResidualTagsUnread leaves the residual's tests undecided, so only two
// literals' tags are compared (TestAVariantsTagIsNoOthers).
var PlantResidualTagsUnread bool

// tagClash refuses a test of one variant's tag against another's.
func tagClash(a, b *TagSet) error {
	return fmt.Errorf("a `case` takes apart a value of one variant, and this one tests a value of %s for a constructor of %s: "+
		"two variants are two sets, whatever their shapes (ADR 0196). Match its own constructors, or rebuild it as the other's", a, b)
}

// literalTags refuses `(= a b)` of two literals' tags of two sets.
func literalTags(op string, a, b *Term) error {
	if op != "=" || a.Tag == nil || b.Tag == nil || a.Tag.Key == b.Tag.Key || PlantTagSetsForgotten {
		return nil
	}
	return tagClash(a.Tag, b.Tag)
}

// arityTags is the clash behind an eliminator of one variant applied to a value
// of another whose slots are more or fewer, (λ(t, p̄). if t = c …)(tag, s̄).
func arityTags(t *Term) error {
	if t.Kind != KApp || len(t.Kids) < 2 || t.Kids[0].Kind != KFn || t.Kids[1].Tag == nil || PlantTagSetsForgotten {
		return nil
	}
	var tested *TagSet
	var walk func(x *Term, depth int)
	walk = func(x *Term, depth int) {
		if x == nil || tested != nil {
			return
		}
		if x.Kind == KFn {
			walk(x.Closed(), depth+1)
			return
		}
		if x.Kind == KApp && len(x.Kids) == 3 && x.Kids[0].Kind == KName && x.Kids[0].Name == "=" && x.Kids[2].Tag != nil &&
			x.Kids[1].Kind == KBound && x.Kids[1].Depth == depth && x.Kids[1].Index == 0 {
			tested = x.Kids[2].Tag
			return
		}
		for _, k := range x.Kids {
			walk(k, depth)
		}
	}
	walk(t.Kids[0].Closed(), 0)
	if tested == nil || tested.Key == t.Kids[1].Tag.Key {
		return nil
	}
	return tagClash(t.Kids[1].Tag, tested)
}

// holdsTag says whether t has a tag's literal anywhere.
func holdsTag(t *Term) bool {
	if t == nil {
		return false
	}
	if t.Tag != nil {
		return true
	}
	for _, k := range t.Kids {
		if holdsTag(k) {
			return true
		}
	}
	return false
}

// tagNode is an unknown set of tags, in a union-find.
type tagNode struct {
	up  *tagNode
	set *TagSet
	// comps are the components of a product, where the value is one
	comps []*tagNode
}

func (n *tagNode) find() *tagNode {
	for n.up != nil {
		n = n.up
	}
	return n
}

type tagInfer struct {
	e   *Env
	err error
	// env is the binders in scope, innermost last, a closed body's indices
	// naming into it
	env [][]*tagNode
	// free are the names no binder in the term has
	free map[string]*tagNode
	// again is the variables of the loop in scope
	again []*tagNode
}

// residualTags decides every tag test of the residual t by unification, and
// answers the set of each component of its result that is a variant's tag.
func (e *Env) residualTags(t *Term, sig *Sig) ([]*TagSet, error) {
	if PlantTagSetsForgotten || PlantResidualTagsUnread || !holdsTag(t) {
		return nil, nil
	}
	w := &tagInfer{e: e, free: map[string]*tagNode{}}
	for t.Kind == KFn && !(len(t.Params) == 1 && IsTupleBinder(t.Params[0])) {
		ps := freshTags(len(t.Params))
		// a map parameter's read is Option's, as the header types it
		for i := range ps {
			if sig != nil && i < len(sig.Params) && (strings.HasPrefix(sig.Params[i].Type, "map ") || strings.HasPrefix(sig.Params[i].Type, "buffer map ")) {
				ps[i] = mapTags()
			}
		}
		w.env, sig = append(w.env, ps), nil
		t = t.Closed()
	}
	n := w.value(t)
	var out []*TagSet
	var leaves func(n *tagNode)
	seen := map[*tagNode]bool{}
	leaves = func(n *tagNode) {
		if n = n.find(); len(n.comps) > 0 && !seen[n] {
			seen[n] = true
			defer delete(seen, n)
			for _, c := range n.comps {
				leaves(c)
			}
			return
		}
		out = append(out, n.set)
	}
	leaves(n)
	return out, w.err
}

// CheckResultTags decides a declared variant's result on its definition's body
// (ADR 0072): each tag the body answers is of the variant the header declares.
func (e *Env) CheckResultTags(name string, sig *Sig, nf *Term) error {
	got, err := e.residualTags(nf, sig)
	if err != nil {
		return fmt.Errorf("%s: %w", ShowName(name), err)
	}
	if PlantResultTagsUnclaimed {
		return nil
	}
	for i, want := range sig.Tags {
		if want != nil && i < len(got) && got[i] != nil && got[i].Key != want.Key {
			return fmt.Errorf("%s answers a value of %s, and its header declares %s: two variants are two sets, "+
				"whatever their shapes (ADR 0196)", ShowName(name), got[i], want)
		}
	}
	return nil
}

// PlantResultTagsUnclaimed leaves a declared variant's result undecided at its
// definition (TestAVariantsTagIsNoOthers).
var PlantResultTagsUnclaimed bool

func freshTags(k int) []*tagNode {
	out := make([]*tagNode, k)
	for i := range out {
		out[i] = &tagNode{}
	}
	return out
}

func (w *tagInfer) unify(a, b *tagNode) {
	a, b = a.find(), b.find()
	if a == b || w.err != nil {
		return
	}
	if a.set != nil && b.set != nil && a.set.Key != b.set.Key {
		w.err = tagClash(a.set, b.set)
		return
	}
	if a.set == nil {
		a.set = b.set
	}
	// joined before its components are, so that a cyclic one ends: the algebra
	// here is of rational trees, where a product may be its own component, and
	// each joining leaves one node fewer (Colmerauer 1982)
	b.up = a
	if len(a.comps) == 0 {
		a.comps = b.comps
		return
	}
	for i := range b.comps {
		if i < len(a.find().comps) {
			w.unify(a.find().comps[i], b.comps[i])
		}
	}
}

// components are n's first k components.
func (w *tagInfer) components(n *tagNode, k int) []*tagNode {
	n = n.find()
	for len(n.comps) < k {
		n.comps = append(n.comps, &tagNode{})
	}
	return n.comps[:k]
}

// under is body, f's, with f's parameters the nodes ps.
func (w *tagInfer) under(f *Term, ps []*tagNode) *tagNode {
	w.env = append(w.env, ps)
	n := w.value(f.Closed())
	w.env = w.env[:len(w.env)-1]
	return n
}

// value is t's node: the set of its tags where it is one, its components where
// it is a product, an element's where it is a table.
func (w *tagInfer) value(t *Term) *tagNode {
	if t == nil || w.err != nil {
		return &tagNode{}
	}
	switch t.Kind {
	case KInt:
		return &tagNode{set: t.Tag}
	case KName:
		n, ok := w.free[t.Name]
		if !ok {
			n = &tagNode{}
			w.free[t.Name] = n
		}
		return n
	case KBound:
		if d := len(w.env) - 1 - t.Depth; d >= 0 && t.Index < len(w.env[d]) {
			return w.env[d][t.Index]
		}
		return &tagNode{}
	case KFn:
		if len(t.Params) == 1 && IsTupleBinder(t.Params[0]) {
			if b := t.Closed(); b.Kind == KApp && b.Kids[0].Kind == KBound && b.Kids[0].Depth == 0 {
				n := &tagNode{}
				w.env = append(w.env, freshTags(1))
				for _, k := range b.Kids[1:] {
					n.comps = append(n.comps, w.value(k))
				}
				w.env = w.env[:len(w.env)-1]
				return n
			}
		}
		// a λ given to a host, or a rule: its own variables, its result's node
		return w.under(t, freshTags(len(t.Params)))
	case KApp:
		return w.app(t)
	}
	return &tagNode{}
}

func (w *tagInfer) app(t *Term) *tagNode {
	op, args := t.Kids[0], t.Kids[1:]
	if op.Kind == KFn && !(len(op.Params) == 1 && IsTupleBinder(op.Params[0])) && len(args) == len(op.Params) {
		ps := make([]*tagNode, len(args))
		for i, a := range args {
			ps[i] = w.value(a)
		}
		return w.under(op, ps)
	}
	// AN ELIMINATOR over a product, p(λx̄. b), a table's element or a map's read
	// among them
	if len(args) == 1 && args[0].Kind == KFn && !(op.Kind == KName && (op.Name == "loop" || op.Name == "build")) && !w.bindsWhole(args[0]) {
		return w.under(args[0], w.components(w.value(op), len(args[0].Params)))
	}
	if op.Kind != KName {
		// t[i], a table's read: its element's node
		n := w.value(op)
		for _, a := range args {
			w.value(a)
		}
		return n
	}
	switch op.Name {
	case "if":
		if len(args) == 3 {
			w.value(args[0])
			a, b := w.value(args[1]), w.value(args[2])
			w.unify(a, b)
			return a
		}
	case "=":
		if len(args) == 2 {
			w.unify(w.value(args[0]), w.value(args[1]))
			return &tagNode{}
		}
	case "let":
		if len(args) == 2 && args[1].Kind == KFn && len(args[1].Params) == 1 {
			return w.under(args[1], []*tagNode{w.value(args[0])})
		}
	case "loop":
		if len(args) >= 1 && args[0].Kind == KFn && len(args[0].Params) == len(args)-1 {
			vars := make([]*tagNode, len(args)-1)
			for i, a := range args[1:] {
				vars[i] = &tagNode{}
				w.unify(vars[i], w.value(a))
			}
			outer := w.again
			w.again = vars
			r := w.under(args[0], vars)
			w.again = outer
			return r
		}
	case "again":
		for i, a := range args {
			if n := w.value(a); i < len(w.again) {
				w.unify(w.again[i], n)
			}
		}
		return &tagNode{}
	case "build":
		if len(args) == 2 && args[1].Kind == KFn {
			w.value(args[0])
			return w.under(args[1], freshTags(len(args[1].Params)))
		}
	case "set":
		if len(args) == 3 {
			b := w.value(args[0])
			w.value(args[1])
			w.unify(b, w.value(args[2]))
			return b
		}
	case "array":
		n := &tagNode{}
		for _, a := range args {
			w.unify(n, w.value(a))
		}
		return n
	case "table":
		if len(args) == 2 && args[1].Kind == KFn {
			w.value(args[0])
			return w.under(args[1], freshTags(len(args[1].Params)))
		}
	case "map":
		n := mapTags()
		for i := 1; i < len(args); i += 2 {
			w.value(args[i-1])
			w.unify(w.components(n, 2)[1], w.value(args[i]))
		}
		return n
	case "build-map":
		if len(args) == 2 && args[1].Kind == KFn && len(args[1].Params) == 1 {
			w.value(args[0])
			return w.under(args[1], []*tagNode{mapTags()})
		}
	case "insert":
		if len(args) >= 3 {
			m := w.value(args[0])
			w.value(args[1])
			for j, a := range args[2:] {
				w.unify(w.components(m, 2+j)[1+j], w.value(a))
			}
			return m
		}
	case "alloc":
		if len(args) == 1 {
			return w.value(args[0])
		}
	case AscribeName:
		if len(args) == 2 {
			return w.value(args[1])
		}
	case RequireName:
		if len(args) == 4 {
			return w.value(args[3])
		}
	case RequireWhereName:
		if len(args) == 3 {
			w.value(args[1])
			return w.value(args[2])
		}
	case RefName:
		if len(args) == 1 {
			return w.value(args[0])
		}
	case DerefName:
		if len(args) == 1 {
			return w.value(args[0])
		}
	case StoreRefName:
		if len(args) == 2 {
			r := w.value(args[0])
			w.unify(r, w.value(args[1]))
			return r
		}
	case IgnoreName:
		for _, a := range args {
			w.value(a)
		}
		return &tagNode{}
	}
	if !w.e.Prim[op.Name] && len(args) >= 1 {
		// a free variable applied, t[i]: a definition's table parameter
		n := w.value(op)
		for _, a := range args {
			w.value(a)
		}
		return n
	}
	// a host's operation: its arguments' own tests, its results no variant's
	for _, a := range args {
		w.value(a)
	}
	return &tagNode{}
}

// bindsWhole says whether k binds one name that is no product's component, a
// host call's continuation of one result.
func (w *tagInfer) bindsWhole(k *Term) bool {
	return len(k.Params) == 1 && !IsTupleBinder(k.Params[0])
}

// mapTags is a map's node: its read is Option's value, a tag and its payload.
func mapTags() *tagNode {
	return &tagNode{comps: []*tagNode{{set: optionTags}, {}}}
}

// optionTags is T_Option, the language's own variant's.
var optionTags = OptionSum().TagSet("option")

// TagSet is T_S of a declaration of qualified name key.
func (s *Sum) TagSet(key string) *TagSet {
	if i := strings.IndexByte(key, '('); i >= 0 {
		key = key[:i] // an instance's tags are its declaration's
	}
	out := &TagSet{Key: key}
	for _, v := range s.Variants {
		out.Names = append(out.Names, v.Name)
	}
	return out
}
