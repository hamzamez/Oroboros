# 0295 — A text that grows in a loop is written in place

Date: 2026-12-25
Status: Accepted (hamza, 2026-12-25: "yes", to the compiler adding at the end in place, Go first, then Windows). Built on Go and on Windows.

## Context

`loop i = 0, s = "" { i == n -> s; else -> again(i + 1, s ++ x) }` is what everybody writes first. A text is a value, so each `++` made a new one: on Go n rounds copied n² letters, 10 GB for a text of 200 KB ([concat](../../gauntlet/results/concat-2026-12-25.md)). A good Go programmer writes a `strings.Builder` there. [0119](0119-a-store-owes-its-tables-domain.md) named the missing piece, "a fold that writes in place".

## Decision

1. **A target may state a text that grows**, B, by three operations: `text-grow` : () → B, `concat!` : B × Σ\* → B, and `text-grown` : B → Σ\*, with text(text-grow()) = "" and text(concat!(b, x)) = text(b) ++ x. `concat!` writes at the end of b and hands b back. Go's was its `strings.Builder`, and since 2026-12-31 is a `[]byte` that is appended to, read as a Builder reads its own.
   A target may state a fourth, `concat-char!` : B × scalar → B, with text(concat-char!(b, c)) = text(b) ++ string_of(c): a character made only to be added is written at the end and no text of it made ([fourtimes](../../gauntlet/results/fourtimes-2026-12-31.md)).
2. **The compiler chooses it**, where the types are final (`ir/growtext.go`), and the choice is in the IR's text. The versions of a loop's text are the loop's variable, each `++` onto the current one, and what an `if` or a loop within hands on of it. Every statement reads the version current where it stands or none, each jump hands on the current one, and the way out of the loop reads the text. Anything else is refused and copied as before.
3. **The versions are one object**, so a printer writes one variable: φ(x, x) = x (`ir/plan/grown.go`).
4. **b ++ (x ++ y) = (b ++ x) ++ y**: a text made only to be added is not made, and each of its parts is written.

5. **On Windows B is a text**, and `concat!` a term over the layer's operations that takes b and answers its successor, as a map's growth is (ADR 0215). **The room of a text is a function of its length**: b bytes lie in a region of 2^⌈log₂ b⌉ bytes at least, 64 or more. The term
   asks for that power (since 2026-12-31; it took the heap's classes for it up to a mebibyte before). So nothing is carried beside the text, `text-grown` is the identity, and the text is given back as any other: `HeapFree` takes a whole block whatever the length says. With room for both, x is written after b; else b is moved, and its region given back.

Nothing of the language changes, and no program can tell but by its speed.

## Why not

- **A `join` in the library alone.** It mends no program that does not call it, and covers no loop that reads its text, ends by what it reads, or has an effect. It comes beside this, for a table of texts already there.
- **Measure first, then make it once.** The pieces are then computed twice or kept in a table. It is 3 to 5 times faster with pieces of 200 letters, and the same with short ones.
- **Reading an old version while the text grows.** The law allows it on Go, since an old version is a prefix that later writes leave alone. None of the 51 texts found in the corpus is read so. It would ask that the text be read where the version is made and not where it is used, and it is false on Windows, whose length lies in the text.
- **The piece on the left**, `x ++ s`, by filling a storage from its end. Those of the corpus are a numeral's digits, at most twenty.
- **The capacity as a second variable of the loop**, on Windows, which this decision had planned. It is a word to carry through every jump, and it says what the length says already.
- **The empty text as a literal until the first letter**, on Windows, which would spare a loop of no rounds its one region, some 25 ns. The passes that give storage back would have to know a text that owns none.
- **A rule of Go's printer.** The IR's text is the printers' whole input ([0038](0038-the-irs-text-is-read-not-written.md)), and Windows needs the same analysis.

## Consequences

- 10,000 rounds of four letters: 83 ms → 0.07 ms, a builder by hand 0.07; at two rounds 44 → 16 ns, at one 23 → 18, at none 1.4 → 1.6. No size timed is slower by more than the machine's noise.
- One long piece added once is copied, where `"" + x` was not.
- The text holds the room its storage had left, up to its own length, for as long as it lives.
- Two faults: an old version taken (`PlantTextOldTaken`) and a text's parts written the second first (`PlantTextPartsSwapped`), each a wrong text that `cmd/build/growtext_test.go` sees against Windows.
