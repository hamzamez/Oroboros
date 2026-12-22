// Package known is what the prover takes as known, and where (carried-research §2.3, the first of its core). A fact is a formula and what it rests on, places of the function; it holds at a point where each was come to. It is made by one of the rules here and by nothing else, and a question's facts are added to by a fact
// and by nothing else: the fields are not exported, so a formula taken as known with no word of where is not a program of Go. What a place is worth at a point is worked out here alone.
//
// THE FORMULA IS BELIEVED, ITS PLACE IS NOT ASKED FOR TWICE. Whether a statement says what a rule of the prover reads off it, no type says: that is run (ir/factrun_test.go).
package known

import "github.com/hamzamez/oroboros/presburger"

// Place is a region of a function: its whole body, an arm, a loop's body, a table's rule.
type Place struct {
	up   *Place // the region it is in
	of   *Place // the region of the statement it is a part of; nil for the body
	came func() *presburger.Formula
	was  *presburger.Formula
}

// Body is a function's, which every run comes to.
func Body() *Place { return &Place{} }

// Part is a region of a statement in p, came what its being come to is, where the statement was: that it was left by an exit inside it.
func (p *Place) Part(came func() *presburger.Formula) *Place {
	return &Place{up: p, of: p, came: came}
}

// Arm is a region p ends with, of the same statement as p.
func (p *Place) Arm(came func() *presburger.Formula) *Place {
	return &Place{up: p, of: p.of, came: came}
}

// Point is a place in a region, past its statement at; its head is past −1.
type Point struct {
	in *Place
	at int
}

func (p *Place) Head() Point       { return Point{p, -1} }
func (p *Place) Past(at int) Point { return Point{p, at} }

// Fact is a formula and the points it rests on. The zero Fact says nothing, and may not be added.
type Fact struct {
	f  *presburger.Formula
	at []Point
}

// Said is what a statement, an arm's condition or a loop's head says, past the point where it does.
func Said(p Point, f *presburger.Formula) Fact { return Fact{f, []Point{p}} }

// Always is what no statement says: a law of arithmetic, a function's equation under its domain, or that equal things are equal, of whatever values its names have.
func Always(f *presburger.Formula) Fact { return Fact{f: f} }

// From is what follows from facts, or is an instance of them: it rests on all that they do.
func From(f *presburger.Formula, of ...Fact) Fact {
	out := Fact{f: f}
	for _, x := range of {
		out.at = append(out.at, x.at...)
	}
	return out
}

// Formula is what the fact says, without where.
func (x Fact) Formula() *presburger.Formula { return x.f }

// Set is what is known at a point, which is past each region on the way to it up to a statement.
type Set struct {
	on   map[*Place]int
	from *Place
	fs   []*presburger.Formula
	told map[told]bool
}

// told is a fact as it was said: the formula and the one point it rests on, the zero Point where it rests on none.
type told struct {
	f  *presburger.Formula
	at Point
}

// At is what is known at a point, its way the points from it outward. The way may begin at an arm: what is above is come to, where the arm is.
func At(way []Point) *Set {
	s := &Set{on: map[*Place]int{}}
	for i, p := range way {
		if i == 0 {
			s.from = p.in
		}
		s.on[p.in] = p.at
	}
	return s
}

// On is whether p is on the way to the point, and the statement the way leaves it at.
func (s *Set) On(p *Place) (int, bool) {
	at, ok := s.on[p]
	return at, ok
}

// Here is whether a fact said at p is known at the point with no condition.
func (s *Set) Here(p Point) bool {
	at, on := s.on[p.in]
	return on && p.at < at
}

// Add takes a fact, under the condition that what it rests on was come to. One of a statement still to come is not known, and not added; one told already is
// known, and known once: what a choice of four results ended with was told for each of them, and in what each arm knew again, 4⁴ times at four choices deep
// (bigcompile-2026-12-23).
func (s *Set) Add(x Fact) (*presburger.Formula, bool) {
	if x.f == nil {
		panic("known: a fact that says nothing")
	}
	if len(x.at) <= 1 {
		k := told{f: x.f}
		if len(x.at) == 1 {
			k.at = x.at[0]
		}
		if s.told[k] {
			return nil, false
		}
		if s.told == nil {
			s.told = map[told]bool{}
		}
		s.told[k] = true
	}
	f := x.f
	for _, p := range x.at {
		if at, on := s.on[p.in]; on {
			if p.at >= at {
				return nil, false
			}
			continue
		}
		if c := s.reached(p.in); c != nil {
			f = presburger.Or(presburger.Not(c), f)
		}
	}
	s.fs = append(s.fs, f)
	return f, true
}

// Suppose takes what is to be refuted, or is supposed for the sake of it.
func (s *Set) Suppose(f *presburger.Formula) { s.fs = append(s.fs, f) }

// Follows takes a consequence of what the set has.
func (s *Set) Follows(f *presburger.Formula) { s.fs = append(s.fs, f) }

// All are the formulas known, which are not to be written.
func (s *Set) All() []*presburger.Formula { return s.fs[:len(s.fs):len(s.fs)] }

func (s *Set) Len() int { return len(s.fs) }

// reached is that a region was come to: nil where it is on the way, and else that each statement it is inside of was left by an exit in it.
func (s *Set) reached(p *Place) *presburger.Formula {
	if _, on := s.on[p]; on || p == nil || p.came == nil {
		return nil
	}
	for at := s.from; at != nil; at = at.up { // above where this question's own way begins
		if at == p {
			return nil
		}
	}
	if p.was == nil {
		p.was = p.came()
	}
	c := p.was
	if outer := s.reached(p.of); outer != nil {
		c = presburger.And(c, outer)
	}
	return c
}
