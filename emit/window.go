package emit

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A TABLE A HOST CALL ANSWERS MAY BE A WINDOW (ADR 0191 items 2–3, window-research.md
// §3): a part of a host object's memory, or of the host's own, good until a call
// that may write it. `Scanner.Bytes` answers one. A declaration that says nothing
// of its result says the weakest triple, so a call that is not pure and answers a
// table answers a window, and so does a pure one given a host's object it does not
// give back whole (ofAnObject), unless it claims the memory is given, `ensure r ↦ _`:
// then no other name has it. A claim forgotten is a refusal (ir/window.go).

// errBack says the claim was a parameter's, `x' ↦ _`, and no result's.
var errBack = fmt.Errorf("a parameter given back")

// givenResult is the component a claim `x ↦ _` names, −1 the whole result.
func (p *Prim) givenResult(t *core.Term) (int, error) {
	if t.Kind == core.KName {
		if t.Name == core.ResultName {
			return -1, nil
		}
		for j := 0; j < 16; j++ {
			if t.Name == core.ResultComponent(j) {
				return j, nil
			}
		}
	}
	if t.Kind == core.KName && strings.HasSuffix(t.Name, "'") {
		x := strings.TrimSuffix(t.Name, "'")
		for _, n := range p.Names {
			if n == x {
				back := map[string]bool{x: true}
				for k := range p.Back {
					back[k] = true
				}
				p.Back = back
				return 0, errBack
			}
		}
	}
	return 0, fmt.Errorf("claims %s ↦ _, and it is no result of its: the claim says a call gives its result's "+
		"memory (ADR 0191)", core.ShowTerm(t))
}

// HasMemory reports a type whose values have memory another name may share: a
// table, a map, a cell, a host object. An integer, a Boolean, a float and a
// string have none, and an `error` is read as having none, its text a string.
func (tg *Target) HasMemory(ty string) bool {
	switch {
	case ty == "" || ty == "any" || ty == core.UnitType:
		return false
	case strings.HasPrefix(ty, "array "), strings.HasPrefix(ty, "map "), strings.HasPrefix(ty, "buffer "), core.IsCell(ty):
		return true
	case strings.HasPrefix(ty, "int "), strings.HasPrefix(ty, CallbackPrefix), core.IsProd(ty):
		return false
	}
	switch tg.ValueType(ty) {
	case "int", core.U64Type, core.BigType, "bool", "f64", core.NumType, "string", "error":
		return false
	}
	switch tg.Types[ty] {
	case "string", "error", "float64", "float32", "byte", "rune", "number", "boolean", "String", "double":
		return false
	}
	return true
}

// Window reports that result j of a call of p may be a window.
func (tg *Target) Window(p Prim, j int) bool {
	if !p.HostCall() || PlantNoWindows || p.Pure && !tg.ofAnObject(p) {
		return false
	}
	res := p.Results
	if len(res) == 0 {
		res = []string{p.Result}
	}
	if j >= len(res) || !strings.HasPrefix(res[j], "array ") && !strings.HasPrefix(res[j], "map ") {
		return false
	}
	return !p.Gives(j)
}

// Object reports a type of a host's object, or of a table of them: what holds a state a call may change while its name stays the same value.
func (tg *Target) Object(ty string) bool {
	for strings.HasPrefix(ty, "array ") {
		ty = ty[len("array "):]
	}
	return ty == "any" || tg.HasMemory(ty) && !strings.HasPrefix(ty, "map ") && !strings.HasPrefix(ty, "buffer ") // JavaScript's Set is an any
}

// ofAnObject reports a declaration given a host's object. A PURE CALL OF ONE IS OF THE OBJECT AS IT IS (ADR 0256), so the table it answers may be the object's own, and what changes the object changes the table: ast's `File.Decls`, read before FileExports
// and after it (purewindow-2026-12-22). Given none, or one it gives back whole, `x' ↦ _`, a pure call's table is
// of its other arguments, which nothing changes, or new.
func (tg *Target) ofAnObject(p Prim) bool {
	if PlantPureReadNoWindow {
		return false
	}
	for i, t := range p.Args {
		if tg.Object(t) && p.Left(i) != LeftBack {
			return true
		}
	}
	return false
}

// AsksObject reports a host's pure call given an object, kept or given back: what it answers is of the object as it is where the call stands (ADR 0256).
func (tg *Target) AsksObject(p Prim) bool {
	return p.HostCall() && p.Pure && slices.ContainsFunc(p.Args, tg.Object)
}

// PlantPureReadNoWindow takes a table a pure call reads of an object for one nothing changes, as before (TestATableReadOfAnObjectIsAWindow).
var PlantPureReadNoWindow bool

// PlantNoWindows reads every table a host call answers as an ordinary one, as
// before ADR 0191: Scanner.Bytes' line is then the next one's bytes
// (TestAWindowEnds).
var PlantNoWindows bool
