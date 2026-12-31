package ir

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
)

// A LIBRARY INSTANCE IS A FUNCTION OF THE PROGRAM (ADR 0101, ir.md §2.5).
//
// An instance of K(ℕ*)'s library is a closed λ checked once as a theory
// (ADR 0035). Calling it and β-reducing it into the site are the same
// application, so a use may be `call f ā`: what changes is where its
// arithmetic is decided. The callee is decided once, under its parameters'
// sets, a numeral's table `array int 0 18446744073709551615` (its header is 2m + s,
// digitfacts-2026-11-10), and its result's element range is what its stores
// prove. Ownership across the call is the frame rule: the arguments borrowed,
// the result a birth (W13 checks the callee's side).
//
// An instance depends on the target alone (max_len is its one specialization),
// so its function is built once per target and named for the instance, and a
// program's text holds each it calls: every printer reprints from the text
// (ADR 0038), registering the functions it finds there first.

// mulAddWord is the largest word of a multiply-accumulate on tg (muladd-small): a digit, and at most 2⁶², so the carry it
// passes is a signed word.
func mulAddWord(tg *emit.Target) int64 {
	if bits, err := tg.DigitBits(); err == nil && bits < 63 {
		return 1<<bits - 1
	}
	return 1 << 62
}

// NumeralType is a numeral's table as a program function's parameter and
// result on tg: its digits in [0, B), B = 2^dbits the target's digit (ADR
// 0124), so [0, 2⁶⁴) on x86_64 and [0, 2³²) on i686, inside the signed word.
func NumeralType(tg *emit.Target) string {
	if bits, err := tg.DigitBits(); err == nil && bits < 64 {
		return fmt.Sprintf("array int 0 %d", uint64(1)<<bits-1)
	}
	return "array int 0 18446744073709551615"
}

// digitMax is the largest digit on tg, B − 1.
func digitMax(tg *emit.Target) ep {
	if bits, err := tg.DigitBits(); err == nil && bits < 64 {
		return ei(1<<bits - 1)
	}
	return u64Max
}

// natPrefix names K(ℕ*)'s program functions.
const natPrefix = "nat."

// TokSuffix names an instance's token variant (ADR 0125): `nat.mul-small~tok`.
const TokSuffix = "~tok"

// natCalled are the instances called rather than inlined: those whose result
// is a numeral (or text) and whose code is large. The small ones, `of`, the
// comparisons, `rem-small`, `div-small` and the bound checks, stay inlined: a
// call's result is known only by its declared set, and theirs are bounded
// relationally (a remainder below its divisor, a short quotient's digit below B
// because its partial remainder is below the divisor), which no declared set
// can say. Inlined, the site's facts bound them, as before ADR 0101.
//
// A test may add an instance its contract does not prove (div-small): P4 then
// inlines it (ADR 0102).
var natCalled = map[string]bool{"add": true, "sub": true, "mul": true, "sqr": true, "mul-small": true, "muladd-small": true,
	"div": true, "rem": true, "render": true, "copy": true,
	// ADR 0082's operations (targets/llvm/nat.oro's bits), each a numeral built by
	// loops over its operands, rem's Algorithm D inside bmod
	"band": true, "bor": true, "bxor": true, "bnot": true, "bshl": true, "bshr": true, "bmod": true}

// calleeKey names a program function of one target (registry).
type calleeKey struct {
	fn     string
	narrow bool // PlantNarrowNumeral's contract, cached apart
}

var (
	calleeMu sync.Mutex
)

// AN INSTANCE IS A FUNCTION OF ITS TARGET'S VALUE (ADR 0101; natmemo-2026-11-28).
// K(ℕ*)'s instance fn on target T, with the planted faults π on, is
// f(T|dom(T₀), fn, π): its term is the library's (targets/llvm/nat.oro, in the binary),
// and what it reads of the target is what the target held when loaded
// (emit.LoadedDigest). callees is the registry of one load (registry.go); every compile loads its target afresh, so in a process compiling
// many programs (a test) the same instance was built once per program: 299
// builds of 39 instances in the compiler step, 1,943 s, windows' render 32 of
// them at 40 s each. natInstances is keyed by the value, and a hit is a deep copy
// registered on the new load. It is used only once the process has loaded twice
// (a gen compiles one program and would only pay the digest).
type instanceKey struct {
	digest, fn, plants string
}

type instanceMemo struct {
	f   *Func // a pristine copy, never registered
	err error
}

var natInstances = map[instanceKey]instanceMemo{}

// PlantInstanceKeyNoPlants keys the memo on the target and the name alone: an
// instance built with no fault planted then answers a compile under one
// (TestAnInstanceIsAFunctionOfItsTargetsValue).
var PlantInstanceKeyNoPlants bool

