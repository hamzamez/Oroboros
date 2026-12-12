# Every target states its realizations (plan item 5), 2026-12-11

ADR 0088: a target states how it realizes each language name, ι : Σ_L → T(Σ_H), `realize OP = A, B checked C`, the first
everywhere and each later one where the facts prove its domain. Built for LLVM (62 names, targets/llvm/llvm.oro). Go, the
JVM and JavaScript "are found by spelling until restated": `Target.lookup(name, spell)` takes the statement where the
target makes any, and otherwise runs a per-name search over the host's declarations, through a table of host spellings
(`emit/opnames.go`, `opAlias`: `irem` and `%` are ℤ's `%`, `===` and `sete` its `=`, `setl`, `slt` its `<`, …).
hamza, 2026-12-11: the JVM is to be archived for Android, so it is not restated.

## 1. What the search finds, measured

A debug build printed each `lookup`'s name, its answer and the declaration it took, compiling `examples/hello.oro`
(12 sites, three of them loops over lists of operations, 79 names in all):

| target | found | under another name than the language's | not found |
|---|---|---|---|
| Go | 73 | none: each is Go's own module's, `go.+`, `go.==`, `go.emod` | 6: the pair's operations and `big-box`, JavaScript's |
| browser | 54 | `%` js.irem, `/` js.idiv, `=` js.===, `<<` js.shl, `>>` js.sar, `&` js.and, `⊕` js.xor, `~` js.not, `mod` js.emod | 25: the unsigned word (a pair on JavaScript, ADR 0151) and the in-place `!` forms of big integers |

Eight of Go's have a checked form (`checked C`): +, −, ·, /, <<, big-fit, big-fit-signed, trap-if.

**So the search states nothing a declaration does not**: each name is one host declaration, the same at every load. The
realizations are data the target already has, written nowhere.

## 2. What stating changes besides the names

`States()` is asked in 11 places, and each reads a stating target by ADR 0088's rules and not the old ones:

- the IR reads a host operation as the language's **by the statement** (`StatedOp`, ADR 0089), not by `opAlias`;
- a stated name's later realizations are chosen per instance by proof (`%` by a constant, ADR 0138);
- a name the target does not state is absent, refused by name, where the search tried another spelling;
- `PlantSpellingFault` finds a stating target's names by spelling again.

Each is an existing, checked rule of the LLVM family's; for Go and the browser the question is whether each reads the
same operation the search did. By §1 it does: one declaration a name.

## 3. The order, and the gate

1. **Go**: 73 lines of `realize` in targets/go (the module `go`'s own operations), the 8 checked forms with theirs. Gate:
   byte-identical on every compile (each compiler in its own tree), the differential and the book.
2. **The browser** (targets/js, which it glues): its 54, under their own names (`realize = = js.===`).
3. **The JVM** keeps the search until it is archived; then the search itself goes, and `opAlias` with it, the language's
   names read by the statement on every target (ADR 0088 whole).
4. **`realize` for the names a target lacks**: the browser's unsigned word is the pair's, stated where it is (ADR 0151), not
   missing.

Each step witnessed by what would have found it: a target that states a name wrongly is refused by its declaration (its
arity and sets checked where it is realized), and a planted fault per target, one realization pointed at another operation
(`realize < = go.>`), fails the differential.

## Time limit

Step 1 by the end of 2026-12-12; if a name's statement reads differently from its search, the difference is a finding
before it is a line.

## 4. Go's lines tried, and what they found (2026-12-11)

Go's 73 lines, generated from §1's dump, loaded, and the corpus compared with each compiler in its own tree: **7 of 1,080 compiles differ, all Go's**, read one by one:

- **The encoding cut a name** (fixed, landed alone, byte-identical): a realization was stored as `"A,B|checked"`, and Go
  declares `go.big|`. `JoinRealized`/`SplitRealized`, separators no J name holds; LLVM's names held none, so it never met it.
- **`mod` is the language's definition, not a host's operation** (generic-win, ledger, bits, bits-edges). The search found
  `go.emod`, a closure, but nothing computed `mod` by it: ADR 0182 applies the language's `r + m·[r < 0]` over `%` per
  instance, the remainder alone where the dividend is ≥ 0. Stated as `go.emod`, the closure replaced a plain `%`. Go states
  it as LLVM does: its definition, then `%` where a ≥ 0 is proven, then by a constant.
- **A float's comparison is another operation** (search, heron: refused, "> on F64: no realization of target go takes
  operands of that sort"). The search gave `go.>` for integers; Go's own `go.f>` and its siblings are to be stated beside it,
  as LLVM's `llvm.sgt, llvm.f_gt`.
- **A host's ≠ is read by no statement** (shortcircuit, which uses `go.!=`: "IR_P does not verify … π states ne, which its
  guard does not imply"). The language has no ≠ of its own, `!=` being D's `!` of `==`, so no `realize` names one, and a
  stating target reads a host operation only by a statement; LLVM's `llvm.ne` has the same gap today. The logic does have
  ≠ as a relation of its formulas. **A statement for a derived relation**, `realize !=`, its set ¬ ∘ =, is what ADR 0088
  lacks; an amendment before Go's lines.

**The amendment is built** ([ADR 0224](decisions/0224-a-target-states-a-hosts-not-equal-the-one-derived-relation.md)):
`!=` a name a target may realize, ¬ ∘ =, the IR's ONe; LLVM states `llvm.ne`. It was a gap of the LLVM family's already: a
division guarded by `llvm.ne` was refused on windows, and is proven; 0 of 270 windows compiles differ.

**Step 1 is built** ([realizego](../gauntlet/results/realizego-2026-12-11.md)): Go's `mod` is not stated, a derived
operation left to its definition, rather than stated as LLVM's; a parameter over Any holds every operand. It was to be, in
order: ~~the amendment for ≠~~; Go's `mod` by its definition and its alternatives; the float
comparisons; then the 73 lines, byte-identical. The time limit stands: 2026-12-12.

**Step 2 is built** ([realizejs](../gauntlet/results/realizejs-2026-12-12.md), [ADR 0225](decisions/0225-a-realization-holds-where-its-result-is-in-its-codomain.md)):
§1 counted one declaration a name and missed that four of JavaScript's are several, chosen by a second rule on the result. Step 3 waits
for the plain JVM's archiving.
