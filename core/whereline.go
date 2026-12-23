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

// markModule gives every line of t that has no module the module at path.
func markModule(t *Term, path string) {
	n := moduleNumber(path)
	if n == 0 || PlantLineModuleUnmarked {
		return
	}
	seen := map[*Term]bool{}
	var walk func(*Term)
	walk = func(t *Term) {
		if t == nil || seen[t] {
			return
		}
		seen[t] = true
		if t.Line > 0 && t.Line < 1<<lineBits {
			t.Line |= n << lineBits
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(t)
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

// PlantLineModuleUnmarked marks no line with its module (TestAnInlinedRefusalNamesItsModule).
var PlantLineModuleUnmarked bool
