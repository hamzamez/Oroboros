package emit

import (
	"fmt"
	"strings"

	"github.com/hamzamez/Oroboros/core"
)

// A TABLE A HOST CALL ANSWERS MAY BE A WINDOW (ADR 0191 items 2–3, window-research.md
// §3): a part of a host object's memory, or of the host's own, good until a call
// that may write it. `Scanner.Bytes` answers one. A declaration that says nothing
// of its result says the weakest triple, so a call that is not pure and answers a
// table answers a window, unless it claims the memory is given, `ensure r ↦ _`:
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
	if p.Pure || p.Program || p.Form == "" && p.CSym == "" || p.Kind != "expr" && p.Kind != "stmt" || PlantNoWindows {
		return false
	}
	res := p.Results
	if len(res) == 0 {
		res = []string{p.Result}
	}
	if j >= len(res) || !strings.HasPrefix(res[j], "array ") && !strings.HasPrefix(res[j], "map ") {
		return false
	}
	for _, n := range p.New {
		if n == -1 || n == j {
			return false
		}
	}
	return true
}

// PlantNoWindows reads every table a host call answers as an ordinary one, as
// before ADR 0191: Scanner.Bytes' line is then the next one's bytes
// (TestAWindowEnds).
var PlantNoWindows bool
