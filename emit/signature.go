package emit

import "github.com/hamzamez/oroboros/core"

// WHAT A CALL DOES WITH THE MEMORY IT IS GIVEN (ADR 0261 item 1).
//
// A call is one triple, {P} r̄ = f(x̄) {Q} (ADR 0084 item 2, 0191 item 1). Of each parameter with memory it says two things: whether the call may
// WRITE it, and whether it may KEEP it, a part of it held by the host or by an answer once the call is over; and of each answer, whether its
// memory is NEW. The two are a product of two orders of two elements, and what a declaration leaves unsaid is its top, written and kept: a claim
// forgotten refuses or leaks, and never lies. The modes and the claims are written as they are, and each means a row:
//
//	nothing        written, kept        linear, inout   written, not kept
//	x' == x        not written, kept    inout kept      written, kept
//	x' ↦ _         written, not kept    pure            not written; kept by an answer alone, and by none where x' ↦ _
//	both           neither
//
// Every reader asks these, and none a flag of the declaration: Writes, and Left, who has it once the call is over.

// Writes is whether the call may write the memory it is given as parameter i. A parameter past the declared ones, a variadic's list written out, is unsaid.
func (p Prim) Writes(i int) bool {
	switch {
	case p.Program, containsInt(p.InStructs, i):
		return false // the frame rule: what a function of the program is lent it reads and gives back (ADR 0101, W13); and `_In_`: a fresh copy the host only reads (llvm.md §6b)
	case p.exclusive(i):
		return true // lent and returned
	}
	x := p.nameOf(i)
	if PlantUnsaidIsNothing && !p.Unwritten[x] && !p.Back[x] {
		return false
	}
	return !p.Unwritten[x] && (!p.Pure || PlantPureNotUnwritten)
}

// keeps is whether what it is given as parameter i, or a part of it, is held once it is over, by whoever it is: what Left makes of the declaration's own words.
func (p Prim) keeps(i int) bool {
	switch {
	case p.Program:
		return i < len(p.Holds) && p.Holds[i]
	case containsInt(p.InStructs, i):
		return false
	case p.exclusive(i):
		return p.Kept[i]
	}
	x := p.nameOf(i)
	if PlantUnsaidIsNothing && !p.Unwritten[x] && !p.Back[x] {
		return false
	}
	return !p.Back[x]
}

// exclusive is a linear or `inout` parameter.
func (p Prim) exclusive(i int) bool {
	return i < len(p.Args) && (core.IsBuffer(p.Args[i]) || core.IsCell(p.Args[i]))
}

// nameOf is parameter i's name, "" where it has none, which no claim is of.
func (p Prim) nameOf(i int) string {
	if i < len(p.Names) {
		return p.Names[i]
	}
	return ""
}

// Left is who has what a call was given once the call is over. Each way is one, and whoever asks what may still read, write or end it asks this (ownership-research §6, step 5).
type Left uint8

const (
	LeftBack   Left = iota // whoever gave it, and nobody else has a part of it
	LeftGone               // nobody: the call gave it up, `where x ↦ _`
	LeftAnswer             // an answer has it, or a part of it, and nobody else beside who gave it: `ensure k ↦ x`, or a pure call's, which has nowhere else to put it
	LeftAnyone             // the host, another process, or what the program keeps for longer
)

// Left is parameter i's.
func (p Prim) Left(i int) Left {
	_, held := p.Holding[i]
	switch {
	case p.Takes[i]:
		return LeftGone
	case p.Kind == ProcessKind:
		return LeftAnyone
	case held:
		return LeftAnswer
	case !p.keeps(i):
		return LeftBack
	case p.Pure && !p.Program:
		return LeftAnswer
	}
	return LeftAnyone
}

// Gives reports that answer j's memory is new, `ensure r ↦ _`: no other name has it.
func (p Prim) Gives(j int) bool {
	for _, n := range p.New {
		if n == -1 || n == j {
			return true
		}
	}
	return false
}

// HostCall reports a call of the host's as a declaration writes it, which the signature's defaults are about: not a function of the program, and no
// operation of the language's own.
func (p Prim) HostCall() bool {
	return !p.Program && (p.Form != "" || p.CSym != "") && (p.Kind == "expr" || p.Kind == "stmt")
}

// Under is a place among a call's answers, or its arguments (TakesUnder), and what is known of the number there.
type Under struct {
	Answer int
	When   When
}

// Tells reports a call that says what it gives or takes: the host's, by its declaration, and a body's of the program, by its header or by what was found of it (eval/bodies.go).
func (p Prim) Tells() bool {
	return p.HostCall() || p.Program && len(p.New)+len(p.Takes) > 0 && !PlantBodyUnheard
}

// PlantBodyUnheard asks nothing of a caller for what a body gives it (TestABodyGivesWhatItWasGiven).
var PlantBodyUnheard bool

// PlantUnsaidIsNothing reads a parameter a declaration does not name as neither written nor kept, the bottom of the order for its top.
var PlantUnsaidIsNothing bool
