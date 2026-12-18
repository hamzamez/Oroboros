# Flexibility, moved to the static level: lessons from *Software Design for Flexibility*

2026-12-18, for hamza, who asked for the book's lessons "not just for this, but for the language as a whole, for the compiler as an
implementation, for the standard library to come", and then that they be written down as a primary document for guidance.

The book is Chris Hanson and Gerald Jay Sussman, *Software Design for Flexibility: How to Avoid Programming Yourself into a Corner*,
MIT Press, 2021. What follows is read from memory of it and of the work it rests on (Radul and Sussman, "The art of the propagator",
MIT CSAIL TR 2009-002; Radul's thesis, *Propagation Networks*, MIT 2009). A specific claim about the book's text is to be checked
against the book before an ADR cites it.

## 0. The one sentence

The book makes programs flexible **at run time**: generic procedures dispatched on predicates, data that carries layers, cells that
merge partial information, combinators instead of fixed syntax. Oroboros has a static level that is unrestricted and erased by
staging (closures-direction), and its standard is a good programmer's speed and no hidden allocation. So the question for each of the
book's ideas is the same: **does it survive being moved to the static level?** Where it does, it costs nothing at run time and its
decisions become proofs; where it does not (search, continuations, dispatch on what is known only at run time), the language
declines it, and says why (§8).

## 1. Means of combination and abstraction: the test of every language and library

**The book** (chapter 2, after SICP): a language is its primitives, its means of combination and its means of abstraction, and its
values are **closed** under combination. Its example is POSIX regular expressions (§2.2): primitives, but weak combination (two
patterns joined as strings break on precedence and escaping) and no abstraction (no name for a sub-pattern); the book's answer is a
combinator language whose values combine by construction and which *compiles to* the POSIX string as a target, never the interface.

**For us.**
- Every library states its algebra: its sorts, its operations, the laws, and **what it is closed under**. "A host package is an
  algebra before it is a list of functions" (CLAUDE.md) gets its test: name the closure. Grammars combine to grammars; ranges,
  formats and codecs must say the same of themselves.
- **A notation's value is a value of the combinators' algebra**, never text. `peg { … }` gives what `grammar.seq` and
  `grammar.alt` give; two grammars combine in the algebra, never by joining their texts. The combinators are the semantics and the
  notation is one way to write their values, as `array { 1, 2, 3 }` writes a table.
- **Abstraction must cross a block's edge**: a notation's arguments are the values its block may name (`peg(digits) { … }`), so
  reuse is by name, between blocks, through the algebra. A block that can name nothing outside itself is the island the book
  criticizes.
- **No POSIX regular expressions**: a PEG `token` writes a regular language with names and the same combinators underneath.

## 2. Wrappers: a codec is a pair with a law

**The book** (§2.3): a general procedure is specialized by wrappers that convert its inputs and outputs (its example is units).

**For us.** Every encoding is a **pair** `(encode, decode)` with its law, `decode(encode(x)) == x`, proven, and pairs compose into
pairs: hex, base64, UTF-8, a binary layout, a host's representation of a value (ρ's conversions are such wrappers already). This is
what pointers-research leaves as "layouts as codecs" and what the plan's base64 program states for one codec; the library rule is
to state it for every one.

## 3. The domain model apart from its rules

**The book** (§2.4, the checkers example): the board and pieces are one model, the rules of the game data over it, run by one
interpreter, so the game can change without touching the model.

**For us.**
- **Done for targets**: a target file is data, the static level run as phase 0 (ADR 0220), and a primitive is declared in
  `targets/*.oro`, not in Go.
- **Not done for the compiler's own knowledge**: carried-research found one question answered in several places, each by its own
  list of cases. The book's lesson is the one that research reached: one model of what is known of a value, and the rules that
  derive facts written once, as data, read by one engine (§5).

## 4. Generic procedures: one meaning, many implementations, chosen by proof

**The book** (chapter 3): an operation's handlers are chosen by predicates on its arguments, so arithmetic extends *additively*
(numbers, symbols, functions, vectors; dual numbers give automatic differentiation for nothing), and §3.5 makes types predicates.

**For us.**
- Overloading, two meanings for one name, is refused (ADR 0235). Predicate dispatch is **one meaning with several
  implementations**, and the language has it at the bottom: `realize OP = A, B checked C` chooses a host operation where the facts
  *prove* its domain (ADR 0225), and ADR 0249 chooses by a fact of the machine found at run time. Our predicates are sets proven
  while compiling, the book's "types are predicates", so the dispatch costs nothing.
- **The standard library's rule**: a library operation may declare several implementations, each with a `where` over its
  arguments' sets, and the proof chooses. `sort` by insertion where `len ≤ 16` is proven, by radix where its elements are proven in
  `0..255`, by merging otherwise; `decimal` by the word's rendering where the value is proven inside the word. The caller writes
  one name; the meaning is one; the cost is the best the facts allow.
