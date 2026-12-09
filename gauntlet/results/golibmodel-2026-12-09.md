# image/color's models, and Go's type assertion as the retraction of an inclusion, 2026-12-09

**What it was.** `color.Model.Convert` answers a `Color`, and Go reads it back as its own type by a type assertion,
`c.(color.Gray)`. That is not a function of any package but an operation of Go, like `==`. So the step is a declaration of
`x.(T)` in the Go target's root module, beside the operators, and the program first: golibnrgba-2026-12-09 left `Model` and
`Convert` waiting for it.

**The algebra.**
- **A type assertion is the retraction of an inclusion.** Where T ⊆ I (an `axiom`, Go's implements), the inclusion
  ι : T → I has the partial inverse r : I ⇀ T, with r(x) = 'some(t) iff x = ι(t). So r ∘ ι = 'some, and r is 'none off
  ι's image. Go's comma-ok is r, its false the 'none. The declaration is a function from sets (ADR 0063), as
  `errors.AsType` is:

```oro
pub fn as(I, T ⊆ I) {
    fn(x ∈ I) (Option(T)) pure { host expr "${I}(${x}).(${T})" comma_ok }
}
```

  The argument is ι(x), written I(x): Go asserts only of an interface's value, and a struct of T reaches the call as itself.
  The first printing, `${x}.(${T})`, was refused by Go's compiler on `color.Gray` (a struct), which is the algebra's ι
  missing.
- **A model is an idempotent.** `Convert` of a Model is e : Color → Color with e ∘ e = e, and its image is its own type:
  e = ι ∘ ρ for a total ρ : Color → T. Hence r ∘ e = 'some ∘ ρ, so a model's answer always reads back as its own type.
  GrayModel's ρ is the luma (golibgray-2026-12-09).

**The telescope** (typevalues.md §5). `T ⊆ I` names an earlier static parameter. A declaration's static parameters are a
dependent product, Π(I). Π(T ∈ 𝒫(⟦I⟧)). I → 1 + T, so a bound is read under the arguments already given, Tᵢ ∈ σ(Sᵢ).
`Instantiate` read it as written, a set named I, and refused `go.as(color.Color, color.Gray)` with "no axiom Gray ⊆ I".
Now it reads σ(I).

## Measured: the program's laws, Go the oracle

`gauntlet/stdlib/acceptance/image.oro` gains the section `models`, and `imageReference` gains the same in Go. `grayOf(c)` is
c read back as a grey, its Y, or 256 where the assertion is 'none.

| law | printed |
|---|---|
| r ∘ ι = 'some: Gray 77 read back is 77. An RGBA (77, 77, 77, 255) is 'none: the assertion is of the type, not the colour, which is grey. NRGBAModel's image is NRGBA, so 'none | 77 256 256 |
| GrayModel ∘ GrayModel = GrayModel, and its answer read back is the luma, on the 18³ grid | 5832 |

The program's 112 operations and 14 loops are all proven.

## What failed first

- The bound read as written: the telescope, above.
- The assertion of a struct: Go rejected `v.(color.Gray)` for v of type `color.Gray` ("is not an interface"). The template
  now applies ι first, `color.Color(v).(color.Gray)`.
- The test reached the declaration under the name `go.as` and found no static parameters. A comma-ok declaration is
  retracted, and its raw call, `#raw:go:as`, carries them, as `errors.AsType`'s does.

## Paid and bought

| | |
|---|---|
| compile time | image.oro 430 → 445 ms (serial, warm, 6 runs); the target's load unchanged |
| run time | none measured: an acceptance program |
| code size | the emitted Go 314 → 386 lines |
| proofs, refusals | no corpus count changed; a bound naming an earlier parameter, refused before, now accepted where the axiom holds |
| compiler lines | emit/instance.go +19 −4 (the telescope and its plant) |
| language | typevalues.md §5: a static parameter's bound may name an earlier one. The Go target gains `go.as` (Go's `x.(T)`) |
| declarations | color: `Model`, its `Convert`, the variables GrayModel, NRGBAModel and RGBAModel |
| coverage | 1,717 → 1,721 of 2,285 (color 9 → 13) |
| tests | `TestABoundNamingAnEarlierParameterIsItsArgument`, plant `emit.PlantBoundUnsubstituted` |
| rule made less general | none: a bound that names no parameter reads as before |

## Not built

- Inference of the static arguments: `go.as(color.Color, color.Gray)(c)` names I, which is c's own set. typevalues.md §5's
  "Not this step: inference" covers it, and it waits for the checker's unifier on the staged program.
- A type switch, a case over several assertions: r₁, r₂, … on one value. That is a `case` of `go.as` calls today, and a
  form of its own waits for a program with many arms.
