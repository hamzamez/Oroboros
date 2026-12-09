# Assessment: Go's packages by their algebra, and what they found in the compiler (2026-12-09)

The plan in force was [assessment-2026-12-08b](assessment-2026-12-08b.md)'s §5. 27 commits have landed since its commit
(7b882704), so the assessment is due by count (CLAUDE.md's rule: ten days or 30 commits, the count reached with this
assessment's own). hamza gave the night's quiet machine for Q and said: "keep going, always mathematical and algebraic,
follow the algebra where it leads … anything that needs my attention set aside for me to decide in the morning".

## 1. What the plan asked for, scored

| item | asked | where it is |
|---|---|---|
| 1, the decision carried across a pass | a research note first, then the exact incremental decision | **Re-derived by measurement, then done where the time was.** compiletime-research found a program's decisions after the rung at 40 ms since ADR 0214; the time is a target's instances (14 s for `render`, once a process) and freq's claims' prover. The instances are stored once a machine (ef846f71, instcache: the 3ⁿ program 26.9 → 2.4 s warm). Houdini's variable-grained cone was shown not exact and set down (0493f2b7) |
| 2, further Go packages by golib's method | a program first, the algebra, the declarations checked against the host | **The round's work** (§2): image, image/color and image/png (RGBA, Gray, NRGBA, the models); crypto/aes, crypto/cipher (GCM, CTR, CBC), crypto/rand; compress/lzw's Writer and Reader; encoding/json's Token; index/suffixarray and encoding/pem new to the list; Go arrays at a host's boundary as tables of a fixed length. Coverage 1,662 of 1,983 → 1,744 of 2,296 names, 52 → 60 packages |
| Q, `-timing` before the assessment | on a quiet machine | **Done, with a finding** (timing-2026-12-09): no compile slower, the median 0.95×. The instance store makes a warm sweep read 87 compiles faster, up to 20×, and a cold one 1.31×, so the table was not moved and what `-timing` sweeps is set aside (set-aside-2026-12-09 §3) |

## 2. What this round established

- **The packages are algebras, and each program states their laws against Go.** Each was chosen by its algebra and stated
  as laws:
  - JFIF's luma fixes the grey axis;
  - premultiplication loses a colour iff 255·⌊257xa/255⌋ < 256xa (637 of 65,280 pairs), found exhaustively before it was
    stated;
  - a colour model is an idempotent whose image is its type;
  - CBC is a fold of the block permutation and malleable;
  - CTR is E of the counter blocks;
  - lzw's Reset is a constant map onto the initial state;
  - JSON's tokens are a Dyck word;
  - Lookup is an interval of the suffix array;
  - PEM's Decode is the free monoid's uncons.
- **A type assertion is the retraction of an inclusion** (golibmodel). `go.as(I, T ⊆ I)` in Go's root module answers
  Option(T), r ∘ ι = 'some, so Convert's answers, lzw's documented `*Writer` and JSON's Tokens are taken apart with no
  language change. A function from sets' parameters are a telescope: a bound names an earlier parameter.
- **Scope is decided where a name is used** (ADR 0218). A bare name two scopes give as two symbols is refused where it is
  written, the weakest rule keeping gluing and stability. hamza refused the first, host-specific recommendation, and the
  general rule followed from the two laws. Go's names came back (`image.RGBA`, `maphash.Hash`).
- **A table of a fixed length is a set, Arrayₙ, and decides a conversion** (fixedtable). A Go array at a host's boundary is
  sliced by the declaration's `ensure len(r) == n`, not by a template's text.
- **A declaration's claims are checked once a target** (declclaims, targetdefs): 438 formulas at unknowns of their sets, and
  every target definition resolved, whether a program reaches it or not.

## 3. The four measures

### 3.1 The balance of effort

`python gauntlet/balance.py 7b882704 75151e20`: **25.1 → 25.5 : 1**.
- The compiler grew 133,738 → 135,627 lines: `ir` +881, `eval` +577, `emit` +261, `presburger` +115.
- Its tests grew 28,818 → 29,801.
- The language's own programs are unchanged at 5,322 lines, and the acceptance programs grew 1,982 → 2,459. The targets grew
  11,453 → 11,895, the hand declarations of 12 packages.

The standing goal advanced (§1 item 2), but in acceptance programs, which the balance counts apart. The compiler's growth was
what those programs found (§3.3), each line with a planted fault.

### 3.2 Precision and performance

- **Proofs**, counted once a definition: **5,285 of 5,287** operations and **1,212 of 1,296** loops, unchanged across the
  round's 27 commits. The acceptance programs, outside the count, proved all their operations and nearly all their loops.
- **Compile time, judged** (Q): no compile slower; the median 0.95× the table (warm store); the instance store's gains up to
  20× (stein on windows 131 → 7.5 s), not yet the table's (§3.3 item 8).
- **The gauntlet**: not run this round (no compile of its programs changed: emission byte-identical at every commit).
- **Code size**: unchanged; TinyRetroPad 33,280 bytes.

### 3.3 Soundness: the round's findings

**Wrong answers**:
1. **A false assertion proven after an append** (appendlen, since 2026-12-01): the claims' prover kept a buffer's old
   length after an append, and every append's own claim was dropped.
2. **A false claim accepted of a target definition over a named record** (namedset): its unknown was opaque, so the claim was
   left to each call, which held.

**Correct programs refused, a refusal pinned in the baseline**: four programs refused on the browser since 11-30, because the
counter page's program sat in `examples/browser/`, which the loader reads as the browser target's layer (pagelayer).

**A compile that did not end** (golibcbc). It came from an unproven claim over a host's fact beside a table of remainders.
- The Omega test's budget was per question while a decision asks one per leaf, Budget² in all, so now there is one pool per
  decision.
- A claim's closed hypotheses were decided with it, though a closed factor refutes only by being false, so they are dropped,
  which is sound.
- The program now ends in 2.6 s.

**Rules that contradicted each other, or read a claim on one path and not another**:
- a pure declaration may not state `x' == x`, while `givesBack` required it, so a pure `x' ↦ _` never gave a table back;
- W18 read `r ↦ _` for an impure call's answer and not a pure one's, so `bytes.Clone` of a window stayed a window.

**Claims dropped in silence, then made checks**:
- 438 declaration formulas, a malformed one loaded silently until declclaims;
- a target definition no program reaches, resolved by nothing until targetdefs;
- the census of silently dropped claims (23 → 2, the font's, kept).

**Gaps closed because a program met them**:
- the congruence of a quotient and a remainder of unknowns;
- a rule at a host's argument claimed as its extension, so ⊕ of bytes is a byte table;
- a language's set named in a term;
- the telescope;
- `F64` and `Bool` as static arguments.

**Set down, each waiting for a program**: ⊕'s law in the logic at a definition's parameter; `sort.Ints` keeping its multiset;
a narrowed element range at a host's table result; a guard on one read reaching another; `maphash.Hash ⊆ hash.Hash64`'s view of
a method answering its receiver.

Every rule built this round has a planted fault, 15 in all.

### 3.4 Process failures

1. **A host-specific recommendation for a general question.** Set-aside §1's first answer scoped a host package by the host's
   nesting. hamza: "it sounds like a special case dictating how the language works … what does the algebra say". The rule
   followed from the two laws once they were stated first. A recommendation states the laws it keeps before it names a case.
2. **A heredoc ate `\n` again, four times** (the census script, a test's message, the CBC reference, the PEM reference), each
   caught by the build. The rule is in memory and in CLAUDE.md, and it was still broken. Go source with a `\n` goes through the
   Write or Edit tool, or `[]byte{10}`.
3. **A test file added to a tree a running check read** (targetdefs), moved out once noticed. The check's verdict could have
   been keyed on one tree and run on another.
4. **A measurement against the wrong tree.** The old `gen` run on the new tree refused at once and read 105 ms against 161
   (scope). Each binary is timed on its own tree; the species joins CLAUDE.md's list.
5. **An order of refusals read as progress.** The CBC guard seemed to work because the next refusal named another call. A
   minimal program showed it did not. A refusal moving is not a claim proven.
6. **An exhaustive check that measured nothing.** NRGBA's first run converted through a model that is the identity on its
   own type, so every pair survived. The program now states that identity as a law.
7. **`git stash` in the experiment worktree again**, against the memory's rule; the stash held the census instrumentation
   and was dropped deliberately.
8. **The timing check's premise moved under it.** The instance store, built this round, makes a cold and a warm sweep differ
   by up to 20×. The first `-timing` was read as load until the store was measured. A memo across processes changes what a
   timing measures, and instcache's result should have said so.

## 4. What is left

**What programs ask**: further Go packages, by need and algebra. The candidates read this round:
- image's remaining models (Alpha, the 16-bit ones, Paletted's nearest colour, an argmin) and image/draw's Porter–Duff
  compositing (`over`, a monoid on premultiplied colours, exact only up to rounding);
- unicode's property tables by a program that needs them;
- encoding/json's Number and RawMessage.

**What waits for a program**: settypes step 2, the Boolean algebra of sorts; the five gaps set down (§3.3); TinyRetroPad's
template as data; a kept definition returning a table.

**What waits for hamza**: set-aside-2026-12-09 §3, what `-timing` sweeps.

## 5. The next plan

By need, the algebra and the walls (hamza, 2026-12-09: "keep going with packages"), a wrong answer first (none open):

1. **Further Go packages by golib's method**: a program in the language that needs a package, its algebra stated and checked
   against Go. image's models and image/draw next, by the algebra of compositing.
2. **The gaps the packages find, each with its program**: the round's five set down (§3.3), built when a program needs one.
3. **Q, `-timing` under the rule hamza decides** (set-aside-2026-12-09 §3), the table moved on that evidence.

### Deliberately not next

Settypes step 2, until a program states a set it cannot write; the parameters' conversions in templates (set-aside-2026-12-09
§2); Houdini's variable-grained cone (not exact); a target's claims checked by a test; TinyRetroPad's template as data; ADR
0214's kept definition returning a table; `decimal` of a constant integer; K(ℕ\*)'s instance memo keyed by plant; `sort.by`'s
`ensure` (waits for `lemma`); G3's two passes fused; ARM, Linux and macOS; concurrency; `float`; formers and the dialog's form
D; a set of tables of a fixed length.

## 6. For hamza

1. **Decide set-aside-2026-12-09 §3**: whether `-timing` sweeps with the instance store off (recommended: the table is the
   compiler's own work), cold, or warm. Until then the table stands as it was.
2. **Push**: main passes the full check at its last commit.
3. **The book session** has L67 (ADR 0218), L68 (the telescope and `go.as`) and L69 (a language's set in a term). None
   changes a chapter.
