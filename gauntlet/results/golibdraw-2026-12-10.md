# image/draw's OVER: Porter–Duff in fixed point, within one of the ideal, a monoid up to 2; an axiom's subject checked, 2026-12-10

**What it was.** The next plan's first item (assessment-2026-12-09 §5): image's compositing, by its algebra. image/draw joins
the coverage list.

**The algebra** (draw.oro's header).
- **OVER, over ℝ.** Porter and Duff's (1984) operator on premultiplied colours is d' = s + d·(1 − α_s), a monoid with the
  transparent colour its identity.
- **OVER, in Go's fixed point.** Go computes it per channel of bytes (drawFillOver, a uniform source over an RGBA destination):
  d' = ⌊(⌊d·a/65535⌋ + 257·s)/256⌋ with a = (65535 − 257·α)·257. As 65535 = 257·255, this is ⌊(⌊257·d·(255 − α)/255⌋ +
  257·s)/256⌋: the ideal x = s + d·(255 − α)/255, scaled by 257/256 and floored twice.
- **What survives the rounding.** The ends are exact: α = 0 leaves d, and α = 255 gives s. Every value is within one of the
  ideal. Associativity, the monoid's law, survives only up to a defect.

Each was found exhaustively in Go in the scratchpad before the program stated it: the formula equal to Go on 71,656 cases, the
error over all 8.4 million premultiplied triples, the defect on a grid.

## Measured: the program's laws, Go the oracle

`gauntlet/stdlib/acceptance/image.oro` gains the section `over` (four parts), and `imageReference` gains the same in Go.

| law | printed |
|---|---|
| Go's `draw.Draw(…, draw.Over)` of a uniform source on a 1×1 RGBA equals the formula written in the language, on d, α and s ≤ α in steps of 5 | 71656 71656 |
| α = 0 leaves d and α = 255 gives s, for every d and s | 65536 |
| 255·d' − (255·s + d·(255 − α)) over every triple: within one of the ideal, [−254, 253] | −254 253 |
| closure (OVER of two colours is a colour: ≤ 255 and premultiplied) and the associativity defect, on a grid of 17s | 2 0 |

So rounded OVER is closed and a monoid up to a defect of 2. Each OVER errs by less than one, and two compose.

The program's 216 operations and 18 loops are all proven. Associativity feeds OVER's answer into OVER. That answer is a byte
only by a nonlinear fact no interval sees (over(d, s, α) ≤ 255 when s ≤ α), so the program tests closure with a guard and
counts its failures: none. Closure is the monoid's first law, so the guard states it rather than clamping around it.

## What failed first

- **ADR 0218 at work.** `draw.Image` and `image.Image` are both on `image/draw`'s chain, so a bare `Image` there was refused,
  naming both. It is written by its path.
- **The view check, rightly.** `Uniform ⊆ Image` needs Uniform's own At and Bounds, so its companion declares them.
- **An axiom dropped in silence.** `axiom image.RGBA ⊆ draw.Image` was written inside `go/image/draw`. An axiom's subject there
  is the module's own, so it named a set nothing declares (`go/image/draw.go/image.RGBA`), and the edge was dropped with no
  error. W5 then refused the call, `RGBA` flowing where `draw.Image` is wanted.
  - The loader checked an axiom's interfaces against the declared sets but not its subject. Now it checks both, and the refusal
    says where another module's type goes (`resolveEdges`).
  - No existing target has such an axiom. Witness `TestAnAxiomsSubjectIsADeclaredSet`, the case met (the interface qualified,
    so only the subject was wrong). Plant `PlantAxiomSubjectUnchecked`.
- **A statement answers its first argument** (the host check): `Draw` answers its destination, as `SetRGBA` answers its image.

## Paid and bought

| | |
|---|---|
| compile time | image.oro's compile grows by the section's four loops; no corpus program changed |
| run time | the acceptance program 0.25 s, its round section 16.7 million iterations |
| compiler lines | emit/target.go +12 (the subject's check and its plant) |
| proofs, refusals | an axiom over an undeclared subject now refused where it was silently dropped |
| declarations | image: `Point`, `Pt`, `Uniform`, `NewUniform`, Uniform's At and Bounds, `Uniform ⊆ Image`; image/draw: `Image`, `Draw`, `Over`, `Src`, `image.RGBA ⊆ draw.Image` |
| coverage | 1,744 of 2,296 → 1,754 of 2,307 (image/draw joins, 4 of 11; image 30 → 36) |
| rule made less general | none |

## Not built

- DrawMask, the Drawer and Quantizer interfaces, FloydSteinberg: each waits for a program.
- The defect's bound over every triple: 2 is the grid's maximum, attained, and not a theorem. A bound derived from the error,
  each OVER within one of its ideal and the ideal associative, is owed, with the composition's error carried through the
  second OVER's scaling.
