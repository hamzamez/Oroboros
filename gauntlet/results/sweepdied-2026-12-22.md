# A compile that died was read as a refusal, and remembered: 2026-12-22

The sweep ran beside the eight workers declaring Go's library, and the page file filled (`errno=1455`). Eighteen compiles were killed by Go's runtime. The check said *now REFUSED* of each, consecutive in the order of the sweep and with nothing else in common, and its memo kept
them: a later sweep of the same tree would have said so again with the memory free.

**A verdict is an answer.** The compiler ends with 0, compiled, or 1, refused. Anything else, or a compiler that did not start, is none (`cmd/check/emission.go`, `died`). Such a compile is asked again, alone, when the others are done; the summary says how many; one that
dies twice says so in its text; and the memo keeps neither.

`TestACompileThatDiedIsNoRefusal`: a stub that ends with 1, one with 2, and none at all. `PlantDiedIsRefused`.

The sweep run again with two of the workers' three places held: 893 emitted, 375 refused, as before.

## Paid and bought

- **Compiler, language, emitted text, refusals**: none changed. **The check**: about 30 lines. **Its time**: one more compile for each that died, none otherwise.
- The other steps that start the compiler (the gauntlet's, the book's, the tests) say a death as a failure, and keep no memo of it.
