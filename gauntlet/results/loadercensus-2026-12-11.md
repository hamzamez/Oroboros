# The loader's refusals, censused: ADR 0220's step 2 begins here, 2026-12-11

ADR 0220 item 5 and targetlang-research §6 make this the first step of sets as phase 0's values: the loader's refusals each
encode a lesson, and each must reappear as a rule of the static program or a check of the model, or be shown dead.

## What was measured

Every `fmt.Errorf` and `errors.New` in `emit/target.go`: **164 refusals** (the research note counted 163 before the former's
own, former-2026-12-11). Whether anything reaches each one:
- **tests**: a coverage profile of package `emit` over the tests that load targets, `./emit`, `./cmd/gen` and
  `./gauntlet/stdlib` (81.8%, 78.7% and 57.3% of emit's statements), a refusal reached if a block holding its line ran;
- **the corpus**: the refusal texts of the emission baseline and the book's outcomes (`outcomes.txt`, `book-outcomes.txt`), a
  refusal reached if the longest literal piece of its message appears there (a coverage build of `gen` over the 1,103
  compiles wrote no counters on this machine, so the texts stood in).

| | refusals |
|---|---|
| reached by a test | 50 |
| reached by the corpus alone | 3 |
| **reached by nothing** | **111** |

The 111, by what they refuse (a refusal of a form's shape, by its message: "got %s", "is spelled", "needs a name", …; the rest a
check of meaning):

| class | refusals | what it becomes at phase 0 |
|---|---|---|
| a form's shape | 55 | the static program's own refusal of an ill-formed term: one rule of the reader and the evaluator, each with its line (lines-2026-12-11), where the loader has a message a form |
| a check of meaning | 56 | a check of the model's value: each needs a program that meets it, a test that plants its premise, before step 2 moves it, or is shown dead |

By function, the 111: `parseTarget` 23, `primOf` 14, `declareModule` 12, `parseSig` 9, `resolveCArgs` 7, `cPrototypes` 6, three
each in `parseType`, `staticParams`, `checkVariadic`, `parseStructural`, `WriteProgram` and `memberOfFamily`, two each in
`declareLanguagePower`, `loadTargetDir`, `parseRepr`, `checkKept` and `checkRealized`, and one each in eleven more.

Among the 56 checks of meaning, the kinds that recur:
- **the language's own** (a target declaring `^`, a literal, a language set or a construct: ADR 0159's law at the target);
- **C's** (a C call from a non-LLVM target, `len(x)` of a non-byte table, `ref(x)` of a set with no C layout, a C string
  without `nulfree`, ADR 0091 and 0094; in `cPrototypes` and `resolveCArgs`, partly reached by `win32hand_test`, which this
  profile does not run);
- **a declaration's consistency** (a body given twice, a `realize` of no declaration or twice, a second niche, a variadic
  without its spread, `kept` on what is no function);
- **the layers'** (two names for one target across files or layers, a C layout stated twice differently).

## What it says for step 2

Two-thirds of the loader's refusals are tested by nothing, a measurement of the lesson "a path nothing runs is a path nothing
checks". Step 2 cannot keep them by moving them. A shape error is subsumed by the static program's one rule, and need not be
kept. A check of meaning must be witnessed before it is trusted. So step 2's order is:
1. the 56 checks of meaning each given a planted premise (a malformed target fragment, loaded by a test) or shown dead;
2. the 53 reached refusals' texts kept or improved through the move;
3. then the set forms moved to phase 0.

## The checks of meaning, met (the same day)

`TestTheLoadersChecksOfMeaningAreMet` (emit/loadchecks_test.go): a target fragment for each check, which must refuse it saying
why, beside a fragment of each loader's kind that loads. Of the 56:
- **18 witnessed**, each refused with its own message: a C call on a target with no C, a C argument of no C type, a C string
  without `nulfree`, `len` of what is no byte table, `kept` of no function and no struct; `comma_ok` over a result no Option,
  a static parameter bound twice, two imports, no template, the three variadic shapes, a callback's count of no naturals, an
  axiom to no set, a realization of no declaration; the language's name (`len`), power (`^`) and literal (`true`).
- **4 dead**: two host bodies, a host body's unknown word and a niche not NULL or −1 are J's reader's refusals, met before the
  loader's; and `realize` twice in one file never meets its check, each `realize` its own fragment, the glue deciding instead
  (equal assignments glue; two differing are refused, "declared as a| and as b|", witnessed).
- **One check made live**: the language's literal compared a declaration's name with the old notation's boolean term, and J
  reads `fn true()` as a name, so a target could declare `true` since J; it is refused again.

34 remain, owed the same.

## Paid and bought

| | |
|---|---|
| compiler and language | emit +2: the literal check reads J's name; a target declaring `true` or `false` refused again (no target did) |
| tests | `TestTheLoadersChecksOfMeaningAreMet`, 21 fragments: 19 refused, 2 legal ones loading |
| owed | 34 of the 56 checks' witnesses; `cmd/build` and `win32hand` in the profile (C's refusals); the coverage build's missing counters |
