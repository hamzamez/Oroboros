package ir

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// MANY PROGRAMS, ONE COMPILER. compilePath starts the compiler for each program, and a property is asked of hundreds. The programs of one property are functions of one module here: a function is staged by itself, so what is
// asked of it is what was asked of it alone, and one that is refused leaves its neighbours as they are (ORO_STAGE_ONLY, eval/compile.go). A program is written with its export named `run`, and its other definition, where it has one, `big`.
type one struct {
	tg  *emit.Target
	f   *Func // nil where the program is refused before it is staged
	src string
}

// inOne is the programs as one module, each function's name with its program's number.
func inOne(t *testing.T, srcs []string, at []int) string {
	t.Helper()
	var b strings.Builder
	for k, s := range srcs {
		if strings.Count(s, "export fn run(") != 1 {
			t.Fatalf("a program of a module has one export, named run\n%s", s)
		}
		s = strings.Replace(s, "export fn run(", fmt.Sprintf("export fn run%d(", at[k]), 1)
		b.WriteString(bigName.ReplaceAllString(s, fmt.Sprintf("big%d(", at[k])) + "\n")
	}
	path := filepath.Join(t.TempDir(), "m.oro")
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

var bigName = regexp.MustCompile(`\bbig\(`)

// together stages each program, in order.
func together(t *testing.T, srcs []string, target string, opt Options) []one {
	t.Helper()
	at := make([]int, len(srcs))
	for i := range at {
		at[i] = i
	}
	tg, p, err := compilePathIn(t, []string{"ORO_STAGE_ONLY=1"}, inOne(t, srcs, at), target, opt)
	if err != nil {
		t.Fatalf("the module of %d programs: %v", len(srcs), err)
	}
	byName := map[string]*Func{}
	for _, f := range p.Funcs {
		byName[f.Name] = f
	}
	out := make([]one, len(srcs))
	for i, s := range srcs {
		out[i] = one{tg, byName[fmt.Sprintf("t-run%d", i)], s}
	}
	return out
}

// oneUnit is a program lowered above the word, its bignums not yet chosen.
type oneUnit struct {
	bigUnit
	tg  *emit.Target
	src string
}

// unselectedTogether is lowerUnselectedAs of each program, in order, a module for each set they claim: above the word a program holds one set, enforced on all of it (ADR 0029), so programs of two would each be asked of the wider.
func unselectedTogether(t *testing.T, srcs []string, target, repr string) []oneUnit {
	t.Helper()
	sets := map[string][]int{}
	for i, s := range srcs {
		k := strings.Index(s, "export fn run(")
		sets[headSet.FindString(s[max(k, 0):])] = append(sets[headSet.FindString(s[max(k, 0):])], i)
	}
	out := make([]oneUnit, len(srcs))
	for _, is := range sets {
		var ss []string
		for _, i := range is {
			ss = append(ss, srcs[i])
		}
		tg, units, err := lowerUnselectedAs(t, inOne(t, ss, is), target, repr)
		if err != nil {
			t.Fatalf("a module of %d programs: %v\n%s", len(ss), err, strings.Join(ss, "\n"))
		}
		byName := map[string]bigUnit{}
		for _, u := range units {
			byName[u.f.Name] = u
		}
		for _, i := range is {
			u, ok := byName[fmt.Sprintf("t-run%d", i)]
			if !ok {
				t.Fatalf("not lowered:\n%s", srcs[i])
			}
			out[i] = oneUnit{u, tg, srcs[i]}
		}
	}
	return out
}

// headSet is an export's header, whose result is the set it claims.
var headSet = regexp.MustCompile(`^[^{]*`)
