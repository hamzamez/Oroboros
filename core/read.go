package core

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	unicodenorm "golang.org/x/text/unicode/norm"
)

// What every reader shares, now that the surface is J (jparse.go) and the IR's
// text the raw reader's (raw.go): a source's validity (core-0 §1.1: UTF-8, NFC,
// no bidirectional control), identifiers per UAX #31 plus a fixed set of
// symbol characters, the declaration forms the loader reads (toForm), sums,
// and the type strings. Names are case-SENSITIVE for identity; case carries
// no meaning.

// Bidirectional overrides and isolates. Rejecting these closes Trojan Source
// (CVE-2021-42574): source that displays differently than it parses.
func isBidiControl(r rune) bool {
	switch r {
	case 0x202A, 0x202B, 0x202C, 0x202D, 0x202E, // embeddings and overrides
		0x2066, 0x2067, 0x2068, 0x2069: // isolates
		return true
	}
	return false
}

// `.` is NOT here. It is the qualifier separator (modules.md §3), and it was
// free to reserve because no name in targets/ or examples/ contained one.
// `/` stays an ordinary identifier character, so a module path like `go/strings`
// is a single segment rather than a compound.
// `%&|^~` were added when targets began declaring their host's operators under
// the host's own names — `go.%`, `go.&`, `go.|`. A target module that has to
// rename `%` to `rem` is teaching the reader's limitations rather than the
// host's, which is the opposite of what a parasite target file is for.
const symbolChars = "-+*/<>=!?_%&|^~⊕"

func isIdentStart(r rune) bool {
	if strings.ContainsRune(symbolChars, r) {
		return true
	}
	// Approximation of UAX #31 XID_Start using stdlib categories.
	return unicode.IsLetter(r) || r == '_'
}

func isIdentContinue(r rune) bool {
	if strings.ContainsRune(symbolChars, r) {
		return true
	}
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
}

// UnstatedResult is D's spelling of a result the header does not state.
const UnstatedResult = "_"

// A Sig is a declared signature on a module export: argument names and types,
// and a result type. The names are carried even though nothing reads them yet,
// because a refinement attaches to a NAME — `(where (= (alen a) (alen b)))` —
// and adding them later would change the one thing that cannot be taken back.
type Sig struct {
	Params []SigParam
	Result string
	// Results is populated ONLY when the signature declares more than one —
	// `(sig divmod ((a int) (b int)) (int int))`. One result stays in Result,
	// so every existing path is untouched and multi-result code asks for it
	// explicitly. A function with several results is the NEGATIVE PRODUCT
	// (data-structures.md section 4.5): three of our four targets have a
	// native form and it is not a tuple.
	Results []string
	// Tags are, beside Results, the set of each that is a variant's tag (ADR
	// 0196), a variant's result being its tag and its slots.
	Tags []*TagSet
	// Whole are the results as declared, a variant among them one set where Results has its tag and its slots; empty where no
	// result is a variant. A claim on a variant is on its slots under its tag, which the flattened list cannot say.
	Whole []string
	// Unstated is a header that states no result: no claim (ADR 0062 item 8),
	// so the result's arity is the body's. Result is then `any`, as every
	// reader of an absent type expects; `(Any)` written is one result.
	Unstated bool
	// Entry marks an entry point's header (an `export` of a module the
	// program is built from): its parameters are what the host passes, so
	// their representation is ρ of what the header states (integers-boundary
	// §2), where a kept definition's are its callers'.
	Entry bool
	Where *Term // a boolean term over the parameter names, or nil
	// Written is the `where` as the programmer wrote it, before each parameter's
	// range was desugared into it. The two are one denotation; they are kept
	// apart because ADR 0028 checks a finite range on the ARGUMENT (the set it
	// denotes above the word is its enforcement's, not its conjunct's) and the
	// rest on the call.
	Written *Term
	// Ensures is a POSTCONDITION: a boolean term over the parameter names and
	// `result`. On every definition it is an obligation checked against the
	// body (ADR 0072); reduction inlining the call makes it redundant only as an
	// assumption (postconditions.md §3).
	Ensures *Term
	// Takes is what the function's process takes, `receive M` (ADR 0272), "" where it takes nothing.
	Takes string
	// Said is the way back from Ensures' `result` and `result#j` to the names the header gives its results, for a refusal to
	// say the `ensure` as written (the book's finding 313); nil where no result is named.
	Said map[string]string
	// Claim is the `ensure` as the header writes it, its results named as its caller
	// binds them, whatever Ensures becomes when a sum or a record is flattened: the
	// caller's fact.
	Claim *Term
	// Derived is a restricted definition's header (ADR 0190): it states premises,
	// owed at its calls, and nothing of its own to decide, its claims being its original's.
	Derived bool
	// WhereNo, ResultNo, EnsureNo and TakesNo are its claims' numbers, as the syntax gave them (claimno.go), 0 where it gave none.
	WhereNo, ResultNo, EnsureNo, TakesNo int64
	// Packs are the parameters written as one, a record of functions (packs.go).
	Packs []Pack
	// Laws says Written is of its functions' sets alone, their laws and their codomains, and nothing the programmer asked of a call.
	Laws bool
	// OfSets says Written is of its parameters' sets alone, `k ∈ 0..len(t)` or a set with a condition, its functions' among them, and nothing the programmer asked of a call.
	OfSets bool
	// InSet says Ensures is of its result's set alone, `(0..k)` or a set with a condition, and nothing else the programmer promised.
	InSet bool
}

// Stated is the postcondition the author wrote, the `ensure`.
func (s *Sig) Stated() *Term { return s.Ensures }

type SigParam struct {
	Name, Type string
	// Unstated is a parameter its header states no set for: Type `any`, no claim, where a stated `Any` claims the host's whole
	// set of values (ADR 0045). An entry point's may not be (ADR 0206)
	Unstated bool
	IsSet    bool // and it is a set, by whose cases the body is (setcase.go)
	// Arrow is the parameter's set when it is an arrow (ADR 0178), (#arrow
	// (#params S₁ … Sₙ) R pure): a set of functions, which no type string
	// spells. As a value the parameter claims nothing, Type `any`, as before;
	// the logic reads a `pure` arrow's parameter as a function symbol, and a
	// call owes the argument's membership.
	Arrow *Term
	// No is its claim's number (claimno.go).
	No int64
}

// IsArrowSet recognises an arrow written as a parameter's set.
func IsArrowSet(t *Term) bool {
	return t != nil && t.Kind == KApp && len(t.Kids) >= 4 && t.Kids[0].Kind == KName && t.Kids[0].Name == ArrowSetName &&
		t.Kids[1].Kind == KApp && len(t.Kids[1].Kids) >= 1 && t.Kids[3].Kind == KBool
}

// ArrowParts are an arrow's parameters' sets, its result's set and whether it
// claims purity.
func ArrowParts(t *Term) (params []*Term, result *Term, pure bool) {
	return t.Kids[1].Kids[1:], t.Kids[2], t.Kids[3].Int == 1
}

type Form struct {
	Kind  string // "def", "sig", "module", "use", "export", "prim", "target", or "term"
	Name  string // def name, target name, module path, imported path
	Alias string // `use`: the name the import is bound to
	Names []string
	Term  *Term
	Sig   *Sig
	Sum   *Sum
	// Fragment says a target's definition is a library fragment's (`provides T M`), no declaration of the
	// target's own layers: what the target trusts in its terms it does not trust there (address.go).
	Fragment bool
	// Made says a definition is the encoding the loader made of a host's declaration (emit/retract.go): the declaration's, whose name is the host's, and no text of a program's.
	Made bool
	// Tree is a definition's declaration tree, the value D read, where a reader made one (frontend-research step 3)
	Tree Expr
	// OfSet says a definition is the value of a set the file defines (setValue).
	OfSet bool
	// Claims are the claims written in a definition, its header's with them (claimno.go).
	Claims []Written
	// Hides, on the first form of a module found on a search path, says which file it was read from where that hides another of its path, and "" where it hides none (SearchPath)
	Hides func() string
	// File is the module's file, on its first form; and Near finds what the module's own `use`s name where that is not what the program's do: of a library's file, in the libraries alone (source.go).
	File string
	Near Resolver
}

// Sum is a closed, finite, NON-RECURSIVE sum type — Σ over a finite index set,
// the exact dual of a table's Π (docs/sums-research.md §1.2).
//
// The difference from the table is the whole design: a Π can be given by a RULE
// and store nothing, while a Σ must carry WHICH — the tag is information the
// caller does not have, and it has to be transmitted. So a sum value is a tag
// and a payload, which is a PRODUCT, and we already built the product on all
// four targets (values.md). Go's own `(T, error)` idiom is this exact shape.
//
// Sums are NAMED, products anonymous, and that is forced rather than chosen:
// `(ok 3)` does not determine its type, which is why every language without
// runtime types went nominal here.
type Sum struct {
	Name     string
	Params   []string // type parameters: the declaration is a constructor Typeⁿ → Type
	Variants []Variant
	// THE ROLES a variant may declare (spec/errors.md §2, ADR 0040). Success
	// names the constructor that is the value of the exception monad A + R;
	// `try` and `expect` continue on it. Relevant denies weakening for the
	// type's values: one must be used. The compiler knows these two roles and
	// no error type.
	Success  string
	Relevant bool
	// Instance is, of a generic one the reader writes, `Peer#sets(P)` of `set Peer = 'n(0..9) ∪ …`, the sets Peer is its instance at (Program.MessagesOf)
	Instance []string
}

// Variant is one summand. Payload is "" for a variant that carries nothing —
// the degenerate case, which makes an enum a sum with no payloads rather than a
// separate concept.
type Variant struct {
	Name    string
	Payload string
}

// validSource is what every source must be before a byte of it is read: valid
// UTF-8, NFC-normalised, and free of bidirectional controls.
func validSource(src string) error {
	if !utf8.ValidString(src) {
		return fmt.Errorf("source is not valid UTF-8")
	}
	// NFC, per core-0 §1.1. Rejected rather than normalised, for the same
	// reason invalid UTF-8 is rejected rather than repaired: silently rewriting
	// the input would mean the file on disk is not the file that was compiled.
	//
	// Without this, `é` as U+00E9 and as e+U+0301 are two DISTINCT identifiers
	// that display identically — which is the same class of hazard as the
	// bidirectional controls below, and was open from the first commit.
	if !unicodenorm.NFC.IsNormalString(src) {
		// Report the first prefix that is not normal, so the message points at
		// the offending sequence rather than at the file.
		at := len(src)
		for j := range src {
			if !unicodenorm.NFC.IsNormalString(src[:j]) {
				at = j
				break
			}
		}
		return fmt.Errorf("source is not NFC-normalised, at or before byte %d; "+
			"two identifiers can look identical and not be equal. Save the file as NFC.", at)
	}
	for i, r := range src {
		if isBidiControl(r) {
			return fmt.Errorf("byte %d: bidirectional control U+%04X is not permitted "+
				"(source must display as it parses)", i, r)
		}
	}
	return nil
}

// mkIf builds `(if c a b)`, normalising a negated condition:
//
//	if (¬c) a b  =  if c b a
//
// It is not a new rule. `(not c)` reads as `(if c false true)`, and the
// language already has case-of-case and `(if true a b) → a`; performing both
// eagerly, at the one place an `if` is built, is what this is:
//
//	(if (if c false true) a b)
//	  ⟶ (if c (if false a b) (if true a b))     case-of-case
//	  ⟶ (if c b a)                              evaluation
//
// It matters because it is what makes `cond` FREE. A clause chain has to state
// the negation to put a failure case first, and without this the emitted code
// grows a `!` and its branches come out in the opposite order from the `if`
// staircase the same program was before (letflat's successor, cond-2026-09-19).
// The refinement layer also reads its facts off comparisons, and a comparison
// wrapped in a negation is not one.
//
// A CONNECTIVE IS NOT A BRANCH SELECTOR. `(and a b)` is `(if a b false)` and
// `(or a b)` is `(if a true b)`, so a boolean literal in either branch means
// the term is an operator every backend emits as one (emit/connective.go), and
// swapping it would lower it to a conditional — exactly the "never lower
// further than the target requires" failure.
func mkIf(c, a, b *Term) *Term {
	for a.Kind != KBool && b.Kind != KBool {
		inner, ok := negated(c)
		if !ok {
			break
		}
		c, a, b = inner, b, a
	}
	return &Term{Kind: KApp, Kids: []*Term{Name("if"), c, a, b}}
}

