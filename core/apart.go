package core

import "strings"

// THE PROGRAM'S SIGNATURE AND THE TARGET'S REALIZATION ARE KEPT APART (ADR 0161).
//
// A definition is a definitional extension, a FRESH symbol (Shoenfield §4.6, ADR
// 0021). A program over a target is the colimit of two theories that share Σ_L,
// and a colimit identifies only what the shared part identifies (Burstall and
// Goguen's CLEAR, 1977): a symbol of one component that happens to be spelled
// like a symbol of the other stays a different symbol. So the program's
// `big_of` is not the target's inclusion ℤ ← S, whose spelling it shares, and
// the pushout renames the clash.
//
// R_T, the names a printing target declares bare outside Σ_L, is what ρ writes
// after the program's meaning is fixed: it is hidden from the program, as a
// specification's `hide` removes a symbol from its export signature. So:
//
//   - a definition of a name in R_T is the program's own, under a name R_T does
//     not hold (`n#own`), shown and exported as written;
//   - a use of a name in R_T that nothing defines is not bound;
//   - the one bare name a program may use without a definition is the Prelude's.

// OwnSuffix marks a definition renamed off the target's realization. A program
// cannot write `#`, so the name is fresh.
const OwnSuffix = "#own"

// Prelude is what a printing target declares bare, outside Σ_L, and a program may
// call with no definition: `decimal`, ℤ's one rendering (ADR 0147). It is no
// operation symbol, since no reader or expansion writes it, so a module's own
// `decimal` shadows it as any definition shadows a prelude's name: num.decimal
// has for years, and the root module now reads the same.
var Prelude = map[string]bool{"decimal": true}

// CompilerOps is the part of R_T no target need declare: the operators the IR's
// representation and storage passes write as a call and read back by name. On
// windows `big-mod` is a limb instance's name and `release` a region's death, so a
// program's kept `big_mod` crashed the limb pass, and a kept `release` of three
// arguments would be read as a death. TestTheCompilersCallsAreListed holds this
// set against the IR's source.
var CompilerOps = func() map[string]bool {
	m := map[string]bool{}
	for _, n := range strings.Fields(`
		big+ big- big* big/ big% big< big<= big> big>= big= big& big| big⊕ big~ big<< big>>
		big-mod big-of big-of! big-of-small big-word big-unsigned big-box big%-small big-fit big-fit-signed decimal
		u64+ u64- u64* u64/ u64% u64< u64<= u64> u64>= u64= u64& u64| u64^ u64<< u64>>
		u64-of int-of-u64 big-of-u64 pair-bigint pair-box pair-hi pair-lo
		release release-keys release-strings release-numeral map-grow maps-grow discard reuse reuse-raw reuse-fit reuse-fit-raw alloc-raw alloc-frame alloc-frame-raw release-frame alloc-frame-fixed alloc-frame-fixed-raw release-frame-fixed`) {
		m[n] = true
	}
	return m
}()

// TargetTheory is what loading a program needs of its target: D_T, its library,
// and R_T, the names that are its realization.
type TargetTheory interface {
	Library() TargetDefs
	Realizes(name string) bool
	// Hides says a target module's member is the target's own, not in the interface it marks `pub` (ADR 0078)
	Hides(path, name string) bool
	// Member says a target module declares name in its block: inside that module, a bare name is its own (ADR 0021)
	Member(path, name string) bool
	// Denotes is the symbol a bare name of R_T stands for: the declaration its one stated realization names, else itself
	Denotes(name string) string
}

// PlainTheory is a target's library with no realization: a test's.
type PlainTheory TargetDefs

// Library is D_T.
func (t PlainTheory) Library() TargetDefs { return TargetDefs(t) }

// Realizes holds of no name.
func (PlainTheory) Realizes(string) bool { return false }

// Hides holds of no name.
func (PlainTheory) Hides(string, string) bool { return false }

// Member holds of no name.
func (PlainTheory) Member(string, string) bool { return false }

// Denotes is the name itself.
func (PlainTheory) Denotes(n string) string { return n }

// qualified is the name a member of m has in the program: qualify's, and for a
// definition kept apart its fresh symbol.
func (m *Module) qualified(n string) string {
	if m.apart[n] {
		return qualify(m.Path, n+OwnSuffix)
	}
	return qualify(m.Path, n)
}

// keepApart renames the root module's definitions off R_T and hides R_T from
// every module the target did not contribute to. Only the root needs renaming: a
// member of any other module is already qualified by its path.
func (m *Module) keepApart(th TargetTheory) {
	if th == nil {
		return
	}
	if m.Path == "" {
		for _, n := range m.Order {
			if th.Realizes(n) {
				if m.apart == nil {
					m.apart = map[string]bool{}
				}
				m.apart[n] = true
			}
		}
	}
	if !m.glued {
		m.hidden = func(n string) bool { return th.Realizes(n) && !Prelude[n] }
		m.private = th.Hides
	}
	if m.Path != "" {
		m.member = func(n string) bool { return th.Member(m.Path, n) }
	}
	// A TARGET'S MODULE IS OPEN, glued from fragments and layers, and so is its root: a bare name both give, as two
	// symbols, is refused where it is written (ADR 0218), the module's own as a type's. A program's module is one
	// file, and its one enclosing scope the language's, which no fragment extends: there the nearest binder wins.
	if m.glued && m.Path != "" {
		m.ambiguous = func(n string) bool {
			return !PlantNearestWins && th.Realizes(n) && th.Denotes(n) != qualify(m.Path, n)
		}
	}
}

// PlantNearestWins resolves a bare name to its nearest declaration whatever lies beyond it, lexical shadowing in
// an open scope: a declaration a fragment adds between a use and its binder rebinds the use in silence
// (TestABareNameTwoScopesGiveIsRefused, TestATargetModulesOwnNameTheRootGivesIsRefused).
var PlantNearestWins bool
