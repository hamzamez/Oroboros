package ir

import (
	"errors"
	"math/big"
	"math/rand"
)

// SeenOf runs f n times on random arguments and gives the least and the most each integer of it was, and each table's length, over runs that break nothing it assumes. A run goes to its end or to what the interpreter has no meaning of, and what a value was up to there it was. For a test outside the package (judged_test.go).
func SeenOf(f *Func, r *rand.Rand, n int) (ints, longs map[V][2]*big.Int) {
	ints, longs = map[V][2]*big.Int{}, map[V][2]*big.Int{}
	join := func(m map[V][2]*big.Int, v V, x *big.Int) {
		s, ok := m[v]
		if !ok {
			m[v] = [2]*big.Int{x, x}
			return
		}
		if x.Cmp(s[0]) < 0 {
			s[0] = x
		}
		if x.Cmp(s[1]) > 0 {
			s[1] = x
		}
		m[v] = s
	}
	for k := 0; k < n; k++ {
		args, ok := randomArgs(r, f)
		if !ok {
			return
		}
		seen := func() (seen map[V]*obs) {
			in := &interp{f: f, env: make([]cval, f.NV()), seen: map[V]*obs{}, after: func(s *Stmt, env []cval) {
				if s.Op == OAssume && !env[s.Args[0]].b {
					panic(errOutside)
				}
			}}
			defer func() {
				if e, ok := recover().(error); ok && errors.Is(e, errUnsupported) {
					seen = in.seen
				}
			}()
			for i, p := range f.Params {
				in.bind(p, args[i])
			}
			in.region(f.Body)
			return in.seen
		}()
		for v, o := range seen {
			for _, x := range o.ints {
				join(ints, v, x)
			}
			for _, l := range o.lens {
				join(longs, v, big.NewInt(int64(l)))
			}
		}
	}
	return
}