// instanceMemoKey is the memo's key for fn on tg, and false where no memo is kept.
func instanceMemoKey(tg *emit.Target, fn string) (instanceKey, bool) {
	if emit.Loads() < 2 {
		return instanceKey{}, false
	}
	d := tg.LoadedDigest()
	if d == "" {
		return instanceKey{}, false // a target not sealed at a load, built by hand
	}
	k := instanceKey{digest: d, fn: fn, plants: core.ActivePlants()}
	if PlantInstanceKeyNoPlants {
		k.plants = ""
	}
	return k, true
}

// natCallee is K(ℕ*)'s instance fn as a program function on tg, built and
// registered once: its name, or an error the instance's own.
func natCallee(tg *emit.Target, fn string) (string, error) {
	name := natPrefix + fn
	k := calleeKey{fn, PlantNarrowNumeral}
	reg := regOf(tg)
	calleeMu.Lock()
	defer calleeMu.Unlock()
	if _, ok := reg.callees[k]; ok {
		return name, nil
	}
	if err := reg.calleeEr[k]; err != nil {
		return "", err
	}
	ik, memo := instanceMemoKey(tg, fn)
	if m, ok := natInstances[ik]; memo && ok {
		if m.err != nil {
			reg.calleeEr[k] = m.err
			return "", m.err
		}
		f := m.f.Clone()
		reg.callees[k] = f
		registerProgramFunc(tg, f)
		return name, nil
	}
	t0 := time.Now()
	// STORED ONCE A MACHINE (instcache.go): read where a compile before this one built it, else built and stored
	ck, stored := instanceCacheKey(tg, "nat", fn, "", "")
	f, _, err := cachedBuild(ck, stored, nil, func(*depRec) (*Func, *Legality, error) {
		f, err := buildNatCallee(tg, fn, name)
		return f, nil, err
	})
	if memo {
		if err != nil {
			natInstances[ik] = instanceMemo{err: err}
		} else {
			natInstances[ik] = instanceMemo{f: f.Clone()}
		}
	}
	// ORO_NAT_LOG appends each instance built, its target and milliseconds, to a
	// file: how the instances' cost in the check was measured (natmemo-2026-11-28)
	if lp := os.Getenv("ORO_NAT_LOG"); lp != "" {
		if lf, e := os.OpenFile(lp, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); e == nil {
			fmt.Fprintf(lf, "%s %s %d\n", tg.Name, fn, time.Since(t0).Milliseconds())
			lf.Close()
		}
	}
	if err != nil {
		reg.calleeEr[k] = err
		return "", err
	}
	reg.callees[k] = f
	registerProgramFunc(tg, f)
	return name, nil
}

// natStage is an instance staged, its claims proven and its operations decided under its parameters' sets.
type natStage struct {
	f   *Func
	sig core.Sig
	leg Legality
}

// PlantTwinProvenAgain stages, proves and decides a token variant apart from its instance, as before (TestATwinIsProvenOnce).
var PlantTwinProvenAgain bool

// NatStagings counts the instances of K(ℕ*) staged and proven.
var NatStagings atomic.Int64

// natDecided is K(ℕ*)'s fn decided. AN INSTANCE AND ITS TOKEN VARIANT ARE ONE BODY, the variant with two parameters that body does not read (ADR 0125), so what is
// proven of the one is proven of the other, and the second of the two takes the first's: render's two were 12 of the 33 s of a cold compile (heads-2026-12-20).
func natDecided(tg *emit.Target, fn, of, name string) (*Func, core.Sig, *Legality, error) {
	var none core.Sig
	reg, key := regOf(tg), [2]string{fn, core.ActivePlants()}
	if s, ok := reg.natStages[key]; ok && !PlantTwinProvenAgain {
		delete(reg.natStages, key) // there is one other
		f, leg := s.f, s.leg
		f.Name = name
		return f, s.sig, &leg, nil
	}
	if StageEntry == nil {
		return nil, none, nil, fmt.Errorf("the built-in K(ℕ*)'s %s is staged by the evaluator, and none is linked (ir.StageEntry)", fn)
	}
	NatStagings.Add(1)
	// AN INSTANCE IS ITS THEORY MODULE'S ENTRY POINT (step 5(e2), as the double word's): λx̄. fn max_len x̄ under the numeral's
	// sets, staged by the evaluator
	r, t, s, err := emit.NatEntry(tg, of)
	if err != nil {
		return nil, none, nil, err
	}
	sig := numeralSets(tg, fn, s)
	r.Defs[theoryEntry], r.Sigs[theoryEntry] = t, &sig
	f, err := StageEntry(tg, r, theoryEntry, name)
	if err != nil {
		return nil, none, nil, fmt.Errorf("the built-in K(ℕ*)'s %s as a function: %v", fn, err)
	}
	f.remember()
	if err := decideClaims(tg, f, false); err != nil {
		return nil, none, nil, fmt.Errorf("the built-in K(ℕ*)'s %s does not check: %v", fn, err)
	}
	leg := decideFits(tg, f, nil, nil, false)
	if !PlantTwinProvenAgain {
		if reg.natStages == nil {
			reg.natStages = map[[2]string]natStage{}
		}
		reg.natStages[key] = natStage{f.Copy(), sig, *leg}
	}
	return f, sig, leg, nil
}