// negated recognises what `not` reads as.
func negated(t *Term) (*Term, bool) {
	if t.Kind == KApp && len(t.Kids) == 4 && t.Kids[0].Kind == KName && t.Kids[0].Name == "if" &&
		t.Kids[2].Kind == KBool && !t.Kids[2].IsTrue() &&
		t.Kids[3].Kind == KBool && t.Kids[3].IsTrue() {
		return t.Kids[1], true
	}
	return nil, false
}

// paramListOf reads a parameter list for `fn` or for `def`'s shorthand. One
// implementation, because a parameter list means the same thing in both: two
// would be two rules that can disagree.
func paramListOf(what string, t *Term, line int) ([]string, error) {
	if t.Kind == KName {
		return nil, fmt.Errorf("%s%s parameters must be a list, got %s", at(line), what, t.Name)
	}
	if t.Kind != KApp {
		return nil, fmt.Errorf("%s%s parameters must be a list", at(line), what)
	}
	params := make([]string, 0, len(t.Kids))
	seen := make(map[string]bool, len(t.Kids))
	for _, k := range t.Kids {
		if k.Kind != KName {
			return nil, fmt.Errorf("%s%s parameter must be a name, got %s", at(line), what, k)
		}
		// A repeated binder in ONE abstraction is ill-formed. Î² substitutes
		// parameter by parameter, so the later argument silently won and the
		// earlier one vanished: ((fn (x x) x) 1 2) reduced to 2, with no way to
		// name the first x at all.
		//
		// Nested shadowing â€” (fn (x) (fn (x) â€¦)) â€” is unaffected and still
		// legal, because those are two abstractions.
		// A binder must be a SIMPLE name. `.` is the qualifier separator, and a
		// qualified name denotes a module member â€” a Î» cannot bind into a
		// module. Allowing it let ((fn (f64.add) (f64.add 1.0 2.0)) 9.0) reduce
		// to (9.0 1.0 2.0): a parameter shadowed a module-qualified primitive
		// and reduction happily applied a number to two arguments.
		if strings.Contains(k.Name, ".") {
			return nil, fmt.Errorf("%s%s cannot be a parameter; a binder is a simple "+
				"name, and `.` qualifies a module member", at(line), k.Name)
		}
		if seen[k.Name] {
			return nil, fmt.Errorf("%s%s binds %s twice; a parameter list may not repeat "+
				"a name, because the second would silently shadow the first", at(line), what, k.Name)
		}
		seen[k.Name] = true
		params = append(params, k.Name)
	}
	return params, nil
}

// nameOr is the name at position i, or "" — for a form whose meaning belongs to
// another reader and whose shape is therefore not checked here.
func nameOr(kids []*Term, i int) string {
	if i < len(kids) && kids[i].Kind == KName {
		return kids[i].Name
	}
	return ""
}

// ToForm reads one already-parsed term as a declaration form. The target loader
// asks, for the `(def …)` and `(use …)` of `D_T`: a target file is
// s-expressions rather than a program, so it reads terms and hands back the two
// forms that are a program's.
func ToForm(t *Term) (Form, error) { return toForm(t) }

