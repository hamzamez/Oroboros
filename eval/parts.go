package eval

import (
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
)

// A RECORD OF FUNCTIONS GIVEN TO A DEFINITION IS GIVEN AS ITS PARTS (core/packs.go): its header was written with one parameter, and is read with one for each label.

func (e *ev) packsOf(f Val) (*core.Sig, []core.Pack) {
	def := ""
	switch f := f.(type) {
	case clo:
		def = f.def
	case glob: // a function of the logic over sets, called by its name: which member it is, its parts are not asked for (memberOf)
		if e.prog.logicKind(f.name) == "spec" && len(e.prog.familyAt(f.name)) > 0 {
			def = f.name
		}
	}
	if def == "" {
		return nil, nil
	}
	sig := e.p.Sigs[def]
	if sig == nil {
		return nil, nil
	}
	return sig, sig.Packs
}

// writtenArity is how many arguments f takes, as its header writes it.
func (e *ev) writtenArity(f clo) int {
	if sig, ps := e.packsOf(f); len(ps) > 0 {
		return sig.WrittenArity()
	}
	return len(f.lam.Params)
}

// partsModes is which of a call's arguments as written take a place, from which of the parameters do.
func (e *ev) partsModes(f Val, n int, modes func(int) bool) func(int) bool {
	sig, ps := e.packsOf(f)
	if modes == nil || len(ps) == 0 || n != sig.WrittenArity() {
		return modes
	}
	return func(i int) bool {
		j := i
		for _, p := range ps {
			if p.At == i {
				return false
			}
			if p.At < i {
				j += len(p.Paths) - 1
			}
		}
		return modes(j)
	}
}

// parts is a call's arguments with each record of functions as its parts, and any other call's as they are.
func (e *ev) parts(f Val, as []Val) []Val {
	sig, ps := e.packsOf(f)
	if len(ps) == 0 || len(as) != sig.WrittenArity() {
		return as
	}
	if len(as) == len(sig.Params) { // each of one part: taken apart already where it is no record
		for _, p := range ps {
			if _, ok := e.read(as[p.At]).(rec); !ok {
				return as
			}
		}
	}
	var out []Val
	i := 0
	for _, p := range ps {
		out = append(out, as[i:p.At]...)
		i = p.At + 1
		v := e.read(as[p.At])
		if _, ok := v.(rec); !ok {
			e.refuse("%s's parameter %s is a record of functions, `record { %s }`, and is given %s", core.ShowName(calledBy(f)), core.Spell(p.Name), labelled(p), e.setShownOf(v))
		}
		for i, l := range v.(rec).labels {
			if !slices.ContainsFunc(p.Paths, func(path []string) bool { return path[0] == l }) {
				e.unasked(v.(rec).vs[i], l, core.ShowPart(calledBy(f), p.Name))
			}
		}
		for _, path := range p.Paths {
			x := v
			for _, l := range path {
				r, ok := e.read(x).(rec)
				if !ok || !has(r.labels, l) {
					e.refuse("%s's parameter %s has a part %s, and the record given has none: it is `record { %s }`", core.ShowName(calledBy(f)), core.Spell(p.Name), strings.Join(path, "."), labelled(p))
				}
				x = e.get(r, l)
			}
			out = append(out, x)
		}
	}
	return append(out, as[i:]...)
}

func has(ls []string, l string) bool {
	for _, k := range ls {
		if k == l {
			return true
		}
	}
	return false
}

// labelled is a pack's parts as a record that is given for it is written.
func labelled(p core.Pack) string {
	var out []string
	for _, path := range p.Paths {
		out = append(out, strings.Join(path, ".")+" : …")
	}
	return strings.Join(out, ", ")
}

// calledBy is the name of the definition a call is of.
func calledBy(f Val) string {
	if g, ok := f.(glob); ok {
		return g.name
	}
	return f.(clo).def
}