- **Arithmetic over an algebra** (dual numbers, intervals, matrices) is the long-range form: arithmetic parameterized by a theory
  (theories.md: a module a theory, a target a model), the genericity erased by staging. It waits for a program that needs it.

## 5. Propagation of partial information: the compiler's facts

**The book** (chapter 7; Radul and Sussman 2009): a value lives in a **cell** holding partial information that only grows; the
merge of two pieces of information is associative, commutative and idempotent, a semilattice (intervals are the book's example);
**propagators** are monotone functions between cells, and any number of them may contribute to one cell. Each piece of information
carries its **support**, the premises it rests on, so a contradiction names the premises that made it (truth maintenance), and
information under an assumption is retracted with the assumption.

**For us, this is the design carried-research asked for.** Its finding was that "one place does not ask another": the prover proves
`a - c + b <= 1000` and the next decision does not know it. As a propagator network:
- **one cell per value**, holding what is known of it (its interval, its relations, a claim, a guard's π), merged by meet, whatever
  the source;
- **every analysis a propagator**: the intervals, the prover, the invariants, the claims and the guards contribute monotonically to
  the same cells, run to a fixed point; a new analysis is added without touching the others;
- **every fact carries its support**: a refusal says which claim, guard or assumption made the deciding fact, not only `false at:`
  values; a fact under an arm's assumption is retracted by its support.

The merge law (associative, commutative, idempotent) and the propagators' monotonicity are exactly what a property test and a
planted fault can check. The declarative form of such a network over lattices is Datalog with lattices (Datafun, Flix), which is
why "Datalog for the analyses" may return from the deliberately-not list once the network is measured.

## 6. Layered data: what the compiler carries is layers

**The book** (chapter 6): a value carries layers (units, provenance) processed by each procedure's layers beside the base
computation, so a layer is added without touching the base.

**For us.**
- carried-research's thesis, "a value's fact, representation and owner are its type", says the compiler carries layers: the
  interval, the representation ρ, ownership, and support (§5). Built as independent layers over one walk, they are the **reduced
  product** of abstract interpretation (Cousot and Cousot 1979): each layer a domain, exchanging information by reduction, a new one
  (alignment, bit width) additive.
- **Units of measure** are the classic user layer: a static layer, erased as F#'s is, so that `metres + seconds` is a refusal at
  no run-time cost. It belongs to the standard library when a program with physical quantities arrives.

## 7. Rules as data, and degeneracy

**Rewriting** (chapter 4): algebraic simplification is a set of rules applied by a matcher. The compiler's simplifications (`Fuse`,
the shifts, the prover's normal forms) are code, each a list of cases. Written as **equations of the theory**, each would be a law
to check and to plant a fault in; the modern form is equality saturation (e-graphs; Willsey et al., "egg", POPL 2021): every rule
applied without destroying, then the cheapest equivalent extracted by a cost the measurements give.

**Degeneracy** (chapter 1): robust systems compute one thing in several independent ways and compare. It is our practice (four
targets differentially, the interpreter against the analyses, planted faults, a refusal's values run, a closed loop's run against its
code); the rule it becomes: **every derived fact has a second, independent way to be checked in the tests**, and a result document
names it where there is none.

## 8. Where the language declines, and why

| the book | Oroboros | why |
|---|---|---|
| dispatch at run time, extensible while running | dispatch on proven sets while compiling (§4) | no hidden cost; a good programmer's speed |
| `amb`, search, exposed continuations (chapter 5) | none | ADR 0049 rules out search; no unstructured control flow |
| arguments made non-strict by annotation | strict; work stays where it is written (ADR 0071) | effects and cost predictable |
| Postel: be liberal in what you accept | bounded by default; claims refuse | correctness first; but a library at a boundary is **total** (a decode returns a `Result`), the book's robustness where it belongs |
| the cost of flexibility, paid with caches (§3.4) | paid by staging, erased | the book's own problem, solved by the static level |

## 9. What this document asks of each piece of work

1. **A library** names its algebra and its closure (§1), states each codec's law (§2), and offers implementations chosen by proof
   rather than by name (§4).
2. **A notation** gives a value of its library's algebra, takes what it may name as arguments, and never joins texts (§1).
3. **A compiler change** that adds knowledge adds it as a contribution to what is known of a value, with its support, not as a new
   place that answers the same question (§5, §6); a simplification is an equation with its law (§7).
4. **Every derived fact** has a second way to be checked (§7).
5. **A feature the book has and the language declines** is declined in an ADR's "Why not", by §8's reasons.

## 10. What is left

- **Research**: the compiler's facts as a propagator network with support (§5), carried-research re-read as one, measured on the
  corpus: how many of its cases disappear, and what a decision costs.
- **The standard library**: implementations chosen by proven `where` (§4), first on `sort` and `decimal`; codecs as pairs with their
  law (§2), first on base64.
- **Leads**, each waiting for its program: layers as a reduced product (§6), units of measure (§6), arithmetic over an algebra (§4),
  rewriting by equality saturation (§7).
