package core

import (
	"fmt"
	"slices"
	"strings"
)

// PROCESSES (spec/processes.md, ADR 0270, 0272, 0273). `receive M` in a header is the set of messages the function's process takes; `receive { p -> e; … }` is the one new form,
// and D makes it no new eliminator: a case on what `#receive()` answers, the first waiting message, whose `else` leaves it where it was, `#pass()`, an operation into ∅ as `abandon` is
// (lowering-research §4). `self` is bound by the clause. `start`, `send` and `watch` are functions of the language's, and a program's own of the name is nearer.
const (
	ReceiveName = "#receive"
	PassName    = "#pass"
	SelfName    = "#self"
	StartName   = "#start"
	SendName    = "#send"
	WatchName   = "#watch"
	// AfterName is `send(a, m, ms)`: m goes to a, and arrives no sooner than ms thousandths of a second from now (ADR 0286).
	AfterName = "#after"
	// YieldName is no program's: where a program is run in another of its orders, a place its process may stop at though it waits for nothing (ir/orders.go).
	YieldName = "#yield"
	// AddressType heads the set of who may be sent an element of M.
	AddressType = "#address" // no name a target or a program writes: `mail.Address` is a set of Go's
	AddressSet  = "Address"
	// EndingType is how a process ended, what `watch` tells: a set of the language's, whose two words are the program's where it has its own.
	EndingType = "#ending"
	EndingSet  = "Ending"
)

// BegunSuffix ends the name of the definition a process begun with a function is, `keep#begun1` (eval/suspend.go).
const BegunSuffix = "#begun"

// HeldSuffix ends the name of what such a function holds, a parameter of that definition.
const HeldSuffix = "#held"

// ShowParam is a definition's parameter as a refusal says it: `f's parameter n`, or what a function given to a process holds.
func ShowParam(def, param string) string {
	if n, _, held := strings.Cut(param, HeldSuffix); held {
		if n == "" || n[0] == '#' { // a pattern's: what it matched has no name of the program's
			return "a value held by the function given to " + ShowName(def)
		}
		return ShowName(n) + ", held by the function given to " + ShowName(def) + ","
	}
	if tag, of := strings.CutPrefix(param, "m"); of && (def == "send" || def == "watch") && (tag == "" || tag[0] == '\'') { // no parameter anyone wrote (the book's finding 360)
		what := map[string]string{"send": "the message sent", "watch": "the message a watch asks for"}[def]
		if tag == "" {
			return what
		}
		return "what `" + tag + "` carries in " + what
	}
	if at := strings.LastIndexByte(param, '\''); at > 0 { // the payload of a variant: `d'some` is no name of the program's (the book's finding 365)
		tag, part, _ := strings.Cut(param[at:], ".")
		if part != "" {
			part = "the " + part + " of "
		}
		return part + "what `" + tag + "` carries in " + ShowParam(def, param[:at])
	}
	return ShowName(def) + "'s parameter " + ShowName(param)
}

// ShowPart is ShowParam where the sentence goes on with what is wrong with its kind: `f's n`, and a payload as ShowParam has it.
func ShowPart(def, param string) string {
	if strings.LastIndexByte(param, '\'') > 0 {
		return ShowParam(def, param)
	}
	return ShowName(def) + "'s " + ShowName(param)
}

func endingSum() *Sum {
	return &Sum{Name: EndingType, Variants: []Variant{{Name: "finished"}, {Name: "crashed"}}}
}

// EndingOf is the language's name of a word of Ending's, `'crashed`, or of its tag's, which a program's own of that word is nearer than.
func EndingOf(word string) string { return "#ends." + word }

// WordsOf is what stands before a variant's words in their names, of the variant's own: its module's path.
func WordsOf(key string) string {
	if key == EndingType {
		return EndingOf("")
	}
	return key[:strings.LastIndex(key, ".")+1]
}

// Endings are Ending's two, in the order `watch` is given their messages.
func Endings() [2]string { return [2]string{EndingOf("'finished"), EndingOf("'crashed")} }

// processWords are the names of the language's functions of processes, as a program writes them, and `remove`, which is written as they are: where nothing nearer has the name.
var processWords = func() map[string]string {
	out := map[string]string{"start": StartName, "send": SendName, "watch": WatchName, "remove": RemoveName}
	for _, v := range endingSum().Variants {
		for _, n := range []string{TagSym(v.Name), TagSym(v.Name) + "#tag"} {
			out[n] = EndingOf(n)
		}
	}
	return out
}()

