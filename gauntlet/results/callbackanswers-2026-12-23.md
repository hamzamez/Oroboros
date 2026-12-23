# A function given to a host answers several values, and a Result, 2026-12-23

The widest wall of the library's second round: Go's usual function answers `(T, error)`, and one given to a host answered one value.

```oro
pub fn res(f ∈ fn(x ∈ 0..9) (r ∈ result.Result(Int, error)) calls 1) (Int) { host expr "…" }
hx.res(fn(x) { if x > 3 { result.'err(errors.New("big")) } else { result.'ok(x + 1) } })
```

## What it is

The host is given f̂ = s ∘ f ∘ r, r the retraction of what a call answers and s its section (ADR 0190). r was defined on the whole structure of a set, and s on an Option alone. Now both are:

| set | s |
|---|---|
| A × B | s(A) × s(B) |
| Option(E) | 'some(x) ↦ x, 'none ↦ E's absent point |
| Result(T, E) | 'ok(t) ↦ (s(t), no error), 'err(e) ↦ (T's zeros, e) |
| Result((), E) | 'ok(()) ↦ no error, 'err(e) ↦ e |

r ∘ s = id, since r reads the error first. The zeros beside an error are what Go's own functions give. A set of numbers without 0 there is refused where it is declared.

A claim writes its answers as a definition does, `(Int, Bool)` or `(a ∈ 0..255, ok ∈ Bool)`. A program writes nothing new. It is Go's alone: the other hosts' functions answer one value, and several are refused there.

## A wrong answer found by it, on main

**A λ lent a buffer answers outside its set.** `hx.one(fn(x) { b[1] := x; x + 300 })`, its answer said to be in 0..255, gave the host 48. The check of a λ's answer read an exit of one value, and a λ lent a
buffer has two, the buffer's version first. No declaration we ship has the shape (their ordered functions answer a truth value or an error). `TestALentFunctionsAnswerIsDecided`, `ir.PlantLentAnswerUndecided`.

And a table answered out of its set was Go's to refuse, `cannot use v2 (variable of type []uint16) as []byte`; it is ours now, with its entry.

## With it

- A `String` holds nothing, so [the rule of what a shared object hands out](golib2-2026-12-23.md) is not asked of a call that takes one: the batch's check found three of the corpus's programs refused by it (rows,
  callrpc, jget). `TestATextHoldsNothing`.

## What it opened in the library

xml's `Decoder.SetCharsetReader`, a template's function that fails (`FuncMap.putFallible`), zip's `RegisterCompressor`, and a Transport's `SetDialContext`, `SetDialTLSContext`, `SetProxyFunc` and
`SetGetProxyConnectHeader`. Each but the last three is run by a test against what Go does with it, and `examples/xml/latin.oro` is a program: an XML document in ISO-8859-1, its text in UTF-8. Not
declared yet: json/v2's MarshalFunc, tls.Config's callbacks, `image.RegisterFormat`, Request.GetBody.

A set in a claim named from another module needs that module's `use result` where the call is declared, and the compiler says so: `result is not imported`.

## Paid and bought

| | |
|---|---|
| language | several results in a host function's claim |
| compiler | about 270 lines, 180 of them `emit/answers.go` |
| emitted text | none of the corpus's: no declaration used it; the batch's check says it |
| a cost | a `'err` arm is asked twice in the λ, once by the program's `if` and once by s: Go's compiler is left to merge them, not measured |
| not built | a table's absent point (`Option(Array(Byte))`, a SplitFunc's token): a nil slice is not an empty one there |