// buildNatCallee lowers the instance with a numeral's set on each table
// parameter and result, decides it under them, and takes it through the
// stages an entry takes after its rung. Every operation must be proven: a
// callee has no site whose facts could prove more.
func buildNatCallee(tg *emit.Target, fn, name string) (*Func, error) {
	// A TOKEN VARIANT, f~tok (ADR 0125): f's parameters, then a dead region and
	// its element count, which f's result's storage takes by fit
	fn, variant := strings.CutSuffix(fn, TokSuffix)
	of := fn
	if PlantNatFault && fn == "sub" {
		of = "add" // the planted fault, where the difference is now built
	}
	f, sig, leg, err := natDecided(tg, fn, of, name)
	if err != nil {
		return nil, err
	}
	defer f.forget()
	if variant {
		tok := []core.SigParam{{Name: "#tok", Type: "ptr"}, {Name: "#ktok", Type: fmt.Sprintf("int 0 %d", tg.MaxLenOf())}}
		sig.Params = append(append([]core.SigParam(nil), sig.Params...), tok...)
		for _, p := range tok {
			f.Params = append(f.Params, V(len(f.Types)))
			f.Types = append(f.Types, p.Type)
		}
		f.ResultTok = append([]V(nil), f.Params[len(f.Params)-2:]...)
		if f.facts != nil { // of two values more, each its set's
			f.facts = append(f.facts, topFact, fact{v: iv{hi: ei(tg.MaxLenOf())}.norm()})
		}
	}
	f.carries = true
	// ITS RESULT IS A NUMERAL'S TABLE BEFORE ITS STORAGE IS ASKED FOR, or it is asked at a word a digit and given back at a digit's bytes, which on i686 are half (PlantNumeralClaimedLate). The claim is asked of
	// the body below, where it is done.
	numeral := len(f.Results) == 1 && f.Results[0] == "array int"
	if numeral && !PlantNumeralClaimedLate {
		f.Results[0] = NumeralType(tg)
	}
	if leg, err = afterRung(tg, f, name, &sig, false, leg, func(Note) {}); err != nil {
		return nil, err
	}
	if err := leg.Refusal(name, tg); err != nil {
		return nil, fmt.Errorf("the built-in K(ℕ*)'s %s is not decided under its parameters' sets: %v", fn, err)
	}
	if err := leg.SizeRefusal(name, tg); err != nil {
		return nil, err
	}
	if err := CheckBornIn(tg, f); err != nil {
		return nil, fmt.Errorf("the built-in K(ℕ*)'s %s: %v", fn, err)
	}
	// THE RESULT'S SET IS A CLAIM ITS BODY PROVES (ADR 0072, on a table): every
	// returned table's elements in [0, B), by its stores, before the callers
	// may read it as a numeral's
	if numeral {
		if err := proveResultElems(tg, f, ei(0), u64Max); err != nil {
			return nil, fmt.Errorf("the built-in K(ℕ*)'s %s: %v", fn, err)
		}
		f.Results[0] = NumeralType(tg)
	}
	SelectShifts(tg, f)
	return f, nil
}

// numeralSets is a header's sets as the plan reads them: a numeral's table its digits', a word operand the one-pass form's
func numeralSets(tg *emit.Target, fn string, in *core.Sig) core.Sig {
	sig := *in
	sig.Params = append([]core.SigParam(nil), in.Params...)
	for i := range sig.Params {
		switch {
		case sig.Params[i].Type == "array int" && PlantNarrowNumeral:
			sig.Params[i].Type = "array int 0 1"
		case sig.Params[i].Type == "array int":
			sig.Params[i].Type = NumeralType(tg)
		case sig.Params[i].Type == "int" && fn == "of": // what is widened is a word
			sig.Params[i].Type = fmt.Sprintf("int %d %d", tg.Word.Lo, tg.Word.Hi)
		// THE WORD OPERAND'S SET is the one the plan chose the one-pass form for
		// (limbs.go): a product's any digit, below B, a divisor's [1, 2²⁸)
		// a multiply-accumulate's word below 2⁶², so its carry, at most k, is a signed word as it passes between its loops
		case sig.Params[i].Type == "int" && fn == "muladd-small":
			sig.Params[i].Type = fmt.Sprintf("int 0 %d", mulAddWord(tg))
		case sig.Params[i].Type == "int" && fn == "mul-small":
			sig.Params[i].Type = strings.Replace(NumeralType(tg), "array int", "int", 1)
		case sig.Params[i].Type == "int" && (fn == "div-small" || fn == "rem-small"):
			sig.Params[i].Type = fmt.Sprintf("int 1 %d", 1<<28-1)
		}
	}
	return sig
}

