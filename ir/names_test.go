package ir

import "testing"

// A RENAMING REACHES EVERYTHING A STATEMENT READS (ir/names.go): its operands, a table's storage, a region's exit, its condition and its tests; through a chain of names, and in no list another function holds.
func TestARenamingReachesTheStorage(t *testing.T) {
	shared := []V{3}
	made := func() *Func {
		return &Func{Types: make([]string, 9), Body: &Region{Pis: []Pi{{V: 4, Of: 3, Other: 2}}, T: TBranch, Cond: 3,
			Stmts: []Stmt{{Op: OTabulate, Args: shared, Store: []V{3, 0}, Res: []V{5}}},
			Then:  &Region{T: TYield, Args: []V{3, 5}}, Else: &Region{T: TYield, Args: []V{4}}}}
	}
	is := names{3: 2, 2: 1}
	f := made()
	f.rename(is)
	s := f.Body.Stmts[0]
	if s.Args[0] != 1 || s.Store[0] != 1 || s.Store[1] != 0 || f.Body.Cond != 1 || f.Body.Pis[0].Of != 1 || f.Body.Pis[0].Other != 1 || f.Body.Then.Args[0] != 1 || f.Body.Then.Args[1] != 5 || f.Body.Else.Args[0] != 4 {
		t.Errorf("not every name is read by its value: %+v", f.Body)
	}
	if shared[0] != 3 {
		t.Error("a list another function holds is renamed too")
	}
	PlantStoreNotRenamed = true
	defer func() { PlantStoreNotRenamed = false }()
	f = made()
	f.rename(is)
	if f.Body.Stmts[0].Store[0] == 1 {
		t.Error("with the fault the storage is to keep its name")
	}
}
