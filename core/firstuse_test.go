package core

// markVersion renames the λ binder x to a version's name: binders are hints
// over a closed body, so only the hint changes.
func markVersion(t *Term, x string) *Term {
	if t == nil {
		return nil
	}
	c := *t
	if t.Kind == KFn {
		c.Params = append([]string(nil), t.Params...)
		for i, p := range c.Params {
			if p == x {
				c.Params[i] = VersionPrefix + x
			}
		}
	}
	if len(t.Kids) > 0 {
		c.Kids = make([]*Term, len(t.Kids))
		for i, k := range t.Kids {
			c.Kids[i] = markVersion(k, x)
		}
	}
	return &c
}