// PlantNumeralClaimedLate types a numeral function's result after its storage is asked for, as before (TestAMessageHoldsATableOfNumbersPastTheWord).
var PlantNumeralClaimedLate bool

// PlantResultUnproven declares a program function's result a numeral's
// without asking its body.
var PlantResultUnproven bool

// proveResultElems requires every table f returns to have its elements in
// [lo, hi] by f's own facts.
func proveResultElems(tg *emit.Target, f *Func, lo, hi ep) error {
	if PlantResultUnproven {
		return nil
	}
	fs := analyse(tg, f)
	var err error
	f.Walk(func(r *Region) {
		if err != nil || r.T != TYield || !returns(f, r) {
			return
		}
		for _, a := range r.Args {
			if x := fs[a]; !x.hasEl || !x.el.within(lo, hi) {
				err = fmt.Errorf("its result's elements are %s, not inside %v..%v, which its callers would read", termShow(x.el), lo, hi)
				return
			}
		}
	})
	return err
}

// PlantMakerCalledAsLLVMs gives a call of a text's function LLVM's spelling on every target (TestAMakersTextIsPrintedAgain).
var PlantMakerCalledAsLLVMs bool

// registerProgramFunc names f among the target's primitives: its signature
// its own, pure, and a call's spelling on LLVM.
func registerProgramFunc(tg *emit.Target, f *Func) {
	// K(ℕ*)'s instances are the target's, one per name; a kept definition's
	// name is its program's, so a registration replaces another program's
	// (cmd/check reprints every program's text on one target)
	if q, ok := tg.Prims.Get(f.Name); ok && q.Program && strings.HasPrefix(f.Name, natPrefix) {
		return
	}
	var args, holes []string
	for i, p := range f.Params {
		args = append(args, f.Types[p])
		if i < 9 {
			holes = append(holes, fmt.Sprintf("%%%d", i+1))
		} else { // a template's bare hole is one digit (llvm's fill): %10 would be %1 and a 0
			holes = append(holes, fmt.Sprintf("%%{%d}", i+1))
		}
	}
	res := ""
	var results []string
	ret := "void"
	switch len(f.Results) {
	case 0:
	case 1:
		res = f.Results[0]
		ret = llvmTypeOn(tg, res)
	default:
		// SEVERAL RESULTS are the product's factors (ADR 0113, Proposition C): an
		// aggregate the call's projections take apart (ir/llvm's call)
		results = append(results, f.Results...)
		var ts []string
		for _, r := range f.Results {
			ts = append(ts, llvmTypeOn(tg, r))
		}
		ret = "{ " + strings.Join(ts, ", ") + " }"
	}
	// A TOKEN VARIANT RELEASES OR REUSES MEMORY (ADR 0125 item 5), so its call
	// keeps its place among its caller's effects
	form := fmt.Sprintf("call %s %s(%s)", ret, llvmName(f.Name), strings.Join(holes, ", "))
	// A FUNCTION THAT MAKES AN OBJECT while the program runs (ADR 0289) is the one a printer of a host's language calls, and may call itself later, from what the host keeps
	b, _ := tg.ResolveBackend()
	if b != "llvm" && !PlantMakerCalledAsLLVMs {
		form = tg.CallOf(f.Name, len(f.Params))
	}
	pure := (f.pure || b == "llvm" && (strings.HasPrefix(f.Name, natPrefix) || funcPure(tg, f))) && len(f.ResultTok) == 0
	made, words := f.made, f.words
	if len(made) != len(f.Results) {
		made, words = answersMade(tg, f), answersWords(tg, f)
	}
	holds := f.holds
	switch {
	case len(holds) != len(f.Params):
		holds = holdsOf(tg, f)
	case !slices.Contains(holds, true):
		holds = nil // it keeps none (Prim.Holds)
	}
	q := emit.Prim{Name: f.Name, Args: args, Result: res, Results: results, Kind: "expr",
		Pure: pure, Program: true, Made: made, Words: words, Holds: holds, WritesHeld: writesHeld(tg, f), Endless: endlessAt(tg, f) != "", Sends: func() bool { n, _ := sendsIn(tg, f.Body); return n != "" }(),
		Form: form}
	if was := tg.Prims.At(f.Name); was.Body { // that it is a body, and what it gives its caller and takes, which no text of it says (eval/bodies.go)
		q.Body, q.New, q.Takes, q.TakesUnder, q.Holding, q.NewUnder = true, was.New, was.Takes, was.TakesUnder, was.Holding, newUnder(f, was.New)
	}
	tg.SetPrim(f.Name, q)
}

