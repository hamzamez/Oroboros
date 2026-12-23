package core

import (
	"fmt"
	"sort"
	"strings"
)

// A SET IS DEFINED BY WHAT IS DEFINED ALREADY (theories.md §1.3, type-algebra.md §3.1): the relation "a constructor of A carries a B" is well founded, so
// no path of it comes back. A set that carries itself was refused where it is read, and two that carry each other, `set A = 'a(B) ∪ 'z` and `set B = 'b(A)
// ∪ 'y`, ended the compiler, which looks through them for a claim and had no end. All of a program's are known here, a library's among them, and a path of
// any length is asked.

// wellFounded refuses the first cycle among the variants, said by the names on it.
func wellFounded(sums map[string]*Sum) error {
	names := make([]string, 0, len(sums))
	for n := range sums {
		names = append(names, n)
	}
	sort.Strings(names)
	type step struct{ set, tag, carries string }
	var path []step
	done, on := map[string]bool{}, map[string]int{}
	var walk func(n string) error
	walk = func(n string) error {
		if at, open := on[n]; open {
			var said []string
			for _, s := range path[at:] {
				said = append(said, fmt.Sprintf("%s's '%s carries a %s", ShowSet(s.set), s.tag, ShowSet(s.carries)))
			}
			return fmt.Errorf("set %s is defined by itself, which the language has not: %s. Recursive data is a flat table and indices into it (type-algebra.md §3.1)",
				ShowSet(n), strings.Join(said, ", and "))
		}
		if done[n] {
			return nil
		}
		on[n] = len(path)
		for _, v := range sums[n].Variants {
			for _, m := range strings.FieldsFunc(v.Payload, func(r rune) bool { return r == ' ' || r == '(' || r == ')' || r == ',' }) {
				if sums[m] == nil {
					continue
				}
				path = append(path, step{n, v.Name, m})
				if err := walk(m); err != nil {
					return err
				}
				path = path[:len(path)-1]
			}
		}
		delete(on, n)
		done[n] = true
		return nil
	}
	for _, n := range names {
		if err := walk(n); err != nil {
			return err
		}
	}
	return nil
}
