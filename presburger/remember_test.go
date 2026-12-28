package presburger

import (
	"fmt"
	"math/rand"
	"testing"
	"time"
)

// AN ANSWER IS OF ITS QUESTION AND NOT OF WHAT WAS ASKED BEFORE IT: a context that has read a hundred other questions searches as a new one does, choice for choice, so what one compile stored is what another would find.
// And a search that is told its answer says it, forgets what it had in hand, and goes on to answer the next question as it would have.
func TestAnAnswerIsOfNoHistory(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	question := func() []*Formula {
		var fs []*Formula
		v := func() Lin { return Var(fmt.Sprint("v", r.Intn(6))) }
		one := func() *Formula {
			return Ge(v().Add(v(), int64(r.Intn(5)-2)).Add(Const(int64(r.Intn(21)-14)), 1))
		}
		for n := 3 + r.Intn(8); n > 0; n-- {
			f := one()
			if r.Intn(2) == 0 {
				f = Or(f, one(), one())
			}
			fs = append(fs, f)
		}
		return fs
	}
	type search struct {
		r           Result
		made, steps int
	}
	of := func(c *Context, fs []*Formula) (s search) {
		quickEnded = func(q *quick) { s.made += q.made; s.steps += q.steps }
		defer func() { quickEnded = nil }()
		s.r = c.Quick(fs)
		return s
	}
	old, seen := NewContext(), map[Result]int{}
	for i := 0; i < 400; i++ {
		fs := question()
		if i%3 == 0 { // told an answer in the middle of it, a wrong one, to see that it is given and leaves nothing
			told := Result(i % 2)
			if g := old.Remembering(fs, 0, func() (Result, bool) { return told, true }); g != told {
				t.Fatalf("told %v, a search says %v", told, g)
			}
		}
		a, b := of(NewContext(), fs), of(old, fs)
		if a != b {
			t.Fatalf("question %d: %+v in a new context, %+v in one that has answered others", i, a, b)
		}
		if g := old.Remembering(fs, time.Hour, func() (Result, bool) { t.Fatal("a short question looked"); return 0, false }); g != a.r {
			t.Fatalf("question %d: %v remembering, %v not", i, g, a.r)
		}
		seen[a.r]++
	}
	if seen[Unsat] < 40 || seen[Sat] < 40 {
		t.Errorf("the questions were all of one kind: %v", seen)
	}
}
