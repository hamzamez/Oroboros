# Resolution on the trees, equal to resolution on the terms over the whole corpus, 2026-12-10

[frontend-research](../../docs/frontend-research.md)'s step 3, before its step 2 (the order found at step 1's end): each
definition's declaration tree resolved by the rule its term is resolved by, and compared.

## The algebra, and what was built

Resolution is binding made explicit: a scope maps names to positions or to a module's definitions, and the imports are a
coproduct of the modules' interfaces (ADR 0078, 0218). `resolve`'s rule for one name was a case of its term walk; it is now
`resolveName`, one function, which the term walk and the tree walk both call. So the rule is stated once, and the tree walk
adds only what the trees have and the term does not: a clause per binder, the λ's parameters, a `let`'s pattern, a `var`, a
map buffer, a loop's variables and its arms' patterns, a `case` arm's pattern, `try`'s and `expect`'s binds. A `The`'s set and
a λ's claim go to the signature, resolved as sets there, and are not walked.

- A form knows its tree (`Form.Tree`, the desugarer's map from each definition's term to its value as written); `partition`
  files it in its module.
- **The comparison** (`CompareTreeResolution`): for each definition, the multiset of global names its tree resolves to and the
  multiset its term does, the term's taken over the definition and the λs D lifts out of it (`f#λ…`), D's derived names left
  out. A pattern's constructor is not resolution's but `case`'s expansion's (D writes a tag test, `c#tag`, and none for the
  last arm, ADR 0162), so neither side counts one; the expansion is step 4.

## Measured

- **Every definition of the corpus, every target: no difference.** `gen` under `ORO_TREECOMPARE=1` over the 1,103 source ×
  target pairs of `gauntlet/check/outcomes.txt` printed none; compared, 12 definitions for `fnv`, 52 for `freq`, 153 for
  TinyRetroPad's window, the libraries' included.
- **The emission step compares on every compile now** (`sweepEnv`): gen prints only a difference, so the output is the
  baseline's, and any difference is "compiler output changed" in the step that already compares. Off under `-timing`.
- **Its cost**, serially and warm: `freq` on windows 8,145 → 8,124 ms, TinyRetroPad's window 454 → 456 ms: none measurable.
- The first comparison, on `fnv`, differed in `result.err-map`: the term's `result.ok#tag` and the tree's pattern constructors,
  the finding that a pattern's constructor is the expansion's.

Checked: TestResolutionOnTheTreesIsResolutionOnTheTerms on a program whose parameter shadows a definition of its module, and on
`freq` and `fnv`; planted, `core.PlantTreeParamsUnbound`, a λ's parameters left unbound, and the shadowing parameter resolves
to the definition.

## Paid and bought

| | |
|---|---|
| compile time | none measurable (above); the plain check's sweep resolves each definition twice |
| compiler lines | core +260 (resolvetree.go; `resolveName` factored out of `resolve`), cmd/gen +6, cmd/check +10 |
| emission, refusals, proofs | none changed |
| faults | 1, `PlantTreeParamsUnbound` |

## Next

Refusals: resolution's refusals on the trees, with their lines, compared with the terms' (the same refusal, now saying where).
Then step 2, `Exp` from the resolved trees.
