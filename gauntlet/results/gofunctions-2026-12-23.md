# Functions in Go's text: measured, and Go does not join

Step: plan item 1's "functions printed on every target where the compiler chooses" ([modular-research](../../docs/modular-research.md) §6.1). What was decided: a target joins when its printer writes functions **and its timings hold**. The printer
is thirty lines; the timings do not hold, so nothing is built and Go keeps its copies.

## What was tried

[ADR 0214](../../docs/decisions/0214-legality-per-instance-representation-per-shape.md)'s choice opened for Go in a scratch build: a definition called more than once with arguments of one shape is staged once as a function at the hull of its calls' facts, its call a Go call. Of the corpus' 388 programs, 43 keep a function, 62 in all. Every one of the 43 passes `go vet`.

## What it gives

| measured | copied | called |
|---|---|---|
| text of the 43 programs | 165 kB | 187 kB |
| the same without two whose tables are then data | 157 kB | 149 kB, 5% less |
| compiling `jsonfmt` | 399 ms | 500 |
| `freq` | 2,461 ms | 2,975 |
| `weblog` | 4.77 s | 5.85 |

| running, ns, median of twelve | copied | called | |
|---|---|---|---|
| `callbacks/caesar` | 1,902 | 1,917 | 1.01 |
| `callbacks/prefix` | 4,131 | 4,136 | 1.00 |
| `hash/crc32` | 13,662 | 13,760 | 1.01 |
| `hash/random` | 2,547,041 | 2,549,906 | 1.00 |
| `map/twosum` | 4,061 | 4,024 | 0.99 |
| `num/heron` | 3,839 | 3,841 | 1.00 |
| `logic/linkrev` | 4,311 | 4,308 | 1.00 |
| `callbacks/horner` | 1,247 | 1,300 | 1.04 |
| `table/shoelace` | 771 | 838 | **1.09** |
| `map/collatz` | 1,775 | 3,446 | **1.94** |

Nothing is faster. Compiling is a fifth to a quarter slower where something is kept, since such an entry is staged twice.

## Why it loses

- **A function is decided under the hull of its calls, and answers in a representation of its own.** `collatz`'s `steps` says it answers a `Nat`, so kept it answers a `*big.Int`, and each call converts. Copied, each place knows its count is below 1,000.
- **What staging ran is run by the program.** `case/calendar` is one string computed while compiling, 206 bytes; with `zeller` a function it is 3,038 bytes that compute it. `tokenize`, `tree`, `bsearch`, `leap`, `midpoint` and `magic` the same.
- **The loop seen slower in December's first trial**, 4.02 µs against 3.56, is the first of these: what is known at one call is not known at the hull. It is `horner`'s and `shoelace`'s here.

## Why windows gains and Go does not

On windows the executable is the program's own code, its size is a measure, and LLVM does with a static call what our staging does. On Go the runtime is most of a binary, the reader of the text is the Go compiler, and it neither carries a constant into a function nor chooses its number's type.

## What would reopen it

A Go program whose text is the cost: its size, or `go build`'s time over it. The largest here, `weblog`, keeps two, `plus` and `closing`, and goes from 83 kB of Go to 78. A choice that kept a function only where its hull loses nothing, no representation widened and no call staged away, would answer the first two causes; it would keep fewer still.

## Paid and bought

- **Bought**: an item of the plan closed by a measurement; the owed cause of the slower loop.
- **Paid**: an hour, no code, no text, no refusal changed. **Not measured**: JavaScript and the JVM, whose engines inline by profile; the choice there is the same and what it loses, staging and the narrow type, is ours and not the host's.
