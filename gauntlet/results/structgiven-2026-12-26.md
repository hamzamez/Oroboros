# A struct is not given

2026-12-26, on `batch5`. Found by the raylib binding, its wall 19.

`fn GenImageColor(…) (image ∈ Image) … ensure image ↦ _` says that the image is the program's, and so has to be given back. `Image` is a C struct answered by value. The claim was taken, and a program that never gave the image back was accepted; the one that does, `UnloadImage(image) where image ↦ _`, was refused, "it is not known to be its own".

**Why.** A struct C answers is written in a cell of the caller's (ADR 0291), and is then its leaves. The claim stayed at the result, which is `()` by then, and nothing reads it there. What a record's leaves are is known, and none of them is an object whose owner the analysis follows.

**Now** the load refuses the claim, of a struct and of a number, and says why (`checkGivenHasMemory`). `TestAStructIsNotGiven`; `PlantGivenOfAStruct` is what it did. All five targets load, so no declaration of ours said it.

**Not built**: the claim itself. The owner of a texture is a token named by the number in the struct, which `k ↦ (w, x)` nearly is. It is in [not-built](../../docs/decisions/not-built.md), for a research section and hamza.

**Paid and bought.** 30 lines of the compiler; one pass over a target's declarations at its load, not timed. Emitted text changed: none. One refusal more. Less general: nothing that worked.
