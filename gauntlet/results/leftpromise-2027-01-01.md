# What a call promises of an object it leaves

*2027-01-01. From [d3d11](d3d11-2027-01-01.md)'s walls.*

A C function answers an object, or leaves it through a pointer it is given. Where the object may be missing, a promise about it was known in the first form and not in the second:

```oro
pub fn maybe(w ∈ U) (b ∈ Option(Box), r ∈ I) ensure wide(b) == w { host expr call maybe(w, &b) lib "x" }
```

`held.at(b, 49)` after `maybe(50)` was refused: *held.at requires 49 < held.wide(b), which does not follow here*.

**Cause.** `wide` is a function of a `Box`. Of an answered object the promise was said of the host's value, before it is read as an Option. Of one left, it was said of the Option, which `wide` does not take, and nothing was said of that. An object left that is always there was never affected.

**Mend.** The promise is said of the address left, in both. Where the address is NULL it is a promise about NULL, which no program can use: `'none` gives no `Box`, and the equality of two objects tells the prover nothing of them (tried, with two calls that promise different widths).

A promise that speaks of the Option, `case b { … }`, cannot be written in a host's declaration, before or after.

## Checked

`TestAPromiseOfWhatIsLeft`, on both Windows widths, against a C library: an object there, one missing, and an index one past the width, refused. Its fault, `PlantLeftOptionUnsaid`, was seen.

## Paid and bought

| | |
|---|---|
| bought | a promise about an object left through a pointer, in one declaration |
| compiler | 9 lines in `eval/call.go` |
| language, refusals, emitted text | none expected: a search of `targets/` and `lib/` finds no declaration of this form. The sweep of emission is owed, with the next batch's |
| compile time | not measured |
| not built | Direct3D's and DXGI's declarations still take two steps; each works, and is changed when it is next touched |
