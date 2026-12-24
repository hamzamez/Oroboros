package golang

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/ir/plan"
)

// AN OBJECT OF THE PROGRAM'S IS WRITTEN AS A PROGRAMMER WRITES ONE (ADR 0284): a type whose fields are what its functions read and whose methods are their text,
//
//	type oroStMainWriter struct{ v4 int }
//	func (o *oroStMainWriter) Write(v7 []byte) (int, error) { … o.v4 = … }
//
// where the call gives the object back at its return. It is declared once at the function's top, as a cell's copy is (function), and a cell its functions write is a field of it. As a struct of three
// closures sort.Sort took 1.28 times what a type written by hand takes, and a Writer over a counter 1.46 with three allocations for one (objects-2026-12-24). An object the host keeps stays the struct of
// functions its declaration's clause writes: the host makes zero values of its type (flag.PrintDefaults), whose methods answer their zeros.
type object struct {
	v, typ string // its variable and its type
	made   emit.Made
	fns    []*ir.Stmt
	fields []ir.V // what its functions read and it holds by value
	cells  []ir.V // the cells whose place it is
}

// PlantObjectOfClosures writes each as a struct of functions, as first built (TestAnObjectIsATypeOfItsOwn).
var PlantObjectOfClosures bool

// PlantFieldsAsFound names an object's fields as they were before the loops shared their variables (TestAnObjectOverALoopsResult).
var PlantFieldsAsFound bool

// findObjects gives by each call its objects, by each function's value its object, and by each cell the object it lies in.
func (p *printer) findObjects() {
	p.objects, p.method, p.cellIn = map[*ir.Stmt][]*object{}, map[ir.V]*object{}, map[ir.V]*object{}
	if PlantObjectOfClosures {
		return
	}
	named := map[string]int{}
	p.f.Walk(func(r *ir.Region) {
		for i := range r.Stmts {
			s := &r.Stmts[i]
			if s.Op != ir.OCall {
				continue
			}
			h := plan.HostCall(p.tg, s)
			q, ok := p.tg.Prims.Get(h.Name)
			if !ok {
				continue
			}
			for _, m := range q.Objs {
				if m.Kept {
					continue
				}
				o := &object{made: m}
				for _, at := range m.At {
					if at < len(h.Args) {
						if d := p.defs[h.Args[at]]; d != nil && d.Op == ir.OFn && p.pl.Uses[p.pl.Res(h.Args[at])] == 1 && !slices.Contains(o.fns, d) {
							o.fns = append(o.fns, d)
						}
					}
				}
				if len(o.fns) != len(m.At) {
					continue
				}
				o.typ = "oro" + emit.ExportName(p.f.Name) + m.Name
				if named[m.Name]++; named[m.Name] > 1 {
					o.typ += fmt.Sprint(named[m.Name])
				}
				o.v = p.name(o.fns[0].Res[0]) + "o"
				p.objects[s] = append(p.objects[s], o)
				seen := map[ir.V]bool{}
				for _, f := range o.fns {
					p.method[f.Res[0]] = o
					lent := make([]ir.V, len(f.Args))
					for k, a := range f.Args {
						lent[k] = p.pl.Res(a)
					}
					for _, v := range append(lent, plan.Captured(p.pl, f.Sub[0])...) {
						if seen[v] {
							continue
						}
						seen[v] = true
						d := p.defs[v]
						switch {
						case p.pl.Const[v] != nil || p.folded[v] != nil:
						case d != nil && (d.Op == ir.OCellRef || d.Op == ir.OCellFresh) && p.cellIn[v] == nil:
							p.cellIn[v] = o
							o.cells = append(o.cells, v)
						default:
							o.fields = append(o.fields, v)
						}
					}
				}
			}
		}
	})
	for v, o := range p.cellIn {
		p.rename[v] = "&" + o.v + "." + p.name(v)
	}
}

// at is what a reference refers to.
func at(ref string) string {
	if x, ok := strings.CutPrefix(ref, "&"); ok {
		return x
	}
	return "*" + ref
}

// objectAt fills an object where its call is, writes its type and its methods beside the function, and gives the call's text with the object in the place of the clause's.
func (p *printer) objectAt(o *object, form string) string {
	var t strings.Builder
	out, ind, was := p.b, p.ind, p.rename
	p.rename = map[ir.V]string{}
	for v, n := range was {
		p.rename[v] = n
	}
	// a value is the variable it is held in by now: a loop's result, found as its own value, has become the loop's variable (merge.oro's tables)
	if !PlantFieldsAsFound {
		var held []ir.V
		for _, v := range o.fields {
			if r := p.pl.Res(v); !slices.Contains(held, r) {
				held = append(held, r)
			}
		}
		o.fields = held
	}
	for _, v := range o.fields {
		p.rename[v] = "o." + p.name(v)
	}
	for _, v := range o.cells {
		p.rename[v] = "&o." + p.name(v)
	}
	for k, f := range o.fns {
		p.b, p.ind = strings.Builder{}, 0
		p.function_(f, o.made.Given[k], func(params, result string) string {
			if result != "" {
				result += " "
			}
			return fmt.Sprintf("func (o *%s) %s(%s) %s{", o.typ, o.made.Hosts[k], params, result)
		})
		t.WriteString("\n" + unreadSaid(p.b.String()))
	}
	p.b, p.ind, p.rename = out, ind, was
	text := "type " + o.typ + " struct {\n"
	named := func(v ir.V) bool { // a value a claim alone speaks of is in no method's text
		return regexp.MustCompile(`\bo\.` + p.name(v) + `\b`).MatchString(t.String())
	}
	for _, v := range o.fields {
		if named(v) {
			p.line("%s.%s = %s", o.v, p.name(v), p.ref(v))
			text += "\t" + p.name(v) + " " + p.typeOf(v) + "\n"
		}
	}
	for _, v := range o.cells {
		text += "\t" + p.name(v) + " " + p.hostTy(core.CellElem(p.f.Types[v])) + "\n"
	}
	p.types += "\n" + text + "}\n" + t.String()
	return strings.Replace(form, o.made.Text, "&"+o.v, 1)
}
