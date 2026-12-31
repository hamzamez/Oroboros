package ir

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/emit"
)

// PrinterText is what a printer is given: the IR's text of the program (spec/ir.md §9), and after it how the target spells each operation the program calls, `(hosts (glsl.sin "sin(%0)") …)`, its operands by their places.
func PrinterText(tg *emit.Target, target string, fs []*Func) string {
	forms, ours := map[string]string{}, map[string]bool{}
	for _, f := range fs {
		ours[f.Name] = true
	}
	for _, f := range fs {
		f.Walk(func(r *Region) {
			for i := range r.Stmts {
				s := &r.Stmts[i]
				if p, ok := tg.Prims.Get(s.Name); s.Op == OCall && ok && !ours[s.Name] && p.Form != "" {
					at := make([]string, len(s.Args))
					for j := range at {
						at[j] = fmt.Sprintf("%%%d", j)
					}
					forms[s.Name] = emit.Fill(p.Form, at...)
				}
			}
		})
	}
	names := make([]string, 0, len(forms))
	for n := range forms {
		names = append(names, n)
	}
	slices.Sort(names)
	var b strings.Builder
	b.WriteString(Print(&Program{Target: target, Stage: StageP, Funcs: fs}))
	b.WriteString("(hosts")
	for _, n := range names {
		fmt.Fprintf(&b, "\n  (%s %q)", n, forms[n])
	}
	b.WriteString(")\n")
	// HOW THE TARGET SPELLS A SET OF ITS OWN, `pub set Picture = host "sampler2D"`, behind its operations: the types of the program's values are its text's, by the language's names, and the host's is the declarations'
	// (raylib's wall 38). Of a program that has none, nothing is written.
	if kinds := ownTypes(tg, fs); len(kinds) > 0 {
		b.WriteString("(types")
		for _, n := range kinds {
			fmt.Fprintf(&b, "\n  (%s %q)", n, tg.Types[n])
		}
		b.WriteString(")\n")
	}
	return b.String()
}

// ownTypes are the target's own sets that a value of fs is in, by name.
func ownTypes(tg *emit.Target, fs []*Func) []string {
	seen := map[string]bool{}
	in := func(ty string) {
		for _, n := range strings.FieldsFunc(ty, func(r rune) bool { return strings.ContainsRune(" (),", r) }) {
			if _, ok := tg.Types[n]; ok && strings.Contains(n, ".") {
				seen[n] = true
			}
		}
	}
	for _, f := range fs {
		for _, ty := range f.Types {
			in(ty)
		}
		for _, ty := range f.Results {
			in(ty)
		}
	}
	return slices.Sorted(maps.Keys(seen))
}