// funcPure says a call of f does nothing but give its results: it may then go where they are read, or nowhere. Otherwise it keeps its place among its caller's
// effects (ADR 0010, 0113). A cell or a table f makes is its own, and what it writes of one it is lent is the next version of it, a result.
func funcPure(tg *emit.Target, f *Func) bool {
	e := EffectsOf(tg, f.Body).Region(f.Body)
	return e.Calls == "" && e.Out == 0
}

// llvmType is an IR type's LLVM type, as ir/llvm spells it for a program
// function's signature: a table, a string and a pointer are `ptr`.
func llvmType(t string) string {
	switch {
	case t == "bool":
		return "i1"
	case t == "int" || strings.HasPrefix(t, "int "):
		return "i64"
	}
	return "ptr"
}

// LLVMType is the LLVM type of a value of type t (llvm.md §3), "" where it has none: one answer for the printer, which defines a function and calls it, and for the declaration a call of it is
// written from. Two gave a struct's number that names a thing as `ptr` in the call and `i32` in what read it (raylib's wall 20).
func LLVMType(tg *emit.Target, t string) string {
	switch {
	case core.IsCell(t): // its slot's address (ADR 0048, 0112)
		return "ptr"
	case t == "bool":
		return "i1"
	case t == "string", ElemOf(tg, t) != "", strings.HasPrefix(t, "map "): // a map is the table of its cells (ADR 0120)
		return "ptr"
	}
	if _, _, ok := core.IntRangeBig(t); ok || core.UnboundedRange(t) { // held in the word, its range a fact
		return "i64"
	}
	switch tg.ValueType(t) {
	case "int":
		return "i64"
	case "bool":
		return "i1"
	case "f64":
		return "double"
	case "string":
		return "ptr"
	}
	if ll := tg.KindRep(t); ll != "" && !PlantKindAnswersPointer { // `ptr` for `HWND__*`, and a number of C's that names a thing at its own width (ADR 0146 item 3, 0305)
		return ll
	}
	switch h := tg.HostType(t); h {
	case "i64", "i1", "double", "ptr":
		return h
	}
	return ""
}

// PlantKindAnswersPointer has a value of a kind a pointer whatever its declaration says (TestAFunctionAnswersANumberThatNamesAThing).
var PlantKindAnswersPointer bool

// llvmTypeOn is a result's LLVM type: a value with none of its own is a pointer.
func llvmTypeOn(tg *emit.Target, t string) string {
	if ll := LLVMType(tg, t); ll != "" {
		return ll
	}
	return llvmType(t)
}

func llvmName(n string) string { return LLVMName(n) }

// LLVMName is a program name's LLVM symbol, the one map ir/llvm's Name and a
// program function's call template both read: two copies of it had drifted,
// and a definition's `define` and its calls named two symbols. It is quoted
// where the name holds anything an LLVM identifier does not (a qualified
// definition's `os/host.ReadFile`, ADR 0113).
//
// THE SYMBOL IS INJECTIVE ON THE PROGRAM'S NAMES: a qualified name is its
// module's path, kept as written, and a member spelled as J spells it, σ_J's
// `-` → `_`. σ_J is a bijection on J's identifiers, so a member, or a main
// module's name (a C export's, book §19.10), is its J spelling; a path is a
// file's name, outside J's identifiers, where `mod-1` and `mod_1` are two
// modules, and spelled by σ_J both were `mod_1`: clang refused the second
// `define` as a redefinition, and a call template's copy sent both modules'
// calls to one of them.
func LLVMName(n string) string {
	if i := strings.LastIndex(n, "."); i >= 0 && !PlantPathSpelled {
		n = n[:i+1] + strings.ReplaceAll(n[i+1:], "-", "_")
	} else {
		n = strings.ReplaceAll(n, "-", "_")
	}
	for _, c := range n {
		if !(c == '_' || c == '.' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return "@" + quote(n)
		}
	}
	return "@" + n
}

// PlantPathSpelled spells a qualified name's path by σ_J too, as first built:
// two modules whose paths differ by `-` and `_` then print one symbol
// (TestTwoPathsAreTwoSymbols).
var PlantPathSpelled bool

// IsProgramFunc says name is a program function's: K(ℕ*)'s, or a kept
// definition's (ADR 0113), registered on tg. A name one program kept was any later program's in the process (sideby-2026-12-23).
func IsProgramFunc(tg *emit.Target, name string) bool {
	if strings.HasPrefix(name, natPrefix) {
		return true
	}
	p, ok := tg.Prims.Get(name)
	return ok && p.Program
}

