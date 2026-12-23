# A module's own set constructor, by its own name; and `==` on what it makes

2026-12-23. From the lists of the [Go packages](golib-net-2026-12-22.md).

**A bare name in its own module.** `fn Make(T ⊆ Any) { fn(value ∈ T) (Handle(T)) … }` in the module that declares `Handle(T)` was refused, "its result names Handle, and module go/unik has no `use` for ``": a result `H(…)` was looked for among the target's constructors by its whole path alone, and else read as a variant of another module, which had no name. Every name of a set is found by one rule (ADR 0073), the module's own first; a constructor's is now. One that no scope has is refused by its name.

**`==` on a value of such a set.** `a == b` of two `unique.Handle(go.bytestring)` ended in the verifier's words, "W5: %1 is … and flows into (eq …), which is int". A set a constructor makes was not seen to be a host's set. It is refused as any other that states no equality is (ADR 0186), and that refusal says its line.

`TestAModulesOwnConstructorIsBare`, with `PlantFormerByPath` and `PlantMadeSetNoHosts`.

**Left**: a constructor's set cannot state its equality (`unique`'s would be injective, two handles equal exactly where their values are), so a program compares by ``go.`==` ``. A cell of a narrower integer handed to Go, `*int32`, is refused by Go and not here.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size, emitted text | none changed |
| refusals | one now accepted, two in the language's words, one with its line |
| compiler lines | 20 |
| rule made less general | none |