// processShown is processWords' inverse, for a message.
func processShown(n string) (string, bool) {
	if n == AfterName {
		return "send", true
	}
	for w, q := range processWords {
		if q == n {
			return w, true
		}
	}
	return "", false
}

// receives says a case's scrutinee is a `receive`'s message.
func receives(scrut *Term) bool {
	return scrut.Kind == KApp && len(scrut.Kids) == 1 && scrut.Kids[0].Kind == KName && scrut.Kids[0].Name == ReceiveName
}

// receiveForm is a `receive`'s case: with an arm that leaves the message where the arms do not take every one, and without where they do, as the case's own rules decide.
func receiveForm(t *Term, look ctorLookup) (*Term, error) {
	n := len(t.Kids)
	if n < 4 {
		return nil, fmt.Errorf("a `receive` has at least one arm, `PATTERN -> VALUE`: with none it waits for nothing")
	}
	if last := t.Kids[n-2]; last.Kind == KName && last.Name == "else" {
		return nil, fmt.Errorf("a `receive` has no `else`: a message no arm takes is left where it is, and `m -> e` takes any (spec/processes.md §1)")
	}
	u := *t
	u.Kids = append(append([]*Term(nil), t.Kids...), Name("else"), App(Name(PassName)))
	out, err := caseOf(&u, look)
	if err != nil && strings.Contains(err.Error(), "`else` is dead") {
		return caseOf(t, look)
	}
	return out, err
}

// processNames are the operations of a process, as the core has them.
var processNames = map[string]bool{ReceiveName: true, PassName: true, SelfName: true, StartName: true, SendName: true, WatchName: true, AfterName: true}

// CheckProcesses is processes.md §3's judgement of who may take messages: `receive`, `self` and `watch` stand under a clause, a function with a clause is called under the same one
// or begun by `start`, and what `start` is given is a call of a definition that answers `()`.
func (p *Program) CheckProcesses() error {
	if PlantClauseUnasked {
		return nil
	}
	for _, n := range sortedKeys(p.Defs) {
		takes := ""
		if s := p.Sigs[n]; s != nil {
			takes = s.Takes
		}
		if err := p.underClause(p.Defs[n], takes, n); err != nil {
			return err
		}
	}
	return nil
}

func (p *Program) underClause(t *Term, takes, in string) error {
	refuse := func(at *Term, f string, a ...any) error {
		where := ShowName(in)
		if at.Line > 0 {
			where += ", " + Where(at.Line, in)
		}
		return fmt.Errorf("%s: %s", where, fmt.Sprintf(f, a...))
	}
	if t == nil {
		return nil
	}
	if t.Kind == KApp && t.Kids[0].Kind == KName && takes != givenTakes { // a set that it is given and receives, where the call names it
		if s := p.Sigs[t.Kids[0].Name]; s != nil && len(t.Kids) == len(s.Params)+1 && s.givenIts(s.Takes) {
			i := slices.IndexFunc(s.Params, func(q SigParam) bool { return q.Name == s.Takes })
			if m, own := p.setSaid(t.Kids[i+1]), p.setSaid(Name(ShowSet(takes))); m != "" && m != own && (own != "" || takes == "") {
				return refuse(t.Kids[0], "%s is given %s, whose messages it takes, and is called in %s, %s (ADR 0272)", ShowName(t.Kids[0].Name), m, ShowName(in), takesSaid(takes))
			}
		}
	}
	if t.Kind == KName {
		switch t.Name {
		case ReceiveName, WatchName:
			if w := map[string]string{ReceiveName: "receive", WatchName: "watch"}[t.Name]; takes == "" {
				return refuse(t, "`%s` in a function whose header does not say what its process takes: write it after the result, `fn %s(…) () receive M` (ADR 0272)", w, ShowName(in))
			}
		}
		if s := p.Sigs[t.Name]; s != nil && s.Takes != "" && s.Takes != takes && takes != givenTakes && !s.givenIts(s.Takes) {
			own := takesSaid(takes)
			return refuse(t, "%s takes messages of %s, and is called in %s, %s: a function's messages are its process's own, so one that takes others is begun as a process, `start(%s(…))` (ADR 0272)",
				ShowName(t.Name), ShowSet(s.Takes), ShowName(in), own, ShowName(t.Name))
		}
		return nil
	}
	if t.Kind == KApp && len(t.Kids) > 0 && t.Kids[0].Kind == KName && t.Kids[0].Name == StartName {
		if len(t.Kids) != 2 {
			return refuse(t.Kids[0], "`start` is given one call, the process to begin, `start(f(x))` (ADR 0273)")
		}
		c := t.Kids[1]
		if c.Kind != KApp || len(c.Kids) == 0 || c.Kids[0].Kind == KName && p.Defs[c.Kids[0].Name] == nil {
			return refuse(t.Kids[0], "`start` is given a call of a definition or of a function, which the new process makes, `start(f(x))`, and %s is none (spec/processes.md §3)", ShowTerm(c))
		}
		if s := p.Sigs[c.Kids[0].Name]; s != nil {
			for _, q := range s.Params {
				what := ""
				if IsBuffer(q.Type) || IsCell(q.Type) {
					what = "a place of the program that starts it"
				}
				if what != "" {
					return refuse(t.Kids[0], "`start(%s(…))`: %s's parameter %s is %s, and a process has nothing of another's but what every process may hold at once: numbers, texts, finished tables and addresses (ADR 0267, 0270)",
						ShowName(c.Kids[0].Name), ShowName(c.Kids[0].Name), ShowName(q.Name), what)
				}
			}
		}
		if s := p.Sigs[c.Kids[0].Name]; c.Kids[0].Kind == KName && (s == nil || s.Result != UnitType || len(s.Results) > 0) {
			return refuse(t.Kids[0], "`start(%s(…))`: a process answers nobody, so what it does is a definition whose result is `()`; what it finds it sends (spec/processes.md §8)", ShowName(c.Kids[0].Name))
		}
		for _, k := range c.Kids[1:] {
			under := takes
			if k.Kind == KFn {
				under = givenTakes
			}
			if err := p.underClause(k, under, in); err != nil {
				return err
			}
		}
		return nil
	}
	for i, k := range t.Kids {
		under := takes
		if h := t.Kids[0]; i > 0 && k.Kind == KFn && t.Kind == KApp && (h.Kind == KFn || h.Kind == KName && p.Defs[h.Name] != nil) {
			under = givenTakes // whichever process calls it: asked at its call (eval/suspend.go, underClause)
		}
		if err := p.underClause(k, under, in); err != nil {
			return err
		}
	}
	return nil
}

