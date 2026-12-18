# A payload's set is the variant's parameter, and a table of a variant's constants is static data

*2026-12-18. The plan's item 1, `lib/grammar`'s dependence "a sum whose payloads are sets" (hamza: "yes, accept the shorthand, go
ahead with the plan"). ADR 0247.*

## What was wrong

The JSON grammar's instruction set is a sum, and `'call(0..5)` was refused: "a constructor's payload is a set's name … a constructor has
no contract to decide it". Reading ADR 0227 and 0228 showed the language already held the form that works, the payloads as the variant's
parameters, `set Ins(B, O, R) = 'byte(B) ∪ 'call(R) ∪ …` and `set I = Ins(0..255, -4096..4096, 0..5)`, its membership the predicate
lifted tag by tag, tag(y) = call ⇒ payload(y) ∈ 0..5. Written so, the grammar compiled in 0.68 s and ran at 3.3 MB/s, five times slower
than its tuple form: the program, a table of the variant's constants, was made where it was read, at every round of the machine.

## Built

1. **The shorthand** (`core/jparse.go`, `liftPayloads`): `set I = 'byte(0..255) ∪ 'call(0..5) ∪ 'ret` is read as the generic
   variant `I#sets(P1, P2)`, one parameter a distinct payload set (by its text, so `'choice(-9..9)` and `'commit(-9..9)` share one, as
   one slot holds both), and `I` a set definition, its instance. A range and a separation are lifted; a product's or a record's
   payload keeps the core reader's refusal (several slots, not built). A message names the reader's instance as the program did,
   `x ∈ W` (`ShowSet`). A `pub` variant and one with parameters of its own are refused, each saying the parameter form.
2. **A slot no constructor selects is static data's 0** (`eval.staticInts`, `literal`): a variant's value is its tag and a slot a
   payload set, and the slot another tag fills is ⊥, never read, so any value refines it. Kept out, a table of a variant's constants
   was no static data.
3. **A tag is no definition's call** (`core/usage.go`). Found by the check: the relevance walk read `'call(r)` as the grammar's
   combinator `fn call(r) { array { 'call(r) } }`, whose parameter's usage then asked for itself, and the test's process died of a
   stack overflow; elsewhere a tag that shares a definition's spelling took its usage, a relevance verdict on the wrong function. A
   tag applied is a constructor, strict in its payload (ADR 0159). The explicit parameter form met it too: older than the shorthand,
   and the grammar the first program of the corpus with a tag spelled as one of its definitions.

The first form of item 1 lifted every payload that was no bare name, records and products among them; the check's book step refused it
(chapter 12's `'rect(record { … })`), and it lifts ranges and separations alone since.

## Measured

The JSON grammar, `examples/json/grammar.oro`, rewritten with the shorthand, Go, 200 objects (15 KB), three runs each, one build:

| instructions | compile (`gen` built, warm) | run |
|---|---|---|
| a tuple of fields (rulegraph-2026-12-18) | 1.2 s | 18.0 MB/s |
| the variant's parameters, before item 2 | 0.68 s | 3.3 MB/s |
| the shorthand, after item 2 | 0.64 s | 39.1 MB/s |

The hand-written tokenizer measured 490 MB/s in one build and 845 in another with its file unchanged, code placed by its neighbours
(CLAUDE.md's lessons); forms are compared within one build, and no ratio to it is claimed. The machine's fetch is five loads from five
constant columns; its dispatch a `case` on the tag.

## Not-built, struck

`gauntlet/notbuilt.txt`'s "separation-in-a-constructor" and not-built.md's line for ADR 0061: a separation in a variant's own
constructor is ADR 0247's form. The case's program qualified a constructor by its set's name, `W.'some_(n)`, which the language has not
for any variant; its program moved to `TestAPayloadsSetIsTheVariantsParameter` without it.

## Faults planted

- `core.PlantPayloadSetRefused` (the shorthand refused as before), `core.PlantShorthandShownApplied` (the message says `W#sets(…)`):
  `TestAPayloadsSetIsTheVariantsParameter` (cmd/gen), which asks a range payload's claim at a parameter both ways, a separation's both
  ways, and the pub and parameterized refusals.
- `eval.PlantAbsentNotStatic`: `TestATableOfAVariantsConstantsIsStatic` (cmd/gen).
- `core.PlantTagReadAsDefinition`: `TestATagIsNoDefinitionsCall` (core), a tag sharing a definition's spelling, and one inside it.
- Two tests that pinned the old refusal now ask the new form: `TestASeparationInsideAFormer`'s "a constructor's own", accepted and
  refused by its claim, and `TestTheDiagnosticsAreInJ`'s finding 7, the claim said in J and not as `(int 0 1000)`.

## Paid and bought

- **Compile time**: the grammar 1.2 → 0.64 s; elsewhere none measurable (a set's text per lifted payload).
- **Run time**: the grammar 18 → 39 MB/s; no other program's emission changed (4 outcomes, the grammar's).
- **Code size**: the grammar's Go 173 → 170 lines.
- **Proofs**: unchanged, 6,228 of 6,230 and 1,380 of 1,503.
- **Refusals changed**: a range or a separation payload accepted; finding 7's case now a claim's refusal; two new refusals (pub, parameterized).
- **Compiler and language lines**: core/jparse.go +65, core/jshow.go +8, core/usage.go +7, eval +14; tests +125.
- **Rule made less general**: none; a constructor still owes nothing where it is made (ADR 0247's Why not).
- **Owed**: the shorthand in a `pub` variant, once a set definition is named from another module; the book's chapter on variants (sent
  to the book's session, L129).