func toForm(t *Term) (Form, error) {
	if t.Kind != KApp || t.Kids[0].Kind != KName {
		return Form{Kind: "term", Term: t}, nil
	}
	switch t.Kids[0].Name {
	case "def":
		// THE EQUATIONAL SHORTHAND (docs/program-surface.md). `(def f (x…) body)`
		// reads as `(def f (fn (x…) body))`, which is what mathematics means by
		// `f(x) = e` and what Scheme's `(define (f x) …)` has always been: SUGAR,
		// erased here, with a unique expansion. def.md §4 recorded the position
		// before there was a form.
		//
		// THE DISCRIMINATOR, fixed here so a later form cannot collide with it: a
		// PARAMETER LIST is a list of NAMES ONLY. Anything else in that position
		// is not one — in particular a list whose first element is itself a list,
		// which is the shape several arities under one name would take
		// (program-surface.md §8.3). This is the rule type arguments and constant
		// endpoints already use: admit a shape only where it cannot mean the
		// other thing.
		if len(t.Kids) >= 4 && t.Kids[1].Kind == KName && allNames(t.Kids[2]) {
			if len(t.Kids) > 4 {
				return Form{}, fmt.Errorf("def %s takes ONE body; `(seq a b)` is how two "+
					"expressions are sequenced, and it is written because a pure first one "+
					"would otherwise be deleted in silence: %s", t.Kids[1].Name, t)
			}
			ps, err := paramListOf("def", t.Kids[2], 0)
			if err != nil {
				return Form{}, err
			}
			t = &Term{Kind: KApp, Kids: []*Term{t.Kids[0], t.Kids[1], Fn(ps, t.Kids[3])}}
		}
		if len(t.Kids) != 3 || t.Kids[1].Kind != KName {
			if len(t.Kids) >= 4 && t.Kids[1].Kind == KName && t.Kids[2].Kind == KApp &&
				len(t.Kids[2].Kids) > 0 && t.Kids[2].Kids[0].Kind == KApp {
				return Form{}, fmt.Errorf("def %s: several arities under one name are not built "+
					"(docs/program-surface.md §8.3); a parameter list is a list of names: %s",
					t.Kids[1].Name, t)
			}
			return Form{}, fmt.Errorf("def takes a name and one term, or a name, a parameter "+
				"list and one body: %s", t)
		}
		// A definition names a member of THIS module, so `.` cannot appear: a
		// qualified name in a term always means an import (modules.md §3), so
		// `(def a.b …)` defined something no term could ever refer to. Silent,
		// and dead. Same shape as the `fn` parameter rule.
		if strings.Contains(t.Kids[1].Name, ".") {
			return Form{}, fmt.Errorf("def %s: a definition names a member of this module, "+
				"and `.` qualifies a member of an imported one", t.Kids[1].Name)
		}
		return Form{Kind: "def", Name: t.Kids[1].Name, Term: t.Kids[2]}, nil
	case "module":
		if len(t.Kids) != 2 || t.Kids[1].Kind != KName {
			return Form{}, fmt.Errorf("module takes one path: %s", t)
		}
		return Form{Kind: "module", Name: t.Kids[1].Name}, nil
	case "use":
		// (use PATH) binds the last path segment; (use PATH as A) binds A.
		if t.Kids[1].Kind != KName {
			return Form{}, fmt.Errorf("use takes a module path: %s", t)
		}
		f := Form{Kind: "use", Name: t.Kids[1].Name, Alias: lastSegment(t.Kids[1].Name)}
		switch len(t.Kids) {
		case 2:
		case 4:
			if t.Kids[2].Kind != KName || t.Kids[2].Name != "as" || t.Kids[3].Kind != KName {
				return Form{}, fmt.Errorf("use takes (use PATH) or (use PATH as ALIAS): %s", t)
			}
			f.Alias = t.Kids[3].Name
		default:
			return Form{}, fmt.Errorf("use takes (use PATH) or (use PATH as ALIAS): %s", t)
		}
		return f, nil
	case "sig":
		// (sig NAME ((p TYPE)…) RESULT)  or  (sig NAME ((p TYPE)…) (R1 R2 …))
		if len(t.Kids) < 4 || t.Kids[1].Kind != KName {
			return Form{}, fmt.Errorf("sig takes a name, a parameter list and a result type: %s", t)
		}
		sig := &Sig{}
		switch r := t.Kids[3]; {
		case r.Kind == KName && r.Name == UnstatedResult:
			sig.Result, sig.Unstated = "any", true
		case r.Kind == KName:
			sig.Result = r.Name
		case r.Kind != KName && TypeName(r) != "": // a tuple type reads as a function term
			// A COMPOUND TYPE, not a result list. `(array f64)` is one result
			// whose type happens to be written as a list, and reading it as two
			// made a table-returning function look like a product — which is
			// what `(sig squares ((n int)) (array int))` did until this case
			// existed.
			//
			// SEVERAL RESULTS ARE A TUPLE (spec/data.md §3.3): a function whose
			// result is `(tuple A B)` returns two, which is values.md's negative
			// product at the one position a product becomes the host's own form.
			if ty := TypeName(r); ty == UnitType && !PlantUnitNoClaim {
				// THE EMPTY PRODUCT IS ONE RESULT, the terminal object 1 = {()},
				// not none: `fn f(n) () { n }` claims its value is (), a claim
				// decided at the definition (ADR 0072). Read as a product's no
				// components it was no claim, and f returned n (book finding 10).
				sig.Result = UnitType
			} else if IsProd(ty) {
				sig.Results = ProdTypes(ty)
			} else {
				sig.Result = ty
			}
		case r.Kind == KApp && TypeTerm(r) != "": // a variant type applied to its arguments
			sig.Result = TypeTerm(r)
		case r.Kind == KFn && IsProd(TypeTerm(r)): // a product of results, one an applied type
			sig.Results = ProdTypes(TypeTerm(r))
		case r.Kind == KFn: // a tuple type TypeName refused, such as one nested in another
			return Form{}, notAType(t.Kids[1].Name, r)
		case r.Kind == KApp && len(r.Kids) > 0 && r.Kids[0].Kind == KName &&
			(r.Kids[0].Name == "tuple" || r.Kids[0].Name == "array" || r.Kids[0].Name == "buffer" ||
				r.Kids[0].Name == "map" || r.Kids[0].Name == "int"):
			return Form{}, notAType(t.Kids[1].Name, r)
		case holdsArrowTerm(r):
			return Form{}, notAType(t.Kids[1].Name, r)
		case r.Kind == KApp:
			return Form{}, fmt.Errorf("sig %s: a result list is a tuple type — write (tuple A B …) "+
				"(spec/data.md §10), got %s", t.Kids[1].Name, r)
		default:
			return Form{}, fmt.Errorf("sig takes a name, a parameter list and a result type: %s", t)
		}
		for _, rest := range t.Kids[4:] {
			if rest.Kind == KApp && rest.Kids[0].Kind == KName &&
				rest.Kids[0].Name == "where" && len(rest.Kids) == 2 {
				sig.Where = rest.Kids[1]
				sig.Written = rest.Kids[1]
				continue
			}
			if rest.Kind == KApp && rest.Kids[0].Kind == KName && rest.Kids[0].Name == LawsName {
				sig.Laws = true
				continue
			}
			if rest.Kind == KApp && rest.Kids[0].Kind == KName && rest.Kids[0].Name == OfSetsName {
				sig.OfSets = true
				continue
			}
			if rest.Kind == KApp && rest.Kids[0].Kind == KName && rest.Kids[0].Name == InSetName {
				sig.InSet = true
				continue
			}
			if rest.Kind == KApp && rest.Kids[0].Kind == KName && rest.Kids[0].Name == PacksName {
				sig.Packs = readPacks(rest)
				continue
			}
			if rest.Kind == KApp && len(rest.Kids) == 2 && rest.Kids[0].Kind == KName && rest.Kids[0].Name == "receive" {
				if sig.Takes = TypeTerm(rest.Kids[1]); sig.Takes == "" {
					return Form{}, fmt.Errorf("%s: what its process takes is a set, `receive M`, and %s is none", ShowName(t.Kids[1].Name), ShowTerm(rest.Kids[1]))
				}
				continue
			}
			if rest.Kind == KApp && rest.Kids[0].Kind == KName &&
				rest.Kids[0].Name == "ensures" && (len(rest.Kids) == 2 || len(rest.Kids) == 3) {
				sig.Ensures = rest.Kids[1]
				sig.Claim = rest.Kids[1]
				if len(rest.Kids) == 3 && rest.Kids[2].Kind == KApp && len(rest.Kids[2].Kids)%2 == 1 {
					sig.Said = map[string]string{}
					for i := 1; i+1 < len(rest.Kids[2].Kids); i += 2 {
						sig.Said[rest.Kids[2].Kids[i].Name] = rest.Kids[2].Kids[i+1].Name
					}
				}
				continue
			}
			return Form{}, fmt.Errorf("sig %s: unexpected %s", t.Kids[1].Name, rest)
		}
		if t.Kids[2].Kind == KApp {
			for _, a := range t.Kids[2].Kids {
				switch {
				case a.Kind == KName && a.Name == UnstatedResult:
					sig.Params = append(sig.Params, SigParam{Type: "any", Unstated: true})
				case a.Kind == KName:
					// A bare type, positional — the same shape a target file's
					// (prim …) uses today.
					sig.Params = append(sig.Params, SigParam{Type: a.Name})
				case a.Kind == KApp && len(a.Kids) == 2 &&
					a.Kids[0].Kind == KName && a.Kids[0].Name == "array" &&
					a.Kids[1].Kind == KName:
					// `(array f64)` is a TYPE, positional. It is ambiguous with
					// `(name TYPE)` by shape alone, so `array` wins — which is
					// why a parameter may not be named `array`, checked below.
					sig.Params = append(sig.Params, SigParam{Type: TypeName(a)})
				case a.Kind == KApp && len(a.Kids) == 2 &&
					a.Kids[0].Kind == KName && a.Kids[1].Kind == KName && (a.Kids[1].Name == UnstatedResult || a.Kids[1].Name == GivenSet):
					sig.Params = append(sig.Params, SigParam{Name: a.Kids[0].Name, Type: "any", Unstated: true, IsSet: a.Kids[1].Name == GivenSet})
				case a.Kind == KApp && len(a.Kids) == 2 &&
					a.Kids[0].Kind == KName && a.Kids[1].Kind == KName:
					sig.Params = append(sig.Params, SigParam{Name: a.Kids[0].Name, Type: a.Kids[1].Name})
				case a.Kind == KApp && len(a.Kids) == 2 && a.Kids[0].Kind == KName && IsArrowSet(a.Kids[1]):
					sig.Params = append(sig.Params, SigParam{Name: a.Kids[0].Name, Type: "any", Arrow: a.Kids[1]})
				case a.Kind == KApp && len(a.Kids) == 2 &&
					a.Kids[0].Kind == KName && a.Kids[1].Kind != KName:
					// (name (array f64)) — named, with a compound type.
					if ty := TypeTerm(a.Kids[1]); ty != "" {
						sig.Params = append(sig.Params, SigParam{Name: a.Kids[0].Name, Type: ty})
						continue
					}
					return Form{}, notAType(t.Kids[1].Name, a.Kids[1])
				default:
					return Form{}, fmt.Errorf("sig %s: a parameter is TYPE or (name TYPE), got %s",
						t.Kids[1].Name, a)
				}
			}
		}
		// A LENDING HEADER'S UNIT IS NO FACTOR: B × X → B × R with R = 1 is
		// B × X → B, since B × 1 ≅ B, and the state translation's value is the
		// buffers alone (spec/local.md §2.1). A declared `()` beside a lent
		// buffer adds no component; a body yielding a value there still meets
		// the arity check, (b, v) against b.
		if sig.Result == UnitType {
			for _, p := range sig.Params {
				if IsBuffer(p.Type) {
					sig.Result = ""
					break
				}
			}
		}
		// A SCALAR RANGE IS A PREMISE, and it desugars into the `where` it
		// means. `(n (int LO HI))` and `(n int) (where (and (<= LO n) (<= n HI)))`
		// have the same denotation — γ(int LO HI) = {k | LO ≤ k ≤ HI} is exactly
		// the satisfying set of that conjunct — so making one the sugar of the
		// other is a definition, not an approximation.
		//
		// Doing it HERE is what costs nothing. `where` is already read by the
		// refinement layer, the interval layer and termination; a range that
		// became a fact by its own path would need each of those taught, and
		// this repository has three recorded cases of a helper that existed and
		// was not called at every site. Sugar that erases in the reader is what
		// `let`, `seq`, `and`, `cond`, `match` and `values` all are.
		//
		// The TYPE is deliberately left alone. A range still says which rung of
		// ADR 0003's ladder the value is stored on, which is what representation
		// selection will read (ADR 0019); only the FACT is desugared.
		//
		// A range on an UNNAMED parameter is a type and nothing else, because a
		// refinement attaches to a name (refinements.md) and there is no name to
		// attach to. That is the existing rule, not a new limitation.
		for _, pm := range sig.Params {
			if pm.Name == "" {
				continue
			}
			c := rangePremise(pm.Type, Name(pm.Name))
			if c == nil {
				continue
			}
			if sig.Where == nil {
				sig.Where = c
			} else {
				sig.Where = conj(sig.Where, c)
			}
		}
		// AN ARROW'S CODOMAIN IS A SENTENCE OF THE `where` (ADR 0178): c ∈
		// Π(ū ∈ S̄). R is ∀ ū ∈ S̄ : c(ū) ∈ R, so the claim is a conjunct the
		// definition assumes, a schema guarded by S̄, and each call owes with c
		// the argument, decided by the logic. R that bounds nothing (Int, any)
		// adds none.
		if !PlantArrowCodomainDropped {
			for _, pm := range sig.Params {
				if c := arrowCodomain(pm); c != nil {
					if sig.Where == nil {
						sig.Where = c
					} else {
						sig.Where = conj(sig.Where, c)
					}
					if sig.Written == nil {
						sig.Written, sig.Laws = c, true
					} else {
						sig.Written = conj(sig.Written, c)
					}
				}
			}
		}
		// THE RESULT'S RANGE IS A CLAIM, the dual of a parameter's premise, and it is the evaluator's:
		// a declared result is decided at its definition against its set, every finite end, past the
		// word included (ADR 0072, 0179), and a call's result has its declared set as a fact. The
		// reader conjoined the range into Ensures as well (ResultRange), a second statement of one
		// claim: cut to its lower end, nothing changed, the evaluator reading the set itself
		// (owedsweep-2026-12-10). So it is stated once.
		// `result` NAMES THE RESULT in a postcondition, so a parameter may not
		// take the name — otherwise `(ensures (< i result))` would mean two
		// things and the checker would silently pick one. The same refusal
		// `array` gets, for the same reason.
		if sig.Ensures != nil {
			for _, pm := range sig.Params {
				if pm.Name == ResultName {
					return Form{}, fmt.Errorf(
						"sig %s: a parameter may not be named %q — an `ensures` uses that name "+
							"for the result", t.Kids[1].Name, ResultName)
				}
			}
		}
		if PlantProductIsAnElement {
			for _, pm := range sig.Params {
				if IsProd(pm.Type) {
					return Form{}, fmt.Errorf("sig %s: %s is a product, and a product is an ELEMENT type", t.Kids[1].Name, pm.Type)
				}
			}
		}
		for _, f := range []*Term{sig.Where, sig.Ensures} {
			if n := setOperatorIn(f); n != "" {
				return Form{}, fmt.Errorf("%s's header: %w", ShowName(t.Kids[1].Name), setInTerm(n))
			}
		}
		if no := t.Kids[0].Int; no != 0 { // its claims' numbers (claimno.go)
			lent := t.Kids[0].Index
			for i := lent; i < len(sig.Params); i++ {
				sig.Params[i].No = no + int64(i-lent)
			}
			no += int64(len(sig.Params) - lent)
			sig.WhereNo, sig.ResultNo, sig.EnsureNo, sig.TakesNo = no+whereNo, no+resultNo, no+ensureNo, no+receiveNo
		}
		return Form{Kind: "sig", Name: t.Kids[1].Name, Sig: sig}, nil
	case "sum":
		return Form{}, fmt.Errorf("`sum` is spelled `variant` (spec/data.md §5.2): %s", t)
	case "variant":
		sum, err := readSum(t)
		if err != nil {
			return Form{}, err
		}
		return Form{Kind: "sum", Name: sum.Name, Sum: sum}, nil
	case "export":
		names, err := nameList(t.Kids[1:])
		if err != nil {
			return Form{}, fmt.Errorf("export: %w", err)
		}
		return Form{Kind: "export", Names: names}, nil
	case "logic": // (logic spec f …): which definitions are the logic's
		names, err := nameList(t.Kids[1:])
		if err != nil || len(names) < 2 {
			return Form{}, fmt.Errorf("logic: want a kind and its names, got %s", t)
		}
		return Form{Kind: "logic", Name: names[0], Names: names[1:]}, nil
	case "pub":
		// A module's interface (ADR 0078), apart from its entry points.
		names, err := nameList(t.Kids[1:])
		if err != nil {
			return Form{}, fmt.Errorf("pub: %w", err)
		}
		return Form{Kind: "pub", Names: names}, nil
	case "prim":
		names, err := nameList(t.Kids[1:])
		if err != nil {
			return Form{}, fmt.Errorf("prim: %w", err)
		}
		return Form{Kind: "prim", Names: names}, nil
	case "provides":
		// A `(provides TARGET PATH …)` IS A TARGET FRAGMENT, not a program —
		// `(target T (module PATH …))` written where the library lives
		// (target-system.md §8). A library file may hold one beside its
		// definitions, so reading that file as a program must SKIP it rather
		// than take it for a term: read as a term, its inner `(use … as re)`
		// is invisible and every name under it is reported unimported.
		return Form{Kind: "provides", Name: nameOr(t.Kids, 2)}, nil
	case "target":
		if len(t.Kids) < 3 || t.Kids[1].Kind != KName {
			return Form{}, fmt.Errorf("target takes a name and a (prim ...) list: %s", t)
		}
		inner := t.Kids[2]
		if inner.Kind != KApp || inner.Kids[0].Kind != KName || inner.Kids[0].Name != "prim" {
			return Form{}, fmt.Errorf("target %s: expected (prim ...)", t.Kids[1].Name)
		}
		names, err := nameList(inner.Kids[1:])
		if err != nil {
			return Form{}, fmt.Errorf("target %s: %w", t.Kids[1].Name, err)
		}
		return Form{Kind: "target", Name: t.Kids[1].Name, Names: names}, nil
	}
	return Form{Kind: "term", Term: t}, nil
}

