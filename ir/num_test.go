package ir

import (
	"strings"
	"testing"
)

// lowerFuncs is a program's exports as the compiler that ships stages them (viagen_test.go), in their names' order, with
// numbers selected when numbers is set (numbers.go): the IR the decision reads. A refused program is the compiler's reason.
func lowerFuncs(t testing.TB, src, target string, numbers bool) ([]*Func, error) {
	t.Helper()
	c, err := compiledAt(t, target, src)
	if err != nil {
		return nil, err
	}
	var out []*Func
	for _, n := range c.Names {
		if !strings.HasPrefix(n, "t-") {
			continue
		}
		f := c.A[n]
		if numbers {
			if _, err := SelectNumbers(c.Target, f); err != nil {
				return nil, err
			}
		}
		out = append(out, f)
	}
	return out, nil
}
