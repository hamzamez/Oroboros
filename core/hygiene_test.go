package core

// faithful reports the first place where opening a term by its hints — which
// is what every consumer of a residual does — would make a name mean something
// its index does not: a reference whose binder is shadowed, by hint, by a
// nearer binder, or a free name equal to an enclosing binder's hint.
//
// It resolves each variable TWICE and compares: once by index (the truth) and
// once by name (what `Body()` gives the checker and the backends). That is an
// independent statement of the property hygiene.go establishes, not a copy of
// its algorithm.
func faithful(t *Term) (string, bool) {
	var scope [][]string
	var walk func(t *Term) (string, bool)
	walk = func(t *Term) (string, bool) {
		switch t.Kind {
		case KBound:
			if t.Depth >= len(scope) {
				return "", true
			}
			target := len(scope) - 1 - t.Depth
			name := scope[target][t.Index]
			for lvl := len(scope) - 1; lvl > target; lvl-- {
				for _, p := range scope[lvl] {
					if p == name {
						return "the reference to " + name + " is captured by a nearer binder of the same hint", false
					}
				}
			}
		case KName:
			for _, ps := range scope {
				for _, p := range ps {
					if p == t.Name {
						return "the free name " + t.Name + " is captured by a binder of the same hint", false
					}
				}
			}
		case KFn:
			scope = append(scope, t.Params)
			why, ok := walk(t.Kids[0])
			scope = scope[:len(scope)-1]
			return why, ok
		case KApp:
			for _, k := range t.Kids {
				if why, ok := walk(k); !ok {
					return why, ok
				}
			}
		}
		return "", true
	}
	return walk(t)
}