// lastSegment is the default alias for an import: `go/strings` binds `strings`.
// Path separators are `/`; the qualifier separator is `.`.
func lastSegment(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

func nameList(ts []*Term) ([]string, error) {
	out := make([]string, 0, len(ts))
	for _, t := range ts {
		if t.Kind != KName {
			return nil, fmt.Errorf("expected a name, got %s", t)
		}
		out = append(out, t.Name)
	}
	return out, nil
}

// hasAgain reports whether a clause chain ever jumps back.
//
// A `loop` that never repeats is not a loop. It is a `let` of its variables
// around a conditional, which is exactly what the application below IS —
// `(let e k)` reads as `(k e)`, so dropping the `loop` name leaves a β-redex
// and the reducer does the rest.
//
// This is what lets `match` be used as a plain conditional at NO cost. Without
// it, `(match (t) 0 1 else 2)` emitted `for { … break }` with a result variable
// on every backend, where a hand-written form is an `if` — so `match` was
// paying for iteration it did not use, and any sum eliminator built on `match`
// would have paid it on every error check.
func hasAgain(t *Term) bool {
	if t == nil {
		return false
	}
	if isAgain(t) {
		return true
	}
	for _, k := range t.Kids {
		if hasAgain(k) {
			return true
		}
	}
	return false
}

// loopOrLet builds the `loop`, or drops it when nothing jumps back.
func loopOrLet(names []string, body *Term, inits []*Term) *Term {
	fn := Fn(names, body)
	if !hasAgain(body) {
		return &Term{Kind: KApp, Kids: append([]*Term{fn}, inits...)}
	}
	return &Term{Kind: KApp, Kids: append([]*Term{Name("loop"), fn}, inits...)}
}

// renameFree replaces free names according to `binds`.
//
// Safe without capture analysis, and the reason is worth stating: D is
// bottom-up, so by the time it renames a match arm's body every inner `fn` has
// already been through `Fn`, which closes its body — so an occurrence bound by a nested binder is a KBound, not a
// KName. Only genuinely free names remain to rename.
// PlantCaseBinderUnbound renames a binder but not its projections, as
// before: `'some(r) -> r.x` is refused as an import again
// (TestAProductIsAMapsValue).
var PlantCaseBinderUnbound bool

// PlantArmLinesLost renames an arm's binder in a body that then says no line, as before: what is refused in an arm was at the function's (TestARefusalInAnArmSaysItsLine).
var PlantArmLinesLost bool

func renameFree(t *Term, binds map[string]string) *Term {
	if t == nil || len(binds) == 0 {
		return t
	}
	if t.Kind == KName {
		renamed := func(n string) *Term {
			r := Name(n)
			if !PlantArmLinesLost {
				r.Line = t.Line
			}
			return r
		}
		if v, ok := binds[t.Name]; ok {
			return renamed(v)
		}
		// A PROJECTION OF A RENAMED BINDER is renamed with it: `r.x` is
		// (#get "x" r), the binder deciding (ADR 0128 item 3), and a case
		// arm's `'some(r) -> r.x` kept `r.x` while r became the payload's
		// name, so r.x was read as a module's and refused as an import.
		if i := strings.Index(t.Name, "."); i > 0 && !PlantCaseBinderUnbound {
			if v, ok := binds[t.Name[:i]]; ok {
				return renamed(v + t.Name[i:])
			}
		}
		return t
	}
	if len(t.Kids) == 0 {
		return t
	}
	out := &Term{Kind: t.Kind, Name: t.Name, Int: t.Int, Dec: t.Dec, Str: t.Str,
		Params: t.Params, Index: t.Index, Depth: t.Depth,
		Kids: make([]*Term, len(t.Kids))}
	if !PlantArmLinesLost {
		out.Line = t.Line
	}
	for i, k := range t.Kids {
		out.Kids[i] = renameFree(k, binds)
	}
	return out
}

func isAgain(t *Term) bool {
	return t.Kind == KApp && t.Kids[0].Kind == KName && t.Kids[0].Name == "again"
}

// readSum reads `(sum name (variant type) … )`.
//
//	(sum result (ok int) (err int))
//	(sum shape circle square triangle)     ; no payloads — an enum
//
// Closed, finite and NON-RECURSIVE, all three deliberately
// (docs/sums-research.md §4): a recursive sum is refused because a JSON node is
// a non-recursive sum plus indices into a table, which measured 2.02x FASTER on
// irregular access than the pointer-chasing form. So `μ` buys nothing here and
// costs the size-change termination argument.
//
// A variant with no payload is the degenerate case rather than a separate
// concept, which is why an enum needs nothing added.
func readSum(t *Term) (*Sum, error) {
	if len(t.Kids) < 3 {
		return nil, fmt.Errorf("variant takes a name and at least two constructors: %s", t)
	}
	sum := &Sum{}
	// The head is NAME, or (NAME T₁ … Tₙ): a type constructor of n parameters
	// (spec/data.md §5.5.4). A parameter has kind `type`, so it is a bare name;
	// an applied parameter would be higher-kinded, which the shape refuses.
	switch h := t.Kids[1]; {
	case h.Kind == KName:
		sum.Name = h.Name
	case h.Kind == KApp && len(h.Kids) >= 2 && h.Kids[0].Kind == KName:
		sum.Name = h.Kids[0].Name
		distinct := map[string]bool{sum.Name: true}
		for _, p := range h.Kids[1:] {
			if p.Kind != KName {
				return nil, fmt.Errorf("set %s: its parameter is a name, and %s is none: a parameter that is itself applied "+
					"would range over functions of sets, which the language has not (data.md §5.5.4)", SetJName(sum.Name), ShowTerm(p))
			}
			if distinct[p.Name] {
				return nil, fmt.Errorf("set %s: its parameter %s is declared twice, or has the set's own name",
					SetJName(sum.Name), p.Name)
			}
			distinct[p.Name] = true
			sum.Params = append(sum.Params, p.Name)
		}
	default:
		return nil, fmt.Errorf("variant takes a name, or (NAME T …), and at least two "+
			"constructors: %s", t)
	}
	seen := map[string]bool{}
	for _, k := range t.Kids[2:] {
		// THE ROLE MARKERS, (success c) and (relevant). `success` and `relevant`
		// are reserved as constructor names, so `(success ok)` is never a
		// constructor `success` carrying an `ok`.
		if k.Kind == KApp && len(k.Kids) > 0 && k.Kids[0].Kind == KName {
			switch k.Kids[0].Name {
			case "success":
				if len(k.Kids) != 2 || k.Kids[1].Kind != KName {
					return nil, fmt.Errorf("set %s: success names one constructor, success 'c; got %s", SetJName(sum.Name), ShowTerm(k))
				}
				if sum.Success != "" {
					return nil, fmt.Errorf("set %s: one of its values is the success, and two are marked, '%s and '%s",
						SetJName(sum.Name), sum.Success, k.Kids[1].Name)
				}
				sum.Success = k.Kids[1].Name
				continue
			case "relevant":
				if len(k.Kids) != 1 {
					return nil, fmt.Errorf("set %s: relevant takes nothing; got %s", SetJName(sum.Name), ShowTerm(k))
				}
				if sum.Relevant {
					return nil, fmt.Errorf("set %s: relevant is written twice", SetJName(sum.Name))
				}
				sum.Relevant = true
				continue
			case "instance":
				for _, s := range k.Kids[1:] {
					sum.Instance = append(sum.Instance, TypeTerm(s))
				}
				continue
			}
		}
		var v Variant
		switch {
		case k.Kind == KName:
			v = Variant{Name: k.Name}
		case k.Kind == KApp && len(k.Kids) == 2 &&
			k.Kids[0].Kind == KName && k.Kids[1].Kind == KName:
			v = Variant{Name: k.Kids[0].Name, Payload: k.Kids[1].Name}
		// A PAYLOAD THAT IS A RANGE is a set the constructor would have to
		// enforce on its argument, a contract no constructor has yet, so it is
		// refused, in J (book finding 7)
		// A PAYLOAD THAT IS A PRODUCT OR A RECORD is several slots, and a
		// variant's value is its tag and one slot per payload type (ADR 0042):
		// not built, and said as what it is, not as a range (book-2026-11-20)
		case k.Kind == KApp && len(k.Kids) == 2 && k.Kids[0].Kind == KName &&
			(IsRecord(TypeName(k.Kids[1])) || strings.HasPrefix(TypeName(k.Kids[1]), "prod(")):
			kind := "a product"
			if IsRecord(TypeName(k.Kids[1])) {
				kind = "a record"
			}
			return nil, fmt.Errorf("set %s: '%s(%s) carries %s, and a variant's value is its tag and one slot "+
				"per payload type (ADR 0042): a payload of several parts is not built. Carry one value, as "+
				"'%s(Int), and keep the parts where the value can name them", SetJName(sum.Name),
				ShowName(k.Kids[0].Name), ShowSet(TypeName(k.Kids[1])), kind, ShowName(k.Kids[0].Name))
		case k.Kind == KApp && len(k.Kids) == 2 && k.Kids[0].Kind == KName && TypeName(k.Kids[1]) != "":
			return nil, fmt.Errorf("set %s: a constructor's payload is a set's name, as in 'ok(Int); "+
				"'%s(%s) gives a range, which a payload does not take: a constructor has no contract "+
				"to decide it. Name the set, Int, and claim the range where the value is made, "+
				"`r ∈ %s = …`", SetJName(sum.Name), ShowName(k.Kids[0].Name), ShowSet(TypeName(k.Kids[1])),
				ShowSet(TypeName(k.Kids[1])))
		default:
			return nil, fmt.Errorf("set %s: a constructor is a tag, or a tag and one payload set, as in "+
				"'ok(Int); got %s", SetJName(sum.Name), ShowTerm(k))
		}
		if seen[v.Name] {
			return nil, fmt.Errorf("set %s: '%s is declared twice: a tag says which of the set's values it is", SetJName(sum.Name), v.Name)
		}
		if v.Name == "success" || v.Name == "relevant" {
			return nil, fmt.Errorf("set %s: '%s is a marker's word, as in success 'ok and relevant, and is no constructor's name "+
				"(spec/errors.md §2)", SetJName(sum.Name), v.Name)
		}
		seen[v.Name] = true
		sum.Variants = append(sum.Variants, v)
	}
	if len(sum.Variants) < 2 {
		return nil, fmt.Errorf("set %s: a variant has two constructors or more: one alone says nothing its payload does not",
			SetJName(sum.Name))
	}
	if sum.Success != "" && !seen[sum.Success] {
		return nil, fmt.Errorf("set %s: success '%s names no constructor of it (spec/errors.md §2)",
			SetJName(sum.Name), sum.Success)
	}
	used := map[string]bool{}
	for _, v := range sum.Variants {
		// A DECLARATION MAY NOT MENTION ITSELF: that is μ, which the well-founded
		// order of declarations refuses (theories.md §1.3, type-algebra.md §3.1).
		if v.Payload == sum.Name {
			return nil, fmt.Errorf("set %s: '%s carries a %s, so the set is defined by itself, which the language has not: "+
				"recursive data is a flat table and indices into it (type-algebra.md §3.1)", SetJName(sum.Name), v.Name, SetJName(sum.Name))
		}
		used[v.Payload] = true
	}
	for _, p := range sum.Params {
		// NO PHANTOMS: an instance is identified by its arguments, and a parameter
		// that occurs in no payload would make two instances with equal values
		// different types for no reason a program has shown.
		if !used[p] {
			return nil, fmt.Errorf("set %s: no constructor carries its parameter %s, so two of its instances would differ in nothing",
				SetJName(sum.Name), p)
		}
	}
	return sum, nil
}

// Defs are the definitions a sum declaration generates. There is no new term
// kind and no new reduction rule: a constructor is an ordinary definition, so
// module qualification, imports, δ and the occurrence counter all apply to it
// without knowing sums exist.
//
//	(sum result (ok int) (err int))
//
//	ok      = (fn (x) (values 0 x))       ⟶  (fn (x) (fn (#k) (#k 0 x)))
//	ok#tag  = 0
//	err     = (fn (x) (values 1 x))
//	err#tag = 1
//
// `#tag` is what lets `case` desugar in the READER, which cannot see a sum
// declared in another module: the clause emits a NAME, δ resolves it wherever
// the sum lives, and reduction folds it to the literal. So an imported error
// type works with no cross-module machinery at all.
//
// A payload-less variant is the constant `(values i 0)` rather than a bare `i`,
// so that every variant of a sum has ONE shape and `case` need not ask which.
// AnyName is the unconstrained value: what a constructor writes into a slot
// its tag does not select (Theorem R, data.md §5.5.5). It is unwritable, pure,
// and the compiler's alone, and every target realizes it as the zero of the
// slot's type, which no `case` reads.
const AnyName = "#any"

// A TUPLE'S BINDER. `(tuple a b)` reads as `(fn (#k) (#k a b))`, and a
// constructor builds the same term (ADR 0041). A constructor of a `(relevant)`
// variant builds it with `#k!` instead (spec/errors.md §7.2): the same value,
// whose binder says that weakening is denied for it. α-equivalence ignores a
// binder's name, so the mark changes no equation; it is read by the relevance
// check at β. Neither name can be written in source, since `#` starts no
// identifier.
const (
	TupleBinder    = "#k"
	RelevantBinder = "#k!"
)

// IsTupleBinder reports whether p is a tuple's binder, relevant or not.
func IsTupleBinder(p string) bool { return p == TupleBinder || IsRelevantBinder(p) }

// IsRelevantBinder reports whether p is a relevant constructor's binder. A
// prefix, since hygiene may number a nested one apart.
func IsRelevantBinder(p string) bool { return strings.HasPrefix(p, RelevantBinder) }

// Slots are a variant's payload slots: one per distinct payload type of the
// declaration, in declaration order, and at least one, so that every value of
// every variant is a tuple of at least two components and an enum keeps the
// (tag, slot) shape it has always had. Two constructors with the same payload
// type share a slot, since the tag tells them apart (Theorem R's sharing).
func (s *Sum) Slots() []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range s.Variants {
		if v.Payload != "" && !seen[v.Payload] {
			seen[v.Payload] = true
			out = append(out, v.Payload)
		}
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}

// SlotOf is the slot a constructor writes, or -1 for one that carries nothing.
func (s *Sum) SlotOf(variant string) int {
	for _, v := range s.Variants {
		if v.Name != variant || v.Payload == "" {
			continue
		}
		for j, ty := range s.Slots() {
			if ty == v.Payload {
				return j
			}
		}
	}
	return -1
}

// SlotName is the binder `case` gives slot j: `#p` for the first, so a sum of
// one slot reads exactly as it always has.
func SlotName(j int) string {
	if j == 0 {
		return "#p"
	}
	return fmt.Sprintf("#p%d", j)
}

func (s *Sum) Defs(key string) ([]string, map[string]*Term) {
	set := s.TagSet(key)
	order := make([]string, 0, 2*len(s.Variants))
	defs := map[string]*Term{}
	for i, v := range s.Variants {
		tag := set.tag(i)
		// A CONSTRUCTOR IS THE TUPLE (tag, s₁ … sₙ), the term `tuple` reads as,
		// binder and all (ADR 0041): Theorem R's encoding (data.md §5.5.5),
		// one slot per distinct payload type of the declaration. The
		// constructor writes its payload into its own slot and `#any` into
		// every other, the unconstrained value: `case` reads only the slot its
		// tag selects, so whatever an unselected slot holds is never observed.
		// A nullary constructor writes `#any` everywhere (sumrep-2026-10-06).
		slots := s.Slots()
		mine := s.SlotOf(v.Name)
		k := TupleBinder
		if s.Relevant {
			k = RelevantBinder
		}
		kids := []*Term{Name(k), tag}
		for j := range slots {
			if j == mine {
				kids = append(kids, Name("#p"))
			} else {
				kids = append(kids, Name(AnyName))
			}
		}
		if v.Payload == "" {
			defs[TagSym(v.Name)] = Fn([]string{k}, &Term{Kind: KApp, Kids: kids})
		} else {
			defs[TagSym(v.Name)] = Fn([]string{"#p"}, Fn([]string{k}, &Term{Kind: KApp, Kids: kids}))
		}
		defs[TagSym(v.Name)+"#tag"] = tag
		order = append(order, TagSym(v.Name), TagSym(v.Name)+"#tag")
	}
	return order, defs
}

// TypeName is the canonical spelling of a type as it is written in a `sig`.
//
// A bare name is itself. `(array f64)` becomes "array f64" — one string, because
// `SigParam.Type` is a string and the type language is small enough that it
// does not need a tree. It returns "" for anything that is not a type.
//
// tables.md §5: `(array V)` exists only in the SIGNATURE language and is erased
// by staging. A dynamic index forces homogeneity and reduction removes every
// static one, so the checker only ever sees `Fin n → V` and no dependent type is
// needed.
// conj is `(and a b)` ALREADY ERASED — `(if a b false)`.
//
// The connectives do not survive reading (booleans.md, ADR 0017): `and`, `or`,
// `not` and `cond` are sugar and nothing downstream has ever seen one. A range's
// premise and its guarantee are synthesised AFTER that erasure has run, so
// building them with `(and …)` would put a term in a signature that the
// refinement layer cannot read — it reported "outside the decidable fragment"
// for a conjunction it decides perfectly well when the reader writes it.
//
// So there is one spelling of a conjunction and it lives here.
func conj(a, b *Term) *Term {
	return &Term{Kind: KApp, Kids: []*Term{Name("if"), a, b, Bool(false)}}
}

// litChunk is the base a big literal is split into: 10^15, the largest power of
// ten under ADR 0012's window, so every chunk and every digit group a person
// reads back is a plain decimal number.
const litChunk = 1000000000000000

// bigLiteral reads an integer too large for an `int64` and returns it as a TERM
// rather than a value.
//
// A LITERAL PAST THE WORD IS THE SAME PROBLEM A RANGE ENDPOINT HAD, and it has
// the same answer. `KInt` holds an `int64`, so the obvious route was an eighth
// term kind — against state.md's "seven term kinds, the entire grammar of what
// a program can say". unbounded-rung.md §3a dissolved that for endpoints by
// making them EXPRESSIONS; this is the same move one level down, for values.
//
// The literal becomes Horner over base 10^15:
//
//	123456789012345678901  ->  (+ (* 123456 1000000000000000) 789012345678901)
//
// Every leaf is inside the portable window and every operator is the language's
// own, so nothing new enters the term language. What makes it CORRECT is what
// the rest of the integer work built:
//
//   - constant folding refuses a result outside the window (ADR 0009), so the
//     spine survives reduction instead of silently wrapping;
//   - the representation solver promotes it, because the spine's intermediate
//     values are not provably inside the window — so a literal used where a
//     bignum is wanted computes in arbitrary precision, and one used where an
//     `int` is required is REFUSED by bounded-by-default, which is the right
//     answer for a value that does not fit a machine word.
//
// The cost is a few operations for a constant, which an emission-time fold
// could remove later. The benefit is that a 400-digit literal needs no new term
// kind, no widening of `KInt`, and no reader that knows what a bignum is.
func bigLiteral(text string) *Term {
	v, ok := new(big.Int).SetString(text, 10)
	if !ok {
		return nil
	}
	neg := v.Sign() < 0
	if neg {
		v = new(big.Int).Neg(v)
	}
	base := big.NewInt(litChunk)
	var chunks []int64
	for v.Sign() > 0 {
		q, r := new(big.Int).QuoRem(v, base, new(big.Int))
		chunks = append(chunks, r.Int64())
		v = q
	}
	if len(chunks) == 0 {
		chunks = []int64{0}
	}
	// Horner from the most significant chunk down, so each step is one multiply
	// and one add and the tree is a spine rather than a sum of powers — a sum
	// would need 10^30 as a literal, which is the thing being avoided.
	out := Int(chunks[len(chunks)-1])
	for i := len(chunks) - 2; i >= 0; i-- {
		out = App(Name("*"), out, Int(litChunk))
		if chunks[i] != 0 {
			out = App(Name("+"), out, Int(chunks[i]))
		}
	}
	if neg {
		out = App(Name("-"), Int(0), out)
	}
	return out
}

// evalEndpoint evaluates a range endpoint at compile time, at ARBITRARY
// PRECISION.
//
// An endpoint describes a set, of any size (ADR 0079).
//
// The grammar is deliberately tiny — literals, negation, `+`, `-`, `*`, `pow` —
// because an endpoint is written by a person to say how big something gets, not
// computed.
//
// DIVISION IS ABSENT, and the honest reason is weaker than "it has a
// precondition". An endpoint has no variables, so every divisor here is a
// literal and division by zero is decidable at read time — that case could
// simply be refused. What is left is ROUNDING: `(int 0 (/ 100 3))` denotes
// [0, 33] and integer division reaches it silently, so an author who meant
// 100/3 has named a different set than they wrote. Nothing is unsound about
// admitting it; the rounded value can always be written directly, so the
// grammar declines to make the choice.
// EvalEndpoint is evalEndpoint for the IR's reader (docs/spec/ir.md §2.1),
// where a range endpoint past int64 arrives as the reader's big literal.
func EvalEndpoint(t *Term) (*big.Int, bool) { return evalEndpoint(t) }

func evalEndpoint(t *Term) (*big.Int, bool) {
	v, inf, ok := endpoint(t)
	return v, ok && inf == 0
}

// endpoint evaluates a range endpoint, which may be INFINITE.
//
// The third result is -1, 0 or +1 for −inf, a finite value, and +inf, and an
// infinite endpoint has no value. It is the top of the representation lattice
// (unbounded-rung.md §1): `(int 0 +inf)` denotes ℕ, `(int -inf +inf)` denotes ℤ,
// and neither is a set any machine word or any FIXED number of limbs contains.
//
// `+inf` and `-inf` are the vocabulary the compiler already prints — every
// interval report says `idx -inf..+inf` — so the declaration and the diagnostic
// finally use the same word for the same thing. They are ordinary names to the
// reader, because `+` and `-` are name characters here.
//
// Arithmetic on an infinity is REFUSED rather than defined. `(pow 2 +inf)` and
// `(+ +inf 1)` are not endpoints anyone means to write, and the extended reals'
// answers to them (`+inf`, `+inf`, and `+inf − +inf` undefined) are a semantics
// this language has no use for. An infinity may only stand alone.
func endpoint(t *Term) (*big.Int, int, bool) {
	if t == nil {
		return nil, 0, false
	}
	if t.Kind == KInt {
		return big.NewInt(t.Int), 0, true
	}
	if t.Kind == KName {
		switch t.Name {
		case "+inf":
			return nil, 1, true
		case "-inf":
			return nil, -1, true
		}
		return nil, 0, false
	}
	if t.Kind != KApp || len(t.Kids) < 2 || t.Kids[0].Kind != KName {
		return nil, 0, false
	}
	op, args := t.Kids[0].Name, t.Kids[1:]
	if op == "-" && len(args) == 1 {
		v, ok := evalEndpoint(args[0])
		if !ok {
			return nil, 0, false
		}
		return new(big.Int).Neg(v), 0, true
	}
	if len(args) != 2 {
		return nil, 0, false
	}
	a, ok1 := evalEndpoint(args[0])
	b, ok2 := evalEndpoint(args[1])
	if !ok1 || !ok2 {
		return nil, 0, false
	}
	switch op {
	case "+", "-", "*", "pow":
		v, ok := endpoint2(op, a, b)
		return v, 0, ok
	}
	return nil, 0, false
}

// endpoint2 is a op b where op is one an end is computed with.
func endpoint2(op string, a, b *big.Int) (*big.Int, bool) {
	switch op {
	case "+":
		return new(big.Int).Add(a, b), true
	case "-":
		return new(big.Int).Sub(a, b), true
	case "*":
		return new(big.Int).Mul(a, b), true
	case "pow":
		// A NEGATIVE OR ABSURD EXPONENT IS REFUSED rather than saturated. The
		// cap is generous — 2^1000000 is far past any representation anyone
		// will ask for — and it exists so a typo cannot ask the compiler to
		// build a gigabyte-long integer.
		if b.Sign() < 0 || !b.IsInt64() || b.Int64() > 1000000 {
			return nil, false
		}
		return new(big.Int).Exp(a, b, nil), true
	}
	return nil, false
}

func TypeName(t *Term) string {
	if t == nil {
		return ""
	}
	// THE READER IS CONTEXT-FREE, so `(tuple A B)` written as a TYPE arrives as
	// the term it reads as everywhere, `(fn (#k) (#k A B))`. A type is built from
	// a term here, so this is where that reading is inverted — the one place both
	// meet — and `#k` cannot be written in source, so nothing else has this shape.
	if t.Kind == KFn && len(t.Params) == 1 && t.Params[0] == "#k" {
		if b := t.Body(); b.Kind == KApp && (len(b.Kids) >= 3 || len(b.Kids) == 1) &&
			b.Kids[0].Kind == KName && b.Kids[0].Name == "#k" {
			return TypeName(&Term{Kind: KApp, Kids: append([]*Term{Name("tuple")}, b.Kids[1:]...)})
		}
	}
	if t.Kind == KName {
		if s, ok := SetNamed(t.Name); ok {
			return s
		}
		return t.Name
	}
	// A RECORD SET, (#recset "l₁ … lₙ" S₁ … Sₙ) (ADR 0128, data.md §4.1): its
	// canonical type `record(l₁: T₁, …, lₙ: Tₙ)`, labels in canonical order,
	// which the reader fixed. A component may be any type a tuple's may, and a
	// record: nesting is the associativity isomorphism, flattened where labels
	// become positions (record.go).
	if ty, ok := recordTypeName(t); ok {
		return ty
	}
	if t.Kind == KApp && len(t.Kids) == 2 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == "array" {
		// A BUFFER MAY NOT BE AN ELEMENT — ADR 0020 rule 6, and it is enforced
		// here because this is the one place a compound type is built.
		// NOR THE UNIT (data.md §3.6): a table of units is its length alone.
		if elem := TypeName(t.Kids[1]); elem != "" && elem != UnitType && !IsBuffer(elem) && !prodHoldsBuffer(elem) {
			return "array " + elem
		}
	}
	// `(array T1 T2 … Tn)`, n >= 2 — THE PRODUCT, and the spelling is the term's.
	//
	// products.md: a tuple is a function whose domain is a finite set, and
	// tables.md §5.3 had already written the consequence — *"a statically-indexed
	// heterogeneous `(array x y)` is a pair, and `(a 0)`/`(a 1)` are its
	// projections; the tuple is not a separate feature."* That sentence is the
	// type former, so the type former is spelled the way the term already is.
	//
	// ARITY DISAMBIGUATES AND IT IS NOT A TRICK. `(array V)` names one index set
	// — `Fin n` for an n nobody has stated — so it is homogeneous and its length
	// is dynamic. `(array A B)` names `Fin 2` exactly, so the family may vary.
	// One argument or many is precisely the static/dynamic distinction that
	// tables.md §5.3 says forces homogeneity, written in the type.
	//
	// The canonical form is DELIMITED where every other one is space-separated,
	// because a component may itself contain spaces — `int 0 255` does — and
	// `MapTypes` splits on the first space only because a map's key is always one
	// token. A comma cannot occur inside a type, so `prod(A, B)` parses back.
	//
	// RESPELLED `(tuple T1 … Tn)` (spec/data.md §3, §6): `(array int)` could not
	// tell a table of ints from a product of one, and `(array A B)` in a result
	// was read as two results, so arity was carrying a meaning a NAME should. A
	// buffer may be a component — several results may hand one back — and may
	// not be inside an array's element, which the `array` case above refuses.
	// `(tuple)`, THE UNIT (data.md §3.6): the product of no factors.
	if t.Kind == KApp && len(t.Kids) == 1 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == "tuple" {
		return UnitType
	}
	if t.Kind == KApp && len(t.Kids) >= 3 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == "tuple" {
		parts := make([]string, 0, len(t.Kids)-1)
		for _, k := range t.Kids[1:] {
			e := TypeName(k)
			// Rule 6 again, and one of its own: a buffer may not be a field,
			// for the reason it may not be an element — an observation must not
			// be able to extract an alias (ADR 0020).
			if e == "" || noFactor(e) {
				return ""
			}
			parts = append(parts, e)
		}
		return "prod(" + strings.Join(parts, ", ") + ")"
	}
	// `(buffer V)` — ADR 0020. A buffer is a NAMEABLE TYPE, so a function may
	// take its workspace instead of building one every call.
	//
	// IT IS A TYPE CONSTRUCTOR AND NOT AN ATTRIBUTE, which is the whole reason
	// this is affordable. Clean puts uniqueness on every type — `*[*Int]` — and
	// pays for it with attribute variables, an inequality lattice and inferred
	// coercions; ADR 0018 had already made the distinction one between two
	// CONSTRUCTORS, `(array V)` shared and immutable against a buffer linear and
	// scoped, so there is nothing to attach an attribute to. The one coercion
	// Clean infers we already write, as the freeze at `build`'s boundary.
	//
	// A BUFFER MAY NOT BE AN ELEMENT TYPE, and that is load-bearing rather than
	// tidy: it is what keeps the read-borrow free. `(b i)` yields a scalar or a
	// frozen array, so an observation CANNOT alias the buffer — which is why
	// reads-do-not-consume needs none of Wadler's `let!` or Odersky's observer
	// machinery. Refused here, at the one place a type is built.
	if t.Kind == KApp && len(t.Kids) == 2 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == "buffer" {
		if elem := TypeName(t.Kids[1]); elem != "" && !strings.HasPrefix(elem, "buffer ") {
			return "buffer " + elem
		}
	}
	// `(cell T)` — A CELL A HOST WRITES (spec/local.md §5): in a declaration's
	// parameter, the address of a T the host may read and write during the
	// call and does not keep. A cell holds a value, so not a buffer or a cell.
	if t.Kind == KApp && len(t.Kids) == 2 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == "cell" {
		if elem := TypeName(t.Kids[1]); elem != "" && !IsBuffer(elem) && !IsCell(elem) {
			return "cell " + elem
		}
	}
	// `(int LO HI)` — a RANGE is a type, which is ADR 0003's "mathematical
	// semantics, machine representation" written in the type language. The
	// range says what the value IS; the target says how wide it is stored.
	//
	// Canonicalised to "int LO HI" for the same reason `(array V)` becomes
	// "array V": types are strings here, and a compound one has to print.
	// `(map K V)` — a table whose index set is a finite subset of K
	// (maps.md §2). Canonicalised the same way `(array V)` is.
	//
	// K must be a type on which the language's `=` is defined, and today that
	// is exactly `int`. That is not a staging convenience: a map's domain
	// condition is `k ∈ dom m`, decided by equality on K, so `(map K V)` is
	// well-formed exactly where `=` is. The refusal is in MapType's caller so
	// that it can name the reason.
	if t.Kind == KApp && len(t.Kids) == 3 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == "map" {
		k, v := TypeName(t.Kids[1]), TypeName(t.Kids[2])
		// Rule 6 again: a buffer is not a key and not a value.
		if k != "" && v != "" && !IsBuffer(k) && !IsBuffer(v) && !IsProd(k) && !noFactor(v) {
			return "map " + k + " " + v
		}
		return ""
	}
	// `(int LO HI)` where each endpoint is a compile-time EXPRESSION, not only a
	// literal: `(int 0 (pow 2 70))`, `(int 0 (* 1000 1000))`.
	//
	// AN ENDPOINT IS A BOUND, NOT A VALUE, and that one distinction is what
	// makes this cheap. ADR 0012 constrains the integers a program COMPUTES
	// WITH; an endpoint describes a set. So the expression is evaluated here, at
	// arbitrary precision, and never becomes a term — which means no new term
	// kind, no big literal in the value language, and no widening of `KInt`.
	//
	// It also removes the need to write a big literal at all: the reader refuses
	// one, and `(pow 2 70)` says the same thing more legibly than seventy digits
	// would. `pow` and not `^`, because `^` is XOR on Go, JavaScript and Java
	// and a name should say what an operation IS (match.md's reason for `=`).
	if t.Kind == KApp && len(t.Kids) == 3 &&
		t.Kids[0].Kind == KName && t.Kids[0].Name == "int" {
		lo, loInf, ok1 := endpoint(t.Kids[1])
		hi, hiInf, ok2 := endpoint(t.Kids[2])
		if !ok1 || !ok2 {
			return ""
		}
		// AN INFINITE ENDPOINT MUST POINT OUTWARD. `(int +inf 0)` and
		// `(int 0 -inf)` denote the empty set, and `(int +inf +inf)` denotes a
		// point that is not an integer — none is a type, and refusing them here
		// is the same refusal `lo > hi` already gets.
		if loInf > 0 || hiInf < 0 {
			return ""
		}
		if loInf == 0 && hiInf == 0 && lo.Cmp(hi) > 0 {
			return "" // an empty range is not a type — see below
		}
		return "int " + endpointStr(lo, loInf) + " " + endpointStr(hi, hiInf)
	}
	// `(fixed D R)` — A GRID (ADR 0188, numbers.md §2): the elements of the
	// module (1/D)ℤ between R's ends, "fixed D LO HI", and `(D K R)` is
	// (fixed 10ᴷ R). D and K are constants, and R a range with finite ends: the grid restricted to an interval, the one
	// shape a rounding targets.
	// `(#f64 LO HI)` — F64 RESTRICTED TO AN INTERVAL, a separation of F64 by
	// constant bounds as the reader normalizes it (F64Grid): "f64 LO HI".
	if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && t.Kids[0].Name == F64GridName &&
		t.Kids[1].Kind == KDec && t.Kids[2].Kind == KDec {
		return F64Type(t.Kids[1].Dec, t.Kids[2].Dec)
	}
	// `(float 2 P EMIN EMAX)` — A BINARY FORMAT WITHIN F64 (ADR 0291), its ends after it where a separation gave it some
	if t.Kind == KApp && (len(t.Kids) == 5 || len(t.Kids) == 7) && t.Kids[0].Kind == KName && t.Kids[0].Name == FloatSetName {
		return floatTerm(t)
	}
	if t.Kind == KApp && len(t.Kids) == 3 && t.Kids[0].Kind == KName && (t.Kids[0].Name == DecSetName || t.Kids[0].Name == FixedSetName) {
		k, kInf, ok := endpoint(t.Kids[1])
		r := TypeName(rangeType(t.Kids[2]))
		lo, hi, isRange := IntRangeBig(r)
		if !ok || kInf != 0 || !isRange {
			return ""
		}
		if t.Kids[0].Name == FixedSetName {
			if k.Sign() <= 0 || k.BitLen() > 4096 {
				return ""
			}
			return GridType(k, lo, hi)
		}
		if !k.IsInt64() || k.Sign() < 0 || k.Int64() > 1000 {
			return ""
		}
		return GridType(new(big.Int).Exp(ten, k, nil), lo, hi)
	}
	// WHO MAY BE SENT AN ELEMENT OF M (spec/processes.md §2), a head no source writes, so no parameter's name
	if t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == AddressType {
		if m := TypeTerm(t.Kids[1]); m != "" && !IsBuffer(m) {
			return AddressIn(m)
		}
	}
	return ""
}

// PlantVariantPlaceNoSet reads no set in a place that holds a variant, as before (TestAPlaceOfAVariantIsLent).
var PlantVariantPlaceNoSet bool

// PlantVariantTableCrosses lets a table of a variant be an entry point's, whose caller has none (TestATableOfAVariantIsASet).
var PlantVariantTableCrosses bool

// PlantVariantTableNoSet reads no set in a table of a variant that carries something, as before (TestATableOfAVariantIsASet).
var PlantVariantTableNoSet bool

// TypeTerm is TypeName extended by `(F A₁ … Aₙ)` — A TYPE CONSTRUCTOR APPLIED TO
// ITS ARGUMENTS (spec/data.md §5.5.1). A parameterised variant declaration is
// F : Typeⁿ → Type, and an instance is identified APPLICATIVELY, by the
// declaration and its arguments, so its canonical spelling is `F(A₁, …, Aₙ)`,
// delimited for products.md §2's reason: an argument may contain spaces.
//
// IT IS A SEPARATE FUNCTION BECAUSE THE GRAMMAR IS AMBIGUOUS WITHOUT POSITION.
// A parameter is `TYPE | (NAME TYPE)`, and `(i int)` is both a named parameter
// and `i` applied to `int`. So the applied production is admitted only where a
// named parameter cannot stand — a result, the type of a named parameter, and a
// type argument — and TypeName, which every parameter list reads, keeps exactly
// the language it had. The reader is context-free and cannot know whether F is
// a variant type; Load resolves F and refuses it if it is not one.
func TypeTerm(t *Term) string {
	if ty := TypeName(t); ty != "" {
		return ty
	}
	// A PRODUCT IN A RESULT is a product of results, so each factor is read in
	// the result's position too: `0..N × result.Result((), E)` (ADR 0112's
	// windows ReadAt, the first J definition answering one).
	if t != nil && t.Kind == KFn && len(t.Params) == 1 && t.Params[0] == "#k" {
		if b := t.Body(); b.Kind == KApp && len(b.Kids) >= 3 && b.Kids[0].Kind == KName && b.Kids[0].Name == "#k" {
			parts := make([]string, 0, len(b.Kids)-1)
			for _, k := range b.Kids[1:] {
				e := TypeTerm(k)
				if e == "" || noFactor(e) {
					return ""
				}
				parts = append(parts, e)
			}
			return "prod(" + strings.Join(parts, ", ") + ")"
		}
	}
	// A TABLE OF A VARIANT THAT CARRIES SOMETHING, or of an Option: its entries are read here too (the book's finding 363).
	if t != nil && t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && (t.Kids[0].Name == "array" || t.Kids[0].Name == "buffer") && !PlantVariantTableNoSet {
		if el := TypeTerm(t.Kids[1]); el != "" && !IsBuffer(el) && !prodHoldsBuffer(el) {
			return t.Kids[0].Name + " " + el
		}
	}
	// AND A PLACE THAT HOLDS ONE, `k ∈ Option(T) inout`: a place's set is its value's (ADR 0135), and a parameter's may be a variant (ADR 0165).
	if t != nil && t.Kind == KApp && len(t.Kids) == 2 && t.Kids[0].Kind == KName && t.Kids[0].Name == "cell" && !PlantVariantPlaceNoSet {
		if el := TypeTerm(t.Kids[1]); el != "" && !IsBuffer(el) && !IsCell(el) && !IsProd(el) {
			return "cell " + el
		}
	}
	if t == nil || t.Kind != KApp || len(t.Kids) < 2 || t.Kids[0].Kind != KName || typeFormers[t.Kids[0].Name] {
		return ""
	}
	args := make([]string, 0, len(t.Kids)-1)
	for _, k := range t.Kids[1:] {
		a := TypeTerm(k)
		// ADR 0020 rule 6: an argument lands in a payload, which `case` binds,
		// and binding is an observation.
		if a == "" || IsBuffer(a) {
			return ""
		}
		args = append(args, a)
	}
	return t.Kids[0].Name + "(" + strings.Join(args, ", ") + ")"
}

// typeFormers are the heads the type language owns; any other head applied to
// arguments is a declared type constructor.
var typeFormers = map[string]bool{
	"array": true, "tuple": true, "buffer": true, "map": true, "int": true, "cell": true,
	"fn": true, "record": true, "prod": true,
	// a grid, fixed(d, lo..hi) and its abbreviation D(k, lo..hi) in a set, and
	// "fixed D LO HI" canonically (ADR 0188)
	DecSetName: true, FixedSetName: true,
	// a binary format, float(2, p, emin, emax), "float P EMIN EMAX" canonically (ADR 0291)
	FloatSetName: true,
	// F64 restricted to an interval, "f64 LO HI" canonically (F64Grid)
	F64GridName: true,
}

// IsTypeFormer reports whether a name is one of them. The emitter asks when it
// has to tell a NAMED PARAMETER from a compound type — `(i int)` from
// `(array int)` — which is the one place the declaration grammar is ambiguous
// without position (spec/data.md §5.5.1).
func IsTypeFormer(n string) bool { return typeFormers[n] }

// Applied splits a canonical applied type `F(A, B)` into its constructor and
// arguments. Arguments are split at parenthesis depth zero, because an
// argument may itself be applied: `result(option(int), int)`.
func Applied(ty string) (string, []string, bool) {
	open := strings.IndexByte(ty, '(')
	if open <= 0 || !strings.HasSuffix(ty, ")") || IsProd(ty) || strings.ContainsRune(ty[:open], ' ') {
		return "", nil, false
	}
	var args []string
	depth, start := 0, open+1
	inner := ty[:len(ty)-1]
	for i := open + 1; i < len(inner); i++ {
		switch inner[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				args = append(args, strings.TrimSpace(inner[start:i]))
				start = i + 1
			}
		}
	}
	args = append(args, strings.TrimSpace(inner[start:]))
	return ty[:open], args, true
}