// Callees are the program functions f calls, built for tg, in name order.
func Callees(tg *emit.Target, f *Func) []*Func {
	// TRANSITIVELY: a kept definition may call another (ADR 0113), each defined
	// once in the module
	calleeMu.Lock()
	defer calleeMu.Unlock()
	byName := map[string]*Func{}
	for _, c := range regOf(tg).callees {
		byName[c.Name] = c
	}
	seen := map[string]bool{}
	var out []*Func
	var visit func(g *Func)
	visit = func(g *Func) {
		g.Walk(func(r *Region) {
			for _, s := range r.Stmts {
				if s.Op == OCall && !seen[s.Name] {
					if c, ok := byName[s.Name]; ok {
						seen[s.Name] = true
						out = append(out, c)
						visit(c)
					}
				}
				// A CALLBACK'S ADDRESS defines the function (ADR 0133): the
				// host calls it, so no call of ours names it
				if t, ok := strings.CutSuffix(s.Name, core.AddrSuffix); s.Op == OCall && ok && !seen[t] {
					if c, ok := byName[t]; ok {
						seen[t] = true
						out = append(out, c)
						visit(c)
					}
				}
			}
		})
	}
	visit(f)
	sortFuncs(out)
	return out
}

func sortFuncs(fs []*Func) {
	for i := 1; i < len(fs); i++ {
		for j := i; j > 0 && fs[j].Name < fs[j-1].Name; j-- {
			fs[j], fs[j-1] = fs[j-1], fs[j]
		}
	}
}

// PlantRegisteredAsWritten registers a text's functions in its order: one that calls a later one is taken to have an effect, and is printed where the compiler left it out (TestATextsFunctionsAreWhatTheyCall).
var PlantRegisteredAsWritten bool

// RegisterProgram registers every program function a program's text holds,
// so a printer reprints a call from the text alone (ADR 0038).
func RegisterProgram(tg *emit.Target, p *Program) {
	slots := map[slotLeaf]string{}
	var order []slotLeaf
	// A FUNCTION ANOTHER FUNCTION OF THE TEXT CALLS is a program function: K(ℕ*)'s
	// instances by their prefix, a kept definition by being called (ADR 0113).
	called, byName, calls := map[string]bool{}, map[string]*Func{}, map[string][]string{}
	for _, f := range p.Funcs {
		byName[f.Name] = f
	}
	for _, f := range p.Funcs {
		f.Walk(func(r *Region) {
			for _, s := range r.Stmts {
				if s.Op == OCall {
					called[s.Name] = true
					if byName[s.Name] != nil {
						calls[f.Name] = append(calls[f.Name], s.Name)
					}
				}
			}
		})
	}
	calleeMu.Lock()
	regOf(tg).text = byName
	calleeMu.Unlock()
	// WHAT IT CALLS FIRST: what a function does is what its calls do (funcPure), and one not registered yet is taken to do anything. None does by any way round (ADR 0014) but one that makes an object, whose call is the host's, later (ADR 0289)
	done := map[string]bool{}
	var register func(f *Func)
	register = func(f *Func) {
		if done[f.Name] {
			return
		}
		done[f.Name] = true
		if !PlantRegisteredAsWritten {
			for _, c := range calls[f.Name] {
				register(byName[c])
			}
		}
		if IsProgramFunc(tg, f.Name) || called[f.Name] || f.Callback != "" {
			registerProgramFunc(tg, f)
		}
		if f.Callback != "" {
			registerCallbackAddr(tg, f)
		}
	}
	for _, f := range p.Funcs {
		register(f)
	}
	// A CALLBACK'S STATE, ITS SLOT'S LEAVES (ADR 0133): each load and store the
	// text calls, its set the call's own type
	for _, f := range p.Funcs {
		f.Walk(func(r *Region) {
			for _, s := range r.Stmts {
				if s.Op != OCall {
					continue
				}
				if _, ok := tg.Prims.Get(s.Name); ok {
					continue
				}
				// A HOST SLOT'S PRIMITIVES ARE ITS NAME'S (core/keptstruct.go)
				if i := strings.LastIndex(s.Name, "~"); i > 0 && core.IsHostSlot(s.Name) {
					if j := strings.LastIndex(s.Name[:i], "~"); j > 0 {
						_, _ = tg.RegisterHostSlot(s.Name[:j])
						continue
					}
				}
				n, k, op, ok := slotLeafOf(s.Name)
				if !ok {
					continue
				}
				if op == "lock" || op == "unlock" {
					_ = tg.RegisterSlotLock(n)
					continue
				}
				ty := ""
				switch {
				case op == "get" && len(s.Res) == 1:
					ty = f.Types[s.Res[0]]
				case op == "set" && len(s.Args) == 1:
					ty = f.Types[s.Args[0]]
				}
				if ty == "u64" {
					ty = "int 0 18446744073709551615"
				}
				at := slotLeaf{n, k}
				if was, ok := slots[at]; ok {
					ty = hullText(was, ty)
				} else {
					order = append(order, at)
				}
				slots[at] = ty
			}
		})
	}
	for _, at := range order {
		_ = tg.RegisterSlotLeaf(at.n, at.k, slots[at])
	}
}

