package core

import ()

// docs/spec/tables.md. A table is A FUNCTION WITH A KNOWN FINITE DOMAIN, and
// everything below follows from taking that literally:
//
//	(array e…)   a graph — an extensional presentation
//	(table n f)  a rule  — an intensional one, with NO MEMORY
//	(len t)      the domain bound
//	(t i)        the element at i — APPLICATION, not a named operation
//
// These tests pin the reducer's half. The emitters' half is in emit/.

func tableEnv() *Env {
	e := &Env{Defs: map[string]*Term{}, Prim: map[string]bool{}, Pure: map[string]bool{}, Word: testJS}
	for _, n := range []string{"array", "table", "len", "if", "let", "loop", "=", "+"} {
		e.Prim[n], e.Pure[n] = true, true
	}
	return e
}