// ResultName is what a postcondition calls the value a call produces. It is a
// reserved name inside an `ensures` and nowhere else; the language has no
// `result` keyword and a program may still use the name for anything that is
// not a parameter of a function carrying one.
const ResultName = "result"

// ResultComponent names the j-th component of a tuple result in a host
// declaration's `ensures` (j from 0): a header's group result `(q ∈ B, n ∈ N, r ∈ E)`
// names its components, and the reader renames each to its position, as a single
// named result is renamed to ResultName. The `#` keeps a program from writing it.
func ResultComponent(j int) string { return ResultName + "#" + strconv.Itoa(j) }

// ResultWhole names the j-th component as the header writes it, where that is a variant: ResultComponent counts what a result is held in, a variant's tag and its slots each.
func ResultWhole(j int) string { return ResultName + "#whole" + strconv.Itoa(j) }

// PlantTagIsALabel reads `result.'ok` as a field of a value named result (TestAClaimOnAResultThatMayFail).
var PlantTagIsALabel bool

// PlantVariantResultFlat reads a claim on a variant's result of its tag alone (TestAClaimOnAResultThatMayFail).
var PlantVariantResultFlat bool

// prodHoldsBuffer is ADR 0020's rule 6 for a product element: a buffer may not
// be a field of a table's element any more than the element itself.
func prodHoldsBuffer(ty string) bool {
	for _, p := range ProdTypes(ty) {
		if IsBuffer(p) {
			return true
		}
	}
	return false
}