// slotLeaf is a leaf of a slot, which the text names and says no set of: it holds what each of its uses gives it or takes from it. Read off its first use alone, one that begins at 0 and counts to 1000 held 0..0 (found by ir/judge, evidence-2026-12-14).
type slotLeaf struct {
	n string
	k int
}

// hullText is the least range over two, each a type as the text says it; the first where either is no range.
func hullText(a, b string) string {
	lo, hi, ok := core.IntRangeBig(a)
	l, h, ok2 := core.IntRangeBig(b)
	if !ok || !ok2 || PlantSlotIsItsFirstUse {
		if a == "int" || b == "int" && ok && !PlantSlotIsItsFirstUse {
			return "int"
		}
		return a
	}
	if l.Cmp(lo) < 0 {
		lo = l
	}
	if h.Cmp(hi) > 0 {
		hi = h
	}
	return "int " + lo.String() + " " + hi.String()
}

// PlantSlotIsItsFirstUse has a slot read back hold what its first use does (TestASlotReadBackHoldsAllItsUses).
var PlantSlotIsItsFirstUse bool

// slotLeafOf reads a slot leaf's primitive name, `n~k~get` or `n~k~set`.
func slotLeafOf(name string) (string, int, string, bool) {
	parts := strings.Split(name, "~")
	if len(parts) < 3 || !strings.HasPrefix(parts[len(parts)-3], "slot") {
		return "", 0, "", false
	}
	op := parts[len(parts)-1]
	k, err := strconv.Atoi(parts[len(parts)-2])
	if err != nil || op != "get" && op != "set" && op != "lock" && op != "unlock" {
		return "", 0, "", false
	}
	return strings.Join(parts[:len(parts)-2], "~"), k, op, true
}

// CheckBornIn is W13, a program function's side of the frame rule: every
// table it returns is born in it, never one of its parameters, so the caller
// may own the result while its arguments stay its own.
func CheckBornIn(tg *emit.Target, f *Func) error {
	c := newRelCtx(tg, f)
	params := map[V]bool{}
	for _, p := range f.Params {
		params[p] = true
	}
	var err error
	f.Walk(func(r *Region) {
		if err != nil || r.T != TYield || r != f.Body && !returns(f, r) {
			return
		}
		for _, a := range r.Args {
			if !c.table(a) {
				continue
			}
			if params[c.rootOf(a)] {
				err = fmt.Errorf("W13: a program function returns its parameter %%%d, which its caller still owns", c.rootOf(a))
				return
			}
		}
	})
	return err
}

// returns says region r's yield is f's result: a terminator tree's leaf of
// f's body, not an inner region's.
func returns(f *Func, r *Region) bool {
	var found bool
	var walk func(x *Region)
	walk = func(x *Region) {
		if x == r {
			found = true
			return
		}
		if x.T == TBranch {
			walk(x.Then)
			walk(x.Else)
		}
	}
	walk(f.Body)
	return found
}

// setEndsExact is a set's ends as the decision's, exact past int64: a range of
// any size, or the unsigned word, [0, 2⁶⁴) (a base-2⁶⁴ digit's set, ADR 0105).
func setEndsExact(tg *emit.Target, ty string) (ep, ep, bool) {
	if ty == "u64" || tg.ValueType(ty) == core.U64Type {
		return ei(0), u64Max, true
	}
	l, h, ok := core.IntRangeBig(ty)
	if !ok || l == nil || h == nil {
		return ep{}, ep{}, false
	}
	lo, ok1 := fromBig(l)
	hi, ok2 := fromBig(h)
	return lo, hi, ok1 && ok2
}

// PlantNoCallSets admits every argument to a program function, its set unasked.
var PlantNoCallSets bool

// PlantNarrowNumeral declares a numeral parameter's elements 0..1, a contract
// stronger than the sites': every call's obligation then fails, which P4 must
// answer by inlining (ADR 0102).
var PlantNarrowNumeral bool

// CallSetError is a call whose argument is not in its parameter's set; Entry
// inlines that instance instead (ADR 0102, P4).
type CallSetError struct {
	Callee string // the program function's name, nat.f
	Msg    string
	Arg    int    // which argument
	Set    string // the least set it is in, where that is an interval of the word
}

func (e *CallSetError) Error() string { return e.Msg }

// wordSet is the set of what lies in v, a table's elements after `array `, and "" of what is not known to be of the word.
func wordSet(tg *emit.Target, v iv, of string) string {
	if v.bot || !v.within(ei(tg.Word.Lo), ei(tg.Word.Hi)) {
		return ""
	}
	return of + setOfFact(tg, "int", fact{v: v})
}

