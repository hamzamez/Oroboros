package emit

import (
	"github.com/hamzamez/oroboros/core"
)

// A HOST DECLARATION IS A DEFINITION WITH A HOST BODY — docs/spec/abstract.md
// §2.6, ADR 0051 (step 1c).
//
// A target file's `sig` claims each parameter's set, the result's set, a
// precondition and a postcondition, and is realized by a template: it is a
// definition whose λ carries those claims and whose body is the host's. The
// claim is an axiom, checked against the host (ADR 0022). hostDef reads the
// declaration into that tree, and core.HostSig (D) writes today's `sig` back,
// which parseSig reads: every declaration a target holds has passed through
// its tree, and the primitive it becomes is the one it always was (Theorem D3,
// checked on every target file by TestHostDeclarationsAreDefinitions).
//
// USAGE IS A MODE (ADR 0050, decision 2): `(buffer V)` is a table bound
// linearly, `(cell T)` a parameter the host writes by value-result, inout
// (ADR 0048), and `(array (cell T))` on a variadic declaration's list is inout
// on each trailing argument (ADR 0046). A former anywhere deeper than a
// parameter, the result, or a tuple result's component stays in its set.

// hostDef reads one declaration, `p` being what parseSig made of it: core's reading, with p's facts.
func hostDef(f *core.Term, p Prim, path string) (*core.DefDecl, error) {
	if formWord(f) == "const" {
		s, err := constSig(f, path)
		if err != nil {
			return nil, err
		}
		f = s
	}
	return core.HostDefOf(f, p.Name, p.Names, len(p.Args), p.Static, p.Variadic, path)
}

// declaredPrim is the primitive a declaration becomes: today's reading of it,
// which reports any refusal where it always was, then the declaration read into
// its tree, and the primitive read off the `sig` D writes back.
func declaredPrim(f *core.Term, path string) (Prim, error) {
	p, err := parseSig(f, path)
	if err != nil {
		return Prim{}, err
	}
	def, err := hostDef(f, p, path)
	if err != nil {
		return Prim{}, err
	}
	return parseSig(core.HostSig(def), path)
}
