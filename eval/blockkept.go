package eval

import (
	"bytes"
	"encoding/gob"
	"math/big"
	"slices"
	"sort"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/tally"
)

// A BLOCK OF CLOSED TERMS HAS ONE VALUE, whatever program names it: the normal form of its application, by Church and Rosser. It is a function of the text and of the definitions it reaches, so it is kept once a machine under them, as a proof's verdict is
// (ir.Theorem) and the answer of a long arithmetic question. A grammar is such a block, `grammar.peg { … }`, and the reader of grammars was staged and run for each in every compile: 2.2 s of the 4.1 that a program with one formula took (chars-2026-12-26).
//
// WHAT ELSE ITS RUN SAID IS KEPT WITH IT, or a program's second compile would say something else than its first. The loops that ran and ended are proven by it (ADR 0217 item 5): each is kept as the definition it stands in and its place among that one's loops,
// a node's number being the process's own. The claims it met were asked by the run, which a value kept says for every definition the block reaches (ledger.memo). A text that is refused is not kept: a refusal is said at a line of the file.

// keptValue is a value of numbers, texts, truths and tables of them, as it is stored.
type keptValue struct {
	K  byte
	S  string
	Ls []string
	Vs []keptValue
}

// keptBlock is a block's value and the loops its run ended.
type keptBlock struct {
	V   keptValue
	Ran map[string][]int
}

// PlantBlockKeptByText keeps a block by its own text, whatever became of what it reaches (TestABlocksValueIsKeptByWhatItReaches); PlantKeptLoopsUnsaid keeps the value and nothing of the loops.
var PlantBlockKeptByText, PlantKeptLoopsUnsaid bool

// BlocksKept counts the blocks answered by the store, for tests.
var BlocksKept tally.N

// keeps is v as it is stored, false of what is none of these: a variant's tag, whose set is this compile's own.
func (e *ev) keeps(v Val) (keptValue, bool) {
	all := func(k byte, ls []string, vs []Val) (keptValue, bool) {
		out := keptValue{K: k, Ls: ls}
		for _, x := range vs {
			y, ok := e.keeps(x)
			if !ok {
				return out, false
			}
			out.Vs = append(out.Vs, y)
		}
		return out, true
	}
	switch x := v.(type) {
	case tup:
		if x.rel != nil || x.part {
			return keptValue{}, false
		}
		k, ok := all('p', nil, x.vs)
		k.S = x.of
		return k, ok
	case rec:
		return all('r', x.labels, x.vs)
	case graph:
		return all('t', nil, x.vs)
	case num:
		return keptValue{K: 'n', S: x.n.String()}, true
	case lit:
		if e.tagOf(x) != "" || x.t.Tag != nil {
			return keptValue{}, false
		}
		switch x.t.Kind {
		case core.KInt:
			return keptValue{K: 'i', S: big.NewInt(x.t.Int).String()}, true
		case core.KStr:
			return keptValue{K: 's', S: x.t.Str}, true
		case core.KBool:
			if x.t.IsTrue() {
				return keptValue{K: 'b', S: "1"}, true
			}
			return keptValue{K: 'b'}, true
		}
	}
	return keptValue{}, false
}

// val is the value a stored one is, false where it is none.
func (k keptValue) val() (Val, bool) {
	vs := make([]Val, len(k.Vs))
	for i, x := range k.Vs {
		v, ok := x.val()
		if !ok {
			return nil, false
		}
		vs[i] = v
	}
	switch k.K {
	case 'p':
		return tup{vs: vs, of: k.S}, true
	case 'r':
		return rec{k.Ls, vs}, len(k.Ls) > 0
	case 't':
		return graph{vs: vs}, true
	case 'n', 'i':
		n, ok := new(big.Int).SetString(k.S, 10)
		if !ok || k.K == 'i' && !n.IsInt64() {
			return nil, false
		}
		if k.K == 'i' {
			return integer(n.Int64()), true
		}
		return num{n}, true
	case 's':
		return lit{core.Str(k.S)}, true
	case 'b':
		return lit{core.Bool(k.S != "")}, true
	}
	return nil, false
}

