package eval

import (
	"slices"
	"strconv"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// making is a call of a maker (core/maker.go): what the definition is given owes what any call of it owes, and what is made is the host's object, by a function of the program beside its entries.
func (e *ev) making(name string, as []Val) Val {
	def := strings.TrimPrefix(name, core.MakerPrefix)
	f, sig := e.global(def).(clo), e.p.Sigs[def]
	if len(sig.Params) != len(as) {
		e.refuse("%s takes %d argument(s), and is given %d", core.ShowName(def), len(sig.Params), len(as))
	}
	for i, p := range sig.Params {
		if p.Arrow != nil || p.Type == "" || p.Unstated {
			e.refuse("%s is named inside an object it answers, so it is a function of the program: its parameter %s states the set of its values (ADR 0289)", core.ShowName(def), core.ShowName(p.Name))
		}
		e.ofKind(as[i], p.Type, "in argument "+strconv.Itoa(i+1)+" of "+core.ShowName(def))
	}
	if !PlantMakerOwesNothing {
		as = e.header(f, as)
	}
	if e.cur.closed {
		return absent{}
	}
	e.prog.applied[def] = true
	if !slices.Contains(e.prog.makers, def) {
		e.prog.makers = append(e.prog.makers, def)
	}
	var sets []string
	var given []Val
	for i, p := range sig.Params {
		sets = append(sets, e.partsOf(p.Type)...)
		given = append(given, e.partsGiven(as[i], p.Type)...)
	}
	n := e.prog.unitName(def)
	p, ok := e.tg.Prims.Get(n)
	if !ok || !p.Program {
		p = emit.Prim{Name: n, Args: sets, Result: sig.Result, Kind: "expr", Program: true, Form: e.tg.CallOf(n, len(sets)), Kept: map[int]bool{}}
		for i := range sets { // the object holds what it was made with, for as long as the host has it
			p.Kept[i] = true
		}
		e.tg.SetPrim(n, p)
	}
	return e.reflect(p, e.host(n, p, given))
}

// PlantMakerOwesNothing calls a maker with whatever it is given, its header's sets unasked (TestAnObjectAnswersAnother).
var PlantMakerOwesNothing bool

// asObject is a record answered where an interface is, made the host's object of it: mk, which is the call of the identity at the record's functions (ADR 0284 item 3).
func (e *ev) asObject(v Val, set string) Val {
	r, ok := e.read(v).(rec)
	if !ok || e.tg.Objects[set] == nil || e.logic != nil || e.cur.closed {
		return v
	}
	e.isObject(r, set, core.ShowName(e.entryOf)+" answers")
	n, _ := e.tg.Itself(set)
	return e.prim(n, []Val{r})
}

// unitName is the printer's name of a definition that is a function of the program beside its entries.
func (p *Program) unitName(q string) string {
	return p.prefix + "-" + strings.TrimSuffix(q[strings.LastIndex(q, ".")+1:], core.OwnSuffix)
}
