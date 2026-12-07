# Research: a dialog as a value

2026-12-01. hamza agreed to a dialog as a value ([callback-lent-research](callback-lent-research.md) §12's second, finding 217), its surface shown before it is
built. The programs are in `experiments/lent/dialog/` and `class/`.

## 1. What a program can do today

`DialogBoxIndirectParamA` takes the template as bytes, and Windows reads as many controls as the bytes promise, each at a multiple of four, each with
two texts that end in a zero. 18 bytes that promise 200 controls crash (`class/dlg.oro`). A style with the bit 64, DS_SETFONT, promises a font's size and
name after the title: the same bytes without it are one dialog, and with it another, `-1` (`dialog/setfont.oro`). TinyRetroPad's Go To is 64 numbers with a comment saying what they are.

## 2. What it is

A dialog is a record, its controls a word in the free monoid over controls. The template is **enc : Dialog → 𝔹\***, a homomorphism but for the alignment: each
control's encoding padded to four bytes is enc's own, so enc(c₁ … cₙ) = enc(c₁) ⋯ enc(cₙ) after the header, which says n. What Windows reads is enc's image and nothing else is a dialog. So a program should have Dialog, and the
target enc, as a program has a String and the target its bytes and their zero (ADR 0091).

The header's two traps are claims on one field, `style`: without 64 (the encoder sets it exactly where there is a font), and not 0xFFFF0001, which says the template is of another kind (DLGTEMPLATEEX).

## 3. The forms

**A. A record, its controls a table of records.** Run on windows with each control a tuple of its eight fields (`dialog/goto.oro`, its encoder in J): the bytes are TinyRetroPad's, all 48 words, and the dialog opens and ends with
its answer. With each control a record the compiler stops, §4.1.

```go
r = dialog.box(record {
    style : 2227699840, x : 0, y : 0, cx : 150, cy : 46, title : "Go To",
    items : array {
        record { class : 129, style : 1350639616, id : 1000, x : 7, y : 7, cx : 136, cy : 12, text : "" },
        record { class : 128, style : 1342242817, id : 1, x : 50, y : 26, cx : 50, cy : 14, text : "OK" },
    } }, 'some(owner), fn(h, m, w, l) { answer(h, m, w) })
```

**B. The same, its controls made by functions**, which say what each is and leave the numbers to the library. Nothing is new in the language: a function that answers a record (`dialog/parts.oro`, which §4.1 stops too).

```go
r = dialog.box(record { title : "Go To", cx : 150, cy : 46, items : array {
        dialog.number(1000, 7, 7, 136, 12),          // an edit field of digits, with a border, that Tab reaches
        dialog.default(1, "OK", 50, 26, 50, 14),     // the button Enter presses
    } }, 'some(owner), fn(h, m, w, l) { answer(h, m, w) })
```

**C. Each control a variant's value**, `'edit(…) ∪ 'button(…) ∪ 'label(…)`. A control's kind decides what else it has, and an edit field has no text. A table of variants is not
storable today, and a control of any class has the same nine fields in Windows, so the sum says less than it costs.

**D. A block that adds controls**, the free monoid by its universal property, foldMap:

```go
r = dialog.box("Go To", 150, 46, fn(add) { add(dialog.number(1000, 7, 7, 136, 12)); add(dialog.default(1, "OK", 50, 26, 50, 14)) }, …)
```

Refused today: `dialog.box` writes a buffer in the λ it hands to a function it is given, *may run any number of times, or later*. It is formers-research's trailing block, which waits for a program
that needs more than a table, and a dialog of a fixed set of controls does not.

## 4. What it needs

1. **A table of records of several sorts read by its elements** (finding 233): `c = items[k]; c.style`, items a literal of records one of whose fields is a String, is refused, *(129, 136, …) is 8 values where one is wanted*; taken apart by a
   tuple pattern it is its columns. And **a table of records keeps each field's set** (finding 225). Held flat, a table of `record { x ∈ 0..9, y ∈ 0..100 }` is known to hold 0..100 (Theorem P's hull), so `f(t[i])` of `f(p ∈ P)` is refused, *0 <= p(0) && p(0) <= 9 does not follow*.
   The theorem is the isomorphism's: [0, n) → A × B ≅ ([0, n) → A) × ([0, n) → B), an element set for each index mod 2. A fact's shape, and no surface.
2. The encoder, J in the target, about 60 lines, and `DialogBoxIndirectParamA` the target's own, as GlobalAlloc's agreed to be.
3. A buffer's length known where a table's text is encoded: `len(utf8_encode(s))` on windows32 is bounded at 2^31 − 8 and one more passes it. A bound on a title's length, or the encoder's two passes.

## 5. Questions

1. **A, B, or D?** Recommended **B over A**: A is the value, B its library, and both are today's language. D when formers are taken up.
2. **Where it lives.** It is no function of a header, so `windows/dialog` with `box`, as `windows/lent` has what a message lends. Or `winuser.DialogBox`, the name of the macro it stands for. Recommended the first.
3. **A font**, `font ∈ Option(record { size ∈ 1..72, face ∈ String })`, or none until a program wants one? Without one, Windows draws in its 1990s font, as TinyRetroPad does. Recommended: with it, since `style`'s claim
   is stated by it.
4. **The table of records' fields (§4.1) first, as a step of its own?** It is a correct program refused whatever the dialog is. Recommended yes.

## 6. Decided

hamza (2026-12-07): "B, with both recommendations". The surface is B over A: `dialog.box(record { title, cx, cy, items, … },
owner, proc)`, its controls records made by the library's functions (`dialog.number`, `dialog.default`, …) or written whole
where the library names no style; the module `windows/dialog`; `font ∈ Option(record { size ∈ 1..72, face ∈ String })`, the
encoder setting DS_SETFONT exactly where a font is given. `DialogBoxIndirectParamA` becomes the target's own. §4.1's two
findings, 233 and 225, no longer refuse under the evaluator (2026-12-07: a table of records with a String field read by its
elements, and each field's set kept, both compile and run on Go and windows), so nothing in the language waits: what is left
is the encoder in J (§4.2) and the title's length (§4.3). D waits for formers.