func endpointStr(v *big.Int, inf int) string {
	switch {
	case inf > 0:
		return "+inf"
	case inf < 0:
		return "-inf"
	}
	return v.String()
}

// ZRange is ℤ written as the range with both ends open. `Int` canonicalizes to
// "int", which a target holding a bignum reads as its word in a value's type;
// as a CLAIM it is ℤ (ADR 0147), so an ascription of it, a binder's `x ∈ Int`,
// is written in this spelling, which every consumer already reads as the
// consent above the word (Word.ValueType). A definition's result `(Int)` is not
// (AscribeWide; the book's finding 116).
const ZRange = "int -inf +inf"

// AscribedSet is the set an ascription of ty states: ℤ as ZRange, any other set
// as it is.
func AscribedSet(ty string) string {
	if ty == "int" && !PlantZAscribedAsWord {
		return ZRange
	}
	return ty
}

// PlantZAscribedAsWord leaves `Int` "int" in an ascription, the word's spelling
// on a host with a bignum, as before: `sum ∈ Int = lo + hi` is then refused on
// Go and the JVM and accepted on windows (TestIntIsAConsentOnEveryTarget).
var PlantZAscribedAsWord bool

// UnboundedRange reports whether a range type has an INFINITE endpoint — the
// top of the representation lattice, where no fixed number of limbs suffices.
//
// It is the distinction the whole ladder turns on and the one the type language
// could not make until `+inf` existed: `(int 0 (pow 2 1000))` is finite, so it
// has a limb count and a `build` of known length; `(int 0 +inf)` has neither and
// must fall back to whatever arbitrary-precision the target ships.
//
// `IntRangeBig` deliberately does NOT read one — an infinite endpoint is not a
// `*big.Int` — so every existing consumer sees "not a finite range", which is
// exactly what it is.
func UnboundedRange(ty string) bool {
	if !strings.HasPrefix(ty, "int ") {
		return false
	}
	f := strings.Fields(ty)
	if len(f) != 3 {
		return false
	}
	return f[1] == "-inf" || f[2] == "+inf"
}

