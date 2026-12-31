package core

import (
	"fmt"
	"strings"
	"sync"
)

// A LINE NAMES ITS MODULE. A term's line is an attribute (set-aside-2026-12-10 §2), and staging inlines: a refusal of a
// definition is raised under the entry point that called it, so the line alone says which line of no particular file. The
// module's number is held in the line's high bits, which no source reaches, so the attribute stays one word and every rule
// that copies it copies both. The root's number is 0, and a line of the root reads as it always has.
const lineBits = 20 // a source of a million lines; 11 bits of modules

var lineModules struct {
	sync.Mutex
	number map[string]int32
	path   []string
}

// moduleNumber is path's number, 0 for the root and for a module past the last number.
func moduleNumber(path string) int32 {
	if path == "" {
		return 0
	}
	l := &lineModules
	l.Lock()
	defer l.Unlock()
	if n, ok := l.number[path]; ok {
		return n
	}
	n := int32(len(l.path) + 1)
	if n >= 1<<(31-lineBits) {
		return 0
	}
	if l.number == nil {
		l.number = map[string]int32{}
	}
	l.number[path], l.path = n, append(l.path, path)
	return n
}

// markModule is t with every line that has no module given the module at path. It writes into no term: a number and a bound name are resolved to the very node they were (resolve), and a target's definitions are
// one for every compile of a process, so a mark written there was written by two at once (TestCompilesBesideEachOther, by Go's race detector, 2026-12-31).
func markModule(t *Term, path string) *Term {
	n := moduleNumber(path)
	if n == 0 || PlantLineModuleUnmarked {
		return t
	}
	seen := map[*Term]*Term{} // one term in two places is one still
	var walk func(*Term) *Term
	walk = func(t *Term) *Term {
		if t == nil {
			return nil
		}
		if u, ok := seen[t]; ok {
			return u
		}
		u := t
		own := func() {
			if u == t {
				c := *t
				u = &c
			}
		}
		if t.Line > 0 && t.Line < 1<<lineBits {
			own()
			u.Line |= n << lineBits
		}
		for i, k := range t.Kids {
			if q := walk(k); q != k {
				if own(); &u.Kids[0] == &t.Kids[0] {
					u.Kids = append([]*Term(nil), t.Kids...)
				}
				u.Kids[i] = q
			}
		}
		seen[t] = u
		return u
	}
	return walk(t)
}

// LineIn is a term's line in its own module's text.
func LineIn(line int32) int { return int(line & (1<<lineBits - 1)) }

// Where says a term's line, and its module where the module is not in's: in is what the refusal opens with, a qualified name as it is or as the reader is shown it (`in `os/host`.Args`).
func Where(line int32, in string) string {
	n, at := line>>lineBits, LineIn(line)
	if n == 0 {
		return fmt.Sprintf("line %d", at)
	}
	lineModules.Lock()
	path := ""
	if int(n) <= len(lineModules.path) {
		path = lineModules.path[n-1]
	}
	lineModules.Unlock()
	if path == "" {
		return fmt.Sprintf("line %d", at) // another process's number
	}
	if in = strings.TrimPrefix(in, "in "); strings.HasPrefix(in, path+".") || strings.HasPrefix(in, "`"+path+"`.") {
		return fmt.Sprintf("line %d", at)
	}
	return fmt.Sprintf("line %d of module %s", at, path)
}

// Within is the definition of the root module that line is written in, as a refusal names it, and in where none is known. Staging inlines, so what is refused in a definition is met
// in the entry point that called it: the line says which definition's text it is, the last that begins at or before it. Two on one line are told apart by nothing, and a line of
// another module says its module (Where).
func (r *Resolved) Within(line int32, in string) string {
	if r == nil || r.Program == nil || line <= 0 || line>>lineBits != 0 || PlantRefusalEntryNamed {
		return in
	}
	own := OwnSuffix // a definition whose name the target has for its own is the program's still, `release`, `share`
	if PlantOwnNameUnsaid {
		own = ""
	}
	best, at, two := in, int32(0), false
	for n, d := range r.Defs {
		if d == nil || d.Line <= 0 || d.Line>>lineBits != 0 || d.Line > line || strings.ContainsAny(strings.TrimSuffix(n, own), ".#") {
			continue
		}
		switch {
		case d.Line > at:
			best, at, two = n, d.Line, false
		case d.Line == at:
			two = true
		}
	}
	if two {
		return in
	}
	return best
}

// PlantRefusalEntryNamed names every refusal's entry point, whatever definition its line is in (TestARefusalNamesTheFunctionItsLineIsIn).
var PlantRefusalEntryNamed bool

// PlantOwnNameUnsaid passes over a definition renamed off the target's, as before: its line was said to be the definition's before it (TestARefusalNamesTheFunctionItsLineIsIn).
var PlantOwnNameUnsaid bool

// PlantLineModuleUnmarked marks no line with its module (TestAnInlinedRefusalNamesItsModule).
var PlantLineModuleUnmarked bool
