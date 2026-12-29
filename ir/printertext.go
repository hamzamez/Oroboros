package ir

import (
	"fmt"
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
	return b.String()
}