// RangeBounds reads whichever endpoints of a range are USABLE AS FACTS: finite,
// and small enough to be a term.
//
// It is deliberately weaker than `IntRangeBig`, and the weakness is the point.
// A premise is a conjunction, so dropping one half is sound — it says less —
// while dropping the half that IS expressible says nothing at all, which is
// what happened before this existed:
//
//	(int 0 +inf)          non-negative, and unbounded above
//	(int 0 (pow 2 1000))  non-negative, with an upper bound no term can hold
//
// Both are half-open as far as the linear fragment is concerned, and both were
// contributing NOTHING, because the desugaring demanded two int64 endpoints.
// Non-negativity is exactly what a bignum representation can spend —
// bigarith-2026-08-28 measured sign handling as a real cost — so this is
// unbounded-rung.md §4.2's claim that `+inf` "carries something the
// representation can spend", made true.
func RangeBounds(ty string) (lo, hi int64, haveLo, haveHi bool) {
	if !strings.HasPrefix(ty, "int ") {
		return 0, 0, false, false
	}
	f := strings.Fields(ty)
	if len(f) != 3 {
		return 0, 0, false, false
	}
	if v, ok := new(big.Int).SetString(f[1], 10); ok && v.IsInt64() {
		lo, haveLo = v.Int64(), true
	}
	if v, ok := new(big.Int).SetString(f[2], 10); ok && v.IsInt64() {
		hi, haveHi = v.Int64(), true
	}
	return lo, hi, haveLo, haveHi
}

// arrowCodomain is ∀ u₁ ∈ S₁ : … ∀ uₙ ∈ Sₙ : c(ū) ∈ R for a parameter c whose
// set is an arrow with a result R that bounds, or nil.
func arrowCodomain(pm SigParam) *Term {
	if pm.Arrow == nil {
		return nil
	}
	sets, r, _ := ArrowParts(pm.Arrow)
	// the quantifier's binders are the arrow's own parameters, as written,
	// apart from the parameter c itself
	us := make([]*Term, len(sets))
	for i := range sets {
		n := fmt.Sprintf("#u%d", i+1)
		if len(pm.Arrow.Kids) == 5 && i+1 < len(pm.Arrow.Kids[4].Kids) && pm.Arrow.Kids[4].Kids[i+1].Kind == KStr {
			if w := pm.Arrow.Kids[4].Kids[i+1].Str; w != pm.Name {
				n = w
			}
		}
		us[i] = Name(n)
	}
	in := rangeClaim(TypeName(r), App(Name(pm.Name), us...))
	if in == nil {
		return nil
	}
	for i := len(sets) - 1; i >= 0; i-- {
		in = App(Name(ForallName), quantifierSet(sets[i]), Fn([]string{us[i].Name}, in))
	}
	return in
}

// quantifierSet is a parameter's set as a formula's quantifier writes it: a
// range lo..hi, an infinite end `-inf` or `+inf`; any other set as it is.
func quantifierSet(s *Term) *Term {
	ty := TypeName(s)
	if ty == "int" {
		return Name("Int") // ℤ, as a program's formula spells it
	}
	f := strings.Fields(ty)
	if len(f) != 3 || f[0] != "int" {
		return s
	}
	end := func(at int, none string) *Term {
		v, ok := new(big.Int).SetString(f[at], 10)
		if !ok || PlantArgumentEndsDropped && !v.IsInt64() {
			return Name(none)
		}
		return IntLiteral(v.String())
	}
	l, h := end(1, "-inf"), end(2, "+inf")
	if l.Kind == KName && h.Kind == KName {
		return s
	}
	return App(Name(".."), l, h)
}

// PlantArgumentEndsDropped leaves out an end past int64 of what a function is given, as before: `fn(a ∈ 0..2^64-1, b ∈ 0..2^64-1) (0..2^64-1)` was owed of every natural number, and `a mod 2^64` alone met
// it (TestALawOfBitsIsOfOneBit).
var PlantArgumentEndsDropped bool

// PlantArrowCodomainDropped reads an arrow's result set as no claim: a
// comparator's codomain is then neither assumed nor owed, and a call with a λ
// outside it compiles (TestAComparatorIsAPureArrow).
var PlantArrowCodomainDropped bool

// rangePremise is what a range says about a name, as a term — the conjunction
// of whichever halves RangeBounds could read. It returns nil when the range
// says nothing expressible, which `(int -inf +inf)` does. It is a PREMISE's
// reading: an end past int64 is dropped, a weaker assumption and so sound
// (TestAHalfOpenRangeIsStillAPremise). A claim's is rangeClaim.
func rangePremise(ty string, n *Term) *Term {
	lo, hi, haveLo, haveHi := RangeBounds(ty)
	var out *Term
	if haveLo {
		out = App(Name("<="), Int(lo), n)
	}
	if haveHi {
		c := App(Name("<="), n, Int(hi))
		if out == nil {
			out = c
		} else {
			out = conj(out, c)
		}
	}
	return out
}

// rangeClaim is what a range CLAIMS of a name: every finite end, each an
// element of ℤ (ADR 0156), past int64 the constant's Horner form (IntLiteral),
// and only an infinite end omitted. A claim is an obligation, and dropping an
// end of one is a claim unchecked (ADR 0179); under PlantResultEndsDropped it
// is read as a premise, as before.
func rangeClaim(ty string, n *Term) *Term {
	if PlantResultEndsDropped {
		return rangePremise(ty, n)
	}
	if !strings.HasPrefix(ty, "int ") {
		return nil
	}
	f := strings.Fields(ty)
	if len(f) != 3 {
		return nil
	}
	var out *Term
	if v, ok := new(big.Int).SetString(f[1], 10); ok {
		out = App(Name("<="), IntLiteral(v.String()), n)
	}
	if v, ok := new(big.Int).SetString(f[2], 10); ok {
		c := App(Name("<="), n, IntLiteral(v.String()))
		if out == nil {
			out = c
		} else {
			out = conj(out, c)
		}
	}
	return out
}

// PlantResultEndsDropped reads a range claimed of a name as a premise, its ends past
// int64 dropped: an arrow's codomain `(0..2^80)` claims only 0 <= g(u), and a λ
// answering 5·2⁷⁸ is accepted where it is owed (TestAnArrowsCodomainPastTheWordIsOwed).
// A result's set was read so too until the evaluator alone decided it (owedsweep).
var PlantResultEndsDropped bool

