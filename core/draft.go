package core

import (
	"slices"
)

// Draft is what a program compiled as a draft goes on without (ADR 0321): the claims neither proven nor run, by the name each has, as they are said. A nil one is no draft: every claim is proven, or the program refused.
type Draft struct {
	left map[string]string
	// ran are the claims run where they stand, by the name each has
	ran map[string]bool
	// Unproven are the definitions whose claims the way before did not prove, and why: the search is not made twice
	Unproven map[string]error
	// unheld are the parts of loops' invariants that are neither proven nor run, by the name each has, as they are said; and fresh is that one was found in this staging, whose loop had taken it as known
	unheld map[string]string
	fresh  bool
	// Cut is that the first way ended at a claim where the program has another way to be compiled, in which it may be proven
	Cut bool
	// Way is which of its compiles this is
	Way DraftWay
}

// DraftWay is how a draft is compiled: as the program is, and, where that is refused, with what is open run where it stands, or left; and where that is refused too, as the program is by every way it has.
type DraftWay int

const (
	DraftAsIs DraftWay = iota
	DraftRun
	DraftWhole // as the program is, by every way it has: only what is no draft's claims is left to say, so a draft is refused last
)

// Runs is whether claims are run and left, and Begins whether what is found open is run in the way after this one, whose refusal is the draft's: this one's is told to nobody.
func (d *Draft) Runs() bool   { return d != nil && d.Way == DraftRun }
func (d *Draft) Begins() bool { return d != nil && d.Way == DraftAsIs }

// NotProven keeps that a definition's claims were not proven, and why, and Before is what was kept of it.
func (d *Draft) NotProven(name string, why error) {
	if d.Unproven == nil {
		d.Unproven = map[string]error{}
	}
	d.Unproven[name] = why
}
func (d *Draft) Before(name string) (why error, ok bool) {
	if !d.Runs() {
		return nil, false
	}
	why, ok = d.Unproven[name]
	return why, ok
}

// Leave writes a claim down.
func (d *Draft) Leave(key, said string) {
	if d.left == nil {
		d.left = map[string]string{}
	}
	d.left[key] = said
}

// Has is whether the claim of that name was left, and Again forgets them all: the program is staged again.
func (d *Draft) Has(key string) bool { return d.left[key] != "" }
func (d *Draft) Again()              { d.left, d.ran, d.fresh = nil, nil, false }

// Ran writes down that the claim of that name is run where it stands, and RunHere is how many are.
func (d *Draft) Ran(key string) {
	if d == nil {
		return
	}
	if d.ran == nil {
		d.ran = map[string]bool{}
	}
	d.ran[key] = true
}
func (d *Draft) RunHere() int { return len(d.ran) }

// Unheld has a part of an invariant be stated by its loop no more, Holds is whether it is stated, and Fresh whether one was taken back in this staging.
func (d *Draft) Unheld(key, said string) {
	if d.unheld == nil {
		d.unheld = map[string]string{}
	}
	d.fresh = d.fresh || d.unheld[key] == ""
	d.unheld[key] = said
}
func (d *Draft) Holds(key string) bool { return d == nil || d.unheld[key] == "" }
func (d *Draft) Fresh() bool           { return d.fresh }

// Left are what the claims left say, in order, one said twice once.
func (d *Draft) Left() []string {
	return slices.Compact(slices.Sorted(func(yield func(string) bool) {
		for _, m := range []map[string]string{d.left, d.unheld} {
			for _, s := range m {
				if !yield(s) {
					return
				}
			}
		}
	}))
}