// setSaid is the set that a term says outright, one of the language's or a variant, and "" for another: a name may stand for a set, and two names for one.
func (p *Program) setSaid(t *Term) string {
	if t.Kind != KName {
		return ""
	}
	n := strings.TrimPrefix(t.Name, SetMark)
	if p.Sums[n] != nil || n == "Int" || n == "String" || n == "Bool" {
		return n
	}
	return ""
}

func takesSaid(takes string) string {
	if takes == "" {
		return "which takes none"
	}
	return "which takes " + ShowSet(takes)
}

// givenIts is whether a set is one that the definition is given, `fn newest(M, first ∈ M) (M) receive M`: which set it is, each call says, and is asked there (eval's underClause).
func (s *Sig) givenIts(set string) bool {
	return !PlantGivenClauseIsItsName && slices.ContainsFunc(s.Params, func(q SigParam) bool { return q.Name == set })
}

// PlantGivenClauseIsItsName takes the set that a definition is given and receives for one of its name, as before (TestAFunctionReceivesTheSetItIsGiven).
var PlantGivenClauseIsItsName bool

// givenTakes stands for the clause a function given to another, or bound to a name, is called under, which only its calls say.
const givenTakes = "#given"

// AddressIn is Address(m), and AddressOf its set.
func AddressIn(m string) string { return AddressType + "(" + m + ")" }

func AddressOf(ty string) (string, bool) {
	if h, args, ok := Applied(ty); ok && h == AddressType && len(args) == 1 {
		return args[0], true
	}
	return "", false
}

// SetsSuffix ends the name of the generic variant the reader writes for a set whose constructors carry sets of their own (liftPayloads).
const SetsSuffix = "#sets"

// MessagesOf is the set an address names, unfolded: `Peer`, at whose payloads' sets the reader wrote an instance, is that instance.
func (p *Program) MessagesOf(m string) string {
	if s := p.Sums[m+SetsSuffix]; s != nil && len(s.Instance) > 0 {
		return m + SetsSuffix + "(" + strings.Join(s.Instance, ", ") + ")"
	}
	return m
}

// Addressed is Address(m), its set by its name where it has one, so that two addresses of one set are written alike.
func (p *Program) Addressed(m string) string {
	if h, _, ok := Applied(m); ok && strings.HasSuffix(h, SetsSuffix) {
		if n := strings.TrimSuffix(h, SetsSuffix); p.MessagesOf(n) == m {
			m = n
		}
	}
	return AddressIn(m)
}

// PlantClauseUnasked asks nobody what its process takes: a function of one set of messages is called in a process of another (TestWhoTakesMessages).
var PlantClauseUnasked bool