func showEndpoint(v *big.Int) string {
	s := v.String()
	neg := ""
	if strings.HasPrefix(s, "-") {
		neg, s = "-", s[1:]
	}
	if len(s) <= 20 {
		return neg + s
	}
	return fmt.Sprintf("%s%s.%se%d (%d digits)", neg, s[:1], s[1:4], len(s)-1, len(s))
}

// IntRangeBig reads a `(int LO HI)` type back at full precision.
//
// `IntRange` is this narrowed to `int64` and reports failure when an endpoint
// does not fit — which is what keeps every existing consumer honest: a range it
// cannot represent looks like "not a range" rather than like a smaller one.
// RangeEnds is a range's ends, finite or not: nil for an infinite one, so
// `int 0 +inf` (Nat) is (0, nil). ok is false for anything but a range.
func RangeEnds(ty string) (lo, hi *big.Int, ok bool) {
	f := strings.Fields(ty)
	if len(f) != 3 || f[0] != "int" {
		return nil, nil, false
	}
	end := func(s, inf string) (*big.Int, bool) {
		if s == inf {
			return nil, true
		}
		v, ok := new(big.Int).SetString(s, 10)
		return v, ok
	}
	lo, ok1 := end(f[1], "-inf")
	hi, ok2 := end(f[2], "+inf")
	if !ok1 || !ok2 || (lo != nil && hi != nil && lo.Cmp(hi) > 0) {
		return nil, nil, false
	}
	return lo, hi, true
}

func IntRangeBig(ty string) (*big.Int, *big.Int, bool) {
	if !strings.HasPrefix(ty, "int ") {
		return nil, nil, false
	}
	f := strings.Fields(ty)
	if len(f) != 3 {
		return nil, nil, false
	}
	lo, ok1 := new(big.Int).SetString(f[1], 10)
	hi, ok2 := new(big.Int).SetString(f[2], 10)
	if !ok1 || !ok2 || lo.Cmp(hi) > 0 {
		return nil, nil, false
	}
	return lo, hi, true
}

// IntRange reads a `(int LO HI)` type back. A plain `int` is not a range: it is
// the portable window (ADR 0012) and carries no representation claim.
func IntRange(ty string) (int64, int64, bool) {
	if !strings.HasPrefix(ty, "int ") {
		return 0, 0, false
	}
	var lo, hi int64
	if n, err := fmt.Sscanf(ty, "int %d %d", &lo, &hi); n != 2 || err != nil {
		return 0, 0, false
	}
	if lo > hi {
		return 0, 0, false
	}
	return lo, hi, true
}

// BigType is what a range above a target's word means: arbitrary precision.
// It is the top of the representation ladder ADR 0003 opened — narrower than a
// word, a word, and above it this — and a target spells it in its own file.
const BigType = "big"

// MapTypes reads a `(map K V)` type back into its key and value types.
//
// A map type is `map K V` where both halves are themselves canonical type
// strings. V may be compound — `map int (array f64)` is `map int array f64` —
// so the split is on the FIRST space of the remainder, which is unambiguous
// because K may not be compound: K is restricted to types the language's `=`
// decides, and every one of those is a bare name.
func MapTypes(ty string) (string, string, bool) {
	if !strings.HasPrefix(ty, "map ") {
		return "", "", false
	}
	rest := ty[len("map "):]
	i := strings.Index(rest, " ")
	if i <= 0 || i == len(rest)-1 {
		return "", "", false
	}
	return rest[:i], rest[i+1:], true
}

// MapKeyRange is the range a map's keys are declared in, anywhere in ty, which is not built: a map's keys are in Int or in String, a bare name (MapTypes),
// and that each is in a range is a claim of a map's keys (settypes-research §5).
func MapKeyRange(ty string) (string, bool) {
	fs := strings.Fields(ty)
	end := func(s string) bool {
		_, ok := new(big.Int).SetString(s, 10)
		return ok || s == "+inf" || s == "-inf"
	}
	for i := 0; i+4 < len(fs); i++ {
		if fs[i] == "map" && fs[i+1] == "int" && end(fs[i+2]) && end(fs[i+3]) {
			return strings.Join(fs[i+1:i+4], " "), true
		}
	}
	return "", false
}

// MapKeyOK reports whether K may be a map's key type.
//
// A key needs its sort's equality and, on every host, a dictionary that decides by it: the
// integers, and the strings since ADR 0189 item 7, a hash of whose bytes agrees with Δ. A
// Boolean's and a product's are not built.
func MapKeyOK(k string) bool {
	if _, _, ok := IntRange(k); ok {
		return true
	}
	return k == "int" || k == "string"
}

// ArrayElem returns the element type of an `(array V)` type, or "".
func ArrayElem(ty string) string {
	if strings.HasPrefix(ty, "array ") {
		return ty[len("array "):]
	}
	// A BUFFER IS A TABLE FOR EVERY PURPOSE BUT ALIASING. Its element range, its
	// width, its indexing and its bounds obligations are an array's — what
	// differs is who may hold it, which is ADR 0018's distinction and is not a
	// question about elements. So every consumer that asks "what does this table
	// hold" gets the same answer for both, and none of them learns that buffers
	// exist.
	if strings.HasPrefix(ty, "buffer ") {
		return ty[len("buffer "):]
	}
	return ""
}

// BufferElem is ArrayElem restricted to a buffer, for the one caller that has to
// tell them apart: the linearity check, which applies to a buffer and not to an
// array.
func BufferElem(ty string) string {
	if strings.HasPrefix(ty, "buffer ") {
		return ty[len("buffer "):]
	}
	return ""
}

// noFactor is whether a set is no factor of a product, nor a map's value: the unit, which holds nothing. A PRODUCT IS A RECORD LABELLED BY PLACE (ADR 0300), so it stands wherever a record does: in another, at a definition's parameter, in a map. PlantProductIsAnElement keeps one to a table's elements, as before (TestAProductStandsWhereARecordDoes).
func noFactor(ty string) bool { return ty == UnitType || PlantProductIsAnElement && IsProd(ty) }

// PlantProductIsAnElement: see noFactor.
var PlantProductIsAnElement bool

// IsProd reports whether a type is the n-ary product, and ProdTypes reads its
// components back. The canonical form is `prod(A, B, …)`; a component never
// contains a comma, because a type never does.
// UnitType is the canonical spelling of `(tuple)`, the terminal object 1: the
// product spelling with no components (data.md §3.6).
const UnitType = "prod()"

func IsProd(ty string) bool {
	return strings.HasPrefix(ty, "prod(") && strings.HasSuffix(ty, ")")
}

// ProdTypes returns the components of a product type, or nil.
func ProdTypes(ty string) []string {
	if !IsProd(ty) {
		return nil
	}
	inner := ty[len("prod(") : len(ty)-1]
	if inner == "" {
		return nil
	}
	// AT DEPTH ZERO, as Applied splits: a factor may be an applied type
	// `F(A, B)`, whose commas are its own (ADR 0112).
	var parts []string
	depth, start := 0, 0
	for i := 0; i < len(inner); i++ {
		switch inner[i] {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 && i+1 < len(inner) && inner[i+1] == ' ' {
				parts = append(parts, inner[start:i])
				start = i + 2
			}
		}
	}
	parts = append(parts, inner[start:])
	for _, p := range parts {
		if p == "" {
			return nil
		}
	}
	return parts
}

// IsBuffer reports whether a declared type is ADR 0020's unique, linear table.
func IsBuffer(ty string) bool { return strings.HasPrefix(ty, "buffer ") }

// IsCell reports a cell type, `cell T` (spec/local.md §5), and CellElem its T.
func IsCell(ty string) bool { return strings.HasPrefix(ty, "cell ") }

// CellElem is a cell type's element, or "".
func CellElem(ty string) string {
	if IsCell(ty) {
		return ty[len("cell "):]
	}
	return ""
}

// allNames reports whether a term is a list of names — a parameter list, and
// nothing else. `(a b)` is one; `((a b) c)`, `(a 1)` and a bare name are not.
func allNames(t *Term) bool {
	if t == nil || t.Kind != KApp {
		return false
	}
	for _, k := range t.Kids {
		if k.Kind != KName {
			return false
		}
	}
	return true
}

// at prefixes a message with a line when there is one. A form read by ToForm
// carries no line, and "line 0" is worse than no line at all.
func at(line int) string {
	if line <= 0 {
		return ""
	}
	return fmt.Sprintf("line %d: ", line)
}

// PlantUnitNoClaim reads a declared `()` result as no claim, as before: a body
// returning a value must then be accepted (TestTheUnitIsNoInteger).
var PlantUnitNoClaim bool

// notAType is a header's set that is no type, said in J. A range whose ends
// are reversed is the empty set: no integer lies between them, so no value
// inhabits it (book finding 25, where the message printed (int 9 0)).
func notAType(name string, ty *Term) error {
	if holdsArrowTerm(ty) { // PlantTheoryPlaceUnsaid
		return fmt.Errorf("%s: a record of functions is the set of a definition's parameter alone, `fn f(m ∈ record { op ∈ fn(…) (S), … })`: functions are given while the program is "+
			"compiled and are no value of the run, so none is in a table, in a place that is lent, in a variant or in what a definition answers (ADR 0298)", ShowName(name))
	}
	if ty.Kind == KApp && len(ty.Kids) == 3 && ty.Kids[0].Kind == KName && ty.Kids[0].Name == "int" {
		lo, ok1 := EvalEndpoint(ty.Kids[1])
		hi, ok2 := EvalEndpoint(ty.Kids[2])
		if ok1 && ok2 && lo.Cmp(hi) > 0 {
			return fmt.Errorf("%s: the set %s..%s is empty: no integer is at least %s and at most %s, "+
				"so no value inhabits it. Write the smaller end first", ShowName(name), lo, hi, lo, hi)
		}
	}
	shown := ShowTerm(ty)
	if ty.Kind == KApp && len(ty.Kids) == 3 && ty.Kids[0].Kind == KName && ty.Kids[0].Name == "int" {
		shown = ShowTerm(ty.Kids[1]) + ".." + ShowTerm(ty.Kids[2]) // the range as J writes it
		// A SET IS READ BEFORE ANYTHING IS COMPUTED, so an end that is would have to be, and the refusal says which, and what says the same: a `where`, whose terms are the program's (finding 334)
		for _, e := range ty.Kids[1:] {
			if _, _, ok := endpoint(e); ok {
				continue
			}
			what, say := ShowTerm(e), "say `where x <= "+ShowTerm(e)+"` of the parameter x"
			if e.Kind != KName {
				say = "name it, `top = …`, and say `where x <= top` of the parameter x"
			}
			if e.Kind == KApp && e.Kids[0].Kind == KName && e.Kids[0].Name == NotationName {
				what = "a notation's answer"
			}
			return fmt.Errorf("%s: %s is no end of a range, which is a number where the program is read, a numeral or a constant that is one, or in a header a term over the parameters before it: %s", ShowName(name), what, say)
		}
	}
	if ty.Kind == KApp && len(ty.Kids) == 2 && ty.Kids[0].Kind == KName && ty.Kids[0].Name == "array" && ty.Kids[1].Kind == KApp && TypeTerm(ty.Kids[1]) == "" {
		if e := ty.Kids[1]; len(e.Kids) == 3 && e.Kids[0].Kind == KName && e.Kids[0].Name == "int" {
			set := ShowTerm(e.Kids[1]) + ".." + ShowTerm(e.Kids[2]) // what a table's elements are held in is chosen from the ends (opened)
			return fmt.Errorf("%s: a table's elements are held in what their set needs, and nothing before it says how large the ends of %s are: give each parameter in them a range, or the elements one, `t ∈ Array(0..2^31 - 1)`, and say the rest in a "+
				"`where`", ShowName(name), set)
		}
	}
	parts := ty.Kids
	if ty.Kind == KFn { // a tuple's
		parts = ty.Body().Kids
	}
	for _, k := range parts { // a part of it that is none is what to say
		if k.Kind == KApp && len(k.Kids) == 3 && k.Kids[0].Kind == KName && k.Kids[0].Name == "int" && TypeTerm(k) == "" {
			return notAType(name, k)
		}
	}
	return fmt.Errorf("%s: %s is not a type", ShowName(name), shown)
}