// loopsOf are the numbers of a definition's loops, in the order they are written.
func (p *Program) loopsOf(name string) (ns []int) {
	d := p.Defs[name]
	if d == nil {
		return nil
	}
	walkExp(p.rd.exp(d), 0, func(x Exp, _ int) bool {
		if l, ok := x.(Loop); ok {
			ns = append(ns, l.node)
		}
		return true
	})
	return ns
}

// blockKept is a closed block's value from the store, and store what puts the one it is found to be there; nil where it has no place in it.
func (e *ev) blockKept(t Notation) (v Val, ran map[int]bool, store func(Val, map[int]bool)) {
	p := e.prog
	if t.src == nil || p.checked || p.normal {
		return nil, nil, nil
	}
	text, names := p.readsOf(t.src)
	if PlantBlockKeptByText {
		text = t.src.String()
	}
	get, put := ir.Keeps(p.Target, "block", "", text, "eval.PlantBlockKeptByText", "eval.PlantKeptLoopsUnsaid")
	if put == nil {
		return nil, nil, nil
	}
	if b := get(); b != nil {
		var k keptBlock
		if gob.NewDecoder(bytes.NewReader(b)).Decode(&k) == nil {
			if x, ok := k.V.val(); ok {
				at := map[int]bool{}
				for d, is := range k.Ran {
					ls := p.loopsOf(d)
					for _, i := range is {
						if i < len(ls) {
							at[ls[i]] = true
						}
					}
				}
				if p.led != nil {
					for _, n := range names {
						put_(p.led, n)
					}
				}
				BlocksKept.Inc()
				return x, at, nil
			}
		}
	}
	return nil, nil, func(v Val, ran map[int]bool) {
		x, ok := e.keeps(v)
		if !ok {
			return
		}
		k := keptBlock{V: x, Ran: map[string][]int{}}
		left := len(ran)
		for _, d := range names {
			for i, n := range p.loopsOf(d) {
				if ran[n] {
					k.Ran[d] = append(k.Ran[d], i)
					left--
				}
			}
		}
		if left != 0 && !PlantKeptLoopsUnsaid { // a loop of no definition it reaches: what its run ended could not be said again
			return
		}
		if PlantKeptLoopsUnsaid {
			k.Ran = nil
		}
		var b bytes.Buffer
		if gob.NewEncoder(&b).Encode(&k) == nil {
			put(b.Bytes())
		}
	}
}

// put_ writes that a definition's claims were asked by a run of before.
func put_(l *ledger, name string) { put(l, &l.memo, name) }

// readsOf is the text of a term and of every definition it reaches, with their headers and the variants of their modules, and those definitions' names.
func (p *Program) readsOf(t *core.Term) (string, []string) {
	seen := map[string]bool{}
	var in func(t *core.Term)
	in = func(t *core.Term) {
		if t == nil {
			return
		}
		if t.Kind == core.KName && !seen[t.Name] && p.Defs[t.Name] != nil {
			seen[t.Name] = true
			in(p.Defs[t.Name])
			if sig := p.Sigs[t.Name]; sig != nil {
				in(sig.Written)
				in(sig.Stated())
			}
		}
		for _, k := range t.Kids {
			in(k)
		}
	}
	in(t)
	var names []string
	for n := range seen {
		names = append(names, n)
	}
	sort.Strings(names)
	var b strings.Builder
	b.WriteString(t.String() + "\n")
	for _, n := range names {
		p.asWritten(&b, n)
	}
	// a variant's constructors are said by its module, which a term that has one names, or stands in
	text := b.String()
	var sums []string
	for n := range p.Resolved.Sums {
		if of := n[:max(strings.LastIndexByte(n, '.'), 0)]; of == "" || strings.Contains(text, of) {
			sums = append(sums, n)
		}
	}
	slices.Sort(sums)
	for _, n := range sums {
		p.variantWritten(&b, n)
	}
	return b.String(), names
}
