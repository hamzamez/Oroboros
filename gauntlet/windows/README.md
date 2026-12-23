# The gauntlet on windows

The windows target prints LLVM IR ([docs/spec/llvm.md](../../docs/spec/llvm.md)), so its reference
is hand-written C compiled by the same clang at the same `-O2` the target's own build uses
(`emit/target.go`'s `build.bat`). One compiler on both sides measures the language's code
generation, not two compilers'.

- [gauntlet.c](gauntlet.c): the references and the harness. The references are the Go ones
  (`gauntlet/go`), written as a person writes C: a pointer and a length, `int` indices, stack
  arrays where a size is fixed, `malloc` where Go allocates, and `restrict` for the stencil, which C
  can say and the other three hosts cannot. A generated function takes the language's table, a
  pointer to an `i64` length and then the elements.
- `gen_*.ll`: the windows target's code for the gauntlet's programs, listed in
  [regen.txt](../regen.txt), written by `bash gauntlet/regen.sh` and compared by `cmd/check`'s
  gauntlet step like every other host's.
- [bench-build.sh](bench-build.sh): builds `bench.exe` into a directory, with the inputs. Go's
  `math/rand` draws them, so `gauntlet/go/wininputs` writes them with Go's own answers, and every
  case is checked against those answers, bit for bit, before anything is timed.

```bash
bash gauntlet/windows/bench-build.sh OUT
```

```bash
OUT/bench.exe OUT g7-tok-gen
```

Each case runs in its own process, as on the other hosts: a calibration to batches of at least
20 ms, then the median of 9 batches. The process prints its peak working set too. That is the
allocation criterion here, since a table the program does not release grows it with every call.
Every timed function is called through a volatile pointer and is not inlined into the timing loop
(the generated ones live in other objects), so a call costs the same on both sides and no work is
hoisted out of the loop.

**What windows does not run**, and why (gauntlet-2026-11-16): generic's second instantiation needs a
dictionary keyed by strings, which the language's map is since mapstrings-2026-11-30 but generic-win.oro
does not use yet. The report runs since f64text-2026-12-23 (`examples/native/report-win.oro`), its double written by the library. Word
count runs since g4win-2026-12-07, as the language's own map against `wordcount_hand` (`g4-wc-gen`,
`g4-wc-hand`): 12.9× its C at first, 1.32× since mapgrow-2026-12-07 (a map's table grown with its contents, ADR 0215), 1.08× since upsert-2026-12-07
(a read and the insert after it of one key one probe). Generic's tally (`g3-tally-gen`) is timed against
`tally_fields_hand` (`g3-tally-hand`), the same algorithm in C (hamza, 2026-12-07: "same algorithms are compared"): the
words first, as Go's reference makes them with `strings.Fields`, then the same table over them. 1.25× since upsert-2026-12-07 and 0.98–0.99× since zerofill-2026-12-07 (its table of words no longer filled with the
zeros it held);
against the one-pass `wordcount_hand`, which counts without the table of words, it was 4.30× at first and 1.72× then.

The MASM files beside these (`sieve.asm`, `bigarith.asm`, `karatsuba.asm`) are earlier
references, each with its own `build-*.bat`.
