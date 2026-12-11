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

## Step 4.4, phase 1: a host declaration read into its tree by the reader

**What the algebra already had.** A host declaration is a definition with a host body (abstract.md §2.6, ADR 0051): its tree is
`core.DefDecl` with a `HostBody`, D maps it to the `sig` datum (`core.HostSig`), and the primitive is the same by either reading
(Theorem D3, TestHostDeclarationsAreDefinitions on every target file). So the `sig` datum is no second representation: it is
D's image, as a program's core terms are. What was out of order is who made what: the reader built the image by hand, the
loader read it (`parseSig`), rebuilt the tree from it (`hostDef`) and read the image of the tree (`parseSig(HostSig(def))`),
three readings of each of 2,717 declarations.

**Phase 1.** `hostDef` moves into core as `HostDefOf`, taking the facts the loader's first reading gave it (the name, the
parameters' names and count, the static parameters, `variadic`) as arguments, so the reader, which knows them, can call it;
`StaticParamsOf` and `HasHostBody` move with it, emit's `staticParams`, `hasHostBody` and `StaticParam` now core's. J's reader
gives each host declaration a node, `core.HostDeclForm{Sig, Def}`, its datum and its tree, and the loader's `declareDef` reads
the primitive off D's image of the tree once. **All 2,717 declarations get their tree from the reader**, none falling back.
The datum path stays for what is still a datum (a library fragment's declarations, a deferred one naming a constant at a
range's end), through the same `HostDefOf`.

**The refusal it would have lost.** A datum with two `where`s, or two `ensure`s, was refused by the first `parseSig`; the tree
has one precondition and one postcondition, and `HostDefOf` kept the second, so D's image had one and was accepted
(TestARepeatedWhereOrEnsuresIsRefused). A datum with two is the image of no tree, so the tree's reading refuses it now, the node
keeps no tree, and the loader's old path gives the old message.

**Measured.** Every target's model by its digest (`LoadedDigest`, every exported field), before and after: **the same, all
eight**. Every compile of the corpus: **0 of 1,103 differing**. Every test of `emit`, the census's table among them.

## Step 4.5: a target's program definitions as forms, with their trees

A program definition in a target, D_T, was read by the program reader into its trees, flattened by D to terms (`DeclTerms`), and
the terms read back into forms by the loader (`core.ToForm`): a round trip, where a program's definitions go from trees to forms
(`FormsOf`) and keep their trees. The two maps are one, `toForm ∘ placed`, but for the tree. So the reader gives each form with
its tree (`core.DefForm`, by `DeclForms`), and the loader adds it to the module's D_T (`defineIn`): one reading of a definition,
a program's or a target's.

**A refusal that had vanished.** `DeclTerms` ignored D's error, so a target's definition D refuses (a binder of a language name,
ADR 0159; a local recursion) was dropped without a word, and a program calling it heard only "not bound". At the commit before,
`fn g(`if`) { 1 }` in a target's module loaded with no refusal; now the target is refused with D's reason (a case of
TestTheLoadersChecksOfMeaningAreMet).

**Measured.** 0 of 1,103 compiles differing, with resolution on the trees compared at each (`ORO_TREECOMPARE`). The targets'
digests differ, as they must: a definition's form now holds its tree, an exported field.

## Next

Phase 2: `hostSigRest` builds the tree directly, the datum it builds by hand deleted and the projection D's image; then the model's words, the program definitions (already trees, flattened by
`DeclTerms`), and the projection deleted with its last reader.