// instance is the K(ℕ*) instance a program function realizes.
// instance is the instance a failing call names, a token variant's being its
// base's (ADR 0125): P4 inlines the base, and the variant goes with it
func (e *CallSetError) instance() string {
	return strings.TrimSuffix(strings.TrimPrefix(e.Callee, natPrefix), TokSuffix)
}

// CheckCallSets is the obligation at each call of a program function: every
// table argument's element fact lies in its parameter's declared element set,
// which the callee was decided under (ir.md §2.5). A fact outside it is a
// refusal, never an assumption.
func CheckCallSets(tg *emit.Target, f *Func) error {
	if PlantNoCallSets {
		return nil
	}
	fs := analyse(tg, f)
	var err error
	f.Walk(func(r *Region) {
		for _, s := range r.Stmts {
			if err != nil || s.Op != OCall || !tg.Prims.At(s.Name).Program {
				continue
			}
			p := tg.Prims.At(s.Name)
			for j, a := range s.Args {
				if j >= len(p.Args) {
					continue
				}
				x := fs[a]
				// A SCALAR's fact in its parameter's range
				if lo, hi, ok := setEndsExact(tg, p.Args[j]); ok {
					if !x.v.within(lo, hi) {
						err = &CallSetError{Callee: s.Name, Arg: j, Set: wordSet(tg, x.v, ""), Msg: fmt.Sprintf("argument %d of %s is %s, not inside its parameter's %v..%v "+
							"(ADR 0101: a program function is decided under its parameters' sets)", j+1, s.Name, termShow(x.v), lo, hi)}
						return
					}
					continue
				}
				// A TABLE's representation is its parameter's: a kept function reads
				// its table at the parameter's element width, so an argument the
				// program holds at another (a string's bytes, Array(0..255), at an
				// Array(Int)) is no call the function can take, and P4 inlines it
				// (ADR 0102, 0187)
				// Only that direction is the call's: a table typed the word before
				// Theorem D′ (a buffer lent to os/host's readinto) is settled by the
				// parameter that fixes its class, and a true conflict there is the
				// class's to refuse (final.go's fix)
				if at := unbuffer(f.Types[a]); ElemOf(tg, at) != "" && ElemOf(tg, unbuffer(p.Args[j])) != "" &&
					ElemBytes(tg, at) < ElemBytes(tg, unbuffer(p.Args[j])) && !PlantWidthAtKeptCall {
					err = &CallSetError{Callee: s.Name, Arg: j, Msg: fmt.Sprintf("argument %d of %s is held %d bytes an element and its parameter %d "+
						"(ADR 0187: a program function reads its tables at its parameters' widths)", j+1, s.Name,
						ElemBytes(tg, at), ElemBytes(tg, unbuffer(p.Args[j])))}
					return
				}
				// A TABLE's elements in its parameter's element range
				lo, hi, ok := setEndsExact(tg, ElemOf(tg, unbuffer(p.Args[j])))
				if !ok {
					continue
				}
				if !x.hasEl || !x.el.within(lo, hi) {
					// no fact is no interval: [0, 0] was the unset fact printed as one
					els := "are " + termShow(x.el)
					if !x.hasEl {
						els = "have no fact"
					}
					err = &CallSetError{Callee: s.Name, Arg: j, Set: wordSet(tg, x.el, "array "), Msg: fmt.Sprintf("argument %d of %s is a table whose elements %s, not inside its parameter's %v..%v "+
						"(ADR 0101: a program function is decided under its parameters' sets)", j+1, s.Name, els, lo, hi)}
					return
				}
			}
		}
	})
	return err
}

// PlantNumeralResultInt declares a K(ℕ*) result held exactly `array int`, as
// before gauntlet-2026-11-16's harness: a second fixed representation in its
// class, so W5 refuses examples/big's fib on windows again.
var PlantNumeralResultInt bool

// PlantWidthAtKeptCall lets a table held at one width reach a kept function's
// parameter of another, and the function reads it at its own.
var PlantWidthAtKeptCall bool

// PlantWidthConflictUnseen compares a class's fixed representations by host type
// alone, which on LLVM is `ptr` for every table.
var PlantWidthConflictUnseen bool

// isNatCalled says K(ℕ*)'s instance fn is called rather than inlined: natCalled's, and those a test makes so.
func isNatCalled(fn string) bool {
	if natCalled[fn] {
		return true
	}
	for _, n := range strings.Split(PlantNatCalled, ";") {
		if n == fn {
			return true
		}
	}
	return false
}

// PlantNatCalled makes the K(ℕ*) instances it names, `;`-separated, called rather than inlined: a test's own setting, which
// crosses to a compiler the test runs as the faults do (TestAnInstanceItsContractDoesNotProveIsInlined).
var PlantNatCalled string

// NatCallee is K(ℕ*)'s fn as a program function on tg, built: for the evaluator's test that its staging builds every instance.
func NatCallee(tg *emit.Target, fn string) (string, error) { return natCallee(tg, fn) }
