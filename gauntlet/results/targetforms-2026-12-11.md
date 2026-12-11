# A target file's abstract syntax: the carrier, the module its first node (ADR 0220 step 4.1), 2026-12-11

hamza, 2026-12-11: "If that is what the algebra says, go ahead, follow it". Reading the code had shown the meaning of a target's
static level already computed once (phase0-sets-research §2b, set-aside-2026-12-11 §1): what ADR 0220 still removes is a
representation, the old notation's datums between J's target reader and the loader. This is the first step of that removal.

## The algebra

A target file is a list of forms, the free monoid over them, and loading it is the monoid homomorphism into fragments under glue,
load(F₁ ++ F₂) = load(F₁) ⊔ load(F₂) (parseTarget's fold, which TestSplittingAFileChangesNothing holds). Its domain was the
datums; it becomes the target syntax's own initial algebra (ADR 0050, for targets), one constructor a form, built form by form.
A form with no node yet travels as its datum, and every node projects back to the datum it replaces, so the readers of the old
notation (the library fragments' loader, the coverage tool, three tests) read the same terms until the last is converted.

## What was built

- `core/targetforms.go`: `TargetForm` (its `Datum()` the projection), `Datum` (a form not yet a node), and the first node,
  `ModuleForm` (`module PATH { … }`, and `provides T PATH { … }` with its target), chosen first because it contains forms: a datum
  cannot hold a node, so the container is converted before what it contains.
- The reader (`core/jreadtarget.go`): `targetItems`, `targetItem`, `targetItemAt`, `pubItem`, `bracedItems` and `liftAxioms` over
  forms; `targetDatumAt` reads what is still a datum; `ReadTargetFormsIn` the loader's entry, `ReadTarget*` the projection.
- The loader (`emit/target.go`): `parseTarget(name, forms, path)` folds over forms, a module by `declareModuleForm`; the datum
  case `"module"` deleted from both dispatch tables, and the file's `(target NAME …)` wrapper with its refusal (the census's
  2256, a shape J cannot write).

## Measured

Every program of the corpus, 1,103 compiles on every target, compiled by the commit before and by this tree: **0 differing**
(the emitted text, and each compile's notes and refusal text). The first comparison counted 40 differences, all a program both
refused, writing no output, which `diff -rq` reports as differing; corrected, none.

## Paid and bought

| | |
|---|---|
| emitted text, refusals | none changed |
| compile time | none measured to change: the forms are the same terms, one wrapper each |
| compiler lines | core and emit +116 −73 in 3 files (the nodes, the entry, the reader over forms; the wrapper and two `module` cases gone) |
| the old notation | its datums for modules no longer read by the loader; the rest next, form by form |

## Step 4.2: the set's declaration a node

`core.SetForm`: a host set (`set S = host "…"`), a former (`set F(A, …) = host "…"`, `Applied` where its parentheses are
written, a former of none included), and a definition (`set S = T`), the reader's `hostSet` building it; a named claim
(`set Q = fn(…)`) stays a datum, its own step. The loader's `parseType` and `aliasOf` read the node, and the datum case `type`
is deleted from both dispatch tables. `pub` before a declaration was a datum group of the declaration and its marker, which a
node cannot sit in, so the group became a list of forms (`formGroup`) that `targetItems` takes apart. The library fragments'
dispatcher, `declare`, reads the projection, unchanged.

Every compile of the corpus, against the commit before: **0 of 1,103 differing**.

**And the check's vet step formats.** `gofmt -l` named `emit/segment.go`, unformatted since the morning's SegmentsOverlap edit,
with every check since passing: the vet step ran `go vet` only. It now runs gofmt over the module's own tracked Go files too, a
file of another module (each `go.mod` below the root) that module's (TestTheVetStepListsAnUnformattedFile).

## Step 4.3: the named claim a node

A claim is an arrow-set: Π over its binders into its result, and the host's promises. Its datum held binders and markers in one
list, `(callback-set Q (x S)… (r R) [(where φ)] [(calls K)]… [(ordered)]…)`, and the loader recovered the structure by reading
from the end, taking markers off until something was not one. `core.ClaimForm` holds them apart (binders, then the result,
`where`, the markers as written), built by both producers, the named claim (`claimSet`) and the claim an arrow at a parameter
is (`inlineClaim`, through `p.pending`, now a list of forms); `declareClaim` reads its fields, the module table's
`callback-set` case deleted. Of two counts, the first written stands, as the backward reading had it. **0 of 1,103 differing.**

## Next

Declarations (`fn … { host … }`, ~2,700), by their parts; then the model's words, the program definitions (already trees, flattened by
`DeclTerms`), and the projection deleted with its last reader.
