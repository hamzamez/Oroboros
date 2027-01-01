package ir

import (
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"math/big"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A RUN WITH STORAGE (ownership-research §4 step 2). What the passes of ownership leave is run by the interpreter over a heap: each birth is a cell of it, a release empties one, and a token handed on is a cell emptied and one made. Reading an empty cell, or emptying it twice, is a fault, whatever the program answers; and a cell no one has at the end, still
// full, is a leak. W11 proves the first two of the text by its own reading of what an operation keeps; here nothing is read but what is done.
type heap struct {
	cells []*hcell
	live  int // the cells made and not yet emptied
	most  int // and the most of them at once
	bits  int
	steps int              // the run's regions, every call's together (interp's budget)
	funcs map[string]*Func // the program's functions, each run by its body (runOwnedIn)
	addrs []cval           // the texts whose address a map's cell holds, each by its number from 1
	kept  []cval           // what a host was given and may keep, which it reads again at the run's end
}

// heapTable is the longest table a run makes: the corpus's sieves and counters, 10^6 and their like, within a test's memory.
const heapTable = 1 << 21

func (h *heap) tick() bool { h.steps++; return h.steps > 2000000 }

// hostCallsUnmodelled ends a run at a C host function's call, as before the model (TestARunWithStorageReachesItsHostsCalls).
var hostCallsUnmodelled bool

var (
	errFreed = errors.New("storage given back is used")
	errTwice = errors.New("storage is given back twice")
)

func (h *heap) make(what string) *hcell {
	c := &hcell{id: len(h.cells), what: what}
	h.cells = append(h.cells, c)
	if what != "" { // one of no name is nobody's: a literal's
		h.live++
		h.most = max(h.most, h.live)
	}
	return c
}

// read is a use of x's storage.
func (h *heap) read(x cval, by string) {
	if x.at != nil && x.at.freed != "" {
		panic(fmt.Errorf("%w: cell %d, %s, emptied by %s, at %s", errFreed, x.at.id, x.at.what, x.at.freed, by))
	}
}

func (h *heap) empty(x cval, by string) {
	switch {
	case x.at == nil:
	case x.at.static:
		panic(fmt.Errorf("%w: a literal, emptied by %s", errFreed, by))
	case x.at.freed != "":
		panic(fmt.Errorf("%w: cell %d, %s, by %s and by %s", errTwice, x.at.id, x.at.what, x.at.freed, by))
	default:
		x.at.freed = by
		if x.at.what != "" {
			h.live--
		}
	}
}

// end is one owner less of a text's storage, emptied by the last.
func (h *heap) end(x cval, by string) {
	if x.at != nil && x.at.static {
		return // it is nobody's
	}
	if x.at != nil && x.at.freed == "" && x.at.more > 0 {
		x.at.more--
		return
	}
	h.empty(x, by)
}

// digits are a numeral's table, and number what one says.
func (h *heap) digits(x *big.Int, what string) cval {
	out := cval{tab: true, at: h.make(what)}
	for _, d := range NumeralOf(x, h.bits) {
		out.arr = append(out.arr, new(big.Int).SetUint64(d))
	}
	return out
}

func (h *heap) number(x cval) *big.Int {
	n := len(x.arr)
	if n == 0 {
		return new(big.Int)
	}
	last := x.arr[n-1]
	size := int(new(big.Int).Rsh(last, 1).Int64())
	v := new(big.Int)
	for k := min(size, n-1) - 1; k >= 0; k-- {
		v.Lsh(v, uint(h.bits)).Add(v, x.arr[k])
	}
	if last.Bit(0) == 1 {
		v.Neg(v)
	}
	return v
}

func (h *heap) text(s string, what string) cval {
	out := cval{tab: true, at: h.make(what)}
	for _, b := range []byte(s) {
		out.arr = append(out.arr, big.NewInt(int64(b)))
	}
	return out
}

func bytesOf(x cval) string {
	b := make([]byte, len(x.arr))
	for k, v := range x.arr {
		b[k] = byte(v.Int64())
	}
	return string(b)
}

// stmt runs s where it has to do with storage, and says whether it did.
func (h *heap) stmt(in *interp, s *Stmt) bool {
	a := func(k int) cval { return in.env[s.Args[k]] }
	one := func(x cval) bool { in.env[s.Res[0]] = x; return true }
	at := func(what string) *hcell { // the storage a statement makes its table in
		if len(s.Store) > 0 {
			return in.env[s.Store[0]].at
		}
		return h.make(what)
	}
	holds := func(v V) bool { // a table whose elements have storage
		e := unbuffer(in.f.Types[v])
		return strings.HasPrefix(e, "array array") || strings.HasPrefix(e, "array string")
	}
	switch s.Op {
	case OZero: // a slot no tag selects: a table's or a text's lies in the program's image, and is nobody's
		if ty := in.f.Types[s.Res[0]]; strings.HasPrefix(ty, "array") || strings.HasPrefix(ty, "buffer") {
			return one(cval{tab: true, none: true, at: &hcell{static: true}})
		}
		return false
	case OConst:
		if s.Lit.Kind == core.KStr {
			return one(cval{tab: true, arr: h.text(s.Lit.Str, "").arr, at: &hcell{static: true, what: ""}})
		}
		if c, ok := ConstValue(s.Lit); ok && isTable(in.f.Types[s.Res[0]]) { // a numeral in read-only data
			x := h.digits(c, "")
			x.at = nil
			return one(x)
		}
	case OIndex:
		t := a(0)
		h.read(t, "a read of an element")
		if t.els != nil {
			k := a(1).i
			if !k.IsInt64() || k.Sign() < 0 || k.Int64() >= int64(len(t.els)) {
				panic(outside("an index %s of a table of %d", k, len(t.els)))
			}
			return one(t.els[k.Int64()])
		}
	case OStorage:
		return one(cval{at: a(0).at, ptr: true})
	case OLen:
		t := a(0)
		h.read(t, "a read of its length") // which stands before its first element
		if t.els != nil {
			return one(intv(int64(len(t.els))))
		}
	case OFreeze, OThe:
		return one(a(0))
	case OSet:
		t := a(0)
		h.read(t, "a store")
		if t.els == nil {
			k := a(1).i
			if !k.IsInt64() || k.Sign() < 0 || k.Int64() >= int64(len(t.arr)) {
				panic(outside("a store at %s of a table of %d", k, len(t.arr)))
			}
			t.arr[k.Int64()] = a(2).i
			return one(t)
		}
		h.read(a(2), "its being stored")
		t.els[a(1).i.Int64()] = a(2)
		return one(t)
	case ONew:
		n := a(0).i
		if !n.IsInt64() || n.Sign() < 0 || n.Int64() > heapTable {
			panic(fmt.Errorf("%w: new of %s", errUnsupported, n))
		}
		out := cval{tab: true, at: at("a buffer")}
		for k := int64(0); k < n.Int64(); k++ {
			if holds(s.Res[0]) {
				zero := cval{tab: true}
				if strings.HasPrefix(unbuffer(in.f.Types[s.Res[0]]), "array array") {
					zero.arr = []*big.Int{new(big.Int)}
				}
				out.els = append(out.els, zero)
			} else {
				out.arr = append(out.arr, new(big.Int))
			}
		}
		return one(out)
	case OArray, OTabulate:
		out := cval{tab: true, at: at("a table")}
		put := func(x cval) {
			if holds(s.Res[0]) {
				h.read(x, "its being stored")
				out.els = append(out.els, x)
			} else {
				out.arr = append(out.arr, x.i)
			}
		}
		if s.Op == OArray {
			for k := range s.Args {
				put(a(k))
			}
			return one(out)
		}
		n := a(0).i
		if !n.IsInt64() || n.Sign() < 0 || n.Int64() > heapTable {
			panic(fmt.Errorf("%w: tabulate of %s", errUnsupported, n))
		}
		for k := int64(0); k < n.Int64(); k++ {
			in.env[s.Sub[0].Params[0]] = intv(k)
			put(in.region(s.Sub[0]).args[0])
		}
		return one(out)
	case OCall:
		if in.host != nil && !PlantLibraryModelled { // a function of the program runs its own body
			if _, ok := h.funcs[s.Name]; ok {
				return false
			}
			if g := natAtHook(in.tg, s.Name); g != nil {
				h.funcs[s.Name] = g
				return false
			}
		}
		return h.call(in, s, a, one)
	}
	return false
}

// call runs the storage's own operations, the library's steps on numerals and the language's on texts.
func (h *heap) call(in *interp, s *Stmt, a func(int) cval, one func(cval) bool) bool {
	null := cval{ptr: true}
	// a token is the storage of a dead table handed on: taken, it is a cell emptied and another made
	token := func(k int, what string) cval {
		if t := a(k); t.at != nil {
			h.empty(t, "its being made "+what)
		}
		return cval{ptr: true, at: h.make(what)}
	}
	switch s.Name {
	case "alloc", "alloc-raw":
		return one(cval{ptr: true, at: h.make(fmt.Sprintf("an allocation in %s at %%%d %s %v of %d types", in.f.Name, s.Res[0], s.Name, s.Args, len(in.f.Types)))})
	case "release":
		h.empty(a(0), "a release")
		return one(cval{b: true})
	case "release-text":
		h.end(a(0), "a text's release")
		return one(cval{b: true})
	case "release-word":
		h.end(a(0), "a store over it")
		return one(cval{b: true})
	case "release-key":
		if k := a(0).i.Int64(); k > 0 {
			h.end(h.addrs[k-1], "its being taken out of its map")
		}
		return one(cval{b: true})
	case "share":
		x := a(0)
		h.read(x, "its being shared")
		if x.at != nil {
			x.at.more++
		}
		return one(x)
	case "share-table":
		if x := a(0); x.at != nil {
			h.read(x, "its being shared")
			x.at.more++
		}
		return one(cval{b: true})
	case "release-numeral":
		if a(1).i.Cmp(big.NewInt(1)) != 0 { // the zero is data
			h.empty(a(0), "a numeral's release")
		}
		return one(cval{b: true})
	case "release-strings":
		t := a(0)
		h.read(t, "the release of its words")
		for _, e := range t.els {
			if e.at != nil {
				h.end(e, "its table's release")
			}
		}
		return one(cval{b: true})
	case "reuse", "reuse-raw", "reuse-fit", "reuse-fit-raw":
		return one(token(0, "the next table"))
	case "discard":
		h.empty(a(0), "a discard")
		return one(cval{b: true})
	case "llvm/str.address": // A TEXT'S ADDRESS IS A NUMBER, as a map's cell holds a key: the place of the text among those whose address was taken, from 1
		h.addrs = append(h.addrs, a(0))
		return one(intv(int64(len(h.addrs))))
	case "llvm.pointer":
		return one(cval{ptr: true, i: a(0).i})
	case "llvm/str.at":
		if x := a(0).i; x != nil && x.IsInt64() && x.Sign() > 0 && x.Int64() <= int64(len(h.addrs)) {
			return one(h.addrs[x.Int64()-1])
		}
		return one(h.text("", ""))
	case "release-keys": // lang.oro's maps_drop: each slot's key, and not the table
		t, s := a(0), a(1).i.Int64()
		h.read(t, "the release of its keys")
		for i := int64(0); i+s < int64(len(t.arr)); i += s {
			if t.arr[i].Sign() != 0 {
				if e := h.addrs[t.arr[i+1].Int64()-1]; e.at != nil {
					h.end(e, "its map's release")
				}
			}
		}
		return one(cval{b: true})
	case textGrow:
		return one(h.text("", "a text that grows"))
	case concatIn: // the text at the same place or another: what was given is no text any more, whichever it is, so a version read after a later one is a fault
		t, x := a(0), a(1)
		h.read(x, "its being written at a text's end")
		if t.at.more > 0 {
			panic(fmt.Errorf("%w: cell %d, %s, written at its end and another's too", errFreed, t.at.id, t.at.what))
		}
		u := h.text(bytesOf(t)+bytesOf(x), "a text that grew")
		h.empty(t, "its growth")
		return one(u)
	case textsGrow: // lang.oro's texts_grow: a larger table with the same words, and t given back
		t, i := a(0), a(1).i.Int64()
		h.read(t, "the growth of a map's texts")
		n := int64(len(t.els))
		if i < n {
			return one(t)
		}
		u := cval{tab: true, at: h.make("a map's grown texts"), els: slices.Clone(t.els)}
		for z := max(2*n, i+1); int64(len(u.els)) < z; {
			u.els = append(u.els, h.text("", ""))
		}
		h.end(t, "the growth of a map's texts")
		return one(u)
	case "map-grow", "maps-grow":
		// A MAP'S GROWTH (ADR 0215), lang.oro's mapw_grow on the heap: where its slots are more than half full, a table of twice
		// as many, each key put again at its first free slot from its own (linear probing, from map_home of a key), and t given back
		texts := s.Name == "maps-grow"
		t, s := a(0), a(1).i.Int64()
		h.read(t, "a map's growth")
		at := func(x int64) *big.Int {
			if x < 0 || x >= int64(len(t.arr)) {
				return new(big.Int)
			}
			return t.arr[x]
		}
		n, c := int64(len(t.arr))/s, at(int64(len(t.arr))-1).Int64()
		if n < 1 || n >= 1<<45 || c < 0 || c >= 1<<46 || 2*(c+1) <= n {
			return one(t)
		}
		m := 2 * n
		u := cval{tab: true, at: h.make("a map's grown table")}
		for k := int64(0); k <= s*m; k++ {
			u.arr = append(u.arr, new(big.Int))
		}
		for i := int64(0); i < n; i++ {
			if at(s*i).Sign() == 0 {
				continue
			}
			key := at(s*i + 1)
			if texts { // a text's own is its bytes' FNV-1a (maps_hash)
				f := fnv.New32a()
				io.WriteString(f, bytesOf(h.addrs[key.Int64()-1]))
				key = big.NewInt(int64(f.Sum32()))
			} else {
				key = big.NewInt(key.Int64() * -7046029254386353131 >> 32) // map_home: the word's product, its high half
			}
			hk := new(big.Int).And(key, big.NewInt(m-1)).Int64()
			x := int64(0)
			for p := int64(0); p < m; p++ {
				if y := (hk + p) & (m - 1); u.arr[s*y].Sign() == 0 {
					x = y
					break
				}
			}
			for j := int64(0); j < s; j++ {
				u.arr[s*x+j] = new(big.Int).Set(at(s*i + j))
			}
		}
		u.arr[len(u.arr)-1] = big.NewInt(c)
		h.empty(t, "a map's growth")
		return one(u)
	case "llvm.null":
		return one(null)
	case "llvm.eq-bool":
		return one(cval{b: a(0).b == a(1).b})
	case "llvm.smul-with-overflow": // the product's word, and whether it is the product (a map's key's place, map_home)
		full := new(big.Int).Mul(a(0).i, a(1).i)
		w := big.NewInt(int64(new(big.Int).And(full, new(big.Int).SetUint64(1<<64-1)).Uint64()))
		in.bind(s.Res[0], cval{i: w})
		if len(s.Res) > 1 {
			in.bind(s.Res[1], cval{b: w.Cmp(full) != 0})
		}
		return true
	case "llvm.urem-by": // an unsigned word by a positive one, both as the naturals they are (targets/llvm/instructions.oro)
		if a(1).i.Sign() <= 0 {
			panic(outside("a remainder by %s", a(1).i))
		}
		return one(cval{i: new(big.Int).Mod(a(0).i, a(1).i)})
	case "utf8-valid":
		// the language's own, pure: the table's bytes are UTF-8 (strings.md)
		t := a(0)
		h.read(t, "utf8-valid")
		return one(cval{b: utf8.Valid([]byte(bytesOf(t)))})
	}
	// A HANDLE'S NULL, a niche's constant (ADR 0146): the null pointer; and whether a result is its failure's niche, which the
	// model's results never are (a host call answers its success below)
	if strings.HasPrefix(s.Name, "#null:") && len(s.Args) == 0 {
		return one(null)
	}
	if strings.HasPrefix(s.Name, "#niche:") && !hostCallsUnmodelled {
		return one(cval{b: false})
	}
	if s.Name == "nulfree" && len(s.Args) == 1 { // the kernel of ν (ADR 0091): no zero byte
		t := a(0)
		h.read(t, "nulfree")
		return one(cval{b: !strings.Contains(bytesOf(t), "\x00")})
	}
	// A C HOST FUNCTION (ADR 0094) IS NONDETERMINISTIC WITHIN ITS DECLARED SET: a run that takes any element of the result's set
	// is a run the program can make, and what storage asks is what the call does with what it is given. So each table it is
	// given is read there, alive or a fault, a cell it writes keeps a value of its set (as it was), and the result is 1 where the
	// set holds it (most calls' success), else its low end, a handle not null. A program that prints runs to its end
	// (ownership-research §4 step 2's host calls; hostcalls-2026-12-17).
	if p, ok := in.tg.Prims.Get(s.Name); ok && p.CSym != "" && !hostCallsUnmodelled {
		for k := range s.Args {
			if x := a(k); x.tab || x.at != nil {
				h.read(x, "the host's "+p.CSym)
				if x.at != nil && p.Left(k) != emit.LeftBack && !p.Pure {
					h.kept = append(h.kept, x)
				}
			}
		}
		if len(s.Res) == 0 {
			return true
		}
		ty := in.f.Types[s.Res[0]]
		if fs := strings.Fields(ty); len(fs) == 3 && fs[0] == "int" {
			lo, ok1 := new(big.Int).SetString(fs[1], 10)
			hi, ok2 := new(big.Int).SetString(fs[2], 10)
			if ok1 && ok2 {
				if lo.Cmp(big.NewInt(1)) <= 0 && hi.Cmp(big.NewInt(1)) >= 0 {
					return one(intv(1))
				}
				return one(cval{i: lo})
			}
		}
		if ty == "bool" {
			return one(cval{b: true})
		}
		if ty == "int" {
			return one(intv(1))
		}
		return one(cval{ptr: true, i: big.NewInt(1)}) // a handle, not null
	}
	switch s.Name {
	case core.ConcatName:
		h.read(a(0), "a ++")
		h.read(a(1), "a ++")
		return one(h.text(bytesOf(a(0))+bytesOf(a(1)), "a text"))
	case "decimal":
		if x := a(0); x.tab {
			h.read(x, "its numeral")
			return one(h.text(h.number(x).String(), "a numeral's text"))
		}
		return one(h.text(a(0).i.String(), "a numeral's text"))
	}
	// a pointer asked whether it is null, by its form (windows/processenv.GetStdHandle)
	if f := in.tg.Prims.At(s.Name).Form; len(s.Args) == 1 && a(0).ptr && strings.HasSuffix(f, "null") && strings.Contains(f, "icmp eq ") && !hostCallsUnmodelled {
		return one(cval{b: a(0).i == nil})
	}
	// a coercion is the identity on the representation by its form, whatever ownership reads of it (PlantStringEscapes reads
	// one as an escape, and the run must still go on)
	if q := in.tg.Prims.At(s.Name); identityCoercion(q) || len(s.Args) == 1 && strings.TrimSpace(q.Form) == "getelementptr i8, %1, i64 0" {
		return one(a(0))
	}
	if !strings.HasPrefix(s.Name, natPrefix) {
		return false
	}
	fn, tok := strings.CutSuffix(strings.TrimPrefix(s.Name, natPrefix), "~tok")
	n := len(s.Args)
	if tok {
		n -= 2
	}
	var xs []*big.Int
	for k := 0; k < n; k++ {
		if x := a(k); x.tab {
			h.read(x, "nat."+fn)
			xs = append(xs, h.number(x))
		} else {
			xs = append(xs, x.i)
		}
	}
	z := new(big.Int)
	truth := func(b bool) bool { return one(cval{b: b}) }
	shift := func(k int) uint {
		if !xs[k].IsInt64() || xs[k].Sign() < 0 || xs[k].Int64() > 1<<14 {
			panic(fmt.Errorf("%w: a shift by %s", errUnsupported, xs[k]))
		}
		return uint(xs[k].Int64())
	}
	switch fn {
	case "of", "copy", "fit", "fit-signed":
		z.Set(xs[0])
	case "add":
		z.Add(xs[0], xs[1])
	case "sub":
		z.Sub(xs[0], xs[1])
	case "mul", "mul-small":
		z.Mul(xs[0], xs[1])
	case "muladd-small":
		z.Mul(xs[1], xs[2]).Add(z, xs[0])
	case "sqr":
		z.Mul(xs[0], xs[0])
	case "div", "div-small", "rem", "rem-small", "bmod":
		if xs[1].Sign() == 0 {
			panic(outside("a division by 0"))
		}
		switch {
		case strings.HasPrefix(fn, "div"):
			z.Quo(xs[0], xs[1])
		case fn == "bmod":
			z.Mod(xs[0], xs[1])
		default:
			z.Rem(xs[0], xs[1])
		}
		if fn == "rem-small" {
			return one(cval{i: z})
		}
	case "band":
		z.And(xs[0], xs[1])
	case "bor":
		z.Or(xs[0], xs[1])
	case "bxor":
		z.Xor(xs[0], xs[1])
	case "bnot":
		z.Not(xs[0])
	case "bshl":
		z.Lsh(xs[0], shift(1))
	case "bshr":
		z.Rsh(xs[0], shift(1))
	case "word", "unsigned":
		return one(cval{i: z.Set(xs[0])})
	case "render":
		return one(h.text(xs[0].String(), "a numeral's text"))
	case "lt":
		return truth(xs[0].Cmp(xs[1]) < 0)
	case "le":
		return truth(xs[0].Cmp(xs[1]) <= 0)
	case "gt":
		return truth(xs[0].Cmp(xs[1]) > 0)
	case "ge":
		return truth(xs[0].Cmp(xs[1]) >= 0)
	case "eq":
		return truth(xs[0].Cmp(xs[1]) == 0)
	default:
		return false
	}
	if tok { // the token's storage, or its own where that does not fit
		if t := a(n); t.at != nil {
			h.empty(t, "its being made "+fn+"'s")
		}
	}
	return one(h.digits(z, "nat."+fn))
}

// natAtHook is K(ℕ*)'s instance name as the storage run reads it: built afresh with OwnedHook set, and kept as the hook sees it, before ι. The compile that called it may have taken it from the memo or the store
// on disk, past its hook. nil for any other name.
func natAtHook(tg *emit.Target, name string) *Func {
	if !strings.HasPrefix(name, natPrefix) {
		return nil
	}
	key := tg.Name + " " + name + " " + core.ActivePlants() // a fault switched on builds its own
	hookMu.Lock()
	defer hookMu.Unlock()
	if g, ok := atHook[key]; ok {
		return g
	}
	var got *Func
	was := OwnedHook
	OwnedHook = func(_ *emit.Target, f *Func) {
		if f.Name == name {
			got = f.Clone()
		}
	}
	defer func() { OwnedHook = was }()
	if _, err := buildNatCallee(tg, strings.TrimPrefix(name, natPrefix), name); err != nil {
		return nil
	}
	atHook[key] = got
	return got
}

var (
	hookMu sync.Mutex
	atHook = map[string]*Func{}
)

// PlantLibraryModelled answers a call of the program's own function by the model's layout, as before (TestTheLibraryRunsItsOwnSteps).
var PlantLibraryModelled bool

// heapTrace, where a test sets it, sees each statement run.
var heapTrace func(s *Stmt, env []cval)

// ownRun is what one run comes to: what the function answers, a fault of storage, and how many cells no one has at the end.
type ownRun struct {
	out    []cval
	fault  error
	ended  error // why it did not come to its end, the interpreter having no meaning of something
	leaked int
	what   string
	cells  int
	most   int // the most of them at once
}

// runOwnedIn runs f where a call of one of funcs runs that function's own body, on the same heap: a library's step makes and gives back storage as the program's text says, and the model's layout of a numeral (digits) is
// only what no function of the program answers. A model that laid a computed zero out in one entry found a leak the library has not: its remainder's zero is its dividend's copy, three long (ownheap-2026-12-15).
func runOwnedIn(tg *emit.Target, f *Func, args []cval, funcs map[string]*Func) (o ownRun) {
	bits, err := tg.DigitBits()
	if err != nil {
		bits = 64
	}
	h := &heap{bits: bits, funcs: funcs}
	var run func(g *Func, args []cval) []cval
	host := func(name string, args []cval) ([]cval, bool) {
		g, ok := funcs[name]
		if !ok || PlantLibraryModelled {
			return nil, false
		}
		return run(g, args), true
	}
	run = func(g *Func, args []cval) []cval {
		in := &interp{tg: tg, f: g, env: make([]cval, g.NV()), seen: map[V]*obs{}, versions: true, heap: h, after: heapTrace, host: host}
		for i, p := range g.Params {
			in.env[p] = args[i]
		}
		return in.region(g.Body).args
	}
	in := &interp{tg: tg, f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}, versions: true, heap: h, after: heapTrace, host: host}
	defer func() {
		o.cells, o.most = len(h.cells), h.most
		switch e := recover().(type) {
		case nil:
		case error:
			if errors.Is(e, errFreed) || errors.Is(e, errTwice) {
				o.fault = e
			} else {
				o.ended = e
			}
		default:
			o.ended = fmt.Errorf("%v", e)
		}
	}()
	for i, p := range f.Params {
		in.env[p] = args[i]
	}
	o.out = in.region(f.Body).args
	has := map[*hcell]bool{}
	var keep func(x cval)
	keep = func(x cval) {
		h.read(x, "the function's answer")
		has[x.at] = true
		for _, e := range x.els {
			keep(e)
		}
	}
	for _, x := range o.out {
		keep(x)
	}
	for _, x := range h.kept { // WHAT A HOST MAY KEEP IT READS WHENEVER IT LIKES, so at the end: alive then, and no leak
		h.read(x, "the host that kept it")
		has[x.at] = true
	}
	for _, c := range h.cells {
		if c.freed == "" && !has[c] && c.what != "" {
			if o.leaked++; o.what == "" {
				o.what = c.what
			}
		}
	}
	return o
}
