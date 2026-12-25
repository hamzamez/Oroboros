package ir

import (
	"reflect"
	"testing"

	"github.com/hamzamez/oroboros/planted"
)

// A CLONE SHARES NO LIST OF NAMES with what it is of: a name changed in one is not changed in the other. Every such list a statement and a region have is asked, whatever joins them later.
func TestACloneSharesNothing(t *testing.T) {
	planted.Beside(t)
	names := reflect.TypeOf([]V(nil))
	full := func(x reflect.Value) {
		for i := range x.NumField() {
			if x.Type().Field(i).Type == names {
				x.Field(i).Set(reflect.ValueOf([]V{1, 2}))
			}
		}
	}
	shared := func() (is []string) {
		s, r := Stmt{Op: OTabulate}, Region{T: TYield, Pis: []Pi{{V: 1, Of: 2}}}
		full(reflect.ValueOf(&s).Elem())
		full(reflect.ValueOf(&r).Elem())
		r.Stmts = []Stmt{s}
		c := cloneRegion(&r)
		for _, p := range [][2]reflect.Value{{reflect.ValueOf(r), reflect.ValueOf(*c)}, {reflect.ValueOf(r.Stmts[0]), reflect.ValueOf(c.Stmts[0])}} {
			for i := range p[0].NumField() {
				if f := p[0].Type().Field(i); f.Type == names {
					if p[1].Field(i).Len() != 2 {
						t.Errorf("%s.%s is lost by a clone", p[0].Type(), f.Name)
					} else if p[0].Field(i).Pointer() == p[1].Field(i).Pointer() {
						is = append(is, p[0].Type().String()+"."+f.Name)
					}
				}
			}
		}
		if &r.Pis[0] == &c.Pis[0] || &r.Stmts[0] == &c.Stmts[0] {
			is = append(is, "Pis or Stmts")
		}
		return is
	}
	if got := shared(); len(got) > 0 {
		t.Errorf("a clone and what it is of share %v", got)
	}
	if !planted.Due(t) {
		return
	}
	PlantCloneSharesStorage = true
	got := shared()
	PlantCloneSharesStorage = false
	if len(got) != 1 || got[0] != "ir.Stmt.Store" {
		t.Errorf("PlantCloneSharesStorage: shares %v", got)
	}
}
