# Accepted emission changes

Every change to the baseline in this directory, with its reason. Written by `go run ./cmd/check -accept`; the rule is in [README.md](README.md).

## 2026-09-15 — on bdb92a9, with uncommitted changes

**Reason:** initial baseline: the first run of cmd/check, taken at bdb92a9 plus cmd/check itself; no compiler change

456 runs: 194 emitted, 262 refused; 2307 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling pass.

The initial baseline.

## 2026-09-15 — on 9a8a590, with uncommitted changes

**Reason:** loader (target half): 194 emitted files byte-identical, proof counts identical (2307/2413 ops, 345/382 loops); only change is the refusal text for a provides file given to gen as a target, 'expected (target NAME ...)' -> 'a target file begins with (target NAME ...)'. Same refusal, same inputs. Tooling passed in the previous full run of this tree.

456 runs: 194 emitted, 262 refused; 2307 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling skip.

18 change(s):

- compiler output changed — `lib/io/go.oro go`
- compiler output changed — `lib/io/go.oro java`
- compiler output changed — `lib/io/go.oro js`
- compiler output changed — `lib/io/java.oro go`
- compiler output changed — `lib/io/java.oro java`
- compiler output changed — `lib/io/java.oro js`
- compiler output changed — `lib/io/js.oro go`
- compiler output changed — `lib/io/js.oro java`
- compiler output changed — `lib/io/js.oro js`
- compiler output changed — `lib/os/go.oro go`
- compiler output changed — `lib/os/go.oro java`
- compiler output changed — `lib/os/go.oro js`
- compiler output changed — `lib/os/java.oro go`
- compiler output changed — `lib/os/java.oro java`
- compiler output changed — `lib/os/java.oro js`
- compiler output changed — `lib/os/js.oro go`
- compiler output changed — `lib/os/js.oro java`
- compiler output changed — `lib/os/js.oro js`

## 2026-09-15 — on 2bfb4eb, with uncommitted changes

**Reason:** lang facts: an unproven obligation in tally now names the fact it knows, len-nonneg, where it said 'known: nothing'; emitted text and proof counts identical

456 runs: 194 emitted, 262 refused; 2307 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- compiler output changed — `examples/tally/tally.oro go`
- compiler output changed — `examples/tally/tally.oro java`
- compiler output changed — `examples/tally/tally.oro js`

## 2026-09-15 — on 1f0641e, with uncommitted changes

**Reason:** facts F9: the induced mask transfer is tighter than the hand-written andI (it meets and-left), so a windows limb table in render.oro narrows to one byte; HEAD's andI reproduces the baseline exactly, and the differential case prints 25! and 30! correctly from the byte table

456 runs: 194 emitted, 262 refused; 2307 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/big/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-09-16 — on 644b6aa, with uncommitted changes

**Reason:** D_T: tally is ONE program on two hosts (step 5). tally-go.oro and tally-java.oro are gone, replaced by (provides TARGET tally/host ...) fragments beside the program; the emitted Go is byte-identical to the old entry's. And a fragment-only file is refused by what it is rather than by the first name inside it, which is the six lib/{io,os} messages.

456 runs: 194 emitted, 262 refused; 2307 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling pass.

25 change(s):

- new source — `examples/tally/host-go.oro go`
- new source — `examples/tally/host-go.oro java`
- new source — `examples/tally/host-go.oro js`
- new source — `examples/tally/host-go.oro windows`
- new source — `examples/tally/host-java.oro go`
- new source — `examples/tally/host-java.oro java`
- new source — `examples/tally/host-java.oro js`
- new source — `examples/tally/host-java.oro windows`
- source removed — `examples/tally/tally-go.oro go`
- source removed — `examples/tally/tally-go.oro java`
- source removed — `examples/tally/tally-go.oro js`
- source removed — `examples/tally/tally-go.oro windows`
- source removed — `examples/tally/tally-java.oro go`
- source removed — `examples/tally/tally-java.oro java`
- source removed — `examples/tally/tally-java.oro js`
- source removed — `examples/tally/tally-java.oro windows`
- compiler output changed — `examples/tally/tally.oro go`
- compiler output changed — `examples/tally/tally.oro java`
- compiler output changed — `examples/tally/tally.oro js`
- compiler output changed — `lib/io/go.oro windows`
- compiler output changed — `lib/io/java.oro windows`
- compiler output changed — `lib/io/js.oro windows`
- compiler output changed — `lib/os/go.oro windows`
- compiler output changed — `lib/os/java.oro windows`
- compiler output changed — `lib/os/js.oro windows`

## 2026-09-16 — on bffdcf9, with uncommitted changes

**Reason:** tally.oro spelled with h.* directly now that the comparator's index is proven: the only change is which unbound name the js refusal reports first.

456 runs: 194 emitted, 262 refused; 2307 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling skip.

1 change(s):

- compiler output changed — `examples/tally/tally.oro js`

## 2026-09-16 — on 99c0549, with uncommitted changes

**Reason:** A let or conditional index is now PROVEN through the branch join where every branch is in range: propagated notes 298 -> 105 (freq 80->21 on three hosts, tokenize 10->0, kara/core 6->0). Emitted code byte-identical, no refusal changed; a failed attempt leaves the note exactly as before.

456 runs: 194 emitted, 262 refused; 2307 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- compiler output changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro js`
- compiler output changed — `examples/json/tokenize.oro go`
- compiler output changed — `examples/kara/core.oro go`

## 2026-09-16 — on 4bdfb41, with uncommitted changes

**Reason:** Goals split on nested conditionals (case-of-case in the logic): propagated notes 105 -> 53, tree.oro 40 -> 0, freq dt 4 -> 0 on three hosts. Emitted code byte-identical, no refusal changed.

456 runs: 194 emitted, 262 refused; 2307 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- compiler output changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro js`
- compiler output changed — `examples/json/tree.oro go`

## 2026-09-16 — on 80386e1, with uncommitted changes

**Reason:** Loop invariants over templates, result summaries, loops and conditionals named inside goals and guards, and Fourier-Motzkin entailment: propagated notes 53 -> 2 (freq 17 -> 0 on three hosts). Emitted code byte-identical, no refusal changed; farkas checked against enumeration.

456 runs: 194 emitted, 262 refused; 2307 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- compiler output changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro js`

## 2026-09-16 — on 87d5d37, with uncommitted changes

**Reason:** Array smashing (smashfd-2026-09-16): a table's contents are an abstract cell, and the copy-closed joint invariant and bounded-increment theorem narrow it. Limb library: a limb is proven non-negative, so the carry split is a shift and a mask (2.2x faster, identical limbs). freq/tally: value clamps deleted, output identical on go/js/java and against tally's hand-written oracle. tree: 525/525 operations proven, so its checked additions become plain ones. Other diffs are fresh-name renumbering only.

456 runs: 194 emitted, 262 refused; 2361 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling pass.

29 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- compiler output changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/limbs.oro go`
- compiler output changed — `examples/big/limbs.oro go`
- emitted text changed — `examples/big/limbs.oro java`
- compiler output changed — `examples/big/limbs.oro java`
- compiler output changed — `examples/big/limbs.oro js`
- emitted text changed — `examples/big/limbs.oro windows`
- compiler output changed — `examples/big/limbs.oro windows`
- compiler output changed — `examples/big/render.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro js`
- emitted text changed — `examples/json/tree.oro go`
- compiler output changed — `examples/json/tree.oro go`
- compiler output changed — `examples/kara/core.oro go`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro js`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro windows`

## 2026-09-17 — on 87d5d37, with uncommitted changes

**Reason:** tree.oro builds without -checked: all 525 operations proven by array smashing, so no checked arithmetic was being selected; the diff is fresh-name renumbering only.

456 runs: 194 emitted, 262 refused; 2361 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling skip.

1 change(s):

- emitted text changed — `examples/json/tree.oro go`

## 2026-09-17 — on 947761c, with uncommitted changes

**Reason:** tree.oro: its six node-index clamps are deleted, proven by facts about one component of a strided table (compfacts-2026-09-17); answers identical to the clamped form on every document size, 1.06x of hand-written unclamped Go and faster than the clamped emission it replaces.

456 runs: 194 emitted, 262 refused; 2361 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling skip.

1 change(s):

- emitted text changed — `examples/json/tree.oro go`

## 2026-09-19 — on ef27603, with uncommitted changes

**Reason:** A literal table's element type is the JOIN of its elements' exact ranges, and at a boundary the DECLARED element decides (docs/literal-elements.md). The two JSON example programs' documents become []byte on Go, with int() on each read, which is what a narrowed buffer already emits; nothing else moves, and windows and JavaScript are untouched by design. Benchmarked: BenchmarkTreeGen 4747 -> 4688 ns median of five at 20000x, 1.3% and inside the noise floor, with TestTree still agreeing with both hand-written implementations. The declared-parameter path was already narrow, which is why the differential twins do not move.

456 runs: 194 emitted, 262 refused; 2361 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/json/tokenize.oro go`
- emitted text changed — `examples/json/tree.oro go`

## 2026-09-20 — on 569cafb, with uncommitted changes

**Reason:** a refusal names the host's own module path: java/java-util-regex/Matcher.find becomes java/java/util/regex/Matcher.find (ADR 0025, modpath-2026-09-20). The text is the only change; no program's code moved.

456 runs: 194 emitted, 262 refused; 2361 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling skip.

1 change(s):

- compiler output changed — `examples/tally/tally.oro java`

## 2026-09-21 — on c1d6a0b, with uncommitted changes

**Reason:** the initial compile-time baseline: CPU time of every gen process in the emission sweep, the minimum of two sweeps (compiletime-2026-09-21). Emission itself is unchanged.

456 runs: 194 emitted, 262 refused; 2361 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling skip.


The initial compile-time baseline, the minimum of two sweeps.

## 2026-09-22 — on a9d5df6, with uncommitted changes

**Reason:** ADR 0026: legality is per target. Refusal texts name the target's word instead of the portable window; two new differential cases (word-wide, word-wide-native) witness a result in (2^53, 2^63] that was refused on every target and is now a word on Go, the JVM and windows and a BigInt on JS. No compile changed legality; proof counts unchanged.

464 runs: 201 emitted, 263 refused; 2361 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling skip.

17 change(s):

- compiler output changed — `examples/big/fact.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/power.oro windows`
- compiler output changed — `examples/int/collatz.oro go`
- compiler output changed — `examples/int/fib.oro go`
- compiler output changed — `examples/int/power.oro go`
- compiler output changed — `examples/kara/core.oro go`
- compiler output changed — `examples/match/runs.oro go`
- new source — `gauntlet/differential/cases/word-wide-native.oro go`
- new source — `gauntlet/differential/cases/word-wide-native.oro java`
- new source — `gauntlet/differential/cases/word-wide-native.oro js`
- new source — `gauntlet/differential/cases/word-wide-native.oro windows`
- new source — `gauntlet/differential/cases/word-wide.oro go`
- new source — `gauntlet/differential/cases/word-wide.oro java`
- new source — `gauntlet/differential/cases/word-wide.oro js`
- new source — `gauntlet/differential/cases/word-wide.oro windows`

## 2026-09-22 — on 3d5ae83, with uncommitted changes

**Reason:** ADR 0026 (10): Go realizes U = [0, 2^64-1] natively as uint64. Refusal texts on Go name both word realizations; two new differential cases (u64-digits: a declared u64 walked to its digits; u64-square: a product computed into U with nothing declared wide) run natively on Go and are skipped elsewhere until the JVM, windows and JS rungs exist.

472 runs: 209 emitted, 263 refused; 2361 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling skip.

13 change(s):

- compiler output changed — `examples/int/collatz.oro go`
- compiler output changed — `examples/int/fib.oro go`
- compiler output changed — `examples/int/power.oro go`
- compiler output changed — `examples/kara/core.oro go`
- compiler output changed — `examples/match/runs.oro go`
- new source — `gauntlet/differential/cases/u64-digits.oro go`
- new source — `gauntlet/differential/cases/u64-digits.oro java`
- new source — `gauntlet/differential/cases/u64-digits.oro js`
- new source — `gauntlet/differential/cases/u64-digits.oro windows`
- new source — `gauntlet/differential/cases/u64-square.oro go`
- new source — `gauntlet/differential/cases/u64-square.oro java`
- new source — `gauntlet/differential/cases/u64-square.oro js`
- new source — `gauntlet/differential/cases/u64-square.oro windows`

## 2026-09-23 — on 4ece268, with uncommitted changes

**Reason:** The refiner's memos (tokenize-compile-2026-09-23): the tokeniser compiles 1.78x faster serially, 1.48x in the sweep, below the rule's 1.5; re-recorded deliberately so a regression back to the old cost is caught. Emission is byte-identical.

472 runs: 209 emitted, 263 refused; 2361 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling skip.


The compile-time baseline RE-RECORDED (-retime), the minimum of two sweeps — compile time 1.00x the baseline (median of 12 compiles over 300 ms); 1 compile(s) FASTER than the baseline — -accept records them, so a regression back to the old time is caught.

1 compile(s) recorded FASTER:

- `examples/json/tokenize.oro go` 1593 → 781 ms, 0.49x

## 2026-09-23 — on d37875e, with uncommitted changes

**Reason:** The unsigned word's value check committed as a differential case (u64-values: 16,000 values across the 2^63 boundary against a math/big reference), Go only until the other targets' rungs exist.

476 runs: 213 emitted, 263 refused; 2361 of 2413 integer operations bounded, 345 of 382 loops proven. compiler pass, differential pass, tooling skip.

4 change(s):

- new source — `gauntlet/differential/cases/u64-values.oro go`
- new source — `gauntlet/differential/cases/u64-values.oro java`
- new source — `gauntlet/differential/cases/u64-values.oro js`
- new source — `gauntlet/differential/cases/u64-values.oro windows`

## 2026-09-23 — on 22f6cdc, with uncommitted changes

**Reason:** num/u128, its factorial program and differential case: new sources; the n-ary let changes no existing emission (u128-2026-09-23)

488 runs: 215 emitted, 273 refused; 2367 of 2419 integer operations bounded, 347 of 385 loops proven. compiler pass, differential pass, tooling skip.

12 change(s):

- new source — `examples/u128/factorials.oro go`
- new source — `examples/u128/factorials.oro java`
- new source — `examples/u128/factorials.oro js`
- new source — `examples/u128/factorials.oro windows`
- new source — `gauntlet/differential/cases/u128-fact.oro go`
- new source — `gauntlet/differential/cases/u128-fact.oro java`
- new source — `gauntlet/differential/cases/u128-fact.oro js`
- new source — `gauntlet/differential/cases/u128-fact.oro windows`
- new source — `lib/num/u128.oro go`
- new source — `lib/num/u128.oro java`
- new source — `lib/num/u128.oro js`
- new source — `lib/num/u128.oro windows`

## 2026-09-23 — on 22f6cdc, with uncommitted changes

**Reason:** u128 round: the remainder is an atom (Div64 under % now proven; factorials' note gone); a loop that shadows a parameter restores it (examples/match/runs now proven and emitted, its answers checked against Python); num/u128 declares its tuple results; u128-ops is a new case

492 runs: 217 emitted, 275 refused; 2368 of 2419 integer operations bounded, 348 of 385 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- now emits — `examples/match/runs.oro go`
- emitted text changed — `examples/u128/factorials.oro go`
- compiler output changed — `examples/u128/factorials.oro go`
- new source — `gauntlet/differential/cases/u128-ops.oro go`
- new source — `gauntlet/differential/cases/u128-ops.oro java`
- new source — `gauntlet/differential/cases/u128-ops.oro js`
- new source — `gauntlet/differential/cases/u128-ops.oro windows`
- compiler output changed — `lib/num/u128.oro go`

## 2026-09-24 — on d12817c, with uncommitted changes

**Reason:** ADR 0027: a host call's continuation is a tail position. factorials' step binds mulw once (2 Mul64 + 1 Add64, was 6 + 3); lib/num/u128.oro compiles on its own (add/mulw/divw return from inside Add64/Mul64/Div64 continuations); read-loop is a new case on go/js/java. No existing emission moved.

496 runs: 221 emitted, 275 refused; 2368 of 2419 integer operations bounded, 349 of 387 loops proven. compiler pass, differential pass, tooling skip.

7 change(s):

- emitted text changed — `examples/u128/factorials.oro go`
- compiler output changed — `examples/u128/factorials.oro go`
- new source — `gauntlet/differential/cases/read-loop.oro go`
- new source — `gauntlet/differential/cases/read-loop.oro java`
- new source — `gauntlet/differential/cases/read-loop.oro js`
- new source — `gauntlet/differential/cases/read-loop.oro windows`
- now emits — `lib/num/u128.oro go`

## 2026-09-24 — on 0d37fbf, with uncommitted changes

**Reason:** ADR 0028: a definition's parameter ranges and where are obligations at its calls. win/fmt print-int made total (its stale where, 0<=n<2^53, was unprovable at every harness print, and a negative printed a blank line); sieve-win-bench runtime unchanged (median 90 ms vs 90 over 10 runs). render.oro's exported run declares (int 0 15), fact's domain, so (+ 25 n) is proven and loses its checked wrapper.

496 runs: 221 emitted, 275 refused; 2387 of 2434 integer operations bounded, 349 of 387 loops proven. compiler pass, differential pass, tooling skip.

17 change(s):

- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/sieve-win-bench.oro windows`
- compiler output changed — `examples/native/sieve-win-bench.oro windows`
- emitted text changed — `examples/native/sieve-win.oro windows`
- compiler output changed — `examples/native/sieve-win.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro go`
- compiler output changed — `gauntlet/differential/cases/render.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro java`
- compiler output changed — `gauntlet/differential/cases/render.oro java`
- compiler output changed — `gauntlet/differential/cases/render.oro js`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `lib/win/fmt.oro windows`
- compiler output changed — `lib/win/fmt.oro windows`

## 2026-09-24 — on 904e958, with uncommitted changes

**Reason:** ADR 0029: above the word the enforced set has a sign — big-fit tests it on Go and Java ([0, 2^k)), big-fit-signed for a signed range; two new differential cases (big-sign, big-negmid). Each change is only the sign test; bounded 200! 1.03x Go, 1.01x Java, within noise

504 runs: 227 emitted, 277 refused; 2387 of 2434 integer operations bounded, 349 of 387 loops proven. compiler pass, differential pass, tooling skip.

18 change(s):

- emitted text changed — `examples/big/fact-limbs.oro go`
- emitted text changed — `examples/big/fact-limbs.oro java`
- emitted text changed — `examples/big/render.oro go`
- emitted text changed — `examples/big/render.oro java`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro go`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro java`
- new source — `gauntlet/differential/cases/big-negmid.oro go`
- new source — `gauntlet/differential/cases/big-negmid.oro java`
- new source — `gauntlet/differential/cases/big-negmid.oro js`
- new source — `gauntlet/differential/cases/big-negmid.oro windows`
- new source — `gauntlet/differential/cases/big-sign.oro go`
- new source — `gauntlet/differential/cases/big-sign.oro java`
- new source — `gauntlet/differential/cases/big-sign.oro js`
- new source — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro java`
- emitted text changed — `gauntlet/differential/cases/render.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro java`

## 2026-09-24 — on 9eb6e11, with uncommitted changes

**Reason:** matchguard: a guard's narrowing no longer counts what the condition already counted — 380 operations and 6 loops were counted more than once; unproven unchanged (47 and 38). Emission byte-identical. Also connective narrowing, the trip-count meet (a false proof closed), separated-interval arcs, dead back edges

504 runs: 227 emitted, 277 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling skip.

21 change(s):

- compiler output changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro js`
- compiler output changed — `examples/io/jsonfmt.oro go`
- compiler output changed — `examples/io/jsonfmt.oro java`
- compiler output changed — `examples/io/jsonfmt.oro js`
- compiler output changed — `examples/json/tokenize.oro go`
- compiler output changed — `examples/json/tree.oro go`
- compiler output changed — `examples/native/sieve-go-threaded.oro go`
- compiler output changed — `examples/native/sieve-go.oro go`
- compiler output changed — `examples/native/sieve-java.oro java`
- compiler output changed — `examples/native/sieve-win.oro windows`
- compiler output changed — `examples/native/smooth-go.oro go`
- compiler output changed — `examples/native/smooth-java.oro java`
- compiler output changed — `examples/table/sieve.oro go`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro go`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro java`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro js`
- compiler output changed — `gauntlet/differential/cases/render.oro go`
- compiler output changed — `gauntlet/differential/cases/render.oro java`
- compiler output changed — `gauntlet/differential/cases/render.oro js`

## 2026-09-24 — on e2226b6, with uncommitted changes

**Reason:** ADR 0030: the portable os.text-of is d (maximal-subpart substitution) on Go and Java, and os.Args decodes by d on Go; each changed file differs only by the decoder template. New differential case text-of

508 runs: 230 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/wc.oro go`
- new source — `gauntlet/differential/cases/text-of.oro go`
- new source — `gauntlet/differential/cases/text-of.oro java`
- new source — `gauntlet/differential/cases/text-of.oro js`
- new source — `gauntlet/differential/cases/text-of.oro windows`

## 2026-09-25 — on 9b3a94e, with uncommitted changes

**Reason:** ADR 0031 built: tree.oro's parser returns (tuple nodes nn ok) instead of writing count and ok into node 0's slots; proofs identical (99/99, 416/416); TreeGen at 1.04x hand-written, the 3-4% against the old emission shown to be code layout (prodresult-2026-09-25 §5). Three new differential cases (prod-count, prod-loop, prod-two).

520 runs: 242 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling pass.

13 change(s):

- emitted text changed — `examples/json/tree.oro go`
- new source — `gauntlet/differential/cases/prod-count.oro go`
- new source — `gauntlet/differential/cases/prod-count.oro java`
- new source — `gauntlet/differential/cases/prod-count.oro js`
- new source — `gauntlet/differential/cases/prod-count.oro windows`
- new source — `gauntlet/differential/cases/prod-loop.oro go`
- new source — `gauntlet/differential/cases/prod-loop.oro java`
- new source — `gauntlet/differential/cases/prod-loop.oro js`
- new source — `gauntlet/differential/cases/prod-loop.oro windows`
- new source — `gauntlet/differential/cases/prod-two.oro go`
- new source — `gauntlet/differential/cases/prod-two.oro java`
- new source — `gauntlet/differential/cases/prod-two.oro js`
- new source — `gauntlet/differential/cases/prod-two.oro windows`

## 2026-09-25 — on f208c97, with uncommitted changes

**Reason:** refinements.md §3a: an undischarged obligation refuses the program. smooth-js on js loses its two 'refinement propagated' notes (js./ with 3.0 is decided by evaluating the closed comparison); emission otherwise byte-identical. Differential map cases on windows use a guarded read (wm-at); math-bits' Div64 guard matched by relation (opaqueKey).

520 runs: 242 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- compiler output changed — `examples/native/smooth-js.oro js`

## 2026-09-25 — on 3cc5ab5, with uncommitted changes

**Reason:** ADR 0032 step 2: the Go backend is the IR's printer (ir/golang). Every Go output is re-printed from IR_P; the differential suite (44 cases, four targets) and the gauntlet (parity within 2% of the term backend, irstep2-2026-09-25) pass, all 78 Go programs compile, and two refusals keep their outcome with the IR's message.

520 runs: 242 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling skip.

45 change(s):

- emitted text changed — `examples/big/fact-limbs.oro go`
- emitted text changed — `examples/big/fact.oro go`
- emitted text changed — `examples/big/fib.oro go`
- emitted text changed — `examples/big/limbs.oro go`
- emitted text changed — `examples/big/pair.oro go`
- emitted text changed — `examples/big/power.oro go`
- emitted text changed — `examples/big/render.oro go`
- emitted text changed — `examples/hello.oro go`
- emitted text changed — `examples/int/digit-sum.oro go`
- emitted text changed — `examples/int/gcd.oro go`
- emitted text changed — `examples/int/sum-range.oro go`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/wc.oro go`
- emitted text changed — `examples/json/tokenize.oro go`
- emitted text changed — `examples/json/tree.oro go`
- emitted text changed — `examples/kara/workspace.oro go`
- emitted text changed — `examples/map/dynamic.oro go`
- emitted text changed — `examples/match/runs.oro go`
- emitted text changed — `examples/native/centroid-go.oro go`
- emitted text changed — `examples/native/divmod-go.oro go`
- emitted text changed — `examples/native/dot-go.oro go`
- emitted text changed — `examples/native/generic-go.oro go`
- emitted text changed — `examples/native/report-go.oro go`
- emitted text changed — `examples/native/search-go.oro go`
- emitted text changed — `examples/native/shortcircuit-go.oro go`
- emitted text changed — `examples/native/sieve-go-threaded.oro go`
- emitted text changed — `examples/native/sieve-go.oro go`
- emitted text changed — `examples/native/smooth-go.oro go`
- emitted text changed — `examples/native/wordcount-go.oro go`
- emitted text changed — `examples/sum/parse.oro go`
- emitted text changed — `examples/table/alloc.oro go`
- emitted text changed — `examples/table/dot.oro go`
- emitted text changed — `examples/table/sieve.oro go`
- emitted text changed — `examples/u128/factorials.oro go`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro go`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro go`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro go`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro go`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro go`
- compiler output changed — `gauntlet/differential/cases/string-escapes.oro go`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro go`
- emitted text changed — `lib/num/u128.oro go`

## 2026-09-25 — on ee834bb, with uncommitted changes

**Reason:** alloc of a non-rule table is the table of its contents (tables.md §2): the new differential case alloc-copies on four targets; every existing program byte-identical

524 runs: 246 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling skip.

4 change(s):

- new source — `gauntlet/differential/cases/alloc-copies.oro go`
- new source — `gauntlet/differential/cases/alloc-copies.oro java`
- new source — `gauntlet/differential/cases/alloc-copies.oro js`
- new source — `gauntlet/differential/cases/alloc-copies.oro windows`

## 2026-09-25 — on 44dd368, with uncommitted changes

**Reason:** ADR 0032 step 3: the JavaScript backend is the IR's printer (ir/js) on the shared plan (ir/plan). 28 JavaScript outputs re-printed; Go, Java and x86 byte-identical; no outcome changed; differential suite passes; JS gauntlet within 0.94-1.01x of the term backend (irstep3-2026-09-25).

524 runs: 246 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling skip.

28 change(s):

- emitted text changed — `examples/big/fact-limbs.oro js`
- emitted text changed — `examples/big/fact.oro js`
- emitted text changed — `examples/big/fib.oro js`
- emitted text changed — `examples/big/limbs.oro js`
- emitted text changed — `examples/big/pair.oro js`
- emitted text changed — `examples/big/power.oro js`
- emitted text changed — `examples/big/render.oro js`
- emitted text changed — `examples/io/freq.oro js`
- emitted text changed — `examples/io/jsonfmt.oro js`
- emitted text changed — `examples/io/wc.oro js`
- emitted text changed — `examples/kara/workspace.oro js`
- emitted text changed — `examples/native/centroid-js.oro js`
- emitted text changed — `examples/native/dot-js.oro js`
- emitted text changed — `examples/native/generic-js.oro js`
- emitted text changed — `examples/native/report-js.oro js`
- emitted text changed — `examples/native/search-js.oro js`
- emitted text changed — `examples/native/sieve-js.oro js`
- emitted text changed — `examples/native/smooth-js.oro js`
- emitted text changed — `examples/native/wordcount-js.oro js`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro js`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro js`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro js`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro js`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro js`
- emitted text changed — `gauntlet/differential/cases/render.oro js`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro js`
- emitted text changed — `gauntlet/differential/cases/string-escapes.oro js`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro js`

## 2026-09-25 — on 5380b77, with uncommitted changes

**Reason:** IR step 3, Java: the Java backend is the IR's printer (ir/java, irstep3java-2026-09-25). Every Java output re-printed; no outcome or proof count changed; two refusals reworded by the IR's untyped-parameter message; narrow-from-wide added (the Java term backend answered 705032704 for 5000000000). Java gauntlet 0.94-1.01x the term backend, JSON tree 0.86x; freq's Java compile 0.41x.

528 runs: 250 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling skip.

33 change(s):

- emitted text changed — `examples/big/fact-limbs.oro java`
- emitted text changed — `examples/big/fact.oro java`
- emitted text changed — `examples/big/fib.oro java`
- emitted text changed — `examples/big/limbs.oro java`
- emitted text changed — `examples/big/pair.oro java`
- emitted text changed — `examples/big/power.oro java`
- emitted text changed — `examples/big/render.oro java`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/kara/workspace.oro java`
- emitted text changed — `examples/native/centroid-java.oro java`
- emitted text changed — `examples/native/divmod-java.oro java`
- emitted text changed — `examples/native/dot-java.oro java`
- emitted text changed — `examples/native/generic-java.oro java`
- emitted text changed — `examples/native/report-java.oro java`
- emitted text changed — `examples/native/search-java.oro java`
- emitted text changed — `examples/native/sieve-java.oro java`
- emitted text changed — `examples/native/smooth-java.oro java`
- emitted text changed — `examples/native/wordcount-java.oro java`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro java`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro java`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro java`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro java`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- new source — `gauntlet/differential/cases/narrow-from-wide.oro go`
- new source — `gauntlet/differential/cases/narrow-from-wide.oro java`
- new source — `gauntlet/differential/cases/narrow-from-wide.oro js`
- new source — `gauntlet/differential/cases/narrow-from-wide.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro java`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro java`
- compiler output changed — `gauntlet/differential/cases/string-escapes.oro java`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro java`

1 compile(s) recorded FASTER:

- `examples/io/freq.oro java` 43984 → 14531 ms, 0.33x

## 2026-09-26 — on 4bc5a46, with uncommitted changes

**Reason:** IR step 3, x86: the x86 backend is the IR's printer (ir/x86, irstep3x86-2026-09-26); places are a colouring of exact live sets (spec 9.6). 16 windows outputs re-printed; no outcome or proof count changed; Go, JS and Java byte-identical. Windows sieve 0.98x hand-written, 1.00x the term backend; hello-win saves two callee-saved pushes.

528 runs: 250 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling skip.

16 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/render.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/sieve-win-bench.oro windows`
- emitted text changed — `examples/native/sieve-win.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro windows`
- emitted text changed — `gauntlet/differential/cases/string-escapes.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/win/fmt.oro windows`

## 2026-09-26 — on b768da0, with uncommitted changes

**Reason:** IR step 4a: the term backends are retired (irstep4a-2026-09-26). 20 outputs re-printed, no outcome or proof count changed: negation (if c false true) is !c on Go, JS and Java (freq, render); x86 orders back-edge updates in place and threads jumps (13 windows outputs). Windows sieve 1.01x hand-written, 1.03x the previous printer, same minimum.

528 runs: 250 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling skip.

20 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/render.oro go`
- emitted text changed — `examples/big/render.oro java`
- emitted text changed — `examples/big/render.oro js`
- emitted text changed — `examples/big/render.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/sieve-win-bench.oro windows`
- emitted text changed — `examples/native/sieve-win.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro java`
- emitted text changed — `gauntlet/differential/cases/render.oro js`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `lib/win/fmt.oro windows`

## 2026-09-26 — on f8c07f2, with uncommitted changes

**Reason:** IR interval domain at parity with the term analysis (irstep4b): Theorem 3 and trip bounds narrow freq's count tables (uint16/short) and tree's worklist (int16), and Java scalars proven in 32 bits become int; differential passes; tree on Go 1.02x hand-written

528 runs: 250 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- emitted text changed — `examples/big/render.oro java`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/json/tree.oro go`
- emitted text changed — `examples/native/sieve-java.oro java`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro java`
- emitted text changed — `gauntlet/differential/cases/render.oro java`

## 2026-09-26 — on 4ab3f4e, with uncommitted changes

**Reason:** IR step 4c: the IR decides legality and modes; its mask/shift laws narrow Java scalars (limbs, power, limb-subdiv) to int, limb-subdiv's limbs to uint32 on Go and render's digits to bytes on windows; refusal lines in source order with source names; no benchmark covers the changed outputs

528 runs: 250 emitted, 278 refused; 2007 of 2054 integer operations bounded, 343 of 381 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- emitted text changed — `examples/big/limbs.oro java`
- emitted text changed — `examples/big/power.oro java`
- compiler output changed — `examples/int/collatz.oro go`
- emitted text changed — `examples/io/freq.oro java`
- compiler output changed — `examples/kara/core.oro go`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

1 compile(s) recorded FASTER:

- `examples/io/jsonfmt.oro go` 625 → 375 ms, 0.60x

## 2026-09-26 — on f4248d7, with uncommitted changes

**Reason:** IR step 4d: termination is proven on the IR (359 of 381 loops, was 343): notes only, no emitted code changed; the JS native loops over promoted js.+ and power.oro's halving exponent are proven; gen no longer runs the term interval analysis

528 runs: 250 emitted, 278 refused; 2007 of 2054 integer operations bounded, 359 of 381 loops proven. compiler pass, differential pass, tooling skip.

11 change(s):

- compiler output changed — `examples/big/power.oro go`
- compiler output changed — `examples/big/power.oro java`
- compiler output changed — `examples/big/power.oro js`
- compiler output changed — `examples/native/centroid-js.oro js`
- compiler output changed — `examples/native/dot-js.oro js`
- compiler output changed — `examples/native/generic-js.oro js`
- compiler output changed — `examples/native/report-js.oro js`
- compiler output changed — `examples/native/search-js.oro js`
- compiler output changed — `examples/native/sieve-js.oro js`
- compiler output changed — `examples/native/smooth-js.oro js`
- compiler output changed — `examples/native/wordcount-js.oro js`

1 compile(s) recorded FASTER:

- `examples/native/sieve-win-bench.oro windows` 781 → 453 ms, 0.58x

## 2026-09-26 — on b13cded, with uncommitted changes

**Reason:** IR step 4e: postconditions, buffer ranges and shifts on the IR's facts; shift-count notes are now the true count of rewritten operations (the term pass counted per fixpoint evaluation); freq on JS takes len >> 1 where the IR proves the length below 2^31; compile time 0.56x

528 runs: 250 emitted, 278 refused; 2007 of 2054 integer operations bounded, 359 of 381 loops proven. compiler pass, differential pass, tooling skip.

17 change(s):

- compiler output changed — `examples/big/fact-limbs.oro windows`
- compiler output changed — `examples/big/limbs.oro go`
- compiler output changed — `examples/big/limbs.oro java`
- compiler output changed — `examples/big/limbs.oro js`
- compiler output changed — `examples/big/limbs.oro windows`
- compiler output changed — `examples/big/render.oro windows`
- compiler output changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro js`
- compiler output changed — `examples/io/freq.oro js`
- compiler output changed — `examples/match/runs.oro go`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro windows`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro js`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro windows`

7 compile(s) recorded FASTER:

- `examples/io/freq.oro go` 24406 → 12937 ms, 0.53x
- `examples/io/freq.oro js` 23000 → 12468 ms, 0.54x
- `examples/io/freq.oro java` 24453 → 13171 ms, 0.54x
- `examples/json/tree.oro go` 2218 → 1000 ms, 0.45x
- `examples/kara/core.oro go` 312 → 46 ms, 0.15x
- `examples/native/sieve-win-bench.oro windows` 406 → 93 ms, 0.23x
- `gauntlet/differential/cases/render.oro windows` 2734 → 703 ms, 0.26x

## 2026-09-26 — on a05b3b7, with uncommitted changes

**Reason:** IR step 4f: the relational difference and Theorem 1 on a difference narrow jsonfmt's output counter to int on Java and tree's node table to uint16 on Go (1.02x hand-written, no slower than before); allocation sizes are now an obligation, proven everywhere in the corpus

528 runs: 250 emitted, 278 refused; 2007 of 2054 integer operations bounded, 359 of 381 loops proven. compiler pass, differential pass, tooling skip.

2 change(s):

- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/json/tree.oro go`

## 2026-09-26 — on 7a41137, with uncommitted changes

**Reason:** IR step 4g: the unsigned word is chosen on the IR (ADR 0033); u128's decimal now declares its halves in U, so its loop runs in uint64 with fewer conversions and a negative half is refused rather than converted by the residue map

528 runs: 250 emitted, 278 refused; 2007 of 2054 integer operations bounded, 359 of 381 loops proven. compiler pass, differential pass, tooling skip.

3 change(s):

- emitted text changed — `examples/u128/factorials.oro go`
- compiler output changed — `examples/u128/factorials.oro go`
- emitted text changed — `lib/num/u128.oro go`

## 2026-09-26 — on 101c6b6, with uncommitted changes

**Reason:** irstep4h: the rung above the word is chosen on the IR (ADR 0034). pair and power take one more bignum destination each on Go (0.92x and 0.89x, allocations 82->45 and 25->15); render's factorial counter is a word, proven by the IR's fact (+3 operations, +3 loops proven); power reports its shifts on JS and Java, emission identical

528 runs: 250 emitted, 278 refused; 2010 of 2057 integer operations bounded, 362 of 381 loops proven. compiler pass, differential pass, tooling skip.

11 change(s):

- emitted text changed — `examples/big/pair.oro go`
- emitted text changed — `examples/big/power.oro go`
- compiler output changed — `examples/big/power.oro go`
- compiler output changed — `examples/big/power.oro java`
- compiler output changed — `examples/big/power.oro js`
- emitted text changed — `gauntlet/differential/cases/render.oro go`
- compiler output changed — `gauntlet/differential/cases/render.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro java`
- compiler output changed — `gauntlet/differential/cases/render.oro java`
- emitted text changed — `gauntlet/differential/cases/render.oro js`
- compiler output changed — `gauntlet/differential/cases/render.oro js`

## 2026-09-27 — on 70085f5, with uncommitted changes

**Reason:** irstep4i: the fixed-limb rung is chosen on the IR and the limb library is inlined as checked instances (ADR 0035). fact-limbs, render and big-limbs are byte-identical on windows; big-divmod moves one prologue add; render's factorial counter is a word, not limbs (-16 operations and -6 loops, all 13 remaining loops proven, 1322 -> 830 lines)

528 runs: 250 emitted, 278 refused; 1994 of 2041 integer operations bounded, 357 of 375 loops proven. compiler pass, differential pass, tooling skip.

3 change(s):

- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro windows`

1 compile(s) recorded FASTER:

- `gauntlet/differential/cases/render.oro windows` 578 → 281 ms, 0.49x

## 2026-09-28 — on d8d7f16, with uncommitted changes

**Reason:** irstep4j: the term interval analysis is deleted; the IR's domain gains a map's cell fact (a read's payload is the hull of the inserted values), which proves map/dynamic's two operations on Go, so its -checked traps become plain operations

528 runs: 250 emitted, 278 refused; 1996 of 2041 integer operations bounded, 357 of 375 loops proven. compiler pass, differential pass, tooling skip.

2 change(s):

- emitted text changed — `examples/map/dynamic.oro go`
- compiler output changed — `examples/map/dynamic.oro go`

## 2026-09-29 — on 870de46, with uncommitted changes

**Reason:** Retire the portable layer (portable-2026-09-29): 10 portable-layer examples deleted, refused on every real target; examples/native/filter-go.oro added, the push-stream pipeline ported

492 runs: 251 emitted, 241 refused; 1997 of 2042 integer operations bounded, 358 of 376 loops proven. compiler pass, differential pass, tooling skip.

44 change(s):

- source removed — `examples/build-vec.oro go`
- source removed — `examples/build-vec.oro java`
- source removed — `examples/build-vec.oro js`
- source removed — `examples/build-vec.oro windows`
- source removed — `examples/centroid.oro go`
- source removed — `examples/centroid.oro java`
- source removed — `examples/centroid.oro js`
- source removed — `examples/centroid.oro windows`
- source removed — `examples/converge.oro go`
- source removed — `examples/converge.oro java`
- source removed — `examples/converge.oro js`
- source removed — `examples/converge.oro windows`
- source removed — `examples/filter.oro go`
- source removed — `examples/filter.oro java`
- source removed — `examples/filter.oro js`
- source removed — `examples/filter.oro windows`
- source removed — `examples/generic.oro go`
- source removed — `examples/generic.oro java`
- source removed — `examples/generic.oro js`
- source removed — `examples/generic.oro windows`
- new source — `examples/native/filter-go.oro go`
- new source — `examples/native/filter-go.oro java`
- new source — `examples/native/filter-go.oro js`
- new source — `examples/native/filter-go.oro windows`
- source removed — `examples/norm.oro go`
- source removed — `examples/norm.oro java`
- source removed — `examples/norm.oro js`
- source removed — `examples/norm.oro windows`
- source removed — `examples/report.oro go`
- source removed — `examples/report.oro java`
- source removed — `examples/report.oro js`
- source removed — `examples/report.oro windows`
- source removed — `examples/search.oro go`
- source removed — `examples/search.oro java`
- source removed — `examples/search.oro js`
- source removed — `examples/search.oro windows`
- source removed — `examples/stencil.oro go`
- source removed — `examples/stencil.oro java`
- source removed — `examples/stencil.oro js`
- source removed — `examples/stencil.oro windows`
- source removed — `examples/wordcount.oro go`
- source removed — `examples/wordcount.oro java`
- source removed — `examples/wordcount.oro js`
- source removed — `examples/wordcount.oro windows`

## 2026-09-30 — on c6fc635, with uncommitted changes

**Reason:** Go target, builtin step (gotarget-2026-09-30 13): per-type table names retired onto the language's table (their pure reads beside stores were reordered by reduction); report and smooth now use build, measured unchanged (new/old 1.04, 0.99, 0.94; drift 0.95-1.05); the two sieve-go variants deleted, examples/table/sieve.oro is their program

484 runs: 249 emitted, 235 refused; 1965 of 2010 integer operations bounded, 346 of 364 loops proven. compiler pass, differential pass, tooling pass.

10 change(s):

- emitted text changed — `examples/native/report-go.oro go`
- source removed — `examples/native/sieve-go-threaded.oro go`
- source removed — `examples/native/sieve-go-threaded.oro java`
- source removed — `examples/native/sieve-go-threaded.oro js`
- source removed — `examples/native/sieve-go-threaded.oro windows`
- source removed — `examples/native/sieve-go.oro go`
- source removed — `examples/native/sieve-go.oro java`
- source removed — `examples/native/sieve-go.oro js`
- source removed — `examples/native/sieve-go.oro windows`
- emitted text changed — `examples/native/smooth-go.oro go`

## 2026-09-30 — on d5db79f, with uncommitted changes

**Reason:** libos: examples/io/roundtrip.oro, the witness that every portable os/io name builds and runs on Go, JavaScript and Java (refused on windows, which has no os cell)

488 runs: 252 emitted, 236 refused; 1965 of 2010 integer operations bounded, 346 of 364 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/io/roundtrip.oro go`
- new source — `examples/io/roundtrip.oro java`
- new source — `examples/io/roundtrip.oro js`
- new source — `examples/io/roundtrip.oro windows`

1 compile(s) recorded FASTER:

- `examples/io/jsonfmt.oro js` 578 → 281 ms, 0.49x

## 2026-10-01 — on cc48e96, with uncommitted changes

**Reason:** bufio: examples/lines/lines.oro, the line tool over bufio (new, four targets); kara's refusal prints a binder as out3 because a residual's binders are now named apart along the scope chain. Every emitted file is byte-identical, so no benchmark is affected; paired compile time freq 0.99x, tree 1.04x, jsonfmt 1.05x

492 runs: 253 emitted, 239 refused; 1970 of 2015 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- compiler output changed — `examples/kara/core.oro go`
- new source — `examples/lines/lines.oro go`
- new source — `examples/lines/lines.oro java`
- new source — `examples/lines/lines.oro js`
- new source — `examples/lines/lines.oro windows`

## 2026-10-04 — on 137e9c6, with uncommitted changes

**Reason:** irtext-2026-10-04: gen prints a program's functions in name order, the order of its IR text (ADR 0038), so x86's file-wide label and literal numbers are a function of the IR: lib/win/fmt and kara/workspace on windows renumber labels only; six programs' notes reorder; kara/core names gen-main before gen-run in an identical refusal

492 runs: 253 emitted, 239 refused; 1970 of 2015 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

10 change(s):

- compiler output changed — `examples/json/tokenize.oro go`
- compiler output changed — `examples/kara/core.oro go`
- compiler output changed — `examples/kara/workspace.oro go`
- compiler output changed — `examples/kara/workspace.oro java`
- compiler output changed — `examples/kara/workspace.oro js`
- emitted text changed — `examples/kara/workspace.oro windows`
- compiler output changed — `examples/kara/workspace.oro windows`
- compiler output changed — `examples/native/sieve-js.oro js`
- compiler output changed — `lib/num/u128.oro go`
- emitted text changed — `lib/win/fmt.oro windows`

## 2026-10-06 — on be89946, with uncommitted changes

**Reason:** lib/result.oro, the result variant and err-map (spec/errors.md §3, ADR 0040): a new library source, refused on every target because the sweep compiles it with lib/ as its own nearest layer, so lib/io's and lib/os's provides fragments load twice ("io.print-line is declared twice"); a loader quirk no file directly under lib/ had met (corrected after the run)

496 runs: 253 emitted, 243 refused; 1970 of 2015 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `lib/result.oro go`
- new source — `lib/result.oro java`
- new source — `lib/result.oro js`
- new source — `lib/result.oro windows`

## 2026-10-06 — on 472825e, with uncommitted changes

**Reason:** expect and abandon (errors.md §12 step 3): two new sources, examples/errors/expect.oro and the differential case expect.oro, on four targets; every existing file byte-identical

504 runs: 261 emitted, 243 refused; 1970 of 2015 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- new source — `examples/errors/expect.oro go`
- new source — `examples/errors/expect.oro java`
- new source — `examples/errors/expect.oro js`
- new source — `examples/errors/expect.oro windows`
- new source — `gauntlet/differential/cases/expect.oro go`
- new source — `gauntlet/differential/cases/expect.oro java`
- new source — `gauntlet/differential/cases/expect.oro js`
- new source — `gauntlet/differential/cases/expect.oro windows`

## 2026-10-06 — on 0946092, with uncommitted changes

**Reason:** constructor spelled as the tuple it is, and eta for products: lib/result.oro's windows refusal prints #k; new differential case try-loop.oro on four targets; every other file byte-identical

508 runs: 265 emitted, 243 refused; 1970 of 2015 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- new source — `gauntlet/differential/cases/try-loop.oro go`
- new source — `gauntlet/differential/cases/try-loop.oro java`
- new source — `gauntlet/differential/cases/try-loop.oro js`
- new source — `gauntlet/differential/cases/try-loop.oro windows`
- compiler output changed — `lib/result.oro windows`

## 2026-10-06 — on f4993f4, with uncommitted changes

**Reason:** the unit (tuple) and seq's unwritable binder: new differential case unit.oro on four targets; every other file byte-identical

512 runs: 269 emitted, 243 refused; 1970 of 2015 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/unit.oro go`
- new source — `gauntlet/differential/cases/unit.oro java`
- new source — `gauntlet/differential/cases/unit.oro js`
- new source — `gauntlet/differential/cases/unit.oro windows`

## 2026-10-06 — on 8568c14, with uncommitted changes

**Reason:** ADR 0042, a variant's value is its tag and its slots: new sources examples/errors/slots.oro and cases/sum-slots.oro on four targets; lib/result.oro's windows refusal prints the slots; every other file byte-identical

520 runs: 277 emitted, 243 refused; 1974 of 2019 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- new source — `examples/errors/slots.oro go`
- new source — `examples/errors/slots.oro java`
- new source — `examples/errors/slots.oro js`
- new source — `examples/errors/slots.oro windows`
- new source — `gauntlet/differential/cases/sum-slots.oro go`
- new source — `gauntlet/differential/cases/sum-slots.oro java`
- new source — `gauntlet/differential/cases/sum-slots.oro js`
- new source — `gauntlet/differential/cases/sum-slots.oro windows`
- compiler output changed — `lib/result.oro windows`

## 2026-10-06 — on 9605545, with uncommitted changes

**Reason:** the error model's niche (errors.md §4, step 4): tally's refusal on go and java gains an accurate import hint, because a target library's use is now closed over; every emitted file byte-identical

520 runs: 277 emitted, 243 refused; 1974 of 2019 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- compiler output changed — `examples/tally/tally.oro go`
- compiler output changed — `examples/tally/tally.oro java`

## 2026-10-06 — on 5783c8f, with uncommitted changes

**Reason:** step 5a, the portable os returns kinds (oskinds-2026-10-06): roundtrip rewritten in the model with the kinds' cross-host line; windows refusals name os/host; lib/os.oro a new library module; wc, jsonfmt and freq byte-identical

524 runs: 277 emitted, 247 refused; 1974 of 2019 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

10 change(s):

- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/roundtrip.oro js`
- compiler output changed — `examples/tally/tally.oro windows`
- compiler output changed — `gauntlet/differential/cases/read-loop.oro windows`
- compiler output changed — `gauntlet/differential/cases/text-of.oro windows`
- new source — `lib/os.oro go`
- new source — `lib/os.oro java`
- new source — `lib/os.oro js`
- new source — `lib/os.oro windows`

## 2026-10-06 — on 535c11d, with uncommitted changes

**Reason:** step 5b, the fallible Go declarations in the error model (gomigrate-2026-10-06): lines.oro migrated, the niche test shared and summed's range test at each use; one more operation bounded

524 runs: 277 emitted, 247 refused; 1975 of 2020 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/lines/lines.oro go`
- compiler output changed — `examples/lines/lines.oro go`

## 2026-10-07 — on 859df81, with uncommitted changes

**Reason:** step 6, relevance: lib/result.oro alone is refused with the same reason, its term now printing a relevant constructor's binder #k!; examples/errors/discard.oro is refused on every host by the relevance rule and ignore.oro emits what discard.oro emitted before

532 runs: 280 emitted, 252 refused; 1975 of 2020 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- new source — `examples/errors/discard.oro go`
- new source — `examples/errors/discard.oro java`
- new source — `examples/errors/discard.oro js`
- new source — `examples/errors/discard.oro windows`
- new source — `examples/errors/ignore.oro go`
- new source — `examples/errors/ignore.oro java`
- new source — `examples/errors/ignore.oro js`
- new source — `examples/errors/ignore.oro windows`
- compiler output changed — `lib/result.oro windows`

## 2026-10-08 — on 4d2fcea, with uncommitted changes

**Reason:** ADR 0045: fmt's ...any as a table of Go's boxes; lines.oro and u128/factorials.oro spread []any into Fprintf and Println (measured equal to Go's own call); factorials' refusal text on other targets names PrintlnAll

532 runs: 280 emitted, 252 refused; 1975 of 2020 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- emitted text changed — `examples/lines/lines.oro go`
- emitted text changed — `examples/u128/factorials.oro go`
- compiler output changed — `examples/u128/factorials.oro java`
- compiler output changed — `examples/u128/factorials.oro js`
- compiler output changed — `examples/u128/factorials.oro windows`

## 2026-10-08 — on 26679e0, with uncommitted changes

**Reason:** ADR 0046: a variadic is one declaration under Go's name, a call's arguments its list; Go's own call printed where the []any spread was; a variadic print's value is the unit (return 0 where a function's value was a print); IR value names shifted by the list and the unit

532 runs: 280 emitted, 252 refused; 1975 of 2020 integer operations bounded, 347 of 365 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- emitted text changed — `examples/hello.oro go`
- emitted text changed — `examples/lines/lines.oro go`
- emitted text changed — `examples/map/dynamic.oro go`
- emitted text changed — `examples/native/report-go.oro go`
- emitted text changed — `examples/u128/factorials.oro go`
- compiler output changed — `examples/u128/factorials.oro java`
- compiler output changed — `examples/u128/factorials.oro js`
- compiler output changed — `examples/u128/factorials.oro windows`

## 2026-10-08 — on f5fe4bb, with uncommitted changes

**Reason:** local (ADR 0047): the differential cases local-cells, local-tables, local-case and examples/io/count.oro are new; fact-limbs, big-divmod and render on windows lose a dead (< literal 0) test, folded once a residual let's duplicable value is substituted

548 runs: 295 emitted, 253 refused; 2023 of 2068 integer operations bounded, 350 of 368 loops proven. compiler pass, differential pass, tooling pass.

19 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- new source — `examples/io/count.oro go`
- new source — `examples/io/count.oro java`
- new source — `examples/io/count.oro js`
- new source — `examples/io/count.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- new source — `gauntlet/differential/cases/local-case.oro go`
- new source — `gauntlet/differential/cases/local-case.oro java`
- new source — `gauntlet/differential/cases/local-case.oro js`
- new source — `gauntlet/differential/cases/local-case.oro windows`
- new source — `gauntlet/differential/cases/local-cells.oro go`
- new source — `gauntlet/differential/cases/local-cells.oro java`
- new source — `gauntlet/differential/cases/local-cells.oro js`
- new source — `gauntlet/differential/cases/local-cells.oro windows`
- new source — `gauntlet/differential/cases/local-tables.oro go`
- new source — `gauntlet/differential/cases/local-tables.oro java`
- new source — `gauntlet/differential/cases/local-tables.oro js`
- new source — `gauntlet/differential/cases/local-tables.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-10-08 — on 387da9f, with uncommitted changes

**Reason:** local-zero: a table of a sort's zero is build's zero-filled form, its sort ascribed for the checker alone

552 runs: 299 emitted, 253 refused; 2023 of 2068 integer operations bounded, 350 of 368 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/local-zero.oro go`
- new source — `gauntlet/differential/cases/local-zero.oro java`
- new source — `gauntlet/differential/cases/local-zero.oro js`
- new source — `gauntlet/differential/cases/local-zero.oro windows`

1 compile(s) recorded FASTER:

- `examples/io/freq.oro go` 16468 → 10734 ms, 0.65x

## 2026-10-09 — on 4fdf21a, with uncommitted changes

**Reason:** outcells (ADR 0048): examples/lines/ages.oro is new; nothing else changed through the cell translation's move, the unifier's check and the purity fix

556 runs: 300 emitted, 256 refused; 2039 of 2084 integer operations bounded, 351 of 369 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/lines/ages.oro go`
- new source — `examples/lines/ages.oro java`
- new source — `examples/lines/ages.oro js`
- new source — `examples/lines/ages.oro windows`

## 2026-10-13 — on 32d5134, with uncommitted changes

**Reason:** stale clamps deleted (claimsdemand-2026-10-13): freq's cli in iota, putnum, putword and the line layout, and limbs' at with (k (int 0 63)) on its export; the analysis proves every index they guarded. Same output on six inputs (freq) and the big-limbs case on four targets; run time indistinguishable

556 runs: 300 emitted, 256 refused; 2039 of 2084 integer operations bounded, 351 of 369 loops proven. compiler pass, differential pass, tooling skip.

7 change(s):

- emitted text changed — `examples/big/limbs.oro go`
- emitted text changed — `examples/big/limbs.oro java`
- emitted text changed — `examples/big/limbs.oro js`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro js`

## 2026-10-13 — on 5f020fd, with uncommitted changes

**Reason:** freq's pat reads without a clamp: k >= 0 and the guard not (k = 0) give k >= 1, now that a disequality beside an order is strict (refinements.md 3c). Same output on six inputs

556 runs: 300 emitted, 256 refused; 2039 of 2084 integer operations bounded, 351 of 369 loops proven. compiler pass, differential pass, tooling skip.

3 change(s):

- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro js`

## 2026-10-13 — on 0f09b09, with uncommitted changes

**Reason:** freq's merge reads without clamps: i + j - k = mid, a translation invariant (refinements.md 5c), bounds j by hi once i reaches mid. Same output on six inputs; merge-sort's case without its clamp agrees on four targets

556 runs: 300 emitted, 256 refused; 2039 of 2084 integer operations bounded, 351 of 369 loops proven. compiler pass, differential pass, tooling skip.

3 change(s):

- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro js`

## 2026-10-13 — on 1c23ea3, with uncommitted changes

**Reason:** freq's dists stores and reads without clamps: the first iteration peeled gives d >= 1 from the second on, a failed or is the conjunction of its failed disjuncts, and a failed and resolved by a later guard gives d < nd (refinements.md 5d). Same output on six inputs; freq compiles 4% slower in a serial pair (5.87 against 5.65 s), unchanged sources flat

556 runs: 300 emitted, 256 refused; 2039 of 2084 integer operations bounded, 351 of 369 loops proven. compiler pass, differential pass, tooling skip.

3 change(s):

- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro js`

## 2026-10-14 — on be8bd22, with uncommitted changes

**Reason:** freq's cl gone at all three uses (wbyte, putword, dword): reads are atoms and a record fact beg <= end over the spans' pairs bounds beg + k by end <= len src (refinements.md 5e). The four shifts no longer counted were len(sp) >> 1 inside the deleted clamps. Same output on seven inputs; tree compiles 0.76 against 0.82 s and freq about 7.0 against 6.7 s in interleaved serial runs

556 runs: 300 emitted, 256 refused; 2039 of 2084 integer operations bounded, 351 of 369 loops proven. compiler pass, differential pass, tooling skip.

6 change(s):

- emitted text changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro js`
- compiler output changed — `examples/io/freq.oro js`

## 2026-10-14 — on 52e6e12, with uncommitted changes

**Reason:** examples/os/du.oro, a directory walk program first for os.ReadDir, io/fs and path/filepath: 19 of 19 operations proven, its output checked against its definition by the acceptance harness and against Go's filepath.WalkDir on two trees; the other targets refuse it for want of go/os

560 runs: 301 emitted, 259 refused; 2058 of 2103 integer operations bounded, 352 of 371 loops proven. compiler pass, differential pass, tooling skip.

4 change(s):

- new source — `examples/os/du.oro go`
- new source — `examples/os/du.oro java`
- new source — `examples/os/du.oro js`
- new source — `examples/os/du.oro windows`

## 2026-10-15 — on 22623d8, with uncommitted changes

**Reason:** State in program order (ADR 0052, spec/local.md §2.1), applied to cells as to buffers: a loop carries the state it writes, first, in binding order (49 of the 53 hand-threaded loops' order, gauntlet/surface/stores.go), and a statement if writing one state binder is a φ on its value. examples/io/count.oro and examples/lines/ages.oro, the two cell programs, are the same programs with their cells first and one join where duplicated branches were: 19 fewer operations, the same 45 unproven, compile time 0.98x; differential and cmd/build's ages run pass (storeorder-2026-10-15)

560 runs: 301 emitted, 259 refused; 2039 of 2084 integer operations bounded, 352 of 371 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- emitted text changed — `examples/io/count.oro go`
- compiler output changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/count.oro java`
- compiler output changed — `examples/io/count.oro java`
- emitted text changed — `examples/io/count.oro js`
- compiler output changed — `examples/io/count.oro js`
- emitted text changed — `examples/lines/ages.oro go`
- compiler output changed — `examples/lines/ages.oro go`

## 2026-10-16 — on 0c6470f, with uncommitted changes

**Reason:** Step 5a, the corpus in J (ADR 0068, jswitch-2026-10-16): every source and target file is J, read by J's reader. Proof counts unchanged (2039 of 2084, 352 of 371), differential passes, compile time 1.07x. Changes, each reviewed: jsonfmt computes one addition before a store, where today's program named a version with a let (storeorder-2026-10-15); the limb library's guard borrows its buffer and its dead (if c o o) branch is gone, on windows in fact-limbs, big-divmod and render, the same trap check in fewer instructions; refusal texts: a fragment's (provides …) reworded for J, a fragment found as a target layer file named as one (J target files have no header), kara/core's version binder #vout2 for out3, tally an entry module (in tally for in tally.tally)

560 runs: 301 emitted, 259 refused; 2039 of 2084 integer operations bounded, 352 of 371 loops proven. compiler pass, differential pass, tooling skip.

40 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/jsonfmt.oro js`
- compiler output changed — `examples/kara/core.oro go`
- compiler output changed — `examples/tally/host-go.oro go`
- compiler output changed — `examples/tally/host-go.oro java`
- compiler output changed — `examples/tally/host-go.oro js`
- compiler output changed — `examples/tally/host-go.oro windows`
- compiler output changed — `examples/tally/host-java.oro go`
- compiler output changed — `examples/tally/host-java.oro java`
- compiler output changed — `examples/tally/host-java.oro js`
- compiler output changed — `examples/tally/host-java.oro windows`
- compiler output changed — `examples/tally/tally.oro js`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `lib/io/go.oro go`
- compiler output changed — `lib/io/go.oro java`
- compiler output changed — `lib/io/go.oro js`
- compiler output changed — `lib/io/go.oro windows`
- compiler output changed — `lib/io/java.oro go`
- compiler output changed — `lib/io/java.oro java`
- compiler output changed — `lib/io/java.oro js`
- compiler output changed — `lib/io/java.oro windows`
- compiler output changed — `lib/io/js.oro go`
- compiler output changed — `lib/io/js.oro java`
- compiler output changed — `lib/io/js.oro js`
- compiler output changed — `lib/io/js.oro windows`
- compiler output changed — `lib/os/go.oro go`
- compiler output changed — `lib/os/go.oro java`
- compiler output changed — `lib/os/go.oro js`
- compiler output changed — `lib/os/go.oro windows`
- compiler output changed — `lib/os/java.oro go`
- compiler output changed — `lib/os/java.oro java`
- compiler output changed — `lib/os/java.oro js`
- compiler output changed — `lib/os/java.oro windows`
- compiler output changed — `lib/os/js.oro go`
- compiler output changed — `lib/os/js.oro java`
- compiler output changed — `lib/os/js.oro js`
- compiler output changed — `lib/os/js.oro windows`

## 2026-10-20 — on 7214e38, with uncommitted changes

**Reason:** Messages in J (jmsg-2026-10-20): a refusal quotes names by σ_J, sets by J's formers and terms by J's expressions (core/jshow.go); emission unchanged

560 runs: 301 emitted, 259 refused; 2039 of 2084 integer operations bounded, 352 of 371 loops proven. compiler pass, differential pass, tooling skip.

235 change(s):

- compiler output changed — `examples/big/fact.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/power.oro windows`
- compiler output changed — `examples/dot.oro go`
- compiler output changed — `examples/dot.oro java`
- compiler output changed — `examples/dot.oro js`
- compiler output changed — `examples/dot.oro windows`
- compiler output changed — `examples/errors/discard.oro go`
- compiler output changed — `examples/errors/discard.oro java`
- compiler output changed — `examples/errors/discard.oro js`
- compiler output changed — `examples/errors/discard.oro windows`
- compiler output changed — `examples/errors/ignore.oro windows`
- compiler output changed — `examples/hello.oro java`
- compiler output changed — `examples/hello.oro js`
- compiler output changed — `examples/hello.oro windows`
- compiler output changed — `examples/int/collatz.oro java`
- compiler output changed — `examples/int/collatz.oro js`
- compiler output changed — `examples/int/collatz.oro windows`
- compiler output changed — `examples/int/digit-sum.oro java`
- compiler output changed — `examples/int/digit-sum.oro js`
- compiler output changed — `examples/int/digit-sum.oro windows`
- compiler output changed — `examples/int/fib.oro java`
- compiler output changed — `examples/int/fib.oro js`
- compiler output changed — `examples/int/fib.oro windows`
- compiler output changed — `examples/int/gcd.oro java`
- compiler output changed — `examples/int/gcd.oro js`
- compiler output changed — `examples/int/gcd.oro windows`
- compiler output changed — `examples/int/power.oro java`
- compiler output changed — `examples/int/power.oro js`
- compiler output changed — `examples/int/power.oro windows`
- compiler output changed — `examples/int/sum-range.oro java`
- compiler output changed — `examples/int/sum-range.oro js`
- compiler output changed — `examples/int/sum-range.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/json/tokenize.oro java`
- compiler output changed — `examples/json/tokenize.oro js`
- compiler output changed — `examples/json/tokenize.oro windows`
- compiler output changed — `examples/json/tree.oro java`
- compiler output changed — `examples/json/tree.oro js`
- compiler output changed — `examples/json/tree.oro windows`
- compiler output changed — `examples/kara/core.oro java`
- compiler output changed — `examples/kara/core.oro js`
- compiler output changed — `examples/kara/core.oro windows`
- compiler output changed — `examples/lines/ages.oro java`
- compiler output changed — `examples/lines/ages.oro js`
- compiler output changed — `examples/lines/ages.oro windows`
- compiler output changed — `examples/lines/lines.oro java`
- compiler output changed — `examples/lines/lines.oro js`
- compiler output changed — `examples/lines/lines.oro windows`
- compiler output changed — `examples/map/dynamic.oro java`
- compiler output changed — `examples/map/dynamic.oro js`
- compiler output changed — `examples/map/dynamic.oro windows`
- compiler output changed — `examples/match/runs.oro java`
- compiler output changed — `examples/match/runs.oro js`
- compiler output changed — `examples/match/runs.oro windows`
- compiler output changed — `examples/modules.oro go`
- compiler output changed — `examples/modules.oro java`
- compiler output changed — `examples/modules.oro js`
- compiler output changed — `examples/modules.oro windows`
- compiler output changed — `examples/native/centroid-go.oro java`
- compiler output changed — `examples/native/centroid-go.oro js`
- compiler output changed — `examples/native/centroid-go.oro windows`
- compiler output changed — `examples/native/centroid-java.oro go`
- compiler output changed — `examples/native/centroid-java.oro js`
- compiler output changed — `examples/native/centroid-java.oro windows`
- compiler output changed — `examples/native/centroid-js.oro go`
- compiler output changed — `examples/native/centroid-js.oro java`
- compiler output changed — `examples/native/centroid-js.oro windows`
- compiler output changed — `examples/native/divmod-go.oro java`
- compiler output changed — `examples/native/divmod-go.oro js`
- compiler output changed — `examples/native/divmod-go.oro windows`
- compiler output changed — `examples/native/divmod-java.oro go`
- compiler output changed — `examples/native/divmod-java.oro js`
- compiler output changed — `examples/native/divmod-java.oro windows`
- compiler output changed — `examples/native/dot-go.oro java`
- compiler output changed — `examples/native/dot-go.oro js`
- compiler output changed — `examples/native/dot-go.oro windows`
- compiler output changed — `examples/native/dot-java.oro go`
- compiler output changed — `examples/native/dot-java.oro js`
- compiler output changed — `examples/native/dot-java.oro windows`
- compiler output changed — `examples/native/dot-js.oro go`
- compiler output changed — `examples/native/dot-js.oro java`
- compiler output changed — `examples/native/dot-js.oro windows`
- compiler output changed — `examples/native/filter-go.oro java`
- compiler output changed — `examples/native/filter-go.oro js`
- compiler output changed — `examples/native/filter-go.oro windows`
- compiler output changed — `examples/native/generic-go.oro java`
- compiler output changed — `examples/native/generic-go.oro js`
- compiler output changed — `examples/native/generic-go.oro windows`
- compiler output changed — `examples/native/generic-java.oro go`
- compiler output changed — `examples/native/generic-java.oro js`
- compiler output changed — `examples/native/generic-java.oro windows`
- compiler output changed — `examples/native/generic-js.oro go`
- compiler output changed — `examples/native/generic-js.oro java`
- compiler output changed — `examples/native/generic-js.oro windows`
- compiler output changed — `examples/native/hello-win.oro go`
- compiler output changed — `examples/native/hello-win.oro java`
- compiler output changed — `examples/native/hello-win.oro js`
- compiler output changed — `examples/native/report-go.oro java`
- compiler output changed — `examples/native/report-go.oro js`
- compiler output changed — `examples/native/report-go.oro windows`
- compiler output changed — `examples/native/report-java.oro go`
- compiler output changed — `examples/native/report-java.oro js`
- compiler output changed — `examples/native/report-java.oro windows`
- compiler output changed — `examples/native/report-js.oro go`
- compiler output changed — `examples/native/report-js.oro java`
- compiler output changed — `examples/native/report-js.oro windows`
- compiler output changed — `examples/native/search-go.oro java`
- compiler output changed — `examples/native/search-go.oro js`
- compiler output changed — `examples/native/search-go.oro windows`
- compiler output changed — `examples/native/search-java.oro go`
- compiler output changed — `examples/native/search-java.oro js`
- compiler output changed — `examples/native/search-java.oro windows`
- compiler output changed — `examples/native/search-js.oro go`
- compiler output changed — `examples/native/search-js.oro java`
- compiler output changed — `examples/native/search-js.oro windows`
- compiler output changed — `examples/native/shortcircuit-go.oro java`
- compiler output changed — `examples/native/shortcircuit-go.oro js`
- compiler output changed — `examples/native/shortcircuit-go.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro go`
- compiler output changed — `examples/native/shortcircuit-win.oro java`
- compiler output changed — `examples/native/shortcircuit-win.oro js`
- compiler output changed — `examples/native/sieve-java.oro go`
- compiler output changed — `examples/native/sieve-java.oro js`
- compiler output changed — `examples/native/sieve-java.oro windows`
- compiler output changed — `examples/native/sieve-js.oro go`
- compiler output changed — `examples/native/sieve-js.oro java`
- compiler output changed — `examples/native/sieve-js.oro windows`
- compiler output changed — `examples/native/sieve-win-bench.oro go`
- compiler output changed — `examples/native/sieve-win-bench.oro java`
- compiler output changed — `examples/native/sieve-win-bench.oro js`
- compiler output changed — `examples/native/sieve-win.oro go`
- compiler output changed — `examples/native/sieve-win.oro java`
- compiler output changed — `examples/native/sieve-win.oro js`
- compiler output changed — `examples/native/smooth-go.oro java`
- compiler output changed — `examples/native/smooth-go.oro js`
- compiler output changed — `examples/native/smooth-go.oro windows`
- compiler output changed — `examples/native/smooth-java.oro go`
- compiler output changed — `examples/native/smooth-java.oro js`
- compiler output changed — `examples/native/smooth-java.oro windows`
- compiler output changed — `examples/native/smooth-js.oro go`
- compiler output changed — `examples/native/smooth-js.oro java`
- compiler output changed — `examples/native/smooth-js.oro windows`
- compiler output changed — `examples/native/wordcount-go.oro java`
- compiler output changed — `examples/native/wordcount-go.oro js`
- compiler output changed — `examples/native/wordcount-go.oro windows`
- compiler output changed — `examples/native/wordcount-java.oro go`
- compiler output changed — `examples/native/wordcount-java.oro js`
- compiler output changed — `examples/native/wordcount-java.oro windows`
- compiler output changed — `examples/native/wordcount-js.oro go`
- compiler output changed — `examples/native/wordcount-js.oro java`
- compiler output changed — `examples/native/wordcount-js.oro windows`
- compiler output changed — `examples/os/du.oro java`
- compiler output changed — `examples/os/du.oro js`
- compiler output changed — `examples/os/du.oro windows`
- compiler output changed — `examples/smooth.oro go`
- compiler output changed — `examples/smooth.oro java`
- compiler output changed — `examples/smooth.oro js`
- compiler output changed — `examples/smooth.oro windows`
- compiler output changed — `examples/sum/parse.oro java`
- compiler output changed — `examples/sum/parse.oro js`
- compiler output changed — `examples/sum/parse.oro windows`
- compiler output changed — `examples/table/alloc.oro java`
- compiler output changed — `examples/table/alloc.oro js`
- compiler output changed — `examples/table/alloc.oro windows`
- compiler output changed — `examples/table/dot.oro java`
- compiler output changed — `examples/table/dot.oro js`
- compiler output changed — `examples/table/dot.oro windows`
- compiler output changed — `examples/table/sieve-win.oro go`
- compiler output changed — `examples/table/sieve-win.oro java`
- compiler output changed — `examples/table/sieve-win.oro js`
- compiler output changed — `examples/table/sieve.oro java`
- compiler output changed — `examples/table/sieve.oro js`
- compiler output changed — `examples/table/sieve.oro windows`
- compiler output changed — `examples/tally/tally.oro go`
- compiler output changed — `examples/tally/tally.oro java`
- compiler output changed — `examples/tally/tally.oro js`
- compiler output changed — `examples/tally/tally.oro windows`
- compiler output changed — `examples/u128/factorials.oro java`
- compiler output changed — `examples/u128/factorials.oro js`
- compiler output changed — `examples/u128/factorials.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-fib.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-mul.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-select.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- compiler output changed — `gauntlet/differential/cases/read-loop.oro windows`
- compiler output changed — `gauntlet/differential/cases/string-escapes.oro go`
- compiler output changed — `gauntlet/differential/cases/string-escapes.oro java`
- compiler output changed — `gauntlet/differential/cases/text-of.oro windows`
- compiler output changed — `gauntlet/differential/cases/u128-fact.oro java`
- compiler output changed — `gauntlet/differential/cases/u128-fact.oro js`
- compiler output changed — `gauntlet/differential/cases/u128-fact.oro windows`
- compiler output changed — `gauntlet/differential/cases/u128-ops.oro java`
- compiler output changed — `gauntlet/differential/cases/u128-ops.oro js`
- compiler output changed — `gauntlet/differential/cases/u128-ops.oro windows`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro go`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro java`
- compiler output changed — `gauntlet/differential/cases/word-wide.oro windows`
- compiler output changed — `lib/io/go.oro go`
- compiler output changed — `lib/io/go.oro java`
- compiler output changed — `lib/io/go.oro js`
- compiler output changed — `lib/io/java.oro go`
- compiler output changed — `lib/io/java.oro java`
- compiler output changed — `lib/io/java.oro js`
- compiler output changed — `lib/io/js.oro go`
- compiler output changed — `lib/io/js.oro java`
- compiler output changed — `lib/io/js.oro js`
- compiler output changed — `lib/num/u128.oro java`
- compiler output changed — `lib/num/u128.oro js`
- compiler output changed — `lib/num/u128.oro windows`
- compiler output changed — `lib/num/vec.oro go`
- compiler output changed — `lib/num/vec.oro java`
- compiler output changed — `lib/num/vec.oro js`
- compiler output changed — `lib/num/vec.oro windows`
- compiler output changed — `lib/os.oro windows`
- compiler output changed — `lib/os/go.oro go`
- compiler output changed — `lib/os/go.oro java`
- compiler output changed — `lib/os/go.oro js`
- compiler output changed — `lib/os/java.oro go`
- compiler output changed — `lib/os/java.oro java`
- compiler output changed — `lib/os/java.oro js`
- compiler output changed — `lib/os/js.oro go`
- compiler output changed — `lib/os/js.oro java`
- compiler output changed — `lib/os/js.oro js`
- compiler output changed — `lib/result.oro windows`
- compiler output changed — `lib/win/fmt.oro go`
- compiler output changed — `lib/win/fmt.oro java`
- compiler output changed — `lib/win/fmt.oro js`

## 2026-10-20 — on 981e9b4, with uncommitted changes

**Reason:** lib/result.oro and lib/os.oro compiled alone are refused for their own reasons: a library file reached by two roots is read once (no 'declared twice'), a λ argument is no index, an undeclared parameter's reading as a table is named, lowering's messages render in J

560 runs: 301 emitted, 259 refused; 2039 of 2084 integer operations bounded, 352 of 371 loops proven. compiler pass, differential pass, tooling skip.

7 change(s):

- compiler output changed — `lib/os.oro go`
- compiler output changed — `lib/os.oro java`
- compiler output changed — `lib/os.oro js`
- compiler output changed — `lib/result.oro go`
- compiler output changed — `lib/result.oro java`
- compiler output changed — `lib/result.oro js`
- compiler output changed — `lib/result.oro windows`

## 2026-10-21 — on 8fdc434, with uncommitted changes

**Reason:** ls-2026-10-20: examples/os/ls.oro joins (13 of 13 operations, 1 of 2 loops; Go only, as du), and refusal texts quote J: unproven lines by show_J, the NARROW advice in J's header syntax

564 runs: 302 emitted, 262 refused; 2052 of 2097 integer operations bounded, 353 of 373 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- compiler output changed — `examples/int/collatz.oro go`
- compiler output changed — `examples/int/fib.oro go`
- compiler output changed — `examples/int/power.oro go`
- compiler output changed — `examples/kara/core.oro go`
- new source — `examples/os/ls.oro go`
- new source — `examples/os/ls.oro java`
- new source — `examples/os/ls.oro js`
- new source — `examples/os/ls.oro windows`

## 2026-10-21 — on 6a83467, with uncommitted changes

**Reason:** shape-2026-10-21: examples/lines/shape.oro joins (5 of 5 operations, 0 of 1 loops; Go only, as lines); J's != is now !(a == b), which no corpus file used

568 runs: 303 emitted, 265 refused; 2057 of 2102 integer operations bounded, 353 of 374 loops proven. compiler pass, differential pass, tooling skip.

4 change(s):

- new source — `examples/lines/shape.oro go`
- new source — `examples/lines/shape.oro java`
- new source — `examples/lines/shape.oro js`
- new source — `examples/lines/shape.oro windows`

## 2026-10-21 — on 6be56d5, with uncommitted changes

**Reason:** observer-2026-10-21: examples/lines/shape.oro reads its own buffer with os.File.Read and bytes.oro's segments (ADR 0069): 13 of 13 operations, parity with the hand-written program; its compile is 1.2 s serial, Houdini over a 12-variable loop. No other emission changed.

568 runs: 303 emitted, 265 refused; 2065 of 2110 integer operations bounded, 353 of 374 loops proven. compiler pass, differential pass, tooling skip.

2 change(s):

- emitted text changed — `examples/lines/shape.oro go`
- compiler output changed — `examples/lines/shape.oro go`

1 compile(s) accepted SLOWER — compile time 0.99x the baseline (median of 10 compiles over 300 ms); a second sweep kept 1 of 1 suspect(s); paired serially against the baseline's binary (6942a00), 1 confirmed:

- `examples/lines/shape.oro go` 125 → 937 ms, 7.50x; paired 78 → 468 ms, 6.00x

## 2026-10-22 — on 24e1e53, with uncommitted changes

**Reason:** inplace-2026-10-22: ADR 0070, a host header is the caller's view of a borrow; a write-borrow is the host's own call, no wrapper, and shape's read loop loses the closure and the buffer's back-edge copy; counts unchanged

568 runs: 303 emitted, 265 refused; 2065 of 2110 integer operations bounded, 353 of 374 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/lines/shape.oro go`

## 2026-10-22 — on 5f73417, with uncommitted changes

**Reason:** work-2026-10-22: ADR 0071, beta counts evaluations not occurrences, so a pure value bound outside a loop is computed there (freq loses a nested loop; smooth computes len-2 once, 2065->2064 operations); let-floating; a residual let takes beta's rule; the IR reads a measured length as the length; report-go returns its dot product again

568 runs: 303 emitted, 265 refused; 2064 of 2109 integer operations bounded, 353 of 374 loops proven. compiler pass, differential pass, tooling pass.

31 change(s):

- emitted text changed — `examples/big/render.oro go`
- emitted text changed — `examples/big/render.oro java`
- emitted text changed — `examples/big/render.oro js`
- emitted text changed — `examples/big/render.oro windows`
- emitted text changed — `examples/errors/slots.oro go`
- emitted text changed — `examples/errors/slots.oro java`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro js`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/jsonfmt.oro js`
- emitted text changed — `examples/lines/shape.oro go`
- emitted text changed — `examples/native/centroid-go.oro go`
- emitted text changed — `examples/native/dot-go.oro go`
- emitted text changed — `examples/native/dot-js.oro js`
- emitted text changed — `examples/native/generic-go.oro go`
- emitted text changed — `examples/native/generic-java.oro java`
- emitted text changed — `examples/native/generic-js.oro js`
- emitted text changed — `examples/native/report-go.oro go`
- emitted text changed — `examples/native/smooth-go.oro go`
- compiler output changed — `examples/native/smooth-go.oro go`
- emitted text changed — `examples/native/smooth-js.oro js`
- emitted text changed — `examples/sum/parse.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro java`
- emitted text changed — `gauntlet/differential/cases/render.oro js`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `lib/os.oro go`
- compiler output changed — `lib/os.oro java`
- compiler output changed — `lib/os.oro js`

## 2026-10-24 — on 90e1475, with uncommitted changes

**Reason:** wc-2026-10-24: examples/os/wc.oro, a word count over files (Go): unicode.IsSpace, utf8 and File.Read segments (ADR 0074); a where's constant bounds decided as the parameter's range; a length keyed by what it denotes; +36 operations, +2 loops

572 runs: 304 emitted, 268 refused; 2100 of 2145 integer operations bounded, 353 of 376 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/os/wc.oro go`
- new source — `examples/os/wc.oro java`
- new source — `examples/os/wc.oro js`
- new source — `examples/os/wc.oro windows`

## 2026-10-24 — on 4f401ec, with uncommitted changes

**Reason:** ADR 0076: a case in a tail is a tail when each arm is; wc names and skips an unopenable file in the case's own arm, its junk slot gone (36 -> 39 operations, all proven)

572 runs: 304 emitted, 268 refused; 2103 of 2148 integer operations bounded, 353 of 376 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/os/wc.oro go`
- compiler output changed — `examples/os/wc.oro go`

## 2026-10-25 — on f40f531, with uncommitted changes

**Reason:** ADR 0077: an unbounded end is omitted; the four windows refusals in examples/big quote the range as 0.. instead of 0..`+inf`

572 runs: 304 emitted, 268 refused; 2103 of 2148 integer operations bounded, 353 of 376 loops proven. compiler pass, differential pass, tooling skip.

4 change(s):

- compiler output changed — `examples/big/fact.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/power.oro windows`

## 2026-10-25 — on 9bda359, with uncommitted changes

**Reason:** ADR 0078: a library's interface is no longer its entry points; lib/os and lib/result compiled alone have none and emit an empty file, where their whole interface was refused as entry points (err_map's function parameter, err's untyped one)

572 runs: 311 emitted, 261 refused; 2103 of 2148 integer operations bounded, 353 of 376 loops proven. compiler pass, differential pass, tooling skip.

7 change(s):

- now emits — `lib/os.oro go`
- now emits — `lib/os.oro java`
- now emits — `lib/os.oro js`
- now emits — `lib/result.oro go`
- now emits — `lib/result.oro java`
- now emits — `lib/result.oro js`
- now emits — `lib/result.oro windows`

## 2026-10-26 — on d4b3799, with uncommitted changes

**Reason:** ADR 0079: a declared set is a claim, the facts choose the representation; examples/big's results are (Nat), and the four windows refusals print Nat for 0..

572 runs: 311 emitted, 261 refused; 2103 of 2148 integer operations bounded, 353 of 376 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- compiler output changed — `examples/big/fact.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/power.oro windows`

## 2026-10-27 — on fd4309e, with uncommitted changes

**Reason:** ADR 0082 stage 1: two differential cases for the Boolean operations, shifts and mod (bits, bits-edges); every existing emission byte-identical

580 runs: 318 emitted, 262 refused; 2195 of 2240 integer operations bounded, 353 of 376 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- new source — `gauntlet/differential/cases/bits-edges.oro go`
- new source — `gauntlet/differential/cases/bits-edges.oro java`
- new source — `gauntlet/differential/cases/bits-edges.oro js`
- new source — `gauntlet/differential/cases/bits-edges.oro windows`
- new source — `gauntlet/differential/cases/bits.oro go`
- new source — `gauntlet/differential/cases/bits.oro java`
- new source — `gauntlet/differential/cases/bits.oro js`
- new source — `gauntlet/differential/cases/bits.oro windows`

## 2026-10-27 — on 647278a, with uncommitted changes

**Reason:** ADR 0082 stage 2: fusion under mod 2^n (fnv32 on every target, fnv64 on Go); every new operation's result counted like +'s, so the bits cases' counts grow; bits-edges' largest edge 2^53-2, and mod 2^40 printed as a mask

588 runs: 323 emitted, 265 refused; 2341 of 2386 integer operations bounded, 358 of 381 loops proven. compiler pass, differential pass, tooling skip.

18 change(s):

- emitted text changed — `gauntlet/differential/cases/bits-edges.oro go`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro go`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro java`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro java`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro js`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro js`
- compiler output changed — `gauntlet/differential/cases/bits.oro go`
- compiler output changed — `gauntlet/differential/cases/bits.oro java`
- compiler output changed — `gauntlet/differential/cases/bits.oro js`
- compiler output changed — `gauntlet/differential/cases/bits.oro windows`
- new source — `gauntlet/differential/cases/fnv32.oro go`
- new source — `gauntlet/differential/cases/fnv32.oro java`
- new source — `gauntlet/differential/cases/fnv32.oro js`
- new source — `gauntlet/differential/cases/fnv32.oro windows`
- new source — `gauntlet/differential/cases/fnv64.oro go`
- new source — `gauntlet/differential/cases/fnv64.oro java`
- new source — `gauntlet/differential/cases/fnv64.oro js`
- new source — `gauntlet/differential/cases/fnv64.oro windows`

## 2026-10-27 — on eb28bd3, with uncommitted changes

**Reason:** ADR 0083 stage 3: the JVM's unsigned word (a long read unsigned); fnv64 now emits on Java; fnv64-fold exercises >> and & in the unsigned word; indexed template holes

592 runs: 327 emitted, 265 refused; 2372 of 2429 integer operations bounded, 363 of 386 loops proven. compiler pass, differential pass, tooling skip.

5 change(s):

- new source — `gauntlet/differential/cases/fnv64-fold.oro go`
- new source — `gauntlet/differential/cases/fnv64-fold.oro java`
- new source — `gauntlet/differential/cases/fnv64-fold.oro js`
- new source — `gauntlet/differential/cases/fnv64-fold.oro windows`
- now emits — `gauntlet/differential/cases/fnv64.oro java`

## 2026-10-27 — on 94d5473, with uncommitted changes

**Reason:** ADR 0083 stage 4: the JVM holds 0..255 in a byte read unsigned (b & 0xFF), not a short[]; files are the host's byte[], uncopied. Measured: JsonTree GEN 4.96-4.98us against 4.97-5.23 (no slower); JsonTok GEN alone equal in its fast window (8.06us) and 3.5% slower in its JIT-degraded steady state (23.3 vs 22.5us), under the noise floor; bytes-table case added

596 runs: 331 emitted, 265 refused; 2392 of 2449 integer operations bounded, 371 of 394 loops proven. compiler pass, differential pass, tooling skip.

11 change(s):

- emitted text changed — `examples/errors/ignore.oro java`
- emitted text changed — `examples/io/count.oro java`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/kara/workspace.oro java`
- new source — `gauntlet/differential/cases/bytes-table.oro go`
- new source — `gauntlet/differential/cases/bytes-table.oro java`
- new source — `gauntlet/differential/cases/bytes-table.oro js`
- new source — `gauntlet/differential/cases/bytes-table.oro windows`

## 2026-10-27 — on 1a7fb50, with uncommitted changes

**Reason:** ADR 0083 stage 5: examples/hash (fnv, crc32); JavaScript holds integer tables in typed arrays (JsonTok NATIVE 7.99-8.11us against 8.15-8.20, JsonTree 8.45-8.55 against 8.62-8.70: no slower) and computes >> as >>> or >> where the operands are proven in an int32 window (hash CRC-32 2.72x to 1.00x hand-written); realizations chosen by operand and result facts; a remainder of an opaque dividend and the language's & are atoms of the refinement layer

604 runs: 336 emitted, 268 refused; 2607 of 2664 integer operations bounded, 388 of 411 loops proven. compiler pass, differential pass, tooling skip.

17 change(s):

- emitted text changed — `examples/big/limbs.oro js`
- new source — `examples/hash/crc32.oro go`
- new source — `examples/hash/crc32.oro java`
- new source — `examples/hash/crc32.oro js`
- new source — `examples/hash/crc32.oro windows`
- new source — `examples/hash/fnv.oro go`
- new source — `examples/hash/fnv.oro java`
- new source — `examples/hash/fnv.oro js`
- new source — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/freq.oro js`
- emitted text changed — `examples/io/jsonfmt.oro js`
- emitted text changed — `examples/io/roundtrip.oro js`
- emitted text changed — `examples/kara/workspace.oro js`
- emitted text changed — `gauntlet/differential/cases/bits.oro js`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro js`
- compiler output changed — `gauntlet/differential/cases/fnv64-fold.oro js`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro js`

## 2026-10-28 — on 6b04ee0, with uncommitted changes

**Reason:** ADR 0083: JavaScript's split pair (ir/pairs.go); FNV-1a 64 now emits on JavaScript (0.80 of the hand-written split pair); pairs case; the hash programs' hex printer takes digits by x >> 4

608 runs: 341 emitted, 267 refused; 2753 of 2803 integer operations bounded, 396 of 419 loops proven. compiler pass, differential pass, tooling skip.

18 change(s):

- emitted text changed — `examples/hash/crc32.oro go`
- compiler output changed — `examples/hash/crc32.oro go`
- emitted text changed — `examples/hash/crc32.oro java`
- compiler output changed — `examples/hash/crc32.oro java`
- emitted text changed — `examples/hash/crc32.oro js`
- compiler output changed — `examples/hash/crc32.oro js`
- emitted text changed — `examples/hash/fnv.oro go`
- compiler output changed — `examples/hash/fnv.oro go`
- emitted text changed — `examples/hash/fnv.oro java`
- compiler output changed — `examples/hash/fnv.oro java`
- now emits — `examples/hash/fnv.oro js`
- now REFUSED — `gauntlet/differential/cases/bits-edges.oro js`
- now emits — `gauntlet/differential/cases/fnv64-fold.oro js`
- now emits — `gauntlet/differential/cases/fnv64.oro js`
- new source — `gauntlet/differential/cases/pairs.oro go`
- new source — `gauntlet/differential/cases/pairs.oro java`
- new source — `gauntlet/differential/cases/pairs.oro js`
- new source — `gauntlet/differential/cases/pairs.oro windows`

## 2026-10-30 — on 33890a2, with uncommitted changes

**Reason:** ADR 0084's portable part (views-2026-10-30): new sources examples/pe, lib/bytes, the codecs case; roundtrip.oro calls os.ReadAt. examples/os/wc.oro compiles about 2x slower on go: a rule's index now carries its domain (a soundness hole closed: an index past a rule's end was accepted), and wc's four rules of symbolic length, i < len(av) - 2, are relations only the refinement layer decides, whose walk wc did not need before. Literal lengths are ranges and cost nothing. For hamza's review

620 runs: 352 emitted, 268 refused; 4008 of 4060 integer operations bounded, 476 of 499 loops proven. compiler pass, differential pass, tooling skip.

18 change(s):

- emitted text changed — `examples/io/roundtrip.oro go`
- compiler output changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/roundtrip.oro java`
- compiler output changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/roundtrip.oro js`
- compiler output changed — `examples/io/roundtrip.oro js`
- new source — `examples/pe/pe.oro go`
- new source — `examples/pe/pe.oro java`
- new source — `examples/pe/pe.oro js`
- new source — `examples/pe/pe.oro windows`
- new source — `gauntlet/differential/cases/codecs.oro go`
- new source — `gauntlet/differential/cases/codecs.oro java`
- new source — `gauntlet/differential/cases/codecs.oro js`
- new source — `gauntlet/differential/cases/codecs.oro windows`
- new source — `lib/bytes.oro go`
- new source — `lib/bytes.oro java`
- new source — `lib/bytes.oro js`
- new source — `lib/bytes.oro windows`

1 compile(s) accepted SLOWER — compile time 1.00x the baseline (median of 11 compiles over 300 ms); a second sweep kept 1 of 1 suspect(s); paired serially against the baseline's binary (273f3f8), 1 confirmed:

- `examples/os/wc.oro go` 1578 → 3468 ms, 2.20x; paired 812 → 1484 ms, 1.83x

## 2026-11-01 — on 84a81aa, with uncommitted changes

**Reason:** ADR 0086 numbers.md part 3: two new sources, examples/num/ledger.oro and lib/num.oro, emitted on go, js and java (refused on windows, which has no ReadFile or print_line); every existing program byte-identical; every new operation and loop proven

628 runs: 359 emitted, 269 refused; 4773 of 4825 integer operations bounded, 497 of 520 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- new source — `examples/num/ledger.oro go`
- new source — `examples/num/ledger.oro java`
- new source — `examples/num/ledger.oro js`
- new source — `examples/num/ledger.oro windows`
- new source — `lib/num.oro go`
- new source — `lib/num.oro java`
- new source — `lib/num.oro js`
- new source — `lib/num.oro windows`

## 2026-11-01 — on be99ae2, with uncommitted changes

**Reason:** ADR 0086 step 1 part 4: doubles. dot, centroid and search are one source each in the language's numbers, their per-target copies removed; generic, report and smooth use round(F64, …) and the scope, Go's product now float64(x*y), which stops fusion; the new differential case f64-round; every other program's emission unchanged

608 runs: 366 emitted, 242 refused; 4801 of 4853 integer operations bounded, 502 of 525 loops proven. compiler pass, differential pass, tooling pass.

73 change(s):

- source removed — `examples/native/centroid-go.oro go`
- source removed — `examples/native/centroid-go.oro java`
- source removed — `examples/native/centroid-go.oro js`
- source removed — `examples/native/centroid-go.oro windows`
- source removed — `examples/native/centroid-java.oro go`
- source removed — `examples/native/centroid-java.oro java`
- source removed — `examples/native/centroid-java.oro js`
- source removed — `examples/native/centroid-java.oro windows`
- source removed — `examples/native/centroid-js.oro go`
- source removed — `examples/native/centroid-js.oro java`
- source removed — `examples/native/centroid-js.oro js`
- source removed — `examples/native/centroid-js.oro windows`
- new source — `examples/native/centroid.oro go`
- new source — `examples/native/centroid.oro java`
- new source — `examples/native/centroid.oro js`
- new source — `examples/native/centroid.oro windows`
- source removed — `examples/native/dot-go.oro go`
- source removed — `examples/native/dot-go.oro java`
- source removed — `examples/native/dot-go.oro js`
- source removed — `examples/native/dot-go.oro windows`
- source removed — `examples/native/dot-java.oro go`
- source removed — `examples/native/dot-java.oro java`
- source removed — `examples/native/dot-java.oro js`
- source removed — `examples/native/dot-java.oro windows`
- source removed — `examples/native/dot-js.oro go`
- source removed — `examples/native/dot-js.oro java`
- source removed — `examples/native/dot-js.oro js`
- source removed — `examples/native/dot-js.oro windows`
- new source — `examples/native/dot.oro go`
- new source — `examples/native/dot.oro java`
- new source — `examples/native/dot.oro js`
- new source — `examples/native/dot.oro windows`
- emitted text changed — `examples/native/generic-js.oro js`
- emitted text changed — `examples/native/report-go.oro go`
- compiler output changed — `examples/native/report-go.oro java`
- compiler output changed — `examples/native/report-go.oro js`
- compiler output changed — `examples/native/report-go.oro windows`
- compiler output changed — `examples/native/report-java.oro go`
- compiler output changed — `examples/native/report-java.oro js`
- compiler output changed — `examples/native/report-java.oro windows`
- compiler output changed — `examples/native/report-js.oro go`
- compiler output changed — `examples/native/report-js.oro java`
- emitted text changed — `examples/native/report-js.oro js`
- compiler output changed — `examples/native/report-js.oro js`
- compiler output changed — `examples/native/report-js.oro windows`
- source removed — `examples/native/search-go.oro go`
- source removed — `examples/native/search-go.oro java`
- source removed — `examples/native/search-go.oro js`
- source removed — `examples/native/search-go.oro windows`
- source removed — `examples/native/search-java.oro go`
- source removed — `examples/native/search-java.oro java`
- source removed — `examples/native/search-java.oro js`
- source removed — `examples/native/search-java.oro windows`
- source removed — `examples/native/search-js.oro go`
- source removed — `examples/native/search-js.oro java`
- source removed — `examples/native/search-js.oro js`
- source removed — `examples/native/search-js.oro windows`
- new source — `examples/native/search.oro go`
- new source — `examples/native/search.oro java`
- new source — `examples/native/search.oro js`
- new source — `examples/native/search.oro windows`
- now emits — `examples/native/smooth-go.oro java`
- now emits — `examples/native/smooth-go.oro js`
- compiler output changed — `examples/native/smooth-go.oro windows`
- compiler output changed — `examples/native/smooth-java.oro go`
- compiler output changed — `examples/native/smooth-java.oro js`
- compiler output changed — `examples/native/smooth-java.oro windows`
- emitted text changed — `examples/native/smooth-js.oro js`
- compiler output changed — `examples/native/smooth-js.oro js`
- new source — `gauntlet/differential/cases/f64-round.oro go`
- new source — `gauntlet/differential/cases/f64-round.oro java`
- new source — `gauntlet/differential/cases/f64-round.oro js`
- new source — `gauntlet/differential/cases/f64-round.oro windows`

## 2026-11-01 — on bae71f5, with uncommitted changes

**Reason:** ADR 0087: a result's set is a claim by its ends inside the word; the interval domain keeps a product's sign with an unbounded factor (mulInf), so collatz's and kara/core's refusals report [6, +inf] and [0, +inf] where they reported [-inf, +inf]; both still refused for the same unproven operation

608 runs: 366 emitted, 242 refused; 4801 of 4853 integer operations bounded, 502 of 525 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- compiler output changed — `examples/int/collatz.oro go`
- compiler output changed — `examples/kara/core.oro go`

## 2026-11-02 — on 11b187b, with uncommitted changes

**Reason:** windows-llvm joins the sweep (ADR 0080, llvm-2026-11-02): every source emitted or refused on the LLVM printer; lib/win/print.oro new on every target; no existing output changed

765 runs: 426 emitted, 339 refused; 5023 of 5090 integer operations bounded, 557 of 580 loops proven. compiler pass, differential pass, tooling pass.

157 change(s):

- new source — `examples/big/fact-limbs.oro windows-llvm`
- new source — `examples/big/fact.oro windows-llvm`
- new source — `examples/big/fib.oro windows-llvm`
- new source — `examples/big/limbs.oro windows-llvm`
- new source — `examples/big/pair.oro windows-llvm`
- new source — `examples/big/power.oro windows-llvm`
- new source — `examples/big/render.oro windows-llvm`
- new source — `examples/dot.oro windows-llvm`
- new source — `examples/errors/discard.oro windows-llvm`
- new source — `examples/errors/expect.oro windows-llvm`
- new source — `examples/errors/ignore.oro windows-llvm`
- new source — `examples/errors/slots.oro windows-llvm`
- new source — `examples/hash/crc32.oro windows-llvm`
- new source — `examples/hash/fnv.oro windows-llvm`
- new source — `examples/hello.oro windows-llvm`
- new source — `examples/int/collatz.oro windows-llvm`
- new source — `examples/int/digit-sum.oro windows-llvm`
- new source — `examples/int/fib.oro windows-llvm`
- new source — `examples/int/gcd.oro windows-llvm`
- new source — `examples/int/power.oro windows-llvm`
- new source — `examples/int/sum-range.oro windows-llvm`
- new source — `examples/io/count.oro windows-llvm`
- new source — `examples/io/freq.oro windows-llvm`
- new source — `examples/io/jsonfmt.oro windows-llvm`
- new source — `examples/io/roundtrip.oro windows-llvm`
- new source — `examples/io/wc.oro windows-llvm`
- new source — `examples/json/tokenize.oro windows-llvm`
- new source — `examples/json/tree.oro windows-llvm`
- new source — `examples/kara/core.oro windows-llvm`
- new source — `examples/kara/workspace.oro windows-llvm`
- new source — `examples/lines/ages.oro windows-llvm`
- new source — `examples/lines/lines.oro windows-llvm`
- new source — `examples/lines/shape.oro windows-llvm`
- new source — `examples/map/dynamic.oro windows-llvm`
- new source — `examples/match/runs.oro windows-llvm`
- new source — `examples/modules.oro windows-llvm`
- new source — `examples/native/centroid.oro windows-llvm`
- new source — `examples/native/divmod-go.oro windows-llvm`
- new source — `examples/native/divmod-java.oro windows-llvm`
- new source — `examples/native/dot.oro windows-llvm`
- new source — `examples/native/filter-go.oro windows-llvm`
- new source — `examples/native/generic-go.oro windows-llvm`
- new source — `examples/native/generic-java.oro windows-llvm`
- new source — `examples/native/generic-js.oro windows-llvm`
- new source — `examples/native/hello-win.oro windows-llvm`
- new source — `examples/native/report-go.oro windows-llvm`
- new source — `examples/native/report-java.oro windows-llvm`
- new source — `examples/native/report-js.oro windows-llvm`
- new source — `examples/native/search.oro windows-llvm`
- new source — `examples/native/shortcircuit-go.oro windows-llvm`
- new source — `examples/native/shortcircuit-win.oro windows-llvm`
- new source — `examples/native/sieve-java.oro windows-llvm`
- new source — `examples/native/sieve-js.oro windows-llvm`
- new source — `examples/native/sieve-win-bench.oro windows-llvm`
- new source — `examples/native/sieve-win.oro windows-llvm`
- new source — `examples/native/smooth-go.oro windows-llvm`
- new source — `examples/native/smooth-java.oro windows-llvm`
- new source — `examples/native/smooth-js.oro windows-llvm`
- new source — `examples/native/wordcount-go.oro windows-llvm`
- new source — `examples/native/wordcount-java.oro windows-llvm`
- new source — `examples/native/wordcount-js.oro windows-llvm`
- new source — `examples/num/ledger.oro windows-llvm`
- new source — `examples/os/du.oro windows-llvm`
- new source — `examples/os/ls.oro windows-llvm`
- new source — `examples/os/wc.oro windows-llvm`
- new source — `examples/pe/pe.oro windows-llvm`
- new source — `examples/smooth.oro windows-llvm`
- new source — `examples/sum/parse.oro windows-llvm`
- new source — `examples/table/alloc.oro windows-llvm`
- new source — `examples/table/dot.oro windows-llvm`
- new source — `examples/table/sieve-win.oro windows-llvm`
- new source — `examples/table/sieve.oro windows-llvm`
- new source — `examples/tally/host-go.oro windows-llvm`
- new source — `examples/tally/host-java.oro windows-llvm`
- new source — `examples/tally/tally.oro windows-llvm`
- new source — `examples/u128/factorials.oro windows-llvm`
- new source — `gauntlet/differential/cases/alloc-copies.oro windows-llvm`
- new source — `gauntlet/differential/cases/array-literal.oro windows-llvm`
- new source — `gauntlet/differential/cases/big-divmod.oro windows-llvm`
- new source — `gauntlet/differential/cases/big-fib.oro windows-llvm`
- new source — `gauntlet/differential/cases/big-limbs.oro windows-llvm`
- new source — `gauntlet/differential/cases/big-mul.oro windows-llvm`
- new source — `gauntlet/differential/cases/big-negmid.oro windows-llvm`
- new source — `gauntlet/differential/cases/big-select.oro windows-llvm`
- new source — `gauntlet/differential/cases/big-sign.oro windows-llvm`
- new source — `gauntlet/differential/cases/big-subdiv.oro windows-llvm`
- new source — `gauntlet/differential/cases/bits-edges.oro windows-llvm`
- new source — `gauntlet/differential/cases/bits.oro windows-llvm`
- new source — `gauntlet/differential/cases/buffer-swap.oro windows-llvm`
- new source — `gauntlet/differential/cases/build-zero.oro windows-llvm`
- new source — `gauntlet/differential/cases/bytes-table.oro windows-llvm`
- new source — `gauntlet/differential/cases/codecs.oro windows-llvm`
- new source — `gauntlet/differential/cases/expect.oro windows-llvm`
- new source — `gauntlet/differential/cases/f64-round.oro windows-llvm`
- new source — `gauntlet/differential/cases/fnv32.oro windows-llvm`
- new source — `gauntlet/differential/cases/fnv64-fold.oro windows-llvm`
- new source — `gauntlet/differential/cases/fnv64.oro windows-llvm`
- new source — `gauntlet/differential/cases/json-tokenize.oro windows-llvm`
- new source — `gauntlet/differential/cases/json-tree.oro windows-llvm`
- new source — `gauntlet/differential/cases/len-bounded.oro windows-llvm`
- new source — `gauntlet/differential/cases/limb-subdiv.oro windows-llvm`
- new source — `gauntlet/differential/cases/local-case.oro windows-llvm`
- new source — `gauntlet/differential/cases/local-cells.oro windows-llvm`
- new source — `gauntlet/differential/cases/local-tables.oro windows-llvm`
- new source — `gauntlet/differential/cases/local-zero.oro windows-llvm`
- new source — `gauntlet/differential/cases/loop-counter.oro windows-llvm`
- new source — `gauntlet/differential/cases/map-dynamic.oro windows-llvm`
- new source — `gauntlet/differential/cases/map-keys.oro windows-llvm`
- new source — `gauntlet/differential/cases/map-len.oro windows-llvm`
- new source — `gauntlet/differential/cases/map-static.oro windows-llvm`
- new source — `gauntlet/differential/cases/match.oro windows-llvm`
- new source — `gauntlet/differential/cases/merge-sort.oro windows-llvm`
- new source — `gauntlet/differential/cases/narrow-from-wide.oro windows-llvm`
- new source — `gauntlet/differential/cases/negative-zero.oro windows-llvm`
- new source — `gauntlet/differential/cases/pairs.oro windows-llvm`
- new source — `gauntlet/differential/cases/prod-count.oro windows-llvm`
- new source — `gauntlet/differential/cases/prod-loop.oro windows-llvm`
- new source — `gauntlet/differential/cases/prod-two.oro windows-llvm`
- new source — `gauntlet/differential/cases/product.oro windows-llvm`
- new source — `gauntlet/differential/cases/read-loop.oro windows-llvm`
- new source — `gauntlet/differential/cases/render.oro windows-llvm`
- new source — `gauntlet/differential/cases/shift-div.oro windows-llvm`
- new source — `gauntlet/differential/cases/string-escapes.oro windows-llvm`
- new source — `gauntlet/differential/cases/sum-case.oro windows-llvm`
- new source — `gauntlet/differential/cases/sum-slots.oro windows-llvm`
- new source — `gauntlet/differential/cases/table-alloc.oro windows-llvm`
- new source — `gauntlet/differential/cases/table-bool.oro windows-llvm`
- new source — `gauntlet/differential/cases/text-of.oro windows-llvm`
- new source — `gauntlet/differential/cases/try-loop.oro windows-llvm`
- new source — `gauntlet/differential/cases/u128-fact.oro windows-llvm`
- new source — `gauntlet/differential/cases/u128-ops.oro windows-llvm`
- new source — `gauntlet/differential/cases/u64-digits.oro windows-llvm`
- new source — `gauntlet/differential/cases/u64-square.oro windows-llvm`
- new source — `gauntlet/differential/cases/u64-values.oro windows-llvm`
- new source — `gauntlet/differential/cases/unit.oro windows-llvm`
- new source — `gauntlet/differential/cases/utf8-widths.oro windows-llvm`
- new source — `gauntlet/differential/cases/values-product.oro windows-llvm`
- new source — `gauntlet/differential/cases/word-wide-native.oro windows-llvm`
- new source — `gauntlet/differential/cases/word-wide.oro windows-llvm`
- new source — `lib/bytes.oro windows-llvm`
- new source — `lib/io/go.oro windows-llvm`
- new source — `lib/io/java.oro windows-llvm`
- new source — `lib/io/js.oro windows-llvm`
- new source — `lib/num.oro windows-llvm`
- new source — `lib/num/u128.oro windows-llvm`
- new source — `lib/num/vec.oro windows-llvm`
- new source — `lib/os.oro windows-llvm`
- new source — `lib/os/go.oro windows-llvm`
- new source — `lib/os/java.oro windows-llvm`
- new source — `lib/os/js.oro windows-llvm`
- new source — `lib/result.oro windows-llvm`
- new source — `lib/win/fmt.oro windows-llvm`
- new source — `lib/win/print.oro go`
- new source — `lib/win/print.oro java`
- new source — `lib/win/print.oro js`
- new source — `lib/win/print.oro windows`
- new source — `lib/win/print.oro windows-llvm`

## 2026-11-02 — on d3d653c, with uncommitted changes

**Reason:** ADR 0088: windows-llvm states its realizations; llvm.oro is LLVM's operations as they are; / and % total at -1; << the bare shl where the count is proven; lib/win/print guards WriteFile's domain

765 runs: 426 emitted, 339 refused; 5026 of 5093 integer operations bounded, 557 of 580 loops proven. compiler pass, differential pass, tooling pass.

16 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows-llvm`
- emitted text changed — `examples/big/limbs.oro windows-llvm`
- emitted text changed — `examples/errors/expect.oro windows-llvm`
- emitted text changed — `examples/errors/slots.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/bits.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/render.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro windows-llvm`
- emitted text changed — `lib/win/print.oro windows-llvm`
- compiler output changed — `lib/win/print.oro windows-llvm`

## 2026-11-02 — on f4d13c7, with uncommitted changes

**Reason:** ADR 0089: windows-llvm's realizations that are no single LLVM operation are terms over llvm.oro, substituted after the decision; a stated host operation chosen where its domain is proven (via); ¬(a = b) a disequality

765 runs: 425 emitted, 340 refused; 5032 of 5099 integer operations bounded, 557 of 580 loops proven. compiler pass, differential pass, tooling pass.

18 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows-llvm`
- emitted text changed — `examples/big/limbs.oro windows-llvm`
- emitted text changed — `examples/errors/expect.oro windows-llvm`
- emitted text changed — `examples/errors/slots.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows-llvm`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/bits.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows-llvm`
- now REFUSED — `gauntlet/differential/cases/codecs.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows-llvm`
- compiler output changed — `gauntlet/differential/cases/fnv64-fold.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/render.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro windows-llvm`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro windows-llvm`
- emitted text changed — `lib/win/print.oro windows-llvm`

## 2026-11-02 — on f4d13c7, with uncommitted changes

**Reason:** ADR 0089 follow-up: a name realized by a term keeps its checked form, so a trapped operation inside the term prints (codecs under -checked)

765 runs: 426 emitted, 339 refused; 5032 of 5099 integer operations bounded, 557 of 580 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- now emits — `gauntlet/differential/cases/codecs.oro windows-llvm`

## 2026-11-03 — on ca5180f, with uncommitted changes

**Reason:** ADR 0090: a call into ∅ never returns and a host's product is taken apart by its projections; windows-llvm's checked arithmetic, trap_if and crash are terms; legality counted before ι; a trapped result keeps the site's fact met with the word

765 runs: 426 emitted, 339 refused; 5027 of 5093 integer operations bounded, 557 of 580 loops proven. compiler pass, differential pass, tooling pass.

12 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows-llvm`
- emitted text changed — `examples/errors/expect.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows-llvm`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows-llvm`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows-llvm`
- compiler output changed — `gauntlet/differential/cases/fnv64-fold.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/render.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro windows-llvm`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro windows-llvm`

## 2026-11-03 — on 212a29d, with uncommitted changes

**Reason:** plan item 8: / is decided like + (|a/b| <= |a|, equality iff |b| = 1, so only -2^63 / -1 leaves the word), its transfer exact by the divisor's sign regions; checked forms on Go, the JVM, x86 and LLVM; MASM's irem answers 0 at -2^63 % -1 instead of #DE; three programs dividing an unbounded Int narrowed to the symmetric word; quotient-corner added

770 runs: 426 emitted, 344 refused; 5212 of 5289 integer operations bounded, 557 of 580 loops proven. compiler pass, differential pass, tooling skip.

91 change(s):

- compiler output changed — `examples/big/fact-limbs.oro windows`
- compiler output changed — `examples/big/fact-limbs.oro windows-llvm`
- compiler output changed — `examples/big/limbs.oro go`
- compiler output changed — `examples/big/limbs.oro java`
- compiler output changed — `examples/big/limbs.oro js`
- compiler output changed — `examples/big/limbs.oro windows`
- compiler output changed — `examples/big/limbs.oro windows-llvm`
- compiler output changed — `examples/big/power.oro go`
- compiler output changed — `examples/big/power.oro java`
- compiler output changed — `examples/big/power.oro js`
- compiler output changed — `examples/big/render.oro go`
- compiler output changed — `examples/big/render.oro java`
- compiler output changed — `examples/big/render.oro js`
- emitted text changed — `examples/big/render.oro windows`
- compiler output changed — `examples/big/render.oro windows`
- compiler output changed — `examples/big/render.oro windows-llvm`
- compiler output changed — `examples/errors/expect.oro go`
- compiler output changed — `examples/errors/expect.oro java`
- compiler output changed — `examples/errors/expect.oro js`
- compiler output changed — `examples/errors/expect.oro windows`
- compiler output changed — `examples/errors/expect.oro windows-llvm`
- compiler output changed — `examples/int/collatz.oro go`
- compiler output changed — `examples/int/digit-sum.oro go`
- compiler output changed — `examples/int/power.oro go`
- compiler output changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro js`
- compiler output changed — `examples/io/roundtrip.oro go`
- compiler output changed — `examples/io/roundtrip.oro java`
- compiler output changed — `examples/io/roundtrip.oro js`
- compiler output changed — `examples/lines/ages.oro go`
- compiler output changed — `examples/match/runs.oro go`
- emitted text changed — `examples/native/divmod-go.oro go`
- compiler output changed — `examples/native/divmod-go.oro go`
- emitted text changed — `examples/native/divmod-java.oro java`
- compiler output changed — `examples/native/divmod-java.oro java`
- compiler output changed — `examples/native/shortcircuit-go.oro go`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/sieve-win-bench.oro windows`
- compiler output changed — `examples/native/sieve-win-bench.oro windows`
- emitted text changed — `examples/native/sieve-win.oro windows`
- compiler output changed — `examples/native/sieve-win.oro windows`
- compiler output changed — `examples/num/ledger.oro go`
- compiler output changed — `examples/num/ledger.oro java`
- compiler output changed — `examples/num/ledger.oro js`
- compiler output changed — `examples/pe/pe.oro go`
- compiler output changed — `examples/pe/pe.oro java`
- compiler output changed — `examples/pe/pe.oro js`
- emitted text changed — `examples/sum/parse.oro go`
- compiler output changed — `examples/sum/parse.oro go`
- emitted text changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/u128/factorials.oro go`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro js`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro windows-llvm`
- new source — `gauntlet/differential/cases/quotient-corner.oro go`
- new source — `gauntlet/differential/cases/quotient-corner.oro java`
- new source — `gauntlet/differential/cases/quotient-corner.oro js`
- new source — `gauntlet/differential/cases/quotient-corner.oro windows`
- new source — `gauntlet/differential/cases/quotient-corner.oro windows-llvm`
- compiler output changed — `gauntlet/differential/cases/render.oro go`
- compiler output changed — `gauntlet/differential/cases/render.oro java`
- compiler output changed — `gauntlet/differential/cases/render.oro js`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro windows-llvm`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro go`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro go`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro java`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro java`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro js`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro windows`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro windows`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro windows-llvm`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro windows-llvm`
- compiler output changed — `lib/num/u128.oro go`
- emitted text changed — `lib/win/fmt.oro windows`
- compiler output changed — `lib/win/fmt.oro windows`
- compiler output changed — `lib/win/print.oro windows-llvm`

## 2026-11-03 — on 212a29d, with uncommitted changes

**Reason:** quotient-corner states its domain, n in 0..2^20, so the sweep emits it; on js its divisor is not a constant and ir/pairs refuses it as not built, where constArg read a nil constant and panicked

770 runs: 430 emitted, 340 refused; 5228 of 5305 integer operations bounded, 557 of 580 loops proven. compiler pass, differential pass, tooling skip.

1 change(s):

- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro js`

## 2026-11-04 — on 8ac2003, with uncommitted changes

**Reason:** MASM retired (ADR 0080 item 5): windows prints LLVM IR; a string carries a NUL after its bytes, so it is Win32's C string; ported programs emit on windows; MASM-only sources removed

604 runs: 367 emitted, 237 refused; 4983 of 5043 integer operations bounded, 489 of 513 loops proven. compiler pass, differential pass, tooling skip.

30 change(s):

- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/slots.oro windows`
- compiler output changed — `examples/native/hello-win.oro go`
- compiler output changed — `examples/native/hello-win.oro java`
- compiler output changed — `examples/native/hello-win.oro js`
- now emits — `examples/native/hello-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro go`
- compiler output changed — `examples/native/shortcircuit-win.oro java`
- compiler output changed — `examples/native/shortcircuit-win.oro js`
- now emits — `examples/native/shortcircuit-win.oro windows`
- source removed — `examples/native/sieve-win-bench.oro go`
- source removed — `examples/native/sieve-win-bench.oro java`
- source removed — `examples/native/sieve-win-bench.oro js`
- source removed — `examples/native/sieve-win-bench.oro windows`
- source removed — `examples/native/sieve-win.oro go`
- source removed — `examples/native/sieve-win.oro java`
- source removed — `examples/native/sieve-win.oro js`
- source removed — `examples/native/sieve-win.oro windows`
- compiler output changed — `examples/table/sieve-win.oro go`
- compiler output changed — `examples/table/sieve-win.oro java`
- compiler output changed — `examples/table/sieve-win.oro js`
- now emits — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/string-escapes.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- source removed — `lib/win/fmt.oro go`
- source removed — `lib/win/fmt.oro java`
- source removed — `lib/win/fmt.oro js`
- source removed — `lib/win/fmt.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-04 — on e4cab11, with uncommitted changes

**Reason:** ADR 0091 and 0092: nulfree in Σ_L and its case; a table's storage is an IR operation and the allocator a term over kernel32 and Σ_LLVM, inlined at each table (the sieve measured unchanged, 0.68 of hand-written MASM)

608 runs: 371 emitted, 237 refused; 4999 of 5059 integer operations bounded, 492 of 516 loops proven. compiler pass, differential pass, tooling skip.

18 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- new source — `gauntlet/differential/cases/nulfree.oro go`
- new source — `gauntlet/differential/cases/nulfree.oro java`
- new source — `gauntlet/differential/cases/nulfree.oro js`
- new source — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-04 — on 1641719, with uncommitted changes

**Reason:** ADR 0093: the LLVM layer glued into windows; the crash is Σ_OS's write_err and exit, each write getting its handle; refusals name llvm/str

608 runs: 371 emitted, 237 refused; 4999 of 5059 integer operations bounded, 492 of 516 loops proven. compiler pass, differential pass, tooling skip.

13 change(s):

- emitted text changed — `examples/errors/expect.oro windows`
- compiler output changed — `examples/native/hello-win.oro go`
- compiler output changed — `examples/native/hello-win.oro java`
- compiler output changed — `examples/native/hello-win.oro js`
- compiler output changed — `examples/native/shortcircuit-win.oro go`
- compiler output changed — `examples/native/shortcircuit-win.oro java`
- compiler output changed — `examples/native/shortcircuit-win.oro js`
- compiler output changed — `examples/table/sieve-win.oro go`
- compiler output changed — `examples/table/sieve-win.oro java`
- compiler output changed — `examples/table/sieve-win.oro js`
- compiler output changed — `lib/win/print.oro go`
- compiler output changed — `lib/win/print.oro java`
- compiler output changed — `lib/win/print.oro js`

## 2026-11-05 — on a314bab, with uncommitted changes

**Reason:** ADR 0094: Win32 calls derived from C prototypes by the C ABI; register names only, the instructions identical

608 runs: 371 emitted, 237 refused; 4999 of 5059 integer operations bounded, 492 of 516 loops proven. compiler pass, differential pass, tooling skip.

14 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-06 — on 75fa4e5, with uncommitted changes

**Reason:** 6b′ step 3, the unsigned word on windows (llvm64-2026-11-06): U₆₄ as i64 read unsigned; fnv64, fnv64-fold, pairs, codecs, u64-digits, u64-square and u64-values run there (the u64 cases on java too, their skip stale since bits-2026-10-27); a comparison the facts decide is its constant; print_int claims ℤ and is inlined (no longer emitted alone; 20 digit steps, so sieve-win and shortcircuit-win compare k with 19)

608 runs: 373 emitted, 235 refused; 4999 of 5053 integer operations bounded, 493 of 517 loops proven. compiler pass, differential pass, tooling pass.

14 change(s):

- compiler output changed — `examples/big/fact.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/power.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- compiler output changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- now emits — `gauntlet/differential/cases/fnv64.oro windows`
- now emits — `gauntlet/differential/cases/pairs.oro windows`
- emitted text changed — `lib/win/print.oro windows`
- compiler output changed — `lib/win/print.oro windows`

## 2026-11-06 — on 2d98293, with uncommitted changes

**Reason:** 6b′ step 3, F64's roundings on windows (llvmf64-2026-11-06): Σ_LLVM's fadd fsub fmul fdiv sitofp with their ensures, a comparison realized at its sort (fcmp at F64); dot, centroid and smooth-go now emit on windows, and search's comparison is fcmp ogt where the baseline printed icmp sgt double, which clang refuses

608 runs: 376 emitted, 232 refused; 5009 of 5063 integer operations bounded, 497 of 521 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- now emits — `examples/native/centroid.oro windows`
- now emits — `examples/native/dot.oro windows`
- emitted text changed — `examples/native/search.oro windows`
- now emits — `examples/native/smooth-go.oro windows`

## 2026-11-07 — on 824586d, with uncommitted changes

**Reason:** 6b′ step 3, big_str on windows (ADR 0095, llvm-render-2026-11-07): ι : (B₇)* ↪ Σ*, ascii(b, lo, n), in Σ_L on four targets; render per representation (the limb library's on limbs, the word's digit loop in the word); per-loop widening thresholds; the limb rung's trap crashes with the bound's reason on windows. big-mul, big-negmid, big-select, big-subdiv, word-wide now emit there; fact-limbs, big-divmod, render carry the crash's reason; counts 5,120 of 5,174 and 522 of 546

612 runs: 386 emitted, 226 refused; 5120 of 5174 integer operations bounded, 522 of 546 loops proven. compiler pass, differential pass, tooling pass.

14 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- new source — `gauntlet/differential/cases/ascii.oro go`
- new source — `gauntlet/differential/cases/ascii.oro java`
- new source — `gauntlet/differential/cases/ascii.oro js`
- new source — `gauntlet/differential/cases/ascii.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- now emits — `gauntlet/differential/cases/big-fib.oro windows`
- now emits — `gauntlet/differential/cases/big-mul.oro windows`
- now emits — `gauntlet/differential/cases/big-negmid.oro windows`
- now emits — `gauntlet/differential/cases/big-select.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro windows`
- now emits — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- now emits — `gauntlet/differential/cases/word-wide.oro windows`

3 compile(s) recorded FASTER:

- `examples/io/freq.oro go` 20906 → 13187 ms, 0.63x
- `examples/io/freq.oro js` 20750 → 12671 ms, 0.61x
- `examples/io/freq.oro java` 21375 → 14093 ms, 0.66x

## 2026-11-09 — on 3576918, with uncommitted changes

**Reason:** R1a, a table released at its death on windows (ADR 0096, release-2026-11-09): ownership by birth, one move and borrow, decided by the IR's liveness; release(storage(t), len t, w) over Σ_OS's release (VirtualFree/HeapFree by region's rule); W11; fact max_len 2^47-9. 14 windows programs gain their releases; counts unchanged; the sieve 1.007x

612 runs: 386 emitted, 226 refused; 5120 of 5174 integer operations bounded, 522 of 546 loops proven. compiler pass, differential pass, tooling pass.

14 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-09 — on a75d0c9, with uncommitted changes

**Reason:** R1b, a dead table's storage reused by the next table of its size (ADR 0096, reuse-2026-11-09): linear tokens, local and across back edges, reuse/discard over Σ_OS's zero (RtlZeroMemory), W12; 7 limb programs and the sieve take tokens; counts unchanged; the sieve 0.89x

612 runs: 386 emitted, 226 refused; 5120 of 5174 integer operations bounded, 522 of 546 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-11-09 — on a170386, with uncommitted changes

**Reason:** R1c replaced by fill elision (ADR 0097, fill-2026-11-09): region = zero ∘ region_raw; a rule, an array literal, and a build proven by the written prefix take alloc-raw/reuse-raw; 16 windows programs; counts unchanged; the limb loop at the no-zeroing bound

612 runs: 386 emitted, 226 refused; 5120 of 5174 integer operations bounded, 522 of 546 loops proven. compiler pass, differential pass, tooling pass.

16 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-09 — on 3e3b82c, with uncommitted changes

**Reason:** R2, Z(V_n), signed limbs (ADR 0098, signlimbs-2026-11-09): a signed set above the word on a target with no bignum is a sign entry over the magnitude, every operation derived from the magnitudes'. big-sign now emits on windows (it was refused there), big-signed-ops is new on four targets and agrees with Python; every added operation and loop is proven (counts 5,943 of 5,997 and 866 of 890, the unproven 54 and 24 unchanged). big-sign's windows compile is 687 ms against a refusal's 15: linear in its 19,399 emitted lines, each limb instance inlined at its use (not next: an instance emitted once as a function). No benchmark program changed.

616 runs: 391 emitted, 225 refused; 5943 of 5997 integer operations bounded, 866 of 890 loops proven. compiler pass, differential pass, tooling skip.

5 change(s):

- now emits — `gauntlet/differential/cases/big-sign.oro windows`
- new source — `gauntlet/differential/cases/big-signed-ops.oro go`
- new source — `gauntlet/differential/cases/big-signed-ops.oro java`
- new source — `gauntlet/differential/cases/big-signed-ops.oro js`
- new source — `gauntlet/differential/cases/big-signed-ops.oro windows`

1 compile(s) accepted SLOWER — compile time 1.00x the baseline (median of 20 compiles over 300 ms); a second sweep kept 3 of 3 suspect(s); paired serially against the baseline's binary (5134167), 1 confirmed, gauntlet/differential/cases/big-negmid.oro windows cleared at 1.06x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 0.87x paired:

- `gauntlet/differential/cases/big-sign.oro windows` 31 → 1671 ms, 53.93x; paired 15 → 718 ms, 46.00x

## 2026-11-09 — on 93f928e, with uncommitted changes

**Reason:** R3a (signfuse-2026-11-09): the signed sum on fixed limbs as one recurrence, x + σ·y with carries in {−1, 0, 1}, the sign case data inside the build (a conditional commutes with a table's construction), sof and smul_small fused likewise; the written-prefix theorem on each path of a terminator tree, counts equal by congruence. Only big-sign and big-signed-ops change, on windows, agreeing on four targets; counts 5,656 of 5,710 and 638 of 662, the unproven 54 and 24 unchanged; both compile faster (0.64x, 0.62x). 10^7 signed additions 214 ms, were 1,219.

616 runs: 391 emitted, 225 refused; 5656 of 5710 integer operations bounded, 638 of 662 loops proven. compiler pass, differential pass, tooling skip.

4 change(s):

- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro windows`

2 compile(s) recorded FASTER:

- `gauntlet/differential/cases/big-sign.oro windows` 1671 → 1000 ms, 0.60x
- `gauntlet/differential/cases/big-signed-ops.oro windows` 3296 → 1906 ms, 0.58x

## 2026-11-09 — on a81ac96, with uncommitted changes

**Reason:** R3b (natnum-2026-11-10, ADR 0099): K(ℕ*), numerals of any length in base 2^32 with the signed size last, on a target with no bignum for an unbounded set; big-str's argument demanded on every target (render is ℤ's); Houdini's frame template both ways. Only the new case big-nat-ops changes, a new source on four targets agreeing with Python; big-fib now runs on windows and agrees; no existing emission changed; counts unchanged at 5,656 of 5,710 and 638 of 662.

620 runs: 395 emitted, 225 refused; 5656 of 5710 integer operations bounded, 638 of 662 loops proven. compiler pass, differential pass, tooling skip.

4 change(s):

- new source — `gauntlet/differential/cases/big-nat-ops.oro go`
- new source — `gauntlet/differential/cases/big-nat-ops.oro java`
- new source — `gauntlet/differential/cases/big-nat-ops.oro js`
- new source — `gauntlet/differential/cases/big-nat-ops.oro windows`

## 2026-11-10 — on 4fa4c02, with uncommitted changes

**Reason:** R3c (natdiv-2026-11-10, ADR 0099): Algorithm D on K(ℕ*), and a bounded program the fixed limbs cannot finish moves to K(ℕ*) whole with its set enforced by sign and bit length; HoldsZ reads ℤ's capability off the target's declaration. examples/big fact, fib, pair, power now emit on windows (were refused by the stale premise) and their functions print what Go prints; their compile times are against refusals (pair 500 ms, power 921 ms paired), the inlined instances' cost; big-nat-div new on four targets, agreeing with Python; counts 6,070 of 6,124 and 662 of 686, the unproven 54 and 24 unchanged.

624 runs: 403 emitted, 221 refused; 6070 of 6124 integer operations bounded, 662 of 686 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- now emits — `examples/big/fact.oro windows`
- now emits — `examples/big/fib.oro windows`
- now emits — `examples/big/pair.oro windows`
- now emits — `examples/big/power.oro windows`
- new source — `gauntlet/differential/cases/big-nat-div.oro go`
- new source — `gauntlet/differential/cases/big-nat-div.oro java`
- new source — `gauntlet/differential/cases/big-nat-div.oro js`
- new source — `gauntlet/differential/cases/big-nat-div.oro windows`

2 compile(s) accepted SLOWER — compile time 0.93x the baseline (median of 24 compiles over 300 ms); a second sweep kept 5 of 6 suspect(s); paired serially against the baseline's binary (4fa4c02), 2 confirmed, examples/big/fib.oro windows cleared at 10.00x paired, gauntlet/differential/cases/big-negmid.oro windows cleared at 1.00x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 1.00x paired:

- `examples/big/pair.oro windows` 15 → 1375 ms, 91.67x; paired 15 → 515 ms, 33.00x
- `examples/big/power.oro windows` 15 → 2312 ms, 154.17x; paired 0 → 890 ms

## 2026-11-10 — on 57c3ef2, with uncommitted changes

**Reason:** R1d (fitreuse-2026-11-10, ADR 0100): a dead region serves a request it fits, release ; region(b') = zero for b' <= b of one class (Sigma_OS's class), the token carrying its table's count, compared at run time; W12 re-derives each. Only examples/big's four windows programs change (their K(N*) loops now reuse by fit), and their functions print what Go prints; counts unchanged at 6,070 of 6,124 and 662 of 686; fib 6% faster, the rest unchanged.

624 runs: 403 emitted, 221 refused; 6070 of 6124 integer operations bounded, 662 of 686 loops proven. compiler pass, differential pass, tooling skip.

4 change(s):

- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`

## 2026-11-10 — on 1f2c141, with uncommitted changes

**Reason:** item 1 (lenonce-2026-11-10): K(N*)'s library binds each operand's length once before its digit loop, by beta (a length is a pure function of an immutable value); noalias not used, its scoped form being unsound for inlined code. Only examples/big's four windows programs change, printing what Go prints; counts 6,062 of 6,116, the unproven 54 and 24 unchanged; fib 6.5% and D about 5% faster.

624 runs: 403 emitted, 221 refused; 6062 of 6116 integer operations bounded, 662 of 686 loops proven. compiler pass, differential pass, tooling skip.

6 change(s):

- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`

## 2026-11-10 — on 3f771d8, with uncommitted changes

**Reason:** item 2 (digitfacts-2026-11-10): K(N*)'s digit reads unmasked, the digit's range its table's element fact derived from stores all proven in [0, B), the header now 2m + s with m < 2^31 stated where it is written. Only examples/big's four windows programs change, printing what Go prints; counts 6,080 of 6,134, the unproven 54 and 24 unchanged; fib 8-11% and D 11% faster.

624 runs: 403 emitted, 221 refused; 6080 of 6134 integer operations bounded, 662 of 686 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- emitted text changed — `examples/big/fact.oro windows`
- compiler output changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- compiler output changed — `examples/big/power.oro windows`

## 2026-11-10 — on c12cc7f, with uncommitted changes

**Reason:** items 3 and 5 (addsub-2026-11-10): Knuth's A and S each its own loop in K(N*), A's size from its carry, the index domain split at the shorter size; only examples/big fib and pair change on windows, printing what Go prints; counts 6,178 of 6,232 and 668 of 692, the unproven 54 and 24 unchanged; fib 27% faster; examples/big/fib's compile 2.15x paired, inside the gate's margin, the four inlined cases per sum.

624 runs: 403 emitted, 221 refused; 6178 of 6232 integer operations bounded, 668 of 692 loops proven. compiler pass, differential pass, tooling skip.

4 change(s):

- emitted text changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/pair.oro windows`

1 compile(s) accepted SLOWER — compile time 1.04x the baseline (median of 26 compiles over 300 ms); a second sweep kept 3 of 3 suspect(s); paired serially against the baseline's binary (c12cc7f), 1 confirmed, gauntlet/differential/cases/big-negmid.oro windows cleared at 1.06x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 0.94x paired:

- `examples/big/fib.oro windows` 15 → 1015 ms, 67.71x; paired 203 → 453 ms, 2.23x

## 2026-11-10 — on 3b6709f, with uncommitted changes

**Reason:** ADR 0101 step 1 (progfunc-2026-11-10): K(N*)'s large instances are functions of the program, decided once under their parameters' sets, the call's obligation its arguments in them, the frame rule its ownership (W13 the callee's side). Only examples/big's four windows programs change, printing what Go prints, and compile faster (0.22-0.63x); every printer reprints the 241 functions from the text; counts 5,717 of 5,771 and 649 of 673, a callee's operations proven once per target and not counted per program, the unproven 54 and 24 unchanged.

624 runs: 403 emitted, 221 refused; 5717 of 5771 integer operations bounded, 649 of 673 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- emitted text changed — `examples/big/fact.oro windows`
- compiler output changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- compiler output changed — `examples/big/power.oro windows`

2 compile(s) recorded FASTER:

- `examples/big/pair.oro windows` 1843 → 1078 ms, 0.58x
- `examples/big/power.oro windows` 2093 → 265 ms, 0.13x

## 2026-11-11 — on 92c9134, with uncommitted changes

**Reason:** on N, / and % are udiv and urem (llvm.udiv_nat, urem_nat, chosen where both operands are proven in N with a positive divisor); mul_small split at its size, its size its carry's

624 runs: 403 emitted, 221 refused; 5717 of 5771 integer operations bounded, 649 of 673 loops proven. compiler pass, differential pass, tooling skip.

23 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/slots.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-11-11 — on 30e5793, with uncommitted changes

**Reason:** the double word (ADR 0103): mersenne-hash, a new case, emitted on windows and refused on go, js, java

628 runs: 407 emitted, 221 refused; 5717 of 5771 integer operations bounded, 649 of 673 loops proven. compiler pass, differential pass, tooling skip.

4 change(s):

- new source — `gauntlet/differential/cases/mersenne-hash.oro go`
- new source — `gauntlet/differential/cases/mersenne-hash.oro java`
- new source — `gauntlet/differential/cases/mersenne-hash.oro js`
- new source — `gauntlet/differential/cases/mersenne-hash.oro windows`

## 2026-11-11 — on 3640a0c, with uncommitted changes

**Reason:** K(N*) over B = 2^63 (M4b): every digit step of the double word, a short quotient by a word the triple's 2-by-1 division where the two-digit lemma proves its quotient a digit, render by 10^18; naturals extended by zero

628 runs: 407 emitted, 221 refused; 5710 of 5764 integer operations bounded, 649 of 673 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- emitted text changed — `examples/big/fact.oro windows`
- compiler output changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- compiler output changed — `examples/big/power.oro windows`

## 2026-11-12 — on e42ad22, with uncommitted changes

**Reason:** K(N*) over B = 2^64 (ADR 0106): digits in U64, every step the double word's, read back by its halves; the double word before the unsigned word; a table's elements by their hull

632 runs: 407 emitted, 225 refused; 5710 of 5764 integer operations bounded, 649 of 673 loops proven. compiler pass, differential pass, tooling skip.

8 change(s):

- now REFUSED — `examples/big/fact.oro windows`
- now REFUSED — `examples/big/fib.oro windows`
- now REFUSED — `examples/big/pair.oro windows`
- now REFUSED — `examples/big/power.oro windows`
- new source — `gauntlet/differential/cases/u64-mulhi.oro go`
- new source — `gauntlet/differential/cases/u64-mulhi.oro java`
- new source — `gauntlet/differential/cases/u64-mulhi.oro js`
- new source — `gauntlet/differential/cases/u64-mulhi.oro windows`

## 2026-11-12 — on e173ef0, with uncommitted changes

**Reason:** ADR 0107: a heap region is a block of its power-of-two capacity class, and a dead region serves every request of its class; the windows allocator changes in every program with a table

632 runs: 407 emitted, 225 refused; 5710 of 5764 integer operations bounded, 649 of 673 loops proven. compiler pass, differential pass, tooling pass.

23 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- compiler output changed — `examples/big/fact.oro windows`
- compiler output changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-13 — on 807c6eb, with uncommitted changes

**Reason:** ADR 0108: K(N*)'s A and S are two loops, and the LLVM printer prints the full adder (adc/sbb) where IR_P's types prove it; fib 1.9x -> 1.23x Go (carry-2026-11-13)

632 runs: 407 emitted, 225 refused; 5710 of 5764 integer operations bounded, 649 of 673 loops proven. compiler pass, differential pass, tooling pass.


2 compile(s) accepted SLOWER — compile time 1.00x the baseline (median of 42 compiles over 300 ms); a second sweep kept 50 of 58 suspect(s); paired serially against the baseline's binary (e173ef0), 2 confirmed, examples/big/fact-limbs.oro go cleared at 1.00x paired, examples/big/fact-limbs.oro windows cleared at 1.17x paired, examples/big/fact.oro windows cleared at 1.40x paired, examples/big/power.oro windows cleared at 1.06x paired, examples/big/render.oro go cleared at 0.62x paired, examples/big/render.oro windows cleared at 0.88x paired, examples/errors/ignore.oro go cleared at 1.00x paired, examples/hash/crc32.oro go cleared at 1.00x paired, examples/hello.oro go cleared at 1.00x paired, examples/int/gcd.oro go cleared at 1.33x paired, examples/io/count.oro go cleared at 1.00x paired, examples/io/freq.oro go cleared at 1.34x paired, examples/io/freq.oro js cleared at 1.00x paired, examples/io/freq.oro java cleared at 1.01x paired, examples/io/jsonfmt.oro go cleared at 1.02x paired, examples/io/jsonfmt.oro js cleared at 1.05x paired, examples/io/jsonfmt.oro java cleared at 1.05x paired, examples/io/roundtrip.oro go cleared at 1.00x paired, examples/json/tokenize.oro go cleared at 0.97x paired, examples/json/tree.oro go cleared at 1.00x paired, examples/kara/core.oro go cleared at 1.05x paired, examples/lines/ages.oro go cleared at 0.94x paired, examples/lines/lines.oro go cleared at 0.91x paired, examples/lines/shape.oro go cleared at 0.97x paired, examples/match/runs.oro go cleared at 1.11x paired, examples/modules.oro go cleared at 1.12x paired, examples/native/shortcircuit-win.oro windows cleared at 1.09x paired, examples/num/ledger.oro go cleared at 0.94x paired, examples/num/ledger.oro js cleared at 1.04x paired, examples/num/ledger.oro java cleared at 1.00x paired, examples/os/du.oro go cleared at 0.83x paired, examples/os/ls.oro go cleared at 0.90x paired, examples/os/wc.oro go cleared at 0.98x paired, examples/pe/pe.oro go cleared at 1.00x paired, examples/pe/pe.oro js cleared at 0.99x paired, examples/pe/pe.oro java cleared at 0.99x paired, examples/table/sieve-win.oro windows cleared at 1.12x paired, examples/u128/factorials.oro go cleared at 1.05x paired, gauntlet/differential/cases/big-divmod.oro windows cleared at 1.12x paired, gauntlet/differential/cases/big-negmid.oro windows cleared at 1.07x paired, gauntlet/differential/cases/big-sign.oro windows cleared at 1.05x paired, gauntlet/differential/cases/big-signed-ops.oro windows cleared at 1.12x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 1.08x paired, gauntlet/differential/cases/codecs.oro go cleared at 1.05x paired, gauntlet/differential/cases/codecs.oro windows cleared at 1.00x paired, gauntlet/differential/cases/json-tree.oro go cleared at 0.94x paired, gauntlet/differential/cases/render.oro go cleared at 1.00x paired, gauntlet/differential/cases/render.oro windows cleared at 0.97x paired:

- `examples/big/fib.oro windows` 546 → 4515 ms, 8.27x; paired 234 → 1000 ms, 4.27x
- `examples/big/pair.oro windows` 1046 → 5625 ms, 5.38x; paired 1328 → 3593 ms, 2.71x

## 2026-11-14 — on 93e2461, with uncommitted changes

**Reason:** ADR 0109: K(N*)'s product is Karatsuba's above 64 digits; big-kara is a new differential case; power and pair on windows compile slower by nat.mul's larger decision, about 1.5 s (karatsuba-2026-11-14)

636 runs: 411 emitted, 225 refused; 5710 of 5764 integer operations bounded, 649 of 673 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/big-kara.oro go`
- new source — `gauntlet/differential/cases/big-kara.oro java`
- new source — `gauntlet/differential/cases/big-kara.oro js`
- new source — `gauntlet/differential/cases/big-kara.oro windows`

1 compile(s) accepted SLOWER — compile time 0.88x the baseline (median of 43 compiles over 300 ms); a second sweep kept 3 of 3 suspect(s); paired serially against the baseline's binary (c248a20), 1 confirmed, gauntlet/differential/cases/big-negmid.oro windows cleared at 1.00x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 1.05x paired; 1 compile(s) FASTER than the baseline — -accept records them, so a regression back to the old time is caught; the step's phases: sweep 23s, second sweep 23s, the baseline's gen extracted and built 6s, 3 pair(s) × 3 rounds 26s:

- `examples/big/power.oro windows` 640 → 3796 ms, 5.93x; paired 296 → 2218 ms, 7.47x

1 compile(s) recorded FASTER:

- `examples/big/fib.oro windows` 4515 → 1750 ms, 0.39x

## 2026-11-14 — on e5d5f84, with uncommitted changes

**Reason:** karatsuba-research.md 12: x*x of one value is the square by polarization on K(N*), schoolbook and Karatsuba's diagonal; big-sqr is a new differential case; programs squaring a numeral compile nat.sqr (squaring-2026-11-14)

640 runs: 415 emitted, 225 refused; 5710 of 5764 integer operations bounded, 649 of 673 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/big-sqr.oro go`
- new source — `gauntlet/differential/cases/big-sqr.oro java`
- new source — `gauntlet/differential/cases/big-sqr.oro js`
- new source — `gauntlet/differential/cases/big-sqr.oro windows`

1 compile(s) accepted SLOWER — compile time 1.04x the baseline (median of 25 compiles over 300 ms); a second sweep kept 3 of 3 suspect(s); paired serially against the baseline's binary (e5d5f84), 1 confirmed, gauntlet/differential/cases/big-negmid.oro windows cleared at 1.00x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 1.00x paired; the step's phases: sweep 22s, second sweep 18s, the baseline's gen extracted and built 10s, 3 pair(s) × 3 rounds 30s:

- `examples/big/power.oro windows` 3796 → 5890 ms, 1.55x; paired 1656 → 2718 ms, 1.64x

## 2026-11-15 — on de44be9, with uncommitted changes

**Reason:** big-render: K(N*)'s render by a tree of divisions, Algorithm D in place at each node (ADR 0111, radix-2026-11-15); a new differential case on four targets, no other file changed

644 runs: 419 emitted, 225 refused; 5710 of 5764 integer operations bounded, 649 of 673 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/big-render.oro go`
- new source — `gauntlet/differential/cases/big-render.oro java`
- new source — `gauntlet/differential/cases/big-render.oro js`
- new source — `gauntlet/differential/cases/big-render.oro windows`

## 2026-11-15 — on 9abbe97, with uncommitted changes

**Reason:** os on windows (ADR 0112): lib/os/windows.oro and lib/io/windows.oro in J over kernel32; wc, count, jsonfmt, fnv, crc32, ignore, read-loop, text-of and lib/os now emit on windows (wc and count equal Go's output); roundtrip, ledger and pe reach the reducer's depth (ADR 0102 P8), freq a repair obligation; compile-time rises are refusals become compiles; Go, JS and JVM text unchanged

652 runs: 428 emitted, 224 refused; 7462 of 7516 integer operations bounded, 826 of 856 loops proven. compiler pass, differential pass, tooling pass.

29 change(s):

- compiler output changed — `examples/errors/discard.oro windows`
- now emits — `examples/errors/ignore.oro windows`
- now emits — `examples/hash/crc32.oro windows`
- now emits — `examples/hash/fnv.oro windows`
- now emits — `examples/io/count.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- now emits — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- now emits — `examples/io/wc.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/tally/tally.oro windows`
- now emits — `gauntlet/differential/cases/read-loop.oro windows`
- now emits — `gauntlet/differential/cases/text-of.oro windows`
- compiler output changed — `lib/io/go.oro windows`
- compiler output changed — `lib/io/java.oro windows`
- compiler output changed — `lib/io/js.oro windows`
- new source — `lib/io/windows.oro go`
- new source — `lib/io/windows.oro java`
- new source — `lib/io/windows.oro js`
- new source — `lib/io/windows.oro windows`
- now emits — `lib/os.oro windows`
- compiler output changed — `lib/os/go.oro windows`
- compiler output changed — `lib/os/java.oro windows`
- compiler output changed — `lib/os/js.oro windows`
- new source — `lib/os/windows.oro go`
- new source — `lib/os/windows.oro java`
- new source — `lib/os/windows.oro js`
- new source — `lib/os/windows.oro windows`

9 compile(s) accepted SLOWER — compile time 1.04x the baseline (median of 35 compiles over 300 ms); a second sweep kept 12 of 15 suspect(s); paired serially against the baseline's binary (9abbe97), 9 confirmed, examples/errors/discard.oro windows cleared at 7.00x paired, gauntlet/differential/cases/big-negmid.oro windows cleared at 1.05x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 1.06x paired; the step's phases: sweep 26s, second sweep 27s, the baseline's gen extracted and built 7s, 12 pair(s) × 3 rounds 1m43s:

- `examples/hash/crc32.oro windows` 15 → 2234 ms, 148.96x; paired 15 → 1046 ms, 67.00x
- `examples/hash/fnv.oro windows` 31 → 2375 ms, 76.61x; paired 15 → 1031 ms, 66.00x
- `examples/io/count.oro windows` 15 → 4000 ms, 266.67x; paired 15 → 1734 ms, 111.00x
- `examples/io/freq.oro windows` 31 → 27375 ms, 883.06x; paired 15 → 18812 ms, 1204.00x
- `examples/io/jsonfmt.oro windows` 31 → 9781 ms, 315.52x; paired 15 → 4406 ms, 282.00x
- `examples/io/roundtrip.oro windows` 46 → 640 ms, 13.93x; paired 15 → 296 ms, 19.00x
- `examples/io/wc.oro windows` 31 → 2656 ms, 85.69x; paired 15 → 1156 ms, 74.00x
- `examples/num/ledger.oro windows` 46 → 562 ms, 12.23x; paired 0 → 281 ms
- `examples/pe/pe.oro windows` 31 → 1781 ms, 57.46x; paired 15 → 750 ms, 48.00x

## 2026-11-15 — on 7ff0364, with uncommitted changes

**Reason:** P8 (ADR 0113): windows keeps a program's definitions as functions; roundtrip, ledger and freq now emit there; every other windows verdict unchanged (P4's net); Go, JS, JVM byte-identical; a kept function's proofs counted once per program; run time 0.985-1.026 (p8-2026-11-15)

652 runs: 431 emitted, 221 refused; 7293 of 7347 integer operations bounded, 762 of 800 loops proven. compiler pass, differential pass, tooling pass.

24 change(s):

- compiler output changed — `examples/errors/discard.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- compiler output changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- now emits — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- now emits — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- now emits — `examples/num/ledger.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- compiler output changed — `gauntlet/differential/cases/bytes-table.oro windows`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/pairs.oro windows`
- compiler output changed — `gauntlet/differential/cases/pairs.oro windows`

4 compile(s) accepted SLOWER — compile time 1.03x the baseline (median of 38 compiles over 300 ms); a second sweep kept 7 of 7 suspect(s); paired serially against the baseline's binary (804f2b6), 4 confirmed, examples/io/freq.oro windows cleared at 1.49x paired, gauntlet/differential/cases/big-negmid.oro windows cleared at 0.96x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 1.05x paired; 2 compile(s) FASTER than the baseline — -accept records them, so a regression back to the old time is caught; the step's phases: sweep 37s, second sweep 34s, the baseline's gen extracted and built 6s, 7 pair(s) × 3 rounds 3m0s:

- `examples/hash/crc32.oro windows` 2234 → 3562 ms, 1.59x; paired 1031 → 1562 ms, 1.52x
- `examples/io/roundtrip.oro windows` 640 → 2984 ms, 4.66x; paired 312 → 1265 ms, 4.05x
- `examples/num/ledger.oro windows` 562 → 2484 ms, 4.42x; paired 250 → 1078 ms, 4.31x
- `examples/pe/pe.oro windows` 1781 → 5765 ms, 3.24x; paired 718 → 2437 ms, 3.39x

2 compile(s) recorded FASTER:

- `examples/hash/fnv.oro windows` 2375 → 1515 ms, 0.64x
- `examples/io/jsonfmt.oro windows` 9781 → 2750 ms, 0.28x

## 2026-11-15 — on e3d964a, with uncommitted changes

**Reason:** P8 step 3 (ADR 0113): a kept call carries its where; preconditions lifted; postconditions derived by Houdini; Proposition D's word instance; a call on literals is its value; hostWrites reads branch arms; windows only, no verdict changed, unproven counts unchanged, run time 0.97-1.03 (p8step3-2026-11-15)

652 runs: 431 emitted, 221 refused; 6977 of 7031 integer operations bounded, 747 of 785 loops proven. compiler pass, differential pass, tooling pass.

23 change(s):

- emitted text changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows`

1 compile(s) accepted SLOWER — compile time 1.00x the baseline (median of 40 compiles over 300 ms); a second sweep kept 4 of 4 suspect(s); paired serially against the baseline's binary (f6a8ff3), 1 confirmed, examples/io/freq.oro windows cleared at 1.08x paired, gauntlet/differential/cases/big-negmid.oro windows cleared at 1.00x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 0.95x paired; 1 compile(s) FASTER than the baseline — -accept records them, so a regression back to the old time is caught; the step's phases: sweep 40s, second sweep 38s, the baseline's gen extracted and built 6s, 4 pair(s) × 3 rounds 3m22s:

- `examples/num/ledger.oro windows` 2484 → 3859 ms, 1.55x; paired 1109 → 1750 ms, 1.58x

1 compile(s) recorded FASTER:

- `examples/hash/crc32.oro windows` 3562 → 2187 ms, 0.61x

## 2026-11-15 — on ac2b8b7, with uncommitted changes

**Reason:** plan item 4, the book's surface findings: a read in a diagnostic is t[i], and the step limit's term head is J (findings 7, 11); no emitted code changed

652 runs: 431 emitted, 221 refused; 6977 of 7031 integer operations bounded, 747 of 785 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- compiler output changed — `examples/kara/core.oro go`
- compiler output changed — `examples/pe/pe.oro windows`

## 2026-11-16 — on 080d6bb, with uncommitted changes

**Reason:** gauntlet-2026-11-16: a build's buffer frozen into none of its results is released at the build's end (W11, W12), roundtrip and codecs on windows gain those releases, roundtrip's output identical to Go's; the JSON programs in the language's operators emit on four targets, the tree's constants folded on Go (0.91x its old time on JavaScript, 1.00 on Go, 1.01 on the JVM); generic-win.oro new; the six slower compiles are refusals that became emissions

656 runs: 441 emitted, 215 refused; 8881 of 8935 integer operations bounded, 886 of 924 loops proven. compiler pass, differential pass, tooling pass.

14 change(s):

- emitted text changed — `examples/io/roundtrip.oro windows`
- now emits — `examples/json/tokenize.oro java`
- now emits — `examples/json/tokenize.oro js`
- now emits — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro go`
- compiler output changed — `examples/json/tree.oro go`
- now emits — `examples/json/tree.oro java`
- now emits — `examples/json/tree.oro js`
- now emits — `examples/json/tree.oro windows`
- new source — `examples/native/generic-win.oro go`
- new source — `examples/native/generic-win.oro java`
- new source — `examples/native/generic-win.oro js`
- new source — `examples/native/generic-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`

6 compile(s) accepted SLOWER — compile time 1.02x the baseline (median of 44 compiles over 300 ms); a second sweep kept 9 of 9 suspect(s); paired serially against the baseline's binary (fe38917), 6 confirmed, examples/io/freq.oro windows cleared at 1.00x paired, gauntlet/differential/cases/big-negmid.oro windows cleared at 0.96x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 1.05x paired; the step's phases: sweep 1m15s, second sweep 1m15s, the baseline's gen extracted and built 6s, 9 pair(s) × 3 rounds 7m44s:

- `examples/json/tokenize.oro js` 31 → 1468 ms, 47.38x; paired 15 → 640 ms, 41.00x
- `examples/json/tokenize.oro java` 46 → 1453 ms, 31.59x; paired 15 → 671 ms, 43.00x
- `examples/json/tokenize.oro windows` 31 → 1609 ms, 51.92x; paired 15 → 781 ms, 50.00x
- `examples/json/tree.oro js` 31 → 1859 ms, 59.98x; paired 15 → 859 ms, 55.00x
- `examples/json/tree.oro java` 15 → 1984 ms, 132.29x; paired 15 → 843 ms, 54.00x
- `examples/json/tree.oro windows` 62 → 2343 ms, 37.80x; paired 31 → 1093 ms, 35.00x

## 2026-11-16 — on 9c01d65, with uncommitted changes

**Reason:** the harness (plan item 7): a K(ℕ*) result held exactly is declared a numeral's table and proven by its stores, so examples/big's fact, fib, pair and power emit on windows (W5 had refused a second fixed representation in Theorem D′'s class); their files hold nat.add's full adder, the product and D, now compared

656 runs: 445 emitted, 211 refused; 8881 of 8935 integer operations bounded, 886 of 924 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- now emits — `examples/big/fact.oro windows`
- now emits — `examples/big/fib.oro windows`
- now emits — `examples/big/pair.oro windows`
- now emits — `examples/big/power.oro windows`

## 2026-11-16 — on a2ca218, with uncommitted changes

**Reason:** files-2026-11-16: a table's storage is its final layout (Theorem D's class), so windows allocates a byte table in bytes and its release agrees with its allocation across a kept function (freq and jsonfmt had faulted past 8 KiB); wc's and count's stale clamps removed, every target proving them; measured no slower: sieve 0.999, tokenizer 0.925, tree 0.994, wc and count 0.94-0.98 on four targets

656 runs: 445 emitted, 211 refused; 8857 of 8911 integer operations bounded, 886 of 924 loops proven. compiler pass, differential pass, tooling pass.

38 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro go`
- compiler output changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/count.oro java`
- compiler output changed — `examples/io/count.oro java`
- emitted text changed — `examples/io/count.oro js`
- compiler output changed — `examples/io/count.oro js`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro go`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/io/wc.oro js`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-16 — on d2b8e8c, with uncommitted changes

**Reason:** strings-2026-11-16 (ADR 0117): the four string operations are definitions in the language on the LLVM layer (the templates deleted), every table's region one zero byte past it, a realization's host where decided, a goal disequality its atom; windows text changed throughout by the region size; jsonfmt 0.94, the rest 0.99-1.02 of their time, the gauntlet's windows tokenizer 1.001 aligned (1.10 unaligned is layout: its function's assembly is byte-identical); render's compile 1.84x, its string terms inlined at every call (calling them as functions, ADR 0101's, owed)

656 runs: 445 emitted, 211 refused; 8857 of 8911 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

47 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- compiler output changed — `examples/big/render.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- compiler output changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/win/print.oro windows`

3 compile(s) accepted SLOWER — compile time 1.02x the baseline (median of 50 compiles over 300 ms); a second sweep kept 8 of 8 suspect(s); paired serially against the baseline's binary (d52fa7c), 3 confirmed, examples/io/freq.oro windows cleared at 1.00x paired, gauntlet/differential/cases/big-negmid.oro windows cleared at 1.00x paired, gauntlet/differential/cases/big-subdiv.oro windows cleared at 1.00x paired, gauntlet/differential/cases/nulfree.oro windows cleared at 6.00x paired, gauntlet/differential/cases/utf8-widths.oro windows cleared at 13.00x paired; the step's phases: sweep 40s, second sweep 40s, the baseline's gen extracted and built 7s, 8 pair(s) × 3 rounds 3m49s:

- `examples/big/render.oro windows` 640 → 1687 ms, 2.64x; paired 281 → 578 ms, 2.06x
- `examples/pe/pe.oro windows` 6062 → 9125 ms, 1.51x; paired 2484 → 3765 ms, 1.52x
- `gauntlet/differential/cases/render.oro windows` 968 → 1875 ms, 1.94x; paired 375 → 734 ms, 1.96x

## 2026-11-16 — on a41cd01, with uncommitted changes

**Reason:** ADR 0118: a C call's arguments are a linear term over its parameters; kernel32's ReadFile and WriteFile derived (elem(b, lo), null, the count's cell), @__written and WriteFileC deleted; store8 split into offset and store_zero. Windows only; proofs unchanged; compile 1.01x; run time inside the noise (cabi2-2026-11-16)

656 runs: 445 emitted, 211 refused; 8857 of 8911 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

37 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- compiler output changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/win/print.oro windows`
- compiler output changed — `lib/win/print.oro windows`

## 2026-11-16 — on 38db616, with uncommitted changes

**Reason:** ADR 0119: a store owes its table's domain (the book's finding 70); lang's guarded facts instantiated where an obligation is (finding 67's midpoint, windows argv); F12 0<=x*x, x<=x*x with the square an atom (the sieve); guards where the fragment cannot bound a store (jsonfmt, freq, K(N*)'s row once a row, winmap keys), each a missing proof; print_int restated; run time 0.99-1.02 (store-2026-11-16)

656 runs: 445 emitted, 211 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

21 change(s):

- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro js`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/jsonfmt.oro js`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/table/sieve-win.oro windows`

## 2026-11-16 — on eab367c, with uncommitted changes

**Reason:** readfile's clamp removed on windows: m <= len(b) is proven from readinto (an out cell's set, a buffer version's length; invariant-2026-11-16), 19 lines per readfile instance deleted, nothing added

656 runs: 445 emitted, 211 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`

## 2026-11-16 — on 65a0cff, with uncommitted changes

**Reason:** φ's first kind (phi-range-2026-11-17): a kept definition's parameters and result carry LLVM's range attribute, the contract's sets; attributes only, every changed line normalized equal; run time 0.995-1.019 on fact, fib, sieve and wc, code size identical

656 runs: 445 emitted, 211 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

34 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/errors/slots.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/pairs.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-11-17 — on 1160c60, with uncommitted changes

**Reason:** φ's second kind (phi-samesign-2026-11-17): icmp samesign on a signed order whose operands are proven on one side of 0; the flag alone in 47 windows files and 7 gauntlet files; the gauntlet's generated cases 0.944-1.004, five programs 0.981-1.013, code size identical

656 runs: 445 emitted, 211 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

47 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/errors/slots.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/centroid.oro windows`
- emitted text changed — `examples/native/dot.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/search.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/pairs.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-17 — on e88addc, with uncommitted changes

**Reason:** φ's third kind (phi-ptr-2026-11-17): a table or string at a printed function's boundary carries nonnull dereferenceable(8) align 8; the attribute alone in 35 windows files and 7 gauntlet files; five programs 0.964-1.009, the gauntlet's generated cases 0.990-1.004, code size identical

656 runs: 445 emitted, 211 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

35 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/centroid.oro windows`
- emitted text changed — `examples/native/dot.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/search.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/string-escapes.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-17 — on 89827b8, with uncommitted changes

**Reason:** φ's fourth kind (phi-noalias-2026-11-17): a kept definition's lent buffer is noalias, R2's theorem; the attribute alone; neutral where measured, code size identical

656 runs: 445 emitted, 211 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

10 change(s):

- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`

## 2026-11-17 — on 89827b8, with uncommitted changes

**Reason:** φ's fourth kind corrected (phi-noalias-2026-11-17): noalias on a lent buffer parameter only; the previous accept had it on two results, which return the caller's own pointer (smooth_into, kara_workspace), unsound; now removed

656 runs: 445 emitted, 211 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`

5 compile(s) accepted SLOWER — compile time 1.01x the baseline (median of 52 compiles over 300 ms); a second sweep kept 5 of 6 suspect(s); not paired against the baseline's binary: gauntlet/check/compiletime.txt has uncommitted changes, so no commit holds its compiler; the step's phases: sweep 45s, second sweep 42s, 5 pair(s) × 3 rounds 0s:

- `examples/io/freq.oro windows` 27375 → 56406 ms, 2.06x
- `gauntlet/differential/cases/big-negmid.oro windows` 0 → 1078 ms, 0.00x
- `gauntlet/differential/cases/big-subdiv.oro windows` 31 → 937 ms, 30.24x
- `gauntlet/differential/cases/nulfree.oro windows` 78 → 531 ms, 6.81x
- `gauntlet/differential/cases/utf8-widths.oro windows` 78 → 625 ms, 8.01x

## 2026-11-17 — on 2588d6a, with uncommitted changes

**Reason:** ADR 0122 step 2: the target windows32 (i686-pc-windows-msvc); D3, region's precondition b <= max_bytes() per triple and its guards in the allocator; SIZE_T per data model; the all-ones sentinel compared at pointer width; a where reading an imported name resolved; a raw region's zero byte at both layouts, n*w+8 and n+8 (W15), the NUL wrong answer on both triples

656 runs: 445 emitted, 211 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

36 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-17 — on a88da71, with uncommitted changes

**Reason:** ADR 0123: windows32's runtime, lib/rt/i686.oro (Warren's divDu over divl), a new source of the sweep, refused on the four sweep targets; a pure host operation's declared result set is a fact for the refinement layer (no other emission changes)

660 runs: 445 emitted, 215 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `lib/rt/i686.oro go`
- new source — `lib/rt/i686.oro java`
- new source — `lib/rt/i686.oro js`
- new source — `lib/rt/i686.oro windows`

## 2026-11-17 — on 756b3f2, with uncommitted changes

**Reason:** the written prefix with a tail (alloc-2026-11-17 3.1): mul_small's result is born full, its fill dead by the interval cover [0,k) ∪ {k+j : j<c} = [0,n); 20000! 0.92 on windows, the product 0.90

660 runs: 445 emitted, 215 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/big/fact.oro windows`

## 2026-11-17 — on 1ff542f, with uncommitted changes

**Reason:** ADR 0125: a dead region crosses a call as the callee's token; fact, fib and pair on windows call mul-small~tok / add~tok; 20000! 0.77 on windows32, fib(200000) 0.83 on windows, pair within the floor

660 runs: 445 emitted, 215 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`

## 2026-11-17 — on 1c9e75d, with uncommitted changes

**Reason:** ADR 0126: a 64-bit unsigned C type is 0..2^64-1, the unsigned word, so SIZE_T's byte count crosses into HeapAlloc, VirtualAlloc, VirtualFree and RtlZeroMemory by u64-of, printed or i64 %x, 0; clang -O2 folds it, and all 35 changed windows files compile to the same machine code as the baseline

660 runs: 445 emitted, 215 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

35 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-17 — on f66a0dcf, with uncommitted changes

**Reason:** ADR 0128 step 1: five record cases (lens, path, zero, loop, order) added to the differential suite; every existing program byte-identical

680 runs: 465 emitted, 215 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

20 change(s):

- new source — `gauntlet/differential/cases/record-lens.oro go`
- new source — `gauntlet/differential/cases/record-lens.oro java`
- new source — `gauntlet/differential/cases/record-lens.oro js`
- new source — `gauntlet/differential/cases/record-lens.oro windows`
- new source — `gauntlet/differential/cases/record-loop.oro go`
- new source — `gauntlet/differential/cases/record-loop.oro java`
- new source — `gauntlet/differential/cases/record-loop.oro js`
- new source — `gauntlet/differential/cases/record-loop.oro windows`
- new source — `gauntlet/differential/cases/record-order.oro go`
- new source — `gauntlet/differential/cases/record-order.oro java`
- new source — `gauntlet/differential/cases/record-order.oro js`
- new source — `gauntlet/differential/cases/record-order.oro windows`
- new source — `gauntlet/differential/cases/record-path.oro go`
- new source — `gauntlet/differential/cases/record-path.oro java`
- new source — `gauntlet/differential/cases/record-path.oro js`
- new source — `gauntlet/differential/cases/record-path.oro windows`
- new source — `gauntlet/differential/cases/record-zero.oro go`
- new source — `gauntlet/differential/cases/record-zero.oro java`
- new source — `gauntlet/differential/cases/record-zero.oro js`
- new source — `gauntlet/differential/cases/record-zero.oro windows`

## 2026-11-17 — on 1beaf988, with uncommitted changes

**Reason:** records step 1: a buffer of products written in program order (record-buffer, tuple-buffer cases); a loop threading a product table yields a version of it

688 runs: 473 emitted, 215 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- new source — `gauntlet/differential/cases/record-buffer.oro go`
- new source — `gauntlet/differential/cases/record-buffer.oro java`
- new source — `gauntlet/differential/cases/record-buffer.oro js`
- new source — `gauntlet/differential/cases/record-buffer.oro windows`
- new source — `gauntlet/differential/cases/tuple-buffer.oro go`
- new source — `gauntlet/differential/cases/tuple-buffer.oro java`
- new source — `gauntlet/differential/cases/tuple-buffer.oro js`
- new source — `gauntlet/differential/cases/tuple-buffer.oro windows`

## 2026-11-18 — on f1b55704, with uncommitted changes

**Reason:** finding 93: under -checked JavaScript traps its unproven + - x (Lemma S), as Go and the JVM do; shift-div and limb-subdiv's unbounded runs now stop on JS past the word

688 runs: 473 emitted, 215 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro js`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro js`

## 2026-11-18 — on 81a63d55, with uncommitted changes

**Reason:** a record or tuple as a map's value (ADR 0128 item 7): record-map and tuple-map, new cases on four targets

696 runs: 481 emitted, 215 refused; 8852 of 8906 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- new source — `gauntlet/differential/cases/record-map.oro go`
- new source — `gauntlet/differential/cases/record-map.oro java`
- new source — `gauntlet/differential/cases/record-map.oro js`
- new source — `gauntlet/differential/cases/record-map.oro windows`
- new source — `gauntlet/differential/cases/tuple-map.oro go`
- new source — `gauntlet/differential/cases/tuple-map.oro java`
- new source — `gauntlet/differential/cases/tuple-map.oro js`
- new source — `gauntlet/differential/cases/tuple-map.oro windows`

## 2026-11-18 — on 3d47c905, with uncommitted changes

**Reason:** ADR 0131 and 0132 built (ccall-2026-11-18): a C call written as C writes it, an _Out_ a result and a (pointer, count) one segment; on windows a whole table passes its length read at s, a segment &b[lo] and hi - lo, os's readinto and writeall each one proven lo + n more; win/print.write names the segment's end once and stays kept

696 runs: 481 emitted, 215 refused; 8862 of 8916 integer operations bounded, 924 of 962 loops proven. compiler pass, differential pass, tooling pass.

36 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- compiler output changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-19 — on f3066c78, with uncommitted changes

**Reason:** ADR 0133 built (cbfield, msgloop, slot 2026-11-19): examples/native/wndproc-win.oro is new, a window procedure with a state lifted behind a stdcall wrapper and run by a message loop; no other program's emission changed

700 runs: 482 emitted, 218 refused; 8873 of 8927 integer operations bounded, 926 of 964 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/native/wndproc-win.oro go`
- new source — `examples/native/wndproc-win.oro java`
- new source — `examples/native/wndproc-win.oro js`
- new source — `examples/native/wndproc-win.oro windows`

2 compile(s) recorded FASTER:

- `examples/lines/shape.oro go` 968 → 640 ms, 0.66x
- `examples/num/ledger.oro js` 984 → 593 ms, 0.60x

## 2026-11-19 — on 74e5c5d7, with uncommitted changes

**Reason:** ADR 0133 item 6 for an ordinary cell (cellparam-2026-11-19): the differential case cell-param is new; no other program's emission changed

704 runs: 486 emitted, 218 refused; 8873 of 8927 integer operations bounded, 926 of 964 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/cell-param.oro go`
- new source — `gauntlet/differential/cases/cell-param.oro java`
- new source — `gauntlet/differential/cases/cell-param.oro js`
- new source — `gauntlet/differential/cases/cell-param.oro windows`

## 2026-11-19 — on 3b06608b, with uncommitted changes

**Reason:** cmp (cmpprog-2026-11-19): examples/io/cmp.oro is new on four targets; the JVM's ReadAt reads through FileChannel so a missing file's kind is not-found (roundtrip and pe change on the JVM only); ReadAt's component ensure bounds its count, which proves cmp on JavaScript

708 runs: 490 emitted, 218 refused; 8987 of 9041 integer operations bounded, 950 of 989 loops proven. compiler pass, differential pass, tooling pass.

6 change(s):

- new source — `examples/io/cmp.oro go`
- new source — `examples/io/cmp.oro java`
- new source — `examples/io/cmp.oro js`
- new source — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/pe/pe.oro java`

## 2026-11-19 — on 5858116c, with uncommitted changes

**Reason:** print_int stops past 20 digits where it printed the low 20 (a wrong answer, print-2026-11-19); num/u128 in ℤ pinned as refused (examples/u128/inz.oro); a closed ≠ decided in ℤ (u128-2026-11-19)

712 runs: 490 emitted, 222 refused; 8987 of 9041 integer operations bounded, 950 of 989 loops proven. compiler pass, differential pass, tooling pass.

11 change(s):

- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- new source — `examples/u128/inz.oro go`
- new source — `examples/u128/inz.oro java`
- new source — `examples/u128/inz.oro js`
- new source — `examples/u128/inz.oro windows`

## 2026-11-19 — on 895863b7, with uncommitted changes

**Reason:** ADR 0138: a remainder or quotient by a constant of a proven natural is srem/sdiv (point(b)), measured on the corpus first (srem-2026-11-19); lib/rt/i686.ll's one udiv by 2^31 now sdiv, its i686 assembly identical; ADR 0137's typing marks change no outcome

712 runs: 490 emitted, 222 refused; 8987 of 9041 integer operations bounded, 950 of 989 loops proven. compiler pass, differential pass, tooling pass.

31 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/slots.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-11-19 — on 895863b7, with uncommitted changes

**Reason:** ADR 0138 by the corpus's measurement: a power-of-two divisor keeps urem/udiv (srem by 2^k was 1.13x on the limbs' factorial, srem-2026-11-19); a constant's typing claim decided (ADR 0137)

712 runs: 490 emitted, 222 refused; 8987 of 9041 integer operations bounded, 950 of 989 loops proven. compiler pass, differential pass, tooling pass.

23 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/slots.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-11-19 — on da1c4134, with uncommitted changes

**Reason:** ADR 0139: an again after a join point accepted, read as a let of several names (joinlet-2026-11-19), examples/os/wc-nested.oro new; ADR 0140's primed result, emission identical

716 runs: 491 emitted, 225 refused; 9028 of 9082 integer operations bounded, 952 of 993 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/os/wc-nested.oro go`
- new source — `examples/os/wc-nested.oro java`
- new source — `examples/os/wc-nested.oro js`
- new source — `examples/os/wc-nested.oro windows`

## 2026-11-19 — on 8f8dcbe9, with uncommitted changes

**Reason:** ADR 0141 (ADR 0084's P5): SendMessageA's members, a C call's constant; examples/native/status-win.oro new (family-2026-11-19)

720 runs: 492 emitted, 228 refused; 9057 of 9111 integer operations bounded, 961 of 1002 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/native/status-win.oro go`
- new source — `examples/native/status-win.oro java`
- new source — `examples/native/status-win.oro js`
- new source — `examples/native/status-win.oro windows`

## 2026-11-19 — on 376400a1, with uncommitted changes

**Reason:** ADR 0082 above the word (bigbits-2026-11-19): stein, popcount and three cases new; power and status-win gain nuw/samesign from guardDiff, more proven

740 runs: 512 emitted, 228 refused; 11779 of 11833 integer operations bounded, 1351 of 1644 loops proven. compiler pass, differential pass, tooling pass.

23 change(s):

- new source — `examples/big/popcount.oro go`
- new source — `examples/big/popcount.oro java`
- new source — `examples/big/popcount.oro js`
- new source — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- new source — `examples/big/stein.oro go`
- new source — `examples/big/stein.oro java`
- new source — `examples/big/stein.oro js`
- new source — `examples/big/stein.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- compiler output changed — `examples/native/status-win.oro windows`
- new source — `gauntlet/differential/cases/big-bits.oro go`
- new source — `gauntlet/differential/cases/big-bits.oro java`
- new source — `gauntlet/differential/cases/big-bits.oro js`
- new source — `gauntlet/differential/cases/big-bits.oro windows`
- new source — `gauntlet/differential/cases/big-popcount.oro go`
- new source — `gauntlet/differential/cases/big-popcount.oro java`
- new source — `gauntlet/differential/cases/big-popcount.oro js`
- new source — `gauntlet/differential/cases/big-popcount.oro windows`
- new source — `gauntlet/differential/cases/big-stein.oro go`
- new source — `gauntlet/differential/cases/big-stein.oro java`
- new source — `gauntlet/differential/cases/big-stein.oro js`
- new source — `gauntlet/differential/cases/big-stein.oro windows`

1 compile(s) recorded FASTER:

- `lib/os.oro windows` 468 → 156 ms, 0.33x

## 2026-11-19 — on 51abeda8, with uncommitted changes

**Reason:** ADR 0142 (cpu-2026-11-19): examples/table/idot.oro new, the integer dot product; no existing target states a CPU

744 runs: 516 emitted, 228 refused; 11812 of 11866 integer operations bounded, 1361 of 1654 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/table/idot.oro go`
- new source — `examples/table/idot.oro java`
- new source — `examples/table/idot.oro js`
- new source — `examples/table/idot.oro windows`

## 2026-11-20 — on 59a08c75, with uncommitted changes

**Reason:** callbacks tier 1 on Go (ADR 0143): two new programs, examples/callbacks/caesar.oro and prefix.oro, emitted on Go and refused on the targets declaring no such host

752 runs: 518 emitted, 234 refused; 11840 of 11894 integer operations bounded, 1362 of 1655 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- new source — `examples/callbacks/caesar.oro go`
- new source — `examples/callbacks/caesar.oro java`
- new source — `examples/callbacks/caesar.oro js`
- new source — `examples/callbacks/caesar.oro windows`
- new source — `examples/callbacks/prefix.oro go`
- new source — `examples/callbacks/prefix.oro java`
- new source — `examples/callbacks/prefix.oro js`
- new source — `examples/callbacks/prefix.oro windows`

1 compile(s) recorded FASTER:

- `gauntlet/differential/cases/utf8-widths.oro windows` 1062 → 625 ms, 0.59x

## 2026-11-20 — on 047c5a7e, with uncommitted changes

**Reason:** callbacks tier 1 on windows (ADR 0143): examples/callbacks/allwindows.oro new, emitted on windows and windows32, refused on go, js and java; the callbacks programs new on windows32

756 runs: 519 emitted, 237 refused; 11853 of 11907 integer operations bounded, 1364 of 1657 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/callbacks/allwindows.oro go`
- new source — `examples/callbacks/allwindows.oro java`
- new source — `examples/callbacks/allwindows.oro js`
- new source — `examples/callbacks/allwindows.oro windows`

## 2026-11-20 — on 7e01ed51, with uncommitted changes

**Reason:** callbacks tier 1 on JavaScript and the JVM (ADR 0143): examples/callbacks/quantifiers.oro (js) and semilattice.oro (java) new

764 runs: 521 emitted, 243 refused; 11859 of 11913 integer operations bounded, 1367 of 1660 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- new source — `examples/callbacks/quantifiers.oro go`
- new source — `examples/callbacks/quantifiers.oro java`
- new source — `examples/callbacks/quantifiers.oro js`
- new source — `examples/callbacks/quantifiers.oro windows`
- new source — `examples/callbacks/semilattice.oro go`
- new source — `examples/callbacks/semilattice.oro java`
- new source — `examples/callbacks/semilattice.oro js`
- new source — `examples/callbacks/semilattice.oro windows`

## 2026-11-20 — on 757e9666, with uncommitted changes

**Reason:** written cells on JavaScript, the JVM and windows (ADR 0143), a definition applied to a λ that writes a cell expanded (ADR 0144): four new programs, every operation and loop proven; prefix's refusal elsewhere changed only in the closure message's corrected text

780 runs: 528 emitted, 252 refused; 11971 of 12025 integer operations bounded, 1393 of 1686 loops proven. compiler pass, differential pass, tooling pass.

19 change(s):

- new source — `examples/callbacks/dyck.oro go`
- new source — `examples/callbacks/dyck.oro java`
- new source — `examples/callbacks/dyck.oro js`
- new source — `examples/callbacks/dyck.oro windows`
- new source — `examples/callbacks/horner.oro go`
- new source — `examples/callbacks/horner.oro java`
- new source — `examples/callbacks/horner.oro js`
- new source — `examples/callbacks/horner.oro windows`
- new source — `examples/callbacks/kadane.oro go`
- new source — `examples/callbacks/kadane.oro java`
- new source — `examples/callbacks/kadane.oro js`
- new source — `examples/callbacks/kadane.oro windows`
- new source — `examples/callbacks/once.oro go`
- new source — `examples/callbacks/once.oro java`
- new source — `examples/callbacks/once.oro js`
- new source — `examples/callbacks/once.oro windows`
- compiler output changed — `examples/callbacks/prefix.oro java`
- compiler output changed — `examples/callbacks/prefix.oro js`
- compiler output changed — `examples/callbacks/prefix.oro windows`

## 2026-11-20 — on 31ea4be3, with uncommitted changes

**Reason:** the book's findings 100 and 101: a map read then stored to, a literal table of tuples and of tables read at an unknown index, built on every target; four new programs

796 runs: 544 emitted, 252 refused; 12435 of 12489 integer operations bounded, 1477 of 1772 loops proven. compiler pass, differential pass, tooling pass.

16 change(s):

- new source — `examples/map/collatz.oro go`
- new source — `examples/map/collatz.oro java`
- new source — `examples/map/collatz.oro js`
- new source — `examples/map/collatz.oro windows`
- new source — `examples/map/twosum.oro go`
- new source — `examples/map/twosum.oro java`
- new source — `examples/map/twosum.oro js`
- new source — `examples/map/twosum.oro windows`
- new source — `examples/table/magic.oro go`
- new source — `examples/table/magic.oro java`
- new source — `examples/table/magic.oro js`
- new source — `examples/table/magic.oro windows`
- new source — `examples/table/shoelace.oro go`
- new source — `examples/table/shoelace.oro java`
- new source — `examples/table/shoelace.oro js`
- new source — `examples/table/shoelace.oro windows`

## 2026-11-20 — on 0dd91ef3, with uncommitted changes

**Reason:** the logic's stage 2 (ADR 0145): formulas and assert, decided by polarity and the Omega test; a definition's ensure relating its result to its parameters decided; two new programs

804 runs: 551 emitted, 253 refused; 12460 of 12516 integer operations bounded, 1479 of 1774 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- new source — `examples/logic/leap.oro go`
- new source — `examples/logic/leap.oro java`
- new source — `examples/logic/leap.oro js`
- new source — `examples/logic/leap.oro windows`
- new source — `examples/logic/midpoint.oro go`
- new source — `examples/logic/midpoint.oro java`
- new source — `examples/logic/midpoint.oro js`
- new source — `examples/logic/midpoint.oro windows`

1 compile(s) recorded FASTER:

- `examples/json/tokenize.oro java` 1390 → 906 ms, 0.65x

## 2026-11-20 — on 32f542cb, with uncommitted changes

**Reason:** the logic's stage 3 (ADR 0145): five new programs in examples/logic (a sorted table's ends, a table's maximum, binary search, a window's text and a segment's by GetWindowTextA's promise); no existing program's emitted text changed; every new operation proven, binary search's loops left (hi - lo from both ends)

824 runs: 565 emitted, 259 refused; 12644 of 12700 integer operations bounded, 1492 of 1797 loops proven. compiler pass, differential pass, tooling pass.

20 change(s):

- new source — `examples/logic/bsearch.oro go`
- new source — `examples/logic/bsearch.oro java`
- new source — `examples/logic/bsearch.oro js`
- new source — `examples/logic/bsearch.oro windows`
- new source — `examples/logic/maximum.oro go`
- new source — `examples/logic/maximum.oro java`
- new source — `examples/logic/maximum.oro js`
- new source — `examples/logic/maximum.oro windows`
- new source — `examples/logic/segment.oro go`
- new source — `examples/logic/segment.oro java`
- new source — `examples/logic/segment.oro js`
- new source — `examples/logic/segment.oro windows`
- new source — `examples/logic/sorted.oro go`
- new source — `examples/logic/sorted.oro java`
- new source — `examples/logic/sorted.oro js`
- new source — `examples/logic/sorted.oro windows`
- new source — `examples/logic/windowtext.oro go`
- new source — `examples/logic/windowtext.oro java`
- new source — `examples/logic/windowtext.oro js`
- new source — `examples/logic/windowtext.oro windows`

3 compile(s) recorded FASTER:

- `examples/logic/leap.oro js` 359 → 62 ms, 0.17x
- `examples/logic/leap.oro java` 343 → 62 ms, 0.18x
- `examples/logic/leap.oro windows` 953 → 343 ms, 0.36x

## 2026-11-20 — on a8b8388f, with uncommitted changes

**Reason:** P3 (ADR 0146): a handle a host type, a failed call's handle a niche; lib/os's ReadFile/WriteFile with CreateFileA's option eliminated where made (smaller code, outputs equal Go's); the converted window programs; save-win new; a struct cell in an arm keeps its leaves; every new operation and loop proven

828 runs: 566 emitted, 262 refused; 12697 of 12753 integer operations bounded, 1501 of 1806 loops proven. compiler pass, differential pass, tooling pass.

34 change(s):

- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/logic/segment.oro go`
- compiler output changed — `examples/logic/segment.oro java`
- compiler output changed — `examples/logic/segment.oro js`
- emitted text changed — `examples/logic/segment.oro windows`
- compiler output changed — `examples/logic/segment.oro windows`
- compiler output changed — `examples/logic/windowtext.oro go`
- compiler output changed — `examples/logic/windowtext.oro java`
- compiler output changed — `examples/logic/windowtext.oro js`
- emitted text changed — `examples/logic/windowtext.oro windows`
- compiler output changed — `examples/logic/windowtext.oro windows`
- new source — `examples/native/save-win.oro go`
- new source — `examples/native/save-win.oro java`
- new source — `examples/native/save-win.oro js`
- new source — `examples/native/save-win.oro windows`
- compiler output changed — `examples/native/status-win.oro go`
- compiler output changed — `examples/native/status-win.oro java`
- compiler output changed — `examples/native/status-win.oro js`
- emitted text changed — `examples/native/status-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro go`
- compiler output changed — `examples/native/wndproc-win.oro java`
- compiler output changed — `examples/native/wndproc-win.oro js`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`

1 compile(s) recorded FASTER:

- `gauntlet/differential/cases/nulfree.oro windows` 921 → 515 ms, 0.56x

## 2026-11-21 — on f63cbb6e, with uncommitted changes

**Reason:** ADR 0147: Int is ℤ at an entry point and decimal renders ℤ; print_int a definition over ℤ (strconv.Itoa/String/Long.toString on a word), export parameters ρ of their header, the gauntlet harnesses' ranges stated, windows' print_int arms above the words (dead on a word, folded by LLVM), where-assumptions kept beside a big parameter

828 runs: 565 emitted, 263 refused; 12722 of 12767 integer operations bounded, 1599 of 1900 loops proven. compiler pass, differential pass, tooling pass.

154 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- compiler output changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/caesar.oro go`
- emitted text changed — `examples/callbacks/dyck.oro js`
- emitted text changed — `examples/callbacks/horner.oro go`
- emitted text changed — `examples/callbacks/horner.oro java`
- emitted text changed — `examples/callbacks/horner.oro js`
- emitted text changed — `examples/callbacks/horner.oro windows`
- compiler output changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/kadane.oro java`
- emitted text changed — `examples/callbacks/once.oro windows`
- compiler output changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/prefix.oro go`
- emitted text changed — `examples/callbacks/quantifiers.oro js`
- emitted text changed — `examples/callbacks/semilattice.oro java`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/int/collatz.oro go`
- compiler output changed — `examples/int/fib.oro go`
- compiler output changed — `examples/int/power.oro go`
- emitted text changed — `examples/io/cmp.oro go`
- emitted text changed — `examples/io/cmp.oro java`
- emitted text changed — `examples/io/cmp.oro js`
- emitted text changed — `examples/io/cmp.oro windows`
- compiler output changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/count.oro java`
- emitted text changed — `examples/io/count.oro js`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/roundtrip.oro js`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro go`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/io/wc.oro js`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro go`
- emitted text changed — `examples/json/tokenize.oro java`
- emitted text changed — `examples/json/tokenize.oro js`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro go`
- emitted text changed — `examples/json/tree.oro java`
- emitted text changed — `examples/json/tree.oro js`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/lines/lines.oro go`
- emitted text changed — `examples/logic/bsearch.oro go`
- emitted text changed — `examples/logic/bsearch.oro java`
- emitted text changed — `examples/logic/bsearch.oro js`
- emitted text changed — `examples/logic/bsearch.oro windows`
- compiler output changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/leap.oro go`
- emitted text changed — `examples/logic/leap.oro java`
- emitted text changed — `examples/logic/leap.oro js`
- emitted text changed — `examples/logic/leap.oro windows`
- compiler output changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/maximum.oro go`
- emitted text changed — `examples/logic/maximum.oro java`
- emitted text changed — `examples/logic/maximum.oro js`
- emitted text changed — `examples/logic/maximum.oro windows`
- compiler output changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/midpoint.oro go`
- emitted text changed — `examples/logic/midpoint.oro java`
- compiler output changed — `examples/logic/midpoint.oro js`
- emitted text changed — `examples/logic/midpoint.oro windows`
- compiler output changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- compiler output changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro go`
- emitted text changed — `examples/logic/sorted.oro java`
- emitted text changed — `examples/logic/sorted.oro js`
- emitted text changed — `examples/logic/sorted.oro windows`
- compiler output changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- compiler output changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro go`
- emitted text changed — `examples/map/collatz.oro java`
- emitted text changed — `examples/map/collatz.oro js`
- emitted text changed — `examples/map/collatz.oro windows`
- compiler output changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro go`
- emitted text changed — `examples/map/twosum.oro java`
- emitted text changed — `examples/map/twosum.oro js`
- emitted text changed — `examples/map/twosum.oro windows`
- compiler output changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/native/divmod-go.oro go`
- emitted text changed — `examples/native/divmod-java.oro java`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- compiler output changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- now REFUSED — `examples/native/sieve-js.oro js`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- compiler output changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/native/wordcount-go.oro go`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/sum/parse.oro go`
- emitted text changed — `examples/table/idot.oro go`
- emitted text changed — `examples/table/idot.oro java`
- emitted text changed — `examples/table/idot.oro js`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro go`
- emitted text changed — `examples/table/magic.oro java`
- emitted text changed — `examples/table/magic.oro js`
- emitted text changed — `examples/table/magic.oro windows`
- compiler output changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/shoelace.oro go`
- emitted text changed — `examples/table/shoelace.oro java`
- emitted text changed — `examples/table/shoelace.oro js`
- emitted text changed — `examples/table/shoelace.oro windows`
- compiler output changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/u128/inz.oro go`
- compiler output changed — `examples/u128/inz.oro java`
- compiler output changed — `examples/u128/inz.oro js`
- compiler output changed — `examples/u128/inz.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/pairs.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-21 — on f63cbb6e, with uncommitted changes

**Reason:** ADR 0147, second accept: a join of host results stays the host's word (sieve-js on js emitted again, renumbered by its stated range); the rest as the first

828 runs: 566 emitted, 262 refused; 12725 of 12779 integer operations bounded, 1603 of 1906 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- compiler output changed — `examples/int/collatz.oro go`
- compiler output changed — `examples/int/fib.oro go`
- compiler output changed — `examples/int/power.oro go`
- now emits — `examples/native/sieve-js.oro js`

2 compile(s) accepted SLOWER — compile time 1.00x the baseline (median of 112 compiles over 300 ms); a second sweep kept 2 of 4 suspect(s); not paired against the baseline's binary: gauntlet/check/compiletime.txt has uncommitted changes, so no commit holds its compiler; the step's phases: sweep 1m14s, second sweep 1m12s, 2 pair(s) × 3 rounds 0s:

- `examples/json/tokenize.oro java` 906 → 1531 ms, 1.69x
- `examples/logic/windowtext.oro windows` 453 → 1203 ms, 2.66x

## 2026-11-21 — on c6206997, with uncommitted changes

**Reason:** ADR 0148 (midpoint-2026-11-21): the logic midpoint now emits on JavaScript, its literal 2^62 held exactly as Horner's form; bloch-midpoint, a new differential case, on four targets; no existing program's text changed

832 runs: 571 emitted, 261 refused; 12731 of 12785 integer operations bounded, 1603 of 1906 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- now emits — `examples/logic/midpoint.oro js`
- new source — `gauntlet/differential/cases/bloch-midpoint.oro go`
- new source — `gauntlet/differential/cases/bloch-midpoint.oro java`
- new source — `gauntlet/differential/cases/bloch-midpoint.oro js`
- new source — `gauntlet/differential/cases/bloch-midpoint.oro windows`

## 2026-11-21 — on 178e0ee4, with uncommitted changes

**Reason:** ADR 0149 (doubleword-2026-11-21): the double word on Go and the JVM; double-word, a new differential case, on four targets; no existing program's text changed

836 runs: 575 emitted, 261 refused; 12764 of 12818 integer operations bounded, 1603 of 1906 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/double-word.oro go`
- new source — `gauntlet/differential/cases/double-word.oro java`
- new source — `gauntlet/differential/cases/double-word.oro js`
- new source — `gauntlet/differential/cases/double-word.oro windows`

## 2026-11-21 — on c4886a04, with uncommitted changes

**Reason:** ADR 0150 (exact-2026-11-21): quotient-corner and u64-mulhi emit on JavaScript, over BigInt, printed by decimal; no program accepted before changed

836 runs: 576 emitted, 260 refused; 12766 of 12820 integer operations bounded, 1605 of 1908 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro go`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro java`
- now emits — `gauntlet/differential/cases/quotient-corner.oro js`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro windows`

## 2026-11-21 — on 672d9489, with uncommitted changes

**Reason:** ADR 0151 (pairsel-2026-11-21): JavaScript's unsigned word a pair only where it computes a value's uses. No emitted text changes; stein on js proves two more loops, its word variables ascribed after the rung and read through by size-change termination as the identity; inz on js is refused at its own decimal, a name the target provides, where add's result in U, now the host's BigInt, was refused before

836 runs: 576 emitted, 260 refused; 12766 of 12820 integer operations bounded, 1607 of 1908 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- compiler output changed — `examples/big/stein.oro js`
- compiler output changed — `examples/u128/inz.oro js`

## 2026-11-21 — on f33317c4, with uncommitted changes

**Reason:** split53 (pairsel-2026-11-21's gap 2): JavaScript's and, or and xor on its whole word by the split h*2^32 + l; bits-edges now emits on JavaScript, the only change

836 runs: 577 emitted, 259 refused; 12766 of 12820 integer operations bounded, 1607 of 1908 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- now emits — `gauntlet/differential/cases/bits-edges.oro js`

## 2026-11-21 — on 4188f866, with uncommitted changes

**Reason:** ADR 0152: the one set checked where it claims; a fit at each claim above the word and at each operation the decision does not bound, none at an operation with a finite fact; fixed limbs left for the host or K(N*) where an intermediate passes their width. 27 emitted texts: fewer fits on the hosts (a fit added at each claim), windows big-bits 19 fits fewer on K(N*), 171 counted operations and 19 loops with them; big-negmid answers its third input (ADR 0150's law), double-word on JavaScript; every differential case agrees

836 runs: 577 emitted, 259 refused; 12595 of 12649 integer operations bounded, 1588 of 1889 loops proven. compiler pass, differential pass, tooling pass.

28 change(s):

- emitted text changed — `examples/big/fact-limbs.oro go`
- emitted text changed — `examples/big/fact-limbs.oro java`
- emitted text changed — `examples/big/fact-limbs.oro js`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro go`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro java`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro js`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro go`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro java`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro js`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro go`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro java`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro js`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro go`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro java`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro js`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro go`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro java`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro js`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro java`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro js`
- emitted text changed — `gauntlet/differential/cases/bloch-midpoint.oro js`
- emitted text changed — `gauntlet/differential/cases/double-word.oro js`
- emitted text changed — `gauntlet/differential/cases/render.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro java`
- emitted text changed — `gauntlet/differential/cases/render.oro js`

3 compile(s) recorded FASTER:

- `examples/lines/shape.oro go` 1093 → 703 ms, 0.64x
- `gauntlet/differential/cases/render.oro windows` 3296 → 1921 ms, 0.58x
- `gauntlet/differential/cases/utf8-widths.oro windows` 937 → 437 ms, 0.47x

## 2026-11-22 — on 1e548d74, with uncommitted changes

**Reason:** ADR 0153: the double word holds a loop's variable; e-loop, a new differential case, emits on four targets; no other program's emission changes

840 runs: 581 emitted, 259 refused; 12595 of 12649 integer operations bounded, 1588 of 1889 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/e-loop.oro go`
- new source — `gauntlet/differential/cases/e-loop.oro java`
- new source — `gauntlet/differential/cases/e-loop.oro js`
- new source — `gauntlet/differential/cases/e-loop.oro windows`

## 2026-11-22 — on cb5db9b6, with uncommitted changes

**Reason:** keptnum: a kept definition's numeral is an integer at its callers (P4's inlining notes name the next reason on five windows files, their code unchanged); map-built, a new case on four targets

844 runs: 585 emitted, 259 refused; 12595 of 12649 integer operations bounded, 1588 of 1889 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- compiler output changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/map/collatz.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro windows`
- new source — `gauntlet/differential/cases/map-built.oro go`
- new source — `gauntlet/differential/cases/map-built.oro java`
- new source — `gauntlet/differential/cases/map-built.oro js`
- new source — `gauntlet/differential/cases/map-built.oro windows`

## 2026-11-22 — on 00369f19, with uncommitted changes

**Reason:** ADR 0154: a call's sort claim is a where-mark its copy reduced once more; pe on windows, refused before and after (P4 inlines it whole), now meets the reduction's step limit before the table-rule refusal

844 runs: 585 emitted, 259 refused; 12595 of 12649 integer operations bounded, 1588 of 1889 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- compiler output changed — `examples/pe/pe.oro windows`

## 2026-11-22 — on cb5aad95, with uncommitted changes

**Reason:** ADR 0156: integer constants fold exactly in Z and a point is its constant; the logic midpoint and quotient-corner on JavaScript and big-signed-ops on four targets each fold a closed term past the word into a constant, fewer operations, every case agreeing

844 runs: 585 emitted, 259 refused; 12595 of 12649 integer operations bounded, 1588 of 1889 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- emitted text changed — `examples/logic/midpoint.oro js`
- compiler output changed — `examples/logic/midpoint.oro js`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro go`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro java`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro js`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro js`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro js`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro js`

2 compile(s) recorded FASTER:

- `examples/json/tokenize.oro js` 1531 → 921 ms, 0.60x
- `examples/native/wndproc-win.oro windows` 703 → 437 ms, 0.62x

## 2026-11-23 — on 228a3c26, with uncommitted changes

**Reason:** ADR 0157: a constant of Z is the host's own, a Go package-level *big.Int, a JVM static BigInteger, a BigInt literal, windows' K(N*) numeral in read-only data; 19 files, each reading a constant where it built one, every case agreeing

844 runs: 585 emitted, 259 refused; 12504 of 12558 integer operations bounded, 1575 of 1876 loops proven. compiler pass, differential pass, tooling pass.

38 change(s):

- emitted text changed — `examples/logic/midpoint.oro js`
- compiler output changed — `examples/logic/midpoint.oro js`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro go`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro go`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro java`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro java`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro js`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro js`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro go`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro go`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro java`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro java`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro js`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro js`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro go`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro go`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro java`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro java`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro js`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro js`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro go`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro go`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro java`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro java`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro js`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro js`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro go`
- compiler output changed — `gauntlet/differential/cases/big-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro java`
- compiler output changed — `gauntlet/differential/cases/big-subdiv.oro java`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro js`
- compiler output changed — `gauntlet/differential/cases/big-subdiv.oro js`
- emitted text changed — `gauntlet/differential/cases/double-word.oro js`
- compiler output changed — `gauntlet/differential/cases/double-word.oro js`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro js`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro js`

## 2026-11-23 — on 62329dc7, with uncommitted changes

**Reason:** chapter 1 audit: the step limit quotes the outermost application it was reducing (Omega itself), not the innermost subterm re-wrapped by its binders, a term the program never had

844 runs: 585 emitted, 259 refused; 12504 of 12558 integer operations bounded, 1575 of 1876 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- compiler output changed — `examples/pe/pe.oro windows`

2 compile(s) recorded FASTER:

- `gauntlet/differential/cases/big-bits.oro windows` 76140 → 47640 ms, 0.63x
- `gauntlet/differential/cases/big-stein.oro windows` 69171 → 43703 ms, 0.63x

## 2026-11-23 — on 8ddf1b10, with uncommitted changes

**Reason:** ADR 0110: x*x is one operand twice, its interval [m^2, M^2]: new example closest.oro; big-sign and big-signed-ops on windows gain nuw on 20 additions of a square and a carry, both proven non-negative; power.oro's refusal prints [0, +inf]. -retime: the table's big-bits and big-stein were one quiet sweep's

848 runs: 589 emitted, 259 refused; 12546 of 12600 integer operations bounded, 1588 of 1889 loops proven. compiler pass, differential pass, tooling pass.

7 change(s):

- compiler output changed — `examples/int/power.oro go`
- new source — `examples/num/closest.oro go`
- new source — `examples/num/closest.oro java`
- new source — `examples/num/closest.oro js`
- new source — `examples/num/closest.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`

The compile-time baseline RE-RECORDED (-retime), the minimum of two sweeps — compile time 0.98x the baseline (median of 110 compiles over 300 ms); a second sweep kept 3 of 3 suspect(s); paired serially against the baseline's binary (e8a15ff), 0 confirmed, gauntlet/differential/cases/big-bits.oro windows cleared at 0.55x paired, gauntlet/differential/cases/big-stein.oro windows cleared at 0.99x paired, gauntlet/differential/cases/utf8-widths.oro windows cleared at 1.00x paired; 1 compile(s) FASTER than the baseline — -accept records them, so a regression back to the old time is caught; the step's phases: sweep 2m5s, second sweep 2m14s, the baseline's gen extracted and built 11s, 3 pair(s) × 3 rounds 10m12s.

1 compile(s) recorded FASTER:

- `gauntlet/differential/cases/codecs.oro windows` 734 → 406 ms, 0.55x

## 2026-11-23 — on 90d66679, with uncommitted changes

**Reason:** compile-time entries a serial pair cleared are corrected: big-bits and big-stein on windows held one low-mode sweep's times (gaterule-2026-11-23)

848 runs: 589 emitted, 259 refused; 12546 of 12600 integer operations bounded, 1588 of 1889 loops proven. compiler pass, differential pass, tooling pass.


3 compile-time entr(ies) corrected, each cleared by a pair:

- `gauntlet/differential/cases/codecs.oro windows` 406 → 683 ms; paired 281 → 296 ms, 1.06x
- `gauntlet/differential/cases/utf8-widths.oro windows` 359 → 661 ms; paired 265 → 265 ms, 1.00x
- `lib/os.oro windows` 140 → 420 ms; paired 125 → 125 ms, 1.00x

## 2026-11-23 — on d2a5487c, with uncommitted changes

**Reason:** ADR 0161: a program's definition is a fresh symbol; inz's override note gone, its JavaScript refusal the true one, no emitted program changed

848 runs: 589 emitted, 259 refused; 12550 of 12604 integer operations bounded, 1590 of 1892 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- compiler output changed — `examples/u128/inz.oro go`
- compiler output changed — `examples/u128/inz.oro java`
- compiler output changed — `examples/u128/inz.oro js`
- compiler output changed — `examples/u128/inz.oro windows`

## 2026-11-23 — on 5a4fa393, with uncommitted changes

**Reason:** ADR 0162: a case's patterns; examples/case/calendar.oro new on four targets, no existing program changed

852 runs: 593 emitted, 259 refused; 12652 of 12706 integer operations bounded, 1599 of 1901 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/case/calendar.oro go`
- new source — `examples/case/calendar.oro java`
- new source — `examples/case/calendar.oro js`
- new source — `examples/case/calendar.oro windows`

2 compile-time entr(ies) corrected, each cleared by a pair:

- `gauntlet/differential/cases/big-bits.oro windows` 47640 → 51298 ms; paired 47828 → 70187 ms, 1.47x
- `gauntlet/differential/cases/big-stein.oro windows` 43703 → 63273 ms; paired 55156 → 59843 ms, 1.08x

## 2026-11-24 — on 5d583825, with uncommitted changes

**Reason:** the first calibration, on a quiet machine

852 runs: 593 emitted, 259 refused; 12652 of 12706 integer operations bounded, 1599 of 1901 loops proven. compiler pass, differential pass, tooling skip.


1 compile-time entr(ies) corrected, each cleared by a pair:

- `gauntlet/differential/cases/nulfree.oro windows` 437 → 714 ms; paired 265 → 265 ms, 1.00x

## 2026-11-24 — on 458583b0, with uncommitted changes

**Reason:** nonempty.oro, the differential case of ADR 0163's nonempty, new on four targets; no existing program's text or refusal changed

856 runs: 597 emitted, 259 refused; 12660 of 12714 integer operations bounded, 1600 of 1902 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/nonempty.oro go`
- new source — `gauntlet/differential/cases/nonempty.oro java`
- new source — `gauntlet/differential/cases/nonempty.oro js`
- new source — `gauntlet/differential/cases/nonempty.oro windows`

## 2026-11-24 — on deb4a50a, with uncommitted changes

**Reason:** wndproc-win's MSG.hwnd an Option (ADR 0164's sweep): read back by the retraction, written to TranslateMessage and DispatchMessageA by the section; s . r = id on pointers, and clang -O2 emits byte-identical assembly (550 lines, 0 differing)

856 runs: 597 emitted, 259 refused; 12660 of 12714 integer operations bounded, 1600 of 1902 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/native/wndproc-win.oro windows`

## 2026-11-24 — on fdd3f1c4, with uncommitted changes

**Reason:** examples/trp/dialogs.oro, TinyRetroPad's file dialogs in J (ADR 0165), new on four targets: windows emits no function (no entry point), the hosts without Win32 refuse it; no existing program changed

860 runs: 598 emitted, 262 refused; 12660 of 12714 integer operations bounded, 1600 of 1902 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/trp/dialogs.oro go`
- new source — `examples/trp/dialogs.oro java`
- new source — `examples/trp/dialogs.oro js`
- new source — `examples/trp/dialogs.oro windows`

## 2026-11-24 — on 18d4508e, with uncommitted changes

**Reason:** examples/trp/file.oro, TinyRetroPad's LoadStartupFile in J, new on four targets (ADR 0168); no existing program's emission changed

864 runs: 599 emitted, 265 refused; 12660 of 12714 integer operations bounded, 1600 of 1902 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/trp/file.oro go`
- new source — `examples/trp/file.oro java`
- new source — `examples/trp/file.oro js`
- new source — `examples/trp/file.oro windows`

## 2026-11-25 — on ce019d5e, with uncommitted changes

**Reason:** csort, counting sort with its histogram written by a λ through a definition (ADR 0144 for a buffer, eachbuf-2026-11-25): a new program on go, js, java and windows, every other file byte-identical

868 runs: 603 emitted, 265 refused; 12795 of 12849 integer operations bounded, 1654 of 1956 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/callbacks/csort.oro go`
- new source — `examples/callbacks/csort.oro java`
- new source — `examples/callbacks/csort.oro js`
- new source — `examples/callbacks/csort.oro windows`

## 2026-11-25 — on f58a4f17, with uncommitted changes

**Reason:** sort.by (ADR 0173): lib/sort.oro new; freq sorts with the library's sort, its output unchanged; a difference compared with 0 is its terms compared (an ordered group's translation), so stein, big-bits and big-stein on windows lose 5-28 subs each, every icmp kept, the 49 operations folded away

876 runs: 611 emitted, 265 refused; 12754 of 12808 integer operations bounded, 1654 of 1956 loops proven. compiler pass, differential pass, tooling pass.

22 change(s):

- emitted text changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro js`
- compiler output changed — `examples/io/freq.oro js`
- emitted text changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro windows`
- new source — `gauntlet/differential/cases/sort-by.oro go`
- new source — `gauntlet/differential/cases/sort-by.oro java`
- new source — `gauntlet/differential/cases/sort-by.oro js`
- new source — `gauntlet/differential/cases/sort-by.oro windows`
- new source — `lib/sort.oro go`
- new source — `lib/sort.oro java`
- new source — `lib/sort.oro js`
- new source — `lib/sort.oro windows`

## 2026-11-25 — on 51000922, with uncommitted changes

**Reason:** ADR 0176: a rule at a host's argument is its extension, so examples/pe/pe.oro now compiles on windows (its output and its checksummed copy Go's, byte for byte, on two executables); every other program byte-identical

876 runs: 612 emitted, 264 refused; 13033 of 13087 integer operations bounded, 1672 of 1976 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- now emits — `examples/pe/pe.oro windows`

## 2026-11-25 — on 51000922, with uncommitted changes

**Reason:** ADR 0176: examples/pe/pe.oro on windows, now compiled, its string globals numbered by first appearance in the module's own order so the printer is a function of the text (ADR 0038)

876 runs: 612 emitted, 264 refused; 13033 of 13087 integer operations bounded, 1672 of 1976 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/pe/pe.oro windows`

## 2026-11-26 — on 55eaa239, with uncommitted changes

**Reason:** ADR 0179: a claim above the word is decided at its definition, so a proven claim's run-time fit is removed (render, big-negmid, big-sign, big-signed-ops, big-subdiv, fact-limbs, big-divmod, bloch-midpoint and double-word on JavaScript); closed bit expressions fold (codecs, popcount on Go); the decision exact past 2^190 and Theorem 3 bound loop products, so big-bits compiles on every target and inz on one more; popcount on windows +17% binary, run time unchanged (36-38 ms against 39-48 ms interleaved); big-sign's claim made true (-2^202..2^200); stein, big-stein and collatz on windows: only the reason a definition is inlined changed, their code identical

876 runs: 613 emitted, 263 refused; 14197 of 14251 integer operations bounded, 1840 of 2144 loops proven. compiler pass, differential pass, tooling pass.

63 change(s):

- emitted text changed — `examples/big/fact-limbs.oro go`
- emitted text changed — `examples/big/fact-limbs.oro java`
- emitted text changed — `examples/big/fact-limbs.oro js`
- emitted text changed — `examples/big/popcount.oro go`
- compiler output changed — `examples/big/popcount.oro go`
- emitted text changed — `examples/big/popcount.oro java`
- compiler output changed — `examples/big/popcount.oro java`
- emitted text changed — `examples/big/popcount.oro js`
- compiler output changed — `examples/big/popcount.oro js`
- emitted text changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/render.oro go`
- emitted text changed — `examples/big/render.oro java`
- emitted text changed — `examples/big/render.oro js`
- compiler output changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/map/collatz.oro windows`
- now emits — `examples/u128/inz.oro js`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro go`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro java`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro js`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro go`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro java`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro js`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro go`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro java`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro js`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro go`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro go`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro java`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro java`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro js`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro js`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro go`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro go`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro java`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro java`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro js`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro js`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro go`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro java`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro js`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro java`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro js`
- emitted text changed — `gauntlet/differential/cases/bloch-midpoint.oro js`
- emitted text changed — `gauntlet/differential/cases/codecs.oro go`
- compiler output changed — `gauntlet/differential/cases/codecs.oro go`
- emitted text changed — `gauntlet/differential/cases/codecs.oro java`
- compiler output changed — `gauntlet/differential/cases/codecs.oro java`
- emitted text changed — `gauntlet/differential/cases/codecs.oro js`
- compiler output changed — `gauntlet/differential/cases/codecs.oro js`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/double-word.oro js`
- emitted text changed — `gauntlet/differential/cases/render.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro java`
- emitted text changed — `gauntlet/differential/cases/render.oro js`

## 2026-11-26 — on 79c85ee5, with uncommitted changes

**Reason:** the compiler step's test weights re-recorded (-retest): the tests added since the table was last written (the arrow, the claim above the word, the sorted copy's four) were weighed at its median, and a group ran past go test's forty minutes

876 runs: 613 emitted, 263 refused; 14197 of 14251 integer operations bounded, 1840 of 2144 loops proven. compiler pass, differential pass, tooling pass.


## 2026-11-26 — on fb343cdf, with uncommitted changes

**Reason:** lib/order.oro, a new library of one set (ADR 0180); no other emission changed

880 runs: 617 emitted, 263 refused; 14197 of 14251 integer operations bounded, 1840 of 2144 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `lib/order.oro go`
- new source — `lib/order.oro java`
- new source — `lib/order.oro js`
- new source — `lib/order.oro windows`

## 2026-11-26 — on 364deba9, with uncommitted changes

**Reason:** the merge proven once (merge-2026-11-26): examples/logic/merge.oro new on four targets; horner's windows result range, from a loop's thresholds reading a table's length

884 runs: 621 emitted, 263 refused; 14287 of 14341 integer operations bounded, 1861 of 2165 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- emitted text changed — `examples/callbacks/horner.oro windows`
- new source — `examples/logic/merge.oro go`
- new source — `examples/logic/merge.oro java`
- new source — `examples/logic/merge.oro js`
- new source — `examples/logic/merge.oro windows`

## 2026-11-26 — on daa703e2, with uncommitted changes

**Reason:** no emission change; the guarded rank's tests' weights (rankrange-2026-11-26)

884 runs: 621 emitted, 263 refused; 14287 of 14341 integer operations bounded, 1861 of 2165 loops proven. compiler pass, differential pass, tooling pass.


## 2026-11-26 — on 1ba73da8, with uncommitted changes

**Reason:** mod is the language's definition over % (ADR 0182, mod-2026-11-26): the term in place of Go's and JavaScript's closures and the JVM's floorMod, and the remainder alone where the dividend is proven non-negative, on four targets

884 runs: 621 emitted, 263 refused; 14287 of 14341 integer operations bounded, 1861 of 2165 loops proven. compiler pass, differential pass, tooling pass.

13 change(s):

- emitted text changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ledger.oro js`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro go`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro java`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro js`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits.oro go`
- emitted text changed — `gauntlet/differential/cases/bits.oro java`
- emitted text changed — `gauntlet/differential/cases/bits.oro js`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro java`

## 2026-11-26 — on 1ba73da8, with uncommitted changes

**Reason:** mod is the language's definition over % (ADR 0182, mod-2026-11-26): a double word's mod the printer's again, double-word's two files as before

884 runs: 621 emitted, 263 refused; 14287 of 14341 integer operations bounded, 1861 of 2165 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `gauntlet/differential/cases/double-word.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro java`

## 2026-11-26 — on 0b11a1b6, with uncommitted changes

**Reason:** Go's checked forms are terms over its wrapping operations (templates-2026-11-26): wordcount-go, limb-subdiv and shift-div under -checked inline the term where the closure was called, G4 the same within noise; Go's mul_exact traps (-1)*(-2^63), which its template did not

884 runs: 621 emitted, 263 refused; 14287 of 14341 integer operations bounded, 1861 of 2165 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/native/wordcount-go.oro go`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro go`

## 2026-11-27 — on 338d24e4, with uncommitted changes

**Reason:** ADR 0183: a condition is refined as the join of its disjuncts and a proven invariant is assumed at its loop's head; the decision's unsound reading of a ∧ (c ∨ y) removed; finer proofs (dead arms of literal instances and duplicated tail paths, two windows definitions kept), wc, wc-nested and repair proven by stated invariants; the benchmarked functions unchanged (disjuncts-2026-11-27)

884 runs: 621 emitted, 263 refused; 14274 of 14328 integer operations bounded, 1856 of 2159 loops proven. compiler pass, differential pass, tooling pass.

39 change(s):

- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro java`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro java`
- emitted text changed — `examples/logic/bsearch.oro go`
- emitted text changed — `examples/logic/bsearch.oro java`
- emitted text changed — `examples/logic/bsearch.oro js`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/merge.oro go`
- emitted text changed — `examples/logic/merge.oro java`
- emitted text changed — `examples/logic/merge.oro js`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- compiler output changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/os/wc-nested.oro go`
- emitted text changed — `examples/os/wc.oro go`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`

## 2026-11-27 — on 0c693bcb, with uncommitted changes

**Reason:** ADR 0184: a fragment is its package's; tally's host module moved to examples/tally/host/ (its two fragment files' refusals renamed); emitted code unchanged (fragments-2026-11-27)

884 runs: 621 emitted, 263 refused; 14274 of 14328 integer operations bounded, 1856 of 2159 loops proven. compiler pass, differential pass, tooling pass.

20 change(s):

- source removed — `examples/tally/host-go.oro go`
- source removed — `examples/tally/host-go.oro java`
- source removed — `examples/tally/host-go.oro js`
- source removed — `examples/tally/host-go.oro windows`
- source removed — `examples/tally/host-java.oro go`
- source removed — `examples/tally/host-java.oro java`
- source removed — `examples/tally/host-java.oro js`
- source removed — `examples/tally/host-java.oro windows`
- new source — `examples/tally/host/go.oro go`
- new source — `examples/tally/host/go.oro java`
- new source — `examples/tally/host/go.oro js`
- new source — `examples/tally/host/go.oro windows`
- new source — `examples/tally/host/java.oro go`
- new source — `examples/tally/host/java.oro java`
- new source — `examples/tally/host/java.oro js`
- new source — `examples/tally/host/java.oro windows`
- compiler output changed — `examples/tally/tally.oro go`
- compiler output changed — `examples/tally/tally.oro java`
- compiler output changed — `examples/tally/tally.oro js`
- compiler output changed — `examples/tally/tally.oro windows`

## 2026-11-27 — on 0c693bcb, with uncommitted changes

**Reason:** ADR 0184: a fragment is its package's; tally's host module moved to examples/tally/tallyhost/ (its fragment files' refusals renamed, its own refusal naming tallyhost); emitted code unchanged (fragments-2026-11-27)

884 runs: 621 emitted, 263 refused; 14274 of 14328 integer operations bounded, 1856 of 2159 loops proven. compiler pass, differential pass, tooling pass.

20 change(s):

- source removed — `examples/tally/host/go.oro go`
- source removed — `examples/tally/host/go.oro java`
- source removed — `examples/tally/host/go.oro js`
- source removed — `examples/tally/host/go.oro windows`
- source removed — `examples/tally/host/java.oro go`
- source removed — `examples/tally/host/java.oro java`
- source removed — `examples/tally/host/java.oro js`
- source removed — `examples/tally/host/java.oro windows`
- compiler output changed — `examples/tally/tally.oro go`
- compiler output changed — `examples/tally/tally.oro java`
- compiler output changed — `examples/tally/tally.oro js`
- compiler output changed — `examples/tally/tally.oro windows`
- new source — `examples/tally/tallyhost/go.oro go`
- new source — `examples/tally/tallyhost/go.oro java`
- new source — `examples/tally/tallyhost/go.oro js`
- new source — `examples/tally/tallyhost/go.oro windows`
- new source — `examples/tally/tallyhost/java.oro go`
- new source — `examples/tally/tallyhost/java.oro java`
- new source — `examples/tally/tallyhost/java.oro js`
- new source — `examples/tally/tallyhost/java.oro windows`

## 2026-11-27 — on 031dd369, with uncommitted changes

**Reason:** JavaScript's checked forms are terms by Lemma S (jschecked-2026-11-27): the two -checked differential cases on JavaScript print the host's operation, Number.isSafeInteger and the throw where they printed a closure; +2 operations proven after the interpretation

884 runs: 621 emitted, 263 refused; 14276 of 14328 integer operations bounded, 1856 of 2159 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro js`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro js`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro js`

## 2026-11-27 — on 472d2cdd, with uncommitted changes

**Reason:** math/bits Add64 and Sub64 declared as they are, the carry a uint64 in {0, 1} by its ensure (coercions-2026-11-27): Go's u128 prints the host call where it printed a closure

884 runs: 621 emitted, 263 refused; 14276 of 14328 integer operations bounded, 1856 of 2159 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- emitted text changed — `examples/u128/factorials.oro go`
- compiler output changed — `examples/u128/factorials.oro go`
- emitted text changed — `lib/num/u128.oro go`
- compiler output changed — `lib/num/u128.oro go`

## 2026-11-27 — on e8222dcb, with uncommitted changes

**Reason:** ADR 0185: the power x ^ n, the monoid homomorphism of N into (Z, *), the language's on every target; the differential's pow and pow-big are new sources, no existing program changed (powers-2026-11-27)

892 runs: 629 emitted, 263 refused; 14473 of 14525 integer operations bounded, 1922 of 2225 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- new source — `gauntlet/differential/cases/pow-big.oro go`
- new source — `gauntlet/differential/cases/pow-big.oro java`
- new source — `gauntlet/differential/cases/pow-big.oro js`
- new source — `gauntlet/differential/cases/pow-big.oro windows`
- new source — `gauntlet/differential/cases/pow.oro go`
- new source — `gauntlet/differential/cases/pow.oro java`
- new source — `gauntlet/differential/cases/pow.oro js`
- new source — `gauntlet/differential/cases/pow.oro windows`

## 2026-11-27 — on 31ef6c0f, with uncommitted changes

**Reason:** hosttype-2026-11-27: the twelve Go coercions declared as the host gives them, each several-result component converted into its carrier after the call (uint64(vh) for U, as int(vh) for S); the same machine code on u128 and factorials, 32 instructions fewer on lines

892 runs: 629 emitted, 263 refused; 14473 of 14525 integer operations bounded, 1922 of 2225 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/lines/lines.oro go`
- emitted text changed — `examples/u128/factorials.oro go`
- emitted text changed — `lib/num/u128.oro go`

## 2026-11-27 — on 356d7e68, with uncommitted changes

**Reason:** eq-2026-11-27: equality as the diagonal (ADR 0186): the eq differential case and lib/eq.oro new; the sum's zero section on every producer, JavaScript's absent map payload the zero of its type (r ?? 0) and the JVM's zero of a string "" (initializers); proofs +20 operations, all the new case's

900 runs: 635 emitted, 265 refused; 14493 of 14545 integer operations bounded, 1922 of 2225 loops proven. compiler pass, differential pass, tooling pass.

13 change(s):

- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/map/collatz.oro js`
- emitted text changed — `examples/map/twosum.oro js`
- emitted text changed — `examples/num/ledger.oro java`
- new source — `gauntlet/differential/cases/eq.oro go`
- new source — `gauntlet/differential/cases/eq.oro java`
- new source — `gauntlet/differential/cases/eq.oro js`
- new source — `gauntlet/differential/cases/eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro java`
- new source — `lib/eq.oro go`
- new source — `lib/eq.oro java`
- new source — `lib/eq.oro js`
- new source — `lib/eq.oro windows`

## 2026-11-27 — on a8510f2c, with uncommitted changes

**Reason:** order-2026-11-27: UTF-8's isomorphism named (utf8_encode new, utf8_text renamed utf8_decode), lib/order (compare on tables in the language, compare_strings with a cell per host where measured faster and agreeing), freq's wcmp on order.compare with its emitted text unchanged; the lexorder case and lib/order's sources new

924 runs: 639 emitted, 285 refused; 14575 of 14627 integer operations bounded, 1936 of 2239 loops proven. compiler pass, differential pass, tooling pass.

25 change(s):

- compiler output changed — `examples/io/freq.oro windows`
- new source — `gauntlet/differential/cases/lexorder.oro go`
- new source — `gauntlet/differential/cases/lexorder.oro java`
- new source — `gauntlet/differential/cases/lexorder.oro js`
- new source — `gauntlet/differential/cases/lexorder.oro windows`
- new source — `lib/order/go.oro go`
- new source — `lib/order/go.oro java`
- new source — `lib/order/go.oro js`
- new source — `lib/order/go.oro windows`
- new source — `lib/order/java.oro go`
- new source — `lib/order/java.oro java`
- new source — `lib/order/java.oro js`
- new source — `lib/order/java.oro windows`
- new source — `lib/order/js.oro go`
- new source — `lib/order/js.oro java`
- new source — `lib/order/js.oro js`
- new source — `lib/order/js.oro windows`
- new source — `lib/order/lex.oro go`
- new source — `lib/order/lex.oro java`
- new source — `lib/order/lex.oro js`
- new source — `lib/order/lex.oro windows`
- new source — `lib/order/windows.oro go`
- new source — `lib/order/windows.oro java`
- new source — `lib/order/windows.oro js`
- new source — `lib/order/windows.oro windows`

## 2026-11-27 — on 2e4ca10e, with uncommitted changes

**Reason:** the test weights re-recorded (checktime-2026-11-27); emission unchanged

924 runs: 639 emitted, 285 refused; 14575 of 14627 integer operations bounded, 1936 of 2239 loops proven. compiler pass, differential pass, tooling pass.


## 2026-11-28 — on 9e06ca42, with uncommitted changes

**Reason:** the Go library's regexp declared by hand: tally on Go without its generated layer is refused at MustCompile, set aside, where FindStringSubmatch was unbound (golib-regexp-2026-11-28)

924 runs: 639 emitted, 285 refused; 14575 of 14627 integer operations bounded, 1936 of 2239 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- compiler output changed — `examples/tally/tally.oro go`

## 2026-11-28 — on a6b43712, with uncommitted changes

**Reason:** os/host's Go WriteFile calls the hand go/os.WriteFile at 438 (0o666): the mode now spelled os.FileMode(438), the same value; the acceptance harness's hand layer nearer than the generated

924 runs: 639 emitted, 285 refused; 14575 of 14627 integer operations bounded, 1936 of 2239 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/errors/ignore.oro go`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/pe/pe.oro go`

## 2026-11-28 — on 6e5cd0a8, with uncommitted changes

**Reason:** os/host on Go: text_of, Args and Getenv are go.text composed with how the bytes arrive, the UTF-8 decoder written once (Args gains utf8.ValidString's fast path); ReadAt kept a template

924 runs: 639 emitted, 285 refused; 14575 of 14627 integer operations bounded, 1936 of 2239 loops proven. compiler pass, differential pass, tooling pass.

10 change(s):

- emitted text changed — `examples/hash/crc32.oro go`
- emitted text changed — `examples/hash/fnv.oro go`
- emitted text changed — `examples/io/cmp.oro go`
- emitted text changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/wc.oro go`
- emitted text changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/pe/pe.oro go`

## 2026-11-28 — on f16f118d, with uncommitted changes

**Reason:** os.ReadAt on Go is a term over Open, File.ReadAt and Close, where its template answered a directory's read as an empty file (delta-2026-11-28): cmp, roundtrip and pe on Go; no count and no refusal changed

924 runs: 639 emitted, 285 refused; 14575 of 14627 integer operations bounded, 1936 of 2239 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/io/cmp.oro go`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/pe/pe.oro go`

## 2026-11-28 — on 6ca211cd, with uncommitted changes

**Reason:** a void C function's unsigned parameter takes its argument by iota_U, as an expression's does (voidarg-2026-11-29): 38 identity conversions on windows in 14 files, no count and no refusal changed

924 runs: 639 emitted, 285 refused; 14575 of 14627 integer operations bounded, 1936 of 2239 loops proven. compiler pass, differential pass, tooling pass.

14 change(s):

- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-11-29 — on a571fbc3, with uncommitted changes

**Reason:** a result bound and then read is substituted at its readers, where it copied what follows, and a stable test is decided in its arms (sumbind-2026-11-29): cmp, roundtrip, lines, ledger and pe, none longer; one copied operation of lines fewer, 14,574 of 14,626

924 runs: 639 emitted, 285 refused; 14574 of 14626 integer operations bounded, 1936 of 2239 loops proven. compiler pass, differential pass, tooling pass.

11 change(s):

- emitted text changed — `examples/io/cmp.oro go`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/roundtrip.oro js`
- emitted text changed — `examples/lines/lines.oro go`
- compiler output changed — `examples/lines/lines.oro go`
- emitted text changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ledger.oro js`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro go`

## 2026-11-29 — on 776c053f, with uncommitted changes

**Reason:** the sort Q (quotients-2026-11-29, rational-2026-11-29): numerals in lowest terms, the ledger's constants smaller on four targets; a word read back from the rung keeps its fact, stein and big-bits on Java and windows (measured 1.00x and 0.99x), three of stein's loops on JavaScript proven, 1,939 of 2,239; the differential case quotients new

928 runs: 643 emitted, 285 refused; 14574 of 14626 integer operations bounded, 1939 of 2239 loops proven. compiler pass, differential pass, tooling pass.

16 change(s):

- emitted text changed — `examples/big/stein.oro java`
- compiler output changed — `examples/big/stein.oro js`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ledger.oro js`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro java`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro java`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- new source — `gauntlet/differential/cases/quotients.oro go`
- new source — `gauntlet/differential/cases/quotients.oro java`
- new source — `gauntlet/differential/cases/quotients.oro js`
- new source — `gauntlet/differential/cases/quotients.oro windows`

## 2026-11-29 — on ce725c87, with uncommitted changes

**Reason:** examples/callbacks/visitor.oro added: a λ under EnumWindows counts, keeps and stops (ADR 0192); every other program byte-identical

932 runs: 644 emitted, 288 refused; 14592 of 14644 integer operations bounded, 1944 of 2244 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/callbacks/visitor.oro go`
- new source — `examples/callbacks/visitor.oro java`
- new source — `examples/callbacks/visitor.oro js`
- new source — `examples/callbacks/visitor.oro windows`

## 2026-11-29 — on ef72032b, with uncommitted changes

**Reason:** examples/os/tree.oro added: du's totals by Go's WalkDir, an Option at a callback (ADR 0190); every other program byte-identical

936 runs: 645 emitted, 291 refused; 14600 of 14652 integer operations bounded, 1944 of 2244 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/os/tree.oro go`
- new source — `examples/os/tree.oro java`
- new source — `examples/os/tree.oro js`
- new source — `examples/os/tree.oro windows`

## 2026-11-29 — on 7985db84, with uncommitted changes

**Reason:** examples/num/heron.oro added: square roots by Newton's iteration on doubles (ADR 0194's program); every other program byte-identical

940 runs: 649 emitted, 291 refused; 14654 of 14706 integer operations bounded, 1957 of 2257 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/num/heron.oro go`
- new source — `examples/num/heron.oro java`
- new source — `examples/num/heron.oro js`
- new source — `examples/num/heron.oro windows`

## 2026-11-29 — on 26366a82, with uncommitted changes

**Reason:** tail-win.oro added: two segments of one buffer at RtlMoveMemory (ADR 0084 item 6), a statement over a buffer (ADR 0070), a live buffer read by a call that gives it back (ADR 0191); every other program unchanged

944 runs: 650 emitted, 294 refused; 14677 of 14729 integer operations bounded, 1965 of 2265 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/native/tail-win.oro go`
- new source — `examples/native/tail-win.oro java`
- new source — `examples/native/tail-win.oro js`
- new source — `examples/native/tail-win.oro windows`

## 2026-11-30 — on 24a306e6, with uncommitted changes

**Reason:** header-win.oro added: a nested struct by its address (ADR 0136 item 2); every other program unchanged

948 runs: 651 emitted, 297 refused; 14687 of 14739 integer operations bounded, 1970 of 2270 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/native/header-win.oro go`
- new source — `examples/native/header-win.oro java`
- new source — `examples/native/header-win.oro js`
- new source — `examples/native/header-win.oro windows`

## 2026-11-30 — on dbe297e8, with uncommitted changes

**Reason:** counter.oro added, the first page, refused on the four targets; every other program unchanged (ADR 0193, kept)

952 runs: 651 emitted, 301 refused; 14687 of 14739 integer operations bounded, 1970 of 2270 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/browser/counter.oro go`
- new source — `examples/browser/counter.oro java`
- new source — `examples/browser/counter.oro js`
- new source — `examples/browser/counter.oro windows`

## 2026-11-30 — on 9551b0c4, with uncommitted changes

**Reason:** the JavaScript column is the browser's, and node's for what the browser refuses (hamza: first class); the 156 texts byte-identical under their new names, counter.oro added

970 runs: 653 emitted, 317 refused; 14689 of 14741 integer operations bounded, 1970 of 2270 loops proven. compiler pass, differential pass, tooling pass.

500 change(s):

- new source — `examples/big/fact-limbs.oro browser`
- source removed — `examples/big/fact-limbs.oro js`
- new source — `examples/big/fact.oro browser`
- source removed — `examples/big/fact.oro js`
- new source — `examples/big/fib.oro browser`
- source removed — `examples/big/fib.oro js`
- new source — `examples/big/limbs.oro browser`
- source removed — `examples/big/limbs.oro js`
- new source — `examples/big/pair.oro browser`
- source removed — `examples/big/pair.oro js`
- new source — `examples/big/popcount.oro browser`
- source removed — `examples/big/popcount.oro js`
- new source — `examples/big/power.oro browser`
- source removed — `examples/big/power.oro js`
- new source — `examples/big/render.oro browser`
- source removed — `examples/big/render.oro js`
- new source — `examples/big/stein.oro browser`
- source removed — `examples/big/stein.oro js`
- new source — `examples/browser/counter.oro browser`
- source removed — `examples/browser/counter.oro js`
- new source — `examples/callbacks/allwindows.oro browser`
- source removed — `examples/callbacks/allwindows.oro js`
- new source — `examples/callbacks/caesar.oro browser`
- source removed — `examples/callbacks/caesar.oro js`
- new source — `examples/callbacks/csort.oro browser`
- source removed — `examples/callbacks/csort.oro js`
- new source — `examples/callbacks/dyck.oro browser`
- source removed — `examples/callbacks/dyck.oro js`
- new source — `examples/callbacks/horner.oro browser`
- source removed — `examples/callbacks/horner.oro js`
- new source — `examples/callbacks/kadane.oro browser`
- source removed — `examples/callbacks/kadane.oro js`
- new source — `examples/callbacks/once.oro browser`
- source removed — `examples/callbacks/once.oro js`
- new source — `examples/callbacks/prefix.oro browser`
- source removed — `examples/callbacks/prefix.oro js`
- new source — `examples/callbacks/quantifiers.oro browser`
- source removed — `examples/callbacks/quantifiers.oro js`
- new source — `examples/callbacks/semilattice.oro browser`
- source removed — `examples/callbacks/semilattice.oro js`
- new source — `examples/callbacks/visitor.oro browser`
- source removed — `examples/callbacks/visitor.oro js`
- new source — `examples/case/calendar.oro browser`
- source removed — `examples/case/calendar.oro js`
- new source — `examples/dot.oro browser`
- source removed — `examples/dot.oro js`
- new source — `examples/errors/discard.oro browser`
- source removed — `examples/errors/discard.oro js`
- new source — `examples/errors/expect.oro browser`
- source removed — `examples/errors/expect.oro js`
- new source — `examples/errors/ignore.oro browser`
- source removed — `examples/errors/ignore.oro js`
- new source — `examples/errors/ignore.oro node`
- new source — `examples/errors/slots.oro browser`
- source removed — `examples/errors/slots.oro js`
- new source — `examples/hash/crc32.oro browser`
- source removed — `examples/hash/crc32.oro js`
- new source — `examples/hash/crc32.oro node`
- new source — `examples/hash/fnv.oro browser`
- source removed — `examples/hash/fnv.oro js`
- new source — `examples/hash/fnv.oro node`
- new source — `examples/hello.oro browser`
- source removed — `examples/hello.oro js`
- new source — `examples/int/collatz.oro browser`
- source removed — `examples/int/collatz.oro js`
- new source — `examples/int/digit-sum.oro browser`
- source removed — `examples/int/digit-sum.oro js`
- new source — `examples/int/fib.oro browser`
- source removed — `examples/int/fib.oro js`
- new source — `examples/int/gcd.oro browser`
- source removed — `examples/int/gcd.oro js`
- new source — `examples/int/power.oro browser`
- source removed — `examples/int/power.oro js`
- new source — `examples/int/sum-range.oro browser`
- source removed — `examples/int/sum-range.oro js`
- new source — `examples/io/cmp.oro browser`
- source removed — `examples/io/cmp.oro js`
- new source — `examples/io/cmp.oro node`
- new source — `examples/io/count.oro browser`
- source removed — `examples/io/count.oro js`
- new source — `examples/io/count.oro node`
- new source — `examples/io/freq.oro browser`
- source removed — `examples/io/freq.oro js`
- new source — `examples/io/freq.oro node`
- new source — `examples/io/jsonfmt.oro browser`
- source removed — `examples/io/jsonfmt.oro js`
- new source — `examples/io/jsonfmt.oro node`
- new source — `examples/io/roundtrip.oro browser`
- source removed — `examples/io/roundtrip.oro js`
- new source — `examples/io/roundtrip.oro node`
- new source — `examples/io/wc.oro browser`
- source removed — `examples/io/wc.oro js`
- new source — `examples/io/wc.oro node`
- new source — `examples/json/tokenize.oro browser`
- source removed — `examples/json/tokenize.oro js`
- new source — `examples/json/tree.oro browser`
- source removed — `examples/json/tree.oro js`
- new source — `examples/kara/core.oro browser`
- source removed — `examples/kara/core.oro js`
- new source — `examples/kara/workspace.oro browser`
- source removed — `examples/kara/workspace.oro js`
- new source — `examples/lines/ages.oro browser`
- source removed — `examples/lines/ages.oro js`
- new source — `examples/lines/lines.oro browser`
- source removed — `examples/lines/lines.oro js`
- new source — `examples/lines/shape.oro browser`
- source removed — `examples/lines/shape.oro js`
- new source — `examples/logic/bsearch.oro browser`
- source removed — `examples/logic/bsearch.oro js`
- new source — `examples/logic/leap.oro browser`
- source removed — `examples/logic/leap.oro js`
- new source — `examples/logic/maximum.oro browser`
- source removed — `examples/logic/maximum.oro js`
- new source — `examples/logic/merge.oro browser`
- source removed — `examples/logic/merge.oro js`
- new source — `examples/logic/midpoint.oro browser`
- source removed — `examples/logic/midpoint.oro js`
- new source — `examples/logic/segment.oro browser`
- source removed — `examples/logic/segment.oro js`
- new source — `examples/logic/sorted.oro browser`
- source removed — `examples/logic/sorted.oro js`
- new source — `examples/logic/windowtext.oro browser`
- source removed — `examples/logic/windowtext.oro js`
- new source — `examples/map/collatz.oro browser`
- source removed — `examples/map/collatz.oro js`
- new source — `examples/map/dynamic.oro browser`
- source removed — `examples/map/dynamic.oro js`
- new source — `examples/map/twosum.oro browser`
- source removed — `examples/map/twosum.oro js`
- new source — `examples/match/runs.oro browser`
- source removed — `examples/match/runs.oro js`
- new source — `examples/modules.oro browser`
- source removed — `examples/modules.oro js`
- new source — `examples/native/centroid.oro browser`
- source removed — `examples/native/centroid.oro js`
- new source — `examples/native/divmod-go.oro browser`
- source removed — `examples/native/divmod-go.oro js`
- new source — `examples/native/divmod-java.oro browser`
- source removed — `examples/native/divmod-java.oro js`
- new source — `examples/native/dot.oro browser`
- source removed — `examples/native/dot.oro js`
- new source — `examples/native/filter-go.oro browser`
- source removed — `examples/native/filter-go.oro js`
- new source — `examples/native/generic-go.oro browser`
- source removed — `examples/native/generic-go.oro js`
- new source — `examples/native/generic-java.oro browser`
- source removed — `examples/native/generic-java.oro js`
- new source — `examples/native/generic-js.oro browser`
- source removed — `examples/native/generic-js.oro js`
- new source — `examples/native/generic-win.oro browser`
- source removed — `examples/native/generic-win.oro js`
- new source — `examples/native/header-win.oro browser`
- source removed — `examples/native/header-win.oro js`
- new source — `examples/native/hello-win.oro browser`
- source removed — `examples/native/hello-win.oro js`
- new source — `examples/native/report-go.oro browser`
- source removed — `examples/native/report-go.oro js`
- new source — `examples/native/report-java.oro browser`
- source removed — `examples/native/report-java.oro js`
- new source — `examples/native/report-js.oro browser`
- source removed — `examples/native/report-js.oro js`
- new source — `examples/native/save-win.oro browser`
- source removed — `examples/native/save-win.oro js`
- new source — `examples/native/search.oro browser`
- source removed — `examples/native/search.oro js`
- new source — `examples/native/shortcircuit-go.oro browser`
- source removed — `examples/native/shortcircuit-go.oro js`
- new source — `examples/native/shortcircuit-win.oro browser`
- source removed — `examples/native/shortcircuit-win.oro js`
- new source — `examples/native/sieve-java.oro browser`
- source removed — `examples/native/sieve-java.oro js`
- new source — `examples/native/sieve-js.oro browser`
- source removed — `examples/native/sieve-js.oro js`
- new source — `examples/native/smooth-go.oro browser`
- source removed — `examples/native/smooth-go.oro js`
- new source — `examples/native/smooth-java.oro browser`
- source removed — `examples/native/smooth-java.oro js`
- new source — `examples/native/smooth-js.oro browser`
- source removed — `examples/native/smooth-js.oro js`
- new source — `examples/native/status-win.oro browser`
- source removed — `examples/native/status-win.oro js`
- new source — `examples/native/tail-win.oro browser`
- source removed — `examples/native/tail-win.oro js`
- new source — `examples/native/wndproc-win.oro browser`
- source removed — `examples/native/wndproc-win.oro js`
- new source — `examples/native/wordcount-go.oro browser`
- source removed — `examples/native/wordcount-go.oro js`
- new source — `examples/native/wordcount-java.oro browser`
- source removed — `examples/native/wordcount-java.oro js`
- new source — `examples/native/wordcount-js.oro browser`
- source removed — `examples/native/wordcount-js.oro js`
- new source — `examples/num/closest.oro browser`
- source removed — `examples/num/closest.oro js`
- new source — `examples/num/heron.oro browser`
- source removed — `examples/num/heron.oro js`
- new source — `examples/num/ledger.oro browser`
- source removed — `examples/num/ledger.oro js`
- new source — `examples/num/ledger.oro node`
- new source — `examples/os/du.oro browser`
- source removed — `examples/os/du.oro js`
- new source — `examples/os/ls.oro browser`
- source removed — `examples/os/ls.oro js`
- new source — `examples/os/tree.oro browser`
- source removed — `examples/os/tree.oro js`
- new source — `examples/os/wc-nested.oro browser`
- source removed — `examples/os/wc-nested.oro js`
- new source — `examples/os/wc.oro browser`
- source removed — `examples/os/wc.oro js`
- new source — `examples/pe/pe.oro browser`
- source removed — `examples/pe/pe.oro js`
- new source — `examples/pe/pe.oro node`
- new source — `examples/smooth.oro browser`
- source removed — `examples/smooth.oro js`
- new source — `examples/sum/parse.oro browser`
- source removed — `examples/sum/parse.oro js`
- new source — `examples/table/alloc.oro browser`
- source removed — `examples/table/alloc.oro js`
- new source — `examples/table/dot.oro browser`
- source removed — `examples/table/dot.oro js`
- new source — `examples/table/idot.oro browser`
- source removed — `examples/table/idot.oro js`
- new source — `examples/table/magic.oro browser`
- source removed — `examples/table/magic.oro js`
- new source — `examples/table/shoelace.oro browser`
- source removed — `examples/table/shoelace.oro js`
- new source — `examples/table/sieve-win.oro browser`
- source removed — `examples/table/sieve-win.oro js`
- new source — `examples/table/sieve.oro browser`
- source removed — `examples/table/sieve.oro js`
- new source — `examples/tally/tally.oro browser`
- source removed — `examples/tally/tally.oro js`
- new source — `examples/tally/tallyhost/go.oro browser`
- source removed — `examples/tally/tallyhost/go.oro js`
- new source — `examples/tally/tallyhost/java.oro browser`
- source removed — `examples/tally/tallyhost/java.oro js`
- new source — `examples/trp/dialogs.oro browser`
- source removed — `examples/trp/dialogs.oro js`
- new source — `examples/trp/file.oro browser`
- source removed — `examples/trp/file.oro js`
- new source — `examples/u128/factorials.oro browser`
- source removed — `examples/u128/factorials.oro js`
- new source — `examples/u128/inz.oro browser`
- source removed — `examples/u128/inz.oro js`
- new source — `gauntlet/differential/cases/alloc-copies.oro browser`
- source removed — `gauntlet/differential/cases/alloc-copies.oro js`
- new source — `gauntlet/differential/cases/array-literal.oro browser`
- source removed — `gauntlet/differential/cases/array-literal.oro js`
- new source — `gauntlet/differential/cases/ascii.oro browser`
- source removed — `gauntlet/differential/cases/ascii.oro js`
- new source — `gauntlet/differential/cases/big-bits.oro browser`
- source removed — `gauntlet/differential/cases/big-bits.oro js`
- new source — `gauntlet/differential/cases/big-divmod.oro browser`
- source removed — `gauntlet/differential/cases/big-divmod.oro js`
- new source — `gauntlet/differential/cases/big-fib.oro browser`
- source removed — `gauntlet/differential/cases/big-fib.oro js`
- new source — `gauntlet/differential/cases/big-kara.oro browser`
- source removed — `gauntlet/differential/cases/big-kara.oro js`
- new source — `gauntlet/differential/cases/big-limbs.oro browser`
- source removed — `gauntlet/differential/cases/big-limbs.oro js`
- new source — `gauntlet/differential/cases/big-mul.oro browser`
- source removed — `gauntlet/differential/cases/big-mul.oro js`
- new source — `gauntlet/differential/cases/big-nat-div.oro browser`
- source removed — `gauntlet/differential/cases/big-nat-div.oro js`
- new source — `gauntlet/differential/cases/big-nat-ops.oro browser`
- source removed — `gauntlet/differential/cases/big-nat-ops.oro js`
- new source — `gauntlet/differential/cases/big-negmid.oro browser`
- source removed — `gauntlet/differential/cases/big-negmid.oro js`
- new source — `gauntlet/differential/cases/big-popcount.oro browser`
- source removed — `gauntlet/differential/cases/big-popcount.oro js`
- new source — `gauntlet/differential/cases/big-render.oro browser`
- source removed — `gauntlet/differential/cases/big-render.oro js`
- new source — `gauntlet/differential/cases/big-select.oro browser`
- source removed — `gauntlet/differential/cases/big-select.oro js`
- new source — `gauntlet/differential/cases/big-sign.oro browser`
- source removed — `gauntlet/differential/cases/big-sign.oro js`
- new source — `gauntlet/differential/cases/big-signed-ops.oro browser`
- source removed — `gauntlet/differential/cases/big-signed-ops.oro js`
- new source — `gauntlet/differential/cases/big-sqr.oro browser`
- source removed — `gauntlet/differential/cases/big-sqr.oro js`
- new source — `gauntlet/differential/cases/big-stein.oro browser`
- source removed — `gauntlet/differential/cases/big-stein.oro js`
- new source — `gauntlet/differential/cases/big-subdiv.oro browser`
- source removed — `gauntlet/differential/cases/big-subdiv.oro js`
- new source — `gauntlet/differential/cases/bits-edges.oro browser`
- source removed — `gauntlet/differential/cases/bits-edges.oro js`
- new source — `gauntlet/differential/cases/bits.oro browser`
- source removed — `gauntlet/differential/cases/bits.oro js`
- new source — `gauntlet/differential/cases/bloch-midpoint.oro browser`
- source removed — `gauntlet/differential/cases/bloch-midpoint.oro js`
- new source — `gauntlet/differential/cases/buffer-swap.oro browser`
- source removed — `gauntlet/differential/cases/buffer-swap.oro js`
- new source — `gauntlet/differential/cases/build-zero.oro browser`
- source removed — `gauntlet/differential/cases/build-zero.oro js`
- new source — `gauntlet/differential/cases/bytes-table.oro browser`
- source removed — `gauntlet/differential/cases/bytes-table.oro js`
- new source — `gauntlet/differential/cases/cell-param.oro browser`
- source removed — `gauntlet/differential/cases/cell-param.oro js`
- new source — `gauntlet/differential/cases/codecs.oro browser`
- source removed — `gauntlet/differential/cases/codecs.oro js`
- new source — `gauntlet/differential/cases/double-word.oro browser`
- source removed — `gauntlet/differential/cases/double-word.oro js`
- new source — `gauntlet/differential/cases/e-loop.oro browser`
- source removed — `gauntlet/differential/cases/e-loop.oro js`
- new source — `gauntlet/differential/cases/eq.oro browser`
- source removed — `gauntlet/differential/cases/eq.oro js`
- new source — `gauntlet/differential/cases/expect.oro browser`
- source removed — `gauntlet/differential/cases/expect.oro js`
- new source — `gauntlet/differential/cases/f64-round.oro browser`
- source removed — `gauntlet/differential/cases/f64-round.oro js`
- new source — `gauntlet/differential/cases/fnv32.oro browser`
- source removed — `gauntlet/differential/cases/fnv32.oro js`
- new source — `gauntlet/differential/cases/fnv64-fold.oro browser`
- source removed — `gauntlet/differential/cases/fnv64-fold.oro js`
- new source — `gauntlet/differential/cases/fnv64.oro browser`
- source removed — `gauntlet/differential/cases/fnv64.oro js`
- new source — `gauntlet/differential/cases/json-tokenize.oro browser`
- source removed — `gauntlet/differential/cases/json-tokenize.oro js`
- new source — `gauntlet/differential/cases/json-tree.oro browser`
- source removed — `gauntlet/differential/cases/json-tree.oro js`
- new source — `gauntlet/differential/cases/len-bounded.oro browser`
- source removed — `gauntlet/differential/cases/len-bounded.oro js`
- new source — `gauntlet/differential/cases/lexorder.oro browser`
- source removed — `gauntlet/differential/cases/lexorder.oro js`
- new source — `gauntlet/differential/cases/limb-subdiv.oro browser`
- source removed — `gauntlet/differential/cases/limb-subdiv.oro js`
- new source — `gauntlet/differential/cases/local-case.oro browser`
- source removed — `gauntlet/differential/cases/local-case.oro js`
- new source — `gauntlet/differential/cases/local-cells.oro browser`
- source removed — `gauntlet/differential/cases/local-cells.oro js`
- new source — `gauntlet/differential/cases/local-tables.oro browser`
- source removed — `gauntlet/differential/cases/local-tables.oro js`
- new source — `gauntlet/differential/cases/local-zero.oro browser`
- source removed — `gauntlet/differential/cases/local-zero.oro js`
- new source — `gauntlet/differential/cases/loop-counter.oro browser`
- source removed — `gauntlet/differential/cases/loop-counter.oro js`
- new source — `gauntlet/differential/cases/map-built.oro browser`
- source removed — `gauntlet/differential/cases/map-built.oro js`
- new source — `gauntlet/differential/cases/map-dynamic.oro browser`
- source removed — `gauntlet/differential/cases/map-dynamic.oro js`
- new source — `gauntlet/differential/cases/map-keys.oro browser`
- source removed — `gauntlet/differential/cases/map-keys.oro js`
- new source — `gauntlet/differential/cases/map-len.oro browser`
- source removed — `gauntlet/differential/cases/map-len.oro js`
- new source — `gauntlet/differential/cases/map-static.oro browser`
- source removed — `gauntlet/differential/cases/map-static.oro js`
- new source — `gauntlet/differential/cases/match.oro browser`
- source removed — `gauntlet/differential/cases/match.oro js`
- new source — `gauntlet/differential/cases/merge-sort.oro browser`
- source removed — `gauntlet/differential/cases/merge-sort.oro js`
- new source — `gauntlet/differential/cases/mersenne-hash.oro browser`
- source removed — `gauntlet/differential/cases/mersenne-hash.oro js`
- new source — `gauntlet/differential/cases/narrow-from-wide.oro browser`
- source removed — `gauntlet/differential/cases/narrow-from-wide.oro js`
- new source — `gauntlet/differential/cases/negative-zero.oro browser`
- source removed — `gauntlet/differential/cases/negative-zero.oro js`
- new source — `gauntlet/differential/cases/nonempty.oro browser`
- source removed — `gauntlet/differential/cases/nonempty.oro js`
- new source — `gauntlet/differential/cases/nulfree.oro browser`
- source removed — `gauntlet/differential/cases/nulfree.oro js`
- new source — `gauntlet/differential/cases/pairs.oro browser`
- source removed — `gauntlet/differential/cases/pairs.oro js`
- new source — `gauntlet/differential/cases/pow-big.oro browser`
- source removed — `gauntlet/differential/cases/pow-big.oro js`
- new source — `gauntlet/differential/cases/pow.oro browser`
- source removed — `gauntlet/differential/cases/pow.oro js`
- new source — `gauntlet/differential/cases/prod-count.oro browser`
- source removed — `gauntlet/differential/cases/prod-count.oro js`
- new source — `gauntlet/differential/cases/prod-loop.oro browser`
- source removed — `gauntlet/differential/cases/prod-loop.oro js`
- new source — `gauntlet/differential/cases/prod-two.oro browser`
- source removed — `gauntlet/differential/cases/prod-two.oro js`
- new source — `gauntlet/differential/cases/product.oro browser`
- source removed — `gauntlet/differential/cases/product.oro js`
- new source — `gauntlet/differential/cases/quotient-corner.oro browser`
- source removed — `gauntlet/differential/cases/quotient-corner.oro js`
- new source — `gauntlet/differential/cases/quotients.oro browser`
- source removed — `gauntlet/differential/cases/quotients.oro js`
- new source — `gauntlet/differential/cases/read-loop.oro browser`
- source removed — `gauntlet/differential/cases/read-loop.oro js`
- new source — `gauntlet/differential/cases/read-loop.oro node`
- new source — `gauntlet/differential/cases/record-buffer.oro browser`
- source removed — `gauntlet/differential/cases/record-buffer.oro js`
- new source — `gauntlet/differential/cases/record-lens.oro browser`
- source removed — `gauntlet/differential/cases/record-lens.oro js`
- new source — `gauntlet/differential/cases/record-loop.oro browser`
- source removed — `gauntlet/differential/cases/record-loop.oro js`
- new source — `gauntlet/differential/cases/record-map.oro browser`
- source removed — `gauntlet/differential/cases/record-map.oro js`
- new source — `gauntlet/differential/cases/record-order.oro browser`
- source removed — `gauntlet/differential/cases/record-order.oro js`
- new source — `gauntlet/differential/cases/record-path.oro browser`
- source removed — `gauntlet/differential/cases/record-path.oro js`
- new source — `gauntlet/differential/cases/record-zero.oro browser`
- source removed — `gauntlet/differential/cases/record-zero.oro js`
- new source — `gauntlet/differential/cases/render.oro browser`
- source removed — `gauntlet/differential/cases/render.oro js`
- new source — `gauntlet/differential/cases/shift-div.oro browser`
- source removed — `gauntlet/differential/cases/shift-div.oro js`
- new source — `gauntlet/differential/cases/sort-by.oro browser`
- source removed — `gauntlet/differential/cases/sort-by.oro js`
- new source — `gauntlet/differential/cases/string-escapes.oro browser`
- source removed — `gauntlet/differential/cases/string-escapes.oro js`
- new source — `gauntlet/differential/cases/sum-case.oro browser`
- source removed — `gauntlet/differential/cases/sum-case.oro js`
- new source — `gauntlet/differential/cases/sum-slots.oro browser`
- source removed — `gauntlet/differential/cases/sum-slots.oro js`
- new source — `gauntlet/differential/cases/table-alloc.oro browser`
- source removed — `gauntlet/differential/cases/table-alloc.oro js`
- new source — `gauntlet/differential/cases/table-bool.oro browser`
- source removed — `gauntlet/differential/cases/table-bool.oro js`
- new source — `gauntlet/differential/cases/text-of.oro browser`
- source removed — `gauntlet/differential/cases/text-of.oro js`
- new source — `gauntlet/differential/cases/text-of.oro node`
- new source — `gauntlet/differential/cases/try-loop.oro browser`
- source removed — `gauntlet/differential/cases/try-loop.oro js`
- new source — `gauntlet/differential/cases/tuple-buffer.oro browser`
- source removed — `gauntlet/differential/cases/tuple-buffer.oro js`
- new source — `gauntlet/differential/cases/tuple-map.oro browser`
- source removed — `gauntlet/differential/cases/tuple-map.oro js`
- new source — `gauntlet/differential/cases/u128-fact.oro browser`
- source removed — `gauntlet/differential/cases/u128-fact.oro js`
- new source — `gauntlet/differential/cases/u128-ops.oro browser`
- source removed — `gauntlet/differential/cases/u128-ops.oro js`
- new source — `gauntlet/differential/cases/u64-digits.oro browser`
- source removed — `gauntlet/differential/cases/u64-digits.oro js`
- new source — `gauntlet/differential/cases/u64-mulhi.oro browser`
- source removed — `gauntlet/differential/cases/u64-mulhi.oro js`
- new source — `gauntlet/differential/cases/u64-square.oro browser`
- source removed — `gauntlet/differential/cases/u64-square.oro js`
- new source — `gauntlet/differential/cases/u64-values.oro browser`
- source removed — `gauntlet/differential/cases/u64-values.oro js`
- new source — `gauntlet/differential/cases/unit.oro browser`
- source removed — `gauntlet/differential/cases/unit.oro js`
- new source — `gauntlet/differential/cases/utf8-widths.oro browser`
- source removed — `gauntlet/differential/cases/utf8-widths.oro js`
- new source — `gauntlet/differential/cases/values-product.oro browser`
- source removed — `gauntlet/differential/cases/values-product.oro js`
- new source — `gauntlet/differential/cases/word-wide-native.oro browser`
- source removed — `gauntlet/differential/cases/word-wide-native.oro js`
- new source — `gauntlet/differential/cases/word-wide.oro browser`
- source removed — `gauntlet/differential/cases/word-wide.oro js`
- new source — `lib/bytes.oro browser`
- source removed — `lib/bytes.oro js`
- new source — `lib/eq.oro browser`
- source removed — `lib/eq.oro js`
- new source — `lib/io/go.oro browser`
- source removed — `lib/io/go.oro js`
- new source — `lib/io/java.oro browser`
- source removed — `lib/io/java.oro js`
- new source — `lib/io/js.oro browser`
- source removed — `lib/io/js.oro js`
- new source — `lib/io/node.oro browser`
- new source — `lib/io/node.oro go`
- new source — `lib/io/node.oro java`
- new source — `lib/io/node.oro windows`
- new source — `lib/io/windows.oro browser`
- source removed — `lib/io/windows.oro js`
- new source — `lib/num.oro browser`
- source removed — `lib/num.oro js`
- new source — `lib/num/u128.oro browser`
- source removed — `lib/num/u128.oro js`
- new source — `lib/num/vec.oro browser`
- source removed — `lib/num/vec.oro js`
- new source — `lib/order.oro browser`
- source removed — `lib/order.oro js`
- new source — `lib/order/go.oro browser`
- source removed — `lib/order/go.oro js`
- new source — `lib/order/java.oro browser`
- source removed — `lib/order/java.oro js`
- new source — `lib/order/js.oro browser`
- source removed — `lib/order/js.oro js`
- new source — `lib/order/lex.oro browser`
- source removed — `lib/order/lex.oro js`
- new source — `lib/order/windows.oro browser`
- source removed — `lib/order/windows.oro js`
- new source — `lib/os.oro browser`
- source removed — `lib/os.oro js`
- new source — `lib/os.oro node`
- new source — `lib/os/go.oro browser`
- source removed — `lib/os/go.oro js`
- new source — `lib/os/java.oro browser`
- source removed — `lib/os/java.oro js`
- source removed — `lib/os/js.oro go`
- source removed — `lib/os/js.oro java`
- source removed — `lib/os/js.oro js`
- source removed — `lib/os/js.oro windows`
- new source — `lib/os/node.oro browser`
- new source — `lib/os/node.oro go`
- new source — `lib/os/node.oro java`
- new source — `lib/os/node.oro windows`
- new source — `lib/os/windows.oro browser`
- source removed — `lib/os/windows.oro js`
- new source — `lib/result.oro browser`
- source removed — `lib/result.oro js`
- new source — `lib/rt/i686.oro browser`
- source removed — `lib/rt/i686.oro js`
- new source — `lib/sort.oro browser`
- source removed — `lib/sort.oro js`
- new source — `lib/win/print.oro browser`
- source removed — `lib/win/print.oro js`

## 2026-11-30 — on 1b3b25c6, with uncommitted changes

**Reason:** readorder: two new differential cases (a read before a store, a map's length before an insert); no emitted text changed

978 runs: 661 emitted, 317 refused; 14689 of 14741 integer operations bounded, 1970 of 2270 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- new source — `gauntlet/differential/cases/map-len-order.oro browser`
- new source — `gauntlet/differential/cases/map-len-order.oro go`
- new source — `gauntlet/differential/cases/map-len-order.oro java`
- new source — `gauntlet/differential/cases/map-len-order.oro windows`
- new source — `gauntlet/differential/cases/read-order.oro browser`
- new source — `gauntlet/differential/cases/read-order.oro go`
- new source — `gauntlet/differential/cases/read-order.oro java`
- new source — `gauntlet/differential/cases/read-order.oro windows`

## 2026-11-30 — on c1fdc89e, with uncommitted changes

**Reason:** ztable: ADR 0189 items 1-6: windows' elements in i16 and i32, the allocator's bound for 16-byte elements, new cases

990 runs: 673 emitted, 317 refused; 14689 of 14741 integer operations bounded, 1970 of 2270 loops proven. compiler pass, differential pass, tooling pass.

84 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- new source — `gauntlet/differential/cases/elem-widths.oro browser`
- new source — `gauntlet/differential/cases/elem-widths.oro go`
- new source — `gauntlet/differential/cases/elem-widths.oro java`
- new source — `gauntlet/differential/cases/elem-widths.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- new source — `gauntlet/differential/cases/table-double.oro browser`
- new source — `gauntlet/differential/cases/table-double.oro go`
- new source — `gauntlet/differential/cases/table-double.oro java`
- new source — `gauntlet/differential/cases/table-double.oro windows`
- new source — `gauntlet/differential/cases/table-past-word.oro browser`
- new source — `gauntlet/differential/cases/table-past-word.oro go`
- new source — `gauntlet/differential/cases/table-past-word.oro java`
- new source — `gauntlet/differential/cases/table-past-word.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-11-30 — on c02977e5, with uncommitted changes

**Reason:** mapstrings: a map keyed by strings, |dom m| a cell, a read bound where it is written; two new programs and a case

1003 runs: 684 emitted, 319 refused; 14881 of 14933 integer operations bounded, 2051 of 2363 loops proven. compiler pass, differential pass, tooling pass.

23 change(s):

- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- new source — `examples/map/words.oro browser`
- new source — `examples/map/words.oro go`
- new source — `examples/map/words.oro java`
- new source — `examples/map/words.oro node`
- new source — `examples/map/words.oro windows`
- new source — `examples/table/pascal.oro browser`
- new source — `examples/table/pascal.oro go`
- new source — `examples/table/pascal.oro java`
- new source — `examples/table/pascal.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- new source — `gauntlet/differential/cases/map-strings.oro browser`
- new source — `gauntlet/differential/cases/map-strings.oro go`
- new source — `gauntlet/differential/cases/map-strings.oro java`
- new source — `gauntlet/differential/cases/map-strings.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`

## 2026-11-30 — on c2b33a05, with uncommitted changes

**Reason:** setclaims (ADR 0197): a header's set is a claim whatever it is of; windows' os states four results, its empty table a byte's, and a kept component's set at its calls

1003 runs: 684 emitted, 319 refused; 14881 of 14933 integer operations bounded, 2051 of 2363 loops proven. compiler pass, differential pass, tooling pass.

13 change(s):

- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`

## 2026-11-30 — on 0cb0bef2, with uncommitted changes

**Reason:** ADR 0190 items 1 and 4: a segment lent to a definition and to a host that writes or reads it (wc's calls derived, a new differential case), a table into a box at a stated type

1007 runs: 688 emitted, 319 refused; 14881 of 14933 integer operations bounded, 2051 of 2363 loops proven. compiler pass, differential pass, tooling pass.

6 change(s):

- emitted text changed — `examples/os/wc-nested.oro go`
- emitted text changed — `examples/os/wc.oro go`
- new source — `gauntlet/differential/cases/segment-lent.oro browser`
- new source — `gauntlet/differential/cases/segment-lent.oro go`
- new source — `gauntlet/differential/cases/segment-lent.oro java`
- new source — `gauntlet/differential/cases/segment-lent.oro windows`

## 2026-11-30 — on 42114751, with uncommitted changes

**Reason:** argerror (ADR 0195): an argument's error at its call, io's print cells fmt's declared calls: 28 Go texts by value numbers, caesar's one line moved by a pure call; three refused forms built

1007 runs: 688 emitted, 319 refused; 14881 of 14933 integer operations bounded, 2051 of 2363 loops proven. compiler pass, differential pass, tooling pass.

29 change(s):

- emitted text changed — `examples/big/popcount.oro go`
- emitted text changed — `examples/big/stein.oro go`
- emitted text changed — `examples/callbacks/caesar.oro go`
- emitted text changed — `examples/callbacks/csort.oro go`
- emitted text changed — `examples/callbacks/horner.oro go`
- emitted text changed — `examples/callbacks/prefix.oro go`
- emitted text changed — `examples/case/calendar.oro go`
- emitted text changed — `examples/hash/crc32.oro go`
- emitted text changed — `examples/hash/fnv.oro go`
- emitted text changed — `examples/io/cmp.oro go`
- emitted text changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/wc.oro go`
- emitted text changed — `examples/logic/bsearch.oro go`
- emitted text changed — `examples/logic/leap.oro go`
- emitted text changed — `examples/logic/merge.oro go`
- emitted text changed — `examples/logic/midpoint.oro go`
- emitted text changed — `examples/logic/sorted.oro go`
- emitted text changed — `examples/map/collatz.oro go`
- emitted text changed — `examples/map/twosum.oro go`
- emitted text changed — `examples/map/words.oro go`
- emitted text changed — `examples/num/heron.oro go`
- emitted text changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/pe/pe.oro go`
- emitted text changed — `examples/table/magic.oro go`
- emitted text changed — `examples/table/pascal.oro go`
- emitted text changed — `examples/table/shoelace.oro go`

## 2026-11-30 — on b9907be5, with uncommitted changes

**Reason:** words, zequal, ignored, readnamed, doubleint, unprovided, prodbound, numbase: nonempty's case as an equation; refusals of a host a target lacks said first; three new programs; counts

1019 runs: 696 emitted, 323 refused; 15205 of 15257 integer operations bounded, 2113 of 2425 loops proven. compiler pass, differential pass, tooling pass.

39 change(s):

- compiler output changed — `examples/browser/counter.oro go`
- compiler output changed — `examples/browser/counter.oro java`
- compiler output changed — `examples/browser/counter.oro windows`
- compiler output changed — `examples/callbacks/dyck.oro go`
- compiler output changed — `examples/callbacks/dyck.oro java`
- compiler output changed — `examples/callbacks/dyck.oro windows`
- compiler output changed — `examples/callbacks/kadane.oro browser`
- compiler output changed — `examples/callbacks/kadane.oro go`
- compiler output changed — `examples/callbacks/kadane.oro windows`
- compiler output changed — `examples/callbacks/once.oro browser`
- compiler output changed — `examples/callbacks/once.oro go`
- compiler output changed — `examples/callbacks/once.oro java`
- compiler output changed — `examples/callbacks/prefix.oro browser`
- compiler output changed — `examples/callbacks/prefix.oro java`
- compiler output changed — `examples/callbacks/prefix.oro windows`
- compiler output changed — `examples/callbacks/visitor.oro browser`
- compiler output changed — `examples/callbacks/visitor.oro go`
- compiler output changed — `examples/callbacks/visitor.oro java`
- compiler output changed — `examples/num/ledger.oro windows`
- new source — `examples/num/ybc7289.oro browser`
- new source — `examples/num/ybc7289.oro go`
- new source — `examples/num/ybc7289.oro java`
- new source — `examples/num/ybc7289.oro windows`
- compiler output changed — `examples/os/tree.oro browser`
- compiler output changed — `examples/os/tree.oro java`
- compiler output changed — `examples/os/tree.oro windows`
- new source — `gauntlet/differential/cases/lent-cell.oro browser`
- new source — `gauntlet/differential/cases/lent-cell.oro go`
- new source — `gauntlet/differential/cases/lent-cell.oro java`
- new source — `gauntlet/differential/cases/lent-cell.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro browser`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro go`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro java`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- compiler output changed — `gauntlet/differential/cases/nonempty.oro windows`
- new source — `gauntlet/differential/cases/table-eq.oro browser`
- new source — `gauntlet/differential/cases/table-eq.oro go`
- new source — `gauntlet/differential/cases/table-eq.oro java`
- new source — `gauntlet/differential/cases/table-eq.oro windows`

## 2026-11-30 — on b192f9d8, with uncommitted changes

**Reason:** recordvar, keptstruct, trpfind: the emission unchanged but two new programs

1027 runs: 698 emitted, 329 refused; 15222 of 15274 integer operations bounded, 2120 of 2432 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- compiler output changed — `examples/native/find-win.oro go`
- emitted text changed — `examples/native/find-win.oro windows`

## 2026-11-30 — on 34fb550b, with uncommitted changes

**Reason:** unitjoin: a statement's conditional is bound once, not copied into its arms; an empty else is not printed (no program refused)

1027 runs: 698 emitted, 329 refused; 15219 of 15271 integer operations bounded, 2120 of 2432 loops proven. compiler pass, differential pass, tooling pass.

15 change(s):

- emitted text changed — `examples/browser/counter.oro browser`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- compiler output changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/os/du.oro go`
- emitted text changed — `examples/os/ls.oro go`
- emitted text changed — `examples/os/wc-nested.oro go`
- emitted text changed — `examples/os/wc.oro go`

## 2026-12-01 — on 8254d5e0, with uncommitted changes

**Reason:** a conditional that writes is a join point (ADR 0198, joins-2026-11-30): ledger, count, ages, twosum, pascal and words have what follows a conditional once (ledger 449 operations fewer, copies); a loop hands back and carries what it writes by its components, and one variable fewer where every again passes it on (freq, collatz; loopcarry-2026-12-01); visitor, find-win and wndproc-win renumbered; title, joins and loopcarry new sources

1039 runs: 707 emitted, 332 refused; 14770 of 14822 integer operations bounded, 2119 of 2431 loops proven. compiler pass, differential pass, tooling pass.

51 change(s):

- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/io/count.oro go`
- compiler output changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/count.oro java`
- compiler output changed — `examples/io/count.oro java`
- compiler output changed — `examples/io/count.oro node`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro node`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/lines/ages.oro go`
- compiler output changed — `examples/lines/ages.oro go`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro browser`
- compiler output changed — `examples/map/twosum.oro browser`
- emitted text changed — `examples/map/twosum.oro go`
- compiler output changed — `examples/map/twosum.oro go`
- emitted text changed — `examples/map/twosum.oro java`
- compiler output changed — `examples/map/twosum.oro java`
- emitted text changed — `examples/map/twosum.oro windows`
- compiler output changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/ledger.oro go`
- compiler output changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/num/ledger.oro java`
- compiler output changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ledger.oro node`
- compiler output changed — `examples/num/ledger.oro node`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/table/pascal.oro browser`
- emitted text changed — `examples/table/pascal.oro go`
- emitted text changed — `examples/table/pascal.oro java`
- new source — `examples/trp/title.oro browser`
- new source — `examples/trp/title.oro go`
- new source — `examples/trp/title.oro java`
- new source — `examples/trp/title.oro windows`
- new source — `gauntlet/differential/cases/joins.oro browser`
- new source — `gauntlet/differential/cases/joins.oro go`
- new source — `gauntlet/differential/cases/joins.oro java`
- new source — `gauntlet/differential/cases/joins.oro windows`
- new source — `gauntlet/differential/cases/loopcarry.oro browser`
- new source — `gauntlet/differential/cases/loopcarry.oro go`
- new source — `gauntlet/differential/cases/loopcarry.oro java`
- new source — `gauntlet/differential/cases/loopcarry.oro windows`

## 2026-12-01 — on b84f2a48, with uncommitted changes

**Reason:** lang.render states its loop's invariant, which a wrapped sum had proven (exactcomb-2026-12-01): one comparison LLVM drops in each windows program that prints an integer, the rest renumbered

1039 runs: 707 emitted, 332 refused; 14770 of 14822 integer operations bounded, 2119 of 2431 loops proven. compiler pass, differential pass, tooling pass.

37 change(s):

- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`

## 2026-12-01 — on 1c3c961b, with uncommitted changes

**Reason:** TinyRetroPad whole (ADR 0199, trpwindow-2026-12-01): a window's state read and written by component, a definition lent it kept, in wndproc-win and find-win; a component's write reads its place after its value (putorder-2026-12-01); the modules, trp.oro and component-write are new sources

1075 runs: 719 emitted, 356 refused; 14881 of 14933 integer operations bounded, 2150 of 2463 loops proven. compiler pass, differential pass, tooling pass.

42 change(s):

- compiler output changed — `examples/native/find-win.oro go`
- compiler output changed — `examples/native/find-win.oro java`
- emitted text changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- new source — `examples/trp/document.oro browser`
- new source — `examples/trp/document.oro go`
- new source — `examples/trp/document.oro java`
- new source — `examples/trp/document.oro windows`
- new source — `examples/trp/font.oro browser`
- new source — `examples/trp/font.oro go`
- new source — `examples/trp/font.oro java`
- new source — `examples/trp/font.oro windows`
- new source — `examples/trp/goto.oro browser`
- new source — `examples/trp/goto.oro go`
- new source — `examples/trp/goto.oro java`
- new source — `examples/trp/goto.oro windows`
- new source — `examples/trp/menus.oro browser`
- new source — `examples/trp/menus.oro go`
- new source — `examples/trp/menus.oro java`
- new source — `examples/trp/menus.oro windows`
- new source — `examples/trp/printing.oro browser`
- new source — `examples/trp/printing.oro go`
- new source — `examples/trp/printing.oro java`
- new source — `examples/trp/printing.oro windows`
- new source — `examples/trp/status.oro browser`
- new source — `examples/trp/status.oro go`
- new source — `examples/trp/status.oro java`
- new source — `examples/trp/status.oro windows`
- new source — `examples/trp/trp.oro browser`
- new source — `examples/trp/trp.oro go`
- new source — `examples/trp/trp.oro java`
- new source — `examples/trp/trp.oro windows`
- new source — `examples/trp/window.oro browser`
- new source — `examples/trp/window.oro go`
- new source — `examples/trp/window.oro java`
- new source — `examples/trp/window.oro windows`
- new source — `gauntlet/differential/cases/component-write.oro browser`
- new source — `gauntlet/differential/cases/component-write.oro go`
- new source — `gauntlet/differential/cases/component-write.oro java`
- new source — `gauntlet/differential/cases/component-write.oro windows`

## 2026-12-01 — on 259ac86e, with uncommitted changes

**Reason:** a map's string cell is read by inttoptr into a ptr and the String at it, two operations where it was one, so that a program cannot name the second with an integer (finding 213): one program's text, a getelementptr of 0 more, its machine code at -O2 the same

1075 runs: 719 emitted, 356 refused; 14881 of 14933 integer operations bounded, 2150 of 2463 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/map/words.oro windows`

## 2026-12-01 — on 110571b6, with uncommitted changes

**Reason:** a window procedure reads what it is lent (ADR 0200): the messages of three examples renumbered into WM_APP's range or sent by their members, TinyRetroPad's notification read; a new program, listview-win

1079 runs: 720 emitted, 359 refused; 14891 of 14943 integer operations bounded, 2155 of 2468 loops proven. compiler pass, differential pass, tooling pass.

13 change(s):

- emitted text changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/find-win.oro windows`
- new source — `examples/native/listview-win.oro browser`
- new source — `examples/native/listview-win.oro go`
- new source — `examples/native/listview-win.oro java`
- new source — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- compiler output changed — `examples/trp/trp.oro windows`
- compiler output changed — `examples/trp/window.oro browser`
- compiler output changed — `examples/trp/window.oro go`
- compiler output changed — `examples/trp/window.oro java`

## 2026-12-01 — on 870f707b, with uncommitted changes

**Reason:** a window's class, a search and a block of memory are kinds (ADR 0201): TinyRetroPad, status-win and once hold a RICHEDIT and a block Windows made; on the hosts without Win32 their sources' first refused operation is another

1079 runs: 720 emitted, 359 refused; 14891 of 14943 integer operations bounded, 2155 of 2468 loops proven. compiler pass, differential pass, tooling pass.

13 change(s):

- compiler output changed — `examples/callbacks/once.oro browser`
- compiler output changed — `examples/callbacks/once.oro go`
- compiler output changed — `examples/callbacks/once.oro java`
- emitted text changed — `examples/callbacks/once.oro windows`
- compiler output changed — `examples/native/status-win.oro browser`
- compiler output changed — `examples/native/status-win.oro go`
- compiler output changed — `examples/native/status-win.oro java`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- compiler output changed — `examples/trp/trp.oro windows`
- compiler output changed — `examples/trp/window.oro browser`
- compiler output changed — `examples/trp/window.oro go`
- compiler output changed — `examples/trp/window.oro java`

## 2026-12-01 — on ff1d25cf, with uncommitted changes

**Reason:** the differential case tail-choice is new (ADR 0202)

1083 runs: 724 emitted, 359 refused; 14891 of 14943 integer operations bounded, 2155 of 2468 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/tail-choice.oro browser`
- new source — `gauntlet/differential/cases/tail-choice.oro go`
- new source — `gauntlet/differential/cases/tail-choice.oro java`
- new source — `gauntlet/differential/cases/tail-choice.oro windows`

## 2026-12-01 — on e06895e2, with uncommitted changes

**Reason:** a term that only reads state is a value beside it, so a guard of several conditions and a conditional's value are written once; an exit's component and a tuple pattern's arm are evaluated once (findings 226, 227, 229)

1083 runs: 724 emitted, 359 refused; 14482 of 14534 integer operations bounded, 2144 of 2457 loops proven. compiler pass, differential pass, tooling pass.

70 change(s):

- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/csort.oro browser`
- compiler output changed — `examples/callbacks/csort.oro browser`
- emitted text changed — `examples/callbacks/csort.oro go`
- compiler output changed — `examples/callbacks/csort.oro go`
- emitted text changed — `examples/callbacks/csort.oro java`
- compiler output changed — `examples/callbacks/csort.oro java`
- emitted text changed — `examples/callbacks/csort.oro windows`
- compiler output changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/dyck.oro browser`
- emitted text changed — `examples/callbacks/horner.oro browser`
- compiler output changed — `examples/callbacks/horner.oro browser`
- emitted text changed — `examples/callbacks/horner.oro go`
- compiler output changed — `examples/callbacks/horner.oro go`
- emitted text changed — `examples/callbacks/horner.oro java`
- compiler output changed — `examples/callbacks/horner.oro java`
- emitted text changed — `examples/callbacks/horner.oro windows`
- compiler output changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/kadane.oro java`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro node`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/jsonfmt.oro node`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/lines/ages.oro go`
- compiler output changed — `examples/lines/ages.oro go`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro browser`
- emitted text changed — `examples/map/twosum.oro go`
- emitted text changed — `examples/map/twosum.oro java`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro go`
- emitted text changed — `examples/map/words.oro java`
- emitted text changed — `examples/map/words.oro node`
- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- emitted text changed — `examples/num/ledger.oro go`
- compiler output changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/num/ledger.oro java`
- compiler output changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ledger.oro node`
- compiler output changed — `examples/num/ledger.oro node`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro browser`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro browser`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro go`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro go`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro java`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro java`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro windows`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro windows`

## 2026-12-02 — on 8b2ed959, with uncommitted changes

**Reason:** lib/win/print.oro's print_str is pub export since the rewrite's step 1 (the evaluator's driver calls it): its exported definition's parameter carries LLVM's nonnull dereferenceable align attributes, the same code otherwise

1083 runs: 724 emitted, 359 refused; 14482 of 14534 integer operations bounded, 2144 of 2457 loops proven. compiler pass, differential pass, tooling pass.

31 change(s):

- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/num/ybc7289.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-12-02 — on c4e28dbc, with uncommitted changes

**Reason:** stein on browser: 5 loops no longer counted proven; their facts were ⊥ by an ascription read in the wrong numbering (rhotrace-2026-12-02, finding 240); emitted text unchanged

1083 runs: 724 emitted, 359 refused; 14482 of 14534 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- compiler output changed — `examples/big/stein.oro browser`

## 2026-12-02 — on 83aeecf1, with uncommitted changes

**Reason:** ADR 0208: an ascription chooses no representation; the differential case ascription-double added (n·n in the double word on go, java, windows; BigInt on browser); no other emitted file changes

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/ascription-double.oro browser`
- new source — `gauntlet/differential/cases/ascription-double.oro go`
- new source — `gauntlet/differential/cases/ascription-double.oro java`
- new source — `gauntlet/differential/cases/ascription-double.oro windows`

## 2026-12-02 — on 2984ac72, with uncommitted changes

**Reason:** a product in the double word by its narrowest realization: Go a natural's high digit 0, the JVM two signed words' product multiplyHigh alone (rhotrace-2026-12-02); 6 files

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

6 change(s):

- emitted text changed — `examples/num/ybc7289.oro go`
- emitted text changed — `examples/num/ybc7289.oro java`
- emitted text changed — `gauntlet/differential/cases/ascription-double.oro go`
- emitted text changed — `gauntlet/differential/cases/ascription-double.oro java`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro java`

## 2026-12-02 — on 2984ac72, with uncommitted changes

**Reason:** a product in the double word by its narrowest realization: Go a natural's high digit 0 (its sums and products without the zero terms), the JVM two signed words' product multiplyHigh alone (rhotrace-2026-12-02); three book listings

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/num/ybc7289.oro go`

## 2026-12-02 — on 5095272b, with uncommitted changes

**Reason:** iota stage B: the double word as its theory on Go, double-word's cmp by the theory's digits (proven; as fast as the printer's form)

1087 runs: 728 emitted, 359 refused; 14491 of 14543 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `gauntlet/differential/cases/double-word.oro go`
- compiler output changed — `gauntlet/differential/cases/double-word.oro go`

## 2026-12-02 — on 4ab0cc27, with uncommitted changes

**Reason:** iota stage C, first piece: a natural's quotient and remainder by 2^k in the double word's theory on Go (ascription-double; parity with the printer's form); chapter 7's down listing

1087 runs: 728 emitted, 359 refused; 14491 of 14543 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `gauntlet/differential/cases/ascription-double.oro go`

## 2026-12-02 — on ae15990a, with uncommitted changes

**Reason:** iota stage C: a signed value of E divided by 2^k by the theory on Go; the kernel a sum, difference or product of two digits named once and read back as its two digits (bits.Add64, Sub64, Mul64 again); the program's legality kept through the expansion (Held), so the counts are the program's (stage B's three theory operations no longer counted)

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `gauntlet/differential/cases/ascription-double.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`
- compiler output changed — `gauntlet/differential/cases/double-word.oro go`

## 2026-12-02 — on 9c0b8f00, with uncommitted changes

**Reason:** iota stage C: E divided by a constant no power of two by the theory on Go, the 2-by-1 division over the digits composed (h << 64) | l, the magnitude by abs, the digit's fact ascribed; double-word's q7 even and m7 0.88x, ybc7289's output unchanged

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/num/ybc7289.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`

## 2026-12-02 — on 40073ba1, with uncommitted changes

**Reason:** the double word's lts as S's order pulled back along sigma, the centered residue ((u + 2^63) mod 2^64) - 2^63; an operation whose operand a residue changed computed in the row's ring and ascribed its proven fact (a correct program had been refused)

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `gauntlet/differential/cases/double-word.oro go`

## 2026-12-03 — on 1cde2cd7, with uncommitted changes

**Reason:** a quiet machine, 2026-12-03 (calibration 718 ms, its reference): no compile slower (26 suspects of the second sweep each cleared by its serial pair against a5df87b), 24 compiles faster than their entries, the table moved to them

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling skip.


31 compile-time entr(ies) corrected, each cleared by a pair:

- `examples/big/popcount.oro go` 265 → 1104 ms; paired 500 → 500 ms, 1.00x
- `examples/big/popcount.oro java` 109 → 612 ms; paired 265 → 296 ms, 1.12x
- `examples/errors/discard.oro windows` 328 → 903 ms; paired 468 → 484 ms, 1.03x
- `examples/errors/ignore.oro windows` 468 → 824 ms; paired 531 → 515 ms, 0.97x
- `examples/io/cmp.oro windows` 5765 → 8885 ms; paired 4562 → 4562 ms, 1.00x
- `examples/io/count.oro windows` 4296 → 8978 ms; paired 4500 → 4515 ms, 1.00x
- `examples/io/jsonfmt.oro windows` 5937 → 10759 ms; paired 5640 → 5718 ms, 1.01x
- `examples/logic/maximum.oro windows` 468 → 715 ms; paired 328 → 296 ms, 0.90x
- `examples/logic/midpoint.oro windows` 453 → 700 ms; paired 296 → 296 ms, 1.00x
- `examples/logic/segment.oro windows` 703 → 1058 ms; paired 406 → 406 ms, 1.00x
- `examples/num/ledger.oro windows` 8359 → 37472 ms; paired 19109 → 19156 ms, 1.00x
- `examples/table/sieve-win.oro windows` 421 → 731 ms; paired 328 → 328 ms, 1.00x
- `examples/tally/tally.oro windows` 125 → 1820 ms; paired 1218 → 1218 ms, 1.00x
- `examples/trp/window.oro go` 250 → 513 ms; paired 359 → 343 ms, 0.96x
- `examples/trp/window.oro windows` 1312 → 1978 ms; paired 1062 → 1078 ms, 1.01x
- `gauntlet/differential/cases/big-kara.oro go` 140 → 2303 ms; paired 1218 → 1218 ms, 1.00x
- `gauntlet/differential/cases/big-kara.oro java` 62 → 2022 ms; paired 937 → 921 ms, 0.98x
- `gauntlet/differential/cases/big-kara.oro windows` 203 → 2163 ms; paired 1140 → 1109 ms, 0.97x
- `gauntlet/differential/cases/big-popcount.oro go` 218 → 1854 ms; paired 1031 → 1046 ms, 1.02x
- `gauntlet/differential/cases/big-popcount.oro java` 109 → 1649 ms; paired 906 → 890 ms, 0.98x
- `gauntlet/differential/cases/big-render.oro go` 125 → 389 ms; paired 187 → 171 ms, 0.92x
- `gauntlet/differential/cases/big-sqr.oro go` 156 → 1882 ms; paired 984 → 968 ms, 0.98x
- `gauntlet/differential/cases/big-sqr.oro java` 46 → 1874 ms; paired 734 → 750 ms, 1.02x
- `gauntlet/differential/cases/big-sqr.oro windows` 125 → 2054 ms; paired 921 → 921 ms, 1.00x
- `gauntlet/differential/cases/loopcarry.oro go` 359 → 1384 ms; paired 1000 → 1000 ms, 1.00x
- `gauntlet/differential/cases/loopcarry.oro browser` 140 → 1505 ms; paired 921 → 953 ms, 1.03x
- `gauntlet/differential/cases/loopcarry.oro java` 125 → 1556 ms; paired 937 → 906 ms, 0.97x
- `gauntlet/differential/cases/loopcarry.oro windows` 156 → 1613 ms; paired 984 → 1015 ms, 1.03x
- `gauntlet/differential/cases/read-loop.oro windows` 328 → 949 ms; paired 500 → 500 ms, 1.00x
- `gauntlet/differential/cases/text-of.oro windows` 328 → 773 ms; paired 468 → 500 ms, 1.07x
- `lib/os.oro windows` 420 → 691 ms; paired 453 → 468 ms, 1.03x

## 2026-12-03 — on 617b9a80, with uncommitted changes

**Reason:** the Go printer holds only the double word's kernel: Mul64 into its digits, the carry and borrow as the high digit, one Div64 per remainder (the theory's precondition h < d)

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/num/ybc7289.oro go`
- emitted text changed — `gauntlet/differential/cases/ascription-double.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`

## 2026-12-03 — on aef7debe, with uncommitted changes

**Reason:** the double word's theory at constant digits is its instance partially evaluated (dspec): Go's text shorter, its machine code the same or folded (fits identical), every export within noise

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/num/ybc7289.oro go`
- emitted text changed — `gauntlet/differential/cases/ascription-double.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`

## 2026-12-03 — on f3526531, with uncommitted changes

**Reason:** the JVM's int and long per value by a minimum cut (jvmint-research): a small value feeding long arithmetic is a long; the gauntlet's JSON tokenizer and tree 1.005 and 1.006, inside the noise

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

50 change(s):

- emitted text changed — `examples/big/limbs.oro java`
- emitted text changed — `examples/big/power.oro java`
- emitted text changed — `examples/big/render.oro java`
- emitted text changed — `examples/big/stein.oro java`
- emitted text changed — `examples/callbacks/csort.oro java`
- emitted text changed — `examples/callbacks/horner.oro java`
- emitted text changed — `examples/callbacks/kadane.oro java`
- emitted text changed — `examples/callbacks/semilattice.oro java`
- emitted text changed — `examples/case/calendar.oro java`
- emitted text changed — `examples/errors/expect.oro java`
- emitted text changed — `examples/errors/slots.oro java`
- emitted text changed — `examples/hash/crc32.oro java`
- emitted text changed — `examples/hash/fnv.oro java`
- emitted text changed — `examples/io/count.oro java`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/json/tokenize.oro java`
- emitted text changed — `examples/json/tree.oro java`
- emitted text changed — `examples/logic/bsearch.oro java`
- emitted text changed — `examples/map/collatz.oro java`
- emitted text changed — `examples/map/twosum.oro java`
- emitted text changed — `examples/map/words.oro java`
- emitted text changed — `examples/native/sieve-java.oro java`
- emitted text changed — `examples/num/heron.oro java`
- emitted text changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ybc7289.oro java`
- emitted text changed — `examples/pe/pe.oro java`
- emitted text changed — `examples/table/idot.oro java`
- emitted text changed — `examples/table/magic.oro java`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro java`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro java`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro java`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro java`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro java`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro java`
- emitted text changed — `gauntlet/differential/cases/bits.oro java`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro java`
- emitted text changed — `gauntlet/differential/cases/codecs.oro java`
- emitted text changed — `gauntlet/differential/cases/eq.oro java`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro java`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro java`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro java`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro java`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- emitted text changed — `gauntlet/differential/cases/pairs.oro java`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro java`
- emitted text changed — `gauntlet/differential/cases/pow.oro java`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro java`
- emitted text changed — `gauntlet/differential/cases/render.oro java`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro java`

## 2026-12-03 — on 70bb8f76, with uncommitted changes

**Reason:** a sum, difference or product of two words into the double word is the kernel as it stands (krow): Go's text shorter, its machine code the same (fits identical), the JVM's theory 1.11-1.20x on the divisions where it was 1.20-1.49x

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/num/ybc7289.oro go`
- emitted text changed — `gauntlet/differential/cases/ascription-double.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`

## 2026-12-03 — on 73a4449f, with uncommitted changes

**Reason:** the Go printer writes a value read once at its read, folds closed values, drops identities, copies and round-trip conversions, a constant's conversion its residue (readonce; hamza 2026-12-03, option (a)): the Go gauntlet within 1.1%, each beside its reference's drift

1087 runs: 728 emitted, 359 refused; 14488 of 14540 integer operations bounded, 2139 of 2457 loops proven. compiler pass, differential pass, tooling pass.

103 change(s):

- emitted text changed — `examples/big/fact-limbs.oro go`
- emitted text changed — `examples/big/fact.oro go`
- emitted text changed — `examples/big/fib.oro go`
- emitted text changed — `examples/big/limbs.oro go`
- emitted text changed — `examples/big/pair.oro go`
- emitted text changed — `examples/big/popcount.oro go`
- emitted text changed — `examples/big/power.oro go`
- emitted text changed — `examples/big/render.oro go`
- emitted text changed — `examples/big/stein.oro go`
- emitted text changed — `examples/callbacks/caesar.oro go`
- emitted text changed — `examples/callbacks/csort.oro go`
- emitted text changed — `examples/callbacks/horner.oro go`
- emitted text changed — `examples/callbacks/prefix.oro go`
- emitted text changed — `examples/case/calendar.oro go`
- emitted text changed — `examples/errors/expect.oro go`
- emitted text changed — `examples/errors/slots.oro go`
- emitted text changed — `examples/hash/crc32.oro go`
- emitted text changed — `examples/hash/fnv.oro go`
- emitted text changed — `examples/hello.oro go`
- emitted text changed — `examples/int/digit-sum.oro go`
- emitted text changed — `examples/int/gcd.oro go`
- emitted text changed — `examples/int/sum-range.oro go`
- emitted text changed — `examples/io/cmp.oro go`
- emitted text changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/wc.oro go`
- emitted text changed — `examples/json/tokenize.oro go`
- emitted text changed — `examples/json/tree.oro go`
- emitted text changed — `examples/kara/workspace.oro go`
- emitted text changed — `examples/lines/ages.oro go`
- emitted text changed — `examples/lines/lines.oro go`
- emitted text changed — `examples/lines/shape.oro go`
- emitted text changed — `examples/logic/bsearch.oro go`
- emitted text changed — `examples/logic/maximum.oro go`
- emitted text changed — `examples/logic/merge.oro go`
- emitted text changed — `examples/map/collatz.oro go`
- emitted text changed — `examples/map/dynamic.oro go`
- emitted text changed — `examples/map/twosum.oro go`
- emitted text changed — `examples/map/words.oro go`
- emitted text changed — `examples/match/runs.oro go`
- emitted text changed — `examples/native/centroid.oro go`
- emitted text changed — `examples/native/divmod-go.oro go`
- emitted text changed — `examples/native/dot.oro go`
- emitted text changed — `examples/native/filter-go.oro go`
- emitted text changed — `examples/native/generic-go.oro go`
- emitted text changed — `examples/native/generic-win.oro go`
- emitted text changed — `examples/native/report-go.oro go`
- emitted text changed — `examples/native/search.oro go`
- emitted text changed — `examples/native/shortcircuit-go.oro go`
- emitted text changed — `examples/native/smooth-go.oro go`
- emitted text changed — `examples/native/wordcount-go.oro go`
- emitted text changed — `examples/num/closest.oro go`
- emitted text changed — `examples/num/heron.oro go`
- emitted text changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/num/ybc7289.oro go`
- emitted text changed — `examples/os/du.oro go`
- emitted text changed — `examples/os/ls.oro go`
- emitted text changed — `examples/os/tree.oro go`
- emitted text changed — `examples/os/wc-nested.oro go`
- emitted text changed — `examples/os/wc.oro go`
- emitted text changed — `examples/pe/pe.oro go`
- emitted text changed — `examples/sum/parse.oro go`
- emitted text changed — `examples/table/alloc.oro go`
- emitted text changed — `examples/table/dot.oro go`
- emitted text changed — `examples/table/idot.oro go`
- emitted text changed — `examples/table/magic.oro go`
- emitted text changed — `examples/table/pascal.oro go`
- emitted text changed — `examples/table/shoelace.oro go`
- emitted text changed — `examples/table/sieve.oro go`
- emitted text changed — `examples/u128/factorials.oro go`
- emitted text changed — `gauntlet/differential/cases/ascription-double.oro go`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro go`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro go`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro go`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro go`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro go`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro go`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro go`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro go`
- emitted text changed — `gauntlet/differential/cases/bits.oro go`
- emitted text changed — `gauntlet/differential/cases/bloch-midpoint.oro go`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro go`
- emitted text changed — `gauntlet/differential/cases/codecs.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`
- emitted text changed — `gauntlet/differential/cases/eq.oro go`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro go`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro go`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro go`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro go`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro go`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro go`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro go`
- emitted text changed — `gauntlet/differential/cases/pairs.oro go`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro go`
- emitted text changed — `gauntlet/differential/cases/pow.oro go`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro go`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro go`
- emitted text changed — `lib/num/u128.oro go`

## 2026-12-03 — on c7131558, with uncommitted changes

**Reason:** examples/big/render.oro on windows: its parameter x ∈ 0..2^200 is refused by its reason before any entry is decided (finding 113, wideparam-2026-12-03), where an internal 'is not a table' refused it after; so its 20 operations and 11 loops leave the counts

1087 runs: 728 emitted, 359 refused; 14468 of 14520 integer operations bounded, 2128 of 2446 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- compiler output changed — `examples/big/render.oro windows`

## 2026-12-03 — on 901447a6, with uncommitted changes

**Reason:** the Go printer's laws (printerlaws-2026-12-03): a shift by zero is the identity, a folded value a constant in an arm's expression. Go's machine code: factorials, double-word and u128 the same; bits-edges, a differential case no benchmark covers, the same multiset of 221 instructions in another order

1087 runs: 728 emitted, 359 refused; 14468 of 14520 integer operations bounded, 2128 of 2446 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- emitted text changed — `examples/u128/factorials.oro go`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`
- emitted text changed — `lib/num/u128.oro go`

## 2026-12-03 — on ff4fdd88, with uncommitted changes

**Reason:** the theory's orders are S's (orderlaws-2026-12-03): double-word's GenCmp on Go reads the signed order of the high digit, its machine code 27 instructions to 22, every path shorter

1087 runs: 728 emitted, 359 refused; 14468 of 14520 integer operations bounded, 2128 of 2446 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `gauntlet/differential/cases/double-word.oro go`

## 2026-12-03 — on 879f4290, with uncommitted changes

**Reason:** the JVM by the theory with its printer's laws (jvmlaws-2026-12-03): double-word's seven exports 0.85-1.04x the printer's own, the divisions faster; the gauntlet's GenJsonTree 0.991x (drift 0.998-1.034); answers by the differential and eval

1087 runs: 728 emitted, 359 refused; 14468 of 14520 integer operations bounded, 2128 of 2446 loops proven. compiler pass, differential pass, tooling pass.

12 change(s):

- emitted text changed — `examples/hash/fnv.oro java`
- emitted text changed — `examples/json/tree.oro java`
- emitted text changed — `examples/num/ybc7289.oro java`
- emitted text changed — `examples/pe/pe.oro java`
- emitted text changed — `gauntlet/differential/cases/ascription-double.oro java`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro java`
- emitted text changed — `gauntlet/differential/cases/bloch-midpoint.oro java`
- emitted text changed — `gauntlet/differential/cases/codecs.oro java`
- emitted text changed — `gauntlet/differential/cases/double-word.oro java`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro java`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro java`
- emitted text changed — `gauntlet/differential/cases/pairs.oro java`

## 2026-12-03 — on 840288ee, with uncommitted changes

**Reason:** step 5(a): the differential's limb-subdiv, shift-div, string-escapes and utf8-widths state their entry points' sets (ADR 0206): 38 more operations proven (14,468 -> 14,506 of 14,520), string-escapes and utf8-widths now emit on Go and the JVM; the texts their typed parameters'

1087 runs: 732 emitted, 355 refused; 14506 of 14520 integer operations bounded, 2128 of 2446 loops proven. compiler pass, differential pass, tooling pass.

22 change(s):

- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro browser`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro browser`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro browser`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro browser`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro go`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro go`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro java`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro java`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro windows`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro windows`
- now emits — `gauntlet/differential/cases/string-escapes.oro go`
- now emits — `gauntlet/differential/cases/string-escapes.oro java`
- emitted text changed — `gauntlet/differential/cases/string-escapes.oro windows`
- now emits — `gauntlet/differential/cases/utf8-widths.oro go`
- now emits — `gauntlet/differential/cases/utf8-widths.oro java`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`

## 2026-12-03 — on e8b53adf, with uncommitted changes

**Reason:** Go's package-level names carry the program's name (oroGenBig0, the unit's tables): two programs in one package no longer collide; a renaming alone (α)

1087 runs: 732 emitted, 355 refused; 14506 of 14520 integer operations bounded, 2128 of 2446 loops proven. compiler pass, differential pass, tooling pass.

7 change(s), 7 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text renamed (α) — `examples/big/popcount.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/big-bits.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/big-negmid.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/big-popcount.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/big-sign.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/big-signed-ops.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/big-subdiv.oro go`

## 2026-12-04 — on 4c2b7c19, with uncommitted changes

**Reason:** the pair is its theory: JavaScript's U pair is emit/double.oro at a digit of 32 bits, its kernel the schoolbook product (pairtheory-2026-12-04); the printers' laws on the third printer, and the absorbing element and a realization's laws on all three; proof counts 14,506/14,520 -> 14,335/14,349, the pass's operations now the theory's; measured no slower on the quiet machine

1087 runs: 732 emitted, 355 refused; 14335 of 14349 integer operations bounded, 2128 of 2446 loops proven. compiler pass, differential pass, tooling pass.

18 change(s):

- emitted text changed — `examples/hash/fnv.oro node`
- compiler output changed — `examples/hash/fnv.oro node`
- emitted text changed — `examples/json/tree.oro browser`
- emitted text changed — `examples/num/heron.oro browser`
- emitted text changed — `examples/num/heron.oro go`
- emitted text changed — `examples/num/heron.oro java`
- emitted text changed — `examples/num/ledger.oro node`
- emitted text changed — `examples/pe/pe.oro node`
- compiler output changed — `examples/pe/pe.oro node`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro browser`
- emitted text changed — `gauntlet/differential/cases/codecs.oro browser`
- compiler output changed — `gauntlet/differential/cases/codecs.oro browser`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro browser`
- compiler output changed — `gauntlet/differential/cases/fnv64-fold.oro browser`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro browser`
- compiler output changed — `gauntlet/differential/cases/fnv64.oro browser`
- emitted text changed — `gauntlet/differential/cases/pairs.oro browser`
- compiler output changed — `gauntlet/differential/cases/pairs.oro browser`

## 2026-12-04 — on 63bb9197, with uncommitted changes

**Reason:** step 5(e2): the double word's instances staged by the evaluator as entry points of emit/double.oro (theoryentry-2026-12-04); a difference read only by comparisons with 0 compared by its terms, and a choice in a function's tail a branch, on the evaluator's IR; the changes are the order of independent pure statements (ybc7289, double-word on Go and the JVM)

1087 runs: 732 emitted, 355 refused; 14335 of 14349 integer operations bounded, 2128 of 2446 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- emitted text changed — `examples/num/ybc7289.oro go`
- emitted text changed — `examples/num/ybc7289.oro java`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro java`

## 2026-12-04 — on 82a95a94, with uncommitted changes

**Reason:** U64 into Z built (big-of-u64): examples/u128/inz.oro, refused until the inclusion existed, now compiles on go, java and windows, the trigger its header names

1087 runs: 732 emitted, 355 refused; 14335 of 14349 integer operations bounded, 2128 of 2446 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- compiler output changed — `examples/u128/inz.oro go`
- compiler output changed — `examples/u128/inz.oro java`
- compiler output changed — `examples/u128/inz.oro windows`

## 2026-12-05 — on 6546b9e9, with uncommitted changes

**Reason:** Step 5(d): the evaluator is the compiler by default (hamza, 2026-12-05: accept and commit). ADR 0207's gate: outcomes identical, 732 emitted and 355 refused; unproven operations 14 -> 2; loops 318 -> 321 only by per-instance counting, five windows programs whose kept function's unprovable loop is now inlined at each call (eval.txt's LESS, 5(c)); six book programs gained (eval.txt); run time no slower on any gauntlet beyond layout (stepfive-2026-12-03, measured 2026-12-04, owed again on a quiet machine); TinyRetroPad 73,216 -> 34,816 bytes. 561 texts, 77 a renaming alone.

1087 runs: 732 emitted, 355 refused; 17770 of 17772 integer operations bounded, 2564 of 2885 loops proven. compiler pass, differential pass, tooling pass.

561 change(s), 77 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text renamed (α) — `examples/big/fact-limbs.oro browser`
- emitted text renamed (α) — `examples/big/fact-limbs.oro go`
- emitted text renamed (α) — `examples/big/fact-limbs.oro java`
- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text renamed (α) — `examples/big/fact.oro browser`
- emitted text renamed (α) — `examples/big/fact.oro go`
- emitted text renamed (α) — `examples/big/fact.oro java`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text renamed (α) — `examples/big/fib.oro browser`
- emitted text renamed (α) — `examples/big/fib.oro go`
- emitted text renamed (α) — `examples/big/fib.oro java`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro browser`
- compiler output changed — `examples/big/limbs.oro browser`
- emitted text changed — `examples/big/limbs.oro go`
- compiler output changed — `examples/big/limbs.oro go`
- emitted text changed — `examples/big/limbs.oro java`
- compiler output changed — `examples/big/limbs.oro java`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text renamed (α) — `examples/big/pair.oro browser`
- emitted text renamed (α) — `examples/big/pair.oro go`
- emitted text renamed (α) — `examples/big/pair.oro java`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/popcount.oro browser`
- compiler output changed — `examples/big/popcount.oro browser`
- emitted text changed — `examples/big/popcount.oro go`
- compiler output changed — `examples/big/popcount.oro go`
- emitted text changed — `examples/big/popcount.oro java`
- compiler output changed — `examples/big/popcount.oro java`
- emitted text changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/popcount.oro windows`
- emitted text renamed (α) — `examples/big/power.oro browser`
- compiler output changed — `examples/big/power.oro browser`
- emitted text renamed (α) — `examples/big/power.oro go`
- compiler output changed — `examples/big/power.oro go`
- emitted text renamed (α) — `examples/big/power.oro java`
- compiler output changed — `examples/big/power.oro java`
- emitted text changed — `examples/big/power.oro windows`
- emitted text renamed (α) — `examples/big/render.oro browser`
- compiler output changed — `examples/big/render.oro browser`
- emitted text renamed (α) — `examples/big/render.oro go`
- compiler output changed — `examples/big/render.oro go`
- emitted text changed — `examples/big/render.oro java`
- compiler output changed — `examples/big/render.oro java`
- compiler output changed — `examples/big/render.oro windows`
- emitted text changed — `examples/big/stein.oro browser`
- compiler output changed — `examples/big/stein.oro browser`
- emitted text changed — `examples/big/stein.oro go`
- compiler output changed — `examples/big/stein.oro go`
- emitted text changed — `examples/big/stein.oro java`
- compiler output changed — `examples/big/stein.oro java`
- emitted text changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/browser/counter.oro browser`
- compiler output changed — `examples/browser/counter.oro go`
- compiler output changed — `examples/browser/counter.oro java`
- compiler output changed — `examples/browser/counter.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- compiler output changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/caesar.oro go`
- emitted text changed — `examples/callbacks/csort.oro browser`
- compiler output changed — `examples/callbacks/csort.oro browser`
- emitted text changed — `examples/callbacks/csort.oro go`
- compiler output changed — `examples/callbacks/csort.oro go`
- emitted text changed — `examples/callbacks/csort.oro java`
- compiler output changed — `examples/callbacks/csort.oro java`
- emitted text changed — `examples/callbacks/csort.oro windows`
- compiler output changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/dyck.oro browser`
- emitted text changed — `examples/callbacks/horner.oro browser`
- compiler output changed — `examples/callbacks/horner.oro browser`
- emitted text changed — `examples/callbacks/horner.oro go`
- compiler output changed — `examples/callbacks/horner.oro go`
- emitted text changed — `examples/callbacks/horner.oro java`
- compiler output changed — `examples/callbacks/horner.oro java`
- emitted text changed — `examples/callbacks/horner.oro windows`
- compiler output changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/kadane.oro java`
- emitted text changed — `examples/callbacks/once.oro windows`
- compiler output changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/prefix.oro go`
- emitted text changed — `examples/callbacks/quantifiers.oro browser`
- emitted text changed — `examples/callbacks/semilattice.oro java`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- compiler output changed — `examples/callbacks/visitor.oro windows`
- emitted text renamed (α) — `examples/case/calendar.oro browser`
- compiler output changed — `examples/case/calendar.oro browser`
- emitted text changed — `examples/case/calendar.oro go`
- compiler output changed — `examples/case/calendar.oro go`
- emitted text changed — `examples/case/calendar.oro java`
- compiler output changed — `examples/case/calendar.oro java`
- emitted text changed — `examples/case/calendar.oro windows`
- compiler output changed — `examples/case/calendar.oro windows`
- compiler output changed — `examples/errors/discard.oro go`
- compiler output changed — `examples/errors/discard.oro java`
- compiler output changed — `examples/errors/discard.oro windows`
- emitted text changed — `examples/errors/expect.oro browser`
- compiler output changed — `examples/errors/expect.oro browser`
- emitted text changed — `examples/errors/expect.oro go`
- compiler output changed — `examples/errors/expect.oro go`
- emitted text changed — `examples/errors/expect.oro java`
- compiler output changed — `examples/errors/expect.oro java`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- compiler output changed — `examples/errors/ignore.oro windows`
- compiler output changed — `examples/errors/slots.oro browser`
- compiler output changed — `examples/errors/slots.oro go`
- emitted text changed — `examples/errors/slots.oro java`
- compiler output changed — `examples/errors/slots.oro java`
- emitted text changed — `examples/errors/slots.oro windows`
- emitted text changed — `examples/hash/crc32.oro go`
- compiler output changed — `examples/hash/crc32.oro go`
- emitted text changed — `examples/hash/crc32.oro java`
- compiler output changed — `examples/hash/crc32.oro java`
- emitted text changed — `examples/hash/crc32.oro node`
- emitted text changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro go`
- compiler output changed — `examples/hash/fnv.oro go`
- emitted text changed — `examples/hash/fnv.oro java`
- compiler output changed — `examples/hash/fnv.oro java`
- emitted text changed — `examples/hash/fnv.oro node`
- emitted text changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/hello.oro go`
- compiler output changed — `examples/int/collatz.oro go`
- emitted text renamed (α) — `examples/int/digit-sum.oro go`
- compiler output changed — `examples/int/fib.oro go`
- emitted text renamed (α) — `examples/int/gcd.oro go`
- compiler output changed — `examples/int/power.oro go`
- emitted text renamed (α) — `examples/int/sum-range.oro go`
- emitted text changed — `examples/io/cmp.oro go`
- emitted text changed — `examples/io/cmp.oro java`
- emitted text changed — `examples/io/cmp.oro node`
- emitted text changed — `examples/io/cmp.oro windows`
- compiler output changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/count.oro java`
- emitted text changed — `examples/io/count.oro node`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro node`
- compiler output changed — `examples/io/freq.oro node`
- emitted text changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/jsonfmt.oro node`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/roundtrip.oro node`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro go`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/io/wc.oro node`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro browser`
- compiler output changed — `examples/json/tokenize.oro browser`
- emitted text changed — `examples/json/tokenize.oro go`
- compiler output changed — `examples/json/tokenize.oro go`
- emitted text changed — `examples/json/tokenize.oro java`
- compiler output changed — `examples/json/tokenize.oro java`
- emitted text changed — `examples/json/tokenize.oro windows`
- compiler output changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro browser`
- compiler output changed — `examples/json/tree.oro browser`
- emitted text changed — `examples/json/tree.oro go`
- compiler output changed — `examples/json/tree.oro go`
- emitted text changed — `examples/json/tree.oro java`
- compiler output changed — `examples/json/tree.oro java`
- emitted text changed — `examples/json/tree.oro windows`
- compiler output changed — `examples/json/tree.oro windows`
- compiler output changed — `examples/kara/core.oro go`
- emitted text changed — `examples/kara/workspace.oro browser`
- compiler output changed — `examples/kara/workspace.oro browser`
- emitted text changed — `examples/kara/workspace.oro go`
- compiler output changed — `examples/kara/workspace.oro go`
- emitted text changed — `examples/kara/workspace.oro java`
- compiler output changed — `examples/kara/workspace.oro java`
- emitted text changed — `examples/kara/workspace.oro windows`
- compiler output changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/lines/ages.oro go`
- emitted text changed — `examples/lines/lines.oro go`
- emitted text changed — `examples/lines/shape.oro go`
- emitted text changed — `examples/logic/bsearch.oro browser`
- compiler output changed — `examples/logic/bsearch.oro browser`
- emitted text changed — `examples/logic/bsearch.oro go`
- compiler output changed — `examples/logic/bsearch.oro go`
- emitted text changed — `examples/logic/bsearch.oro java`
- compiler output changed — `examples/logic/bsearch.oro java`
- emitted text changed — `examples/logic/bsearch.oro windows`
- compiler output changed — `examples/logic/bsearch.oro windows`
- emitted text renamed (α) — `examples/logic/leap.oro go`
- emitted text renamed (α) — `examples/logic/leap.oro java`
- emitted text changed — `examples/logic/leap.oro windows`
- compiler output changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/maximum.oro browser`
- emitted text changed — `examples/logic/maximum.oro go`
- emitted text changed — `examples/logic/maximum.oro java`
- emitted text changed — `examples/logic/maximum.oro windows`
- compiler output changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro browser`
- compiler output changed — `examples/logic/merge.oro browser`
- emitted text changed — `examples/logic/merge.oro go`
- compiler output changed — `examples/logic/merge.oro go`
- emitted text changed — `examples/logic/merge.oro java`
- compiler output changed — `examples/logic/merge.oro java`
- emitted text changed — `examples/logic/merge.oro windows`
- compiler output changed — `examples/logic/merge.oro windows`
- emitted text renamed (α) — `examples/logic/midpoint.oro go`
- emitted text renamed (α) — `examples/logic/midpoint.oro java`
- emitted text changed — `examples/logic/midpoint.oro windows`
- compiler output changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- compiler output changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro browser`
- compiler output changed — `examples/logic/sorted.oro browser`
- emitted text changed — `examples/logic/sorted.oro go`
- compiler output changed — `examples/logic/sorted.oro go`
- emitted text changed — `examples/logic/sorted.oro java`
- compiler output changed — `examples/logic/sorted.oro java`
- emitted text changed — `examples/logic/sorted.oro windows`
- compiler output changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- compiler output changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro browser`
- compiler output changed — `examples/map/collatz.oro browser`
- emitted text changed — `examples/map/collatz.oro go`
- compiler output changed — `examples/map/collatz.oro go`
- emitted text changed — `examples/map/collatz.oro java`
- compiler output changed — `examples/map/collatz.oro java`
- emitted text changed — `examples/map/collatz.oro windows`
- compiler output changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/dynamic.oro go`
- emitted text changed — `examples/map/twosum.oro browser`
- emitted text changed — `examples/map/twosum.oro go`
- emitted text changed — `examples/map/twosum.oro java`
- emitted text changed — `examples/map/twosum.oro windows`
- compiler output changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro go`
- emitted text changed — `examples/map/words.oro java`
- emitted text changed — `examples/map/words.oro node`
- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- emitted text renamed (α) — `examples/match/runs.oro go`
- compiler output changed — `examples/match/runs.oro go`
- emitted text renamed (α) — `examples/native/centroid.oro java`
- emitted text renamed (α) — `examples/native/centroid.oro windows`
- emitted text renamed (α) — `examples/native/divmod-java.oro java`
- emitted text renamed (α) — `examples/native/dot.oro java`
- emitted text changed — `examples/native/dot.oro windows`
- compiler output changed — `examples/native/find-win.oro browser`
- compiler output changed — `examples/native/find-win.oro go`
- compiler output changed — `examples/native/find-win.oro java`
- emitted text changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/find-win.oro windows`
- emitted text renamed (α) — `examples/native/generic-java.oro java`
- emitted text renamed (α) — `examples/native/generic-js.oro browser`
- emitted text renamed (α) — `examples/native/generic-win.oro java`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- compiler output changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- compiler output changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- compiler output changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/report-go.oro go`
- emitted text changed — `examples/native/report-java.oro java`
- emitted text changed — `examples/native/report-js.oro browser`
- emitted text changed — `examples/native/save-win.oro windows`
- compiler output changed — `examples/native/save-win.oro windows`
- emitted text renamed (α) — `examples/native/search.oro windows`
- emitted text changed — `examples/native/shortcircuit-go.oro go`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/sieve-java.oro java`
- emitted text changed — `examples/native/sieve-js.oro browser`
- compiler output changed — `examples/native/sieve-js.oro browser`
- emitted text changed — `examples/native/smooth-go.oro browser`
- emitted text changed — `examples/native/smooth-go.oro go`
- emitted text changed — `examples/native/smooth-go.oro java`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/smooth-java.oro java`
- compiler output changed — `examples/native/smooth-java.oro java`
- emitted text changed — `examples/native/smooth-js.oro browser`
- emitted text changed — `examples/native/status-win.oro windows`
- compiler output changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- compiler output changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/closest.oro browser`
- emitted text changed — `examples/num/closest.oro go`
- emitted text changed — `examples/num/closest.oro java`
- emitted text changed — `examples/num/closest.oro windows`
- compiler output changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro browser`
- emitted text changed — `examples/num/heron.oro go`
- emitted text changed — `examples/num/heron.oro java`
- emitted text changed — `examples/num/heron.oro windows`
- compiler output changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ledger.oro node`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/num/ybc7289.oro browser`
- compiler output changed — `examples/num/ybc7289.oro browser`
- emitted text changed — `examples/num/ybc7289.oro go`
- emitted text changed — `examples/num/ybc7289.oro java`
- emitted text changed — `examples/num/ybc7289.oro windows`
- compiler output changed — `examples/num/ybc7289.oro windows`
- emitted text changed — `examples/os/du.oro go`
- compiler output changed — `examples/os/du.oro go`
- emitted text changed — `examples/os/ls.oro go`
- compiler output changed — `examples/os/tree.oro browser`
- emitted text changed — `examples/os/tree.oro go`
- compiler output changed — `examples/os/tree.oro go`
- compiler output changed — `examples/os/tree.oro java`
- compiler output changed — `examples/os/tree.oro windows`
- emitted text changed — `examples/os/wc-nested.oro go`
- compiler output changed — `examples/os/wc-nested.oro go`
- emitted text changed — `examples/os/wc.oro go`
- compiler output changed — `examples/os/wc.oro go`
- emitted text changed — `examples/pe/pe.oro go`
- compiler output changed — `examples/pe/pe.oro go`
- emitted text changed — `examples/pe/pe.oro java`
- compiler output changed — `examples/pe/pe.oro java`
- emitted text changed — `examples/pe/pe.oro node`
- compiler output changed — `examples/pe/pe.oro node`
- emitted text changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/alloc.oro go`
- emitted text changed — `examples/table/dot.oro go`
- emitted text changed — `examples/table/idot.oro browser`
- compiler output changed — `examples/table/idot.oro browser`
- emitted text changed — `examples/table/idot.oro go`
- compiler output changed — `examples/table/idot.oro go`
- emitted text changed — `examples/table/idot.oro java`
- compiler output changed — `examples/table/idot.oro java`
- emitted text changed — `examples/table/idot.oro windows`
- compiler output changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro browser`
- emitted text changed — `examples/table/magic.oro go`
- emitted text changed — `examples/table/magic.oro java`
- emitted text changed — `examples/table/magic.oro windows`
- compiler output changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/pascal.oro browser`
- compiler output changed — `examples/table/pascal.oro browser`
- emitted text changed — `examples/table/pascal.oro go`
- compiler output changed — `examples/table/pascal.oro go`
- emitted text changed — `examples/table/pascal.oro java`
- compiler output changed — `examples/table/pascal.oro java`
- compiler output changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro browser`
- compiler output changed — `examples/table/shoelace.oro browser`
- emitted text changed — `examples/table/shoelace.oro go`
- compiler output changed — `examples/table/shoelace.oro go`
- emitted text changed — `examples/table/shoelace.oro java`
- compiler output changed — `examples/table/shoelace.oro java`
- emitted text changed — `examples/table/shoelace.oro windows`
- compiler output changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sieve.oro go`
- compiler output changed — `examples/trp/trp.oro browser`
- compiler output changed — `examples/trp/trp.oro go`
- compiler output changed — `examples/trp/trp.oro java`
- emitted text changed — `examples/trp/trp.oro windows`
- compiler output changed — `examples/trp/trp.oro windows`
- emitted text renamed (α) — `examples/u128/factorials.oro go`
- emitted text renamed (α) — `examples/u128/inz.oro browser`
- compiler output changed — `examples/u128/inz.oro browser`
- compiler output changed — `examples/u128/inz.oro go`
- compiler output changed — `examples/u128/inz.oro java`
- compiler output changed — `examples/u128/inz.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/ascription-double.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/ascription-double.oro java`
- emitted text changed — `gauntlet/differential/cases/ascription-double.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro browser`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro go`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro java`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/big-divmod.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/big-divmod.oro go`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/big-divmod.oro java`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro java`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/big-negmid.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/big-negmid.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/big-negmid.oro java`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro browser`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro go`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro go`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro java`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro java`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro go`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro java`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro browser`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro go`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro go`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro java`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro java`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro browser`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro go`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro java`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/big-subdiv.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/big-subdiv.oro java`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro browser`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro go`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro java`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/bits.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/bits.oro go`
- emitted text changed — `gauntlet/differential/cases/bits.oro java`
- emitted text changed — `gauntlet/differential/cases/bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/bloch-midpoint.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/bloch-midpoint.oro java`
- emitted text changed — `gauntlet/differential/cases/bloch-midpoint.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro browser`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro go`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro java`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- compiler output changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro browser`
- compiler output changed — `gauntlet/differential/cases/codecs.oro browser`
- emitted text changed — `gauntlet/differential/cases/codecs.oro go`
- compiler output changed — `gauntlet/differential/cases/codecs.oro go`
- emitted text changed — `gauntlet/differential/cases/codecs.oro java`
- compiler output changed — `gauntlet/differential/cases/codecs.oro java`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/double-word.oro browser`
- compiler output changed — `gauntlet/differential/cases/double-word.oro browser`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`
- compiler output changed — `gauntlet/differential/cases/double-word.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro java`
- compiler output changed — `gauntlet/differential/cases/double-word.oro java`
- emitted text changed — `gauntlet/differential/cases/double-word.oro windows`
- compiler output changed — `gauntlet/differential/cases/double-word.oro windows`
- compiler output changed — `gauntlet/differential/cases/eq.oro browser`
- emitted text changed — `gauntlet/differential/cases/eq.oro go`
- compiler output changed — `gauntlet/differential/cases/eq.oro go`
- emitted text changed — `gauntlet/differential/cases/eq.oro java`
- compiler output changed — `gauntlet/differential/cases/eq.oro java`
- compiler output changed — `gauntlet/differential/cases/eq.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv32.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv32.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv32.oro java`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv64-fold.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv64-fold.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv64-fold.oro java`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv64.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv64.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv64.oro java`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro windows`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro browser`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro browser`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro go`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro go`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro java`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro java`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro browser`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro browser`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro go`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro go`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro java`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro java`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro browser`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro browser`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro go`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro java`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/nulfree.oro go`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro java`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/pairs.oro browser`
- emitted text changed — `gauntlet/differential/cases/pairs.oro go`
- emitted text changed — `gauntlet/differential/cases/pairs.oro java`
- emitted text changed — `gauntlet/differential/cases/pairs.oro windows`
- compiler output changed — `gauntlet/differential/cases/pairs.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/pow-big.oro browser`
- compiler output changed — `gauntlet/differential/cases/pow-big.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/pow-big.oro go`
- compiler output changed — `gauntlet/differential/cases/pow-big.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/pow-big.oro java`
- compiler output changed — `gauntlet/differential/cases/pow-big.oro java`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/pow.oro browser`
- compiler output changed — `gauntlet/differential/cases/pow.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/pow.oro go`
- compiler output changed — `gauntlet/differential/cases/pow.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/pow.oro java`
- compiler output changed — `gauntlet/differential/cases/pow.oro java`
- emitted text changed — `gauntlet/differential/cases/pow.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/quotient-corner.oro browser`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/quotient-corner.oro go`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/quotient-corner.oro java`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro java`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/render.oro browser`
- compiler output changed — `gauntlet/differential/cases/render.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/render.oro go`
- compiler output changed — `gauntlet/differential/cases/render.oro go`
- emitted text changed — `gauntlet/differential/cases/render.oro java`
- compiler output changed — `gauntlet/differential/cases/render.oro java`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/shift-div.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/shift-div.oro go`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/shift-div.oro java`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro java`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro windows`
- emitted text changed — `gauntlet/differential/cases/string-escapes.oro windows`
- compiler output changed — `gauntlet/differential/cases/table-eq.oro go`
- compiler output changed — `gauntlet/differential/cases/table-eq.oro java`
- emitted text renamed (α) — `gauntlet/differential/cases/utf8-widths.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/utf8-widths.oro java`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text renamed (α) — `lib/num/u128.oro go`
- compiler output changed — `lib/num/u128.oro go`
- emitted text changed — `lib/win/print.oro windows`
- compiler output changed — `lib/win/print.oro windows`

## 2026-12-05 — on ada09134, with uncommitted changes

**Reason:** 5(e1): a claimed call reads what it is lent only for an ensure (eval/claim.go's before): four windows programs lose an unread load of their window procedure's state slot, step(s ∈ S inout, …)'s call (TinyRetroPad 15 lines out and 2 in, wndproc, find, listview 3 to 10); correct and no slower

1087 runs: 732 emitted, 355 refused; 17770 of 17772 integer operations bounded, 2564 of 2885 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`

## 2026-12-05 — on e57f279e, with uncommitted changes

**Reason:** step 5(e2): K(N*)'s and the fixed limbs' instances staged by the evaluator by default; a theory's instance takes its header as written (no host's interface); answers on four targets the same, proof counts the same, binaries the same size or smaller but stein's +1.8%, 20000! 0.999x and fib(100000) 1.006x pinned

1087 runs: 732 emitted, 355 refused; 17770 of 17772 integer operations bounded, 2564 of 2885 loops proven. compiler pass, differential pass, tooling pass.

17 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-12-05 — on ae74c6d1, with uncommitted changes

**Reason:** ADR 0212's step: the evaluator decides the laws of a Boolean choice (L1 a condition known in its arms, L2 if c true false is c, L3 one arm twice is that arm); 4 texts lose '|| false' (L2), TinyRetroPad's document.answered loses a join (L1); outcomes and proof counts unchanged

1087 runs: 732 emitted, 355 refused; 17770 of 17772 integer operations bounded, 2564 of 2885 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- emitted text changed — `examples/lines/ages.oro go`
- emitted text changed — `examples/lines/lines.oro go`
- emitted text changed — `examples/trp/trp.oro windows`
- emitted text changed — `gauntlet/differential/cases/eq.oro go`
- emitted text changed — `gauntlet/differential/cases/eq.oro java`

## 2026-12-06 — on 1822c098, with uncommitted changes

**Reason:** the realizations staged by the evaluator, the default (ADR 0207's gate: the differential passes, outcomes and proof counts the same, wc/count/cmp 1.006-1.009x, the windows gauntlet's changed cases 0.95-1.00x, no binary larger; realgap-2026-12-06)

1087 runs: 732 emitted, 355 refused; 17770 of 17772 integer operations bounded, 2564 of 2885 loops proven. compiler pass, differential pass, tooling pass.

77 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/native/wordcount-go.oro go`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/num/ybc7289.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`

## 2026-12-06 — on 146ec922, with uncommitted changes

**Reason:** Rule R reads the evaluator's buffer, a new frozen, as its build: the limb loop's spare restored on Go, JavaScript and Java (0.57x the per-iteration table, the same answers; emitstaged-2026-12-06)

1087 runs: 732 emitted, 355 refused; 17770 of 17772 integer operations bounded, 2564 of 2885 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/big/limbs.oro browser`
- emitted text changed — `examples/big/limbs.oro go`
- emitted text changed — `examples/big/limbs.oro java`

## 2026-12-06 — on d974a967, with uncommitted changes

**Reason:** a range is a static set (ADR 0213): lib/bytes' codec width folds at compile time on windows (pe, codecs), 2,237 operations on it gone, the answers the same; rangeset-2026-12-06

1087 runs: 732 emitted, 355 refused; 15533 of 15535 integer operations bounded, 2564 of 2885 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- emitted text changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows`

## 2026-12-06 — on b38f6016, with uncommitted changes

**Reason:** a table of constants at its width again (ADR 0209 item 3): its global's class is its literal's hull, [] byte where it had been the word; the timed code byte-identical, the windows tokenizer's 1.17x placement alone (1.00x aligned); emitstaged-2026-12-06

1087 runs: 732 emitted, 355 refused; 15533 of 15535 integer operations bounded, 2564 of 2885 loops proven. compiler pass, differential pass, tooling pass.

52 change(s):

- emitted text changed — `examples/callbacks/csort.oro browser`
- emitted text changed — `examples/callbacks/csort.oro go`
- emitted text changed — `examples/callbacks/csort.oro java`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro browser`
- emitted text changed — `examples/callbacks/horner.oro go`
- emitted text changed — `examples/callbacks/horner.oro java`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/prefix.oro go`
- emitted text changed — `examples/callbacks/quantifiers.oro browser`
- emitted text changed — `examples/json/tokenize.oro browser`
- emitted text changed — `examples/json/tokenize.oro go`
- emitted text changed — `examples/json/tokenize.oro java`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro browser`
- emitted text changed — `examples/json/tree.oro go`
- emitted text changed — `examples/json/tree.oro java`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/logic/bsearch.oro browser`
- emitted text changed — `examples/logic/bsearch.oro go`
- emitted text changed — `examples/logic/bsearch.oro java`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/maximum.oro browser`
- emitted text changed — `examples/logic/maximum.oro go`
- emitted text changed — `examples/logic/maximum.oro java`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro browser`
- emitted text changed — `examples/logic/merge.oro go`
- emitted text changed — `examples/logic/merge.oro java`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/map/twosum.oro browser`
- emitted text changed — `examples/map/twosum.oro go`
- emitted text changed — `examples/map/twosum.oro java`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/num/closest.oro browser`
- emitted text changed — `examples/num/closest.oro go`
- emitted text changed — `examples/num/closest.oro java`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/ybc7289.oro browser`
- emitted text changed — `examples/num/ybc7289.oro go`
- emitted text changed — `examples/num/ybc7289.oro java`
- emitted text changed — `examples/num/ybc7289.oro windows`
- emitted text changed — `examples/table/magic.oro browser`
- emitted text changed — `examples/table/magic.oro go`
- emitted text changed — `examples/table/magic.oro java`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/shoelace.oro browser`
- emitted text changed — `examples/table/shoelace.oro go`
- emitted text changed — `examples/table/shoelace.oro java`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`

## 2026-12-06 — on d6c26f9f, with uncommitted changes

**Reason:** ADR 0214, legality per instance and representation per shape: on windows a definition of several calls of one class in one entry is kept as one function at the hull of its calls, the entry staged again deciding nothing; outcomes and refusals unchanged, the differential and the gauntlet's 22 windows cases agree; operations 15533 of 15535 as before, loops 2564 of 2885 -> 2374 of 2694, iota's loops counted once a function (5(c)); G7 tree-gen 1.5-2.5% (layout, its measured entry keeping nothing), i686 runtime division equal; compile times factor-2026-12-06

1087 runs: 732 emitted, 355 refused; 15533 of 15535 integer operations bounded, 2374 of 2694 loops proven. compiler pass, differential pass, tooling pass.

61 change(s):

- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- compiler output changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- compiler output changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- compiler output changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- compiler output changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- compiler output changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- compiler output changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- compiler output changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- compiler output changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- compiler output changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- compiler output changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- compiler output changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- compiler output changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- compiler output changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- compiler output changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- compiler output changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- compiler output changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- compiler output changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- compiler output changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- compiler output changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- compiler output changed — `examples/table/shoelace.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`

## 2026-12-07 — on ccb5f3e4, with uncommitted changes

**Reason:** G4 on windows (g4win-2026-12-07): examples/native/wordcount-win.oro, a new program on four targets, the language's own map keyed by strings; nothing else changed

1091 runs: 735 emitted, 356 refused; 15569 of 15571 integer operations bounded, 2402 of 2725 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/native/wordcount-win.oro browser`
- new source — `examples/native/wordcount-win.oro go`
- new source — `examples/native/wordcount-win.oro java`
- new source — `examples/native/wordcount-win.oro windows`

## 2026-12-07 — on 0977fea8, with uncommitted changes

**Reason:** a move a loop leaves after is one an entry of it: a map's table released on windows (leaves-2026-12-07), W11 accepting each, answers unchanged

1091 runs: 735 emitted, 356 refused; 15569 of 15571 integer operations bounded, 2402 of 2725 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`

## 2026-12-07 — on 5d35b132, with uncommitted changes

**Reason:** containment step 2: a map's keys released with it by its drop glue, a word found in it released at the probe's exit, a table yielded through a π released (containment-research, keysrelease-2026-12-07); W11 accepting each, every changed program's output Go's; G4 1.10x slower for a flat working set, set aside for review

1091 runs: 735 emitted, 356 refused; 15569 of 15571 integer operations bounded, 2404 of 2727 loops proven. compiler pass, differential pass, tooling pass.

14 change(s):

- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- compiler output changed — `examples/native/wordcount-win.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`

## 2026-12-07 — on bbff6d9e, with uncommitted changes

**Reason:** a word read through its text and copied only where the map keeps it (wordview-2026-12-07): words and wordcount-win on windows, their answers Go's; G4 13.8x -> 12.2x its C, its working set flat

1091 runs: 735 emitted, 356 refused; 15569 of 15571 integer operations bounded, 2404 of 2727 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`

## 2026-12-07 — on 66060132, with uncommitted changes

**Reason:** a map's table grows with its contents, its capacity a bound (ADR 0215, mapgrow-2026-12-07): the four windows map programs, their answers Go's; G4 12.2x -> 1.32x its C; loops 2,425 of 2,748, the grow terms' proven

1091 runs: 735 emitted, 356 refused; 15569 of 15571 integer operations bounded, 2425 of 2748 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- emitted text changed — `examples/map/collatz.oro windows`
- compiler output changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- compiler output changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- compiler output changed — `examples/native/wordcount-win.oro windows`

## 2026-12-07 — on d4e6966c, with uncommitted changes

**Reason:** G3's tally on windows (g3tally-2026-12-07): generic-win.oro gains reduce_over's second instantiation, a map keyed by strings tallied by the combining λ, on all four targets; its three map probe loops unproven, as wordcount-win's

1091 runs: 735 emitted, 356 refused; 15633 of 15635 integer operations bounded, 2469 of 2795 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- emitted text changed — `examples/native/generic-win.oro browser`
- compiler output changed — `examples/native/generic-win.oro browser`
- emitted text changed — `examples/native/generic-win.oro go`
- compiler output changed — `examples/native/generic-win.oro go`
- emitted text changed — `examples/native/generic-win.oro java`
- compiler output changed — `examples/native/generic-win.oro java`
- emitted text changed — `examples/native/generic-win.oro windows`
- compiler output changed — `examples/native/generic-win.oro windows`

## 2026-12-07 — on b8b99f54, with uncommitted changes

**Reason:** Win32's agreed three (winscope-2026-12-07): TinyRetroPad's find through the target's richedit.find, its UTF-16 text ended by the target; its find test runs

1091 runs: 735 emitted, 356 refused; 15633 of 15635 integer operations bounded, 2469 of 2795 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/trp/trp.oro windows`

## 2026-12-07 — on 1e272978, with uncommitted changes

**Reason:** a table of Strings owns its words (strtab-2026-12-07): generic-win's tally releases fields' words, 18 MB flat over 40 calls, all 26 answers Go's; 1.25x slower, set aside for review

1091 runs: 735 emitted, 356 refused; 15633 of 15635 integer operations bounded, 2470 of 2796 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/native/generic-win.oro windows`
- compiler output changed — `examples/native/generic-win.oro windows`

## 2026-12-07 — on cdeb7020, with uncommitted changes

**Reason:** a table of words of one text is the table of their segments (segtab-2026-12-07): G3's tally on windows 5.39x -> 1.96x its C, 11 MB, all 26 answers Go's

1091 runs: 735 emitted, 356 refused; 15633 of 15635 integer operations bounded, 2470 of 2796 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/native/generic-win.oro windows`

## 2026-12-07 — on b2d510ff, with uncommitted changes

**Reason:** a read and the insert after it of one key one probe on windows (upsert-2026-12-07): G4 1.34x -> 1.08x, G3's tally 2.02x -> 1.72x, nine proven loops fewer

1091 runs: 735 emitted, 356 refused; 15633 of 15635 integer operations bounded, 2461 of 2787 loops proven. compiler pass, differential pass, tooling pass.

6 change(s):

- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- compiler output changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- compiler output changed — `examples/native/wordcount-win.oro windows`

## 2026-12-07 — on cf453a52, with uncommitted changes

**Reason:** a storage term that iterates is a function decided once (storagecall-2026-12-07): map programs on windows compile 0.40-0.80x

1091 runs: 735 emitted, 356 refused; 15633 of 15635 integer operations bounded, 2458 of 2784 loops proven. compiler pass, differential pass, tooling pass.

6 change(s):

- emitted text changed — `examples/map/collatz.oro windows`
- compiler output changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`

## 2026-12-07 — on 8f4e1c8c, with uncommitted changes

**Reason:** a store of "" into a zero table is the identity (zerofill-2026-12-07): G3's tally 0.76x, at its C

1091 runs: 735 emitted, 356 refused; 15633 of 15635 integer operations bounded, 2458 of 2784 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/native/generic-win.oro windows`

## 2026-12-07 — on 2a3b2543, with uncommitted changes

**Reason:** a map value into a buffer is its copy (ADR 0216, mapvalue-2026-12-07): a live map's table typed a buffer on windows

1091 runs: 735 emitted, 356 refused; 15633 of 15635 integer operations bounded, 2458 of 2784 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/map/words.oro windows`

## 2026-12-07 — on cd15ef7f, with uncommitted changes

**Reason:** a table a name still holds is copied, a definition's borrow adopts (mapvalue-2026-12-07's finding): pe and codecs reorder one statement

1091 runs: 735 emitted, 356 refused; 15633 of 15635 integer operations bounded, 2458 of 2784 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- emitted text changed — `examples/pe/pe.oro go`
- emitted text changed — `examples/pe/pe.oro java`
- emitted text changed — `examples/pe/pe.oro node`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`

## 2026-12-07 — on e05eb228, with uncommitted changes

**Reason:** 5(c): a proof counted once a definition, the quotient of the staged instances by their syntax node, proven iff every instance is

1091 runs: 735 emitted, 356 refused; 5470 of 5472 integer operations bounded, 1186 of 1265 loops proven. compiler pass, differential pass, tooling pass.

174 change(s):

- compiler output changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/popcount.oro browser`
- compiler output changed — `examples/big/popcount.oro go`
- compiler output changed — `examples/big/popcount.oro java`
- compiler output changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/power.oro windows`
- compiler output changed — `examples/big/stein.oro browser`
- compiler output changed — `examples/big/stein.oro go`
- compiler output changed — `examples/big/stein.oro java`
- compiler output changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/callbacks/allwindows.oro windows`
- compiler output changed — `examples/callbacks/caesar.oro go`
- compiler output changed — `examples/callbacks/csort.oro browser`
- compiler output changed — `examples/callbacks/csort.oro go`
- compiler output changed — `examples/callbacks/csort.oro java`
- compiler output changed — `examples/callbacks/csort.oro windows`
- compiler output changed — `examples/callbacks/horner.oro browser`
- compiler output changed — `examples/callbacks/horner.oro go`
- compiler output changed — `examples/callbacks/horner.oro java`
- compiler output changed — `examples/callbacks/horner.oro windows`
- compiler output changed — `examples/callbacks/kadane.oro java`
- compiler output changed — `examples/callbacks/once.oro windows`
- compiler output changed — `examples/callbacks/visitor.oro windows`
- compiler output changed — `examples/case/calendar.oro windows`
- compiler output changed — `examples/errors/expect.oro browser`
- compiler output changed — `examples/errors/expect.oro go`
- compiler output changed — `examples/errors/expect.oro java`
- compiler output changed — `examples/errors/expect.oro windows`
- compiler output changed — `examples/hash/crc32.oro go`
- compiler output changed — `examples/hash/crc32.oro java`
- compiler output changed — `examples/hash/crc32.oro node`
- compiler output changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/fnv.oro go`
- compiler output changed — `examples/hash/fnv.oro java`
- compiler output changed — `examples/hash/fnv.oro node`
- compiler output changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/io/cmp.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro node`
- compiler output changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro go`
- compiler output changed — `examples/io/jsonfmt.oro java`
- compiler output changed — `examples/io/jsonfmt.oro node`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/json/tokenize.oro browser`
- compiler output changed — `examples/json/tokenize.oro go`
- compiler output changed — `examples/json/tokenize.oro java`
- compiler output changed — `examples/json/tokenize.oro windows`
- compiler output changed — `examples/json/tree.oro browser`
- compiler output changed — `examples/json/tree.oro go`
- compiler output changed — `examples/json/tree.oro java`
- compiler output changed — `examples/json/tree.oro windows`
- compiler output changed — `examples/kara/workspace.oro browser`
- compiler output changed — `examples/kara/workspace.oro go`
- compiler output changed — `examples/kara/workspace.oro java`
- compiler output changed — `examples/kara/workspace.oro windows`
- compiler output changed — `examples/lines/shape.oro go`
- compiler output changed — `examples/logic/bsearch.oro browser`
- compiler output changed — `examples/logic/bsearch.oro go`
- compiler output changed — `examples/logic/bsearch.oro java`
- compiler output changed — `examples/logic/bsearch.oro windows`
- compiler output changed — `examples/logic/leap.oro windows`
- compiler output changed — `examples/logic/maximum.oro windows`
- compiler output changed — `examples/logic/merge.oro browser`
- compiler output changed — `examples/logic/merge.oro go`
- compiler output changed — `examples/logic/merge.oro java`
- compiler output changed — `examples/logic/merge.oro windows`
- compiler output changed — `examples/logic/midpoint.oro windows`
- compiler output changed — `examples/logic/segment.oro windows`
- compiler output changed — `examples/logic/sorted.oro windows`
- compiler output changed — `examples/logic/windowtext.oro windows`
- compiler output changed — `examples/map/collatz.oro browser`
- compiler output changed — `examples/map/collatz.oro go`
- compiler output changed — `examples/map/collatz.oro java`
- compiler output changed — `examples/map/collatz.oro windows`
- compiler output changed — `examples/map/twosum.oro browser`
- compiler output changed — `examples/map/twosum.oro go`
- compiler output changed — `examples/map/twosum.oro java`
- compiler output changed — `examples/map/twosum.oro windows`
- compiler output changed — `examples/map/words.oro go`
- compiler output changed — `examples/map/words.oro java`
- compiler output changed — `examples/map/words.oro node`
- compiler output changed — `examples/map/words.oro windows`
- compiler output changed — `examples/native/divmod-go.oro go`
- compiler output changed — `examples/native/divmod-java.oro java`
- compiler output changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/generic-go.oro go`
- compiler output changed — `examples/native/generic-java.oro java`
- compiler output changed — `examples/native/generic-js.oro browser`
- compiler output changed — `examples/native/generic-win.oro browser`
- compiler output changed — `examples/native/generic-win.oro go`
- compiler output changed — `examples/native/generic-win.oro java`
- compiler output changed — `examples/native/generic-win.oro windows`
- compiler output changed — `examples/native/header-win.oro windows`
- compiler output changed — `examples/native/listview-win.oro windows`
- compiler output changed — `examples/native/save-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/sieve-js.oro browser`
- compiler output changed — `examples/native/smooth-go.oro browser`
- compiler output changed — `examples/native/smooth-go.oro go`
- compiler output changed — `examples/native/smooth-go.oro java`
- compiler output changed — `examples/native/smooth-go.oro windows`
- compiler output changed — `examples/native/smooth-java.oro java`
- compiler output changed — `examples/native/smooth-js.oro browser`
- compiler output changed — `examples/native/status-win.oro windows`
- compiler output changed — `examples/native/tail-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wordcount-go.oro go`
- compiler output changed — `examples/native/wordcount-java.oro java`
- compiler output changed — `examples/num/closest.oro windows`
- compiler output changed — `examples/num/heron.oro windows`
- compiler output changed — `examples/num/ledger.oro go`
- compiler output changed — `examples/num/ledger.oro java`
- compiler output changed — `examples/num/ledger.oro node`
- compiler output changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ybc7289.oro browser`
- compiler output changed — `examples/num/ybc7289.oro go`
- compiler output changed — `examples/num/ybc7289.oro java`
- compiler output changed — `examples/num/ybc7289.oro windows`
- compiler output changed — `examples/os/du.oro go`
- compiler output changed — `examples/os/ls.oro go`
- compiler output changed — `examples/os/tree.oro go`
- compiler output changed — `examples/os/wc-nested.oro go`
- compiler output changed — `examples/os/wc.oro go`
- compiler output changed — `examples/pe/pe.oro go`
- compiler output changed — `examples/pe/pe.oro java`
- compiler output changed — `examples/pe/pe.oro node`
- compiler output changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/table/magic.oro windows`
- compiler output changed — `examples/table/pascal.oro browser`
- compiler output changed — `examples/table/pascal.oro go`
- compiler output changed — `examples/table/pascal.oro java`
- compiler output changed — `examples/table/shoelace.oro browser`
- compiler output changed — `examples/table/shoelace.oro go`
- compiler output changed — `examples/table/shoelace.oro java`
- compiler output changed — `examples/table/shoelace.oro windows`
- compiler output changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/u128/inz.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro go`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro java`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro go`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro java`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro go`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro java`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- compiler output changed — `gauntlet/differential/cases/codecs.oro browser`
- compiler output changed — `gauntlet/differential/cases/codecs.oro go`
- compiler output changed — `gauntlet/differential/cases/codecs.oro java`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro browser`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro go`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro java`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro windows`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro browser`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- compiler output changed — `gauntlet/differential/cases/pow-big.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro windows`

## 2026-12-08 — on 81994268, with uncommitted changes

**Reason:** finding 305: an entry point's result is ρ of its declared set, the JVM's int and LLVM's range on the return; a table has no zero (X11, 306)

1091 runs: 735 emitted, 356 refused; 5470 of 5472 integer operations bounded, 1186 of 1265 loops proven. compiler pass, differential pass, tooling pass.

27 change(s):

- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `gauntlet/differential/cases/ascription-double.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/double-word.oro java`
- emitted text changed — `gauntlet/differential/cases/double-word.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/pairs.oro windows`
- emitted text changed — `lib/num/u128.oro go`
- compiler output changed — `lib/num/u128.oro go`

## 2026-12-08 — on 6782c39c, with uncommitted changes

**Reason:** finding 313: a refusal says its subject as the program wrote it

1091 runs: 735 emitted, 356 refused; 5470 of 5472 integer operations bounded, 1186 of 1265 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- compiler output changed — `examples/errors/discard.oro go`
- compiler output changed — `examples/errors/discard.oro java`
- compiler output changed — `examples/errors/discard.oro windows`

## 2026-12-08 — on 9a2e4aa3, with uncommitted changes

**Reason:** finding 314: a var around a jump (ADR 0205 item 4), the differential's var-around-jump on four targets

1095 runs: 739 emitted, 356 refused; 5470 of 5472 integer operations bounded, 1186 of 1265 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/var-around-jump.oro browser`
- new source — `gauntlet/differential/cases/var-around-jump.oro go`
- new source — `gauntlet/differential/cases/var-around-jump.oro java`
- new source — `gauntlet/differential/cases/var-around-jump.oro windows`

## 2026-12-08 — on 3b7bdbe3, with uncommitted changes

**Reason:** finding 310: a case over a run-time choice decided in its arms, L4 (a φ of constants compared is its condition, a comparison of plain values) and L5 (a φ under its condition is its arm)

1095 runs: 739 emitted, 356 refused; 5470 of 5472 integer operations bounded, 1186 of 1265 loops proven. compiler pass, differential pass, tooling pass.

41 change(s):

- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/errors/expect.oro browser`
- emitted text changed — `examples/errors/expect.oro go`
- emitted text changed — `examples/errors/expect.oro java`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro node`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/jsonfmt.oro node`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/roundtrip.oro node`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/map/words.oro go`
- emitted text changed — `examples/map/words.oro java`
- emitted text changed — `examples/map/words.oro node`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro browser`
- emitted text changed — `gauntlet/differential/cases/codecs.oro go`
- emitted text changed — `gauntlet/differential/cases/codecs.oro java`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`

## 2026-12-08 — on dbfc2fbd, with uncommitted changes

**Reason:** finding 310's L6: two choices on one condition are one, a payload read in the arm that computed it; Theorem E on a choice's k-th result

1095 runs: 739 emitted, 356 refused; 5470 of 5472 integer operations bounded, 1186 of 1265 loops proven. compiler pass, differential pass, tooling pass.

29 change(s), 3 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/errors/expect.oro browser`
- emitted text changed — `examples/errors/expect.oro go`
- emitted text changed — `examples/errors/expect.oro java`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro node`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/jsonfmt.oro node`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/roundtrip.oro node`
- emitted text changed — `examples/lines/shape.oro go`
- emitted text changed — `examples/map/words.oro go`
- emitted text changed — `examples/map/words.oro java`
- emitted text changed — `examples/map/words.oro node`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/codecs.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/codecs.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/codecs.oro java`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`

## 2026-12-08 — on b4a89bff, with uncommitted changes

**Reason:** a list of C strings at a constant is a constant (ADR 0163): E folded while compiling, each piece decided on its entry; finding 313's last message

1095 runs: 739 emitted, 356 refused; 5470 of 5472 integer operations bounded, 1186 of 1265 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/trp/trp.oro windows`

## 2026-12-08 — on d2fa69ba, with uncommitted changes

**Reason:** a host's result taken apart at once is a test of its error (finding 310's last): L4 on any test, a join's guards in scope from its mark, a fused choice's constants recorded, ¬c of a host test

1095 runs: 739 emitted, 356 refused; 5470 of 5472 integer operations bounded, 1186 of 1265 loops proven. compiler pass, differential pass, tooling pass.

65 change(s), 1 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text changed — `examples/browser/counter.oro browser`
- emitted text renamed (α) — `examples/callbacks/quantifiers.oro browser`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro go`
- emitted text changed — `examples/hash/crc32.oro java`
- emitted text changed — `examples/hash/crc32.oro node`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro go`
- emitted text changed — `examples/hash/fnv.oro java`
- emitted text changed — `examples/hash/fnv.oro node`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro go`
- emitted text changed — `examples/io/cmp.oro java`
- emitted text changed — `examples/io/cmp.oro node`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/count.oro java`
- emitted text changed — `examples/io/count.oro node`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro node`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/jsonfmt.oro node`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/roundtrip.oro node`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro go`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/io/wc.oro node`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/lines/ages.oro go`
- emitted text changed — `examples/lines/lines.oro go`
- emitted text changed — `examples/lines/shape.oro go`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/words.oro go`
- emitted text changed — `examples/map/words.oro java`
- emitted text changed — `examples/map/words.oro node`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ledger.oro node`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/os/du.oro go`
- emitted text changed — `examples/os/ls.oro go`
- emitted text changed — `examples/os/tree.oro go`
- emitted text changed — `examples/os/wc-nested.oro go`
- emitted text changed — `examples/os/wc.oro go`
- emitted text changed — `examples/pe/pe.oro go`
- emitted text changed — `examples/pe/pe.oro java`
- emitted text changed — `examples/pe/pe.oro node`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`

## 2026-12-08 — on d575699e, with uncommitted changes

**Reason:** the logic's own tables erased with the assumptions that alone read them, an ending quiet loop after the count (ADR 0049, 0177 item 4); msort proven sorted with its run tables

1099 runs: 743 emitted, 356 refused; 5548 of 5550 integer operations bounded, 1211 of 1298 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/logic/msort.oro browser`
- new source — `examples/logic/msort.oro go`
- new source — `examples/logic/msort.oro java`
- new source — `examples/logic/msort.oro windows`

## 2026-12-08 — on 54e10edb, with uncommitted changes

**Reason:** a dialog as a value (windows/dialog, dialog-research §6): TinyRetroPad's Go To encoded by the target, DialogBoxIndirectParamA the target's own

1103 runs: 744 emitted, 359 refused; 5613 of 5615 integer operations bounded, 1221 of 1308 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- new source — `examples/trp/dialogbytes.oro browser`
- new source — `examples/trp/dialogbytes.oro go`
- new source — `examples/trp/dialogbytes.oro java`
- new source — `examples/trp/dialogbytes.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`

## 2026-12-08 — on 71d5bcd8, with uncommitted changes

**Reason:** a loop from a constant past U is the integers' on JavaScript: a value the rung holds in ℤ seeds no pair (midpoint's constant result written whole)

1103 runs: 744 emitted, 359 refused; 5613 of 5615 integer operations bounded, 1221 of 1308 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/logic/midpoint.oro browser`

## 2026-12-08 — on 148876c9, with uncommitted changes

**Reason:** a loop whose state stays static is run by staging, its run its proof (ADR 0217): programs over literals print constants, the differential's folding cases opaque

1103 runs: 744 emitted, 359 refused; 5409 of 5411 integer operations bounded, 1224 of 1308 loops proven. compiler pass, differential pass, tooling pass.

57 change(s):

- emitted text changed — `examples/big/popcount.oro browser`
- compiler output changed — `examples/big/popcount.oro browser`
- emitted text changed — `examples/big/popcount.oro go`
- compiler output changed — `examples/big/popcount.oro go`
- emitted text changed — `examples/big/popcount.oro java`
- compiler output changed — `examples/big/popcount.oro java`
- emitted text changed — `examples/big/stein.oro browser`
- compiler output changed — `examples/big/stein.oro browser`
- emitted text changed — `examples/big/stein.oro go`
- compiler output changed — `examples/big/stein.oro go`
- emitted text changed — `examples/big/stein.oro java`
- compiler output changed — `examples/big/stein.oro java`
- emitted text changed — `examples/callbacks/horner.oro browser`
- emitted text changed — `examples/callbacks/horner.oro go`
- emitted text changed — `examples/callbacks/horner.oro java`
- emitted text changed — `examples/case/calendar.oro browser`
- compiler output changed — `examples/case/calendar.oro browser`
- emitted text changed — `examples/case/calendar.oro go`
- compiler output changed — `examples/case/calendar.oro go`
- emitted text changed — `examples/case/calendar.oro java`
- compiler output changed — `examples/case/calendar.oro java`
- emitted text changed — `examples/logic/bsearch.oro browser`
- compiler output changed — `examples/logic/bsearch.oro browser`
- emitted text changed — `examples/logic/bsearch.oro go`
- compiler output changed — `examples/logic/bsearch.oro go`
- emitted text changed — `examples/logic/bsearch.oro java`
- compiler output changed — `examples/logic/bsearch.oro java`
- emitted text changed — `examples/logic/maximum.oro browser`
- compiler output changed — `examples/logic/maximum.oro browser`
- emitted text changed — `examples/logic/maximum.oro go`
- compiler output changed — `examples/logic/maximum.oro go`
- emitted text changed — `examples/logic/maximum.oro java`
- compiler output changed — `examples/logic/maximum.oro java`
- emitted text changed — `examples/num/ybc7289.oro browser`
- compiler output changed — `examples/num/ybc7289.oro browser`
- emitted text changed — `examples/num/ybc7289.oro go`
- compiler output changed — `examples/num/ybc7289.oro go`
- emitted text changed — `examples/num/ybc7289.oro java`
- compiler output changed — `examples/num/ybc7289.oro java`
- emitted text changed — `examples/num/ybc7289.oro windows`
- compiler output changed — `examples/num/ybc7289.oro windows`
- emitted text changed — `examples/table/magic.oro browser`
- compiler output changed — `examples/table/magic.oro browser`
- emitted text changed — `examples/table/magic.oro go`
- compiler output changed — `examples/table/magic.oro go`
- emitted text changed — `examples/table/magic.oro java`
- compiler output changed — `examples/table/magic.oro java`
- emitted text changed — `examples/table/magic.oro windows`
- compiler output changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/shoelace.oro browser`
- compiler output changed — `examples/table/shoelace.oro browser`
- emitted text changed — `examples/table/shoelace.oro go`
- compiler output changed — `examples/table/shoelace.oro go`
- emitted text changed — `examples/table/shoelace.oro java`
- compiler output changed — `examples/table/shoelace.oro java`
- emitted text changed — `examples/table/shoelace.oro windows`
- compiler output changed — `examples/table/shoelace.oro windows`

## 2026-12-08 — on c81980e3, with uncommitted changes

**Reason:** a constant of Q and a string of constants are their values while staging (numbers.md §4 restored in the evaluator, ratfold-2026-12-08): ybc7289 prints five constants on every target; utf8-widths' scalars made its input's

1103 runs: 744 emitted, 359 refused; 5285 of 5287 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling pass.

28 change(s):

- emitted text changed — `examples/num/ybc7289.oro browser`
- compiler output changed — `examples/num/ybc7289.oro browser`
- emitted text changed — `examples/num/ybc7289.oro go`
- compiler output changed — `examples/num/ybc7289.oro go`
- emitted text changed — `examples/num/ybc7289.oro java`
- compiler output changed — `examples/num/ybc7289.oro java`
- emitted text changed — `examples/num/ybc7289.oro windows`
- compiler output changed — `examples/num/ybc7289.oro windows`
- emitted text changed — `gauntlet/differential/cases/eq.oro go`
- emitted text changed — `gauntlet/differential/cases/eq.oro java`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro browser`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro go`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro java`
- emitted text changed — `gauntlet/differential/cases/lent-cell.oro windows`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro browser`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro go`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro java`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- compiler output changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro browser`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro browser`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro go`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro go`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro java`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro java`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro windows`

## 2026-12-08 — on 960618be, with uncommitted changes

**Reason:** Q of assessment-2026-12-08 on a quiet machine (calibration 703 ms): no compile slower, 86 faster, the median 0.73x; ADR 0217, ratfold and keyonce since the last table

1103 runs: 744 emitted, 359 refused; 5285 of 5287 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling skip.


1 compile(s) recorded FASTER, each confirmed by a pair:

- `examples/num/ybc7289.oro windows` 1531 → 406 ms, 0.47x; paired 1484 → 156 ms, 0.11x

10 compile-time entr(ies) corrected, each cleared by a pair:

- `examples/hash/crc32.oro go` 125 → 390 ms; paired 218 → 218 ms, 1.00x
- `examples/json/tree.oro go` 2046 → 4218 ms; paired 2312 → 2312 ms, 1.00x
- `examples/json/tree.oro java` 2062 → 4062 ms; paired 2140 → 2125 ms, 0.99x
- `examples/json/tree.oro windows` 2578 → 5968 ms; paired 2921 → 2859 ms, 0.98x
- `examples/logic/msort.oro java` 1187 → 1859 ms; paired 875 → 875 ms, 1.00x
- `examples/native/generic-win.oro windows` 125 → 2750 ms; paired 2031 → 1609 ms, 0.79x
- `examples/trp/dialogbytes.oro windows` 937 → 1578 ms; paired 625 → 625 ms, 1.00x
- `examples/trp/trp.oro windows` 6531 → 12453 ms; paired 5625 → 5109 ms, 0.91x
- `gauntlet/differential/cases/limb-subdiv.oro windows` 281 → 482 ms; paired 156 → 171 ms, 1.10x
- `gauntlet/differential/cases/u64-values.oro go` 125 → 375 ms; paired 140 → 140 ms, 1.00x

## 2026-12-08 — on 62e43c3c, with uncommitted changes

**Reason:** a map's probe reads its slot's cells plainly, proven at the stride the compiler passes: a realization staged at its static arguments (ir.InstanceAt) and llvm.sdiv/llvm.and stating their meaning by ensure (keystride-2026-12-08)

1103 runs: 744 emitted, 359 refused; 5285 of 5287 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling pass.

5 change(s):

- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`

## 2026-12-09 — on 05757286, with uncommitted changes

**Reason:** examples/browser/counter.oro moved to examples/page: a directory named for a target beside a program is its layer, and four programs in examples/ were refused for the browser since 11-30 (pagelayer-2026-12-09)

1103 runs: 744 emitted, 359 refused; 5285 of 5287 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling pass.

12 change(s):

- source removed — `examples/browser/counter.oro browser`
- source removed — `examples/browser/counter.oro go`
- source removed — `examples/browser/counter.oro java`
- source removed — `examples/browser/counter.oro windows`
- compiler output changed — `examples/dot.oro browser`
- compiler output changed — `examples/hello.oro browser`
- compiler output changed — `examples/modules.oro browser`
- new source — `examples/page/counter.oro browser`
- new source — `examples/page/counter.oro go`
- new source — `examples/page/counter.oro java`
- new source — `examples/page/counter.oro windows`
- compiler output changed — `examples/smooth.oro browser`

## 2026-12-10 — on bcc4621a, with uncommitted changes

**Reason:** a conjunct on a length reaches its arm (golibhkdf-2026-12-10): the new π takes value numbers and prints nothing, so words (go, windows), wordcount-win and trp on windows are renamed only, their lines equal as multisets once names and the outlined functions' hashes are normalized; gen_wordcount.ll regenerated, the same

1103 runs: 744 emitted, 359 refused; 5285 of 5287 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling pass.

9 change(s), 5 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text renamed (α) — `examples/lines/shape.oro go`
- emitted text changed — `examples/map/words.oro go`
- emitted text renamed (α) — `examples/map/words.oro java`
- emitted text renamed (α) — `examples/map/words.oro node`
- emitted text changed — `examples/map/words.oro windows`
- emitted text renamed (α) — `examples/native/wordcount-win.oro browser`
- emitted text renamed (α) — `examples/native/wordcount-win.oro java`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`

## 2026-12-10 — on e1fdf030, with uncommitted changes

**Reason:** the eval step reads each compile's proven functions from its text, the gate's recompile retired (compileonce-2026-12-10); an accept runs the emission step whatever the memo; test weights re-recorded after the rewrite

1103 runs: 744 emitted, 359 refused; 5285 of 5287 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling pass.


## 2026-12-10 — on 014a2ac4, with uncommitted changes

**Reason:** the count is a quotient, no more proven than counted: the representations add their terms' operations and a kept definition's nodes follow its instances, fnv and pe on windows counting 2 and 3 operations the difference hid, every one proven; windows32's baseline, unrun since 11-20, the evaluator's: its differential 113 of 113, none newly refused, pe newly emitted, 2692 of 2692 proven; its run time not measured, owed (owedsweep-2026-12-10)

1103 runs: 744 emitted, 359 refused; 5290 of 5292 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- compiler output changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`

## 2026-12-11 — on e4953711, with uncommitted changes

**Reason:** every refusal of the evaluator and the scope check says its line (lines-2026-12-11): the texts gain ', line N' after their subject; no outcome, emitted text, proof or count changed

1103 runs: 744 emitted, 359 refused; 5290 of 5292 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling pass.

280 change(s):

- compiler output changed — `examples/callbacks/allwindows.oro browser`
- compiler output changed — `examples/callbacks/allwindows.oro go`
- compiler output changed — `examples/callbacks/allwindows.oro java`
- compiler output changed — `examples/callbacks/caesar.oro browser`
- compiler output changed — `examples/callbacks/caesar.oro java`
- compiler output changed — `examples/callbacks/caesar.oro windows`
- compiler output changed — `examples/callbacks/dyck.oro go`
- compiler output changed — `examples/callbacks/dyck.oro java`
- compiler output changed — `examples/callbacks/dyck.oro windows`
- compiler output changed — `examples/callbacks/kadane.oro browser`
- compiler output changed — `examples/callbacks/kadane.oro go`
- compiler output changed — `examples/callbacks/kadane.oro windows`
- compiler output changed — `examples/callbacks/once.oro browser`
- compiler output changed — `examples/callbacks/once.oro go`
- compiler output changed — `examples/callbacks/once.oro java`
- compiler output changed — `examples/callbacks/prefix.oro browser`
- compiler output changed — `examples/callbacks/prefix.oro java`
- compiler output changed — `examples/callbacks/prefix.oro windows`
- compiler output changed — `examples/callbacks/quantifiers.oro go`
- compiler output changed — `examples/callbacks/quantifiers.oro java`
- compiler output changed — `examples/callbacks/quantifiers.oro windows`
- compiler output changed — `examples/callbacks/semilattice.oro browser`
- compiler output changed — `examples/callbacks/semilattice.oro go`
- compiler output changed — `examples/callbacks/semilattice.oro windows`
- compiler output changed — `examples/callbacks/visitor.oro browser`
- compiler output changed — `examples/callbacks/visitor.oro go`
- compiler output changed — `examples/callbacks/visitor.oro java`
- compiler output changed — `examples/dot.oro browser`
- compiler output changed — `examples/dot.oro go`
- compiler output changed — `examples/dot.oro java`
- compiler output changed — `examples/dot.oro windows`
- compiler output changed — `examples/errors/discard.oro browser`
- compiler output changed — `examples/errors/discard.oro go`
- compiler output changed — `examples/errors/discard.oro java`
- compiler output changed — `examples/errors/discard.oro windows`
- compiler output changed — `examples/errors/ignore.oro browser`
- compiler output changed — `examples/hash/crc32.oro browser`
- compiler output changed — `examples/hash/fnv.oro browser`
- compiler output changed — `examples/hello.oro browser`
- compiler output changed — `examples/hello.oro java`
- compiler output changed — `examples/hello.oro windows`
- compiler output changed — `examples/int/collatz.oro browser`
- compiler output changed — `examples/int/collatz.oro java`
- compiler output changed — `examples/int/collatz.oro windows`
- compiler output changed — `examples/int/digit-sum.oro browser`
- compiler output changed — `examples/int/digit-sum.oro java`
- compiler output changed — `examples/int/digit-sum.oro windows`
- compiler output changed — `examples/int/fib.oro browser`
- compiler output changed — `examples/int/fib.oro java`
- compiler output changed — `examples/int/fib.oro windows`
- compiler output changed — `examples/int/gcd.oro browser`
- compiler output changed — `examples/int/gcd.oro java`
- compiler output changed — `examples/int/gcd.oro windows`
- compiler output changed — `examples/int/power.oro browser`
- compiler output changed — `examples/int/power.oro java`
- compiler output changed — `examples/int/power.oro windows`
- compiler output changed — `examples/int/sum-range.oro browser`
- compiler output changed — `examples/int/sum-range.oro java`
- compiler output changed — `examples/int/sum-range.oro windows`
- compiler output changed — `examples/io/cmp.oro browser`
- compiler output changed — `examples/io/count.oro browser`
- compiler output changed — `examples/io/freq.oro browser`
- compiler output changed — `examples/io/jsonfmt.oro browser`
- compiler output changed — `examples/io/roundtrip.oro browser`
- compiler output changed — `examples/io/wc.oro browser`
- compiler output changed — `examples/kara/core.oro browser`
- compiler output changed — `examples/kara/core.oro java`
- compiler output changed — `examples/kara/core.oro windows`
- compiler output changed — `examples/lines/ages.oro browser`
- compiler output changed — `examples/lines/ages.oro java`
- compiler output changed — `examples/lines/ages.oro windows`
- compiler output changed — `examples/lines/lines.oro browser`
- compiler output changed — `examples/lines/lines.oro java`
- compiler output changed — `examples/lines/lines.oro windows`
- compiler output changed — `examples/lines/shape.oro browser`
- compiler output changed — `examples/lines/shape.oro java`
- compiler output changed — `examples/lines/shape.oro windows`
- compiler output changed — `examples/logic/segment.oro browser`
- compiler output changed — `examples/logic/segment.oro go`
- compiler output changed — `examples/logic/segment.oro java`
- compiler output changed — `examples/logic/windowtext.oro browser`
- compiler output changed — `examples/logic/windowtext.oro go`
- compiler output changed — `examples/logic/windowtext.oro java`
- compiler output changed — `examples/map/dynamic.oro browser`
- compiler output changed — `examples/map/dynamic.oro java`
- compiler output changed — `examples/map/dynamic.oro windows`
- compiler output changed — `examples/map/words.oro browser`
- compiler output changed — `examples/match/runs.oro browser`
- compiler output changed — `examples/match/runs.oro java`
- compiler output changed — `examples/match/runs.oro windows`
- compiler output changed — `examples/modules.oro browser`
- compiler output changed — `examples/modules.oro go`
- compiler output changed — `examples/modules.oro java`
- compiler output changed — `examples/modules.oro windows`
- compiler output changed — `examples/native/divmod-go.oro browser`
- compiler output changed — `examples/native/divmod-go.oro java`
- compiler output changed — `examples/native/divmod-go.oro windows`
- compiler output changed — `examples/native/divmod-java.oro browser`
- compiler output changed — `examples/native/divmod-java.oro go`
- compiler output changed — `examples/native/divmod-java.oro windows`
- compiler output changed — `examples/native/filter-go.oro browser`
- compiler output changed — `examples/native/filter-go.oro java`
- compiler output changed — `examples/native/filter-go.oro windows`
- compiler output changed — `examples/native/find-win.oro browser`
- compiler output changed — `examples/native/find-win.oro go`
- compiler output changed — `examples/native/find-win.oro java`
- compiler output changed — `examples/native/generic-go.oro browser`
- compiler output changed — `examples/native/generic-go.oro java`
- compiler output changed — `examples/native/generic-go.oro windows`
- compiler output changed — `examples/native/generic-java.oro browser`
- compiler output changed — `examples/native/generic-java.oro go`
- compiler output changed — `examples/native/generic-java.oro windows`
- compiler output changed — `examples/native/generic-js.oro go`
- compiler output changed — `examples/native/generic-js.oro java`
- compiler output changed — `examples/native/generic-js.oro windows`
- compiler output changed — `examples/native/header-win.oro browser`
- compiler output changed — `examples/native/header-win.oro go`
- compiler output changed — `examples/native/header-win.oro java`
- compiler output changed — `examples/native/hello-win.oro browser`
- compiler output changed — `examples/native/hello-win.oro go`
- compiler output changed — `examples/native/hello-win.oro java`
- compiler output changed — `examples/native/listview-win.oro browser`
- compiler output changed — `examples/native/listview-win.oro go`
- compiler output changed — `examples/native/listview-win.oro java`
- compiler output changed — `examples/native/report-go.oro browser`
- compiler output changed — `examples/native/report-go.oro java`
- compiler output changed — `examples/native/report-go.oro windows`
- compiler output changed — `examples/native/report-java.oro browser`
- compiler output changed — `examples/native/report-java.oro go`
- compiler output changed — `examples/native/report-java.oro windows`
- compiler output changed — `examples/native/report-js.oro go`
- compiler output changed — `examples/native/report-js.oro java`
- compiler output changed — `examples/native/report-js.oro windows`
- compiler output changed — `examples/native/save-win.oro browser`
- compiler output changed — `examples/native/save-win.oro go`
- compiler output changed — `examples/native/save-win.oro java`
- compiler output changed — `examples/native/shortcircuit-go.oro browser`
- compiler output changed — `examples/native/shortcircuit-go.oro java`
- compiler output changed — `examples/native/shortcircuit-go.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro browser`
- compiler output changed — `examples/native/shortcircuit-win.oro go`
- compiler output changed — `examples/native/shortcircuit-win.oro java`
- compiler output changed — `examples/native/sieve-java.oro browser`
- compiler output changed — `examples/native/sieve-java.oro go`
- compiler output changed — `examples/native/sieve-java.oro windows`
- compiler output changed — `examples/native/sieve-js.oro go`
- compiler output changed — `examples/native/sieve-js.oro java`
- compiler output changed — `examples/native/sieve-js.oro windows`
- compiler output changed — `examples/native/smooth-java.oro browser`
- compiler output changed — `examples/native/smooth-java.oro go`
- compiler output changed — `examples/native/smooth-java.oro windows`
- compiler output changed — `examples/native/smooth-js.oro go`
- compiler output changed — `examples/native/smooth-js.oro java`
- compiler output changed — `examples/native/smooth-js.oro windows`
- compiler output changed — `examples/native/status-win.oro browser`
- compiler output changed — `examples/native/status-win.oro go`
- compiler output changed — `examples/native/status-win.oro java`
- compiler output changed — `examples/native/tail-win.oro browser`
- compiler output changed — `examples/native/tail-win.oro go`
- compiler output changed — `examples/native/tail-win.oro java`
- compiler output changed — `examples/native/wndproc-win.oro browser`
- compiler output changed — `examples/native/wndproc-win.oro go`
- compiler output changed — `examples/native/wndproc-win.oro java`
- compiler output changed — `examples/native/wordcount-go.oro browser`
- compiler output changed — `examples/native/wordcount-go.oro java`
- compiler output changed — `examples/native/wordcount-go.oro windows`
- compiler output changed — `examples/native/wordcount-java.oro browser`
- compiler output changed — `examples/native/wordcount-java.oro go`
- compiler output changed — `examples/native/wordcount-java.oro windows`
- compiler output changed — `examples/native/wordcount-js.oro go`
- compiler output changed — `examples/native/wordcount-js.oro java`
- compiler output changed — `examples/native/wordcount-js.oro windows`
- compiler output changed — `examples/num/ledger.oro browser`
- compiler output changed — `examples/os/du.oro browser`
- compiler output changed — `examples/os/du.oro java`
- compiler output changed — `examples/os/du.oro windows`
- compiler output changed — `examples/os/ls.oro browser`
- compiler output changed — `examples/os/ls.oro java`
- compiler output changed — `examples/os/ls.oro windows`
- compiler output changed — `examples/os/tree.oro browser`
- compiler output changed — `examples/os/tree.oro java`
- compiler output changed — `examples/os/tree.oro windows`
- compiler output changed — `examples/os/wc-nested.oro browser`
- compiler output changed — `examples/os/wc-nested.oro java`
- compiler output changed — `examples/os/wc-nested.oro windows`
- compiler output changed — `examples/os/wc.oro browser`
- compiler output changed — `examples/os/wc.oro java`
- compiler output changed — `examples/os/wc.oro windows`
- compiler output changed — `examples/page/counter.oro go`
- compiler output changed — `examples/page/counter.oro java`
- compiler output changed — `examples/page/counter.oro windows`
- compiler output changed — `examples/pe/pe.oro browser`
- compiler output changed — `examples/smooth.oro browser`
- compiler output changed — `examples/smooth.oro go`
- compiler output changed — `examples/smooth.oro java`
- compiler output changed — `examples/smooth.oro windows`
- compiler output changed — `examples/sum/parse.oro browser`
- compiler output changed — `examples/sum/parse.oro java`
- compiler output changed — `examples/sum/parse.oro windows`
- compiler output changed — `examples/table/alloc.oro browser`
- compiler output changed — `examples/table/alloc.oro java`
- compiler output changed — `examples/table/alloc.oro windows`
- compiler output changed — `examples/table/dot.oro browser`
- compiler output changed — `examples/table/dot.oro java`
- compiler output changed — `examples/table/dot.oro windows`
- compiler output changed — `examples/table/sieve-win.oro browser`
- compiler output changed — `examples/table/sieve-win.oro go`
- compiler output changed — `examples/table/sieve-win.oro java`
- compiler output changed — `examples/table/sieve.oro browser`
- compiler output changed — `examples/table/sieve.oro java`
- compiler output changed — `examples/table/sieve.oro windows`
- compiler output changed — `examples/tally/tally.oro browser`
- compiler output changed — `examples/tally/tally.oro go`
- compiler output changed — `examples/tally/tally.oro java`
- compiler output changed — `examples/tally/tally.oro windows`
- compiler output changed — `examples/trp/dialogbytes.oro browser`
- compiler output changed — `examples/trp/dialogbytes.oro go`
- compiler output changed — `examples/trp/dialogbytes.oro java`
- compiler output changed — `examples/trp/dialogs.oro browser`
- compiler output changed — `examples/trp/dialogs.oro go`
- compiler output changed — `examples/trp/dialogs.oro java`
- compiler output changed — `examples/trp/document.oro browser`
- compiler output changed — `examples/trp/document.oro go`
- compiler output changed — `examples/trp/document.oro java`
- compiler output changed — `examples/trp/file.oro browser`
- compiler output changed — `examples/trp/file.oro go`
- compiler output changed — `examples/trp/file.oro java`
- compiler output changed — `examples/trp/find.oro browser`
- compiler output changed — `examples/trp/find.oro go`
- compiler output changed — `examples/trp/find.oro java`
- compiler output changed — `examples/trp/font.oro browser`
- compiler output changed — `examples/trp/font.oro go`
- compiler output changed — `examples/trp/font.oro java`
- compiler output changed — `examples/trp/goto.oro browser`
- compiler output changed — `examples/trp/goto.oro go`
- compiler output changed — `examples/trp/goto.oro java`
- compiler output changed — `examples/trp/menus.oro browser`
- compiler output changed — `examples/trp/menus.oro go`
- compiler output changed — `examples/trp/menus.oro java`
- compiler output changed — `examples/trp/printing.oro browser`
- compiler output changed — `examples/trp/printing.oro go`
- compiler output changed — `examples/trp/printing.oro java`
- compiler output changed — `examples/trp/status.oro browser`
- compiler output changed — `examples/trp/status.oro go`
- compiler output changed — `examples/trp/status.oro java`
- compiler output changed — `examples/trp/title.oro browser`
- compiler output changed — `examples/trp/title.oro go`
- compiler output changed — `examples/trp/title.oro java`
- compiler output changed — `examples/trp/trp.oro browser`
- compiler output changed — `examples/trp/trp.oro go`
- compiler output changed — `examples/trp/trp.oro java`
- compiler output changed — `examples/trp/window.oro browser`
- compiler output changed — `examples/trp/window.oro go`
- compiler output changed — `examples/trp/window.oro java`
- compiler output changed — `examples/u128/factorials.oro browser`
- compiler output changed — `examples/u128/factorials.oro java`
- compiler output changed — `examples/u128/factorials.oro windows`
- compiler output changed — `gauntlet/differential/cases/read-loop.oro browser`
- compiler output changed — `gauntlet/differential/cases/text-of.oro browser`
- compiler output changed — `gauntlet/differential/cases/u128-fact.oro browser`
- compiler output changed — `gauntlet/differential/cases/u128-fact.oro java`
- compiler output changed — `gauntlet/differential/cases/u128-fact.oro windows`
- compiler output changed — `gauntlet/differential/cases/u128-ops.oro browser`
- compiler output changed — `gauntlet/differential/cases/u128-ops.oro java`
- compiler output changed — `gauntlet/differential/cases/u128-ops.oro windows`
- compiler output changed — `lib/num/u128.oro browser`
- compiler output changed — `lib/num/u128.oro java`
- compiler output changed — `lib/num/u128.oro windows`
- compiler output changed — `lib/num/vec.oro browser`
- compiler output changed — `lib/num/vec.oro go`
- compiler output changed — `lib/num/vec.oro java`
- compiler output changed — `lib/num/vec.oro windows`
- compiler output changed — `lib/os.oro browser`
- compiler output changed — `lib/rt/i686.oro browser`
- compiler output changed — `lib/rt/i686.oro go`
- compiler output changed — `lib/rt/i686.oro java`
- compiler output changed — `lib/rt/i686.oro windows`
- compiler output changed — `lib/win/print.oro browser`
- compiler output changed — `lib/win/print.oro go`
- compiler output changed — `lib/win/print.oro java`

## 2026-12-11 — on 655c752a, with uncommitted changes

**Reason:** judged on a quiet machine at four at once, the store off: the median 0.47x, none slower (3 suspects cleared paired at 1.00-1.11x), 116 faster; the table moved to the tree of 655c752a

1103 runs: 744 emitted, 359 refused; 5290 of 5292 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling skip.


1 compile-time entr(ies) corrected, each cleared by a pair:

- `examples/trp/goto.oro windows` 78 → 386 ms; paired 312 → 328 ms, 1.05x

## 2026-12-11 — on 655c752a, with uncommitted changes

**Reason:** the table re-recorded on a quiet machine at four at once, the store off: the median 0.47x, none slower, 116 faster (timing-2026-12-11)

1103 runs: 744 emitted, 359 refused; 5290 of 5292 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling skip.


1 compile(s) accepted SLOWER — compile time 0.48x the baseline (median of 177 compiles over 300 ms); the calibration 734 ms on one P-core; a second sweep kept 1 of 15 suspect(s); not paired against the baseline's binary: gauntlet/check/compiletime.txt has uncommitted changes, so no commit holds its compiler; 111 compile(s) read FASTER than the baseline — -accept records those a pair confirms, so a regression back to the old time is caught; the step's phases: sweep 1m14s, second sweep 1m14s, 1 pair(s), at most 3 rounds, 0s; a faster compile is recorded only when a pair confirms it, and none was made; not paired against the baseline's binary: gauntlet/check/compiletime.txt has uncommitted changes, so no commit holds its compiler:

- `gauntlet/differential/cases/utf8-widths.oro go` 93 → 343 ms, 3.70x

## 2026-12-11 — on 490d90b3, with uncommitted changes

**Reason:** the JVM's print and Getenv over its checked declarations (ADR 0221, jvmhand-2026-12-11): utf8_encode, PrintStream.write and flush, System.getenv's Option, where a template applied a lambda; 34 JVM texts, outputs identical, 0.98x on 400,000 prints

1103 runs: 744 emitted, 359 refused; 5290 of 5292 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling pass.

34 change(s):

- emitted text changed — `examples/big/popcount.oro java`
- emitted text changed — `examples/big/stein.oro java`
- emitted text changed — `examples/callbacks/csort.oro java`
- emitted text changed — `examples/callbacks/horner.oro java`
- emitted text changed — `examples/callbacks/kadane.oro java`
- emitted text changed — `examples/callbacks/semilattice.oro java`
- emitted text changed — `examples/case/calendar.oro java`
- emitted text changed — `examples/hash/crc32.oro java`
- emitted text changed — `examples/hash/fnv.oro java`
- emitted text changed — `examples/io/cmp.oro java`
- emitted text changed — `examples/io/count.oro java`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/logic/bsearch.oro java`
- emitted text changed — `examples/logic/leap.oro java`
- emitted text changed — `examples/logic/maximum.oro java`
- emitted text changed — `examples/logic/merge.oro java`
- emitted text changed — `examples/logic/midpoint.oro java`
- emitted text changed — `examples/logic/msort.oro java`
- emitted text changed — `examples/logic/sorted.oro java`
- emitted text changed — `examples/map/collatz.oro java`
- emitted text changed — `examples/map/twosum.oro java`
- emitted text changed — `examples/map/words.oro java`
- emitted text changed — `examples/num/closest.oro java`
- emitted text changed — `examples/num/heron.oro java`
- emitted text changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ybc7289.oro java`
- emitted text changed — `examples/pe/pe.oro java`
- emitted text changed — `examples/table/idot.oro java`
- emitted text changed — `examples/table/magic.oro java`
- emitted text changed — `examples/table/pascal.oro java`
- emitted text changed — `examples/table/shoelace.oro java`

## 2026-12-11 — on a86eeca0, with uncommitted changes

**Reason:** a throwing call run by its target (ADR 0222, jvmthrows-2026-12-11): the JVM's ReadFile and WriteFile over Path.of and Files, each call in the target's one repr throws; 11 JVM texts, outcomes and notes identical, 3,000 reads no slower

1103 runs: 744 emitted, 359 refused; 5290 of 5292 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling pass.

11 change(s):

- emitted text changed — `examples/errors/ignore.oro java`
- emitted text changed — `examples/hash/crc32.oro java`
- emitted text changed — `examples/hash/fnv.oro java`
- emitted text changed — `examples/io/count.oro java`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/roundtrip.oro java`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/map/words.oro java`
- emitted text changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/pe/pe.oro java`

## 2026-12-11 — on a721d767, with uncommitted changes

**Reason:** lib/io's JavaScript print over the target's js/console.log (ADR 0221; jsconsole-2026-12-11), with chapter 20 §20.1's rewrite (book c5ac11b9): 3 node texts alpha-renamed, one more value bound; the browser's io.print refusals unchanged once the unbound-module hint reads the target's definitions (a false hint found and fixed)

1103 runs: 744 emitted, 359 refused; 5290 of 5292 integer operations bounded, 1212 of 1296 loops proven. compiler pass, differential pass, tooling pass.

3 change(s), 3 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text renamed (α) — `examples/io/freq.oro node`
- emitted text renamed (α) — `examples/io/jsonfmt.oro node`
- emitted text renamed (α) — `examples/map/words.oro node`

## 2026-12-11 — on cd903fc0, with uncommitted changes

**Reason:** the node target archived (ADR 0223, hamza 2026-12-11): its 15 compiles beside the browser leave the baseline, every other target's outcome unchanged

1080 runs: 729 emitted, 351 refused; 4955 of 4957 integer operations bounded, 1166 of 1246 loops proven. compiler pass, differential pass, tooling pass.

23 change(s):

- source removed — `examples/errors/ignore.oro node`
- source removed — `examples/hash/crc32.oro node`
- source removed — `examples/hash/fnv.oro node`
- source removed — `examples/io/cmp.oro node`
- source removed — `examples/io/count.oro node`
- source removed — `examples/io/freq.oro node`
- source removed — `examples/io/jsonfmt.oro node`
- source removed — `examples/io/roundtrip.oro node`
- source removed — `examples/io/wc.oro node`
- source removed — `examples/map/words.oro node`
- source removed — `examples/num/ledger.oro node`
- source removed — `examples/pe/pe.oro node`
- source removed — `gauntlet/differential/cases/read-loop.oro node`
- source removed — `gauntlet/differential/cases/text-of.oro node`
- source removed — `lib/io/node.oro browser`
- source removed — `lib/io/node.oro go`
- source removed — `lib/io/node.oro java`
- source removed — `lib/io/node.oro windows`
- source removed — `lib/os.oro node`
- source removed — `lib/os/node.oro browser`
- source removed — `lib/os/node.oro go`
- source removed — `lib/os/node.oro java`
- source removed — `lib/os/node.oro windows`

## 2026-12-11 — on 31ab6ac5, with uncommitted changes

**Reason:** a new differential case, bits-arm: and, or, exclusive or and a fused product inside a conditional's arm, past 32 bits (exprform-2026-12-12, a wrong answer on JavaScript); no existing compile changes

1084 runs: 733 emitted, 351 refused; 4992 of 4994 integer operations bounded, 1166 of 1246 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/bits-arm.oro browser`
- new source — `gauntlet/differential/cases/bits-arm.oro go`
- new source — `gauntlet/differential/cases/bits-arm.oro java`
- new source — `gauntlet/differential/cases/bits-arm.oro windows`

## 2026-12-12 — on c6e66f4f, with uncommitted changes

**Reason:** the report of what is held exactly names shifts and bit operations too, popcount's and stein's 9 compiles (randombits-2026-12-12): each was held so before and not named; no emitted text changes

1084 runs: 733 emitted, 351 refused; 4992 of 4994 integer operations bounded, 1166 of 1246 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- compiler output changed — `examples/big/popcount.oro browser`
- compiler output changed — `examples/big/popcount.oro go`
- compiler output changed — `examples/big/popcount.oro java`
- compiler output changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/stein.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro go`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro java`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro windows`

## 2026-12-12 — on 6e4d4083, with uncommitted changes

**Reason:** two new differential cases, strpat (a case on a string) and mod64 (a remainder by 2^64 of a quotient); windows' codecs and pe shorter by 85 lines each, a helper at a constant width folded where its constant was compared with a constant at run time (specj-2026-12-12): correct and no slower, instructions gone; a variant named as its program spells it in a refusal

1092 runs: 741 emitted, 351 refused; 5034 of 5036 integer operations bounded, 1178 of 1258 loops proven. compiler pass, differential pass, tooling pass.

12 change(s):

- emitted text changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows`
- new source — `gauntlet/differential/cases/mod64.oro browser`
- new source — `gauntlet/differential/cases/mod64.oro go`
- new source — `gauntlet/differential/cases/mod64.oro java`
- new source — `gauntlet/differential/cases/mod64.oro windows`
- new source — `gauntlet/differential/cases/strpat.oro browser`
- new source — `gauntlet/differential/cases/strpat.oro go`
- new source — `gauntlet/differential/cases/strpat.oro java`
- new source — `gauntlet/differential/cases/strpat.oro windows`

## 2026-12-12 — on 1a18f537, with uncommitted changes

**Reason:** one new differential case, tagname: a tag and a variable of its spelling, and a variant in a variant, one answer on four targets (ADR 0227, sumclaims-2026-12-12); every existing file byte-identical

1096 runs: 745 emitted, 351 refused; 5034 of 5036 integer operations bounded, 1178 of 1258 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/tagname.oro browser`
- new source — `gauntlet/differential/cases/tagname.oro go`
- new source — `gauntlet/differential/cases/tagname.oro java`
- new source — `gauntlet/differential/cases/tagname.oro windows`

## 2026-12-12 — on cc1540b1, with uncommitted changes

**Reason:** examples/table/sudoku.oro joins the corpus on four targets (ADR 0228); no existing program changed

1100 runs: 749 emitted, 351 refused; 5191 of 5193 integer operations bounded, 1198 of 1278 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/table/sudoku.oro browser`
- new source — `examples/table/sudoku.oro go`
- new source — `examples/table/sudoku.oro java`
- new source — `examples/table/sudoku.oro windows`

## 2026-12-12 — on ce5bcdc5, with uncommitted changes

**Reason:** examples/table/sudoku.oro lays its answer out as a grid and checks it, and the case nested-rows joins (a table of tables read at its rows' width); no other program changed

1104 runs: 753 emitted, 351 refused; 5239 of 5241 integer operations bounded, 1202 of 1282 loops proven. compiler pass, differential pass, tooling pass.

12 change(s):

- emitted text changed — `examples/table/sudoku.oro browser`
- compiler output changed — `examples/table/sudoku.oro browser`
- emitted text changed — `examples/table/sudoku.oro go`
- compiler output changed — `examples/table/sudoku.oro go`
- emitted text changed — `examples/table/sudoku.oro java`
- compiler output changed — `examples/table/sudoku.oro java`
- emitted text changed — `examples/table/sudoku.oro windows`
- compiler output changed — `examples/table/sudoku.oro windows`
- new source — `gauntlet/differential/cases/nested-rows.oro browser`
- new source — `gauntlet/differential/cases/nested-rows.oro go`
- new source — `gauntlet/differential/cases/nested-rows.oro java`
- new source — `gauntlet/differential/cases/nested-rows.oro windows`

## 2026-12-12 — on a3ae4229, with uncommitted changes

**Reason:** examples/num/cash.oro joins the corpus on four targets (ADR 0229); no existing program changed

1108 runs: 757 emitted, 351 refused; 5364 of 5366 integer operations bounded, 1232 of 1312 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/num/cash.oro browser`
- new source — `examples/num/cash.oro go`
- new source — `examples/num/cash.oro java`
- new source — `examples/num/cash.oro windows`

## 2026-12-12 — on 4db7df27, with uncommitted changes

**Reason:** examples/logic/sum.oro and horner.oro join the corpus on four targets (ADR 0230); no existing program changed

1116 runs: 765 emitted, 351 refused; 5456 of 5458 integer operations bounded, 1252 of 1332 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- new source — `examples/logic/horner.oro browser`
- new source — `examples/logic/horner.oro go`
- new source — `examples/logic/horner.oro java`
- new source — `examples/logic/horner.oro windows`
- new source — `examples/logic/sum.oro browser`
- new source — `examples/logic/sum.oro go`
- new source — `examples/logic/sum.oro java`
- new source — `examples/logic/sum.oro windows`

## 2026-12-12 — on 120fcc9d, with uncommitted changes

**Reason:** sort.by promises its result in order and asks that its comparator be one (ADR 0231): freq, words, msort, the orders, and lookup.oro new; go, java and browser texts the same or a renaming, windows' sort one function where it was three and without the proof's tables

1120 runs: 769 emitted, 351 refused; 5548 of 5550 integer operations bounded, 1255 of 1347 loops proven. compiler pass, differential pass, tooling pass.

25 change(s), 7 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text renamed (α) — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro go`
- emitted text renamed (α) — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- new source — `examples/logic/lookup.oro browser`
- new source — `examples/logic/lookup.oro go`
- new source — `examples/logic/lookup.oro java`
- new source — `examples/logic/lookup.oro windows`
- compiler output changed — `examples/logic/msort.oro browser`
- compiler output changed — `examples/logic/msort.oro go`
- compiler output changed — `examples/logic/msort.oro java`
- emitted text changed — `examples/logic/msort.oro windows`
- compiler output changed — `examples/logic/msort.oro windows`
- emitted text renamed (α) — `examples/map/words.oro go`
- compiler output changed — `examples/map/words.oro go`
- emitted text renamed (α) — `examples/map/words.oro java`
- compiler output changed — `examples/map/words.oro java`
- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/lexorder.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/lexorder.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/lexorder.oro java`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`

## 2026-12-12 — on 276ce95e, with uncommitted changes

**Reason:** examples/table/certified.oro joins the corpus, refused without -checked and run with it (ADR 0232); no existing program changed

1124 runs: 769 emitted, 355 refused; 5548 of 5550 integer operations bounded, 1255 of 1347 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/table/certified.oro browser`
- new source — `examples/table/certified.oro go`
- new source — `examples/table/certified.oro java`
- new source — `examples/table/certified.oro windows`

## 2026-12-12 — on 0ab97648, with uncommitted changes

**Reason:** the differential cases eq and table-eq compile: a case named eq.oro was read as the compiler's own module eq, and the baseline had the refusals (ownlib-2026-12-12); no program that compiled changed

1124 runs: 774 emitted, 350 refused; 5595 of 5597 integer operations bounded, 1281 of 1381 loops proven. compiler pass, differential pass, tooling pass.

6 change(s):

- now emits — `gauntlet/differential/cases/eq.oro browser`
- now emits — `gauntlet/differential/cases/eq.oro windows`
- now emits — `gauntlet/differential/cases/table-eq.oro browser`
- now emits — `gauntlet/differential/cases/table-eq.oro go`
- now emits — `gauntlet/differential/cases/table-eq.oro java`
- compiler output changed — `gauntlet/differential/cases/table-eq.oro windows`

## 2026-12-12 — on c457b9e2, with uncommitted changes

**Reason:** Array(Int) on windows is the integers (ADR 0189 item 6): examples/big/partitions.oro joins, pascal and table-eq compile there, and a constant beside a large integer is read-only data, a choice among borrows a borrow

1128 runs: 780 emitted, 348 refused; 5735 of 5737 integer operations bounded, 1317 of 1421 loops proven. compiler pass, differential pass, tooling pass.

18 change(s):

- new source — `examples/big/partitions.oro browser`
- new source — `examples/big/partitions.oro go`
- new source — `examples/big/partitions.oro java`
- new source — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- compiler output changed — `examples/logic/horner.oro windows`
- now emits — `examples/table/pascal.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- compiler output changed — `gauntlet/differential/cases/mod64.oro windows`
- now emits — `gauntlet/differential/cases/table-eq.oro windows`

## 2026-12-13 — on e3582372, with uncommitted changes

**Reason:** examples/logic/anagram.oro joins: sort.by promises its table's own elements (ADR 0233); a body proven already reads the literal it is given and not the table its claims made of it, so examples/logic/horner.oro's is computed while compiling (121) and examples/logic/sum.oro names its table in its loop, as freq does; every other program byte-identical

1132 runs: 784 emitted, 348 refused; 5796 of 5798 integer operations bounded, 1329 of 1441 loops proven. compiler pass, differential pass, tooling pass.

13 change(s):

- new source — `examples/logic/anagram.oro browser`
- new source — `examples/logic/anagram.oro go`
- new source — `examples/logic/anagram.oro java`
- new source — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/horner.oro browser`
- compiler output changed — `examples/logic/horner.oro browser`
- emitted text changed — `examples/logic/horner.oro go`
- compiler output changed — `examples/logic/horner.oro go`
- emitted text changed — `examples/logic/horner.oro java`
- compiler output changed — `examples/logic/horner.oro java`
- emitted text changed — `examples/logic/sum.oro browser`
- emitted text changed — `examples/logic/sum.oro go`
- emitted text changed — `examples/logic/sum.oro java`

## 2026-12-13 — on 8f5b8023, with uncommitted changes

**Reason:** ADR 0234: a name a test gives is held by what the test shows, a map is read at any key, and on windows a text is released where it dies, so every windows program that prints changes; a table is asked for and given back at one width; off windows only u128, hailstone and inz

1136 runs: 800 emitted, 336 refused; 5509 of 5511 integer operations bounded, 1225 of 1335 loops proven. compiler pass, differential pass, tooling pass.

143 change(s):

- emitted text changed — `examples/big/partitions.oro windows`
- compiler output changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- compiler output changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- compiler output changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- compiler output changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- compiler output changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- compiler output changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- compiler output changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- compiler output changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- compiler output changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- compiler output changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- compiler output changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/lookup.oro windows`
- compiler output changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- compiler output changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- compiler output changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- compiler output changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/msort.oro windows`
- compiler output changed — `examples/logic/msort.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- compiler output changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- compiler output changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro windows`
- compiler output changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- compiler output changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- compiler output changed — `examples/map/collatz.oro windows`
- new source — `examples/map/hailstone.oro browser`
- new source — `examples/map/hailstone.oro go`
- new source — `examples/map/hailstone.oro java`
- new source — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- compiler output changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- compiler output changed — `examples/native/header-win.oro windows`
- compiler output changed — `examples/native/hello-win.oro browser`
- compiler output changed — `examples/native/hello-win.oro go`
- compiler output changed — `examples/native/hello-win.oro java`
- emitted text changed — `examples/native/listview-win.oro windows`
- compiler output changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- compiler output changed — `examples/native/save-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro browser`
- compiler output changed — `examples/native/shortcircuit-win.oro go`
- compiler output changed — `examples/native/shortcircuit-win.oro java`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- compiler output changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- compiler output changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/closest.oro windows`
- compiler output changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- compiler output changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- compiler output changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- compiler output changed — `examples/table/shoelace.oro windows`
- compiler output changed — `examples/table/sieve-win.oro browser`
- compiler output changed — `examples/table/sieve-win.oro go`
- compiler output changed — `examples/table/sieve-win.oro java`
- emitted text changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- emitted text changed — `examples/trp/dialogbytes.oro windows`
- compiler output changed — `examples/trp/dialogbytes.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- emitted text changed — `examples/u128/factorials.oro go`
- compiler output changed — `examples/u128/factorials.oro go`
- source removed — `examples/u128/inz.oro browser`
- source removed — `examples/u128/inz.oro go`
- source removed — `examples/u128/inz.oro java`
- source removed — `examples/u128/inz.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- now emits — `gauntlet/differential/cases/u128-fact.oro browser`
- now emits — `gauntlet/differential/cases/u128-fact.oro java`
- now emits — `gauntlet/differential/cases/u128-fact.oro windows`
- now emits — `gauntlet/differential/cases/u128-ops.oro browser`
- now emits — `gauntlet/differential/cases/u128-ops.oro java`
- now emits — `gauntlet/differential/cases/u128-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- new source — `lib/num/text.oro browser`
- new source — `lib/num/text.oro go`
- new source — `lib/num/text.oro java`
- new source — `lib/num/text.oro windows`
- now emits — `lib/num/u128.oro browser`
- emitted text changed — `lib/num/u128.oro go`
- compiler output changed — `lib/num/u128.oro go`
- now emits — `lib/num/u128.oro java`
- now emits — `lib/num/u128.oro windows`
- compiler output changed — `lib/win/print.oro browser`
- compiler output changed — `lib/win/print.oro go`
- compiler output changed — `lib/win/print.oro java`

## 2026-12-13 — on 38f44362, with uncommitted changes

**Reason:** the median 0.62x; what is slower compiles where it was refused (pascal, table-eq, eq and u128 on windows) or proves sort.by's promise once (ADR 0231, 0233: lib/sort, sort-by, words), or, msort, its own sort's, proven at unknowns and then stored (ADR 0231 item 5), 0.70 to 1.12 s the first time and 0.15 after; each stored once a machine and 0.15-2.6 s after; timing-2026-12-13

1136 runs: 800 emitted, 336 refused; 5509 of 5511 integer operations bounded, 1225 of 1335 loops proven. compiler pass, differential pass, tooling skip.


17 compile(s) accepted SLOWER — compile time 0.64x the baseline (median of 233 compiles over 300 ms); the calibration 718 ms on one P-core; a second sweep kept 20 of 29 suspect(s); paired serially, each against the compiler its number is of (120fcc9 for 1, 1a18f53 for 1, 1c0df52 for 2, 912a682 for 1, b192f9d for 1, b2aba38 for 1, bfe8291 for 1, c2b33a0 for 4, d021c33 for 5, e358237 for 1, e867b62 for 2) on logical processor 7, 17 confirmed, examples/big/partitions.oro windows cleared at 0.99x paired, examples/logic/horner.oro windows cleared at 1.08x paired, gauntlet/differential/cases/mod64.oro windows cleared at 1.04x paired; 101 compile(s) read FASTER than the baseline — -accept records those a pair confirms, so a regression back to the old time is caught; the step's phases: sweep 2m28s, second sweep 2m27s, gen of 120fcc9 extracted and built 5s, gen of 1a18f53 extracted and built 4s, gen of 1c0df52 extracted and built 4s, gen of 912a682 extracted and built 3s, gen of b192f9d extracted and built 4s, gen of b2aba38 extracted and built 3s, gen of bfe8291 extracted and built 4s, gen of c2b33a0 extracted and built 4s, gen of d021c33 extracted and built 3s, gen of e358237 extracted and built 5s, gen of e867b62 extracted and built 5s, 20 pair(s), at most 3 rounds, 10m14s; of 101 faster compile(s), 36 confirmed against the baseline's binary (1c0df52 for 2, 31ef6c0 for 1, aa9db90 for 2, ae4f4d5 for 10, b192f9d for 3, b2aba38 for 16, cf722a2 for 1, e00f840 for 3), examples/io/cmp.oro go not faster at 0.70x paired, examples/map/collatz.oro go not faster at 0.52x paired:

- `examples/logic/msort.oro browser` 1578 → 2796 ms, 1.77x; paired 890 → 1687 ms, 1.89x
- `examples/logic/msort.oro windows` 2328 → 3515 ms, 1.51x; paired 1281 → 2046 ms, 1.60x
- `examples/map/words.oro go` 906 → 8453 ms, 9.33x; paired 437 → 5828 ms, 13.32x
- `examples/map/words.oro java` 671 → 9468 ms, 14.11x; paired 281 → 5734 ms, 20.39x
- `examples/map/words.oro windows` 9390 → 18625 ms, 1.98x; paired 4125 → 11218 ms, 2.72x
- `examples/table/pascal.oro windows` 515 → 34437 ms, 66.87x; paired 218 → 21156 ms, 96.71x
- `gauntlet/differential/cases/eq.oro windows` 281 → 1000 ms, 3.56x; paired 203 → 640 ms, 3.15x
- `gauntlet/differential/cases/sort-by.oro go` 375 → 7703 ms, 20.54x; paired 156 → 5546 ms, 35.50x
- `gauntlet/differential/cases/sort-by.oro browser` 109 → 11843 ms, 108.66x; paired 46 → 7437 ms, 158.67x
- `gauntlet/differential/cases/sort-by.oro java` 93 → 8718 ms, 93.75x; paired 31 → 5515 ms, 176.50x
- `gauntlet/differential/cases/sort-by.oro windows` 234 → 11765 ms, 50.28x; paired 78 → 7578 ms, 97.00x
- `gauntlet/differential/cases/table-eq.oro windows` 156 → 875 ms, 5.61x; paired 78 → 437 ms, 5.60x
- `lib/num/u128.oro windows` 93 → 31640 ms, 340.22x; paired 46 → 22718 ms, 484.67x
- `lib/sort.oro go` 171 → 8078 ms, 47.24x; paired 62 → 5468 ms, 87.50x
- `lib/sort.oro browser` 125 → 11453 ms, 91.62x; paired 31 → 7453 ms, 238.50x
- `lib/sort.oro java` 78 → 7953 ms, 101.96x; paired 31 → 5484 ms, 175.50x
- `lib/sort.oro windows` 109 → 9921 ms, 91.03x; paired 62 → 7578 ms, 121.25x

36 compile(s) recorded FASTER, each confirmed by a pair:

- `examples/big/render.oro windows` 2421 → 171 ms, 0.11x; paired 1015 → 93 ms, 0.09x
- `examples/big/stein.oro windows` 131234 → 49531 ms, 0.59x; paired 47390 → 30750 ms, 0.65x
- `examples/callbacks/csort.oro windows` 2500 → 765 ms, 0.64x; paired 921 → 453 ms, 0.49x
- `examples/errors/discard.oro windows` 903 → 234 ms, 0.46x; paired 453 → 109 ms, 0.24x
- `examples/io/count.oro windows` 8978 → 2078 ms, 0.38x; paired 4515 → 1156 ms, 0.26x
- `examples/io/freq.oro windows` 92796 → 33968 ms, 0.62x; paired 32875 → 21812 ms, 0.66x
- `examples/io/jsonfmt.oro windows` 10759 → 3765 ms, 0.61x; paired 5671 → 2203 ms, 0.39x
- `examples/json/tokenize.oro java` 1656 → 484 ms, 0.45x; paired 687 → 265 ms, 0.39x
- `examples/logic/bsearch.oro go` 3859 → 234 ms, 0.09x; paired 1656 → 156 ms, 0.09x
- `examples/logic/bsearch.oro browser` 1203 → 78 ms, 0.12x; paired 546 → 31 ms, 0.06x
- `examples/logic/bsearch.oro java` 3218 → 62 ms, 0.04x; paired 1468 → 46 ms, 0.03x
- `examples/logic/bsearch.oro windows` 2765 → 281 ms, 0.25x; paired 1312 → 234 ms, 0.18x
- `examples/logic/merge.oro go` 18828 → 265 ms, 0.04x; paired 8531 → 250 ms, 0.03x
- `examples/logic/merge.oro browser` 18515 → 187 ms, 0.02x; paired 8515 → 125 ms, 0.01x
- `examples/logic/merge.oro java` 18531 → 203 ms, 0.02x; paired 8390 → 140 ms, 0.02x
- `examples/logic/merge.oro windows` 37203 → 625 ms, 0.03x; paired 15937 → 343 ms, 0.02x
- `examples/map/collatz.oro java` 703 → 125 ms, 0.31x; paired 359 → 78 ms, 0.22x
- `examples/num/ledger.oro go` 1890 → 625 ms, 0.60x; paired 796 → 390 ms, 0.49x
- `examples/num/ledger.oro windows` 37472 → 5375 ms, 0.23x; paired 19218 → 2812 ms, 0.15x
- `examples/num/ybc7289.oro go` 1062 → 234 ms, 0.34x; paired 593 → 140 ms, 0.24x
- `examples/num/ybc7289.oro browser` 593 → 109 ms, 0.33x; paired 343 → 31 ms, 0.09x
- `examples/num/ybc7289.oro java` 656 → 62 ms, 0.19x; paired 375 → 46 ms, 0.12x
- `examples/os/wc-nested.oro go` 8687 → 953 ms, 0.25x; paired 3328 → 578 ms, 0.17x
- `examples/pe/pe.oro go` 4125 → 1046 ms, 0.53x; paired 1656 → 453 ms, 0.27x
- `examples/pe/pe.oro java` 2953 → 546 ms, 0.33x; paired 1250 → 343 ms, 0.28x
- `examples/table/magic.oro windows` 1328 → 296 ms, 0.46x; paired 546 → 218 ms, 0.40x
- `examples/tally/tally.oro windows` 1820 → 156 ms, 0.23x; paired 1203 → 93 ms, 0.08x
- `gauntlet/differential/cases/big-bits.oro windows` 51298 → 3000 ms, 0.11x; paired 28015 → 1703 ms, 0.06x
- `gauntlet/differential/cases/big-popcount.oro windows` 45515 → 13671 ms, 0.48x; paired 16390 → 7875 ms, 0.48x
- `gauntlet/differential/cases/big-stein.oro windows` 63273 → 17687 ms, 0.47x; paired 25062 → 10812 ms, 0.43x
- `gauntlet/differential/cases/loopcarry.oro go` 1384 → 187 ms, 0.25x; paired 1046 → 156 ms, 0.15x
- `gauntlet/differential/cases/loopcarry.oro browser` 1505 → 62 ms, 0.06x; paired 750 → 46 ms, 0.06x
- `gauntlet/differential/cases/loopcarry.oro java` 1556 → 140 ms, 0.20x; paired 906 → 46 ms, 0.05x
- `gauntlet/differential/cases/loopcarry.oro windows` 1613 → 125 ms, 0.14x; paired 1000 → 78 ms, 0.08x
- `gauntlet/differential/cases/pow-big.oro windows` 33203 → 2281 ms, 0.13x; paired 14265 → 1156 ms, 0.08x
- `lib/os.oro windows` 691 → 203 ms, 0.53x; paired 484 → 140 ms, 0.29x

3 compile-time entr(ies) corrected, each cleared by a pair:

- `examples/big/partitions.oro windows` 5406 → 36218 ms; paired 22140 → 21828 ms, 0.99x
- `examples/logic/horner.oro windows` 4609 → 35978 ms; paired 21359 → 23171 ms, 1.08x
- `gauntlet/differential/cases/mod64.oro windows` 1812 → 11645 ms; paired 6500 → 6750 ms, 1.04x

## 2026-12-13 — on a131bf4f, with uncommitted changes

**Reason:** ADR 0235: a constant's numeral is a constant, so every constant printed is its text; num.decimal and num.sexagesimal are written over int.decimal (ledger, cash); a read of a literal table at a known index is that entry, so a narrower range; lib/int in, lib/num/text out; int-decimal a new case

1140 runs: 804 emitted, 336 refused; 5641 of 5643 integer operations bounded, 1270 of 1380 loops proven. compiler pass, differential pass, tooling pass.

61 change(s):

- emitted text changed — `examples/big/popcount.oro browser`
- emitted text changed — `examples/big/popcount.oro go`
- emitted text changed — `examples/big/popcount.oro java`
- emitted text changed — `examples/big/stein.oro browser`
- emitted text changed — `examples/big/stein.oro go`
- emitted text changed — `examples/big/stein.oro java`
- emitted text changed — `examples/callbacks/horner.oro browser`
- emitted text changed — `examples/callbacks/horner.oro go`
- emitted text changed — `examples/callbacks/horner.oro java`
- emitted text changed — `examples/case/calendar.oro browser`
- emitted text changed — `examples/case/calendar.oro go`
- emitted text changed — `examples/case/calendar.oro java`
- emitted text changed — `examples/logic/bsearch.oro browser`
- emitted text changed — `examples/logic/bsearch.oro go`
- emitted text changed — `examples/logic/bsearch.oro java`
- emitted text changed — `examples/logic/horner.oro browser`
- emitted text changed — `examples/logic/horner.oro go`
- emitted text changed — `examples/logic/horner.oro java`
- emitted text changed — `examples/logic/leap.oro browser`
- emitted text changed — `examples/logic/leap.oro go`
- emitted text changed — `examples/logic/leap.oro java`
- emitted text changed — `examples/logic/maximum.oro browser`
- emitted text changed — `examples/logic/maximum.oro go`
- emitted text changed — `examples/logic/maximum.oro java`
- emitted text changed — `examples/logic/midpoint.oro browser`
- emitted text changed — `examples/logic/midpoint.oro go`
- emitted text changed — `examples/logic/midpoint.oro java`
- emitted text changed — `examples/logic/sorted.oro browser`
- emitted text changed — `examples/logic/sorted.oro go`
- emitted text changed — `examples/logic/sorted.oro java`
- emitted text changed — `examples/num/cash.oro browser`
- emitted text changed — `examples/num/cash.oro go`
- emitted text changed — `examples/num/cash.oro java`
- emitted text changed — `examples/num/cash.oro windows`
- compiler output changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/num/ledger.oro java`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ybc7289.oro browser`
- compiler output changed — `examples/num/ybc7289.oro go`
- compiler output changed — `examples/num/ybc7289.oro java`
- compiler output changed — `examples/num/ybc7289.oro windows`
- emitted text changed — `examples/table/magic.oro browser`
- emitted text changed — `examples/table/magic.oro go`
- emitted text changed — `examples/table/magic.oro java`
- emitted text changed — `examples/table/shoelace.oro browser`
- emitted text changed — `examples/table/shoelace.oro go`
- emitted text changed — `examples/table/shoelace.oro java`
- new source — `gauntlet/differential/cases/int-decimal.oro browser`
- new source — `gauntlet/differential/cases/int-decimal.oro go`
- new source — `gauntlet/differential/cases/int-decimal.oro java`
- new source — `gauntlet/differential/cases/int-decimal.oro windows`
- new source — `lib/int.oro browser`
- new source — `lib/int.oro go`
- new source — `lib/int.oro java`
- new source — `lib/int.oro windows`
- source removed — `lib/num/text.oro browser`
- source removed — `lib/num/text.oro go`
- source removed — `lib/num/text.oro java`
- source removed — `lib/num/text.oro windows`

## 2026-12-13 — on 883b6044, with uncommitted changes

**Reason:** ADR 0236: lib/sort has places, cards and sort-places new; on windows a constant joins texts made here as a copy and a text moves once on every path, so what a loop or a choice built is released; a claimed binder's computed end and a rule's quotient are known, so a range may be narrower

1148 runs: 812 emitted, 336 refused; 5786 of 5788 integer operations bounded, 1302 of 1420 loops proven. compiler pass, differential pass, tooling pass.

20 change(s), 3 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text renamed (α) — `examples/lines/shape.oro go`
- new source — `examples/logic/cards.oro browser`
- new source — `examples/logic/cards.oro go`
- new source — `examples/logic/cards.oro java`
- new source — `examples/logic/cards.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text renamed (α) — `examples/os/wc-nested.oro go`
- emitted text renamed (α) — `examples/os/wc.oro go`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- new source — `gauntlet/differential/cases/sort-places.oro browser`
- new source — `gauntlet/differential/cases/sort-places.oro go`
- new source — `gauntlet/differential/cases/sort-places.oro java`
- new source — `gauntlet/differential/cases/sort-places.oro windows`

## 2026-12-13 — on 3e195c23, with uncommitted changes

**Reason:** ADR 0237: examples/logic/eratosthenes.oro is new, on its four targets; no other text, outcome or count differs

1152 runs: 816 emitted, 336 refused; 5823 of 5825 integer operations bounded, 1326 of 1444 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/logic/eratosthenes.oro browser`
- new source — `examples/logic/eratosthenes.oro go`
- new source — `examples/logic/eratosthenes.oro java`
- new source — `examples/logic/eratosthenes.oro windows`

## 2026-12-13 — on db5e29ac, with uncommitted changes

**Reason:** ADR 0238: on Go alone, ten programs whose loops compute integers past the words write them into objects that go round (pair, partitions, popcount, power, stein, hailstone, factorials, big-popcount, big-stein, int-decimal); pidigits is new on its four targets

1156 runs: 820 emitted, 336 refused; 5862 of 5864 integer operations bounded, 1332 of 1450 loops proven. compiler pass, differential pass, tooling pass.

14 change(s):

- emitted text changed — `examples/big/pair.oro go`
- emitted text changed — `examples/big/partitions.oro go`
- new source — `examples/big/pidigits.oro browser`
- new source — `examples/big/pidigits.oro go`
- new source — `examples/big/pidigits.oro java`
- new source — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro go`
- emitted text changed — `examples/big/power.oro go`
- emitted text changed — `examples/big/stein.oro go`
- emitted text changed — `examples/map/hailstone.oro go`
- emitted text changed — `examples/u128/factorials.oro go`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro go`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro go`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro go`

## 2026-12-14 — on 872658fb, with uncommitted changes

**Reason:** ADR 0240: int.decimal's number is used after a loop has taken it, so the loop is given a copy, and three more of its values are released

1156 runs: 820 emitted, 336 refused; 5862 of 5864 integer operations bounded, 1332 of 1450 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`

## 2026-12-14 — on 3f002e77, with uncommitted changes

**Reason:** ADR 0239: the library's division by a word is proven and its facts go with each copy, so eight windows programs that divide or shift integers of any size change; on the browser wordcount-win adds a word proven below 2^53 where it added two

1156 runs: 820 emitted, 336 refused; 5859 of 5861 integer operations bounded, 1332 of 1450 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro browser`
- compiler output changed — `examples/native/wordcount-win.oro browser`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`

## 2026-12-14 — on 98d6cc06, with uncommitted changes

**Reason:** an assumption holds where it is (holds-2026-12-14): three windows programs name their outlined definitions otherwise, a fact in the typed text each name is a hash of having changed; their code is the same

1156 runs: 820 emitted, 336 refused; 5859 of 5861 integer operations bounded, 1332 of 1450 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`

## 2026-12-14 — on b5139f23, with uncommitted changes

**Reason:** a realization assumes the one end of a set that has one, where its site has shown it by a fact or a proven claim, and an assumption weighs nothing to outlining (lengths-2026-12-14): 97 windows texts, the same instructions in 86 and 24 bytes more in the rest together

1156 runs: 820 emitted, 336 refused; 5859 of 5861 integer operations bounded, 1332 of 1450 loops proven. compiler pass, differential pass, tooling pass.

97 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/msort.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- emitted text changed — `examples/trp/dialogbytes.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/pairs.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/sort-places.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-14 — on c343a486, with uncommitted changes

**Reason:** A table's length is said where the reading is cut (a loop's variable, an internal function's argument, a call's result) and goes with a block made a function: 73 windows texts change in the names of their functions, made of their texts, and their order, and in no instruction

1156 runs: 820 emitted, 336 refused; 5859 of 5861 integer operations bounded, 1332 of 1450 loops proven. compiler pass, differential pass, tooling pass.

73 change(s):

- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/msort.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- emitted text changed — `examples/trp/dialogbytes.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/sort-places.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`

## 2026-12-14 — on 4de01440, with uncommitted changes

**Reason:** Two generators of random numbers modulo 2^128 are new programs (examples/hash/random.oro), and a shift by nothing is its operand: one case's text without its shifts by 0, and three renamed alone

1160 runs: 823 emitted, 337 refused; 6014 of 6016 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

13 change(s), 3 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- new source — `examples/hash/random.oro browser`
- new source — `examples/hash/random.oro go`
- new source — `examples/hash/random.oro java`
- new source — `examples/hash/random.oro windows`
- compiler output changed — `gauntlet/differential/cases/ascription-double.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/bits-edges.oro browser`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro browser`
- emitted text renamed (α) — `gauntlet/differential/cases/bits-edges.oro go`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/bits-edges.oro java`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro java`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro windows`

## 2026-12-15 — on a609f89e, with uncommitted changes

**Reason:** the test budget's first record: TestASortOwesAnOrderOfItsElements 514 s, 615 s on 2026-12-14, a merge sort's proof; its cost owed (quicksat-2026-12-15)

1160 runs: 823 emitted, 337 refused; 6014 of 6016 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.


## 2026-12-15 — on e38b974e, with uncommitted changes

**Reason:** ownership steps 1-2 and a text's copy (ownheap-2026-12-15): int-decimal on windows, a numeral's copy and the empty text in the other order; mod64 on windows, the division's rounds freed, the remainder read before fix1 takes it

1160 runs: 823 emitted, 337 refused; 6014 of 6016 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

3 change(s):

- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`

## 2026-12-15 — on e38b974e, with uncommitted changes

**Reason:** ownership steps 1-2, a text's copy, an answer the caller's, the division's read before its give, and no numeral made one entry long (ownheap-2026-12-15): windows' numerals and releases; the digits of π 31.6 to 22.0 ms

1160 runs: 823 emitted, 337 refused; 6014 of 6016 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

12 change(s):

- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-15 — on 5dea4490, with uncommitted changes

**Reason:** the one rule of copying (ownrule-2026-12-15): a text a K(ℕ*) instance makes is its caller's, and render1 begins at a copy of its operand; windows' rendered texts and their quotients freed

1160 runs: 823 emitted, 337 refused; 6014 of 6016 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-15 — on 5dea4490, with uncommitted changes

**Reason:** render1's first round peeled, so its loop begins at a quotient it made with no copy (ownrule-2026-12-15)

1160 runs: 823 emitted, 337 refused; 6014 of 6016 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-15 — on 8f594bc0, with uncommitted changes

**Reason:** test weights re-recorded: TestALoopsIntegersOnWindows draws random programs, 142 s alone on main and 137 s on rewrite, 332 s under the check's load; TestTheStorageOfALoopsIntegers, new, twelve programs a run

1160 runs: 823 emitted, 337 refused; 6014 of 6016 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.


## 2026-12-15 — on c01c18e7, with uncommitted changes

**Reason:** the book's findings 318 to 324: a new differential case, a rotation by a variable on every target, the pair's shift by a count known at run time (vshl, vshru)

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `gauntlet/differential/cases/rotate-variable.oro browser`
- new source — `gauntlet/differential/cases/rotate-variable.oro go`
- new source — `gauntlet/differential/cases/rotate-variable.oro java`
- new source — `gauntlet/differential/cases/rotate-variable.oro windows`

## 2026-12-15 — on c4ae1f3f, with uncommitted changes

**Reason:** ownership's step 4: Go's math/big passes read the one fixed point of the modes, so a loop computes into objects the passes' own rules did not see owned

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `gauntlet/differential/cases/render.oro go`

## 2026-12-16 — on 201101d7, with uncommitted changes

**Reason:** K(N*)'s product puts the longer factor first (a·b = b·a): a digit times a long numeral is one row, not one row a digit; the digits of pi on windows 603 -> 546 ms

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-16 — on 21bb2a92, with uncommitted changes

**Reason:** ADR 0241: a region that dies in the call and block that made it is the frame's, a fixed 64-aligned slot where the facts bound its count; a table's zero is the empty table (a wrong answer on i686 fixed); memset is ntdll's. Every change is windows and carries a frame; the tokenizer 5.6% and pi 3% faster

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

75 change(s):

- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/hash/random.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- emitted text changed — `examples/trp/dialogbytes.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/sort-places.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-16 — on 829d7539, with uncommitted changes

**Reason:** ADR 0242 item 3: the word before a table records its block's request and allocator (the OS layer's or the frame's); a release frees by it, a refused release stops the run, a token fits by the block's class; the frame aligned to 16 again (64 was the harness's code placement), the fixed slot's term without a test. Within 2% on every gauntlet case with code placed alike; pi unchanged; TinyRetroPad +3 KB, named

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

95 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/hash/random.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/msort.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- emitted text changed — `examples/trp/dialogbytes.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/sort-places.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-16 — on 86f55a7b, with uncommitted changes

**Reason:** ADR 0244 and 0245: one allocator, the process heap by one class, the 2^16 threshold to VirtualAlloc gone; the frame (0241) and the record (0242 item 3) reversed, the heap's LIFO free list being the frame's stack and HeapFree needing no record; a token fits where the request's class is at most its table's. pi at 12,000 digits 1.57 -> 1.15 times Go by hand; the zeroed sieve unchanged

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

95 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/hash/random.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/msort.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/save-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/status-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- emitted text changed — `examples/trp/dialogbytes.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/sort-places.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-16 — on 0abf9695, with uncommitted changes

**Reason:** R1d's back-edge token at every node of a round's terminator tree, not only its terminal arms: the digits of pi's sums and products before the round's last branch take one; pi 563 -> 555 ms with code placed alike; the render case's give-backs 5 -> 3. build honors ORO_PLANTS

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-12-16 — on a83f0fa7, with uncommitted changes

**Reason:** Algorithm D in place for every division and remainder on the LLVM layer (dmach): one buffer a division, the rendering's steps, the window's next word read a step ahead; the old step's nine helpers deleted. pi at 6,000 digits 542 -> 459 ms (Go by hand 435); a quotient by a 496-digit numeral 4,085 -> 3,695 ms

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-16 — on 42868288, with uncommitted changes

**Reason:** R1d's back-edge token at terminal arms alone again: the node rule (tokentree-2026-12-16) lost a cell on a random loop run with storage (seed 597402347302); pi's and the render case's modules return to their form before it

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-12-17 — on 854ffb0a, with uncommitted changes

**Reason:** R1d's back-edge token at a round's nodes restored, with the stale pointer that lost a cell fixed (tokenarm-2026-12-16): pi's and the render case's modules return to the token step's form

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`

## 2026-12-17 — on e8c4c960, with uncommitted changes

**Reason:** the schoolbook row (nat.mul's macrow) reads o[i + j] plainly, proven as its store is: the per-digit guard gone from every windows program that multiplies numerals (rowread-2026-12-17)

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-17 — on d2239ada, with uncommitted changes

**Reason:** a sum of a product by a word, read by nothing else, is the ring's multiply-accumulate nat.muladd-small: one pass and one table on windows (muladd-2026-12-17)

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.

12 change(s):

- emitted text changed — `examples/big/pidigits.oro windows`
- compiler output changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- compiler output changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- compiler output changed — `examples/map/hailstone.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- compiler output changed — `gauntlet/differential/cases/mod64.oro windows`

## 2026-12-17 — on ae4a4bd9, with uncommitted changes

**Reason:** TestAChangeThatKeepsTheMeaningKeepsTheVerdict ran 314 s under the check's load on its seed's draw; alone 39-41 s with the refusal's values line and without it (ORO_SEED=1), so no change of its cost

1164 runs: 827 emitted, 337 refused; 6035 of 6037 integer operations bounded, 1349 of 1467 loops proven. compiler pass, differential pass, tooling pass.


## 2026-12-17 — on 91fbd13b, with uncommitted changes

**Reason:** examples/map/catalan.oro joins the corpus: Catalan's numbers by a memoized map, its values integers of any size, on every target (mapvalues-2026-12-17); proofs 6,059 of 6,061 operations and 1,371 of 1,490 loops, CLAUDE.md updated

1168 runs: 831 emitted, 337 refused; 6059 of 6061 integer operations bounded, 1371 of 1490 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/map/catalan.oro browser`
- new source — `examples/map/catalan.oro go`
- new source — `examples/map/catalan.oro java`
- new source — `examples/map/catalan.oro windows`

## 2026-12-17 — on 9f4f129e, with uncommitted changes

**Reason:** examples/lines/head.oro joins the corpus: a program needing Go's flag, declared for it (golibflag-2026-12-17); Go's alone, refused on the others; proofs 6,060 of 6,062 and 1,372 of 1,491, CLAUDE.md updated

1172 runs: 832 emitted, 340 refused; 6060 of 6062 integer operations bounded, 1372 of 1491 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/lines/head.oro browser`
- new source — `examples/lines/head.oro go`
- new source — `examples/lines/head.oro java`
- new source — `examples/lines/head.oro windows`

## 2026-12-18 — on 1373eabb, with uncommitted changes

**Reason:** examples/json/grammar.oro joins the corpus: a JSON grammar written in J (plan item 2, jsongrammar-2026-12-17), its outcomes new on every target; build.TestALoopsIntegersOnWindows's weight re-recorded: 120 s alone at b0ab6440 and 133 s at the tree, the machine slower than when 77 s was recorded, no regression

1176 runs: 836 emitted, 340 refused; 6232 of 6234 integer operations bounded, 1380 of 1503 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/json/grammar.oro browser`
- new source — `examples/json/grammar.oro go`
- new source — `examples/json/grammar.oro java`
- new source — `examples/json/grammar.oro windows`

## 2026-12-18 — on 562f73e0, with uncommitted changes

**Reason:** a table by a rule read at a run-time index is its graph where the rule chooses (rulegraph-2026-12-18): the JSON grammar's fetch one load, 10.6 -> 1.2 s compile, 9.7 -> 18 MB/s; sudoku's puzzle digits a table of 81, its answers byte-identical

1176 runs: 836 emitted, 340 refused; 6228 of 6230 integer operations bounded, 1380 of 1503 loops proven. compiler pass, differential pass, tooling pass.

12 change(s):

- emitted text changed — `examples/json/grammar.oro browser`
- compiler output changed — `examples/json/grammar.oro browser`
- emitted text changed — `examples/json/grammar.oro go`
- compiler output changed — `examples/json/grammar.oro go`
- emitted text changed — `examples/json/grammar.oro java`
- compiler output changed — `examples/json/grammar.oro java`
- emitted text changed — `examples/json/grammar.oro windows`
- compiler output changed — `examples/json/grammar.oro windows`
- emitted text changed — `examples/table/sudoku.oro browser`
- emitted text changed — `examples/table/sudoku.oro go`
- emitted text changed — `examples/table/sudoku.oro java`
- emitted text changed — `examples/table/sudoku.oro windows`

## 2026-12-18 — on 440bc876, with uncommitted changes

**Reason:** examples/json/grammar.oro written with ADR 0247's shorthand, its instructions a variant: a table of a variant's constants static data, 18 -> 39 MB/s, compile 1.2 -> 0.64 s (payloadsets-2026-12-18)

1176 runs: 836 emitted, 340 refused; 6228 of 6230 integer operations bounded, 1380 of 1503 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- emitted text changed — `examples/json/grammar.oro browser`
- emitted text changed — `examples/json/grammar.oro go`
- emitted text changed — `examples/json/grammar.oro java`
- emitted text changed — `examples/json/grammar.oro windows`

## 2026-12-18 — on 2e2ee226, with uncommitted changes

**Reason:** lib/grammar joins the library, examples/json/peg.oro its program (grammar.oro renamed); a known index into a table of known length decided now, so pe.oro's values renumbered and its windows two-byte read outlined apart; counts 6,320 of 6,322 and 1,388 of 1,511 (grammarlib-2026-12-18)

1180 runs: 840 emitted, 340 refused; 6320 of 6322 integer operations bounded, 1388 of 1511 loops proven. compiler pass, differential pass, tooling pass.

15 change(s), 2 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- source removed — `examples/json/grammar.oro browser`
- source removed — `examples/json/grammar.oro go`
- source removed — `examples/json/grammar.oro java`
- source removed — `examples/json/grammar.oro windows`
- new source — `examples/json/peg.oro browser`
- new source — `examples/json/peg.oro go`
- new source — `examples/json/peg.oro java`
- new source — `examples/json/peg.oro windows`
- emitted text renamed (α) — `examples/pe/pe.oro go`
- emitted text renamed (α) — `examples/pe/pe.oro java`
- emitted text changed — `examples/pe/pe.oro windows`
- new source — `lib/grammar.oro browser`
- new source — `lib/grammar.oro go`
- new source — `lib/grammar.oro java`
- new source — `lib/grammar.oro windows`

## 2026-12-18 — on ac546063, with uncommitted changes

**Reason:** sha256sum, a program that needs Go's crypto/sha256, hash and encoding/hex: emitted on Go, refused where go/os is not (golibsha-2026-12-18)

1184 runs: 841 emitted, 343 refused; 6321 of 6323 integer operations bounded, 1389 of 1512 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/hash/sha256sum.oro browser`
- new source — `examples/hash/sha256sum.oro go`
- new source — `examples/hash/sha256sum.oro java`
- new source — `examples/hash/sha256sum.oro windows`

## 2026-12-18 — on 5a9ac09e, with uncommitted changes

**Reason:** ADR 0250: a closed loop is run on the IR after the decision; CRC-32's table constant data, JSON parsed while compiling, run loops counted proven, kara's core computed. TestADeadRegionCrossesACall 140 s at the base commit alone, as with the change: its 35 s weight is stale, not this change

1184 runs: 842 emitted, 342 refused; 6242 of 6244 integer operations bounded, 1397 of 1522 loops proven. compiler pass, differential pass, tooling pass.

55 change(s):

- emitted text changed — `examples/big/limbs.oro browser`
- compiler output changed — `examples/big/limbs.oro browser`
- emitted text changed — `examples/big/limbs.oro go`
- compiler output changed — `examples/big/limbs.oro go`
- emitted text changed — `examples/big/limbs.oro java`
- compiler output changed — `examples/big/limbs.oro java`
- emitted text changed — `examples/big/limbs.oro windows`
- compiler output changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/popcount.oro browser`
- compiler output changed — `examples/big/popcount.oro browser`
- emitted text changed — `examples/big/popcount.oro go`
- compiler output changed — `examples/big/popcount.oro go`
- emitted text changed — `examples/big/popcount.oro java`
- compiler output changed — `examples/big/popcount.oro java`
- emitted text changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/csort.oro browser`
- emitted text changed — `examples/callbacks/csort.oro go`
- emitted text changed — `examples/callbacks/csort.oro java`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/prefix.oro go`
- compiler output changed — `examples/callbacks/prefix.oro go`
- emitted text changed — `examples/hash/crc32.oro go`
- compiler output changed — `examples/hash/crc32.oro go`
- emitted text changed — `examples/hash/crc32.oro java`
- compiler output changed — `examples/hash/crc32.oro java`
- emitted text changed — `examples/json/tokenize.oro browser`
- emitted text changed — `examples/json/tokenize.oro go`
- emitted text changed — `examples/json/tokenize.oro java`
- emitted text changed — `examples/json/tree.oro browser`
- compiler output changed — `examples/json/tree.oro browser`
- emitted text changed — `examples/json/tree.oro go`
- compiler output changed — `examples/json/tree.oro go`
- emitted text changed — `examples/json/tree.oro java`
- compiler output changed — `examples/json/tree.oro java`
- emitted text changed — `examples/json/tree.oro windows`
- now emits — `examples/kara/core.oro go`
- emitted text changed — `examples/logic/horner.oro windows`
- compiler output changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- compiler output changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro browser`
- compiler output changed — `examples/logic/merge.oro browser`
- emitted text changed — `examples/logic/merge.oro go`
- compiler output changed — `examples/logic/merge.oro go`
- emitted text changed — `examples/logic/merge.oro java`
- compiler output changed — `examples/logic/merge.oro java`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/sum.oro browser`
- emitted text changed — `examples/logic/sum.oro go`
- emitted text changed — `examples/logic/sum.oro java`
- emitted text changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`

## 2026-12-18 — on 0330f802, with uncommitted changes

**Reason:** compile times judged on a quiet machine (hamza, 2026-12-18): the median 0.71x the baseline after ADR 0250 and the load memo; entries lowered where a pair confirms

1184 runs: 842 emitted, 342 refused; 6242 of 6244 integer operations bounded, 1397 of 1522 loops proven. compiler pass, differential pass, tooling skip.


7 compile(s) recorded FASTER, each confirmed by a pair:

- `examples/io/cmp.oro windows` 8885 → 3234 ms, 0.56x; paired 4531 → 1828 ms, 0.40x
- `examples/json/tokenize.oro go` 1765 → 468 ms, 0.42x; paired 734 → 312 ms, 0.43x
- `examples/json/tokenize.oro browser` 1078 → 265 ms, 0.54x; paired 531 → 156 ms, 0.29x
- `examples/json/tokenize.oro windows` 2109 → 687 ms, 0.64x; paired 921 → 484 ms, 0.53x
- `examples/logic/horner.oro windows` 35978 → 5687 ms, 0.26x; paired 23140 → 3453 ms, 0.15x
- `examples/os/wc.oro go` 3546 → 890 ms, 0.52x; paired 1500 → 562 ms, 0.38x
- `gauntlet/differential/cases/read-loop.oro windows` 949 → 281 ms, 0.59x; paired 515 → 156 ms, 0.30x

4 compile-time entr(ies) corrected, each cleared by a pair:

- `examples/big/pidigits.oro windows` 4031 → 39015 ms; paired 25515 → 29265 ms, 1.15x
- `examples/map/catalan.oro windows` 4093 → 44704 ms; paired 27343 → 27562 ms, 1.01x
- `gauntlet/differential/cases/fnv64-fold.oro go` 171 → 484 ms; paired 171 → 171 ms, 1.00x
- `gauntlet/differential/cases/int-decimal.oro windows` 6937 → 39925 ms; paired 24875 → 29828 ms, 1.20x

## 2026-12-19 — on 68681193, with uncommitted changes

**Reason:** ADR 0251, the notation core: lib/text.oro, the identity notation, new on four targets

1188 runs: 846 emitted, 342 refused; 6242 of 6244 integer operations bounded, 1397 of 1522 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `lib/text.oro browser`
- new source — `lib/text.oro go`
- new source — `lib/text.oro java`
- new source — `lib/text.oro windows`

## 2026-12-19 — on 8a54f449, with uncommitted changes

**Reason:** ADR 0252: a constant past int64 is the literal of the least row that holds it and its uses; the pieces it was summed from are gone, so every changed program is the same or shorter, and a shift of two words by a count of the run is the theory's

1192 runs: 849 emitted, 343 refused; 6254 of 6256 integer operations bounded, 1401 of 1526 loops proven. compiler pass, differential pass, tooling pass.

40 change(s), 10 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text renamed (α) — `examples/hash/fnv.oro go`
- emitted text renamed (α) — `examples/hash/fnv.oro java`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text renamed (α) — `examples/hash/random.oro go`
- emitted text changed — `examples/hash/random.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/ascription-double.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/ascription-double.oro java`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/double-word.oro go`
- emitted text changed — `gauntlet/differential/cases/double-word.oro java`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv64-fold.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv64-fold.oro java`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv64.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/fnv64.oro java`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- new source — `gauntlet/differential/cases/wide-seed.oro browser`
- new source — `gauntlet/differential/cases/wide-seed.oro go`
- new source — `gauntlet/differential/cases/wide-seed.oro java`
- new source — `gauntlet/differential/cases/wide-seed.oro windows`
- emitted text changed — `lib/num/u128.oro go`
- emitted text changed — `lib/num/u128.oro java`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-19 — on f862e6fd, with uncommitted changes

**Reason:** rowasm (ADR 0249): the product's row reads its digits plainly, one guard a row, and is printed as two carry chains where the machine has MULX and ADX; Catalan's C(3000) 2386 to 1473 ms

1192 runs: 849 emitted, 343 refused; 6254 of 6256 integer operations bounded, 1401 of 1526 loops proven. compiler pass, differential pass, tooling pass.

14 change(s):

- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/wide-seed.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-19 — on cb41e28b, with uncommitted changes

**Reason:** rows: every row of the numerals' library is d = a*y + w, one kernel; the division's by its complement and the accumulate split where its shorter operand ends; pi 471 to 354 ms, Go by hand 401

1192 runs: 849 emitted, 343 refused; 6254 of 6256 integer operations bounded, 1401 of 1526 loops proven. compiler pass, differential pass, tooling pass.

19 change(s):

- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/wide-seed.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-19 — on a5c77500, with uncommitted changes

**Reason:** tablecopy and lawint: a loop begun with a table not its own begins with a copy and frees each round's, a table of texts frees its texts, an export whose intermediate the limbs cannot hold takes the integers of any size, and a value handed out as an Int is asked of the signed word

1192 runs: 849 emitted, 343 refused; 6225 of 6227 integer operations bounded, 1406 of 1531 loops proven. compiler pass, differential pass, tooling pass.

27 change(s):

- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- compiler output changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro windows`

## 2026-12-19 — on 2836765b, with uncommitted changes

**Reason:** base64: three new files, a codec with its law proven and Go's package streamed; a claim after a choice is asked at each exit, a quotient of two words is bounded by its own fact, and a definition's function is a symbol of its own

1204 runs: 858 emitted, 346 refused; 6647 of 6649 integer operations bounded, 1433 of 1558 loops proven. compiler pass, differential pass, tooling pass.

12 change(s):

- new source — `examples/codec/b64.oro browser`
- new source — `examples/codec/b64.oro go`
- new source — `examples/codec/b64.oro java`
- new source — `examples/codec/b64.oro windows`
- new source — `examples/codec/base64law.oro browser`
- new source — `examples/codec/base64law.oro go`
- new source — `examples/codec/base64law.oro java`
- new source — `examples/codec/base64law.oro windows`
- new source — `lib/base64.oro browser`
- new source — `lib/base64.oro go`
- new source — `lib/base64.oro java`
- new source — `lib/base64.oro windows`

## 2026-12-19 — on 8ecac228, with uncommitted changes

**Reason:** nightly: the printers' rule of a folded value in an arm taken out: double-word on Go gains two pairs of parentheses, the code built the same

1204 runs: 858 emitted, 346 refused; 6647 of 6649 integer operations bounded, 1433 of 1558 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `gauntlet/differential/cases/double-word.oro go`

## 2026-12-19 — on 1a3e812e, with uncommitted changes

**Reason:** csvcut: a new program, and an element of a table made by a call has the call's promise

1208 runs: 859 emitted, 349 refused; 6653 of 6655 integer operations bounded, 1435 of 1561 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/lines/csvcut.oro browser`
- new source — `examples/lines/csvcut.oro go`
- new source — `examples/lines/csvcut.oro java`
- new source — `examples/lines/csvcut.oro windows`

## 2026-12-19 — on e218edef, with uncommitted changes

**Reason:** json/peg on windows: lib/grammar's machine is a function of its own, which parse and parse_far call, so an internal function's name changed, grammar.parse to grammar.machine; the instructions are the same

1208 runs: 859 emitted, 349 refused; 6653 of 6655 integer operations bounded, 1435 of 1561 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `examples/json/peg.oro windows`

## 2026-12-19 — on 269133b5, with uncommitted changes

**Reason:** 37 loops more proven to end, 1,472 of 1,561: a width that doubles and a bound ordered by its arm's guards (sortends-2026-12-19), so sort.by's two loops wherever it is used; callbacks/horner on windows, a result's range given its upper end; no instruction changed

1208 runs: 859 emitted, 349 refused; 6653 of 6655 integer operations bounded, 1472 of 1561 loops proven. compiler pass, differential pass, tooling pass.

22 change(s):

- compiler output changed — `examples/big/partitions.oro browser`
- compiler output changed — `examples/big/partitions.oro go`
- compiler output changed — `examples/big/partitions.oro java`
- compiler output changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- compiler output changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/map/catalan.oro windows`
- compiler output changed — `examples/map/collatz.oro windows`
- compiler output changed — `examples/map/hailstone.oro windows`
- compiler output changed — `examples/map/twosum.oro windows`
- compiler output changed — `examples/map/words.oro go`
- compiler output changed — `examples/map/words.oro java`
- compiler output changed — `examples/map/words.oro windows`
- compiler output changed — `examples/native/generic-win.oro windows`
- compiler output changed — `examples/native/wordcount-win.oro windows`
- compiler output changed — `gauntlet/differential/cases/eq.oro windows`
- compiler output changed — `gauntlet/differential/cases/sort-places.oro browser`
- compiler output changed — `gauntlet/differential/cases/sort-places.oro go`
- compiler output changed — `gauntlet/differential/cases/sort-places.oro java`
- compiler output changed — `gauntlet/differential/cases/sort-places.oro windows`

## 2026-12-19 — on 9a74a58d, with uncommitted changes

**Reason:** 24 loops more proven to end, 1,496 of 1,561: a guard's constant and an arm's are one though named twice (litspec-2026-12-19); no emitted text changed

1208 runs: 859 emitted, 349 refused; 6653 of 6655 integer operations bounded, 1496 of 1561 loops proven. compiler pass, differential pass, tooling pass.

12 change(s):

- compiler output changed — `examples/logic/anagram.oro browser`
- compiler output changed — `examples/logic/anagram.oro go`
- compiler output changed — `examples/logic/anagram.oro java`
- compiler output changed — `examples/logic/anagram.oro windows`
- compiler output changed — `examples/logic/lookup.oro browser`
- compiler output changed — `examples/logic/lookup.oro go`
- compiler output changed — `examples/logic/lookup.oro java`
- compiler output changed — `examples/logic/lookup.oro windows`
- compiler output changed — `examples/logic/msort.oro browser`
- compiler output changed — `examples/logic/msort.oro go`
- compiler output changed — `examples/logic/msort.oro java`
- compiler output changed — `examples/logic/msort.oro windows`

## 2026-12-19 — on 1af9349e, with uncommitted changes

**Reason:** a quotient's step read of 0 too (midpoint-2026-12-19): n - n/2 is at least 0 for n >= 0, so LLVM is told samesign of 1 to 3 comparisons in 14 programs on windows; logic/lookup's 7 searches proven to end, 1,500 of 1,561 loops

1208 runs: 859 emitted, 349 refused; 6653 of 6655 integer operations bounded, 1500 of 1561 loops proven. compiler pass, differential pass, tooling pass.

18 change(s):

- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- compiler output changed — `examples/logic/lookup.oro browser`
- compiler output changed — `examples/logic/lookup.oro go`
- compiler output changed — `examples/logic/lookup.oro java`
- compiler output changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/wide-seed.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-19 — on 0a35acdb, with uncommitted changes

**Reason:** 4 loops more proven to end, 1,504 of 1,561: an end proven on the integers is kept when they are held as a host's numbers, and x & (x - 1) is below x (bigends-2026-12-19); no emitted text changed

1208 runs: 859 emitted, 349 refused; 6653 of 6655 integer operations bounded, 1504 of 1561 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- compiler output changed — `gauntlet/differential/cases/big-popcount.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro go`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro java`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro windows`

## 2026-12-19 — on 922ac13e, with uncommitted changes

**Reason:** a folded value in an arm is its literal again (yield-2026-12-20): the rule taken out on 2026-12-19 also kept constants from being spelled by parts past Go's int; double-word on Go gives back its two pairs of parentheses, the code built the same

1208 runs: 859 emitted, 349 refused; 6653 of 6655 integer operations bounded, 1504 of 1561 loops proven. compiler pass, differential pass, tooling pass.

1 change(s):

- emitted text changed — `gauntlet/differential/cases/double-word.oro go`

## 2026-12-20 — on 505b6a37, with uncommitted changes

**Reason:** a product takes a dead region (ADR 0255, tokenpath-2026-12-20): mul, sqr, div and rem have token variants, so 11 programs of large numbers on windows call them; the same answers, none slower, Catalan's numbers 9 to 18% less time

1208 runs: 859 emitted, 349 refused; 6653 of 6655 integer operations bounded, 1504 of 1561 loops proven. compiler pass, differential pass, tooling pass.

11 change(s):

- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/wide-seed.oro windows`

## 2026-12-20 — on be6930dc, with uncommitted changes

**Reason:** grep, a new program of the corpus: built on go, refused on the browser, java and windows, which have no regexp; its 11 operations and 3 loops proven

1212 runs: 860 emitted, 352 refused; 6664 of 6666 integer operations bounded, 1507 of 1564 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/lines/grep.oro browser`
- new source — `examples/lines/grep.oro go`
- new source — `examples/lines/grep.oro java`
- new source — `examples/lines/grep.oro windows`

## 2026-12-20 — on 728aab90, with uncommitted changes

**Reason:** unzip, a new program of the corpus: built on go, refused on the browser, java and windows, which have no archive/zip; its 4 operations and 3 loops proven; no other program's text changed

1216 runs: 861 emitted, 355 refused; 6668 of 6670 integer operations bounded, 1510 of 1567 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- new source — `examples/os/unzip.oro browser`
- new source — `examples/os/unzip.oro go`
- new source — `examples/os/unzip.oro java`
- new source — `examples/os/unzip.oro windows`

## 2026-12-20 — on d1a5c582, with uncommitted changes

**Reason:** shrink, a new program of the corpus, built on go and refused on the three targets with no image, 32 operations and 6 loops more proven; on windows the counts of freq, words and lookup, whose claims' own arithmetic is no longer counted, their text the same

1220 runs: 862 emitted, 358 refused; 6700 of 6702 integer operations bounded, 1516 of 1573 loops proven. compiler pass, differential pass, tooling pass.

7 change(s):

- new source — `examples/image/shrink.oro browser`
- new source — `examples/image/shrink.oro go`
- new source — `examples/image/shrink.oro java`
- new source — `examples/image/shrink.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/logic/lookup.oro windows`
- compiler output changed — `examples/map/words.oro windows`

## 2026-12-20 — on bae975b7, with uncommitted changes

**Reason:** 27 more loops proven to end, the counts of 20 runs; no program's text changed

1220 runs: 862 emitted, 358 refused; 6700 of 6702 integer operations bounded, 1543 of 1573 loops proven. compiler pass, differential pass, tooling pass.

20 change(s):

- compiler output changed — `examples/big/popcount.oro browser`
- compiler output changed — `examples/big/popcount.oro go`
- compiler output changed — `examples/big/popcount.oro java`
- compiler output changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/errors/ignore.oro windows`
- compiler output changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/io/cmp.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/logic/bsearch.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- compiler output changed — `examples/native/generic-win.oro windows`
- compiler output changed — `examples/native/wordcount-win.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- compiler output changed — `gauntlet/differential/cases/eq.oro windows`

## 2026-12-20 — on d5fe8ef3, with uncommitted changes

**Reason:** byhour: a text of a part of a table made of the part (ADR 0069), Go's map made for a few where its capacity is a constant (ADR 0215): words 63 to 44 ms; jget and byhour new

1228 runs: 864 emitted, 364 refused; 6747 of 6749 integer operations bounded, 1551 of 1583 loops proven. compiler pass, differential pass, tooling pass.

14 change(s), 3 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- new source — `examples/json/jget.oro browser`
- new source — `examples/json/jget.oro go`
- new source — `examples/json/jget.oro java`
- new source — `examples/json/jget.oro windows`
- new source — `examples/lines/byhour.oro browser`
- new source — `examples/lines/byhour.oro go`
- new source — `examples/lines/byhour.oro java`
- new source — `examples/lines/byhour.oro windows`
- emitted text renamed (α) — `examples/lines/shape.oro go`
- emitted text changed — `examples/map/hailstone.oro go`
- emitted text changed — `examples/map/words.oro go`
- emitted text changed — `examples/native/generic-win.oro go`
- emitted text renamed (α) — `examples/os/wc-nested.oro go`
- emitted text renamed (α) — `examples/os/wc.oro go`

## 2026-12-20 — on 08cb9f14, with uncommitted changes

**Reason:** ADR 0257: a number is held by what its readers ask; on windows sharper facts in the numerals' library, a digit's count in 0..6 for 0..32; asked.oro new

1232 runs: 869 emitted, 363 refused; 6873 of 6875 integer operations bounded, 1560 of 1592 loops proven. compiler pass, differential pass, tooling pass.

19 change(s):

- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/hash/random.oro java`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- new source — `gauntlet/differential/cases/asked.oro browser`
- new source — `gauntlet/differential/cases/asked.oro go`
- new source — `gauntlet/differential/cases/asked.oro java`
- new source — `gauntlet/differential/cases/asked.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- now emits — `gauntlet/differential/cases/wide-seed.oro java`
- emitted text changed — `gauntlet/differential/cases/wide-seed.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-20 — on 1630b522, with uncommitted changes

**Reason:** ADR 0257 on the browser: asked.oro's values of 32 bits by Math.imul

1232 runs: 869 emitted, 363 refused; 6884 of 6886 integer operations bounded, 1560 of 1592 loops proven. compiler pass, differential pass, tooling pass.

2 change(s):

- emitted text changed — `gauntlet/differential/cases/asked.oro browser`
- compiler output changed — `gauntlet/differential/cases/asked.oro browser`

## 2026-12-20 — on 81103dee, with uncommitted changes

**Reason:** one operation of the same values is one value, and a widening stops last at the guards: sharper facts, names of shared functions on windows, json/peg's loops in int on the JVM; ADR 0258

1232 runs: 869 emitted, 363 refused; 6884 of 6886 integer operations bounded, 1560 of 1592 loops proven. compiler pass, differential pass, tooling pass.

19 change(s):

- emitted text changed — `examples/codec/base64law.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/peg.oro java`
- emitted text changed — `examples/json/peg.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/trp/dialogbytes.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`

## 2026-12-20 — on 6f8c8d72, with uncommitted changes

**Reason:** refusals begin oro: where they began gen:, the one command of ADR 0259; every emitted text the same

1232 runs: 869 emitted, 363 refused; 6884 of 6886 integer operations bounded, 1560 of 1592 loops proven. compiler pass, differential pass, tooling pass.

363 change(s):

- compiler output changed — `examples/big/render.oro windows`
- compiler output changed — `examples/callbacks/allwindows.oro browser`
- compiler output changed — `examples/callbacks/allwindows.oro go`
- compiler output changed — `examples/callbacks/allwindows.oro java`
- compiler output changed — `examples/callbacks/caesar.oro browser`
- compiler output changed — `examples/callbacks/caesar.oro java`
- compiler output changed — `examples/callbacks/caesar.oro windows`
- compiler output changed — `examples/callbacks/dyck.oro go`
- compiler output changed — `examples/callbacks/dyck.oro java`
- compiler output changed — `examples/callbacks/dyck.oro windows`
- compiler output changed — `examples/callbacks/kadane.oro browser`
- compiler output changed — `examples/callbacks/kadane.oro go`
- compiler output changed — `examples/callbacks/kadane.oro windows`
- compiler output changed — `examples/callbacks/once.oro browser`
- compiler output changed — `examples/callbacks/once.oro go`
- compiler output changed — `examples/callbacks/once.oro java`
- compiler output changed — `examples/callbacks/prefix.oro browser`
- compiler output changed — `examples/callbacks/prefix.oro java`
- compiler output changed — `examples/callbacks/prefix.oro windows`
- compiler output changed — `examples/callbacks/quantifiers.oro go`
- compiler output changed — `examples/callbacks/quantifiers.oro java`
- compiler output changed — `examples/callbacks/quantifiers.oro windows`
- compiler output changed — `examples/callbacks/semilattice.oro browser`
- compiler output changed — `examples/callbacks/semilattice.oro go`
- compiler output changed — `examples/callbacks/semilattice.oro windows`
- compiler output changed — `examples/callbacks/visitor.oro browser`
- compiler output changed — `examples/callbacks/visitor.oro go`
- compiler output changed — `examples/callbacks/visitor.oro java`
- compiler output changed — `examples/codec/b64.oro browser`
- compiler output changed — `examples/codec/b64.oro java`
- compiler output changed — `examples/codec/b64.oro windows`
- compiler output changed — `examples/dot.oro browser`
- compiler output changed — `examples/dot.oro go`
- compiler output changed — `examples/dot.oro java`
- compiler output changed — `examples/dot.oro windows`
- compiler output changed — `examples/errors/discard.oro browser`
- compiler output changed — `examples/errors/discard.oro go`
- compiler output changed — `examples/errors/discard.oro java`
- compiler output changed — `examples/errors/discard.oro windows`
- compiler output changed — `examples/errors/ignore.oro browser`
- compiler output changed — `examples/hash/crc32.oro browser`
- compiler output changed — `examples/hash/fnv.oro browser`
- compiler output changed — `examples/hash/random.oro java`
- compiler output changed — `examples/hash/sha256sum.oro browser`
- compiler output changed — `examples/hash/sha256sum.oro java`
- compiler output changed — `examples/hash/sha256sum.oro windows`
- compiler output changed — `examples/hello.oro browser`
- compiler output changed — `examples/hello.oro java`
- compiler output changed — `examples/hello.oro windows`
- compiler output changed — `examples/image/shrink.oro browser`
- compiler output changed — `examples/image/shrink.oro java`
- compiler output changed — `examples/image/shrink.oro windows`
- compiler output changed — `examples/int/collatz.oro browser`
- compiler output changed — `examples/int/collatz.oro go`
- compiler output changed — `examples/int/collatz.oro java`
- compiler output changed — `examples/int/collatz.oro windows`
- compiler output changed — `examples/int/digit-sum.oro browser`
- compiler output changed — `examples/int/digit-sum.oro java`
- compiler output changed — `examples/int/digit-sum.oro windows`
- compiler output changed — `examples/int/fib.oro browser`
- compiler output changed — `examples/int/fib.oro go`
- compiler output changed — `examples/int/fib.oro java`
- compiler output changed — `examples/int/fib.oro windows`
- compiler output changed — `examples/int/gcd.oro browser`
- compiler output changed — `examples/int/gcd.oro java`
- compiler output changed — `examples/int/gcd.oro windows`
- compiler output changed — `examples/int/power.oro browser`
- compiler output changed — `examples/int/power.oro go`
- compiler output changed — `examples/int/power.oro java`
- compiler output changed — `examples/int/power.oro windows`
- compiler output changed — `examples/int/sum-range.oro browser`
- compiler output changed — `examples/int/sum-range.oro java`
- compiler output changed — `examples/int/sum-range.oro windows`
- compiler output changed — `examples/io/cmp.oro browser`
- compiler output changed — `examples/io/count.oro browser`
- compiler output changed — `examples/io/freq.oro browser`
- compiler output changed — `examples/io/jsonfmt.oro browser`
- compiler output changed — `examples/io/roundtrip.oro browser`
- compiler output changed — `examples/io/wc.oro browser`
- compiler output changed — `examples/json/jget.oro browser`
- compiler output changed — `examples/json/jget.oro java`
- compiler output changed — `examples/json/jget.oro windows`
- compiler output changed — `examples/kara/core.oro browser`
- compiler output changed — `examples/kara/core.oro java`
- compiler output changed — `examples/kara/core.oro windows`
- compiler output changed — `examples/lines/ages.oro browser`
- compiler output changed — `examples/lines/ages.oro java`
- compiler output changed — `examples/lines/ages.oro windows`
- compiler output changed — `examples/lines/byhour.oro browser`
- compiler output changed — `examples/lines/byhour.oro java`
- compiler output changed — `examples/lines/byhour.oro windows`
- compiler output changed — `examples/lines/csvcut.oro browser`
- compiler output changed — `examples/lines/csvcut.oro java`
- compiler output changed — `examples/lines/csvcut.oro windows`
- compiler output changed — `examples/lines/grep.oro browser`
- compiler output changed — `examples/lines/grep.oro java`
- compiler output changed — `examples/lines/grep.oro windows`
- compiler output changed — `examples/lines/head.oro browser`
- compiler output changed — `examples/lines/head.oro java`
- compiler output changed — `examples/lines/head.oro windows`
- compiler output changed — `examples/lines/lines.oro browser`
- compiler output changed — `examples/lines/lines.oro java`
- compiler output changed — `examples/lines/lines.oro windows`
- compiler output changed — `examples/lines/shape.oro browser`
- compiler output changed — `examples/lines/shape.oro java`
- compiler output changed — `examples/lines/shape.oro windows`
- compiler output changed — `examples/logic/segment.oro browser`
- compiler output changed — `examples/logic/segment.oro go`
- compiler output changed — `examples/logic/segment.oro java`
- compiler output changed — `examples/logic/windowtext.oro browser`
- compiler output changed — `examples/logic/windowtext.oro go`
- compiler output changed — `examples/logic/windowtext.oro java`
- compiler output changed — `examples/map/dynamic.oro browser`
- compiler output changed — `examples/map/dynamic.oro java`
- compiler output changed — `examples/map/dynamic.oro windows`
- compiler output changed — `examples/map/words.oro browser`
- compiler output changed — `examples/match/runs.oro browser`
- compiler output changed — `examples/match/runs.oro java`
- compiler output changed — `examples/match/runs.oro windows`
- compiler output changed — `examples/modules.oro browser`
- compiler output changed — `examples/modules.oro go`
- compiler output changed — `examples/modules.oro java`
- compiler output changed — `examples/modules.oro windows`
- compiler output changed — `examples/native/divmod-go.oro browser`
- compiler output changed — `examples/native/divmod-go.oro java`
- compiler output changed — `examples/native/divmod-go.oro windows`
- compiler output changed — `examples/native/divmod-java.oro browser`
- compiler output changed — `examples/native/divmod-java.oro go`
- compiler output changed — `examples/native/divmod-java.oro windows`
- compiler output changed — `examples/native/filter-go.oro browser`
- compiler output changed — `examples/native/filter-go.oro java`
- compiler output changed — `examples/native/filter-go.oro windows`
- compiler output changed — `examples/native/find-win.oro browser`
- compiler output changed — `examples/native/find-win.oro go`
- compiler output changed — `examples/native/find-win.oro java`
- compiler output changed — `examples/native/generic-go.oro browser`
- compiler output changed — `examples/native/generic-go.oro java`
- compiler output changed — `examples/native/generic-go.oro windows`
- compiler output changed — `examples/native/generic-java.oro browser`
- compiler output changed — `examples/native/generic-java.oro go`
- compiler output changed — `examples/native/generic-java.oro windows`
- compiler output changed — `examples/native/generic-js.oro go`
- compiler output changed — `examples/native/generic-js.oro java`
- compiler output changed — `examples/native/generic-js.oro windows`
- compiler output changed — `examples/native/header-win.oro browser`
- compiler output changed — `examples/native/header-win.oro go`
- compiler output changed — `examples/native/header-win.oro java`
- compiler output changed — `examples/native/hello-win.oro browser`
- compiler output changed — `examples/native/hello-win.oro go`
- compiler output changed — `examples/native/hello-win.oro java`
- compiler output changed — `examples/native/listview-win.oro browser`
- compiler output changed — `examples/native/listview-win.oro go`
- compiler output changed — `examples/native/listview-win.oro java`
- compiler output changed — `examples/native/report-go.oro browser`
- compiler output changed — `examples/native/report-go.oro java`
- compiler output changed — `examples/native/report-go.oro windows`
- compiler output changed — `examples/native/report-java.oro browser`
- compiler output changed — `examples/native/report-java.oro go`
- compiler output changed — `examples/native/report-java.oro windows`
- compiler output changed — `examples/native/report-js.oro go`
- compiler output changed — `examples/native/report-js.oro java`
- compiler output changed — `examples/native/report-js.oro windows`
- compiler output changed — `examples/native/save-win.oro browser`
- compiler output changed — `examples/native/save-win.oro go`
- compiler output changed — `examples/native/save-win.oro java`
- compiler output changed — `examples/native/shortcircuit-go.oro browser`
- compiler output changed — `examples/native/shortcircuit-go.oro java`
- compiler output changed — `examples/native/shortcircuit-go.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro browser`
- compiler output changed — `examples/native/shortcircuit-win.oro go`
- compiler output changed — `examples/native/shortcircuit-win.oro java`
- compiler output changed — `examples/native/sieve-java.oro browser`
- compiler output changed — `examples/native/sieve-java.oro go`
- compiler output changed — `examples/native/sieve-java.oro windows`
- compiler output changed — `examples/native/sieve-js.oro go`
- compiler output changed — `examples/native/sieve-js.oro java`
- compiler output changed — `examples/native/sieve-js.oro windows`
- compiler output changed — `examples/native/smooth-java.oro browser`
- compiler output changed — `examples/native/smooth-java.oro go`
- compiler output changed — `examples/native/smooth-java.oro windows`
- compiler output changed — `examples/native/smooth-js.oro go`
- compiler output changed — `examples/native/smooth-js.oro java`
- compiler output changed — `examples/native/smooth-js.oro windows`
- compiler output changed — `examples/native/status-win.oro browser`
- compiler output changed — `examples/native/status-win.oro go`
- compiler output changed — `examples/native/status-win.oro java`
- compiler output changed — `examples/native/tail-win.oro browser`
- compiler output changed — `examples/native/tail-win.oro go`
- compiler output changed — `examples/native/tail-win.oro java`
- compiler output changed — `examples/native/wndproc-win.oro browser`
- compiler output changed — `examples/native/wndproc-win.oro go`
- compiler output changed — `examples/native/wndproc-win.oro java`
- compiler output changed — `examples/native/wordcount-go.oro browser`
- compiler output changed — `examples/native/wordcount-go.oro java`
- compiler output changed — `examples/native/wordcount-go.oro windows`
- compiler output changed — `examples/native/wordcount-java.oro browser`
- compiler output changed — `examples/native/wordcount-java.oro go`
- compiler output changed — `examples/native/wordcount-java.oro windows`
- compiler output changed — `examples/native/wordcount-js.oro go`
- compiler output changed — `examples/native/wordcount-js.oro java`
- compiler output changed — `examples/native/wordcount-js.oro windows`
- compiler output changed — `examples/native/wordcount-win.oro go`
- compiler output changed — `examples/num/ledger.oro browser`
- compiler output changed — `examples/os/du.oro browser`
- compiler output changed — `examples/os/du.oro java`
- compiler output changed — `examples/os/du.oro windows`
- compiler output changed — `examples/os/ls.oro browser`
- compiler output changed — `examples/os/ls.oro java`
- compiler output changed — `examples/os/ls.oro windows`
- compiler output changed — `examples/os/tree.oro browser`
- compiler output changed — `examples/os/tree.oro java`
- compiler output changed — `examples/os/tree.oro windows`
- compiler output changed — `examples/os/unzip.oro browser`
- compiler output changed — `examples/os/unzip.oro java`
- compiler output changed — `examples/os/unzip.oro windows`
- compiler output changed — `examples/os/wc-nested.oro browser`
- compiler output changed — `examples/os/wc-nested.oro java`
- compiler output changed — `examples/os/wc-nested.oro windows`
- compiler output changed — `examples/os/wc.oro browser`
- compiler output changed — `examples/os/wc.oro java`
- compiler output changed — `examples/os/wc.oro windows`
- compiler output changed — `examples/page/counter.oro go`
- compiler output changed — `examples/page/counter.oro java`
- compiler output changed — `examples/page/counter.oro windows`
- compiler output changed — `examples/pe/pe.oro browser`
- compiler output changed — `examples/smooth.oro browser`
- compiler output changed — `examples/smooth.oro go`
- compiler output changed — `examples/smooth.oro java`
- compiler output changed — `examples/smooth.oro windows`
- compiler output changed — `examples/sum/parse.oro browser`
- compiler output changed — `examples/sum/parse.oro java`
- compiler output changed — `examples/sum/parse.oro windows`
- compiler output changed — `examples/table/alloc.oro browser`
- compiler output changed — `examples/table/alloc.oro java`
- compiler output changed — `examples/table/alloc.oro windows`
- compiler output changed — `examples/table/certified.oro browser`
- compiler output changed — `examples/table/certified.oro go`
- compiler output changed — `examples/table/certified.oro java`
- compiler output changed — `examples/table/certified.oro windows`
- compiler output changed — `examples/table/dot.oro browser`
- compiler output changed — `examples/table/dot.oro java`
- compiler output changed — `examples/table/dot.oro windows`
- compiler output changed — `examples/table/sieve-win.oro browser`
- compiler output changed — `examples/table/sieve-win.oro go`
- compiler output changed — `examples/table/sieve-win.oro java`
- compiler output changed — `examples/table/sieve.oro browser`
- compiler output changed — `examples/table/sieve.oro java`
- compiler output changed — `examples/table/sieve.oro windows`
- compiler output changed — `examples/tally/tally.oro browser`
- compiler output changed — `examples/tally/tally.oro go`
- compiler output changed — `examples/tally/tally.oro java`
- compiler output changed — `examples/tally/tally.oro windows`
- compiler output changed — `examples/tally/tallyhost/go.oro browser`
- compiler output changed — `examples/tally/tallyhost/go.oro go`
- compiler output changed — `examples/tally/tallyhost/go.oro java`
- compiler output changed — `examples/tally/tallyhost/go.oro windows`
- compiler output changed — `examples/tally/tallyhost/java.oro browser`
- compiler output changed — `examples/tally/tallyhost/java.oro go`
- compiler output changed — `examples/tally/tallyhost/java.oro java`
- compiler output changed — `examples/tally/tallyhost/java.oro windows`
- compiler output changed — `examples/trp/dialogbytes.oro browser`
- compiler output changed — `examples/trp/dialogbytes.oro go`
- compiler output changed — `examples/trp/dialogbytes.oro java`
- compiler output changed — `examples/trp/dialogs.oro browser`
- compiler output changed — `examples/trp/dialogs.oro go`
- compiler output changed — `examples/trp/dialogs.oro java`
- compiler output changed — `examples/trp/document.oro browser`
- compiler output changed — `examples/trp/document.oro go`
- compiler output changed — `examples/trp/document.oro java`
- compiler output changed — `examples/trp/file.oro browser`
- compiler output changed — `examples/trp/file.oro go`
- compiler output changed — `examples/trp/file.oro java`
- compiler output changed — `examples/trp/find.oro browser`
- compiler output changed — `examples/trp/find.oro go`
- compiler output changed — `examples/trp/find.oro java`
- compiler output changed — `examples/trp/font.oro browser`
- compiler output changed — `examples/trp/font.oro go`
- compiler output changed — `examples/trp/font.oro java`
- compiler output changed — `examples/trp/goto.oro browser`
- compiler output changed — `examples/trp/goto.oro go`
- compiler output changed — `examples/trp/goto.oro java`
- compiler output changed — `examples/trp/menus.oro browser`
- compiler output changed — `examples/trp/menus.oro go`
- compiler output changed — `examples/trp/menus.oro java`
- compiler output changed — `examples/trp/printing.oro browser`
- compiler output changed — `examples/trp/printing.oro go`
- compiler output changed — `examples/trp/printing.oro java`
- compiler output changed — `examples/trp/status.oro browser`
- compiler output changed — `examples/trp/status.oro go`
- compiler output changed — `examples/trp/status.oro java`
- compiler output changed — `examples/trp/title.oro browser`
- compiler output changed — `examples/trp/title.oro go`
- compiler output changed — `examples/trp/title.oro java`
- compiler output changed — `examples/trp/trp.oro browser`
- compiler output changed — `examples/trp/trp.oro go`
- compiler output changed — `examples/trp/trp.oro java`
- compiler output changed — `examples/trp/window.oro browser`
- compiler output changed — `examples/trp/window.oro go`
- compiler output changed — `examples/trp/window.oro java`
- compiler output changed — `examples/u128/factorials.oro browser`
- compiler output changed — `examples/u128/factorials.oro java`
- compiler output changed — `examples/u128/factorials.oro windows`
- compiler output changed — `gauntlet/differential/cases/read-loop.oro browser`
- compiler output changed — `gauntlet/differential/cases/text-of.oro browser`
- compiler output changed — `lib/io/go.oro browser`
- compiler output changed — `lib/io/go.oro go`
- compiler output changed — `lib/io/go.oro java`
- compiler output changed — `lib/io/go.oro windows`
- compiler output changed — `lib/io/java.oro browser`
- compiler output changed — `lib/io/java.oro go`
- compiler output changed — `lib/io/java.oro java`
- compiler output changed — `lib/io/java.oro windows`
- compiler output changed — `lib/io/js.oro browser`
- compiler output changed — `lib/io/js.oro go`
- compiler output changed — `lib/io/js.oro java`
- compiler output changed — `lib/io/js.oro windows`
- compiler output changed — `lib/io/windows.oro browser`
- compiler output changed — `lib/io/windows.oro go`
- compiler output changed — `lib/io/windows.oro java`
- compiler output changed — `lib/io/windows.oro windows`
- compiler output changed — `lib/num/vec.oro browser`
- compiler output changed — `lib/num/vec.oro go`
- compiler output changed — `lib/num/vec.oro java`
- compiler output changed — `lib/num/vec.oro windows`
- compiler output changed — `lib/order/go.oro browser`
- compiler output changed — `lib/order/go.oro go`
- compiler output changed — `lib/order/go.oro java`
- compiler output changed — `lib/order/go.oro windows`
- compiler output changed — `lib/order/java.oro browser`
- compiler output changed — `lib/order/java.oro go`
- compiler output changed — `lib/order/java.oro java`
- compiler output changed — `lib/order/java.oro windows`
- compiler output changed — `lib/order/js.oro browser`
- compiler output changed — `lib/order/js.oro go`
- compiler output changed — `lib/order/js.oro java`
- compiler output changed — `lib/order/js.oro windows`
- compiler output changed — `lib/order/lex.oro go`
- compiler output changed — `lib/order/lex.oro java`
- compiler output changed — `lib/order/lex.oro windows`
- compiler output changed — `lib/order/windows.oro browser`
- compiler output changed — `lib/order/windows.oro go`
- compiler output changed — `lib/order/windows.oro java`
- compiler output changed — `lib/order/windows.oro windows`
- compiler output changed — `lib/os.oro browser`
- compiler output changed — `lib/os/go.oro browser`
- compiler output changed — `lib/os/go.oro go`
- compiler output changed — `lib/os/go.oro java`
- compiler output changed — `lib/os/go.oro windows`
- compiler output changed — `lib/os/java.oro browser`
- compiler output changed — `lib/os/java.oro go`
- compiler output changed — `lib/os/java.oro java`
- compiler output changed — `lib/os/java.oro windows`
- compiler output changed — `lib/os/windows.oro browser`
- compiler output changed — `lib/os/windows.oro go`
- compiler output changed — `lib/os/windows.oro java`
- compiler output changed — `lib/os/windows.oro windows`
- compiler output changed — `lib/rt/i686.oro browser`
- compiler output changed — `lib/rt/i686.oro go`
- compiler output changed — `lib/rt/i686.oro java`
- compiler output changed — `lib/rt/i686.oro windows`
- compiler output changed — `lib/win/print.oro browser`
- compiler output changed — `lib/win/print.oro go`
- compiler output changed — `lib/win/print.oro java`

## 2026-12-21 — on cca5d22d, with uncommitted changes

**Reason:** dups and feed, eight new sources; once.oro on windows: a kept function's name hashes its IR, whose cells now say their ranges, the code byte-identical

1240 runs: 871 emitted, 369 refused; 6926 of 6928 integer operations bounded, 1573 of 1605 loops proven. compiler pass, differential pass, tooling pass.

9 change(s):

- emitted text changed — `examples/callbacks/once.oro windows`
- new source — `examples/os/dups.oro browser`
- new source — `examples/os/dups.oro go`
- new source — `examples/os/dups.oro java`
- new source — `examples/os/dups.oro windows`
- new source — `examples/xml/feed.oro browser`
- new source — `examples/xml/feed.oro go`
- new source — `examples/xml/feed.oro java`
- new source — `examples/xml/feed.oro windows`

## 2026-12-21 — on df52be49, with uncommitted changes

**Reason:** a table's length is numbered (equality-research): 13 windows files, the names of kept functions alone, which hash their IR, and so their order; the same lines, names aside

1240 runs: 871 emitted, 369 refused; 6926 of 6928 integer operations bounded, 1573 of 1605 loops proven. compiler pass, differential pass, tooling pass.

13 change(s):

- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `gauntlet/differential/cases/eq.oro windows`

## 2026-12-21 — on 4158f16d, with uncommitted changes

**Reason:** peg's fold drops 2 * k >= len(ev), which the parse's promise makes needless: four fewer operations, its values renumbered, and its events' table unsigned, every position proven non-negative

1240 runs: 871 emitted, 369 refused; 6922 of 6924 integer operations bounded, 1573 of 1605 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- emitted text changed — `examples/json/peg.oro browser`
- compiler output changed — `examples/json/peg.oro browser`
- emitted text changed — `examples/json/peg.oro go`
- compiler output changed — `examples/json/peg.oro go`
- emitted text changed — `examples/json/peg.oro java`
- compiler output changed — `examples/json/peg.oro java`
- emitted text changed — `examples/json/peg.oro windows`
- compiler output changed — `examples/json/peg.oro windows`

## 2026-12-21 — on d0ff205a, with uncommitted changes

**Reason:** a refusal and a note name a function as the program does (programnames): 479 compiler outputs, no emitted text

1240 runs: 871 emitted, 369 refused; 6922 of 6924 integer operations bounded, 1573 of 1605 loops proven. compiler pass, differential pass, tooling pass.

479 change(s):

- compiler output changed — `examples/big/fact-limbs.oro browser`
- compiler output changed — `examples/big/fact-limbs.oro go`
- compiler output changed — `examples/big/fact-limbs.oro java`
- compiler output changed — `examples/big/fact-limbs.oro windows`
- compiler output changed — `examples/big/fact.oro browser`
- compiler output changed — `examples/big/fact.oro go`
- compiler output changed — `examples/big/fact.oro java`
- compiler output changed — `examples/big/fact.oro windows`
- compiler output changed — `examples/big/fib.oro browser`
- compiler output changed — `examples/big/fib.oro go`
- compiler output changed — `examples/big/fib.oro java`
- compiler output changed — `examples/big/fib.oro windows`
- compiler output changed — `examples/big/limbs.oro browser`
- compiler output changed — `examples/big/limbs.oro go`
- compiler output changed — `examples/big/limbs.oro java`
- compiler output changed — `examples/big/limbs.oro windows`
- compiler output changed — `examples/big/pair.oro browser`
- compiler output changed — `examples/big/pair.oro go`
- compiler output changed — `examples/big/pair.oro java`
- compiler output changed — `examples/big/pair.oro windows`
- compiler output changed — `examples/big/partitions.oro browser`
- compiler output changed — `examples/big/partitions.oro go`
- compiler output changed — `examples/big/partitions.oro java`
- compiler output changed — `examples/big/partitions.oro windows`
- compiler output changed — `examples/big/pidigits.oro browser`
- compiler output changed — `examples/big/pidigits.oro go`
- compiler output changed — `examples/big/pidigits.oro java`
- compiler output changed — `examples/big/pidigits.oro windows`
- compiler output changed — `examples/big/popcount.oro browser`
- compiler output changed — `examples/big/popcount.oro go`
- compiler output changed — `examples/big/popcount.oro java`
- compiler output changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/power.oro browser`
- compiler output changed — `examples/big/power.oro go`
- compiler output changed — `examples/big/power.oro java`
- compiler output changed — `examples/big/power.oro windows`
- compiler output changed — `examples/big/render.oro browser`
- compiler output changed — `examples/big/render.oro go`
- compiler output changed — `examples/big/render.oro java`
- compiler output changed — `examples/big/render.oro windows`
- compiler output changed — `examples/big/stein.oro browser`
- compiler output changed — `examples/big/stein.oro go`
- compiler output changed — `examples/big/stein.oro java`
- compiler output changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/callbacks/allwindows.oro windows`
- compiler output changed — `examples/callbacks/caesar.oro go`
- compiler output changed — `examples/callbacks/csort.oro browser`
- compiler output changed — `examples/callbacks/csort.oro go`
- compiler output changed — `examples/callbacks/csort.oro java`
- compiler output changed — `examples/callbacks/csort.oro windows`
- compiler output changed — `examples/callbacks/dyck.oro browser`
- compiler output changed — `examples/callbacks/horner.oro browser`
- compiler output changed — `examples/callbacks/horner.oro go`
- compiler output changed — `examples/callbacks/horner.oro java`
- compiler output changed — `examples/callbacks/horner.oro windows`
- compiler output changed — `examples/callbacks/kadane.oro java`
- compiler output changed — `examples/callbacks/once.oro windows`
- compiler output changed — `examples/callbacks/prefix.oro go`
- compiler output changed — `examples/callbacks/quantifiers.oro browser`
- compiler output changed — `examples/callbacks/semilattice.oro java`
- compiler output changed — `examples/callbacks/visitor.oro windows`
- compiler output changed — `examples/case/calendar.oro browser`
- compiler output changed — `examples/case/calendar.oro go`
- compiler output changed — `examples/case/calendar.oro java`
- compiler output changed — `examples/case/calendar.oro windows`
- compiler output changed — `examples/codec/b64.oro go`
- compiler output changed — `examples/codec/base64law.oro browser`
- compiler output changed — `examples/codec/base64law.oro go`
- compiler output changed — `examples/codec/base64law.oro java`
- compiler output changed — `examples/codec/base64law.oro windows`
- compiler output changed — `examples/errors/expect.oro browser`
- compiler output changed — `examples/errors/expect.oro go`
- compiler output changed — `examples/errors/expect.oro java`
- compiler output changed — `examples/errors/expect.oro windows`
- compiler output changed — `examples/errors/ignore.oro windows`
- compiler output changed — `examples/errors/slots.oro browser`
- compiler output changed — `examples/errors/slots.oro go`
- compiler output changed — `examples/errors/slots.oro java`
- compiler output changed — `examples/errors/slots.oro windows`
- compiler output changed — `examples/hash/crc32.oro go`
- compiler output changed — `examples/hash/crc32.oro java`
- compiler output changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/fnv.oro go`
- compiler output changed — `examples/hash/fnv.oro java`
- compiler output changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/hash/random.oro browser`
- compiler output changed — `examples/hash/random.oro go`
- compiler output changed — `examples/hash/random.oro java`
- compiler output changed — `examples/hash/random.oro windows`
- compiler output changed — `examples/hash/sha256sum.oro go`
- compiler output changed — `examples/hello.oro go`
- compiler output changed — `examples/image/shrink.oro go`
- compiler output changed — `examples/int/collatz.oro go`
- compiler output changed — `examples/int/digit-sum.oro go`
- compiler output changed — `examples/int/fib.oro go`
- compiler output changed — `examples/int/gcd.oro go`
- compiler output changed — `examples/int/power.oro go`
- compiler output changed — `examples/int/sum-range.oro go`
- compiler output changed — `examples/io/cmp.oro go`
- compiler output changed — `examples/io/cmp.oro java`
- compiler output changed — `examples/io/cmp.oro windows`
- compiler output changed — `examples/io/count.oro go`
- compiler output changed — `examples/io/count.oro java`
- compiler output changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/freq.oro go`
- compiler output changed — `examples/io/freq.oro java`
- compiler output changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro go`
- compiler output changed — `examples/io/jsonfmt.oro java`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/roundtrip.oro go`
- compiler output changed — `examples/io/roundtrip.oro java`
- compiler output changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/wc.oro go`
- compiler output changed — `examples/io/wc.oro java`
- compiler output changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/json/jget.oro go`
- compiler output changed — `examples/json/peg.oro browser`
- compiler output changed — `examples/json/peg.oro go`
- compiler output changed — `examples/json/peg.oro java`
- compiler output changed — `examples/json/peg.oro windows`
- compiler output changed — `examples/json/tokenize.oro browser`
- compiler output changed — `examples/json/tokenize.oro go`
- compiler output changed — `examples/json/tokenize.oro java`
- compiler output changed — `examples/json/tokenize.oro windows`
- compiler output changed — `examples/json/tree.oro browser`
- compiler output changed — `examples/json/tree.oro go`
- compiler output changed — `examples/json/tree.oro java`
- compiler output changed — `examples/json/tree.oro windows`
- compiler output changed — `examples/kara/core.oro go`
- compiler output changed — `examples/kara/workspace.oro browser`
- compiler output changed — `examples/kara/workspace.oro go`
- compiler output changed — `examples/kara/workspace.oro java`
- compiler output changed — `examples/kara/workspace.oro windows`
- compiler output changed — `examples/lines/ages.oro go`
- compiler output changed — `examples/lines/byhour.oro go`
- compiler output changed — `examples/lines/csvcut.oro go`
- compiler output changed — `examples/lines/grep.oro go`
- compiler output changed — `examples/lines/head.oro go`
- compiler output changed — `examples/lines/lines.oro go`
- compiler output changed — `examples/lines/shape.oro go`
- compiler output changed — `examples/logic/anagram.oro browser`
- compiler output changed — `examples/logic/anagram.oro go`
- compiler output changed — `examples/logic/anagram.oro java`
- compiler output changed — `examples/logic/anagram.oro windows`
- compiler output changed — `examples/logic/bsearch.oro browser`
- compiler output changed — `examples/logic/bsearch.oro go`
- compiler output changed — `examples/logic/bsearch.oro java`
- compiler output changed — `examples/logic/bsearch.oro windows`
- compiler output changed — `examples/logic/cards.oro browser`
- compiler output changed — `examples/logic/cards.oro go`
- compiler output changed — `examples/logic/cards.oro java`
- compiler output changed — `examples/logic/cards.oro windows`
- compiler output changed — `examples/logic/eratosthenes.oro browser`
- compiler output changed — `examples/logic/eratosthenes.oro go`
- compiler output changed — `examples/logic/eratosthenes.oro java`
- compiler output changed — `examples/logic/eratosthenes.oro windows`
- compiler output changed — `examples/logic/horner.oro browser`
- compiler output changed — `examples/logic/horner.oro go`
- compiler output changed — `examples/logic/horner.oro java`
- compiler output changed — `examples/logic/horner.oro windows`
- compiler output changed — `examples/logic/leap.oro windows`
- compiler output changed — `examples/logic/lookup.oro browser`
- compiler output changed — `examples/logic/lookup.oro go`
- compiler output changed — `examples/logic/lookup.oro java`
- compiler output changed — `examples/logic/lookup.oro windows`
- compiler output changed — `examples/logic/maximum.oro browser`
- compiler output changed — `examples/logic/maximum.oro go`
- compiler output changed — `examples/logic/maximum.oro java`
- compiler output changed — `examples/logic/maximum.oro windows`
- compiler output changed — `examples/logic/merge.oro browser`
- compiler output changed — `examples/logic/merge.oro go`
- compiler output changed — `examples/logic/merge.oro java`
- compiler output changed — `examples/logic/merge.oro windows`
- compiler output changed — `examples/logic/midpoint.oro windows`
- compiler output changed — `examples/logic/msort.oro browser`
- compiler output changed — `examples/logic/msort.oro go`
- compiler output changed — `examples/logic/msort.oro java`
- compiler output changed — `examples/logic/msort.oro windows`
- compiler output changed — `examples/logic/segment.oro windows`
- compiler output changed — `examples/logic/sorted.oro windows`
- compiler output changed — `examples/logic/sum.oro browser`
- compiler output changed — `examples/logic/sum.oro go`
- compiler output changed — `examples/logic/sum.oro java`
- compiler output changed — `examples/logic/sum.oro windows`
- compiler output changed — `examples/logic/windowtext.oro windows`
- compiler output changed — `examples/map/catalan.oro browser`
- compiler output changed — `examples/map/catalan.oro go`
- compiler output changed — `examples/map/catalan.oro java`
- compiler output changed — `examples/map/catalan.oro windows`
- compiler output changed — `examples/map/collatz.oro browser`
- compiler output changed — `examples/map/collatz.oro go`
- compiler output changed — `examples/map/collatz.oro java`
- compiler output changed — `examples/map/collatz.oro windows`
- compiler output changed — `examples/map/dynamic.oro go`
- compiler output changed — `examples/map/hailstone.oro browser`
- compiler output changed — `examples/map/hailstone.oro go`
- compiler output changed — `examples/map/hailstone.oro java`
- compiler output changed — `examples/map/hailstone.oro windows`
- compiler output changed — `examples/map/twosum.oro browser`
- compiler output changed — `examples/map/twosum.oro go`
- compiler output changed — `examples/map/twosum.oro java`
- compiler output changed — `examples/map/twosum.oro windows`
- compiler output changed — `examples/map/words.oro go`
- compiler output changed — `examples/map/words.oro java`
- compiler output changed — `examples/map/words.oro windows`
- compiler output changed — `examples/match/runs.oro go`
- compiler output changed — `examples/native/centroid.oro browser`
- compiler output changed — `examples/native/centroid.oro go`
- compiler output changed — `examples/native/centroid.oro java`
- compiler output changed — `examples/native/centroid.oro windows`
- compiler output changed — `examples/native/divmod-go.oro go`
- compiler output changed — `examples/native/divmod-java.oro java`
- compiler output changed — `examples/native/dot.oro browser`
- compiler output changed — `examples/native/dot.oro go`
- compiler output changed — `examples/native/dot.oro java`
- compiler output changed — `examples/native/dot.oro windows`
- compiler output changed — `examples/native/filter-go.oro go`
- compiler output changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/generic-go.oro go`
- compiler output changed — `examples/native/generic-java.oro java`
- compiler output changed — `examples/native/generic-js.oro browser`
- compiler output changed — `examples/native/generic-win.oro browser`
- compiler output changed — `examples/native/generic-win.oro go`
- compiler output changed — `examples/native/generic-win.oro java`
- compiler output changed — `examples/native/generic-win.oro windows`
- compiler output changed — `examples/native/header-win.oro windows`
- compiler output changed — `examples/native/hello-win.oro windows`
- compiler output changed — `examples/native/listview-win.oro windows`
- compiler output changed — `examples/native/report-go.oro go`
- compiler output changed — `examples/native/report-java.oro java`
- compiler output changed — `examples/native/report-js.oro browser`
- compiler output changed — `examples/native/save-win.oro windows`
- compiler output changed — `examples/native/search.oro browser`
- compiler output changed — `examples/native/search.oro go`
- compiler output changed — `examples/native/search.oro java`
- compiler output changed — `examples/native/search.oro windows`
- compiler output changed — `examples/native/shortcircuit-go.oro go`
- compiler output changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/sieve-java.oro java`
- compiler output changed — `examples/native/sieve-js.oro browser`
- compiler output changed — `examples/native/smooth-go.oro browser`
- compiler output changed — `examples/native/smooth-go.oro go`
- compiler output changed — `examples/native/smooth-go.oro java`
- compiler output changed — `examples/native/smooth-go.oro windows`
- compiler output changed — `examples/native/smooth-java.oro java`
- compiler output changed — `examples/native/smooth-js.oro browser`
- compiler output changed — `examples/native/status-win.oro windows`
- compiler output changed — `examples/native/tail-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro windows`
- compiler output changed — `examples/native/wordcount-go.oro go`
- compiler output changed — `examples/native/wordcount-java.oro java`
- compiler output changed — `examples/native/wordcount-js.oro browser`
- compiler output changed — `examples/native/wordcount-win.oro browser`
- compiler output changed — `examples/native/wordcount-win.oro go`
- compiler output changed — `examples/native/wordcount-win.oro java`
- compiler output changed — `examples/native/wordcount-win.oro windows`
- compiler output changed — `examples/num/cash.oro browser`
- compiler output changed — `examples/num/cash.oro go`
- compiler output changed — `examples/num/cash.oro java`
- compiler output changed — `examples/num/cash.oro windows`
- compiler output changed — `examples/num/closest.oro browser`
- compiler output changed — `examples/num/closest.oro go`
- compiler output changed — `examples/num/closest.oro java`
- compiler output changed — `examples/num/closest.oro windows`
- compiler output changed — `examples/num/heron.oro browser`
- compiler output changed — `examples/num/heron.oro go`
- compiler output changed — `examples/num/heron.oro java`
- compiler output changed — `examples/num/heron.oro windows`
- compiler output changed — `examples/num/ledger.oro go`
- compiler output changed — `examples/num/ledger.oro java`
- compiler output changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ybc7289.oro browser`
- compiler output changed — `examples/num/ybc7289.oro go`
- compiler output changed — `examples/num/ybc7289.oro java`
- compiler output changed — `examples/num/ybc7289.oro windows`
- compiler output changed — `examples/os/du.oro go`
- compiler output changed — `examples/os/dups.oro go`
- compiler output changed — `examples/os/ls.oro go`
- compiler output changed — `examples/os/tree.oro go`
- compiler output changed — `examples/os/unzip.oro go`
- compiler output changed — `examples/os/wc-nested.oro go`
- compiler output changed — `examples/os/wc.oro go`
- compiler output changed — `examples/page/counter.oro browser`
- compiler output changed — `examples/pe/pe.oro go`
- compiler output changed — `examples/pe/pe.oro java`
- compiler output changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/sum/parse.oro go`
- compiler output changed — `examples/table/alloc.oro go`
- compiler output changed — `examples/table/dot.oro go`
- compiler output changed — `examples/table/idot.oro browser`
- compiler output changed — `examples/table/idot.oro go`
- compiler output changed — `examples/table/idot.oro java`
- compiler output changed — `examples/table/idot.oro windows`
- compiler output changed — `examples/table/magic.oro browser`
- compiler output changed — `examples/table/magic.oro go`
- compiler output changed — `examples/table/magic.oro java`
- compiler output changed — `examples/table/magic.oro windows`
- compiler output changed — `examples/table/pascal.oro browser`
- compiler output changed — `examples/table/pascal.oro go`
- compiler output changed — `examples/table/pascal.oro java`
- compiler output changed — `examples/table/pascal.oro windows`
- compiler output changed — `examples/table/shoelace.oro browser`
- compiler output changed — `examples/table/shoelace.oro go`
- compiler output changed — `examples/table/shoelace.oro java`
- compiler output changed — `examples/table/shoelace.oro windows`
- compiler output changed — `examples/table/sieve-win.oro windows`
- compiler output changed — `examples/table/sieve.oro go`
- compiler output changed — `examples/table/sudoku.oro browser`
- compiler output changed — `examples/table/sudoku.oro go`
- compiler output changed — `examples/table/sudoku.oro java`
- compiler output changed — `examples/table/sudoku.oro windows`
- compiler output changed — `examples/trp/dialogbytes.oro windows`
- compiler output changed — `examples/trp/trp.oro windows`
- compiler output changed — `examples/u128/factorials.oro go`
- compiler output changed — `examples/xml/feed.oro go`
- compiler output changed — `gauntlet/differential/cases/ascription-double.oro browser`
- compiler output changed — `gauntlet/differential/cases/ascription-double.oro go`
- compiler output changed — `gauntlet/differential/cases/ascription-double.oro java`
- compiler output changed — `gauntlet/differential/cases/ascription-double.oro windows`
- compiler output changed — `gauntlet/differential/cases/asked.oro browser`
- compiler output changed — `gauntlet/differential/cases/asked.oro go`
- compiler output changed — `gauntlet/differential/cases/asked.oro java`
- compiler output changed — `gauntlet/differential/cases/asked.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro go`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro java`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro go`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro java`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro go`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro java`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro go`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro java`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro go`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro java`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro go`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro java`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro windows`
- compiler output changed — `gauntlet/differential/cases/big-subdiv.oro browser`
- compiler output changed — `gauntlet/differential/cases/big-subdiv.oro go`
- compiler output changed — `gauntlet/differential/cases/big-subdiv.oro java`
- compiler output changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- compiler output changed — `gauntlet/differential/cases/bits-arm.oro browser`
- compiler output changed — `gauntlet/differential/cases/bits-arm.oro go`
- compiler output changed — `gauntlet/differential/cases/bits-arm.oro java`
- compiler output changed — `gauntlet/differential/cases/bits-arm.oro windows`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro browser`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro go`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro java`
- compiler output changed — `gauntlet/differential/cases/bits-edges.oro windows`
- compiler output changed — `gauntlet/differential/cases/bits.oro browser`
- compiler output changed — `gauntlet/differential/cases/bits.oro go`
- compiler output changed — `gauntlet/differential/cases/bits.oro java`
- compiler output changed — `gauntlet/differential/cases/bits.oro windows`
- compiler output changed — `gauntlet/differential/cases/bloch-midpoint.oro browser`
- compiler output changed — `gauntlet/differential/cases/bloch-midpoint.oro go`
- compiler output changed — `gauntlet/differential/cases/bloch-midpoint.oro java`
- compiler output changed — `gauntlet/differential/cases/bloch-midpoint.oro windows`
- compiler output changed — `gauntlet/differential/cases/bytes-table.oro browser`
- compiler output changed — `gauntlet/differential/cases/bytes-table.oro go`
- compiler output changed — `gauntlet/differential/cases/bytes-table.oro java`
- compiler output changed — `gauntlet/differential/cases/bytes-table.oro windows`
- compiler output changed — `gauntlet/differential/cases/codecs.oro browser`
- compiler output changed — `gauntlet/differential/cases/codecs.oro go`
- compiler output changed — `gauntlet/differential/cases/codecs.oro java`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows`
- compiler output changed — `gauntlet/differential/cases/double-word.oro browser`
- compiler output changed — `gauntlet/differential/cases/double-word.oro go`
- compiler output changed — `gauntlet/differential/cases/double-word.oro java`
- compiler output changed — `gauntlet/differential/cases/double-word.oro windows`
- compiler output changed — `gauntlet/differential/cases/eq.oro browser`
- compiler output changed — `gauntlet/differential/cases/eq.oro go`
- compiler output changed — `gauntlet/differential/cases/eq.oro java`
- compiler output changed — `gauntlet/differential/cases/eq.oro windows`
- compiler output changed — `gauntlet/differential/cases/fnv32.oro browser`
- compiler output changed — `gauntlet/differential/cases/fnv32.oro go`
- compiler output changed — `gauntlet/differential/cases/fnv32.oro java`
- compiler output changed — `gauntlet/differential/cases/fnv32.oro windows`
- compiler output changed — `gauntlet/differential/cases/fnv64-fold.oro browser`
- compiler output changed — `gauntlet/differential/cases/fnv64-fold.oro go`
- compiler output changed — `gauntlet/differential/cases/fnv64-fold.oro java`
- compiler output changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- compiler output changed — `gauntlet/differential/cases/fnv64.oro browser`
- compiler output changed — `gauntlet/differential/cases/fnv64.oro go`
- compiler output changed — `gauntlet/differential/cases/fnv64.oro java`
- compiler output changed — `gauntlet/differential/cases/fnv64.oro windows`
- compiler output changed — `gauntlet/differential/cases/int-decimal.oro browser`
- compiler output changed — `gauntlet/differential/cases/int-decimal.oro go`
- compiler output changed — `gauntlet/differential/cases/int-decimal.oro java`
- compiler output changed — `gauntlet/differential/cases/int-decimal.oro windows`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro browser`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro go`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro java`
- compiler output changed — `gauntlet/differential/cases/lent-cell.oro windows`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro browser`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro go`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro java`
- compiler output changed — `gauntlet/differential/cases/lexorder.oro windows`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro browser`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro go`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro java`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- compiler output changed — `gauntlet/differential/cases/mod64.oro browser`
- compiler output changed — `gauntlet/differential/cases/mod64.oro go`
- compiler output changed — `gauntlet/differential/cases/mod64.oro java`
- compiler output changed — `gauntlet/differential/cases/mod64.oro windows`
- compiler output changed — `gauntlet/differential/cases/nonempty.oro browser`
- compiler output changed — `gauntlet/differential/cases/nonempty.oro go`
- compiler output changed — `gauntlet/differential/cases/nonempty.oro java`
- compiler output changed — `gauntlet/differential/cases/nonempty.oro windows`
- compiler output changed — `gauntlet/differential/cases/nulfree.oro browser`
- compiler output changed — `gauntlet/differential/cases/nulfree.oro go`
- compiler output changed — `gauntlet/differential/cases/nulfree.oro java`
- compiler output changed — `gauntlet/differential/cases/nulfree.oro windows`
- compiler output changed — `gauntlet/differential/cases/pairs.oro browser`
- compiler output changed — `gauntlet/differential/cases/pairs.oro go`
- compiler output changed — `gauntlet/differential/cases/pairs.oro java`
- compiler output changed — `gauntlet/differential/cases/pairs.oro windows`
- compiler output changed — `gauntlet/differential/cases/pow-big.oro browser`
- compiler output changed — `gauntlet/differential/cases/pow-big.oro go`
- compiler output changed — `gauntlet/differential/cases/pow-big.oro java`
- compiler output changed — `gauntlet/differential/cases/pow-big.oro windows`
- compiler output changed — `gauntlet/differential/cases/pow.oro browser`
- compiler output changed — `gauntlet/differential/cases/pow.oro go`
- compiler output changed — `gauntlet/differential/cases/pow.oro java`
- compiler output changed — `gauntlet/differential/cases/pow.oro windows`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro browser`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro go`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro java`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro browser`
- compiler output changed — `gauntlet/differential/cases/render.oro go`
- compiler output changed — `gauntlet/differential/cases/render.oro java`
- compiler output changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `gauntlet/differential/cases/rotate-variable.oro browser`
- compiler output changed — `gauntlet/differential/cases/rotate-variable.oro go`
- compiler output changed — `gauntlet/differential/cases/rotate-variable.oro java`
- compiler output changed — `gauntlet/differential/cases/rotate-variable.oro windows`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro browser`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro go`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro java`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro windows`
- compiler output changed — `gauntlet/differential/cases/sort-places.oro browser`
- compiler output changed — `gauntlet/differential/cases/sort-places.oro go`
- compiler output changed — `gauntlet/differential/cases/sort-places.oro java`
- compiler output changed — `gauntlet/differential/cases/sort-places.oro windows`
- compiler output changed — `gauntlet/differential/cases/strpat.oro browser`
- compiler output changed — `gauntlet/differential/cases/strpat.oro go`
- compiler output changed — `gauntlet/differential/cases/strpat.oro java`
- compiler output changed — `gauntlet/differential/cases/strpat.oro windows`
- compiler output changed — `gauntlet/differential/cases/table-eq.oro browser`
- compiler output changed — `gauntlet/differential/cases/table-eq.oro go`
- compiler output changed — `gauntlet/differential/cases/table-eq.oro java`
- compiler output changed — `gauntlet/differential/cases/table-eq.oro windows`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro browser`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro go`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro java`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- compiler output changed — `gauntlet/differential/cases/wide-seed.oro browser`
- compiler output changed — `gauntlet/differential/cases/wide-seed.oro go`
- compiler output changed — `gauntlet/differential/cases/wide-seed.oro java`
- compiler output changed — `gauntlet/differential/cases/wide-seed.oro windows`
- compiler output changed — `lib/num/u128.oro browser`
- compiler output changed — `lib/num/u128.oro go`
- compiler output changed — `lib/num/u128.oro java`
- compiler output changed — `lib/num/u128.oro windows`
- compiler output changed — `lib/win/print.oro windows`

## 2026-12-21 — on 407534e5, with uncommitted changes

**Reason:** gz and tarc, eight new sources

1248 runs: 873 emitted, 375 refused; 6922 of 6924 integer operations bounded, 1573 of 1605 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- new source — `examples/io/gz.oro browser`
- new source — `examples/io/gz.oro go`
- new source — `examples/io/gz.oro java`
- new source — `examples/io/gz.oro windows`
- new source — `examples/os/tarc.oro browser`
- new source — `examples/os/tarc.oro go`
- new source — `examples/os/tarc.oro java`
- new source — `examples/os/tarc.oro windows`

## 2026-12-21 — on ae2109c2, with uncommitted changes

**Reason:** urls and lc, eight new sources

1256 runs: 875 emitted, 381 refused; 6932 of 6934 integer operations bounded, 1576 of 1608 loops proven. compiler pass, differential pass, tooling pass.

8 change(s):

- new source — `examples/io/lc.oro browser`
- new source — `examples/io/lc.oro go`
- new source — `examples/io/lc.oro java`
- new source — `examples/io/lc.oro windows`
- new source — `examples/net/urls.oro browser`
- new source — `examples/net/urls.oro go`
- new source — `examples/net/urls.oro java`
- new source — `examples/net/urls.oro windows`

## 2026-12-21 — on d54197d1, with uncommitted changes

**Reason:** feed reads each text by its window into its field's buffer, Write([]byte(c)) where it wrote WriteString(string(c)), the connection graph's (conngraph); the other targets' notes alone

1256 runs: 875 emitted, 381 refused; 6932 of 6934 integer operations bounded, 1576 of 1608 loops proven. compiler pass, differential pass, tooling pass.

4 change(s):

- compiler output changed — `examples/xml/feed.oro browser`
- emitted text changed — `examples/xml/feed.oro go`
- compiler output changed — `examples/xml/feed.oro java`
- compiler output changed — `examples/xml/feed.oro windows`

## 2026-12-21 — on 96046929, with uncommitted changes

**Reason:** erasedthe-2026-12-21: an erased ascription keeps its range, so 8 windows files gain nuw on adds whose operands are proven nonnegative (popcount, stein, mod64, wide-seed and their differential cases), tail-win's lines a range 0..17, cash a function's name; mailhdr-2026-12-21 and b32-2026-12-21: two programs of the corpus, on Go, refused elsewhere for their packages

1264 runs: 877 emitted, 387 refused; 6937 of 6939 integer operations bounded, 1577 of 1609 loops proven. compiler pass, differential pass, tooling pass.

16 change(s):

- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- new source — `examples/codec/b32.oro browser`
- new source — `examples/codec/b32.oro go`
- new source — `examples/codec/b32.oro java`
- new source — `examples/codec/b32.oro windows`
- new source — `examples/mail/mailhdr.oro browser`
- new source — `examples/mail/mailhdr.oro go`
- new source — `examples/mail/mailhdr.oro java`
- new source — `examples/mail/mailhdr.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/wide-seed.oro windows`

## 2026-12-21 — on 89c2f9a6, with uncommitted changes

**Reason:** storechain-2026-12-21: the outliner makes equal constants one parameter, so anagram, dialogbytes and trp's block functions on windows read it once and are renamed; base32law, lib/base32, totp and sig join the corpus, each proven whole

1280 runs: 887 emitted, 393 refused; 8051 of 8053 integer operations bounded, 1612 of 1644 loops proven. compiler pass, differential pass, tooling pass.

19 change(s):

- new source — `examples/codec/base32law.oro browser`
- new source — `examples/codec/base32law.oro go`
- new source — `examples/codec/base32law.oro java`
- new source — `examples/codec/base32law.oro windows`
- new source — `examples/crypto/sig.oro browser`
- new source — `examples/crypto/sig.oro go`
- new source — `examples/crypto/sig.oro java`
- new source — `examples/crypto/sig.oro windows`
- new source — `examples/crypto/totp.oro browser`
- new source — `examples/crypto/totp.oro go`
- new source — `examples/crypto/totp.oro java`
- new source — `examples/crypto/totp.oro windows`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/trp/dialogbytes.oro windows`
- emitted text changed — `examples/trp/trp.oro windows`
- new source — `lib/base32.oro browser`
- new source — `lib/base32.oro go`
- new source — `lib/base32.oro java`
- new source — `lib/base32.oro windows`

## 2026-12-21 — on 0c565eab, with uncommitted changes

**Reason:** TinyRetroPad left the repository (examples/trp and examples/native's save-win and status-win, 60 runs); caret-win and note-win join the corpus, each proven whole

1228 runs: 874 emitted, 354 refused; 7971 of 7973 integer operations bounded, 1596 of 1627 loops proven. compiler pass, differential pass, tooling pass.

68 change(s):

- new source — `examples/native/caret-win.oro browser`
- new source — `examples/native/caret-win.oro go`
- new source — `examples/native/caret-win.oro java`
- new source — `examples/native/caret-win.oro windows`
- new source — `examples/native/note-win.oro browser`
- new source — `examples/native/note-win.oro go`
- new source — `examples/native/note-win.oro java`
- new source — `examples/native/note-win.oro windows`
- source removed — `examples/native/save-win.oro browser`
- source removed — `examples/native/save-win.oro go`
- source removed — `examples/native/save-win.oro java`
- source removed — `examples/native/save-win.oro windows`
- source removed — `examples/native/status-win.oro browser`
- source removed — `examples/native/status-win.oro go`
- source removed — `examples/native/status-win.oro java`
- source removed — `examples/native/status-win.oro windows`
- source removed — `examples/trp/dialogbytes.oro browser`
- source removed — `examples/trp/dialogbytes.oro go`
- source removed — `examples/trp/dialogbytes.oro java`
- source removed — `examples/trp/dialogbytes.oro windows`
- source removed — `examples/trp/dialogs.oro browser`
- source removed — `examples/trp/dialogs.oro go`
- source removed — `examples/trp/dialogs.oro java`
- source removed — `examples/trp/dialogs.oro windows`
- source removed — `examples/trp/document.oro browser`
- source removed — `examples/trp/document.oro go`
- source removed — `examples/trp/document.oro java`
- source removed — `examples/trp/document.oro windows`
- source removed — `examples/trp/file.oro browser`
- source removed — `examples/trp/file.oro go`
- source removed — `examples/trp/file.oro java`
- source removed — `examples/trp/file.oro windows`
- source removed — `examples/trp/find.oro browser`
- source removed — `examples/trp/find.oro go`
- source removed — `examples/trp/find.oro java`
- source removed — `examples/trp/find.oro windows`
- source removed — `examples/trp/font.oro browser`
- source removed — `examples/trp/font.oro go`
- source removed — `examples/trp/font.oro java`
- source removed — `examples/trp/font.oro windows`
- source removed — `examples/trp/goto.oro browser`
- source removed — `examples/trp/goto.oro go`
- source removed — `examples/trp/goto.oro java`
- source removed — `examples/trp/goto.oro windows`
- source removed — `examples/trp/menus.oro browser`
- source removed — `examples/trp/menus.oro go`
- source removed — `examples/trp/menus.oro java`
- source removed — `examples/trp/menus.oro windows`
- source removed — `examples/trp/printing.oro browser`
- source removed — `examples/trp/printing.oro go`
- source removed — `examples/trp/printing.oro java`
- source removed — `examples/trp/printing.oro windows`
- source removed — `examples/trp/status.oro browser`
- source removed — `examples/trp/status.oro go`
- source removed — `examples/trp/status.oro java`
- source removed — `examples/trp/status.oro windows`
- source removed — `examples/trp/title.oro browser`
- source removed — `examples/trp/title.oro go`
- source removed — `examples/trp/title.oro java`
- source removed — `examples/trp/title.oro windows`
- source removed — `examples/trp/trp.oro browser`
- source removed — `examples/trp/trp.oro go`
- source removed — `examples/trp/trp.oro java`
- source removed — `examples/trp/trp.oro windows`
- source removed — `examples/trp/window.oro browser`
- source removed — `examples/trp/window.oro go`
- source removed — `examples/trp/window.oro java`
- source removed — `examples/trp/window.oro windows`

## 2026-12-21 — on 91f274e7, with uncommitted changes

**Reason:** The batch of 2026-12-21: qp on four targets, totp's size of a hash a proof, report's and sieve's text on JavaScript; reviewed at each step, emission unchanged since by the signature of a call and by a name below one taken down

1232 runs: 875 emitted, 357 refused; 7973 of 7975 integer operations bounded, 1597 of 1628 loops proven. compiler pass, differential pass, tooling pass.

10 change(s):

- new source — `examples/codec/qp.oro browser`
- new source — `examples/codec/qp.oro go`
- new source — `examples/codec/qp.oro java`
- new source — `examples/codec/qp.oro windows`
- compiler output changed — `examples/crypto/totp.oro browser`
- emitted text changed — `examples/crypto/totp.oro go`
- compiler output changed — `examples/crypto/totp.oro java`
- compiler output changed — `examples/crypto/totp.oro windows`
- emitted text changed — `examples/native/report-js.oro browser`
- emitted text changed — `examples/native/sieve-js.oro browser`

## 2026-12-22 — on 01446b7f, with uncommitted changes

**Reason:** compile time judged on a quiet machine, the night of 2026-12-22, at 01446b7f

1232 runs: 875 emitted, 357 refused; 7973 of 7975 integer operations bounded, 1597 of 1628 loops proven. compiler pass, differential pass, tooling skip.


4 compile(s) accepted SLOWER — compile time 0.68x the baseline (median of 307 compiles over 300 ms); the calibration 734 ms on one P-core; a second sweep kept 5 of 20 suspect(s); paired serially, each against the compiler its number is of (5fac830 for 4, f862e6f for 1) on logical processor 7, 4 confirmed, gauntlet/differential/cases/wide-seed.oro windows cleared at 0.41x paired; 114 compile(s) read FASTER than the baseline — -accept records those a pair confirms, so a regression back to the old time is caught; the step's phases: sweep 3m28s, second sweep 3m23s, gen of 5fac830 extracted and built 7s, gen of f862e6f extracted and built 7s, 5 pair(s), at most 3 rounds, 1m15s; of 114 faster compile(s), 24 confirmed against the baseline's binary (1c0df52 for 2, 34bdeaf not paired: building gen: exit status 1 # oroboros/ir
ir\plants_gen.go:80:41: undefined: PlantConstantJoinsAsItIs
ir\plants_gen.go:183:41: undefined: PlantJoinsForBuffersAlone, 4ae74a0 for 2, 62e43c3 for 1, 6868119 for 1, ae4f4d5 for 2, b2aba38 for 14, c5293ca for 8), examples/callbacks/kadane.oro java not faster at 0.44x paired, examples/io/cmp.oro java not faster at 0.38x paired, examples/io/jsonfmt.oro java not faster at 0.50x paired, examples/lines/shape.oro go not faster at 0.46x paired, examples/logic/cards.oro browser not faster at 0.00x paired, examples/logic/cards.oro java not faster at 0.00x paired, examples/logic/cards.oro windows not faster at 0.00x paired, examples/logic/windowtext.oro windows not faster at 0.55x paired, examples/map/twosum.oro java not faster at 0.50x paired, gauntlet/differential/cases/sort-places.oro windows not faster at 0.00x paired:

- `lib/grammar.oro go` 250 → 1890 ms, 7.56x; paired 156 → 1187 ms, 7.60x
- `lib/grammar.oro browser` 46 → 1531 ms, 33.29x; paired 31 → 1031 ms, 33.00x
- `lib/grammar.oro java` 109 → 1390 ms, 12.76x; paired 46 → 1046 ms, 22.33x
- `lib/grammar.oro windows` 187 → 1796 ms, 9.61x; paired 78 → 1125 ms, 14.40x

24 compile(s) recorded FASTER, each confirmed by a pair:

- `examples/big/fib.oro windows` 3328 → 578 ms, 0.41x; paired 1453 → 468 ms, 0.32x
- `examples/big/pair.oro windows` 8796 → 3125 ms, 0.62x; paired 3750 → 2046 ms, 0.55x
- `examples/big/partitions.oro windows` 36218 → 14296 ms, 0.66x; paired 21984 → 9359 ms, 0.43x
- `examples/big/popcount.oro windows` 90406 → 17421 ms, 0.31x; paired 32671 → 10609 ms, 0.32x
- `examples/codec/base64law.oro go` 34828 → 6328 ms, 0.31x; paired 14968 → 4203 ms, 0.28x
- `examples/codec/base64law.oro browser` 35187 → 7390 ms, 0.31x; paired 15109 → 4093 ms, 0.27x
- `examples/codec/base64law.oro java` 34625 → 6671 ms, 0.29x; paired 15046 → 3843 ms, 0.26x
- `examples/codec/base64law.oro windows` 71046 → 16093 ms, 0.33x; paired 30750 → 8984 ms, 0.29x
- `examples/io/freq.oro java` 27906 → 10765 ms, 0.59x; paired 11500 → 6625 ms, 0.58x
- `examples/map/catalan.oro windows` 44704 → 17859 ms, 0.63x; paired 27500 → 10718 ms, 0.39x
- `examples/map/collatz.oro windows` 2859 → 875 ms, 0.50x; paired 1453 → 437 ms, 0.30x
- `examples/native/generic-win.oro windows` 2750 → 750 ms, 0.54x; paired 1593 → 531 ms, 0.33x
- `examples/num/ledger.oro java` 1125 → 234 ms, 0.45x; paired 546 → 171 ms, 0.31x
- `examples/pe/pe.oro windows` 16093 → 6015 ms, 0.59x; paired 5734 → 3328 ms, 0.58x
- `examples/table/pascal.oro windows` 34437 → 14421 ms, 0.65x; paired 21281 → 9187 ms, 0.43x
- `gauntlet/differential/cases/big-kara.oro browser` 2125 → 750 ms, 0.60x; paired 843 → 406 ms, 0.48x
- `gauntlet/differential/cases/big-kara.oro java` 2022 → 796 ms, 0.66x; paired 953 → 390 ms, 0.41x
- `gauntlet/differential/cases/big-sqr.oro browser` 1843 → 593 ms, 0.64x; paired 671 → 328 ms, 0.49x
- `gauntlet/differential/cases/big-sqr.oro java` 1874 → 593 ms, 0.64x; paired 750 → 343 ms, 0.46x
- `gauntlet/differential/cases/render.oro windows` 2312 → 937 ms, 0.62x; paired 1140 → 546 ms, 0.48x
- `lib/base64.oro go` 28437 → 3093 ms, 0.16x; paired 11953 → 1687 ms, 0.14x
- `lib/base64.oro browser` 27671 → 2437 ms, 0.17x; paired 12125 → 1500 ms, 0.12x
- `lib/base64.oro java` 28171 → 2781 ms, 0.20x; paired 12187 → 1515 ms, 0.12x
- `lib/base64.oro windows` 28890 → 2281 ms, 0.15x; paired 12156 → 1625 ms, 0.13x

1 compile-time entr(ies) corrected, each cleared by a pair:

- `gauntlet/differential/cases/wide-seed.oro windows` 2171 → 10250 ms; paired 16140 → 6625 ms, 0.41x

## 2026-12-22 — on 5398fdd0, with uncommitted changes

**Reason:** The merge of ADR 0261 and 0262: postings, near, longest, occur, linkrev, packet, paste and lib/hamming new on four targets; table-eq on the browser and windows, a round no run enters computes nothing (deadarms-2026-12-22)

1264 runs: 892 emitted, 372 refused; 8097 of 8099 integer operations bounded, 1638 of 1672 loops proven. compiler pass, differential pass, tooling pass.

34 change(s):

- new source — `examples/clip/paste.oro browser`
- new source — `examples/clip/paste.oro go`
- new source — `examples/clip/paste.oro java`
- new source — `examples/clip/paste.oro windows`
- new source — `examples/codec/postings.oro browser`
- new source — `examples/codec/postings.oro go`
- new source — `examples/codec/postings.oro java`
- new source — `examples/codec/postings.oro windows`
- new source — `examples/hash/near.oro browser`
- new source — `examples/hash/near.oro go`
- new source — `examples/hash/near.oro java`
- new source — `examples/hash/near.oro windows`
- new source — `examples/lines/longest.oro browser`
- new source — `examples/lines/longest.oro go`
- new source — `examples/lines/longest.oro java`
- new source — `examples/lines/longest.oro windows`
- new source — `examples/lines/occur.oro browser`
- new source — `examples/lines/occur.oro go`
- new source — `examples/lines/occur.oro java`
- new source — `examples/lines/occur.oro windows`
- new source — `examples/logic/linkrev.oro browser`
- new source — `examples/logic/linkrev.oro go`
- new source — `examples/logic/linkrev.oro java`
- new source — `examples/logic/linkrev.oro windows`
- new source — `gauntlet/differential/cases/packet.oro browser`
- new source — `gauntlet/differential/cases/packet.oro go`
- new source — `gauntlet/differential/cases/packet.oro java`
- new source — `gauntlet/differential/cases/packet.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro browser`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- new source — `lib/hamming.oro browser`
- new source — `lib/hamming.oro go`
- new source — `lib/hamming.oro java`
- new source — `lib/hamming.oro windows`

## 2026-12-22 — on c0b478a1, with uncommitted changes

**Reason:** Go's library joined: the eight branches' new programs on four targets; shrink on Go writes a pure call's answer where it is used, the machine code the same; no other text, outcome or refusal of an older program

1540 runs: 961 emitted, 579 refused; 8432 of 8434 integer operations bounded, 1765 of 1812 loops proven. compiler pass, differential pass, tooling pass.

277 change(s):

- new source — `examples/crypto/dgst.oro browser`
- new source — `examples/crypto/dgst.oro go`
- new source — `examples/crypto/dgst.oro java`
- new source — `examples/crypto/dgst.oro windows`
- new source — `examples/crypto/dsaverify.oro browser`
- new source — `examples/crypto/dsaverify.oro go`
- new source — `examples/crypto/dsaverify.oro java`
- new source — `examples/crypto/dsaverify.oro windows`
- new source — `examples/crypto/ecpub.oro browser`
- new source — `examples/crypto/ecpub.oro go`
- new source — `examples/crypto/ecpub.oro java`
- new source — `examples/crypto/ecpub.oro windows`
- new source — `examples/crypto/etag.oro browser`
- new source — `examples/crypto/etag.oro go`
- new source — `examples/crypto/etag.oro java`
- new source — `examples/crypto/etag.oro windows`
- new source — `examples/crypto/letter.oro browser`
- new source — `examples/crypto/letter.oro go`
- new source — `examples/crypto/letter.oro java`
- new source — `examples/crypto/letter.oro windows`
- new source — `examples/crypto/mkcert.oro browser`
- new source — `examples/crypto/mkcert.oro go`
- new source — `examples/crypto/mkcert.oro java`
- new source — `examples/crypto/mkcert.oro windows`
- new source — `examples/crypto/oldenc.oro browser`
- new source — `examples/crypto/oldenc.oro go`
- new source — `examples/crypto/oldenc.oro java`
- new source — `examples/crypto/oldenc.oro windows`
- new source — `examples/crypto/seal.oro browser`
- new source — `examples/crypto/seal.oro go`
- new source — `examples/crypto/seal.oro java`
- new source — `examples/crypto/seal.oro windows`
- new source — `examples/crypto/sha3log.oro browser`
- new source — `examples/crypto/sha3log.oro go`
- new source — `examples/crypto/sha3log.oro java`
- new source — `examples/crypto/sha3log.oro windows`
- new source — `examples/db/migrate.oro browser`
- new source — `examples/db/migrate.oro go`
- new source — `examples/db/migrate.oro java`
- new source — `examples/db/migrate.oro windows`
- new source — `examples/gosrc/api.oro browser`
- new source — `examples/gosrc/api.oro go`
- new source — `examples/gosrc/api.oro java`
- new source — `examples/gosrc/api.oro windows`
- new source — `examples/gosrc/fmtcheck.oro browser`
- new source — `examples/gosrc/fmtcheck.oro go`
- new source — `examples/gosrc/fmtcheck.oro java`
- new source — `examples/gosrc/fmtcheck.oro windows`
- new source — `examples/gosrc/godoc.oro browser`
- new source — `examples/gosrc/godoc.oro go`
- new source — `examples/gosrc/godoc.oro java`
- new source — `examples/gosrc/godoc.oro windows`
- new source — `examples/gosrc/imports.oro browser`
- new source — `examples/gosrc/imports.oro go`
- new source — `examples/gosrc/imports.oro java`
- new source — `examples/gosrc/imports.oro windows`
- new source — `examples/gosrc/nodes.oro browser`
- new source — `examples/gosrc/nodes.oro go`
- new source — `examples/gosrc/nodes.oro java`
- new source — `examples/gosrc/nodes.oro windows`
- new source — `examples/gosrc/rpn.oro browser`
- new source — `examples/gosrc/rpn.oro go`
- new source — `examples/gosrc/rpn.oro java`
- new source — `examples/gosrc/rpn.oro windows`
- new source — `examples/gosrc/tags.oro browser`
- new source — `examples/gosrc/tags.oro go`
- new source — `examples/gosrc/tags.oro java`
- new source — `examples/gosrc/tags.oro windows`
- new source — `examples/gosrc/tokens.oro browser`
- new source — `examples/gosrc/tokens.oro go`
- new source — `examples/gosrc/tokens.oro java`
- new source — `examples/gosrc/tokens.oro windows`
- new source — `examples/gosrc/undoc.oro browser`
- new source — `examples/gosrc/undoc.oro go`
- new source — `examples/gosrc/undoc.oro java`
- new source — `examples/gosrc/undoc.oro windows`
- new source — `examples/image/avatar.oro browser`
- new source — `examples/image/avatar.oro go`
- new source — `examples/image/avatar.oro java`
- new source — `examples/image/avatar.oro windows`
- new source — `examples/image/flipbook.oro browser`
- new source — `examples/image/flipbook.oro go`
- new source — `examples/image/flipbook.oro java`
- new source — `examples/image/flipbook.oro windows`
- new source — `examples/image/levels.oro browser`
- new source — `examples/image/levels.oro go`
- new source — `examples/image/levels.oro java`
- new source — `examples/image/levels.oro windows`
- emitted text changed — `examples/image/shrink.oro go`
- new source — `examples/io/gzkeep.oro browser`
- new source — `examples/io/gzkeep.oro go`
- new source — `examples/io/gzkeep.oro java`
- new source — `examples/io/gzkeep.oro windows`
- new source — `examples/io/objects.oro browser`
- new source — `examples/io/objects.oro go`
- new source — `examples/io/objects.oro java`
- new source — `examples/io/objects.oro windows`
- new source — `examples/json/jlint.oro browser`
- new source — `examples/json/jlint.oro go`
- new source — `examples/json/jlint.oro java`
- new source — `examples/json/jlint.oro windows`
- new source — `examples/json/redact.oro browser`
- new source — `examples/json/redact.oro go`
- new source — `examples/json/redact.oro java`
- new source — `examples/json/redact.oro windows`
- new source — `examples/lines/burst.oro browser`
- new source — `examples/lines/burst.oro go`
- new source — `examples/lines/burst.oro java`
- new source — `examples/lines/burst.oro windows`
- new source — `examples/lines/distinct.oro browser`
- new source — `examples/lines/distinct.oro go`
- new source — `examples/lines/distinct.oro java`
- new source — `examples/lines/distinct.oro windows`
- new source — `examples/lines/hours.oro browser`
- new source — `examples/lines/hours.oro go`
- new source — `examples/lines/hours.oro java`
- new source — `examples/lines/hours.oro windows`
- new source — `examples/lines/places.oro browser`
- new source — `examples/lines/places.oro go`
- new source — `examples/lines/places.oro java`
- new source — `examples/lines/places.oro windows`
- new source — `examples/lines/samelines.oro browser`
- new source — `examples/lines/samelines.oro go`
- new source — `examples/lines/samelines.oro java`
- new source — `examples/lines/samelines.oro windows`
- new source — `examples/lines/uuids.oro browser`
- new source — `examples/lines/uuids.oro go`
- new source — `examples/lines/uuids.oro java`
- new source — `examples/lines/uuids.oro windows`
- new source — `examples/lines/wide.oro browser`
- new source — `examples/lines/wide.oro go`
- new source — `examples/lines/wide.oro java`
- new source — `examples/lines/wide.oro windows`
- new source — `examples/mail/attach.oro browser`
- new source — `examples/mail/attach.oro go`
- new source — `examples/mail/attach.oro java`
- new source — `examples/mail/attach.oro windows`
- new source — `examples/mail/parts.oro browser`
- new source — `examples/mail/parts.oro go`
- new source — `examples/mail/parts.oro java`
- new source — `examples/mail/parts.oro windows`
- new source — `examples/native/dpi-win.oro browser`
- new source — `examples/native/dpi-win.oro go`
- new source — `examples/native/dpi-win.oro java`
- new source — `examples/native/dpi-win.oro windows`
- new source — `examples/net/callrpc.oro browser`
- new source — `examples/net/callrpc.oro go`
- new source — `examples/net/callrpc.oro java`
- new source — `examples/net/callrpc.oro windows`
- new source — `examples/net/fetch.oro browser`
- new source — `examples/net/fetch.oro go`
- new source — `examples/net/fetch.oro java`
- new source — `examples/net/fetch.oro windows`
- new source — `examples/net/lookup.oro browser`
- new source — `examples/net/lookup.oro go`
- new source — `examples/net/lookup.oro java`
- new source — `examples/net/lookup.oro windows`
- new source — `examples/net/proxy.oro browser`
- new source — `examples/net/proxy.oro go`
- new source — `examples/net/proxy.oro java`
- new source — `examples/net/proxy.oro windows`
- new source — `examples/net/replay.oro browser`
- new source — `examples/net/replay.oro go`
- new source — `examples/net/replay.oro java`
- new source — `examples/net/replay.oro windows`
- new source — `examples/net/sendmail.oro browser`
- new source — `examples/net/sendmail.oro go`
- new source — `examples/net/sendmail.oro java`
- new source — `examples/net/sendmail.oro windows`
- new source — `examples/net/serve.oro browser`
- new source — `examples/net/serve.oro go`
- new source — `examples/net/serve.oro java`
- new source — `examples/net/serve.oro windows`
- new source — `examples/net/site.oro browser`
- new source — `examples/net/site.oro go`
- new source — `examples/net/site.oro java`
- new source — `examples/net/site.oro windows`
- new source — `examples/net/tcpmap.oro browser`
- new source — `examples/net/tcpmap.oro go`
- new source — `examples/net/tcpmap.oro java`
- new source — `examples/net/tcpmap.oro windows`
- new source — `examples/net/tlscat.oro browser`
- new source — `examples/net/tlscat.oro go`
- new source — `examples/net/tlscat.oro java`
- new source — `examples/net/tlscat.oro windows`
- new source — `examples/net/waitport.oro browser`
- new source — `examples/net/waitport.oro go`
- new source — `examples/net/waitport.oro java`
- new source — `examples/net/waitport.oro windows`
- new source — `examples/num/iq.oro browser`
- new source — `examples/num/iq.oro go`
- new source — `examples/num/iq.oro java`
- new source — `examples/num/iq.oro windows`
- new source — `examples/num/quantile.oro browser`
- new source — `examples/num/quantile.oro go`
- new source — `examples/num/quantile.oro java`
- new source — `examples/num/quantile.oro windows`
- new source — `examples/os/built.oro browser`
- new source — `examples/os/built.oro go`
- new source — `examples/os/built.oro java`
- new source — `examples/os/built.oro windows`
- new source — `examples/os/busy.oro browser`
- new source — `examples/os/busy.oro go`
- new source — `examples/os/busy.oro java`
- new source — `examples/os/busy.oro windows`
- new source — `examples/os/every.oro browser`
- new source — `examples/os/every.oro go`
- new source — `examples/os/every.oro java`
- new source — `examples/os/every.oro windows`
- new source — `examples/os/exe.oro browser`
- new source — `examples/os/exe.oro go`
- new source — `examples/os/exe.oro java`
- new source — `examples/os/exe.oro windows`
- new source — `examples/os/golden.oro browser`
- new source — `examples/os/golden.oro go`
- new source — `examples/os/golden.oro java`
- new source — `examples/os/golden.oro windows`
- new source — `examples/os/tarls.oro browser`
- new source — `examples/os/tarls.oro go`
- new source — `examples/os/tarls.oro java`
- new source — `examples/os/tarls.oro windows`
- new source — `examples/os/ziped.oro browser`
- new source — `examples/os/ziped.oro go`
- new source — `examples/os/ziped.oro java`
- new source — `examples/os/ziped.oro windows`
- new source — `examples/os/zones.oro browser`
- new source — `examples/os/zones.oro go`
- new source — `examples/os/zones.oro java`
- new source — `examples/os/zones.oro windows`
- new source — `examples/runtime/sortlines.oro browser`
- new source — `examples/runtime/sortlines.oro go`
- new source — `examples/runtime/sortlines.oro java`
- new source — `examples/runtime/sortlines.oro windows`
- new source — `examples/runtime/version.oro browser`
- new source — `examples/runtime/version.oro go`
- new source — `examples/runtime/version.oro java`
- new source — `examples/runtime/version.oro windows`
- new source — `examples/testing/cuts.oro browser`
- new source — `examples/testing/cuts.oro go`
- new source — `examples/testing/cuts.oro java`
- new source — `examples/testing/cuts.oro windows`
- new source — `examples/testing/fscheck.oro browser`
- new source — `examples/testing/fscheck.oro go`
- new source — `examples/testing/fscheck.oro java`
- new source — `examples/testing/fscheck.oro windows`
- new source — `examples/testing/speed.oro browser`
- new source — `examples/testing/speed.oro go`
- new source — `examples/testing/speed.oro java`
- new source — `examples/testing/speed.oro windows`
- new source — `examples/text/dict.oro browser`
- new source — `examples/text/dict.oro go`
- new source — `examples/text/dict.oro java`
- new source — `examples/text/dict.oro windows`
- new source — `examples/text/mixed.oro browser`
- new source — `examples/text/mixed.oro go`
- new source — `examples/text/mixed.oro java`
- new source — `examples/text/mixed.oro windows`
- new source — `examples/text/render.oro browser`
- new source — `examples/text/render.oro go`
- new source — `examples/text/render.oro java`
- new source — `examples/text/render.oro windows`
- new source — `examples/text/rows.oro browser`
- new source — `examples/text/rows.oro go`
- new source — `examples/text/rows.oro java`
- new source — `examples/text/rows.oro windows`
- new source — `examples/text/rxinfo.oro browser`
- new source — `examples/text/rxinfo.oro go`
- new source — `examples/text/rxinfo.oro java`
- new source — `examples/text/rxinfo.oro windows`
- new source — `examples/text/todo.oro browser`
- new source — `examples/text/todo.oro go`
- new source — `examples/text/todo.oro java`
- new source — `examples/text/todo.oro windows`
- new source — `examples/text/uses.oro browser`
- new source — `examples/text/uses.oro go`
- new source — `examples/text/uses.oro java`
- new source — `examples/text/uses.oro windows`

## 2026-12-23 — on efd56cd2, with uncommitted changes

**Reason:** Of c0b478a1's plan: enc, older and pace new; every by the wait of a channel; mixed's pair of host types one; on windows the kept definitions named anew, their IR now saying which loops end (ADR 0269), their text the same and in another order; a buffer its rule at every index, and tables of truth values read (fillrule, truthtable); weblog and request new: 8478 of 8480 operations, 1777 of 1826 loops

1560 runs: 966 emitted, 594 refused; 8478 of 8480 integer operations bounded, 1777 of 1826 loops proven. compiler pass, differential pass, tooling pass.

112 change(s):

- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/clip/paste.oro windows`
- emitted text changed — `examples/codec/base32law.oro windows`
- emitted text changed — `examples/codec/base64law.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/hash/random.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- new source — `examples/io/enc.oro browser`
- new source — `examples/io/enc.oro go`
- new source — `examples/io/enc.oro java`
- new source — `examples/io/enc.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/peg.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- new source — `examples/lines/request.oro browser`
- new source — `examples/lines/request.oro go`
- new source — `examples/lines/request.oro java`
- new source — `examples/lines/request.oro windows`
- new source — `examples/lines/weblog.oro browser`
- new source — `examples/lines/weblog.oro go`
- new source — `examples/lines/weblog.oro java`
- new source — `examples/lines/weblog.oro windows`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/linkrev.oro windows`
- emitted text changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/msort.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/caret-win.oro windows`
- emitted text changed — `examples/native/dot.oro windows`
- emitted text changed — `examples/native/dpi-win.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/note-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/os/every.oro browser`
- emitted text changed — `examples/os/every.oro go`
- compiler output changed — `examples/os/every.oro go`
- compiler output changed — `examples/os/every.oro java`
- compiler output changed — `examples/os/every.oro windows`
- new source — `examples/os/older.oro browser`
- new source — `examples/os/older.oro go`
- new source — `examples/os/older.oro java`
- new source — `examples/os/older.oro windows`
- new source — `examples/os/pace.oro browser`
- new source — `examples/os/pace.oro go`
- new source — `examples/os/pace.oro java`
- new source — `examples/os/pace.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- emitted text changed — `examples/text/mixed.oro go`
- emitted text changed — `gauntlet/differential/cases/asked.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/packet.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/sort-places.oro windows`
- emitted text changed — `gauntlet/differential/cases/strpat.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`

## 2026-12-23 — on 4529ddd1, with uncommitted changes

**Reason:** the words that go (ADR 0268), a stored proof, a map's set owed as a table's, a constant with all its digits, a function whose calls may overlap (ADR 0267), an unread load gone, a refusal naming its module: renamings, a store after a table is copied, hits new

1564 runs: 967 emitted, 597 refused; 8479 of 8481 integer operations bounded, 1777 of 1826 loops proven. compiler pass, differential pass, tooling pass.

11 change(s), 3 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text changed — `examples/lines/weblog.oro go`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- new source — `examples/net/hits.oro browser`
- new source — `examples/net/hits.oro go`
- new source — `examples/net/hits.oro java`
- new source — `examples/net/hits.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/lent-cell.oro go`
- emitted text renamed (α) — `gauntlet/differential/cases/lent-cell.oro java`
- emitted text renamed (α) — `gauntlet/differential/cases/lent-cell.oro windows`

## 2026-12-23 — on 410f302d, with uncommitted changes

**Reason:** next at 410f302d: a value in its set wherever it is put, constructors of several parts, Go's library to 8,979 names with 30 programs, every refusal of a program told at once, an index a word by its obligation

1692 runs: 1005 emitted, 687 refused; 8854 of 8856 integer operations bounded, 1833 of 1893 loops proven. compiler pass, differential pass, tooling pass.

585 change(s), 1 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- compiler output changed — `examples/big/render.oro windows`
- compiler output changed — `examples/callbacks/allwindows.oro browser`
- compiler output changed — `examples/callbacks/allwindows.oro go`
- compiler output changed — `examples/callbacks/allwindows.oro java`
- compiler output changed — `examples/callbacks/once.oro browser`
- compiler output changed — `examples/callbacks/once.oro go`
- compiler output changed — `examples/callbacks/once.oro java`
- compiler output changed — `examples/callbacks/visitor.oro browser`
- compiler output changed — `examples/callbacks/visitor.oro go`
- compiler output changed — `examples/callbacks/visitor.oro java`
- compiler output changed — `examples/clip/paste.oro browser`
- compiler output changed — `examples/clip/paste.oro go`
- compiler output changed — `examples/clip/paste.oro java`
- compiler output changed — `examples/codec/b32.oro browser`
- compiler output changed — `examples/codec/b32.oro java`
- compiler output changed — `examples/codec/b32.oro windows`
- compiler output changed — `examples/codec/b64.oro browser`
- compiler output changed — `examples/codec/b64.oro java`
- compiler output changed — `examples/codec/b64.oro windows`
- compiler output changed — `examples/codec/postings.oro browser`
- compiler output changed — `examples/codec/postings.oro java`
- compiler output changed — `examples/codec/postings.oro windows`
- compiler output changed — `examples/codec/qp.oro browser`
- compiler output changed — `examples/codec/qp.oro java`
- compiler output changed — `examples/codec/qp.oro windows`
- new source — `examples/crypto/derdump.oro browser`
- new source — `examples/crypto/derdump.oro go`
- new source — `examples/crypto/derdump.oro java`
- new source — `examples/crypto/derdump.oro windows`
- compiler output changed — `examples/crypto/dgst.oro browser`
- emitted text changed — `examples/crypto/dgst.oro go`
- compiler output changed — `examples/crypto/dgst.oro java`
- compiler output changed — `examples/crypto/dgst.oro windows`
- compiler output changed — `examples/crypto/dsaverify.oro browser`
- compiler output changed — `examples/crypto/dsaverify.oro java`
- compiler output changed — `examples/crypto/dsaverify.oro windows`
- compiler output changed — `examples/crypto/ecpub.oro browser`
- emitted text changed — `examples/crypto/ecpub.oro go`
- compiler output changed — `examples/crypto/ecpub.oro java`
- compiler output changed — `examples/crypto/ecpub.oro windows`
- compiler output changed — `examples/crypto/etag.oro browser`
- compiler output changed — `examples/crypto/etag.oro java`
- compiler output changed — `examples/crypto/etag.oro windows`
- new source — `examples/crypto/exts.oro browser`
- new source — `examples/crypto/exts.oro go`
- new source — `examples/crypto/exts.oro java`
- new source — `examples/crypto/exts.oro windows`
- new source — `examples/crypto/growsum.oro browser`
- new source — `examples/crypto/growsum.oro go`
- new source — `examples/crypto/growsum.oro java`
- new source — `examples/crypto/growsum.oro windows`
- compiler output changed — `examples/crypto/letter.oro browser`
- compiler output changed — `examples/crypto/letter.oro java`
- compiler output changed — `examples/crypto/letter.oro windows`
- compiler output changed — `examples/crypto/mkcert.oro browser`
- emitted text changed — `examples/crypto/mkcert.oro go`
- compiler output changed — `examples/crypto/mkcert.oro java`
- compiler output changed — `examples/crypto/mkcert.oro windows`
- compiler output changed — `examples/crypto/oldenc.oro browser`
- compiler output changed — `examples/crypto/oldenc.oro java`
- compiler output changed — `examples/crypto/oldenc.oro windows`
- compiler output changed — `examples/crypto/seal.oro browser`
- compiler output changed — `examples/crypto/seal.oro java`
- compiler output changed — `examples/crypto/seal.oro windows`
- compiler output changed — `examples/crypto/sha3log.oro browser`
- compiler output changed — `examples/crypto/sha3log.oro java`
- compiler output changed — `examples/crypto/sha3log.oro windows`
- compiler output changed — `examples/crypto/sig.oro browser`
- compiler output changed — `examples/crypto/sig.oro java`
- compiler output changed — `examples/crypto/sig.oro windows`
- compiler output changed — `examples/crypto/totp.oro browser`
- compiler output changed — `examples/crypto/totp.oro java`
- compiler output changed — `examples/crypto/totp.oro windows`
- new source — `examples/db/caps.oro browser`
- new source — `examples/db/caps.oro go`
- new source — `examples/db/caps.oro java`
- new source — `examples/db/caps.oro windows`
- compiler output changed — `examples/db/migrate.oro browser`
- compiler output changed — `examples/db/migrate.oro java`
- compiler output changed — `examples/db/migrate.oro windows`
- compiler output changed — `examples/dot.oro browser`
- compiler output changed — `examples/dot.oro go`
- compiler output changed — `examples/dot.oro java`
- compiler output changed — `examples/dot.oro windows`
- compiler output changed — `examples/gosrc/api.oro browser`
- compiler output changed — `examples/gosrc/api.oro java`
- compiler output changed — `examples/gosrc/api.oro windows`
- compiler output changed — `examples/gosrc/fmtcheck.oro browser`
- compiler output changed — `examples/gosrc/fmtcheck.oro java`
- compiler output changed — `examples/gosrc/fmtcheck.oro windows`
- compiler output changed — `examples/gosrc/godoc.oro browser`
- compiler output changed — `examples/gosrc/godoc.oro java`
- compiler output changed — `examples/gosrc/godoc.oro windows`
- compiler output changed — `examples/gosrc/imports.oro browser`
- compiler output changed — `examples/gosrc/imports.oro java`
- compiler output changed — `examples/gosrc/imports.oro windows`
- compiler output changed — `examples/gosrc/nodes.oro browser`
- compiler output changed — `examples/gosrc/nodes.oro java`
- compiler output changed — `examples/gosrc/nodes.oro windows`
- new source — `examples/gosrc/notes.oro browser`
- new source — `examples/gosrc/notes.oro go`
- new source — `examples/gosrc/notes.oro java`
- new source — `examples/gosrc/notes.oro windows`
- compiler output changed — `examples/gosrc/rpn.oro browser`
- compiler output changed — `examples/gosrc/rpn.oro java`
- compiler output changed — `examples/gosrc/rpn.oro windows`
- compiler output changed — `examples/gosrc/tags.oro browser`
- compiler output changed — `examples/gosrc/tags.oro java`
- compiler output changed — `examples/gosrc/tags.oro windows`
- compiler output changed — `examples/gosrc/tokens.oro browser`
- compiler output changed — `examples/gosrc/tokens.oro java`
- compiler output changed — `examples/gosrc/tokens.oro windows`
- new source — `examples/gosrc/typeck.oro browser`
- new source — `examples/gosrc/typeck.oro go`
- new source — `examples/gosrc/typeck.oro java`
- new source — `examples/gosrc/typeck.oro windows`
- compiler output changed — `examples/gosrc/undoc.oro browser`
- compiler output changed — `examples/gosrc/undoc.oro java`
- compiler output changed — `examples/gosrc/undoc.oro windows`
- compiler output changed — `examples/hash/near.oro browser`
- compiler output changed — `examples/hash/near.oro java`
- compiler output changed — `examples/hash/near.oro windows`
- compiler output changed — `examples/hash/sha256sum.oro browser`
- compiler output changed — `examples/hash/sha256sum.oro java`
- compiler output changed — `examples/hash/sha256sum.oro windows`
- compiler output changed — `examples/hello.oro browser`
- compiler output changed — `examples/hello.oro java`
- compiler output changed — `examples/hello.oro windows`
- compiler output changed — `examples/image/avatar.oro browser`
- compiler output changed — `examples/image/avatar.oro java`
- compiler output changed — `examples/image/avatar.oro windows`
- compiler output changed — `examples/image/flipbook.oro browser`
- compiler output changed — `examples/image/flipbook.oro java`
- compiler output changed — `examples/image/flipbook.oro windows`
- compiler output changed — `examples/image/levels.oro browser`
- compiler output changed — `examples/image/levels.oro java`
- compiler output changed — `examples/image/levels.oro windows`
- compiler output changed — `examples/image/shrink.oro browser`
- compiler output changed — `examples/image/shrink.oro java`
- compiler output changed — `examples/image/shrink.oro windows`
- new source — `examples/image/topng.oro browser`
- new source — `examples/image/topng.oro go`
- new source — `examples/image/topng.oro java`
- new source — `examples/image/topng.oro windows`
- compiler output changed — `examples/int/collatz.oro go`
- compiler output changed — `examples/int/fib.oro go`
- compiler output changed — `examples/int/power.oro go`
- compiler output changed — `examples/io/cmp.oro browser`
- compiler output changed — `examples/io/enc.oro browser`
- compiler output changed — `examples/io/enc.oro java`
- compiler output changed — `examples/io/enc.oro windows`
- compiler output changed — `examples/io/freq.oro browser`
- compiler output changed — `examples/io/gz.oro browser`
- compiler output changed — `examples/io/gz.oro java`
- compiler output changed — `examples/io/gz.oro windows`
- compiler output changed — `examples/io/gzkeep.oro browser`
- compiler output changed — `examples/io/gzkeep.oro java`
- compiler output changed — `examples/io/gzkeep.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro browser`
- compiler output changed — `examples/io/lc.oro browser`
- compiler output changed — `examples/io/lc.oro java`
- compiler output changed — `examples/io/lc.oro windows`
- compiler output changed — `examples/io/objects.oro browser`
- compiler output changed — `examples/io/objects.oro java`
- compiler output changed — `examples/io/objects.oro windows`
- compiler output changed — `examples/io/roundtrip.oro browser`
- compiler output changed — `examples/json/jget.oro browser`
- compiler output changed — `examples/json/jget.oro java`
- compiler output changed — `examples/json/jget.oro windows`
- compiler output changed — `examples/json/jlint.oro browser`
- compiler output changed — `examples/json/jlint.oro java`
- compiler output changed — `examples/json/jlint.oro windows`
- new source — `examples/json/jsoneq.oro browser`
- new source — `examples/json/jsoneq.oro go`
- new source — `examples/json/jsoneq.oro java`
- new source — `examples/json/jsoneq.oro windows`
- compiler output changed — `examples/json/redact.oro browser`
- compiler output changed — `examples/json/redact.oro java`
- compiler output changed — `examples/json/redact.oro windows`
- compiler output changed — `examples/kara/core.oro browser`
- compiler output changed — `examples/kara/core.oro java`
- compiler output changed — `examples/kara/core.oro windows`
- new source — `examples/lines/about.oro browser`
- new source — `examples/lines/about.oro go`
- new source — `examples/lines/about.oro java`
- new source — `examples/lines/about.oro windows`
- compiler output changed — `examples/lines/ages.oro browser`
- compiler output changed — `examples/lines/ages.oro java`
- compiler output changed — `examples/lines/ages.oro windows`
- compiler output changed — `examples/lines/burst.oro browser`
- compiler output changed — `examples/lines/burst.oro java`
- compiler output changed — `examples/lines/burst.oro windows`
- compiler output changed — `examples/lines/byhour.oro browser`
- compiler output changed — `examples/lines/byhour.oro java`
- compiler output changed — `examples/lines/byhour.oro windows`
- compiler output changed — `examples/lines/csvcut.oro browser`
- compiler output changed — `examples/lines/csvcut.oro java`
- compiler output changed — `examples/lines/csvcut.oro windows`
- compiler output changed — `examples/lines/distinct.oro browser`
- compiler output changed — `examples/lines/distinct.oro java`
- compiler output changed — `examples/lines/distinct.oro windows`
- compiler output changed — `examples/lines/grep.oro browser`
- compiler output changed — `examples/lines/grep.oro java`
- compiler output changed — `examples/lines/grep.oro windows`
- compiler output changed — `examples/lines/head.oro browser`
- compiler output changed — `examples/lines/head.oro java`
- compiler output changed — `examples/lines/head.oro windows`
- compiler output changed — `examples/lines/hours.oro browser`
- compiler output changed — `examples/lines/hours.oro java`
- compiler output changed — `examples/lines/hours.oro windows`
- compiler output changed — `examples/lines/lines.oro browser`
- compiler output changed — `examples/lines/lines.oro java`
- compiler output changed — `examples/lines/lines.oro windows`
- compiler output changed — `examples/lines/longest.oro browser`
- compiler output changed — `examples/lines/longest.oro java`
- compiler output changed — `examples/lines/longest.oro windows`
- compiler output changed — `examples/lines/occur.oro browser`
- compiler output changed — `examples/lines/occur.oro java`
- compiler output changed — `examples/lines/occur.oro windows`
- compiler output changed — `examples/lines/places.oro browser`
- compiler output changed — `examples/lines/places.oro java`
- compiler output changed — `examples/lines/places.oro windows`
- compiler output changed — `examples/lines/request.oro browser`
- compiler output changed — `examples/lines/request.oro java`
- compiler output changed — `examples/lines/request.oro windows`
- compiler output changed — `examples/lines/samelines.oro browser`
- compiler output changed — `examples/lines/samelines.oro java`
- compiler output changed — `examples/lines/samelines.oro windows`
- compiler output changed — `examples/lines/shape.oro browser`
- compiler output changed — `examples/lines/shape.oro java`
- compiler output changed — `examples/lines/shape.oro windows`
- new source — `examples/lines/shuffle.oro browser`
- new source — `examples/lines/shuffle.oro go`
- new source — `examples/lines/shuffle.oro java`
- new source — `examples/lines/shuffle.oro windows`
- compiler output changed — `examples/lines/uuids.oro browser`
- compiler output changed — `examples/lines/uuids.oro java`
- compiler output changed — `examples/lines/uuids.oro windows`
- compiler output changed — `examples/lines/weblog.oro browser`
- compiler output changed — `examples/lines/weblog.oro java`
- compiler output changed — `examples/lines/weblog.oro windows`
- compiler output changed — `examples/lines/wide.oro browser`
- compiler output changed — `examples/lines/wide.oro java`
- compiler output changed — `examples/lines/wide.oro windows`
- compiler output changed — `examples/logic/segment.oro browser`
- compiler output changed — `examples/logic/segment.oro go`
- compiler output changed — `examples/logic/segment.oro java`
- compiler output changed — `examples/logic/windowtext.oro browser`
- compiler output changed — `examples/logic/windowtext.oro go`
- compiler output changed — `examples/logic/windowtext.oro java`
- compiler output changed — `examples/mail/attach.oro browser`
- compiler output changed — `examples/mail/attach.oro java`
- compiler output changed — `examples/mail/attach.oro windows`
- compiler output changed — `examples/mail/mailhdr.oro browser`
- compiler output changed — `examples/mail/mailhdr.oro java`
- compiler output changed — `examples/mail/mailhdr.oro windows`
- compiler output changed — `examples/mail/parts.oro browser`
- compiler output changed — `examples/mail/parts.oro java`
- compiler output changed — `examples/mail/parts.oro windows`
- compiler output changed — `examples/map/dynamic.oro browser`
- compiler output changed — `examples/map/dynamic.oro java`
- compiler output changed — `examples/map/dynamic.oro windows`
- compiler output changed — `examples/modules.oro browser`
- compiler output changed — `examples/modules.oro go`
- compiler output changed — `examples/modules.oro java`
- compiler output changed — `examples/modules.oro windows`
- compiler output changed — `examples/native/caret-win.oro browser`
- compiler output changed — `examples/native/caret-win.oro go`
- compiler output changed — `examples/native/caret-win.oro java`
- compiler output changed — `examples/native/dpi-win.oro browser`
- compiler output changed — `examples/native/dpi-win.oro go`
- compiler output changed — `examples/native/dpi-win.oro java`
- compiler output changed — `examples/native/find-win.oro browser`
- compiler output changed — `examples/native/find-win.oro go`
- compiler output changed — `examples/native/find-win.oro java`
- emitted text changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/generic-go.oro browser`
- compiler output changed — `examples/native/generic-go.oro java`
- compiler output changed — `examples/native/generic-go.oro windows`
- compiler output changed — `examples/native/generic-java.oro browser`
- compiler output changed — `examples/native/generic-java.oro go`
- compiler output changed — `examples/native/generic-java.oro windows`
- compiler output changed — `examples/native/generic-js.oro go`
- compiler output changed — `examples/native/generic-js.oro java`
- compiler output changed — `examples/native/generic-js.oro windows`
- compiler output changed — `examples/native/header-win.oro browser`
- compiler output changed — `examples/native/header-win.oro go`
- compiler output changed — `examples/native/header-win.oro java`
- compiler output changed — `examples/native/hello-win.oro browser`
- compiler output changed — `examples/native/hello-win.oro go`
- compiler output changed — `examples/native/hello-win.oro java`
- compiler output changed — `examples/native/listview-win.oro browser`
- compiler output changed — `examples/native/listview-win.oro go`
- compiler output changed — `examples/native/listview-win.oro java`
- compiler output changed — `examples/native/note-win.oro browser`
- compiler output changed — `examples/native/note-win.oro go`
- compiler output changed — `examples/native/note-win.oro java`
- compiler output changed — `examples/native/shortcircuit-go.oro browser`
- compiler output changed — `examples/native/shortcircuit-go.oro java`
- compiler output changed — `examples/native/shortcircuit-go.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro browser`
- compiler output changed — `examples/native/shortcircuit-win.oro go`
- compiler output changed — `examples/native/shortcircuit-win.oro java`
- compiler output changed — `examples/native/sieve-js.oro go`
- compiler output changed — `examples/native/sieve-js.oro java`
- compiler output changed — `examples/native/sieve-js.oro windows`
- compiler output changed — `examples/native/tail-win.oro browser`
- compiler output changed — `examples/native/tail-win.oro go`
- compiler output changed — `examples/native/tail-win.oro java`
- compiler output changed — `examples/native/wndproc-win.oro browser`
- compiler output changed — `examples/native/wndproc-win.oro go`
- compiler output changed — `examples/native/wndproc-win.oro java`
- compiler output changed — `examples/native/wordcount-go.oro browser`
- compiler output changed — `examples/native/wordcount-go.oro java`
- compiler output changed — `examples/native/wordcount-go.oro windows`
- compiler output changed — `examples/native/wordcount-java.oro browser`
- compiler output changed — `examples/native/wordcount-java.oro go`
- compiler output changed — `examples/native/wordcount-java.oro windows`
- compiler output changed — `examples/native/wordcount-js.oro go`
- compiler output changed — `examples/native/wordcount-js.oro java`
- compiler output changed — `examples/native/wordcount-js.oro windows`
- compiler output changed — `examples/net/callrpc.oro browser`
- compiler output changed — `examples/net/callrpc.oro java`
- compiler output changed — `examples/net/callrpc.oro windows`
- compiler output changed — `examples/net/fetch.oro browser`
- compiler output changed — `examples/net/fetch.oro java`
- compiler output changed — `examples/net/fetch.oro windows`
- new source — `examples/net/forward.oro browser`
- new source — `examples/net/forward.oro go`
- new source — `examples/net/forward.oro java`
- new source — `examples/net/forward.oro windows`
- new source — `examples/net/gateway.oro browser`
- new source — `examples/net/gateway.oro go`
- new source — `examples/net/gateway.oro java`
- new source — `examples/net/gateway.oro windows`
- compiler output changed — `examples/net/hits.oro browser`
- compiler output changed — `examples/net/hits.oro java`
- compiler output changed — `examples/net/hits.oro windows`
- new source — `examples/net/hops.oro browser`
- new source — `examples/net/hops.oro go`
- new source — `examples/net/hops.oro java`
- new source — `examples/net/hops.oro windows`
- compiler output changed — `examples/net/lookup.oro browser`
- compiler output changed — `examples/net/lookup.oro java`
- compiler output changed — `examples/net/lookup.oro windows`
- compiler output changed — `examples/net/proxy.oro browser`
- compiler output changed — `examples/net/proxy.oro java`
- compiler output changed — `examples/net/proxy.oro windows`
- compiler output changed — `examples/net/replay.oro browser`
- compiler output changed — `examples/net/replay.oro java`
- compiler output changed — `examples/net/replay.oro windows`
- compiler output changed — `examples/net/sendmail.oro browser`
- compiler output changed — `examples/net/sendmail.oro java`
- compiler output changed — `examples/net/sendmail.oro windows`
- compiler output changed — `examples/net/serve.oro browser`
- compiler output changed — `examples/net/serve.oro java`
- compiler output changed — `examples/net/serve.oro windows`
- compiler output changed — `examples/net/site.oro browser`
- compiler output changed — `examples/net/site.oro java`
- compiler output changed — `examples/net/site.oro windows`
- new source — `examples/net/smoke.oro browser`
- new source — `examples/net/smoke.oro go`
- new source — `examples/net/smoke.oro java`
- new source — `examples/net/smoke.oro windows`
- compiler output changed — `examples/net/tcpmap.oro browser`
- compiler output changed — `examples/net/tcpmap.oro java`
- compiler output changed — `examples/net/tcpmap.oro windows`
- compiler output changed — `examples/net/tlscat.oro browser`
- compiler output changed — `examples/net/tlscat.oro java`
- compiler output changed — `examples/net/tlscat.oro windows`
- new source — `examples/net/trust.oro browser`
- new source — `examples/net/trust.oro go`
- new source — `examples/net/trust.oro java`
- new source — `examples/net/trust.oro windows`
- compiler output changed — `examples/net/urls.oro browser`
- compiler output changed — `examples/net/urls.oro java`
- compiler output changed — `examples/net/urls.oro windows`
- new source — `examples/net/vhost.oro browser`
- new source — `examples/net/vhost.oro go`
- new source — `examples/net/vhost.oro java`
- new source — `examples/net/vhost.oro windows`
- compiler output changed — `examples/net/waitport.oro browser`
- compiler output changed — `examples/net/waitport.oro java`
- compiler output changed — `examples/net/waitport.oro windows`
- new source — `examples/num/exp.oro browser`
- new source — `examples/num/exp.oro go`
- new source — `examples/num/exp.oro java`
- new source — `examples/num/exp.oro windows`
- compiler output changed — `examples/num/iq.oro browser`
- compiler output changed — `examples/num/iq.oro java`
- compiler output changed — `examples/num/iq.oro windows`
- compiler output changed — `examples/num/quantile.oro browser`
- compiler output changed — `examples/num/quantile.oro java`
- compiler output changed — `examples/num/quantile.oro windows`
- new source — `examples/num/response.oro browser`
- new source — `examples/num/response.oro go`
- new source — `examples/num/response.oro java`
- new source — `examples/num/response.oro windows`
- new source — `examples/num/visits.oro browser`
- new source — `examples/num/visits.oro go`
- new source — `examples/num/visits.oro java`
- new source — `examples/num/visits.oro windows`
- compiler output changed — `examples/os/built.oro browser`
- compiler output changed — `examples/os/built.oro java`
- compiler output changed — `examples/os/built.oro windows`
- compiler output changed — `examples/os/busy.oro browser`
- compiler output changed — `examples/os/busy.oro java`
- compiler output changed — `examples/os/busy.oro windows`
- new source — `examples/os/changed.oro browser`
- new source — `examples/os/changed.oro go`
- new source — `examples/os/changed.oro java`
- new source — `examples/os/changed.oro windows`
- compiler output changed — `examples/os/du.oro browser`
- compiler output changed — `examples/os/du.oro java`
- compiler output changed — `examples/os/du.oro windows`
- compiler output changed — `examples/os/dups.oro browser`
- compiler output changed — `examples/os/dups.oro java`
- compiler output changed — `examples/os/dups.oro windows`
- compiler output changed — `examples/os/every.oro browser`
- compiler output changed — `examples/os/every.oro java`
- compiler output changed — `examples/os/every.oro windows`
- compiler output changed — `examples/os/exe.oro browser`
- compiler output changed — `examples/os/exe.oro java`
- compiler output changed — `examples/os/exe.oro windows`
- compiler output changed — `examples/os/golden.oro browser`
- compiler output changed — `examples/os/golden.oro java`
- compiler output changed — `examples/os/golden.oro windows`
- new source — `examples/os/include.oro browser`
- new source — `examples/os/include.oro go`
- new source — `examples/os/include.oro java`
- new source — `examples/os/include.oro windows`
- compiler output changed — `examples/os/ls.oro browser`
- compiler output changed — `examples/os/ls.oro java`
- compiler output changed — `examples/os/ls.oro windows`
- compiler output changed — `examples/os/older.oro browser`
- compiler output changed — `examples/os/older.oro java`
- compiler output changed — `examples/os/older.oro windows`
- compiler output changed — `examples/os/pace.oro browser`
- compiler output changed — `examples/os/pace.oro java`
- compiler output changed — `examples/os/pace.oro windows`
- new source — `examples/os/psum.oro browser`
- new source — `examples/os/psum.oro go`
- new source — `examples/os/psum.oro java`
- new source — `examples/os/psum.oro windows`
- new source — `examples/os/relog.oro browser`
- new source — `examples/os/relog.oro go`
- new source — `examples/os/relog.oro java`
- new source — `examples/os/relog.oro windows`
- new source — `examples/os/stall.oro browser`
- new source — `examples/os/stall.oro go`
- new source — `examples/os/stall.oro java`
- new source — `examples/os/stall.oro windows`
- compiler output changed — `examples/os/tarc.oro browser`
- compiler output changed — `examples/os/tarc.oro java`
- compiler output changed — `examples/os/tarc.oro windows`
- compiler output changed — `examples/os/tarls.oro browser`
- compiler output changed — `examples/os/tarls.oro java`
- compiler output changed — `examples/os/tarls.oro windows`
- compiler output changed — `examples/os/tree.oro browser`
- compiler output changed — `examples/os/tree.oro java`
- compiler output changed — `examples/os/tree.oro windows`
- compiler output changed — `examples/os/unzip.oro browser`
- compiler output changed — `examples/os/unzip.oro java`
- compiler output changed — `examples/os/unzip.oro windows`
- compiler output changed — `examples/os/wc-nested.oro browser`
- compiler output changed — `examples/os/wc-nested.oro java`
- compiler output changed — `examples/os/wc-nested.oro windows`
- compiler output changed — `examples/os/wc.oro browser`
- compiler output changed — `examples/os/wc.oro java`
- compiler output changed — `examples/os/wc.oro windows`
- new source — `examples/os/zipcat.oro browser`
- new source — `examples/os/zipcat.oro go`
- new source — `examples/os/zipcat.oro java`
- new source — `examples/os/zipcat.oro windows`
- compiler output changed — `examples/os/ziped.oro browser`
- compiler output changed — `examples/os/ziped.oro java`
- compiler output changed — `examples/os/ziped.oro windows`
- compiler output changed — `examples/os/zones.oro browser`
- compiler output changed — `examples/os/zones.oro java`
- compiler output changed — `examples/os/zones.oro windows`
- compiler output changed — `examples/page/counter.oro go`
- compiler output changed — `examples/page/counter.oro java`
- compiler output changed — `examples/page/counter.oro windows`
- emitted text changed — `examples/pe/pe.oro go`
- compiler output changed — `examples/pe/pe.oro go`
- emitted text renamed (α) — `examples/pe/pe.oro java`
- compiler output changed — `examples/pe/pe.oro java`
- emitted text changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/runtime/sortlines.oro browser`
- compiler output changed — `examples/runtime/sortlines.oro java`
- compiler output changed — `examples/runtime/sortlines.oro windows`
- compiler output changed — `examples/runtime/version.oro browser`
- compiler output changed — `examples/runtime/version.oro java`
- compiler output changed — `examples/runtime/version.oro windows`
- compiler output changed — `examples/smooth.oro browser`
- compiler output changed — `examples/smooth.oro go`
- compiler output changed — `examples/smooth.oro java`
- compiler output changed — `examples/smooth.oro windows`
- compiler output changed — `examples/table/certified.oro browser`
- compiler output changed — `examples/table/certified.oro go`
- compiler output changed — `examples/table/certified.oro java`
- compiler output changed — `examples/table/certified.oro windows`
- compiler output changed — `examples/table/sieve-win.oro browser`
- compiler output changed — `examples/table/sieve-win.oro go`
- compiler output changed — `examples/table/sieve-win.oro java`
- compiler output changed — `examples/tally/tally.oro browser`
- compiler output changed — `examples/tally/tally.oro java`
- compiler output changed — `examples/testing/cuts.oro browser`
- compiler output changed — `examples/testing/cuts.oro java`
- compiler output changed — `examples/testing/cuts.oro windows`
- compiler output changed — `examples/testing/fscheck.oro browser`
- compiler output changed — `examples/testing/fscheck.oro java`
- compiler output changed — `examples/testing/fscheck.oro windows`
- compiler output changed — `examples/testing/speed.oro browser`
- compiler output changed — `examples/testing/speed.oro java`
- compiler output changed — `examples/testing/speed.oro windows`
- new source — `examples/text/bill.oro browser`
- new source — `examples/text/bill.oro go`
- new source — `examples/text/bill.oro java`
- new source — `examples/text/bill.oro windows`
- new source — `examples/text/cfglint.oro browser`
- new source — `examples/text/cfglint.oro go`
- new source — `examples/text/cfglint.oro java`
- new source — `examples/text/cfglint.oro windows`
- compiler output changed — `examples/text/dict.oro browser`
- compiler output changed — `examples/text/dict.oro java`
- compiler output changed — `examples/text/dict.oro windows`
- compiler output changed — `examples/text/mixed.oro browser`
- compiler output changed — `examples/text/mixed.oro java`
- compiler output changed — `examples/text/mixed.oro windows`
- compiler output changed — `examples/text/render.oro browser`
- compiler output changed — `examples/text/render.oro java`
- compiler output changed — `examples/text/render.oro windows`
- compiler output changed — `examples/text/rows.oro browser`
- compiler output changed — `examples/text/rows.oro java`
- compiler output changed — `examples/text/rows.oro windows`
- compiler output changed — `examples/text/rxinfo.oro browser`
- compiler output changed — `examples/text/rxinfo.oro java`
- compiler output changed — `examples/text/rxinfo.oro windows`
- compiler output changed — `examples/text/todo.oro browser`
- compiler output changed — `examples/text/todo.oro java`
- compiler output changed — `examples/text/todo.oro windows`
- compiler output changed — `examples/text/uses.oro browser`
- emitted text changed — `examples/text/uses.oro go`
- compiler output changed — `examples/text/uses.oro java`
- compiler output changed — `examples/text/uses.oro windows`
- compiler output changed — `examples/xml/feed.oro browser`
- compiler output changed — `examples/xml/feed.oro java`
- compiler output changed — `examples/xml/feed.oro windows`
- new source — `examples/xml/latin.oro browser`
- new source — `examples/xml/latin.oro go`
- new source — `examples/xml/latin.oro java`
- new source — `examples/xml/latin.oro windows`
- new source — `examples/xml/sitemap.oro browser`
- new source — `examples/xml/sitemap.oro go`
- new source — `examples/xml/sitemap.oro java`
- new source — `examples/xml/sitemap.oro windows`
- new source — `examples/xml/xmlmin.oro browser`
- new source — `examples/xml/xmlmin.oro go`
- new source — `examples/xml/xmlmin.oro java`
- new source — `examples/xml/xmlmin.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro browser`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro go`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro java`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- new source — `gauntlet/differential/cases/parts.oro browser`
- new source — `gauntlet/differential/cases/parts.oro go`
- new source — `gauntlet/differential/cases/parts.oro java`
- new source — `gauntlet/differential/cases/parts.oro windows`
- new source — `gauntlet/differential/cases/payload-parts.oro browser`
- new source — `gauntlet/differential/cases/payload-parts.oro go`
- new source — `gauntlet/differential/cases/payload-parts.oro java`
- new source — `gauntlet/differential/cases/payload-parts.oro windows`
- compiler output changed — `lib/num/vec.oro browser`
- compiler output changed — `lib/num/vec.oro go`
- compiler output changed — `lib/num/vec.oro java`
- compiler output changed — `lib/num/vec.oro windows`
- compiler output changed — `lib/rt/i686.oro browser`
- compiler output changed — `lib/rt/i686.oro go`
- compiler output changed — `lib/rt/i686.oro java`
- compiler output changed — `lib/rt/i686.oro windows`
- compiler output changed — `lib/win/print.oro browser`
- compiler output changed — `lib/win/print.oro go`
- compiler output changed — `lib/win/print.oro java`

## 2026-12-24 — on 13dad333, with uncommitted changes

**Reason:** next: a claim about doubles read on their grid, a statement that answers what it was given, the host's double a set of its own, a table's element the join of its entries, declarations read as trees, the browser's whole API

1904 runs: 1060 emitted, 844 refused; 9507 of 9509 integer operations bounded, 1939 of 2007 loops proven. compiler pass, differential pass, tooling pass.

245 change(s):

- emitted text changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- new source — `examples/codec/asn1of.oro browser`
- new source — `examples/codec/asn1of.oro go`
- new source — `examples/codec/asn1of.oro java`
- new source — `examples/codec/asn1of.oro windows`
- emitted text changed — `examples/codec/base32law.oro windows`
- emitted text changed — `examples/codec/base64law.oro java`
- emitted text changed — `examples/codec/base64law.oro windows`
- new source — `examples/crypto/certfields.oro browser`
- new source — `examples/crypto/certfields.oro go`
- new source — `examples/crypto/certfields.oro java`
- new source — `examples/crypto/certfields.oro windows`
- new source — `examples/gosrc/draft.oro browser`
- new source — `examples/gosrc/draft.oro go`
- new source — `examples/gosrc/draft.oro java`
- new source — `examples/gosrc/draft.oro windows`
- emitted text changed — `examples/image/levels.oro go`
- new source — `examples/json/logtime.oro browser`
- new source — `examples/json/logtime.oro go`
- new source — `examples/json/logtime.oro java`
- new source — `examples/json/logtime.oro windows`
- emitted text changed — `examples/json/peg.oro java`
- emitted text changed — `examples/json/peg.oro windows`
- new source — `examples/lines/paras.oro browser`
- new source — `examples/lines/paras.oro go`
- new source — `examples/lines/paras.oro java`
- new source — `examples/lines/paras.oro windows`
- new source — `examples/lines/sums.oro browser`
- new source — `examples/lines/sums.oro go`
- new source — `examples/lines/sums.oro java`
- new source — `examples/lines/sums.oro windows`
- new source — `examples/lines/tail.oro browser`
- new source — `examples/lines/tail.oro go`
- new source — `examples/lines/tail.oro java`
- new source — `examples/lines/tail.oro windows`
- new source — `examples/lines/teams.oro browser`
- new source — `examples/lines/teams.oro go`
- new source — `examples/lines/teams.oro java`
- new source — `examples/lines/teams.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- compiler output changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- compiler output changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- new source — `examples/native/report-win.oro browser`
- new source — `examples/native/report-win.oro go`
- new source — `examples/native/report-win.oro java`
- new source — `examples/native/report-win.oro windows`
- new source — `examples/net/fetchwith.oro browser`
- new source — `examples/net/fetchwith.oro go`
- new source — `examples/net/fetchwith.oro java`
- new source — `examples/net/fetchwith.oro windows`
- new source — `examples/net/servrpc.oro browser`
- new source — `examples/net/servrpc.oro go`
- new source — `examples/net/servrpc.oro java`
- new source — `examples/net/servrpc.oro windows`
- emitted text changed — `examples/net/urls.oro go`
- emitted text changed — `examples/num/cash.oro windows`
- compiler output changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/exp.oro go`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/num/response.oro go`
- new source — `examples/num/totals.oro browser`
- new source — `examples/num/totals.oro go`
- new source — `examples/num/totals.oro java`
- new source — `examples/num/totals.oro windows`
- emitted text changed — `examples/num/ybc7289.oro windows`
- new source — `examples/os/decls.oro browser`
- new source — `examples/os/decls.oro go`
- new source — `examples/os/decls.oro java`
- new source — `examples/os/decls.oro windows`
- new source — `examples/page/bounce.oro browser`
- new source — `examples/page/bounce.oro go`
- new source — `examples/page/bounce.oro java`
- new source — `examples/page/bounce.oro windows`
- new source — `examples/page/chart.oro browser`
- new source — `examples/page/chart.oro go`
- new source — `examples/page/chart.oro java`
- new source — `examples/page/chart.oro windows`
- new source — `examples/page/chat.oro browser`
- new source — `examples/page/chat.oro go`
- new source — `examples/page/chat.oro java`
- new source — `examples/page/chat.oro windows`
- new source — `examples/page/codecs.oro browser`
- new source — `examples/page/codecs.oro go`
- new source — `examples/page/codecs.oro java`
- new source — `examples/page/codecs.oro windows`
- new source — `examples/page/contacts.oro browser`
- new source — `examples/page/contacts.oro go`
- new source — `examples/page/contacts.oro java`
- new source — `examples/page/contacts.oro windows`
- new source — `examples/page/disc.oro browser`
- new source — `examples/page/disc.oro go`
- new source — `examples/page/disc.oro java`
- new source — `examples/page/disc.oro windows`
- new source — `examples/page/drawer.oro browser`
- new source — `examples/page/drawer.oro go`
- new source — `examples/page/drawer.oro java`
- new source — `examples/page/drawer.oro windows`
- new source — `examples/page/far.oro browser`
- new source — `examples/page/far.oro go`
- new source — `examples/page/far.oro java`
- new source — `examples/page/far.oro windows`
- new source — `examples/page/feed.oro browser`
- new source — `examples/page/feed.oro go`
- new source — `examples/page/feed.oro java`
- new source — `examples/page/feed.oro windows`
- new source — `examples/page/filter.oro browser`
- new source — `examples/page/filter.oro go`
- new source — `examples/page/filter.oro java`
- new source — `examples/page/filter.oro windows`
- new source — `examples/page/find.oro browser`
- new source — `examples/page/find.oro go`
- new source — `examples/page/find.oro java`
- new source — `examples/page/find.oro windows`
- new source — `examples/page/hash.oro browser`
- new source — `examples/page/hash.oro go`
- new source — `examples/page/hash.oro java`
- new source — `examples/page/hash.oro windows`
- new source — `examples/page/link.oro browser`
- new source — `examples/page/link.oro go`
- new source — `examples/page/link.oro java`
- new source — `examples/page/link.oro windows`
- new source — `examples/page/mandel.oro browser`
- new source — `examples/page/mandel.oro go`
- new source — `examples/page/mandel.oro java`
- new source — `examples/page/mandel.oro windows`
- new source — `examples/page/metronome.oro browser`
- new source — `examples/page/metronome.oro go`
- new source — `examples/page/metronome.oro java`
- new source — `examples/page/metronome.oro windows`
- new source — `examples/page/mirror.oro browser`
- new source — `examples/page/mirror.oro go`
- new source — `examples/page/mirror.oro java`
- new source — `examples/page/mirror.oro windows`
- new source — `examples/page/notes.oro browser`
- new source — `examples/page/notes.oro go`
- new source — `examples/page/notes.oro java`
- new source — `examples/page/notes.oro windows`
- new source — `examples/page/player.oro browser`
- new source — `examples/page/player.oro go`
- new source — `examples/page/player.oro java`
- new source — `examples/page/player.oro windows`
- new source — `examples/page/record.oro browser`
- new source — `examples/page/record.oro go`
- new source — `examples/page/record.oro java`
- new source — `examples/page/record.oro windows`
- new source — `examples/page/ring.oro browser`
- new source — `examples/page/ring.oro go`
- new source — `examples/page/ring.oro java`
- new source — `examples/page/ring.oro windows`
- new source — `examples/page/rules.oro browser`
- new source — `examples/page/rules.oro go`
- new source — `examples/page/rules.oro java`
- new source — `examples/page/rules.oro windows`
- new source — `examples/page/shade.oro browser`
- new source — `examples/page/shade.oro go`
- new source — `examples/page/shade.oro java`
- new source — `examples/page/shade.oro windows`
- new source — `examples/page/shelf.oro browser`
- new source — `examples/page/shelf.oro go`
- new source — `examples/page/shelf.oro java`
- new source — `examples/page/shelf.oro windows`
- new source — `examples/page/signed.oro browser`
- new source — `examples/page/signed.oro go`
- new source — `examples/page/signed.oro java`
- new source — `examples/page/signed.oro windows`
- new source — `examples/page/signup.oro browser`
- new source — `examples/page/signup.oro go`
- new source — `examples/page/signup.oro java`
- new source — `examples/page/signup.oro windows`
- new source — `examples/page/sorted.oro browser`
- new source — `examples/page/sorted.oro go`
- new source — `examples/page/sorted.oro java`
- new source — `examples/page/sorted.oro windows`
- new source — `examples/page/tabs.oro browser`
- new source — `examples/page/tabs.oro go`
- new source — `examples/page/tabs.oro java`
- new source — `examples/page/tabs.oro windows`
- new source — `examples/page/tail.oro browser`
- new source — `examples/page/tail.oro go`
- new source — `examples/page/tail.oro java`
- new source — `examples/page/tail.oro windows`
- new source — `examples/page/todo.oro browser`
- new source — `examples/page/todo.oro go`
- new source — `examples/page/todo.oro java`
- new source — `examples/page/todo.oro windows`
- new source — `examples/page/tone.oro browser`
- new source — `examples/page/tone.oro go`
- new source — `examples/page/tone.oro java`
- new source — `examples/page/tone.oro windows`
- new source — `examples/page/transcript.oro browser`
- new source — `examples/page/transcript.oro go`
- new source — `examples/page/transcript.oro java`
- new source — `examples/page/transcript.oro windows`
- new source — `examples/page/triangle.oro browser`
- new source — `examples/page/triangle.oro go`
- new source — `examples/page/triangle.oro java`
- new source — `examples/page/triangle.oro windows`
- new source — `examples/page/words.oro browser`
- new source — `examples/page/words.oro go`
- new source — `examples/page/words.oro java`
- new source — `examples/page/words.oro windows`
- new source — `examples/testing/laws.oro browser`
- new source — `examples/testing/laws.oro go`
- new source — `examples/testing/laws.oro java`
- new source — `examples/testing/laws.oro windows`
- emitted text changed — `gauntlet/differential/cases/asked.oro go`
- emitted text changed — `gauntlet/differential/cases/asked.oro java`
- emitted text changed — `gauntlet/differential/cases/asked.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro go`
- emitted text changed — `gauntlet/differential/cases/mod64.oro java`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- new source — `lib/double.oro browser`
- new source — `lib/double.oro go`
- new source — `lib/double.oro java`
- new source — `lib/double.oro windows`
- new source — `lib/double/go.oro browser`
- new source — `lib/double/go.oro go`
- new source — `lib/double/go.oro java`
- new source — `lib/double/go.oro windows`
- new source — `lib/double/java.oro browser`
- new source — `lib/double/java.oro go`
- new source — `lib/double/java.oro java`
- new source — `lib/double/java.oro windows`
- new source — `lib/double/js.oro browser`
- new source — `lib/double/js.oro go`
- new source — `lib/double/js.oro java`
- new source — `lib/double/js.oro windows`
- new source — `lib/double/shortest.oro browser`
- new source — `lib/double/shortest.oro go`
- new source — `lib/double/shortest.oro java`
- new source — `lib/double/shortest.oro windows`
- new source — `lib/double/windows.oro browser`
- new source — `lib/double/windows.oro go`
- new source — `lib/double/windows.oro java`
- new source — `lib/double/windows.oro windows`

## 2026-12-24 — on a3322fb5, with uncommitted changes

**Reason:** Windows' headers and their programs, target files read as trees, processes with a supervisor and a clock, one that begins another of itself, Go's channels and select, Go's and Windows' texts for what a guard says and what is known after an arm that ends, the browser review's faults: a product's zero, one zero, an absent entry, a number in a template, a map's length; a key removed from a map; no result stored that nothing reads; and the Go and browser reviews' declarations

2096 runs: 1132 emitted, 964 refused; 11691 of 11693 integer operations bounded, 2696 of 2777 loops proven. compiler pass, differential pass, tooling pass.

410 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro browser`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/clip/paste.oro windows`
- emitted text changed — `examples/codec/base32law.oro windows`
- emitted text changed — `examples/codec/base64law.oro windows`
- emitted text changed — `examples/crypto/dsaverify.oro go`
- emitted text changed — `examples/errors/expect.oro windows`
- emitted text changed — `examples/errors/ignore.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro go`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/hash/random.oro windows`
- emitted text changed — `examples/image/flipbook.oro go`
- emitted text changed — `examples/image/topng.oro go`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/json/logtime.oro browser`
- emitted text changed — `examples/json/logtime.oro go`
- compiler output changed — `examples/json/logtime.oro java`
- compiler output changed — `examples/json/logtime.oro windows`
- emitted text changed — `examples/json/peg.oro browser`
- emitted text changed — `examples/json/peg.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/lines/hours.oro go`
- emitted text changed — `examples/lines/samelines.oro go`
- emitted text changed — `examples/lines/weblog.oro go`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/linkrev.oro windows`
- emitted text changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/msort.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/hailstone.oro browser`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- new source — `examples/map/window.oro browser`
- new source — `examples/map/window.oro go`
- new source — `examples/map/window.oro java`
- new source — `examples/map/window.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/caret-win.oro windows`
- emitted text changed — `examples/native/centroid.oro windows`
- emitted text changed — `examples/native/dot.oro windows`
- emitted text changed — `examples/native/dpi-win.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/hello-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/note-win.oro windows`
- emitted text changed — `examples/native/report-java.oro java`
- emitted text changed — `examples/native/report-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- compiler output changed — `examples/native/sieve-js.oro browser`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/smooth-java.oro java`
- emitted text changed — `examples/native/smooth-js.oro browser`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- emitted text changed — `examples/net/forward.oro go`
- emitted text changed — `examples/net/gateway.oro go`
- emitted text changed — `examples/net/smoke.oro go`
- emitted text changed — `examples/net/trust.oro go`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/closest.oro browser`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/exp.oro go`
- emitted text changed — `examples/num/heron.oro browser`
- emitted text changed — `examples/num/heron.oro go`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/num/response.oro go`
- emitted text changed — `examples/num/ybc7289.oro windows`
- emitted text changed — `examples/os/busy.oro go`
- compiler output changed — `examples/os/every.oro browser`
- emitted text changed — `examples/os/every.oro go`
- compiler output changed — `examples/os/every.oro java`
- compiler output changed — `examples/os/every.oro windows`
- emitted text changed — `examples/os/golden.oro go`
- emitted text changed — `examples/os/older.oro go`
- compiler output changed — `examples/os/pace.oro browser`
- emitted text changed — `examples/os/pace.oro go`
- compiler output changed — `examples/os/pace.oro java`
- compiler output changed — `examples/os/pace.oro windows`
- emitted text changed — `examples/os/psum.oro go`
- new source — `examples/os/sums.oro browser`
- new source — `examples/os/sums.oro go`
- new source — `examples/os/sums.oro java`
- new source — `examples/os/sums.oro windows`
- emitted text changed — `examples/os/tarls.oro go`
- emitted text changed — `examples/page/bounce.oro browser`
- emitted text changed — `examples/page/chart.oro browser`
- emitted text changed — `examples/page/chat.oro browser`
- emitted text changed — `examples/page/codecs.oro browser`
- compiler output changed — `examples/page/codecs.oro go`
- compiler output changed — `examples/page/codecs.oro java`
- compiler output changed — `examples/page/codecs.oro windows`
- emitted text changed — `examples/page/contacts.oro browser`
- emitted text changed — `examples/page/disc.oro browser`
- emitted text changed — `examples/page/drawer.oro browser`
- emitted text changed — `examples/page/far.oro browser`
- emitted text changed — `examples/page/filter.oro browser`
- emitted text changed — `examples/page/find.oro browser`
- emitted text changed — `examples/page/hash.oro browser`
- compiler output changed — `examples/page/hash.oro go`
- compiler output changed — `examples/page/hash.oro java`
- compiler output changed — `examples/page/hash.oro windows`
- emitted text changed — `examples/page/link.oro browser`
- emitted text changed — `examples/page/mandel.oro browser`
- emitted text changed — `examples/page/metronome.oro browser`
- emitted text changed — `examples/page/mirror.oro browser`
- compiler output changed — `examples/page/mirror.oro go`
- compiler output changed — `examples/page/mirror.oro java`
- compiler output changed — `examples/page/mirror.oro windows`
- emitted text changed — `examples/page/notes.oro browser`
- emitted text changed — `examples/page/player.oro browser`
- emitted text changed — `examples/page/record.oro browser`
- emitted text changed — `examples/page/ring.oro browser`
- emitted text changed — `examples/page/rules.oro browser`
- emitted text changed — `examples/page/shade.oro browser`
- emitted text changed — `examples/page/shelf.oro browser`
- emitted text changed — `examples/page/signed.oro browser`
- compiler output changed — `examples/page/signed.oro go`
- compiler output changed — `examples/page/signed.oro java`
- compiler output changed — `examples/page/signed.oro windows`
- emitted text changed — `examples/page/signup.oro browser`
- emitted text changed — `examples/page/sorted.oro browser`
- emitted text changed — `examples/page/tabs.oro browser`
- emitted text changed — `examples/page/todo.oro browser`
- emitted text changed — `examples/page/tone.oro browser`
- emitted text changed — `examples/page/transcript.oro browser`
- emitted text changed — `examples/page/triangle.oro browser`
- emitted text changed — `examples/page/words.oro browser`
- emitted text changed — `examples/pe/pe.oro go`
- emitted text changed — `examples/pe/pe.oro windows`
- new source — `examples/processes/front.oro browser`
- new source — `examples/processes/front.oro go`
- new source — `examples/processes/front.oro java`
- new source — `examples/processes/front.oro windows`
- new source — `examples/processes/group.oro browser`
- new source — `examples/processes/group.oro go`
- new source — `examples/processes/group.oro java`
- new source — `examples/processes/group.oro windows`
- new source — `examples/processes/late.oro browser`
- new source — `examples/processes/late.oro go`
- new source — `examples/processes/late.oro java`
- new source — `examples/processes/late.oro windows`
- new source — `examples/processes/primes.oro browser`
- new source — `examples/processes/primes.oro go`
- new source — `examples/processes/primes.oro java`
- new source — `examples/processes/primes.oro windows`
- new source — `examples/processes/room.oro browser`
- new source — `examples/processes/room.oro go`
- new source — `examples/processes/room.oro java`
- new source — `examples/processes/room.oro windows`
- new source — `examples/processes/total.oro browser`
- new source — `examples/processes/total.oro go`
- new source — `examples/processes/total.oro java`
- new source — `examples/processes/total.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- compiler output changed — `examples/text/mixed.oro go`
- new source — `examples/win/acl.oro browser`
- new source — `examples/win/acl.oro go`
- new source — `examples/win/acl.oro java`
- new source — `examples/win/acl.oro windows`
- new source — `examples/win/catalog.oro browser`
- new source — `examples/win/catalog.oro go`
- new source — `examples/win/catalog.oro java`
- new source — `examples/win/catalog.oro windows`
- new source — `examples/win/changes.oro browser`
- new source — `examples/win/changes.oro go`
- new source — `examples/win/changes.oro java`
- new source — `examples/win/changes.oro windows`
- new source — `examples/win/chart.oro browser`
- new source — `examples/win/chart.oro go`
- new source — `examples/win/chart.oro java`
- new source — `examples/win/chart.oro windows`
- new source — `examples/win/devices.oro browser`
- new source — `examples/win/devices.oro go`
- new source — `examples/win/devices.oro java`
- new source — `examples/win/devices.oro windows`
- new source — `examples/win/drivers.oro browser`
- new source — `examples/win/drivers.oro go`
- new source — `examples/win/drivers.oro java`
- new source — `examples/win/drivers.oro windows`
- new source — `examples/win/drives.oro browser`
- new source — `examples/win/drives.oro go`
- new source — `examples/win/drives.oro java`
- new source — `examples/win/drives.oro windows`
- new source — `examples/win/edition.oro browser`
- new source — `examples/win/edition.oro go`
- new source — `examples/win/edition.oro java`
- new source — `examples/win/edition.oro windows`
- new source — `examples/win/explain.oro browser`
- new source — `examples/win/explain.oro go`
- new source — `examples/win/explain.oro java`
- new source — `examples/win/explain.oro windows`
- new source — `examples/win/family.oro browser`
- new source — `examples/win/family.oro go`
- new source — `examples/win/family.oro java`
- new source — `examples/win/family.oro windows`
- new source — `examples/win/figures.oro browser`
- new source — `examples/win/figures.oro go`
- new source — `examples/win/figures.oro java`
- new source — `examples/win/figures.oro windows`
- new source — `examples/win/fold.oro browser`
- new source — `examples/win/fold.oro go`
- new source — `examples/win/fold.oro java`
- new source — `examples/win/fold.oro windows`
- new source — `examples/win/link.oro browser`
- new source — `examples/win/link.oro go`
- new source — `examples/win/link.oro java`
- new source — `examples/win/link.oro windows`
- new source — `examples/win/mirror.oro browser`
- new source — `examples/win/mirror.oro go`
- new source — `examples/win/mirror.oro java`
- new source — `examples/win/mirror.oro windows`
- new source — `examples/win/money.oro browser`
- new source — `examples/win/money.oro go`
- new source — `examples/win/money.oro java`
- new source — `examples/win/money.oro windows`
- new source — `examples/win/monitors.oro browser`
- new source — `examples/win/monitors.oro go`
- new source — `examples/win/monitors.oro java`
- new source — `examples/win/monitors.oro windows`
- new source — `examples/win/network.oro browser`
- new source — `examples/win/network.oro go`
- new source — `examples/win/network.oro java`
- new source — `examples/win/network.oro windows`
- new source — `examples/win/numbered.oro browser`
- new source — `examples/win/numbered.oro go`
- new source — `examples/win/numbered.oro java`
- new source — `examples/win/numbered.oro windows`
- new source — `examples/win/parent.oro browser`
- new source — `examples/win/parent.oro go`
- new source — `examples/win/parent.oro java`
- new source — `examples/win/parent.oro windows`
- new source — `examples/win/paths.oro browser`
- new source — `examples/win/paths.oro go`
- new source — `examples/win/paths.oro java`
- new source — `examples/win/paths.oro windows`
- new source — `examples/win/ping.oro browser`
- new source — `examples/win/ping.oro go`
- new source — `examples/win/ping.oro java`
- new source — `examples/win/ping.oro windows`
- new source — `examples/win/rights.oro browser`
- new source — `examples/win/rights.oro go`
- new source — `examples/win/rights.oro java`
- new source — `examples/win/rights.oro windows`
- new source — `examples/win/roots.oro browser`
- new source — `examples/win/roots.oro go`
- new source — `examples/win/roots.oro java`
- new source — `examples/win/roots.oro windows`
- new source — `examples/win/shades.oro browser`
- new source — `examples/win/shades.oro go`
- new source — `examples/win/shades.oro java`
- new source — `examples/win/shades.oro windows`
- new source — `examples/win/sound.oro browser`
- new source — `examples/win/sound.oro go`
- new source — `examples/win/sound.oro java`
- new source — `examples/win/sound.oro windows`
- new source — `examples/win/squeeze.oro browser`
- new source — `examples/win/squeeze.oro go`
- new source — `examples/win/squeeze.oro java`
- new source — `examples/win/squeeze.oro windows`
- new source — `examples/win/sums.oro browser`
- new source — `examples/win/sums.oro go`
- new source — `examples/win/sums.oro java`
- new source — `examples/win/sums.oro windows`
- new source — `examples/win/timed.oro browser`
- new source — `examples/win/timed.oro go`
- new source — `examples/win/timed.oro java`
- new source — `examples/win/timed.oro windows`
- new source — `examples/win/uncovered.oro browser`
- new source — `examples/win/uncovered.oro go`
- new source — `examples/win/uncovered.oro java`
- new source — `examples/win/uncovered.oro windows`
- new source — `examples/win/uuid.oro browser`
- new source — `examples/win/uuid.oro go`
- new source — `examples/win/uuid.oro java`
- new source — `examples/win/uuid.oro windows`
- new source — `examples/win/vault.oro browser`
- new source — `examples/win/vault.oro go`
- new source — `examples/win/vault.oro java`
- new source — `examples/win/vault.oro windows`
- new source — `examples/win/version.oro browser`
- new source — `examples/win/version.oro go`
- new source — `examples/win/version.oro java`
- new source — `examples/win/version.oro windows`
- new source — `examples/win/volumes.oro browser`
- new source — `examples/win/volumes.oro go`
- new source — `examples/win/volumes.oro java`
- new source — `examples/win/volumes.oro windows`
- new source — `examples/win/walk.oro browser`
- new source — `examples/win/walk.oro go`
- new source — `examples/win/walk.oro java`
- new source — `examples/win/walk.oro windows`
- new source — `examples/win/web.oro browser`
- new source — `examples/win/web.oro go`
- new source — `examples/win/web.oro java`
- new source — `examples/win/web.oro windows`
- new source — `examples/win/words.oro browser`
- new source — `examples/win/words.oro go`
- new source — `examples/win/words.oro java`
- new source — `examples/win/words.oro windows`
- emitted text changed — `examples/xml/sitemap.oro go`
- emitted text changed — `gauntlet/differential/cases/ascription-double.oro go`
- emitted text changed — `gauntlet/differential/cases/asked.oro browser`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows`
- emitted text changed — `gauntlet/differential/cases/bits.oro browser`
- emitted text changed — `gauntlet/differential/cases/bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/bloch-midpoint.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro browser`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text changed — `gauntlet/differential/cases/double-word.oro go`
- emitted text changed — `gauntlet/differential/cases/eq.oro browser`
- emitted text changed — `gauntlet/differential/cases/eq.oro go`
- emitted text changed — `gauntlet/differential/cases/eq.oro java`
- emitted text changed — `gauntlet/differential/cases/eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro browser`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro browser`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro browser`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- new source — `gauntlet/differential/cases/map-remove.oro browser`
- new source — `gauntlet/differential/cases/map-remove.oro go`
- new source — `gauntlet/differential/cases/map-remove.oro java`
- new source — `gauntlet/differential/cases/map-remove.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/packet.oro windows`
- emitted text changed — `gauntlet/differential/cases/pairs.oro windows`
- emitted text changed — `gauntlet/differential/cases/parts.oro browser`
- emitted text changed — `gauntlet/differential/cases/parts.oro windows`
- emitted text changed — `gauntlet/differential/cases/payload-parts.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow.oro browser`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/rotate-variable.oro windows`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro browser`
- emitted text changed — `gauntlet/differential/cases/sort-places.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `gauntlet/differential/cases/wide-seed.oro windows`
- new source — `lib/clock.oro browser`
- new source — `lib/clock.oro go`
- new source — `lib/clock.oro java`
- new source — `lib/clock.oro windows`
- emitted text changed — `lib/num/u128.oro windows`
- new source — `lib/select.oro browser`
- new source — `lib/select.oro go`
- new source — `lib/select.oro java`
- new source — `lib/select.oro windows`
- new source — `lib/supervise.oro browser`
- new source — `lib/supervise.oro go`
- new source — `lib/supervise.oro java`
- new source — `lib/supervise.oro windows`
- emitted text changed — `lib/win/print.oro windows`

## 2026-12-24 — on a46d131e, with uncommitted changes

**Reason:** Objects the host calls (ADR 0284), a host's product as a record (0285), a plain value at an Option (0282), JavaScript's strings (0281) and shorter calls (0280); os.Exit never returns; Go's decode written once as a helper; a kept cell's set is its stores'

2160 runs: 1148 emitted, 1012 refused; 12044 of 12046 integer operations bounded, 2937 of 3019 loops proven. compiler pass, differential pass, tooling pass.

382 change(s), 26 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text renamed (α) — `examples/big/pidigits.oro browser`
- emitted text renamed (α) — `examples/big/popcount.oro browser`
- emitted text renamed (α) — `examples/callbacks/csort.oro browser`
- emitted text renamed (α) — `examples/callbacks/horner.oro browser`
- emitted text changed — `examples/codec/asn1of.oro go`
- emitted text changed — `examples/codec/b32.oro go`
- emitted text changed — `examples/codec/b64.oro go`
- emitted text renamed (α) — `examples/codec/base32law.oro browser`
- emitted text renamed (α) — `examples/codec/base64law.oro browser`
- emitted text changed — `examples/codec/postings.oro go`
- emitted text changed — `examples/codec/qp.oro go`
- emitted text changed — `examples/crypto/certfields.oro go`
- emitted text changed — `examples/crypto/derdump.oro go`
- emitted text changed — `examples/crypto/dgst.oro go`
- emitted text changed — `examples/crypto/dsaverify.oro go`
- emitted text changed — `examples/crypto/ecpub.oro go`
- emitted text changed — `examples/crypto/etag.oro go`
- emitted text changed — `examples/crypto/exts.oro go`
- emitted text changed — `examples/crypto/growsum.oro go`
- emitted text changed — `examples/crypto/letter.oro go`
- emitted text changed — `examples/crypto/mkcert.oro go`
- emitted text changed — `examples/crypto/oldenc.oro go`
- compiler output changed — `examples/crypto/oldenc.oro go`
- emitted text changed — `examples/crypto/seal.oro go`
- emitted text changed — `examples/crypto/sha3log.oro go`
- emitted text changed — `examples/crypto/sig.oro go`
- emitted text changed — `examples/crypto/totp.oro go`
- emitted text changed — `examples/db/caps.oro go`
- emitted text changed — `examples/db/migrate.oro go`
- emitted text changed — `examples/gosrc/api.oro go`
- emitted text changed — `examples/gosrc/draft.oro go`
- emitted text changed — `examples/gosrc/fmtcheck.oro go`
- emitted text changed — `examples/gosrc/godoc.oro go`
- emitted text changed — `examples/gosrc/imports.oro go`
- new source — `examples/gosrc/interval.oro browser`
- new source — `examples/gosrc/interval.oro go`
- new source — `examples/gosrc/interval.oro java`
- new source — `examples/gosrc/interval.oro windows`
- emitted text changed — `examples/gosrc/nodes.oro go`
- emitted text changed — `examples/gosrc/notes.oro go`
- new source — `examples/gosrc/rot13.oro browser`
- new source — `examples/gosrc/rot13.oro go`
- new source — `examples/gosrc/rot13.oro java`
- new source — `examples/gosrc/rot13.oro windows`
- emitted text changed — `examples/gosrc/rpn.oro go`
- emitted text changed — `examples/gosrc/tokens.oro go`
- emitted text changed — `examples/gosrc/typeck.oro go`
- emitted text changed — `examples/gosrc/undoc.oro go`
- emitted text changed — `examples/hash/crc32.oro go`
- emitted text changed — `examples/hash/fnv.oro go`
- emitted text changed — `examples/hash/near.oro go`
- emitted text renamed (α) — `examples/hash/random.oro browser`
- emitted text changed — `examples/hash/sha256sum.oro go`
- emitted text changed — `examples/image/avatar.oro go`
- emitted text changed — `examples/image/flipbook.oro go`
- emitted text changed — `examples/image/levels.oro go`
- emitted text changed — `examples/image/shrink.oro go`
- emitted text changed — `examples/image/topng.oro go`
- emitted text changed — `examples/io/cmp.oro go`
- emitted text changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/enc.oro go`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/gz.oro go`
- emitted text changed — `examples/io/gzkeep.oro go`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/lc.oro go`
- emitted text changed — `examples/io/objects.oro go`
- emitted text changed — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/io/wc.oro go`
- emitted text changed — `examples/json/jget.oro go`
- compiler output changed — `examples/json/jget.oro go`
- emitted text changed — `examples/json/jlint.oro go`
- emitted text changed — `examples/json/jsoneq.oro go`
- emitted text changed — `examples/json/logtime.oro go`
- emitted text changed — `examples/json/redact.oro go`
- emitted text changed — `examples/lines/about.oro go`
- emitted text changed — `examples/lines/ages.oro go`
- emitted text changed — `examples/lines/burst.oro go`
- emitted text changed — `examples/lines/byhour.oro go`
- emitted text changed — `examples/lines/csvcut.oro go`
- emitted text changed — `examples/lines/distinct.oro go`
- emitted text changed — `examples/lines/grep.oro go`
- emitted text changed — `examples/lines/head.oro go`
- emitted text changed — `examples/lines/hours.oro go`
- emitted text changed — `examples/lines/lines.oro go`
- new source — `examples/lines/merge.oro browser`
- new source — `examples/lines/merge.oro go`
- new source — `examples/lines/merge.oro java`
- new source — `examples/lines/merge.oro windows`
- emitted text changed — `examples/lines/occur.oro go`
- emitted text changed — `examples/lines/paras.oro go`
- emitted text changed — `examples/lines/places.oro go`
- emitted text changed — `examples/lines/samelines.oro go`
- emitted text changed — `examples/lines/shape.oro go`
- emitted text changed — `examples/lines/shuffle.oro go`
- emitted text changed — `examples/lines/sums.oro go`
- compiler output changed — `examples/lines/tail.oro browser`
- emitted text changed — `examples/lines/tail.oro go`
- compiler output changed — `examples/lines/tail.oro java`
- compiler output changed — `examples/lines/tail.oro windows`
- emitted text changed — `examples/lines/teams.oro go`
- emitted text changed — `examples/lines/uuids.oro go`
- emitted text changed — `examples/lines/weblog.oro go`
- compiler output changed — `examples/lines/wide.oro browser`
- emitted text changed — `examples/lines/wide.oro go`
- compiler output changed — `examples/lines/wide.oro java`
- compiler output changed — `examples/lines/wide.oro windows`
- emitted text renamed (α) — `examples/logic/anagram.oro browser`
- emitted text renamed (α) — `examples/logic/cards.oro browser`
- emitted text renamed (α) — `examples/logic/eratosthenes.oro browser`
- emitted text renamed (α) — `examples/logic/linkrev.oro browser`
- emitted text renamed (α) — `examples/logic/lookup.oro browser`
- emitted text renamed (α) — `examples/logic/merge.oro browser`
- emitted text changed — `examples/mail/attach.oro go`
- emitted text changed — `examples/mail/mailhdr.oro go`
- emitted text changed — `examples/mail/parts.oro go`
- emitted text renamed (α) — `examples/map/hailstone.oro browser`
- emitted text renamed (α) — `examples/map/twosum.oro browser`
- emitted text changed — `examples/map/window.oro browser`
- emitted text changed — `examples/map/words.oro go`
- emitted text changed — `examples/native/generic-win.oro browser`
- emitted text renamed (α) — `examples/native/report-js.oro browser`
- emitted text renamed (α) — `examples/native/report-win.oro browser`
- emitted text changed — `examples/native/wordcount-win.oro browser`
- emitted text changed — `examples/net/callrpc.oro go`
- emitted text changed — `examples/net/fetch.oro go`
- emitted text changed — `examples/net/fetchwith.oro go`
- emitted text changed — `examples/net/forward.oro go`
- emitted text changed — `examples/net/gateway.oro go`
- emitted text changed — `examples/net/hits.oro go`
- emitted text changed — `examples/net/lookup.oro go`
- emitted text changed — `examples/net/proxy.oro go`
- emitted text changed — `examples/net/replay.oro go`
- emitted text changed — `examples/net/sendmail.oro go`
- emitted text changed — `examples/net/serve.oro go`
- emitted text changed — `examples/net/servrpc.oro go`
- emitted text changed — `examples/net/site.oro go`
- emitted text changed — `examples/net/smoke.oro go`
- emitted text changed — `examples/net/tcpmap.oro go`
- emitted text changed — `examples/net/tlscat.oro go`
- emitted text changed — `examples/net/trust.oro go`
- emitted text changed — `examples/net/urls.oro go`
- emitted text changed — `examples/net/vhost.oro go`
- emitted text changed — `examples/net/waitport.oro go`
- emitted text renamed (α) — `examples/num/cash.oro browser`
- emitted text changed — `examples/num/exp.oro go`
- emitted text changed — `examples/num/iq.oro go`
- emitted text changed — `examples/num/ledger.oro go`
- emitted text changed — `examples/num/quantile.oro go`
- emitted text changed — `examples/num/response.oro go`
- emitted text changed — `examples/num/totals.oro go`
- emitted text changed — `examples/num/visits.oro go`
- emitted text changed — `examples/os/built.oro go`
- emitted text changed — `examples/os/busy.oro go`
- emitted text changed — `examples/os/changed.oro go`
- emitted text changed — `examples/os/decls.oro go`
- emitted text changed — `examples/os/dups.oro go`
- emitted text changed — `examples/os/every.oro go`
- emitted text changed — `examples/os/exe.oro go`
- emitted text changed — `examples/os/golden.oro go`
- emitted text changed — `examples/os/include.oro go`
- emitted text changed — `examples/os/older.oro go`
- emitted text changed — `examples/os/pace.oro go`
- emitted text changed — `examples/os/psum.oro go`
- compiler output changed — `examples/os/relog.oro browser`
- emitted text changed — `examples/os/relog.oro go`
- compiler output changed — `examples/os/relog.oro java`
- compiler output changed — `examples/os/relog.oro windows`
- emitted text changed — `examples/os/stall.oro go`
- compiler output changed — `examples/os/stall.oro go`
- emitted text changed — `examples/os/sums.oro go`
- emitted text changed — `examples/os/tarc.oro go`
- emitted text changed — `examples/os/tarls.oro go`
- emitted text changed — `examples/os/unzip.oro go`
- emitted text changed — `examples/os/wc-nested.oro go`
- emitted text changed — `examples/os/wc.oro go`
- emitted text changed — `examples/os/zipcat.oro go`
- emitted text changed — `examples/os/ziped.oro go`
- emitted text changed — `examples/os/zones.oro go`
- emitted text changed — `examples/page/bounce.oro browser`
- compiler output changed — `examples/page/bounce.oro go`
- compiler output changed — `examples/page/bounce.oro java`
- compiler output changed — `examples/page/bounce.oro windows`
- emitted text changed — `examples/page/chart.oro browser`
- compiler output changed — `examples/page/chart.oro go`
- compiler output changed — `examples/page/chart.oro java`
- compiler output changed — `examples/page/chart.oro windows`
- emitted text changed — `examples/page/chat.oro browser`
- compiler output changed — `examples/page/chat.oro go`
- compiler output changed — `examples/page/chat.oro java`
- compiler output changed — `examples/page/chat.oro windows`
- emitted text changed — `examples/page/codecs.oro browser`
- compiler output changed — `examples/page/codecs.oro go`
- compiler output changed — `examples/page/codecs.oro java`
- compiler output changed — `examples/page/codecs.oro windows`
- emitted text changed — `examples/page/contacts.oro browser`
- compiler output changed — `examples/page/contacts.oro go`
- compiler output changed — `examples/page/contacts.oro java`
- compiler output changed — `examples/page/contacts.oro windows`
- emitted text changed — `examples/page/drawer.oro browser`
- compiler output changed — `examples/page/drawer.oro go`
- compiler output changed — `examples/page/drawer.oro java`
- compiler output changed — `examples/page/drawer.oro windows`
- emitted text changed — `examples/page/far.oro browser`
- compiler output changed — `examples/page/far.oro go`
- compiler output changed — `examples/page/far.oro java`
- compiler output changed — `examples/page/far.oro windows`
- emitted text changed — `examples/page/feed.oro browser`
- compiler output changed — `examples/page/feed.oro go`
- compiler output changed — `examples/page/feed.oro java`
- compiler output changed — `examples/page/feed.oro windows`
- emitted text changed — `examples/page/find.oro browser`
- compiler output changed — `examples/page/find.oro go`
- compiler output changed — `examples/page/find.oro java`
- compiler output changed — `examples/page/find.oro windows`
- emitted text changed — `examples/page/hash.oro browser`
- compiler output changed — `examples/page/hash.oro go`
- compiler output changed — `examples/page/hash.oro java`
- compiler output changed — `examples/page/hash.oro windows`
- emitted text changed — `examples/page/link.oro browser`
- compiler output changed — `examples/page/link.oro go`
- compiler output changed — `examples/page/link.oro java`
- compiler output changed — `examples/page/link.oro windows`
- compiler output changed — `examples/page/metronome.oro go`
- compiler output changed — `examples/page/metronome.oro java`
- compiler output changed — `examples/page/metronome.oro windows`
- emitted text changed — `examples/page/mirror.oro browser`
- compiler output changed — `examples/page/mirror.oro go`
- compiler output changed — `examples/page/mirror.oro java`
- compiler output changed — `examples/page/mirror.oro windows`
- emitted text changed — `examples/page/notes.oro browser`
- compiler output changed — `examples/page/notes.oro go`
- compiler output changed — `examples/page/notes.oro java`
- compiler output changed — `examples/page/notes.oro windows`
- emitted text changed — `examples/page/player.oro browser`
- compiler output changed — `examples/page/player.oro go`
- compiler output changed — `examples/page/player.oro java`
- compiler output changed — `examples/page/player.oro windows`
- emitted text changed — `examples/page/record.oro browser`
- compiler output changed — `examples/page/record.oro go`
- compiler output changed — `examples/page/record.oro java`
- compiler output changed — `examples/page/record.oro windows`
- emitted text changed — `examples/page/ring.oro browser`
- compiler output changed — `examples/page/ring.oro go`
- compiler output changed — `examples/page/ring.oro java`
- compiler output changed — `examples/page/ring.oro windows`
- emitted text changed — `examples/page/rules.oro browser`
- emitted text changed — `examples/page/shade.oro browser`
- emitted text changed — `examples/page/shelf.oro browser`
- emitted text changed — `examples/page/signed.oro browser`
- compiler output changed — `examples/page/signed.oro go`
- compiler output changed — `examples/page/signed.oro java`
- compiler output changed — `examples/page/signed.oro windows`
- emitted text changed — `examples/page/signup.oro browser`
- compiler output changed — `examples/page/signup.oro go`
- compiler output changed — `examples/page/signup.oro java`
- compiler output changed — `examples/page/signup.oro windows`
- emitted text changed — `examples/page/sorted.oro browser`
- compiler output changed — `examples/page/sorted.oro go`
- compiler output changed — `examples/page/sorted.oro java`
- compiler output changed — `examples/page/sorted.oro windows`
- emitted text changed — `examples/page/tabs.oro browser`
- compiler output changed — `examples/page/tabs.oro go`
- compiler output changed — `examples/page/tabs.oro java`
- compiler output changed — `examples/page/tabs.oro windows`
- emitted text changed — `examples/page/tail.oro browser`
- emitted text changed — `examples/page/todo.oro browser`
- compiler output changed — `examples/page/todo.oro go`
- compiler output changed — `examples/page/todo.oro java`
- compiler output changed — `examples/page/todo.oro windows`
- emitted text renamed (α) — `examples/page/tone.oro browser`
- compiler output changed — `examples/page/tone.oro go`
- compiler output changed — `examples/page/tone.oro java`
- compiler output changed — `examples/page/tone.oro windows`
- emitted text changed — `examples/page/transcript.oro browser`
- emitted text changed — `examples/page/triangle.oro browser`
- emitted text changed — `examples/page/words.oro browser`
- compiler output changed — `examples/page/words.oro go`
- compiler output changed — `examples/page/words.oro java`
- compiler output changed — `examples/page/words.oro windows`
- emitted text changed — `examples/pe/pe.oro go`
- emitted text renamed (α) — `examples/processes/front.oro browser`
- compiler output changed — `examples/processes/front.oro browser`
- compiler output changed — `examples/processes/front.oro go`
- compiler output changed — `examples/processes/front.oro java`
- compiler output changed — `examples/processes/front.oro windows`
- emitted text renamed (α) — `examples/processes/group.oro browser`
- compiler output changed — `examples/processes/group.oro browser`
- compiler output changed — `examples/processes/group.oro go`
- compiler output changed — `examples/processes/group.oro java`
- compiler output changed — `examples/processes/group.oro windows`
- emitted text renamed (α) — `examples/processes/late.oro browser`
- compiler output changed — `examples/processes/late.oro windows`
- emitted text renamed (α) — `examples/processes/primes.oro browser`
- compiler output changed — `examples/processes/primes.oro browser`
- compiler output changed — `examples/processes/primes.oro go`
- compiler output changed — `examples/processes/primes.oro java`
- compiler output changed — `examples/processes/primes.oro windows`
- emitted text renamed (α) — `examples/processes/room.oro browser`
- compiler output changed — `examples/processes/room.oro browser`
- compiler output changed — `examples/processes/room.oro go`
- compiler output changed — `examples/processes/room.oro java`
- compiler output changed — `examples/processes/room.oro windows`
- emitted text renamed (α) — `examples/processes/total.oro browser`
- compiler output changed — `examples/processes/total.oro browser`
- compiler output changed — `examples/processes/total.oro go`
- compiler output changed — `examples/processes/total.oro java`
- compiler output changed — `examples/processes/total.oro windows`
- emitted text changed — `examples/runtime/version.oro go`
- emitted text renamed (α) — `examples/table/pascal.oro browser`
- emitted text changed — `examples/table/sudoku.oro browser`
- emitted text changed — `examples/testing/cuts.oro go`
- emitted text changed — `examples/testing/fscheck.oro go`
- emitted text changed — `examples/testing/laws.oro go`
- emitted text changed — `examples/testing/speed.oro go`
- emitted text changed — `examples/text/bill.oro go`
- emitted text changed — `examples/text/cfglint.oro go`
- emitted text changed — `examples/text/dict.oro go`
- emitted text changed — `examples/text/mixed.oro go`
- emitted text changed — `examples/text/render.oro go`
- emitted text changed — `examples/text/rows.oro go`
- emitted text changed — `examples/text/rxinfo.oro go`
- compiler output changed — `examples/text/todo.oro browser`
- emitted text changed — `examples/text/todo.oro go`
- compiler output changed — `examples/text/todo.oro java`
- compiler output changed — `examples/text/todo.oro windows`
- emitted text changed — `examples/text/uses.oro go`
- new source — `examples/win/asked.oro browser`
- new source — `examples/win/asked.oro go`
- new source — `examples/win/asked.oro java`
- new source — `examples/win/asked.oro windows`
- new source — `examples/win/displays.oro browser`
- new source — `examples/win/displays.oro go`
- new source — `examples/win/displays.oro java`
- new source — `examples/win/displays.oro windows`
- new source — `examples/win/image.oro browser`
- new source — `examples/win/image.oro go`
- new source — `examples/win/image.oro java`
- new source — `examples/win/image.oro windows`
- new source — `examples/win/ink.oro browser`
- new source — `examples/win/ink.oro go`
- new source — `examples/win/ink.oro java`
- new source — `examples/win/ink.oro windows`
- new source — `examples/win/lesser.oro browser`
- new source — `examples/win/lesser.oro go`
- new source — `examples/win/lesser.oro java`
- new source — `examples/win/lesser.oro windows`
- new source — `examples/win/loopback.oro browser`
- new source — `examples/win/loopback.oro go`
- new source — `examples/win/loopback.oro java`
- new source — `examples/win/loopback.oro windows`
- new source — `examples/win/owner.oro browser`
- new source — `examples/win/owner.oro go`
- new source — `examples/win/owner.oro java`
- new source — `examples/win/owner.oro windows`
- new source — `examples/win/picture.oro browser`
- new source — `examples/win/picture.oro go`
- new source — `examples/win/picture.oro java`
- new source — `examples/win/picture.oro windows`
- new source — `examples/win/query.oro browser`
- new source — `examples/win/query.oro go`
- new source — `examples/win/query.oro java`
- new source — `examples/win/query.oro windows`
- new source — `examples/win/route.oro browser`
- new source — `examples/win/route.oro go`
- new source — `examples/win/route.oro java`
- new source — `examples/win/route.oro windows`
- new source — `examples/win/screen.oro browser`
- new source — `examples/win/screen.oro go`
- new source — `examples/win/screen.oro java`
- new source — `examples/win/screen.oro windows`
- new source — `examples/win/spelled.oro browser`
- new source — `examples/win/spelled.oro go`
- new source — `examples/win/spelled.oro java`
- new source — `examples/win/spelled.oro windows`
- new source — `examples/win/wellformed.oro browser`
- new source — `examples/win/wellformed.oro go`
- new source — `examples/win/wellformed.oro java`
- new source — `examples/win/wellformed.oro windows`
- emitted text changed — `examples/xml/feed.oro go`
- emitted text changed — `examples/xml/sitemap.oro go`
- emitted text changed — `examples/xml/xmlmin.oro go`

## 2026-12-24 — on a76ecbcd, with uncommitted changes

**Reason:** The library's time and a message for later (ADR 0286), a message from outside (0287), remove(m, k) (0288), objects of Go's: a picture, a source, a transport, a table lent whole; Shuffle says its places are below n

2184 runs: 1153 emitted, 1031 refused; 12100 of 12102 integer operations bounded, 2948 of 3030 loops proven. compiler pass, differential pass, tooling pass.

38 change(s), 2 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- new source — `examples/image/mandel.oro browser`
- new source — `examples/image/mandel.oro go`
- new source — `examples/image/mandel.oro java`
- new source — `examples/image/mandel.oro windows`
- emitted text renamed (α) — `examples/io/cmp.oro go`
- new source — `examples/io/parts.oro browser`
- new source — `examples/io/parts.oro go`
- new source — `examples/io/parts.oro java`
- new source — `examples/io/parts.oro windows`
- emitted text renamed (α) — `examples/io/roundtrip.oro go`
- emitted text changed — `examples/lines/teams.oro go`
- new source — `examples/net/patient.oro browser`
- new source — `examples/net/patient.oro go`
- new source — `examples/net/patient.oro java`
- new source — `examples/net/patient.oro windows`
- new source — `examples/num/deal.oro browser`
- new source — `examples/num/deal.oro go`
- new source — `examples/num/deal.oro java`
- new source — `examples/num/deal.oro windows`
- new source — `examples/page/reflex.oro browser`
- new source — `examples/page/reflex.oro go`
- new source — `examples/page/reflex.oro java`
- new source — `examples/page/reflex.oro windows`
- emitted text changed — `examples/processes/late.oro browser`
- emitted text changed — `examples/processes/late.oro go`
- emitted text changed — `examples/processes/late.oro windows`
- new source — `gauntlet/differential/cases/time.oro browser`
- new source — `gauntlet/differential/cases/time.oro go`
- new source — `gauntlet/differential/cases/time.oro java`
- new source — `gauntlet/differential/cases/time.oro windows`
- source removed — `lib/clock.oro browser`
- source removed — `lib/clock.oro go`
- source removed — `lib/clock.oro java`
- source removed — `lib/clock.oro windows`
- new source — `lib/time.oro browser`
- new source — `lib/time.oro go`
- new source — `lib/time.oro java`
- new source — `lib/time.oro windows`

## 2026-12-25 — on 0c15bd1b, with uncommitted changes

**Reason:** Batches 2 and 3: what throws on the page says so, Go's names, objects that name themselves, C's float, fourteen Windows programs, findings 369 to 373, eight walls of the raylib session's; on windows a text of two owners and what a message holds are given back by the last, a table sent to two is counted; and nine faults a review of the compiler found

2244 runs: 1171 emitted, 1073 refused; 13136 of 13138 integer operations bounded, 3438 of 3522 loops proven. compiler pass, differential pass, tooling pass.

399 change(s), 5 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text changed — `examples/big/partitions.oro windows`
- compiler output changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- compiler output changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/codec/base32law.oro windows`
- compiler output changed — `examples/codec/base32law.oro windows`
- emitted text changed — `examples/codec/base64law.oro windows`
- compiler output changed — `examples/codec/base64law.oro windows`
- compiler output changed — `examples/crypto/certfields.oro browser`
- compiler output changed — `examples/crypto/certfields.oro java`
- compiler output changed — `examples/crypto/certfields.oro windows`
- compiler output changed — `examples/crypto/derdump.oro browser`
- compiler output changed — `examples/crypto/derdump.oro java`
- compiler output changed — `examples/crypto/derdump.oro windows`
- compiler output changed — `examples/crypto/exts.oro browser`
- compiler output changed — `examples/crypto/exts.oro java`
- compiler output changed — `examples/crypto/exts.oro windows`
- compiler output changed — `examples/crypto/totp.oro browser`
- compiler output changed — `examples/crypto/totp.oro java`
- compiler output changed — `examples/crypto/totp.oro windows`
- compiler output changed — `examples/gosrc/api.oro browser`
- compiler output changed — `examples/gosrc/api.oro java`
- compiler output changed — `examples/gosrc/api.oro windows`
- new source — `examples/gosrc/deep.oro browser`
- new source — `examples/gosrc/deep.oro go`
- new source — `examples/gosrc/deep.oro java`
- new source — `examples/gosrc/deep.oro windows`
- compiler output changed — `examples/gosrc/draft.oro browser`
- compiler output changed — `examples/gosrc/draft.oro java`
- compiler output changed — `examples/gosrc/draft.oro windows`
- compiler output changed — `examples/gosrc/godoc.oro browser`
- compiler output changed — `examples/gosrc/godoc.oro java`
- compiler output changed — `examples/gosrc/godoc.oro windows`
- compiler output changed — `examples/gosrc/imports.oro browser`
- compiler output changed — `examples/gosrc/imports.oro java`
- compiler output changed — `examples/gosrc/imports.oro windows`
- compiler output changed — `examples/gosrc/nodes.oro browser`
- compiler output changed — `examples/gosrc/nodes.oro java`
- compiler output changed — `examples/gosrc/nodes.oro windows`
- compiler output changed — `examples/gosrc/notes.oro browser`
- compiler output changed — `examples/gosrc/notes.oro java`
- compiler output changed — `examples/gosrc/notes.oro windows`
- compiler output changed — `examples/gosrc/typeck.oro browser`
- compiler output changed — `examples/gosrc/typeck.oro java`
- compiler output changed — `examples/gosrc/typeck.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/image/flipbook.oro browser`
- compiler output changed — `examples/image/flipbook.oro java`
- compiler output changed — `examples/image/flipbook.oro windows`
- compiler output changed — `examples/image/levels.oro browser`
- compiler output changed — `examples/image/levels.oro java`
- compiler output changed — `examples/image/levels.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- compiler output changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/json/redact.oro browser`
- compiler output changed — `examples/json/redact.oro java`
- compiler output changed — `examples/json/redact.oro windows`
- compiler output changed — `examples/lines/distinct.oro browser`
- compiler output changed — `examples/lines/distinct.oro java`
- compiler output changed — `examples/lines/distinct.oro windows`
- compiler output changed — `examples/lines/head.oro browser`
- compiler output changed — `examples/lines/head.oro java`
- compiler output changed — `examples/lines/head.oro windows`
- compiler output changed — `examples/lines/hours.oro browser`
- compiler output changed — `examples/lines/hours.oro java`
- compiler output changed — `examples/lines/hours.oro windows`
- compiler output changed — `examples/lines/samelines.oro browser`
- compiler output changed — `examples/lines/samelines.oro java`
- compiler output changed — `examples/lines/samelines.oro windows`
- compiler output changed — `examples/lines/shuffle.oro browser`
- compiler output changed — `examples/lines/shuffle.oro java`
- compiler output changed — `examples/lines/shuffle.oro windows`
- compiler output changed — `examples/lines/sums.oro browser`
- compiler output changed — `examples/lines/sums.oro java`
- compiler output changed — `examples/lines/sums.oro windows`
- compiler output changed — `examples/lines/tail.oro browser`
- compiler output changed — `examples/lines/tail.oro java`
- compiler output changed — `examples/lines/tail.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- compiler output changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- compiler output changed — `examples/logic/eratosthenes.oro windows`
- compiler output changed — `examples/mail/attach.oro browser`
- compiler output changed — `examples/mail/attach.oro java`
- compiler output changed — `examples/mail/attach.oro windows`
- compiler output changed — `examples/mail/parts.oro browser`
- compiler output changed — `examples/mail/parts.oro java`
- compiler output changed — `examples/mail/parts.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- compiler output changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/caret-win.oro windows`
- compiler output changed — `examples/native/caret-win.oro windows`
- emitted text changed — `examples/native/dot.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- compiler output changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/report-win.oro windows`
- compiler output changed — `examples/native/report-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- compiler output changed — `examples/native/wordcount-win.oro windows`
- compiler output changed — `examples/net/fetch.oro browser`
- compiler output changed — `examples/net/fetch.oro java`
- compiler output changed — `examples/net/fetch.oro windows`
- compiler output changed — `examples/net/fetchwith.oro browser`
- compiler output changed — `examples/net/fetchwith.oro java`
- compiler output changed — `examples/net/fetchwith.oro windows`
- compiler output changed — `examples/net/forward.oro browser`
- compiler output changed — `examples/net/forward.oro java`
- compiler output changed — `examples/net/forward.oro windows`
- compiler output changed — `examples/net/gateway.oro browser`
- compiler output changed — `examples/net/gateway.oro java`
- compiler output changed — `examples/net/gateway.oro windows`
- compiler output changed — `examples/net/hits.oro browser`
- compiler output changed — `examples/net/hits.oro java`
- compiler output changed — `examples/net/hits.oro windows`
- compiler output changed — `examples/net/hops.oro browser`
- compiler output changed — `examples/net/hops.oro java`
- compiler output changed — `examples/net/hops.oro windows`
- compiler output changed — `examples/net/patient.oro browser`
- compiler output changed — `examples/net/patient.oro java`
- compiler output changed — `examples/net/patient.oro windows`
- compiler output changed — `examples/net/proxy.oro browser`
- compiler output changed — `examples/net/proxy.oro java`
- compiler output changed — `examples/net/proxy.oro windows`
- compiler output changed — `examples/net/serve.oro browser`
- compiler output changed — `examples/net/serve.oro java`
- compiler output changed — `examples/net/serve.oro windows`
- compiler output changed — `examples/net/tlscat.oro browser`
- compiler output changed — `examples/net/tlscat.oro java`
- compiler output changed — `examples/net/tlscat.oro windows`
- compiler output changed — `examples/net/vhost.oro browser`
- compiler output changed — `examples/net/vhost.oro java`
- compiler output changed — `examples/net/vhost.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- compiler output changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/os/busy.oro browser`
- compiler output changed — `examples/os/busy.oro java`
- compiler output changed — `examples/os/busy.oro windows`
- compiler output changed — `examples/os/decls.oro browser`
- compiler output changed — `examples/os/decls.oro java`
- compiler output changed — `examples/os/decls.oro windows`
- compiler output changed — `examples/os/every.oro browser`
- compiler output changed — `examples/os/every.oro java`
- compiler output changed — `examples/os/every.oro windows`
- compiler output changed — `examples/os/include.oro browser`
- compiler output changed — `examples/os/include.oro java`
- compiler output changed — `examples/os/include.oro windows`
- compiler output changed — `examples/os/older.oro browser`
- compiler output changed — `examples/os/older.oro java`
- compiler output changed — `examples/os/older.oro windows`
- new source — `examples/os/orders.oro browser`
- new source — `examples/os/orders.oro go`
- new source — `examples/os/orders.oro java`
- new source — `examples/os/orders.oro windows`
- compiler output changed — `examples/os/pace.oro browser`
- compiler output changed — `examples/os/pace.oro java`
- compiler output changed — `examples/os/pace.oro windows`
- compiler output changed — `examples/os/psum.oro browser`
- compiler output changed — `examples/os/psum.oro java`
- compiler output changed — `examples/os/psum.oro windows`
- compiler output changed — `examples/os/relog.oro browser`
- compiler output changed — `examples/os/relog.oro java`
- compiler output changed — `examples/os/relog.oro windows`
- compiler output changed — `examples/os/stall.oro browser`
- compiler output changed — `examples/os/stall.oro java`
- compiler output changed — `examples/os/stall.oro windows`
- compiler output changed — `examples/os/ziped.oro browser`
- compiler output changed — `examples/os/ziped.oro java`
- compiler output changed — `examples/os/ziped.oro windows`
- emitted text changed — `examples/page/chat.oro browser`
- compiler output changed — `examples/page/chat.oro go`
- compiler output changed — `examples/page/chat.oro java`
- compiler output changed — `examples/page/chat.oro windows`
- emitted text changed — `examples/page/codecs.oro browser`
- compiler output changed — `examples/page/codecs.oro go`
- compiler output changed — `examples/page/codecs.oro java`
- compiler output changed — `examples/page/codecs.oro windows`
- emitted text changed — `examples/page/contacts.oro browser`
- compiler output changed — `examples/page/contacts.oro go`
- compiler output changed — `examples/page/contacts.oro java`
- compiler output changed — `examples/page/contacts.oro windows`
- emitted text changed — `examples/page/disc.oro browser`
- compiler output changed — `examples/page/disc.oro go`
- compiler output changed — `examples/page/disc.oro java`
- compiler output changed — `examples/page/disc.oro windows`
- emitted text changed — `examples/page/feed.oro browser`
- compiler output changed — `examples/page/feed.oro go`
- compiler output changed — `examples/page/feed.oro java`
- compiler output changed — `examples/page/feed.oro windows`
- emitted text changed — `examples/page/metronome.oro browser`
- compiler output changed — `examples/page/metronome.oro go`
- compiler output changed — `examples/page/metronome.oro java`
- compiler output changed — `examples/page/metronome.oro windows`
- emitted text changed — `examples/page/player.oro browser`
- compiler output changed — `examples/page/player.oro go`
- compiler output changed — `examples/page/player.oro java`
- compiler output changed — `examples/page/player.oro windows`
- emitted text changed — `examples/page/record.oro browser`
- emitted text changed — `examples/page/ring.oro browser`
- compiler output changed — `examples/page/ring.oro go`
- compiler output changed — `examples/page/ring.oro java`
- compiler output changed — `examples/page/ring.oro windows`
- emitted text changed — `examples/page/rules.oro browser`
- compiler output changed — `examples/page/rules.oro go`
- compiler output changed — `examples/page/rules.oro java`
- compiler output changed — `examples/page/rules.oro windows`
- emitted text changed — `examples/page/tail.oro browser`
- compiler output changed — `examples/page/tail.oro go`
- compiler output changed — `examples/page/tail.oro java`
- compiler output changed — `examples/page/tail.oro windows`
- emitted text changed — `examples/page/words.oro browser`
- compiler output changed — `examples/page/words.oro go`
- compiler output changed — `examples/page/words.oro java`
- compiler output changed — `examples/page/words.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- emitted text renamed (α) — `examples/processes/front.oro browser`
- emitted text changed — `examples/processes/front.oro go`
- emitted text changed — `examples/processes/front.oro windows`
- compiler output changed — `examples/processes/front.oro windows`
- emitted text renamed (α) — `examples/processes/group.oro browser`
- emitted text renamed (α) — `examples/processes/group.oro go`
- emitted text renamed (α) — `examples/processes/group.oro windows`
- emitted text changed — `examples/processes/late.oro windows`
- compiler output changed — `examples/processes/late.oro windows`
- emitted text changed — `examples/processes/room.oro windows`
- compiler output changed — `examples/processes/room.oro windows`
- emitted text renamed (α) — `examples/processes/total.oro browser`
- emitted text changed — `examples/processes/total.oro go`
- emitted text changed — `examples/processes/total.oro windows`
- compiler output changed — `examples/processes/total.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- compiler output changed — `examples/table/pascal.oro windows`
- compiler output changed — `examples/testing/laws.oro browser`
- compiler output changed — `examples/testing/laws.oro java`
- compiler output changed — `examples/testing/laws.oro windows`
- compiler output changed — `examples/text/mixed.oro browser`
- compiler output changed — `examples/text/mixed.oro java`
- compiler output changed — `examples/text/mixed.oro windows`
- new source — `examples/win/alike.oro browser`
- new source — `examples/win/alike.oro go`
- new source — `examples/win/alike.oro java`
- new source — `examples/win/alike.oro windows`
- emitted text changed — `examples/win/asked.oro windows`
- emitted text changed — `examples/win/catalog.oro windows`
- compiler output changed — `examples/win/catalog.oro windows`
- emitted text changed — `examples/win/changes.oro windows`
- compiler output changed — `examples/win/changes.oro windows`
- emitted text changed — `examples/win/chart.oro windows`
- compiler output changed — `examples/win/chart.oro windows`
- emitted text changed — `examples/win/devices.oro windows`
- compiler output changed — `examples/win/devices.oro windows`
- new source — `examples/win/domain.oro browser`
- new source — `examples/win/domain.oro go`
- new source — `examples/win/domain.oro java`
- new source — `examples/win/domain.oro windows`
- emitted text changed — `examples/win/drivers.oro windows`
- compiler output changed — `examples/win/drivers.oro windows`
- emitted text changed — `examples/win/drives.oro windows`
- compiler output changed — `examples/win/drives.oro windows`
- emitted text changed — `examples/win/edition.oro windows`
- compiler output changed — `examples/win/edition.oro windows`
- emitted text changed — `examples/win/explain.oro windows`
- compiler output changed — `examples/win/explain.oro windows`
- emitted text changed — `examples/win/family.oro windows`
- compiler output changed — `examples/win/family.oro windows`
- emitted text changed — `examples/win/figures.oro windows`
- compiler output changed — `examples/win/figures.oro windows`
- emitted text changed — `examples/win/fold.oro windows`
- compiler output changed — `examples/win/fold.oro windows`
- new source — `examples/win/folders.oro browser`
- new source — `examples/win/folders.oro go`
- new source — `examples/win/folders.oro java`
- new source — `examples/win/folders.oro windows`
- emitted text changed — `examples/win/image.oro windows`
- compiler output changed — `examples/win/image.oro windows`
- emitted text changed — `examples/win/link.oro windows`
- compiler output changed — `examples/win/link.oro windows`
- emitted text changed — `examples/win/loopback.oro windows`
- compiler output changed — `examples/win/loopback.oro windows`
- new source — `examples/win/measure.oro browser`
- new source — `examples/win/measure.oro go`
- new source — `examples/win/measure.oro java`
- new source — `examples/win/measure.oro windows`
- emitted text changed — `examples/win/mirror.oro windows`
- compiler output changed — `examples/win/mirror.oro windows`
- emitted text changed — `examples/win/money.oro windows`
- compiler output changed — `examples/win/money.oro windows`
- emitted text changed — `examples/win/monitors.oro windows`
- compiler output changed — `examples/win/monitors.oro windows`
- new source — `examples/win/names.oro browser`
- new source — `examples/win/names.oro go`
- new source — `examples/win/names.oro java`
- new source — `examples/win/names.oro windows`
- new source — `examples/win/natural.oro browser`
- new source — `examples/win/natural.oro go`
- new source — `examples/win/natural.oro java`
- new source — `examples/win/natural.oro windows`
- emitted text changed — `examples/win/numbered.oro windows`
- compiler output changed — `examples/win/numbered.oro windows`
- emitted text changed — `examples/win/owner.oro windows`
- compiler output changed — `examples/win/owner.oro windows`
- new source — `examples/win/package.oro browser`
- new source — `examples/win/package.oro go`
- new source — `examples/win/package.oro java`
- new source — `examples/win/package.oro windows`
- emitted text changed — `examples/win/parent.oro windows`
- compiler output changed — `examples/win/parent.oro windows`
- emitted text changed — `examples/win/paths.oro windows`
- compiler output changed — `examples/win/paths.oro windows`
- emitted text changed — `examples/win/picture.oro windows`
- emitted text changed — `examples/win/ping.oro windows`
- compiler output changed — `examples/win/ping.oro windows`
- emitted text changed — `examples/win/query.oro windows`
- compiler output changed — `examples/win/query.oro windows`
- new source — `examples/win/reply.oro browser`
- new source — `examples/win/reply.oro go`
- new source — `examples/win/reply.oro java`
- new source — `examples/win/reply.oro windows`
- emitted text changed — `examples/win/rights.oro windows`
- compiler output changed — `examples/win/rights.oro windows`
- emitted text changed — `examples/win/roots.oro windows`
- compiler output changed — `examples/win/roots.oro windows`
- emitted text changed — `examples/win/route.oro windows`
- compiler output changed — `examples/win/route.oro windows`
- emitted text changed — `examples/win/screen.oro windows`
- emitted text changed — `examples/win/shades.oro windows`
- compiler output changed — `examples/win/shades.oro windows`
- new source — `examples/win/sniff.oro browser`
- new source — `examples/win/sniff.oro go`
- new source — `examples/win/sniff.oro java`
- new source — `examples/win/sniff.oro windows`
- emitted text changed — `examples/win/sound.oro windows`
- compiler output changed — `examples/win/sound.oro windows`
- emitted text changed — `examples/win/spelled.oro windows`
- compiler output changed — `examples/win/spelled.oro windows`
- emitted text changed — `examples/win/squeeze.oro windows`
- compiler output changed — `examples/win/squeeze.oro windows`
- new source — `examples/win/streams.oro browser`
- new source — `examples/win/streams.oro go`
- new source — `examples/win/streams.oro java`
- new source — `examples/win/streams.oro windows`
- new source — `examples/win/stretch.oro browser`
- new source — `examples/win/stretch.oro go`
- new source — `examples/win/stretch.oro java`
- new source — `examples/win/stretch.oro windows`
- emitted text changed — `examples/win/sums.oro windows`
- compiler output changed — `examples/win/sums.oro windows`
- emitted text changed — `examples/win/uncovered.oro windows`
- compiler output changed — `examples/win/uncovered.oro windows`
- emitted text changed — `examples/win/uuid.oro windows`
- compiler output changed — `examples/win/uuid.oro windows`
- emitted text changed — `examples/win/vault.oro windows`
- compiler output changed — `examples/win/vault.oro windows`
- emitted text changed — `examples/win/version.oro windows`
- compiler output changed — `examples/win/version.oro windows`
- emitted text changed — `examples/win/volumes.oro windows`
- compiler output changed — `examples/win/volumes.oro windows`
- emitted text changed — `examples/win/walk.oro windows`
- compiler output changed — `examples/win/walk.oro windows`
- emitted text changed — `examples/win/web.oro windows`
- compiler output changed — `examples/win/web.oro windows`
- emitted text changed — `examples/win/words.oro windows`
- compiler output changed — `examples/win/words.oro windows`
- new source — `examples/win/zones.oro browser`
- new source — `examples/win/zones.oro go`
- new source — `examples/win/zones.oro java`
- new source — `examples/win/zones.oro windows`
- compiler output changed — `examples/xml/latin.oro browser`
- compiler output changed — `examples/xml/latin.oro java`
- compiler output changed — `examples/xml/latin.oro windows`
- new source — `gauntlet/differential/cases/f32-round.oro browser`
- new source — `gauntlet/differential/cases/f32-round.oro go`
- new source — `gauntlet/differential/cases/f32-round.oro java`
- new source — `gauntlet/differential/cases/f32-round.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- compiler output changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- compiler output changed — `gauntlet/differential/cases/render.oro windows`

## 2026-12-25 — on 4ca06799, with uncommitted changes

**Reason:** rows at their corners mend four answers on windows; a table an object keeps is made where the page's tone is; the JVM's unsigned products; claims are numbered and the states kept, which print nothing

2244 runs: 1171 emitted, 1073 refused; 13136 of 13138 integer operations bounded, 3438 of 3522 loops proven. compiler pass, differential pass, tooling pass.

26 change(s):

- emitted text changed — `examples/codec/base32law.oro windows`
- emitted text changed — `examples/codec/base64law.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/page/tone.oro browser`
- compiler output changed — `examples/page/tone.oro go`
- compiler output changed — `examples/page/tone.oro java`
- compiler output changed — `examples/page/tone.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- emitted text changed — `examples/win/parent.oro windows`
- emitted text changed — `examples/win/sniff.oro windows`
- emitted text changed — `examples/win/squeeze.oro windows`
- emitted text changed — `examples/win/vault.oro windows`
- emitted text changed — `examples/win/web.oro windows`
- emitted text changed — `examples/win/words.oro windows`
- emitted text changed — `gauntlet/differential/cases/asked.oro windows`
- emitted text changed — `gauntlet/differential/cases/payload-parts.oro windows`
- emitted text changed — `lib/num/u128.oro java`

## 2026-12-26 — on 5816766f, with uncommitted changes

**Reason:** A text that grows in a loop is written in place on Go and Windows (ADR 0295), a rule on a split domain is two loops on windows, and who may write into a storage again is asked of one rule. The tests' times were taken with five other programs compiling beside the check: TestTheExamplesAnswerAlike took 322 s, and 95 and 159 s before

2244 runs: 1171 emitted, 1073 refused; 13151 of 13153 integer operations bounded, 3444 of 3528 loops proven. compiler pass, differential pass, tooling pass.

169 change(s), 5 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro browser`
- compiler output changed — `examples/big/popcount.oro browser`
- emitted text changed — `examples/big/popcount.oro go`
- compiler output changed — `examples/big/popcount.oro go`
- emitted text changed — `examples/big/popcount.oro java`
- compiler output changed — `examples/big/popcount.oro java`
- emitted text changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/popcount.oro windows`
- emitted text renamed (α) — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/codec/asn1of.oro go`
- emitted text changed — `examples/codec/base32law.oro go`
- emitted text changed — `examples/codec/base32law.oro windows`
- compiler output changed — `examples/codec/base32law.oro windows`
- emitted text changed — `examples/codec/base64law.oro go`
- emitted text changed — `examples/codec/base64law.oro windows`
- compiler output changed — `examples/codec/base64law.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/hash/random.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/cards.oro go`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro go`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- emitted text changed — `examples/logic/horner.oro go`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/linkrev.oro windows`
- emitted text changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/msort.oro windows`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/window.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/caret-win.oro windows`
- emitted text changed — `examples/native/dpi-win.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- emitted text changed — `examples/native/header-win.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/native/note-win.oro windows`
- emitted text changed — `examples/native/report-win.oro windows`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/tail-win.oro windows`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text renamed (α) — `examples/native/wordcount-win.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/deal.oro go`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/os/orders.oro go`
- emitted text changed — `examples/pe/pe.oro go`
- emitted text changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/processes/front.oro windows`
- emitted text changed — `examples/processes/group.oro windows`
- emitted text changed — `examples/processes/late.oro windows`
- emitted text changed — `examples/processes/primes.oro windows`
- emitted text changed — `examples/processes/room.oro windows`
- emitted text changed — `examples/processes/total.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text renamed (α) — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- emitted text renamed (α) — `examples/win/acl.oro windows`
- emitted text changed — `examples/win/alike.oro windows`
- emitted text changed — `examples/win/asked.oro windows`
- emitted text changed — `examples/win/catalog.oro windows`
- emitted text changed — `examples/win/changes.oro windows`
- emitted text changed — `examples/win/chart.oro windows`
- emitted text changed — `examples/win/devices.oro windows`
- emitted text changed — `examples/win/displays.oro windows`
- emitted text changed — `examples/win/domain.oro windows`
- emitted text changed — `examples/win/drivers.oro windows`
- emitted text changed — `examples/win/drives.oro windows`
- emitted text changed — `examples/win/edition.oro windows`
- emitted text changed — `examples/win/explain.oro windows`
- emitted text changed — `examples/win/family.oro windows`
- emitted text changed — `examples/win/figures.oro windows`
- emitted text changed — `examples/win/fold.oro windows`
- emitted text changed — `examples/win/folders.oro windows`
- emitted text changed — `examples/win/image.oro windows`
- emitted text changed — `examples/win/ink.oro windows`
- emitted text changed — `examples/win/lesser.oro windows`
- emitted text changed — `examples/win/link.oro windows`
- emitted text changed — `examples/win/loopback.oro windows`
- emitted text changed — `examples/win/measure.oro windows`
- emitted text changed — `examples/win/mirror.oro windows`
- emitted text changed — `examples/win/money.oro windows`
- emitted text changed — `examples/win/monitors.oro windows`
- emitted text changed — `examples/win/names.oro windows`
- emitted text changed — `examples/win/natural.oro windows`
- emitted text changed — `examples/win/network.oro windows`
- emitted text changed — `examples/win/numbered.oro windows`
- emitted text changed — `examples/win/owner.oro windows`
- emitted text changed — `examples/win/package.oro windows`
- emitted text changed — `examples/win/parent.oro windows`
- emitted text changed — `examples/win/paths.oro windows`
- emitted text changed — `examples/win/picture.oro windows`
- emitted text changed — `examples/win/ping.oro windows`
- emitted text changed — `examples/win/query.oro windows`
- emitted text changed — `examples/win/reply.oro windows`
- emitted text changed — `examples/win/rights.oro windows`
- emitted text changed — `examples/win/roots.oro windows`
- emitted text changed — `examples/win/route.oro windows`
- emitted text changed — `examples/win/screen.oro windows`
- emitted text changed — `examples/win/shades.oro windows`
- emitted text changed — `examples/win/sniff.oro windows`
- emitted text changed — `examples/win/sound.oro windows`
- emitted text changed — `examples/win/spelled.oro windows`
- emitted text changed — `examples/win/squeeze.oro windows`
- emitted text changed — `examples/win/streams.oro windows`
- emitted text changed — `examples/win/stretch.oro windows`
- emitted text changed — `examples/win/sums.oro windows`
- emitted text changed — `examples/win/timed.oro windows`
- emitted text changed — `examples/win/uncovered.oro windows`
- emitted text changed — `examples/win/uuid.oro windows`
- emitted text changed — `examples/win/vault.oro windows`
- emitted text changed — `examples/win/version.oro windows`
- emitted text changed — `examples/win/volumes.oro windows`
- emitted text changed — `examples/win/walk.oro windows`
- emitted text changed — `examples/win/web.oro windows`
- emitted text changed — `examples/win/wellformed.oro windows`
- emitted text changed — `examples/win/words.oro windows`
- emitted text changed — `examples/win/zones.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/parts.oro windows`
- emitted text changed — `gauntlet/differential/cases/payload-parts.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/sort-places.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `gauntlet/differential/cases/wide-seed.oro windows`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-26 — on 808313d1a, with uncommitted changes

**Reason:** the library's modules and what they found, an order drawn, what an answer holds and implicit; the compiler's proofs carried and its terms functions; a main that ends owes what it borrowed, messages by their times, a program's loops searched once, six of Windows' functions an Option

2680 runs: 1445 emitted, 1235 refused; 25656 of 25658 integer operations bounded, 6190 of 6382 loops proven. compiler pass, differential pass, tooling pass.

936 change(s), 8 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- new source — `examples/access/who.oro browser`
- new source — `examples/access/who.oro go`
- new source — `examples/access/who.oro java`
- new source — `examples/access/who.oro windows`
- emitted text changed — `examples/big/fact-limbs.oro windows`
- emitted text changed — `examples/big/fact.oro windows`
- emitted text changed — `examples/big/fib.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/pair.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/power.oro windows`
- emitted text changed — `examples/big/stein.oro windows`
- compiler output changed — `examples/callbacks/allwindows.oro browser`
- compiler output changed — `examples/callbacks/allwindows.oro go`
- compiler output changed — `examples/callbacks/allwindows.oro java`
- emitted text changed — `examples/callbacks/allwindows.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/horner.oro windows`
- compiler output changed — `examples/callbacks/once.oro browser`
- compiler output changed — `examples/callbacks/once.oro go`
- compiler output changed — `examples/callbacks/once.oro java`
- emitted text changed — `examples/callbacks/once.oro windows`
- emitted text changed — `examples/callbacks/prefix.oro go`
- compiler output changed — `examples/callbacks/prefix.oro go`
- compiler output changed — `examples/callbacks/visitor.oro browser`
- compiler output changed — `examples/callbacks/visitor.oro go`
- compiler output changed — `examples/callbacks/visitor.oro java`
- emitted text changed — `examples/callbacks/visitor.oro windows`
- emitted text changed — `examples/case/calendar.oro windows`
- compiler output changed — `examples/clip/paste.oro browser`
- compiler output changed — `examples/clip/paste.oro go`
- compiler output changed — `examples/clip/paste.oro java`
- emitted text changed — `examples/clip/paste.oro windows`
- emitted text changed — `examples/codec/base32law.oro windows`
- compiler output changed — `examples/codec/base32law.oro windows`
- emitted text changed — `examples/codec/base64law.oro windows`
- compiler output changed — `examples/codec/base64law.oro windows`
- new source — `examples/codec/hexlaw.oro browser`
- new source — `examples/codec/hexlaw.oro go`
- new source — `examples/codec/hexlaw.oro java`
- new source — `examples/codec/hexlaw.oro windows`
- emitted text changed — `examples/codec/postings.oro go`
- new source — `examples/codec/utf16law.oro browser`
- new source — `examples/codec/utf16law.oro go`
- new source — `examples/codec/utf16law.oro java`
- new source — `examples/codec/utf16law.oro windows`
- new source — `examples/containers/desk.oro browser`
- new source — `examples/containers/desk.oro go`
- new source — `examples/containers/desk.oro java`
- new source — `examples/containers/desk.oro windows`
- new source — `examples/containers/network.oro browser`
- new source — `examples/containers/network.oro go`
- new source — `examples/containers/network.oro java`
- new source — `examples/containers/network.oro windows`
- new source — `examples/containers/rankings.oro browser`
- new source — `examples/containers/rankings.oro go`
- new source — `examples/containers/rankings.oro java`
- new source — `examples/containers/rankings.oro windows`
- new source — `examples/containers/sched.oro browser`
- new source — `examples/containers/sched.oro go`
- new source — `examples/containers/sched.oro java`
- new source — `examples/containers/sched.oro windows`
- new source — `examples/containers/schedule.oro browser`
- new source — `examples/containers/schedule.oro go`
- new source — `examples/containers/schedule.oro java`
- new source — `examples/containers/schedule.oro windows`
- new source — `examples/files/copy.oro browser`
- new source — `examples/files/copy.oro go`
- new source — `examples/files/copy.oro java`
- new source — `examples/files/copy.oro windows`
- new source — `examples/files/du.oro browser`
- new source — `examples/files/du.oro go`
- new source — `examples/files/du.oro java`
- new source — `examples/files/du.oro windows`
- new source — `examples/files/ls.oro browser`
- new source — `examples/files/ls.oro go`
- new source — `examples/files/ls.oro java`
- new source — `examples/files/ls.oro windows`
- new source — `examples/files/photos.oro browser`
- new source — `examples/files/photos.oro go`
- new source — `examples/files/photos.oro java`
- new source — `examples/files/photos.oro windows`
- compiler output changed — `examples/gosrc/typeck.oro windows`
- new source — `examples/graph/freight.oro browser`
- new source — `examples/graph/freight.oro go`
- new source — `examples/graph/freight.oro java`
- new source — `examples/graph/freight.oro windows`
- new source — `examples/graph/touched.oro browser`
- new source — `examples/graph/touched.oro go`
- new source — `examples/graph/touched.oro java`
- new source — `examples/graph/touched.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/hash/random.oro windows`
- emitted text changed — `examples/io/cmp.oro windows`
- compiler output changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- compiler output changed — `examples/io/freq.oro windows`
- new source — `examples/io/hexd.oro browser`
- new source — `examples/io/hexd.oro go`
- new source — `examples/io/hexd.oro java`
- new source — `examples/io/hexd.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- compiler output changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- compiler output changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/peg.oro browser`
- compiler output changed — `examples/json/peg.oro browser`
- emitted text changed — `examples/json/peg.oro go`
- compiler output changed — `examples/json/peg.oro go`
- emitted text changed — `examples/json/peg.oro java`
- compiler output changed — `examples/json/peg.oro java`
- emitted text changed — `examples/json/peg.oro windows`
- compiler output changed — `examples/json/peg.oro windows`
- new source — `examples/json/squeeze.oro browser`
- new source — `examples/json/squeeze.oro go`
- new source — `examples/json/squeeze.oro java`
- new source — `examples/json/squeeze.oro windows`
- emitted text changed — `examples/json/tokenize.oro windows`
- emitted text changed — `examples/json/tree.oro windows`
- new source — `examples/json/why.oro browser`
- new source — `examples/json/why.oro go`
- new source — `examples/json/why.oro java`
- new source — `examples/json/why.oro windows`
- emitted text changed — `examples/kara/workspace.oro windows`
- emitted text changed — `examples/lines/paras.oro go`
- compiler output changed — `examples/lines/paras.oro go`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text renamed (α) — `examples/logic/linkrev.oro browser`
- emitted text renamed (α) — `examples/logic/linkrev.oro go`
- emitted text renamed (α) — `examples/logic/linkrev.oro java`
- emitted text changed — `examples/logic/linkrev.oro windows`
- emitted text changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/msort.oro windows`
- compiler output changed — `examples/logic/segment.oro browser`
- compiler output changed — `examples/logic/segment.oro go`
- compiler output changed — `examples/logic/segment.oro java`
- emitted text changed — `examples/logic/segment.oro windows`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro windows`
- compiler output changed — `examples/logic/windowtext.oro browser`
- compiler output changed — `examples/logic/windowtext.oro go`
- compiler output changed — `examples/logic/windowtext.oro java`
- emitted text changed — `examples/logic/windowtext.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/window.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- compiler output changed — `examples/native/caret-win.oro browser`
- compiler output changed — `examples/native/caret-win.oro go`
- compiler output changed — `examples/native/caret-win.oro java`
- emitted text changed — `examples/native/caret-win.oro windows`
- compiler output changed — `examples/native/caret-win.oro windows`
- compiler output changed — `examples/native/dpi-win.oro browser`
- compiler output changed — `examples/native/dpi-win.oro go`
- compiler output changed — `examples/native/dpi-win.oro java`
- emitted text changed — `examples/native/dpi-win.oro windows`
- compiler output changed — `examples/native/find-win.oro browser`
- compiler output changed — `examples/native/find-win.oro go`
- compiler output changed — `examples/native/find-win.oro java`
- emitted text changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/generic-win.oro windows`
- compiler output changed — `examples/native/header-win.oro browser`
- compiler output changed — `examples/native/header-win.oro go`
- compiler output changed — `examples/native/header-win.oro java`
- emitted text changed — `examples/native/header-win.oro windows`
- compiler output changed — `examples/native/hello-win.oro browser`
- compiler output changed — `examples/native/hello-win.oro go`
- compiler output changed — `examples/native/hello-win.oro java`
- emitted text changed — `examples/native/hello-win.oro windows`
- compiler output changed — `examples/native/listview-win.oro browser`
- compiler output changed — `examples/native/listview-win.oro go`
- compiler output changed — `examples/native/listview-win.oro java`
- emitted text changed — `examples/native/listview-win.oro windows`
- compiler output changed — `examples/native/note-win.oro browser`
- compiler output changed — `examples/native/note-win.oro go`
- compiler output changed — `examples/native/note-win.oro java`
- emitted text changed — `examples/native/note-win.oro windows`
- emitted text changed — `examples/native/report-win.oro windows`
- compiler output changed — `examples/native/shortcircuit-win.oro browser`
- compiler output changed — `examples/native/shortcircuit-win.oro go`
- compiler output changed — `examples/native/shortcircuit-win.oro java`
- emitted text changed — `examples/native/shortcircuit-win.oro windows`
- emitted text changed — `examples/native/smooth-go.oro windows`
- compiler output changed — `examples/native/tail-win.oro browser`
- compiler output changed — `examples/native/tail-win.oro go`
- compiler output changed — `examples/native/tail-win.oro java`
- emitted text changed — `examples/native/tail-win.oro windows`
- compiler output changed — `examples/native/wndproc-win.oro browser`
- compiler output changed — `examples/native/wndproc-win.oro go`
- compiler output changed — `examples/native/wndproc-win.oro java`
- emitted text changed — `examples/native/wndproc-win.oro windows`
- emitted text changed — `examples/native/wordcount-win.oro windows`
- compiler output changed — `examples/net/callrpc.oro windows`
- new source — `examples/net/pages.oro browser`
- new source — `examples/net/pages.oro go`
- new source — `examples/net/pages.oro java`
- new source — `examples/net/pages.oro windows`
- new source — `examples/num/balance.oro browser`
- new source — `examples/num/balance.oro go`
- new source — `examples/num/balance.oro java`
- new source — `examples/num/balance.oro windows`
- new source — `examples/num/brake.oro browser`
- new source — `examples/num/brake.oro go`
- new source — `examples/num/brake.oro java`
- new source — `examples/num/brake.oro windows`
- new source — `examples/num/calc.oro browser`
- new source — `examples/num/calc.oro go`
- new source — `examples/num/calc.oro java`
- new source — `examples/num/calc.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- compiler output changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- new source — `examples/num/period.oro browser`
- new source — `examples/num/period.oro go`
- new source — `examples/num/period.oro java`
- new source — `examples/num/period.oro windows`
- new source — `examples/num/strangers.oro browser`
- new source — `examples/num/strangers.oro go`
- new source — `examples/num/strangers.oro java`
- new source — `examples/num/strangers.oro windows`
- new source — `examples/num/tilings.oro browser`
- new source — `examples/num/tilings.oro go`
- new source — `examples/num/tilings.oro java`
- new source — `examples/num/tilings.oro windows`
- emitted text changed — `examples/num/ybc7289.oro windows`
- emitted text changed — `examples/os/every.oro go`
- compiler output changed — `examples/os/every.oro go`
- new source — `examples/page/links.oro browser`
- new source — `examples/page/links.oro go`
- new source — `examples/page/links.oro java`
- new source — `examples/page/links.oro windows`
- emitted text changed — `examples/page/reflex.oro browser`
- emitted text changed — `examples/pe/pe.oro go`
- compiler output changed — `examples/pe/pe.oro go`
- emitted text changed — `examples/pe/pe.oro java`
- compiler output changed — `examples/pe/pe.oro java`
- emitted text changed — `examples/pe/pe.oro windows`
- compiler output changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/processes/front.oro browser`
- emitted text changed — `examples/processes/front.oro go`
- emitted text changed — `examples/processes/front.oro windows`
- emitted text changed — `examples/processes/group.oro browser`
- emitted text changed — `examples/processes/group.oro go`
- emitted text changed — `examples/processes/group.oro windows`
- emitted text changed — `examples/processes/late.oro browser`
- emitted text changed — `examples/processes/late.oro go`
- emitted text changed — `examples/processes/late.oro windows`
- emitted text renamed (α) — `examples/processes/primes.oro browser`
- emitted text renamed (α) — `examples/processes/primes.oro go`
- emitted text changed — `examples/processes/primes.oro windows`
- emitted text renamed (α) — `examples/processes/room.oro browser`
- emitted text changed — `examples/processes/room.oro go`
- emitted text changed — `examples/processes/room.oro windows`
- new source — `examples/processes/tickets.oro browser`
- new source — `examples/processes/tickets.oro go`
- new source — `examples/processes/tickets.oro java`
- new source — `examples/processes/tickets.oro windows`
- emitted text changed — `examples/processes/total.oro browser`
- emitted text changed — `examples/processes/total.oro go`
- emitted text changed — `examples/processes/total.oro windows`
- new source — `examples/report/sales.oro browser`
- new source — `examples/report/sales.oro go`
- new source — `examples/report/sales.oro java`
- new source — `examples/report/sales.oro windows`
- new source — `examples/report/tills.oro browser`
- new source — `examples/report/tills.oro go`
- new source — `examples/report/tills.oro java`
- new source — `examples/report/tills.oro windows`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/shoelace.oro windows`
- compiler output changed — `examples/table/sieve-win.oro browser`
- compiler output changed — `examples/table/sieve-win.oro go`
- compiler output changed — `examples/table/sieve-win.oro java`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro windows`
- new source — `examples/text/expenses.oro browser`
- new source — `examples/text/expenses.oro go`
- new source — `examples/text/expenses.oro java`
- new source — `examples/text/expenses.oro windows`
- new source — `examples/types/infer.oro browser`
- new source — `examples/types/infer.oro go`
- new source — `examples/types/infer.oro java`
- new source — `examples/types/infer.oro windows`
- new source — `examples/win/accounts.oro browser`
- new source — `examples/win/accounts.oro go`
- new source — `examples/win/accounts.oro java`
- new source — `examples/win/accounts.oro windows`
- compiler output changed — `examples/win/acl.oro browser`
- compiler output changed — `examples/win/acl.oro go`
- compiler output changed — `examples/win/acl.oro java`
- emitted text changed — `examples/win/acl.oro windows`
- compiler output changed — `examples/win/alike.oro browser`
- compiler output changed — `examples/win/alike.oro go`
- compiler output changed — `examples/win/alike.oro java`
- emitted text changed — `examples/win/alike.oro windows`
- compiler output changed — `examples/win/alike.oro windows`
- new source — `examples/win/allowed.oro browser`
- new source — `examples/win/allowed.oro go`
- new source — `examples/win/allowed.oro java`
- new source — `examples/win/allowed.oro windows`
- new source — `examples/win/argued.oro browser`
- new source — `examples/win/argued.oro go`
- new source — `examples/win/argued.oro java`
- new source — `examples/win/argued.oro windows`
- compiler output changed — `examples/win/asked.oro browser`
- compiler output changed — `examples/win/asked.oro go`
- compiler output changed — `examples/win/asked.oro java`
- emitted text changed — `examples/win/asked.oro windows`
- compiler output changed — `examples/win/asked.oro windows`
- new source — `examples/win/carried.oro browser`
- new source — `examples/win/carried.oro go`
- new source — `examples/win/carried.oro java`
- new source — `examples/win/carried.oro windows`
- compiler output changed — `examples/win/catalog.oro browser`
- compiler output changed — `examples/win/catalog.oro go`
- compiler output changed — `examples/win/catalog.oro java`
- emitted text changed — `examples/win/catalog.oro windows`
- compiler output changed — `examples/win/catalog.oro windows`
- new source — `examples/win/cells.oro browser`
- new source — `examples/win/cells.oro go`
- new source — `examples/win/cells.oro java`
- new source — `examples/win/cells.oro windows`
- emitted text changed — `examples/win/changes.oro windows`
- compiler output changed — `examples/win/changes.oro windows`
- compiler output changed — `examples/win/chart.oro browser`
- compiler output changed — `examples/win/chart.oro go`
- compiler output changed — `examples/win/chart.oro java`
- emitted text changed — `examples/win/chart.oro windows`
- compiler output changed — `examples/win/chart.oro windows`
- compiler output changed — `examples/win/devices.oro browser`
- compiler output changed — `examples/win/devices.oro go`
- compiler output changed — `examples/win/devices.oro java`
- emitted text changed — `examples/win/devices.oro windows`
- compiler output changed — `examples/win/devices.oro windows`
- compiler output changed — `examples/win/displays.oro browser`
- compiler output changed — `examples/win/displays.oro go`
- compiler output changed — `examples/win/displays.oro java`
- emitted text changed — `examples/win/displays.oro windows`
- compiler output changed — `examples/win/domain.oro browser`
- compiler output changed — `examples/win/domain.oro go`
- compiler output changed — `examples/win/domain.oro java`
- emitted text changed — `examples/win/domain.oro windows`
- compiler output changed — `examples/win/domain.oro windows`
- compiler output changed — `examples/win/drivers.oro browser`
- compiler output changed — `examples/win/drivers.oro go`
- compiler output changed — `examples/win/drivers.oro java`
- emitted text changed — `examples/win/drivers.oro windows`
- emitted text changed — `examples/win/drives.oro windows`
- compiler output changed — `examples/win/edition.oro browser`
- compiler output changed — `examples/win/edition.oro go`
- compiler output changed — `examples/win/edition.oro java`
- emitted text changed — `examples/win/edition.oro windows`
- compiler output changed — `examples/win/edition.oro windows`
- new source — `examples/win/environ.oro browser`
- new source — `examples/win/environ.oro go`
- new source — `examples/win/environ.oro java`
- new source — `examples/win/environ.oro windows`
- new source — `examples/win/events.oro browser`
- new source — `examples/win/events.oro go`
- new source — `examples/win/events.oro java`
- new source — `examples/win/events.oro windows`
- compiler output changed — `examples/win/explain.oro browser`
- compiler output changed — `examples/win/explain.oro go`
- compiler output changed — `examples/win/explain.oro java`
- emitted text changed — `examples/win/explain.oro windows`
- compiler output changed — `examples/win/explain.oro windows`
- new source — `examples/win/faces.oro browser`
- new source — `examples/win/faces.oro go`
- new source — `examples/win/faces.oro java`
- new source — `examples/win/faces.oro windows`
- compiler output changed — `examples/win/family.oro browser`
- compiler output changed — `examples/win/family.oro go`
- compiler output changed — `examples/win/family.oro java`
- emitted text changed — `examples/win/family.oro windows`
- compiler output changed — `examples/win/family.oro windows`
- new source — `examples/win/fetch.oro browser`
- new source — `examples/win/fetch.oro go`
- new source — `examples/win/fetch.oro java`
- new source — `examples/win/fetch.oro windows`
- emitted text changed — `examples/win/figures.oro windows`
- compiler output changed — `examples/win/figures.oro windows`
- compiler output changed — `examples/win/fold.oro browser`
- compiler output changed — `examples/win/fold.oro go`
- compiler output changed — `examples/win/fold.oro java`
- emitted text changed — `examples/win/fold.oro windows`
- compiler output changed — `examples/win/fold.oro windows`
- compiler output changed — `examples/win/folders.oro browser`
- compiler output changed — `examples/win/folders.oro go`
- compiler output changed — `examples/win/folders.oro java`
- emitted text changed — `examples/win/folders.oro windows`
- compiler output changed — `examples/win/folders.oro windows`
- new source — `examples/win/gather.oro browser`
- new source — `examples/win/gather.oro go`
- new source — `examples/win/gather.oro java`
- new source — `examples/win/gather.oro windows`
- new source — `examples/win/holders.oro browser`
- new source — `examples/win/holders.oro go`
- new source — `examples/win/holders.oro java`
- new source — `examples/win/holders.oro windows`
- new source — `examples/win/hops.oro browser`
- new source — `examples/win/hops.oro go`
- new source — `examples/win/hops.oro java`
- new source — `examples/win/hops.oro windows`
- compiler output changed — `examples/win/image.oro browser`
- compiler output changed — `examples/win/image.oro go`
- compiler output changed — `examples/win/image.oro java`
- emitted text changed — `examples/win/image.oro windows`
- compiler output changed — `examples/win/ink.oro browser`
- compiler output changed — `examples/win/ink.oro go`
- compiler output changed — `examples/win/ink.oro java`
- emitted text changed — `examples/win/ink.oro windows`
- new source — `examples/win/keeper.oro browser`
- new source — `examples/win/keeper.oro go`
- new source — `examples/win/keeper.oro java`
- new source — `examples/win/keeper.oro windows`
- new source — `examples/win/kin.oro browser`
- new source — `examples/win/kin.oro go`
- new source — `examples/win/kin.oro java`
- new source — `examples/win/kin.oro windows`
- compiler output changed — `examples/win/lesser.oro browser`
- compiler output changed — `examples/win/lesser.oro go`
- compiler output changed — `examples/win/lesser.oro java`
- emitted text changed — `examples/win/lesser.oro windows`
- compiler output changed — `examples/win/link.oro browser`
- compiler output changed — `examples/win/link.oro go`
- compiler output changed — `examples/win/link.oro java`
- emitted text changed — `examples/win/link.oro windows`
- compiler output changed — `examples/win/link.oro windows`
- new source — `examples/win/loaded.oro browser`
- new source — `examples/win/loaded.oro go`
- new source — `examples/win/loaded.oro java`
- new source — `examples/win/loaded.oro windows`
- new source — `examples/win/logons.oro browser`
- new source — `examples/win/logons.oro go`
- new source — `examples/win/logons.oro java`
- new source — `examples/win/logons.oro windows`
- new source — `examples/win/logs.oro browser`
- new source — `examples/win/logs.oro go`
- new source — `examples/win/logs.oro java`
- new source — `examples/win/logs.oro windows`
- new source — `examples/win/lookup.oro browser`
- new source — `examples/win/lookup.oro go`
- new source — `examples/win/lookup.oro java`
- new source — `examples/win/lookup.oro windows`
- compiler output changed — `examples/win/loopback.oro browser`
- compiler output changed — `examples/win/loopback.oro go`
- compiler output changed — `examples/win/loopback.oro java`
- emitted text changed — `examples/win/loopback.oro windows`
- compiler output changed — `examples/win/measure.oro browser`
- compiler output changed — `examples/win/measure.oro go`
- compiler output changed — `examples/win/measure.oro java`
- emitted text changed — `examples/win/measure.oro windows`
- compiler output changed — `examples/win/measure.oro windows`
- new source — `examples/win/members.oro browser`
- new source — `examples/win/members.oro go`
- new source — `examples/win/members.oro java`
- new source — `examples/win/members.oro windows`
- emitted text changed — `examples/win/mirror.oro windows`
- compiler output changed — `examples/win/mirror.oro windows`
- compiler output changed — `examples/win/money.oro browser`
- compiler output changed — `examples/win/money.oro go`
- compiler output changed — `examples/win/money.oro java`
- emitted text changed — `examples/win/money.oro windows`
- compiler output changed — `examples/win/money.oro windows`
- compiler output changed — `examples/win/monitors.oro browser`
- compiler output changed — `examples/win/monitors.oro go`
- compiler output changed — `examples/win/monitors.oro java`
- emitted text changed — `examples/win/monitors.oro windows`
- compiler output changed — `examples/win/names.oro browser`
- compiler output changed — `examples/win/names.oro go`
- compiler output changed — `examples/win/names.oro java`
- emitted text changed — `examples/win/names.oro windows`
- compiler output changed — `examples/win/names.oro windows`
- compiler output changed — `examples/win/natural.oro browser`
- compiler output changed — `examples/win/natural.oro go`
- compiler output changed — `examples/win/natural.oro java`
- emitted text changed — `examples/win/natural.oro windows`
- compiler output changed — `examples/win/natural.oro windows`
- compiler output changed — `examples/win/network.oro browser`
- compiler output changed — `examples/win/network.oro go`
- compiler output changed — `examples/win/network.oro java`
- emitted text changed — `examples/win/network.oro windows`
- compiler output changed — `examples/win/numbered.oro browser`
- compiler output changed — `examples/win/numbered.oro go`
- compiler output changed — `examples/win/numbered.oro java`
- emitted text changed — `examples/win/numbered.oro windows`
- new source — `examples/win/oid.oro browser`
- new source — `examples/win/oid.oro go`
- new source — `examples/win/oid.oro java`
- new source — `examples/win/oid.oro windows`
- compiler output changed — `examples/win/owner.oro browser`
- compiler output changed — `examples/win/owner.oro go`
- compiler output changed — `examples/win/owner.oro java`
- emitted text changed — `examples/win/owner.oro windows`
- compiler output changed — `examples/win/owner.oro windows`
- compiler output changed — `examples/win/package.oro browser`
- compiler output changed — `examples/win/package.oro go`
- compiler output changed — `examples/win/package.oro java`
- emitted text changed — `examples/win/package.oro windows`
- compiler output changed — `examples/win/package.oro windows`
- compiler output changed — `examples/win/parent.oro browser`
- compiler output changed — `examples/win/parent.oro go`
- compiler output changed — `examples/win/parent.oro java`
- emitted text changed — `examples/win/parent.oro windows`
- compiler output changed — `examples/win/parent.oro windows`
- compiler output changed — `examples/win/paths.oro browser`
- compiler output changed — `examples/win/paths.oro go`
- compiler output changed — `examples/win/paths.oro java`
- emitted text changed — `examples/win/paths.oro windows`
- compiler output changed — `examples/win/paths.oro windows`
- compiler output changed — `examples/win/picture.oro browser`
- compiler output changed — `examples/win/picture.oro go`
- compiler output changed — `examples/win/picture.oro java`
- emitted text changed — `examples/win/picture.oro windows`
- compiler output changed — `examples/win/ping.oro browser`
- compiler output changed — `examples/win/ping.oro go`
- compiler output changed — `examples/win/ping.oro java`
- emitted text changed — `examples/win/ping.oro windows`
- compiler output changed — `examples/win/ping.oro windows`
- compiler output changed — `examples/win/query.oro browser`
- compiler output changed — `examples/win/query.oro go`
- compiler output changed — `examples/win/query.oro java`
- emitted text changed — `examples/win/query.oro windows`
- compiler output changed — `examples/win/query.oro windows`
- new source — `examples/win/records.oro browser`
- new source — `examples/win/records.oro go`
- new source — `examples/win/records.oro java`
- new source — `examples/win/records.oro windows`
- new source — `examples/win/relay.oro browser`
- new source — `examples/win/relay.oro go`
- new source — `examples/win/relay.oro java`
- new source — `examples/win/relay.oro windows`
- compiler output changed — `examples/win/reply.oro browser`
- compiler output changed — `examples/win/reply.oro go`
- compiler output changed — `examples/win/reply.oro java`
- emitted text changed — `examples/win/reply.oro windows`
- compiler output changed — `examples/win/reply.oro windows`
- compiler output changed — `examples/win/rights.oro browser`
- compiler output changed — `examples/win/rights.oro go`
- compiler output changed — `examples/win/rights.oro java`
- emitted text changed — `examples/win/rights.oro windows`
- compiler output changed — `examples/win/roots.oro browser`
- compiler output changed — `examples/win/roots.oro go`
- compiler output changed — `examples/win/roots.oro java`
- emitted text changed — `examples/win/roots.oro windows`
- compiler output changed — `examples/win/roots.oro windows`
- compiler output changed — `examples/win/route.oro browser`
- compiler output changed — `examples/win/route.oro go`
- compiler output changed — `examples/win/route.oro java`
- emitted text changed — `examples/win/route.oro windows`
- compiler output changed — `examples/win/route.oro windows`
- new source — `examples/win/routes.oro browser`
- new source — `examples/win/routes.oro go`
- new source — `examples/win/routes.oro java`
- new source — `examples/win/routes.oro windows`
- compiler output changed — `examples/win/screen.oro browser`
- compiler output changed — `examples/win/screen.oro go`
- compiler output changed — `examples/win/screen.oro java`
- emitted text changed — `examples/win/screen.oro windows`
- compiler output changed — `examples/win/screen.oro windows`
- new source — `examples/win/secret.oro browser`
- new source — `examples/win/secret.oro go`
- new source — `examples/win/secret.oro java`
- new source — `examples/win/secret.oro windows`
- new source — `examples/win/services.oro browser`
- new source — `examples/win/services.oro go`
- new source — `examples/win/services.oro java`
- new source — `examples/win/services.oro windows`
- new source — `examples/win/sessions.oro browser`
- new source — `examples/win/sessions.oro go`
- new source — `examples/win/sessions.oro java`
- new source — `examples/win/sessions.oro windows`
- compiler output changed — `examples/win/shades.oro browser`
- compiler output changed — `examples/win/shades.oro go`
- compiler output changed — `examples/win/shades.oro java`
- emitted text changed — `examples/win/shades.oro windows`
- compiler output changed — `examples/win/shades.oro windows`
- new source — `examples/win/shares.oro browser`
- new source — `examples/win/shares.oro go`
- new source — `examples/win/shares.oro java`
- new source — `examples/win/shares.oro windows`
- new source — `examples/win/signed.oro browser`
- new source — `examples/win/signed.oro go`
- new source — `examples/win/signed.oro java`
- new source — `examples/win/signed.oro windows`
- compiler output changed — `examples/win/sniff.oro browser`
- compiler output changed — `examples/win/sniff.oro go`
- compiler output changed — `examples/win/sniff.oro java`
- emitted text changed — `examples/win/sniff.oro windows`
- compiler output changed — `examples/win/sniff.oro windows`
- compiler output changed — `examples/win/sound.oro browser`
- compiler output changed — `examples/win/sound.oro go`
- compiler output changed — `examples/win/sound.oro java`
- emitted text changed — `examples/win/sound.oro windows`
- compiler output changed — `examples/win/sound.oro windows`
- compiler output changed — `examples/win/spelled.oro browser`
- compiler output changed — `examples/win/spelled.oro go`
- compiler output changed — `examples/win/spelled.oro java`
- emitted text changed — `examples/win/spelled.oro windows`
- compiler output changed — `examples/win/spelled.oro windows`
- compiler output changed — `examples/win/squeeze.oro browser`
- compiler output changed — `examples/win/squeeze.oro go`
- compiler output changed — `examples/win/squeeze.oro java`
- emitted text changed — `examples/win/squeeze.oro windows`
- compiler output changed — `examples/win/squeeze.oro windows`
- compiler output changed — `examples/win/streams.oro browser`
- compiler output changed — `examples/win/streams.oro go`
- compiler output changed — `examples/win/streams.oro java`
- emitted text changed — `examples/win/streams.oro windows`
- compiler output changed — `examples/win/streams.oro windows`
- compiler output changed — `examples/win/stretch.oro browser`
- compiler output changed — `examples/win/stretch.oro go`
- compiler output changed — `examples/win/stretch.oro java`
- emitted text changed — `examples/win/stretch.oro windows`
- compiler output changed — `examples/win/stretch.oro windows`
- new source — `examples/win/suites.oro browser`
- new source — `examples/win/suites.oro go`
- new source — `examples/win/suites.oro java`
- new source — `examples/win/suites.oro windows`
- compiler output changed — `examples/win/sums.oro browser`
- compiler output changed — `examples/win/sums.oro go`
- compiler output changed — `examples/win/sums.oro java`
- emitted text changed — `examples/win/sums.oro windows`
- compiler output changed — `examples/win/sums.oro windows`
- new source — `examples/win/tasks.oro browser`
- new source — `examples/win/tasks.oro go`
- new source — `examples/win/tasks.oro java`
- new source — `examples/win/tasks.oro windows`
- emitted text changed — `examples/win/timed.oro windows`
- new source — `examples/win/tongues.oro browser`
- new source — `examples/win/tongues.oro go`
- new source — `examples/win/tongues.oro java`
- new source — `examples/win/tongues.oro windows`
- new source — `examples/win/turn.oro browser`
- new source — `examples/win/turn.oro go`
- new source — `examples/win/turn.oro java`
- new source — `examples/win/turn.oro windows`
- new source — `examples/win/typed.oro browser`
- new source — `examples/win/typed.oro go`
- new source — `examples/win/typed.oro java`
- new source — `examples/win/typed.oro windows`
- compiler output changed — `examples/win/uncovered.oro browser`
- compiler output changed — `examples/win/uncovered.oro go`
- compiler output changed — `examples/win/uncovered.oro java`
- emitted text changed — `examples/win/uncovered.oro windows`
- compiler output changed — `examples/win/uncovered.oro windows`
- compiler output changed — `examples/win/uuid.oro browser`
- compiler output changed — `examples/win/uuid.oro go`
- compiler output changed — `examples/win/uuid.oro java`
- emitted text changed — `examples/win/uuid.oro windows`
- compiler output changed — `examples/win/uuid.oro windows`
- compiler output changed — `examples/win/vault.oro browser`
- compiler output changed — `examples/win/vault.oro go`
- compiler output changed — `examples/win/vault.oro java`
- emitted text changed — `examples/win/vault.oro windows`
- compiler output changed — `examples/win/vault.oro windows`
- compiler output changed — `examples/win/version.oro browser`
- compiler output changed — `examples/win/version.oro go`
- compiler output changed — `examples/win/version.oro java`
- emitted text changed — `examples/win/version.oro windows`
- compiler output changed — `examples/win/version.oro windows`
- compiler output changed — `examples/win/volumes.oro browser`
- compiler output changed — `examples/win/volumes.oro go`
- compiler output changed — `examples/win/volumes.oro java`
- emitted text changed — `examples/win/volumes.oro windows`
- compiler output changed — `examples/win/volumes.oro windows`
- compiler output changed — `examples/win/walk.oro browser`
- compiler output changed — `examples/win/walk.oro go`
- compiler output changed — `examples/win/walk.oro java`
- emitted text changed — `examples/win/walk.oro windows`
- compiler output changed — `examples/win/walk.oro windows`
- new source — `examples/win/ways.oro browser`
- new source — `examples/win/ways.oro go`
- new source — `examples/win/ways.oro java`
- new source — `examples/win/ways.oro windows`
- compiler output changed — `examples/win/web.oro browser`
- compiler output changed — `examples/win/web.oro go`
- compiler output changed — `examples/win/web.oro java`
- emitted text changed — `examples/win/web.oro windows`
- compiler output changed — `examples/win/web.oro windows`
- compiler output changed — `examples/win/wellformed.oro browser`
- compiler output changed — `examples/win/wellformed.oro go`
- compiler output changed — `examples/win/wellformed.oro java`
- emitted text changed — `examples/win/wellformed.oro windows`
- new source — `examples/win/whereis.oro browser`
- new source — `examples/win/whereis.oro go`
- new source — `examples/win/whereis.oro java`
- new source — `examples/win/whereis.oro windows`
- new source — `examples/win/wireless.oro browser`
- new source — `examples/win/wireless.oro go`
- new source — `examples/win/wireless.oro java`
- new source — `examples/win/wireless.oro windows`
- compiler output changed — `examples/win/words.oro browser`
- compiler output changed — `examples/win/words.oro go`
- compiler output changed — `examples/win/words.oro java`
- emitted text changed — `examples/win/words.oro windows`
- compiler output changed — `examples/win/words.oro windows`
- compiler output changed — `examples/win/zones.oro browser`
- compiler output changed — `examples/win/zones.oro go`
- compiler output changed — `examples/win/zones.oro java`
- emitted text changed — `examples/win/zones.oro windows`
- compiler output changed — `examples/win/zones.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows`
- new source — `gauntlet/differential/cases/calendar.oro browser`
- new source — `gauntlet/differential/cases/calendar.oro go`
- new source — `gauntlet/differential/cases/calendar.oro java`
- new source — `gauntlet/differential/cases/calendar.oro windows`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/eq.oro browser`
- emitted text changed — `gauntlet/differential/cases/eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- compiler output changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/lexorder.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/mod64.oro windows`
- emitted text changed — `gauntlet/differential/cases/nonempty.oro windows`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows`
- compiler output changed — `gauntlet/differential/cases/nulfree.oro windows`
- emitted text changed — `gauntlet/differential/cases/packet.oro windows`
- emitted text changed — `gauntlet/differential/cases/parts.oro windows`
- new source — `gauntlet/differential/cases/paths.oro browser`
- new source — `gauntlet/differential/cases/paths.oro go`
- new source — `gauntlet/differential/cases/paths.oro java`
- new source — `gauntlet/differential/cases/paths.oro windows`
- emitted text changed — `gauntlet/differential/cases/payload-parts.oro windows`
- emitted text changed — `gauntlet/differential/cases/pow-big.oro windows`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/sort-places.oro windows`
- emitted text renamed (α) — `gauntlet/differential/cases/table-eq.oro browser`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro windows`
- emitted text changed — `gauntlet/differential/cases/wide-seed.oro windows`
- new source — `lib/next/calendar.oro browser`
- new source — `lib/next/calendar.oro go`
- new source — `lib/next/calendar.oro java`
- new source — `lib/next/calendar.oro windows`
- new source — `lib/next/call.oro browser`
- new source — `lib/next/call.oro go`
- new source — `lib/next/call.oro java`
- new source — `lib/next/call.oro windows`
- new source — `lib/next/console.oro browser`
- new source — `lib/next/console.oro go`
- new source — `lib/next/console.oro java`
- new source — `lib/next/console.oro windows`
- new source — `lib/next/console/go.oro browser`
- new source — `lib/next/console/go.oro go`
- new source — `lib/next/console/go.oro java`
- new source — `lib/next/console/go.oro windows`
- new source — `lib/next/console/windows.oro browser`
- new source — `lib/next/console/windows.oro go`
- new source — `lib/next/console/windows.oro java`
- new source — `lib/next/console/windows.oro windows`
- new source — `lib/next/csv.oro browser`
- new source — `lib/next/csv.oro go`
- new source — `lib/next/csv.oro java`
- new source — `lib/next/csv.oro windows`
- new source — `lib/next/fenwick.oro browser`
- new source — `lib/next/fenwick.oro go`
- new source — `lib/next/fenwick.oro java`
- new source — `lib/next/fenwick.oro windows`
- new source — `lib/next/files.oro browser`
- new source — `lib/next/files.oro go`
- new source — `lib/next/files.oro java`
- new source — `lib/next/files.oro windows`
- new source — `lib/next/files/go.oro browser`
- new source — `lib/next/files/go.oro go`
- new source — `lib/next/files/go.oro java`
- new source — `lib/next/files/go.oro windows`
- new source — `lib/next/files/windows.oro browser`
- new source — `lib/next/files/windows.oro go`
- new source — `lib/next/files/windows.oro java`
- new source — `lib/next/files/windows.oro windows`
- new source — `lib/next/fold.oro browser`
- new source — `lib/next/fold.oro go`
- new source — `lib/next/fold.oro java`
- new source — `lib/next/fold.oro windows`
- new source — `lib/next/format.oro browser`
- new source — `lib/next/format.oro go`
- new source — `lib/next/format.oro java`
- new source — `lib/next/format.oro windows`
- new source — `lib/next/heap.oro browser`
- new source — `lib/next/heap.oro go`
- new source — `lib/next/heap.oro java`
- new source — `lib/next/heap.oro windows`
- new source — `lib/next/hex.oro browser`
- new source — `lib/next/hex.oro go`
- new source — `lib/next/hex.oro java`
- new source — `lib/next/hex.oro windows`
- new source — `lib/next/list.oro browser`
- new source — `lib/next/list.oro go`
- new source — `lib/next/list.oro java`
- new source — `lib/next/list.oro windows`
- new source — `lib/next/matrix.oro browser`
- new source — `lib/next/matrix.oro go`
- new source — `lib/next/matrix.oro java`
- new source — `lib/next/matrix.oro windows`
- new source — `lib/next/numeral.oro browser`
- new source — `lib/next/numeral.oro go`
- new source — `lib/next/numeral.oro java`
- new source — `lib/next/numeral.oro windows`
- new source — `lib/next/occurs.oro browser`
- new source — `lib/next/occurs.oro go`
- new source — `lib/next/occurs.oro java`
- new source — `lib/next/occurs.oro windows`
- new source — `lib/next/ordered.oro browser`
- new source — `lib/next/ordered.oro go`
- new source — `lib/next/ordered.oro java`
- new source — `lib/next/ordered.oro windows`
- new source — `lib/next/path.oro browser`
- new source — `lib/next/path.oro go`
- new source — `lib/next/path.oro java`
- new source — `lib/next/path.oro windows`
- new source — `lib/next/pool.oro browser`
- new source — `lib/next/pool.oro go`
- new source — `lib/next/pool.oro java`
- new source — `lib/next/pool.oro windows`
- new source — `lib/next/power.oro browser`
- new source — `lib/next/power.oro go`
- new source — `lib/next/power.oro java`
- new source — `lib/next/power.oro windows`
- new source — `lib/next/prolog.oro browser`
- new source — `lib/next/prolog.oro go`
- new source — `lib/next/prolog.oro java`
- new source — `lib/next/prolog.oro windows`
- new source — `lib/next/random.oro browser`
- new source — `lib/next/random.oro go`
- new source — `lib/next/random.oro java`
- new source — `lib/next/random.oro windows`
- new source — `lib/next/ratio.oro browser`
- new source — `lib/next/ratio.oro go`
- new source — `lib/next/ratio.oro java`
- new source — `lib/next/ratio.oro windows`
- new source — `lib/next/reach.oro browser`
- new source — `lib/next/reach.oro go`
- new source — `lib/next/reach.oro java`
- new source — `lib/next/reach.oro windows`
- new source — `lib/next/relation.oro browser`
- new source — `lib/next/relation.oro go`
- new source — `lib/next/relation.oro java`
- new source — `lib/next/relation.oro windows`
- new source — `lib/next/residue.oro browser`
- new source — `lib/next/residue.oro go`
- new source — `lib/next/residue.oro java`
- new source — `lib/next/residue.oro windows`
- new source — `lib/next/ring.oro browser`
- new source — `lib/next/ring.oro go`
- new source — `lib/next/ring.oro java`
- new source — `lib/next/ring.oro windows`
- new source — `lib/next/rules.oro browser`
- new source — `lib/next/rules.oro go`
- new source — `lib/next/rules.oro java`
- new source — `lib/next/rules.oro windows`
- new source — `lib/next/server.oro browser`
- new source — `lib/next/server.oro go`
- new source — `lib/next/server.oro java`
- new source — `lib/next/server.oro windows`
- new source — `lib/next/split.oro browser`
- new source — `lib/next/split.oro go`
- new source — `lib/next/split.oro java`
- new source — `lib/next/split.oro windows`
- new source — `lib/next/stat.oro browser`
- new source — `lib/next/stat.oro go`
- new source — `lib/next/stat.oro java`
- new source — `lib/next/stat.oro windows`
- new source — `lib/next/union.oro browser`
- new source — `lib/next/union.oro go`
- new source — `lib/next/union.oro java`
- new source — `lib/next/union.oro windows`
- new source — `lib/next/units.oro browser`
- new source — `lib/next/units.oro go`
- new source — `lib/next/units.oro java`
- new source — `lib/next/units.oro windows`
- new source — `lib/next/utf16.oro browser`
- new source — `lib/next/utf16.oro go`
- new source — `lib/next/utf16.oro java`
- new source — `lib/next/utf16.oro windows`
- new source — `lib/next/ways.oro browser`
- new source — `lib/next/ways.oro go`
- new source — `lib/next/ways.oro java`
- new source — `lib/next/ways.oro windows`
- new source — `lib/next/web.oro browser`
- new source — `lib/next/web.oro go`
- new source — `lib/next/web.oro java`
- new source — `lib/next/web.oro windows`
- new source — `lib/next/web/browser.oro browser`
- new source — `lib/next/web/browser.oro go`
- new source — `lib/next/web/browser.oro java`
- new source — `lib/next/web/browser.oro windows`
- new source — `lib/next/web/go.oro browser`
- new source — `lib/next/web/go.oro go`
- new source — `lib/next/web/go.oro java`
- new source — `lib/next/web/go.oro windows`
- new source — `lib/next/web/windows.oro browser`
- new source — `lib/next/web/windows.oro go`
- new source — `lib/next/web/windows.oro java`
- new source — `lib/next/web/windows.oro windows`
- emitted text changed — `lib/num/u128.oro windows`
- compiler output changed — `lib/win/print.oro browser`
- compiler output changed — `lib/win/print.oro go`
- compiler output changed — `lib/win/print.oro java`
- emitted text changed — `lib/win/print.oro windows`

## 2026-12-27 — on 56fcc9de4, with uncommitted changes

**Reason:** Two batches: a line said answers nothing; the sets of a function a header is given are owed; a sum past the word is seen to grow; a host's write keeps its name; Win32's eleventh stage; the library's vocabulary and texts; a notation's text holds the program's expressions, and units are sets; COM's objects; what a C struct owns; what is written stands while one writing of it does; Windows' handles are closed, each by what ends its kind; the nearest loops are searched first; a host's value has no end to find

2764 runs: 1479 emitted, 1285 refused; 26572 of 26574 integer operations bounded, 6581 of 6777 loops proven. compiler pass, differential pass, tooling pass.

409 change(s):

- emitted text changed — `examples/access/who.oro browser`
- compiler output changed — `examples/access/who.oro browser`
- emitted text changed — `examples/access/who.oro go`
- compiler output changed — `examples/access/who.oro go`
- emitted text changed — `examples/access/who.oro java`
- compiler output changed — `examples/access/who.oro java`
- emitted text changed — `examples/access/who.oro windows`
- compiler output changed — `examples/access/who.oro windows`
- emitted text changed — `examples/big/limbs.oro windows`
- emitted text changed — `examples/big/partitions.oro windows`
- emitted text changed — `examples/big/pidigits.oro windows`
- emitted text changed — `examples/big/popcount.oro browser`
- emitted text changed — `examples/big/popcount.oro go`
- emitted text changed — `examples/big/popcount.oro java`
- emitted text changed — `examples/big/popcount.oro windows`
- compiler output changed — `examples/big/popcount.oro windows`
- emitted text changed — `examples/big/stein.oro browser`
- emitted text changed — `examples/big/stein.oro go`
- emitted text changed — `examples/big/stein.oro java`
- emitted text changed — `examples/big/stein.oro windows`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/case/calendar.oro browser`
- emitted text changed — `examples/case/calendar.oro go`
- emitted text changed — `examples/case/calendar.oro java`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/codec/base32law.oro browser`
- emitted text changed — `examples/codec/base32law.oro go`
- emitted text changed — `examples/codec/base32law.oro java`
- emitted text changed — `examples/codec/base32law.oro windows`
- emitted text changed — `examples/codec/base64law.oro browser`
- emitted text changed — `examples/codec/base64law.oro go`
- emitted text changed — `examples/codec/base64law.oro java`
- emitted text changed — `examples/codec/base64law.oro windows`
- emitted text changed — `examples/codec/hexlaw.oro browser`
- emitted text changed — `examples/codec/hexlaw.oro go`
- emitted text changed — `examples/codec/hexlaw.oro java`
- emitted text changed — `examples/codec/hexlaw.oro windows`
- emitted text changed — `examples/codec/utf16law.oro windows`
- emitted text changed — `examples/containers/desk.oro windows`
- emitted text changed — `examples/containers/rankings.oro windows`
- emitted text changed — `examples/containers/sched.oro windows`
- emitted text changed — `examples/containers/schedule.oro windows`
- emitted text changed — `examples/files/copy.oro go`
- emitted text changed — `examples/files/copy.oro windows`
- emitted text changed — `examples/files/du.oro go`
- emitted text changed — `examples/files/du.oro windows`
- emitted text changed — `examples/files/ls.oro windows`
- emitted text changed — `examples/files/photos.oro go`
- compiler output changed — `examples/files/photos.oro go`
- emitted text changed — `examples/files/photos.oro windows`
- compiler output changed — `examples/files/photos.oro windows`
- new source — `examples/graph/fares.oro browser`
- new source — `examples/graph/fares.oro go`
- new source — `examples/graph/fares.oro java`
- new source — `examples/graph/fares.oro windows`
- emitted text changed — `examples/graph/freight.oro browser`
- compiler output changed — `examples/graph/freight.oro browser`
- emitted text changed — `examples/graph/freight.oro go`
- compiler output changed — `examples/graph/freight.oro go`
- emitted text changed — `examples/graph/freight.oro java`
- compiler output changed — `examples/graph/freight.oro java`
- emitted text changed — `examples/graph/freight.oro windows`
- compiler output changed — `examples/graph/freight.oro windows`
- emitted text changed — `examples/graph/touched.oro browser`
- emitted text changed — `examples/graph/touched.oro go`
- emitted text changed — `examples/graph/touched.oro java`
- emitted text changed — `examples/graph/touched.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/hash/random.oro windows`
- emitted text changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro go`
- emitted text changed — `examples/io/freq.oro java`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/hexd.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro go`
- emitted text changed — `examples/io/jsonfmt.oro java`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/squeeze.oro go`
- emitted text changed — `examples/json/squeeze.oro java`
- emitted text changed — `examples/json/squeeze.oro windows`
- emitted text changed — `examples/json/why.oro go`
- emitted text changed — `examples/json/why.oro java`
- emitted text changed — `examples/json/why.oro windows`
- emitted text changed — `examples/logic/anagram.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/eratosthenes.oro windows`
- emitted text changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/map/hailstone.oro windows`
- emitted text changed — `examples/map/words.oro go`
- emitted text changed — `examples/map/words.oro java`
- emitted text changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/listview-win.oro windows`
- emitted text changed — `examples/net/pages.oro go`
- compiler output changed — `examples/net/pages.oro go`
- compiler output changed — `examples/net/pages.oro java`
- emitted text changed — `examples/net/pages.oro windows`
- compiler output changed — `examples/net/pages.oro windows`
- emitted text changed — `examples/num/balance.oro browser`
- compiler output changed — `examples/num/balance.oro browser`
- emitted text changed — `examples/num/balance.oro go`
- compiler output changed — `examples/num/balance.oro go`
- emitted text changed — `examples/num/balance.oro java`
- compiler output changed — `examples/num/balance.oro java`
- emitted text changed — `examples/num/balance.oro windows`
- compiler output changed — `examples/num/balance.oro windows`
- emitted text changed — `examples/num/brake.oro browser`
- compiler output changed — `examples/num/brake.oro browser`
- emitted text changed — `examples/num/brake.oro go`
- compiler output changed — `examples/num/brake.oro go`
- emitted text changed — `examples/num/brake.oro java`
- compiler output changed — `examples/num/brake.oro java`
- emitted text changed — `examples/num/brake.oro windows`
- compiler output changed — `examples/num/brake.oro windows`
- emitted text changed — `examples/num/calc.oro go`
- emitted text changed — `examples/num/calc.oro java`
- emitted text changed — `examples/num/calc.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- emitted text changed — `examples/num/period.oro windows`
- emitted text changed — `examples/num/strangers.oro windows`
- emitted text changed — `examples/num/tilings.oro windows`
- emitted text changed — `examples/num/ybc7289.oro browser`
- emitted text changed — `examples/num/ybc7289.oro go`
- emitted text changed — `examples/num/ybc7289.oro java`
- emitted text changed — `examples/num/ybc7289.oro windows`
- emitted text changed — `examples/page/hash.oro browser`
- compiler output changed — `examples/page/hash.oro browser`
- compiler output changed — `examples/page/hash.oro go`
- compiler output changed — `examples/page/hash.oro java`
- compiler output changed — `examples/page/hash.oro windows`
- emitted text changed — `examples/page/links.oro browser`
- compiler output changed — `examples/page/links.oro browser`
- compiler output changed — `examples/page/links.oro java`
- emitted text changed — `examples/page/player.oro browser`
- compiler output changed — `examples/page/player.oro go`
- compiler output changed — `examples/page/player.oro java`
- compiler output changed — `examples/page/player.oro windows`
- emitted text changed — `examples/page/ring.oro browser`
- compiler output changed — `examples/page/ring.oro browser`
- compiler output changed — `examples/page/ring.oro go`
- compiler output changed — `examples/page/ring.oro java`
- compiler output changed — `examples/page/ring.oro windows`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/report/sales.oro browser`
- compiler output changed — `examples/report/sales.oro browser`
- emitted text changed — `examples/report/sales.oro go`
- compiler output changed — `examples/report/sales.oro go`
- emitted text changed — `examples/report/sales.oro java`
- compiler output changed — `examples/report/sales.oro java`
- emitted text changed — `examples/report/sales.oro windows`
- compiler output changed — `examples/report/sales.oro windows`
- emitted text changed — `examples/report/tills.oro windows`
- emitted text changed — `examples/table/idot.oro browser`
- emitted text changed — `examples/table/idot.oro go`
- emitted text changed — `examples/table/idot.oro java`
- emitted text changed — `examples/table/idot.oro windows`
- emitted text changed — `examples/table/pascal.oro browser`
- emitted text changed — `examples/table/pascal.oro go`
- emitted text changed — `examples/table/pascal.oro java`
- emitted text changed — `examples/table/pascal.oro windows`
- emitted text changed — `examples/table/sieve-win.oro windows`
- emitted text changed — `examples/table/sudoku.oro browser`
- emitted text changed — `examples/table/sudoku.oro go`
- emitted text changed — `examples/table/sudoku.oro java`
- emitted text changed — `examples/table/sudoku.oro windows`
- compiler output changed — `examples/text/expenses.oro browser`
- emitted text changed — `examples/text/expenses.oro go`
- compiler output changed — `examples/text/expenses.oro go`
- compiler output changed — `examples/text/expenses.oro java`
- emitted text changed — `examples/text/expenses.oro windows`
- compiler output changed — `examples/text/expenses.oro windows`
- emitted text changed — `examples/types/infer.oro browser`
- compiler output changed — `examples/types/infer.oro browser`
- emitted text changed — `examples/types/infer.oro go`
- compiler output changed — `examples/types/infer.oro go`
- emitted text changed — `examples/types/infer.oro java`
- compiler output changed — `examples/types/infer.oro java`
- emitted text changed — `examples/types/infer.oro windows`
- compiler output changed — `examples/types/infer.oro windows`
- emitted text changed — `examples/win/accounts.oro windows`
- compiler output changed — `examples/win/acl.oro browser`
- compiler output changed — `examples/win/acl.oro go`
- compiler output changed — `examples/win/acl.oro java`
- emitted text changed — `examples/win/acl.oro windows`
- compiler output changed — `examples/win/acl.oro windows`
- emitted text changed — `examples/win/alike.oro windows`
- emitted text changed — `examples/win/allowed.oro windows`
- emitted text changed — `examples/win/asked.oro windows`
- emitted text changed — `examples/win/catalog.oro windows`
- emitted text changed — `examples/win/changes.oro windows`
- compiler output changed — `examples/win/chart.oro browser`
- compiler output changed — `examples/win/chart.oro go`
- compiler output changed — `examples/win/chart.oro java`
- emitted text changed — `examples/win/chart.oro windows`
- new source — `examples/win/dial.oro browser`
- new source — `examples/win/dial.oro go`
- new source — `examples/win/dial.oro java`
- new source — `examples/win/dial.oro windows`
- emitted text changed — `examples/win/drives.oro windows`
- emitted text changed — `examples/win/edition.oro windows`
- new source — `examples/win/entries.oro browser`
- new source — `examples/win/entries.oro go`
- new source — `examples/win/entries.oro java`
- new source — `examples/win/entries.oro windows`
- emitted text changed — `examples/win/environ.oro windows`
- compiler output changed — `examples/win/events.oro browser`
- compiler output changed — `examples/win/events.oro go`
- compiler output changed — `examples/win/events.oro java`
- emitted text changed — `examples/win/events.oro windows`
- compiler output changed — `examples/win/explain.oro browser`
- compiler output changed — `examples/win/explain.oro go`
- compiler output changed — `examples/win/explain.oro java`
- emitted text changed — `examples/win/explain.oro windows`
- compiler output changed — `examples/win/family.oro browser`
- compiler output changed — `examples/win/family.oro go`
- compiler output changed — `examples/win/family.oro java`
- emitted text changed — `examples/win/family.oro windows`
- compiler output changed — `examples/win/fetch.oro browser`
- compiler output changed — `examples/win/fetch.oro go`
- compiler output changed — `examples/win/fetch.oro java`
- emitted text changed — `examples/win/fetch.oro windows`
- emitted text changed — `examples/win/figures.oro windows`
- compiler output changed — `examples/win/fold.oro browser`
- compiler output changed — `examples/win/fold.oro go`
- compiler output changed — `examples/win/fold.oro java`
- emitted text changed — `examples/win/fold.oro windows`
- emitted text changed — `examples/win/folders.oro windows`
- compiler output changed — `examples/win/gather.oro browser`
- compiler output changed — `examples/win/gather.oro go`
- compiler output changed — `examples/win/gather.oro java`
- emitted text changed — `examples/win/gather.oro windows`
- emitted text changed — `examples/win/holders.oro windows`
- compiler output changed — `examples/win/hops.oro browser`
- compiler output changed — `examples/win/hops.oro go`
- compiler output changed — `examples/win/hops.oro java`
- emitted text changed — `examples/win/hops.oro windows`
- emitted text changed — `examples/win/image.oro windows`
- emitted text changed — `examples/win/ink.oro windows`
- emitted text changed — `examples/win/keeper.oro windows`
- compiler output changed — `examples/win/kin.oro browser`
- compiler output changed — `examples/win/kin.oro go`
- compiler output changed — `examples/win/kin.oro java`
- emitted text changed — `examples/win/kin.oro windows`
- emitted text changed — `examples/win/lesser.oro windows`
- new source — `examples/win/lnk.oro browser`
- new source — `examples/win/lnk.oro go`
- new source — `examples/win/lnk.oro java`
- new source — `examples/win/lnk.oro windows`
- compiler output changed — `examples/win/loaded.oro browser`
- compiler output changed — `examples/win/loaded.oro go`
- compiler output changed — `examples/win/loaded.oro java`
- emitted text changed — `examples/win/loaded.oro windows`
- compiler output changed — `examples/win/logs.oro browser`
- compiler output changed — `examples/win/logs.oro go`
- compiler output changed — `examples/win/logs.oro java`
- emitted text changed — `examples/win/logs.oro windows`
- emitted text changed — `examples/win/lookup.oro windows`
- emitted text changed — `examples/win/loopback.oro windows`
- compiler output changed — `examples/win/measure.oro browser`
- compiler output changed — `examples/win/measure.oro go`
- compiler output changed — `examples/win/measure.oro java`
- emitted text changed — `examples/win/measure.oro windows`
- emitted text changed — `examples/win/mirror.oro windows`
- compiler output changed — `examples/win/mirror.oro windows`
- emitted text changed — `examples/win/names.oro windows`
- emitted text changed — `examples/win/numbered.oro windows`
- new source — `examples/win/outline.oro browser`
- new source — `examples/win/outline.oro go`
- new source — `examples/win/outline.oro java`
- new source — `examples/win/outline.oro windows`
- emitted text changed — `examples/win/parent.oro windows`
- emitted text changed — `examples/win/paths.oro windows`
- emitted text changed — `examples/win/picture.oro windows`
- emitted text changed — `examples/win/ping.oro windows`
- emitted text changed — `examples/win/records.oro windows`
- compiler output changed — `examples/win/relay.oro browser`
- compiler output changed — `examples/win/relay.oro go`
- compiler output changed — `examples/win/relay.oro java`
- emitted text changed — `examples/win/relay.oro windows`
- compiler output changed — `examples/win/reply.oro browser`
- compiler output changed — `examples/win/reply.oro go`
- compiler output changed — `examples/win/reply.oro java`
- emitted text changed — `examples/win/reply.oro windows`
- emitted text changed — `examples/win/rights.oro windows`
- compiler output changed — `examples/win/roots.oro browser`
- compiler output changed — `examples/win/roots.oro go`
- compiler output changed — `examples/win/roots.oro java`
- emitted text changed — `examples/win/roots.oro windows`
- compiler output changed — `examples/win/roots.oro windows`
- emitted text changed — `examples/win/route.oro windows`
- new source — `examples/win/schedule.oro browser`
- new source — `examples/win/schedule.oro go`
- new source — `examples/win/schedule.oro java`
- new source — `examples/win/schedule.oro windows`
- emitted text changed — `examples/win/screen.oro windows`
- emitted text changed — `examples/win/secret.oro windows`
- compiler output changed — `examples/win/shades.oro browser`
- compiler output changed — `examples/win/shades.oro go`
- compiler output changed — `examples/win/shades.oro java`
- emitted text changed — `examples/win/shades.oro windows`
- compiler output changed — `examples/win/shades.oro windows`
- emitted text changed — `examples/win/sniff.oro windows`
- emitted text changed — `examples/win/squeeze.oro windows`
- emitted text changed — `examples/win/streams.oro windows`
- compiler output changed — `examples/win/stretch.oro browser`
- compiler output changed — `examples/win/stretch.oro go`
- compiler output changed — `examples/win/stretch.oro java`
- emitted text changed — `examples/win/stretch.oro windows`
- compiler output changed — `examples/win/stretch.oro windows`
- emitted text changed — `examples/win/tasks.oro windows`
- emitted text changed — `examples/win/timed.oro windows`
- compiler output changed — `examples/win/tongues.oro browser`
- compiler output changed — `examples/win/tongues.oro go`
- compiler output changed — `examples/win/tongues.oro java`
- emitted text changed — `examples/win/tongues.oro windows`
- emitted text changed — `examples/win/typed.oro windows`
- emitted text changed — `examples/win/uncovered.oro windows`
- compiler output changed — `examples/win/uncovered.oro windows`
- emitted text changed — `examples/win/uuid.oro windows`
- emitted text changed — `examples/win/vault.oro windows`
- new source — `examples/win/voice.oro browser`
- new source — `examples/win/voice.oro go`
- new source — `examples/win/voice.oro java`
- new source — `examples/win/voice.oro windows`
- emitted text changed — `examples/win/volumes.oro windows`
- emitted text changed — `examples/win/walk.oro windows`
- compiler output changed — `examples/win/web.oro browser`
- compiler output changed — `examples/win/web.oro go`
- compiler output changed — `examples/win/web.oro java`
- emitted text changed — `examples/win/web.oro windows`
- compiler output changed — `examples/win/wireless.oro browser`
- compiler output changed — `examples/win/wireless.oro go`
- compiler output changed — `examples/win/wireless.oro java`
- emitted text changed — `examples/win/wireless.oro windows`
- emitted text changed — `examples/win/words.oro windows`
- compiler output changed — `examples/win/zones.oro browser`
- compiler output changed — `examples/win/zones.oro go`
- compiler output changed — `examples/win/zones.oro java`
- emitted text changed — `examples/win/zones.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows`
- emitted text changed — `gauntlet/differential/cases/eq.oro windows`
- emitted text changed — `gauntlet/differential/cases/int-decimal.oro windows`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows`
- emitted text changed — `gauntlet/differential/cases/render.oro windows`
- emitted text changed — `gauntlet/differential/cases/sort-places.oro windows`
- emitted text changed — `gauntlet/differential/cases/table-eq.oro windows`
- new source — `lib/next/algebra.oro browser`
- new source — `lib/next/algebra.oro go`
- new source — `lib/next/algebra.oro java`
- new source — `lib/next/algebra.oro windows`
- new source — `lib/next/chars.oro browser`
- new source — `lib/next/chars.oro go`
- new source — `lib/next/chars.oro java`
- new source — `lib/next/chars.oro windows`
- new source — `lib/next/formula.oro browser`
- new source — `lib/next/formula.oro go`
- new source — `lib/next/formula.oro java`
- new source — `lib/next/formula.oro windows`
- new source — `lib/next/names.oro browser`
- new source — `lib/next/names.oro go`
- new source — `lib/next/names.oro java`
- new source — `lib/next/names.oro windows`
- new source — `lib/next/names/go.oro browser`
- new source — `lib/next/names/go.oro go`
- new source — `lib/next/names/go.oro java`
- new source — `lib/next/names/go.oro windows`
- new source — `lib/next/names/java.oro browser`
- new source — `lib/next/names/java.oro go`
- new source — `lib/next/names/java.oro java`
- new source — `lib/next/names/java.oro windows`
- new source — `lib/next/names/js.oro browser`
- new source — `lib/next/names/js.oro go`
- new source — `lib/next/names/js.oro java`
- new source — `lib/next/names/js.oro windows`
- new source — `lib/next/names/windows.oro browser`
- new source — `lib/next/names/windows.oro go`
- new source — `lib/next/names/windows.oro java`
- new source — `lib/next/names/windows.oro windows`
- new source — `lib/next/road.oro browser`
- new source — `lib/next/road.oro go`
- new source — `lib/next/road.oro java`
- new source — `lib/next/road.oro windows`
- new source — `lib/next/texts.oro browser`
- new source — `lib/next/texts.oro go`
- new source — `lib/next/texts.oro java`
- new source — `lib/next/texts.oro windows`
- new source — `lib/next/texts/go.oro browser`
- new source — `lib/next/texts/go.oro go`
- new source — `lib/next/texts/go.oro java`
- new source — `lib/next/texts/go.oro windows`
- new source — `lib/next/texts/java.oro browser`
- new source — `lib/next/texts/java.oro go`
- new source — `lib/next/texts/java.oro java`
- new source — `lib/next/texts/java.oro windows`
- new source — `lib/next/texts/js.oro browser`
- new source — `lib/next/texts/js.oro go`
- new source — `lib/next/texts/js.oro java`
- new source — `lib/next/texts/js.oro windows`
- new source — `lib/next/texts/windows.oro browser`
- new source — `lib/next/texts/windows.oro go`
- new source — `lib/next/texts/windows.oro java`
- new source — `lib/next/texts/windows.oro windows`
- compiler output changed — `lib/next/web.oro java`
- emitted text changed — `lib/num/u128.oro windows`

## 2026-12-27 — on c06d62d59, with uncommitted changes

**Reason:** a definition's body is compiled once in a program of 300 statements or more on Go, the browser and Windows; what a body answers it gives, and says whose the words are of a table it answers; a body is given an address by its own program's calls; an empty text is given up as any other; a map written out and a map chosen; numbers' texts written into one table; a call at a segment owes what the call owes; a library's name is its file's; the certificates, the printers, the dates and the amounts of Windows; a grammar says every fault; what holds while a part is staged ends with it; a loop that never goes round keeps its invariant; exact numbers, a heap whose keys change

2824 runs: 1509 emitted, 1315 refused; 29747 of 29749 integer operations bounded, 7034 of 7268 loops proven. compiler pass, differential pass, tooling pass.

396 change(s):

- emitted text changed — `examples/access/who.oro browser`
- compiler output changed — `examples/access/who.oro browser`
- emitted text changed — `examples/access/who.oro go`
- compiler output changed — `examples/access/who.oro go`
- emitted text changed — `examples/access/who.oro windows`
- compiler output changed — `examples/access/who.oro windows`
- emitted text changed — `examples/big/limbs.oro browser`
- emitted text changed — `examples/callbacks/caesar.oro go`
- emitted text changed — `examples/callbacks/csort.oro browser`
- emitted text changed — `examples/callbacks/csort.oro go`
- emitted text changed — `examples/callbacks/csort.oro java`
- emitted text changed — `examples/callbacks/csort.oro windows`
- emitted text changed — `examples/callbacks/dyck.oro browser`
- emitted text changed — `examples/callbacks/horner.oro browser`
- emitted text changed — `examples/callbacks/horner.oro go`
- emitted text changed — `examples/callbacks/horner.oro java`
- emitted text changed — `examples/callbacks/horner.oro windows`
- emitted text changed — `examples/callbacks/kadane.oro java`
- emitted text changed — `examples/callbacks/prefix.oro go`
- emitted text changed — `examples/callbacks/quantifiers.oro browser`
- emitted text changed — `examples/callbacks/semilattice.oro java`
- emitted text changed — `examples/case/calendar.oro windows`
- emitted text changed — `examples/codec/utf16law.oro windows`
- emitted text changed — `examples/containers/schedule.oro windows`
- emitted text changed — `examples/crypto/oldenc.oro go`
- emitted text changed — `examples/files/copy.oro go`
- compiler output changed — `examples/files/copy.oro go`
- emitted text changed — `examples/files/copy.oro windows`
- compiler output changed — `examples/files/copy.oro windows`
- emitted text changed — `examples/files/du.oro windows`
- compiler output changed — `examples/files/du.oro windows`
- emitted text changed — `examples/files/ls.oro go`
- compiler output changed — `examples/files/ls.oro go`
- emitted text changed — `examples/files/ls.oro windows`
- compiler output changed — `examples/files/ls.oro windows`
- emitted text changed — `examples/files/photos.oro go`
- compiler output changed — `examples/files/photos.oro go`
- emitted text changed — `examples/files/photos.oro windows`
- compiler output changed — `examples/files/photos.oro windows`
- emitted text changed — `examples/graph/freight.oro windows`
- compiler output changed — `examples/graph/freight.oro windows`
- new source — `examples/graph/hills.oro browser`
- new source — `examples/graph/hills.oro go`
- new source — `examples/graph/hills.oro java`
- new source — `examples/graph/hills.oro windows`
- emitted text changed — `examples/graph/touched.oro windows`
- compiler output changed — `examples/graph/touched.oro windows`
- emitted text changed — `examples/hash/crc32.oro windows`
- compiler output changed — `examples/hash/crc32.oro windows`
- emitted text changed — `examples/hash/fnv.oro windows`
- compiler output changed — `examples/hash/fnv.oro windows`
- emitted text changed — `examples/image/topng.oro go`
- emitted text changed — `examples/io/cmp.oro windows`
- compiler output changed — `examples/io/cmp.oro windows`
- emitted text changed — `examples/io/count.oro go`
- emitted text changed — `examples/io/count.oro java`
- emitted text changed — `examples/io/count.oro windows`
- compiler output changed — `examples/io/count.oro windows`
- emitted text changed — `examples/io/freq.oro windows`
- emitted text changed — `examples/io/hexd.oro go`
- compiler output changed — `examples/io/hexd.oro go`
- emitted text changed — `examples/io/hexd.oro java`
- compiler output changed — `examples/io/hexd.oro java`
- emitted text changed — `examples/io/hexd.oro windows`
- compiler output changed — `examples/io/hexd.oro windows`
- emitted text changed — `examples/io/jsonfmt.oro windows`
- emitted text changed — `examples/io/roundtrip.oro windows`
- emitted text changed — `examples/io/wc.oro go`
- emitted text changed — `examples/io/wc.oro java`
- emitted text changed — `examples/io/wc.oro windows`
- compiler output changed — `examples/io/wc.oro windows`
- emitted text changed — `examples/json/squeeze.oro windows`
- emitted text changed — `examples/json/why.oro windows`
- emitted text changed — `examples/logic/bsearch.oro browser`
- emitted text changed — `examples/logic/bsearch.oro go`
- emitted text changed — `examples/logic/bsearch.oro java`
- emitted text changed — `examples/logic/bsearch.oro windows`
- emitted text changed — `examples/logic/cards.oro windows`
- emitted text changed — `examples/logic/horner.oro browser`
- emitted text changed — `examples/logic/horner.oro go`
- emitted text changed — `examples/logic/horner.oro java`
- emitted text changed — `examples/logic/horner.oro windows`
- compiler output changed — `examples/logic/horner.oro windows`
- emitted text changed — `examples/logic/leap.oro browser`
- emitted text changed — `examples/logic/leap.oro go`
- emitted text changed — `examples/logic/leap.oro java`
- emitted text changed — `examples/logic/leap.oro windows`
- emitted text changed — `examples/logic/linkrev.oro windows`
- emitted text changed — `examples/logic/lookup.oro browser`
- emitted text changed — `examples/logic/lookup.oro go`
- emitted text changed — `examples/logic/lookup.oro java`
- emitted text changed — `examples/logic/lookup.oro windows`
- emitted text changed — `examples/logic/maximum.oro browser`
- emitted text changed — `examples/logic/maximum.oro go`
- emitted text changed — `examples/logic/maximum.oro java`
- emitted text changed — `examples/logic/maximum.oro windows`
- emitted text changed — `examples/logic/merge.oro windows`
- emitted text changed — `examples/logic/midpoint.oro browser`
- emitted text changed — `examples/logic/midpoint.oro go`
- emitted text changed — `examples/logic/midpoint.oro java`
- emitted text changed — `examples/logic/midpoint.oro windows`
- emitted text changed — `examples/logic/sorted.oro browser`
- emitted text changed — `examples/logic/sorted.oro go`
- emitted text changed — `examples/logic/sorted.oro java`
- emitted text changed — `examples/logic/sorted.oro windows`
- emitted text changed — `examples/logic/sum.oro browser`
- emitted text changed — `examples/logic/sum.oro go`
- emitted text changed — `examples/logic/sum.oro java`
- emitted text changed — `examples/logic/sum.oro windows`
- emitted text changed — `examples/map/catalan.oro windows`
- emitted text changed — `examples/map/collatz.oro browser`
- emitted text changed — `examples/map/collatz.oro go`
- emitted text changed — `examples/map/collatz.oro java`
- emitted text changed — `examples/map/collatz.oro windows`
- emitted text changed — `examples/map/hailstone.oro browser`
- emitted text changed — `examples/map/twosum.oro browser`
- emitted text changed — `examples/map/twosum.oro go`
- emitted text changed — `examples/map/twosum.oro java`
- emitted text changed — `examples/map/twosum.oro windows`
- emitted text changed — `examples/map/window.oro browser`
- emitted text changed — `examples/map/window.oro go`
- emitted text changed — `examples/map/window.oro java`
- emitted text changed — `examples/map/window.oro windows`
- emitted text changed — `examples/map/words.oro windows`
- compiler output changed — `examples/map/words.oro windows`
- emitted text changed — `examples/native/find-win.oro windows`
- compiler output changed — `examples/native/find-win.oro windows`
- emitted text changed — `examples/native/report-win.oro windows`
- compiler output changed — `examples/native/report-win.oro windows`
- emitted text changed — `examples/net/pages.oro go`
- compiler output changed — `examples/net/pages.oro go`
- emitted text changed — `examples/net/pages.oro windows`
- compiler output changed — `examples/net/pages.oro windows`
- emitted text changed — `examples/num/calc.oro windows`
- emitted text changed — `examples/num/cash.oro windows`
- compiler output changed — `examples/num/cash.oro windows`
- emitted text changed — `examples/num/closest.oro browser`
- emitted text changed — `examples/num/closest.oro go`
- emitted text changed — `examples/num/closest.oro java`
- emitted text changed — `examples/num/closest.oro windows`
- emitted text changed — `examples/num/exp.oro go`
- emitted text changed — `examples/num/heron.oro browser`
- emitted text changed — `examples/num/heron.oro go`
- emitted text changed — `examples/num/heron.oro java`
- emitted text changed — `examples/num/heron.oro windows`
- emitted text changed — `examples/num/ledger.oro windows`
- compiler output changed — `examples/num/ledger.oro windows`
- new source — `examples/num/lights.oro browser`
- new source — `examples/num/lights.oro go`
- new source — `examples/num/lights.oro java`
- new source — `examples/num/lights.oro windows`
- emitted text changed — `examples/num/period.oro browser`
- compiler output changed — `examples/num/period.oro browser`
- emitted text changed — `examples/num/period.oro go`
- compiler output changed — `examples/num/period.oro go`
- emitted text changed — `examples/num/period.oro java`
- compiler output changed — `examples/num/period.oro java`
- emitted text changed — `examples/num/period.oro windows`
- compiler output changed — `examples/num/period.oro windows`
- emitted text changed — `examples/page/chart.oro browser`
- emitted text changed — `examples/page/codecs.oro browser`
- emitted text changed — `examples/page/contacts.oro browser`
- emitted text changed — `examples/page/filter.oro browser`
- emitted text changed — `examples/page/links.oro browser`
- emitted text changed — `examples/page/notes.oro browser`
- emitted text changed — `examples/page/reflex.oro browser`
- emitted text changed — `examples/page/signed.oro browser`
- emitted text changed — `examples/page/tabs.oro browser`
- emitted text changed — `examples/pe/pe.oro go`
- compiler output changed — `examples/pe/pe.oro go`
- emitted text changed — `examples/pe/pe.oro windows`
- emitted text changed — `examples/processes/front.oro browser`
- emitted text changed — `examples/processes/group.oro browser`
- emitted text changed — `examples/processes/late.oro browser`
- emitted text changed — `examples/processes/primes.oro browser`
- emitted text changed — `examples/processes/room.oro browser`
- emitted text changed — `examples/processes/tickets.oro browser`
- emitted text changed — `examples/processes/tickets.oro windows`
- compiler output changed — `examples/processes/tickets.oro windows`
- emitted text changed — `examples/processes/total.oro browser`
- emitted text changed — `examples/report/tills.oro windows`
- compiler output changed — `examples/report/tills.oro windows`
- emitted text changed — `examples/table/idot.oro browser`
- emitted text changed — `examples/table/magic.oro browser`
- emitted text changed — `examples/table/magic.oro go`
- emitted text changed — `examples/table/magic.oro java`
- emitted text changed — `examples/table/magic.oro windows`
- emitted text changed — `examples/table/shoelace.oro browser`
- emitted text changed — `examples/table/shoelace.oro go`
- emitted text changed — `examples/table/shoelace.oro java`
- emitted text changed — `examples/table/shoelace.oro windows`
- new source — `examples/text/alarms.oro browser`
- new source — `examples/text/alarms.oro go`
- new source — `examples/text/alarms.oro java`
- new source — `examples/text/alarms.oro windows`
- emitted text changed — `examples/text/bill.oro go`
- compiler output changed — `examples/text/bill.oro go`
- emitted text changed — `examples/text/expenses.oro go`
- compiler output changed — `examples/text/expenses.oro go`
- emitted text changed — `examples/text/expenses.oro windows`
- compiler output changed — `examples/text/expenses.oro windows`
- emitted text changed — `examples/types/infer.oro browser`
- emitted text changed — `examples/win/accounts.oro windows`
- compiler output changed — `examples/win/accounts.oro windows`
- emitted text changed — `examples/win/acl.oro windows`
- compiler output changed — `examples/win/acl.oro windows`
- emitted text changed — `examples/win/alike.oro windows`
- compiler output changed — `examples/win/alike.oro windows`
- emitted text changed — `examples/win/allowed.oro windows`
- new source — `examples/win/amounts.oro browser`
- new source — `examples/win/amounts.oro go`
- new source — `examples/win/amounts.oro java`
- new source — `examples/win/amounts.oro windows`
- emitted text changed — `examples/win/argued.oro windows`
- emitted text changed — `examples/win/asked.oro windows`
- new source — `examples/win/belongs.oro browser`
- new source — `examples/win/belongs.oro go`
- new source — `examples/win/belongs.oro java`
- new source — `examples/win/belongs.oro windows`
- emitted text changed — `examples/win/carried.oro windows`
- emitted text changed — `examples/win/cells.oro windows`
- emitted text changed — `examples/win/changes.oro windows`
- emitted text changed — `examples/win/chart.oro windows`
- new source — `examples/win/dated.oro browser`
- new source — `examples/win/dated.oro go`
- new source — `examples/win/dated.oro java`
- new source — `examples/win/dated.oro windows`
- emitted text changed — `examples/win/devices.oro windows`
- compiler output changed — `examples/win/devices.oro windows`
- emitted text changed — `examples/win/dial.oro windows`
- emitted text changed — `examples/win/displays.oro windows`
- emitted text changed — `examples/win/domain.oro windows`
- emitted text changed — `examples/win/environ.oro windows`
- emitted text changed — `examples/win/events.oro windows`
- emitted text changed — `examples/win/explain.oro windows`
- emitted text changed — `examples/win/faces.oro windows`
- emitted text changed — `examples/win/family.oro windows`
- compiler output changed — `examples/win/family.oro windows`
- emitted text changed — `examples/win/fetch.oro windows`
- compiler output changed — `examples/win/fetch.oro windows`
- emitted text changed — `examples/win/figures.oro windows`
- compiler output changed — `examples/win/figures.oro windows`
- emitted text changed — `examples/win/fold.oro windows`
- emitted text changed — `examples/win/folders.oro windows`
- compiler output changed — `examples/win/folders.oro windows`
- emitted text changed — `examples/win/gather.oro windows`
- emitted text changed — `examples/win/holders.oro windows`
- compiler output changed — `examples/win/holders.oro windows`
- emitted text changed — `examples/win/hops.oro windows`
- compiler output changed — `examples/win/hops.oro windows`
- emitted text changed — `examples/win/image.oro windows`
- compiler output changed — `examples/win/image.oro windows`
- emitted text changed — `examples/win/ink.oro windows`
- compiler output changed — `examples/win/ink.oro windows`
- emitted text changed — `examples/win/keeper.oro windows`
- compiler output changed — `examples/win/keeper.oro windows`
- emitted text changed — `examples/win/kin.oro windows`
- emitted text changed — `examples/win/lesser.oro windows`
- compiler output changed — `examples/win/lesser.oro windows`
- emitted text changed — `examples/win/link.oro windows`
- emitted text changed — `examples/win/lnk.oro windows`
- compiler output changed — `examples/win/lnk.oro windows`
- emitted text changed — `examples/win/loaded.oro windows`
- compiler output changed — `examples/win/loaded.oro windows`
- emitted text changed — `examples/win/logons.oro windows`
- compiler output changed — `examples/win/logons.oro windows`
- emitted text changed — `examples/win/logs.oro windows`
- emitted text changed — `examples/win/lookup.oro windows`
- compiler output changed — `examples/win/lookup.oro windows`
- emitted text changed — `examples/win/loopback.oro windows`
- compiler output changed — `examples/win/loopback.oro windows`
- emitted text changed — `examples/win/measure.oro windows`
- compiler output changed — `examples/win/measure.oro windows`
- emitted text changed — `examples/win/members.oro windows`
- compiler output changed — `examples/win/members.oro windows`
- emitted text changed — `examples/win/mirror.oro windows`
- compiler output changed — `examples/win/mirror.oro windows`
- emitted text changed — `examples/win/names.oro windows`
- compiler output changed — `examples/win/names.oro windows`
- emitted text changed — `examples/win/natural.oro windows`
- emitted text changed — `examples/win/network.oro windows`
- compiler output changed — `examples/win/network.oro windows`
- emitted text changed — `examples/win/oid.oro windows`
- emitted text changed — `examples/win/outline.oro windows`
- compiler output changed — `examples/win/outline.oro windows`
- emitted text changed — `examples/win/owner.oro windows`
- compiler output changed — `examples/win/owner.oro windows`
- emitted text changed — `examples/win/package.oro windows`
- compiler output changed — `examples/win/package.oro windows`
- emitted text changed — `examples/win/parent.oro windows`
- compiler output changed — `examples/win/parent.oro windows`
- emitted text changed — `examples/win/paths.oro windows`
- compiler output changed — `examples/win/paths.oro windows`
- emitted text changed — `examples/win/picture.oro windows`
- compiler output changed — `examples/win/picture.oro windows`
- emitted text changed — `examples/win/ping.oro windows`
- new source — `examples/win/printers.oro browser`
- new source — `examples/win/printers.oro go`
- new source — `examples/win/printers.oro java`
- new source — `examples/win/printers.oro windows`
- emitted text changed — `examples/win/query.oro windows`
- new source — `examples/win/recorded.oro browser`
- new source — `examples/win/recorded.oro go`
- new source — `examples/win/recorded.oro java`
- new source — `examples/win/recorded.oro windows`
- emitted text changed — `examples/win/records.oro windows`
- emitted text changed — `examples/win/relay.oro windows`
- compiler output changed — `examples/win/relay.oro windows`
- emitted text changed — `examples/win/reply.oro windows`
- compiler output changed — `examples/win/reply.oro windows`
- emitted text changed — `examples/win/route.oro windows`
- emitted text changed — `examples/win/routes.oro windows`
- compiler output changed — `examples/win/routes.oro windows`
- emitted text changed — `examples/win/schedule.oro windows`
- compiler output changed — `examples/win/schedule.oro windows`
- emitted text changed — `examples/win/screen.oro windows`
- compiler output changed — `examples/win/screen.oro windows`
- new source — `examples/win/sealed.oro browser`
- new source — `examples/win/sealed.oro go`
- new source — `examples/win/sealed.oro java`
- new source — `examples/win/sealed.oro windows`
- emitted text changed — `examples/win/secret.oro windows`
- compiler output changed — `examples/win/secret.oro windows`
- new source — `examples/win/serves.oro browser`
- new source — `examples/win/serves.oro go`
- new source — `examples/win/serves.oro java`
- new source — `examples/win/serves.oro windows`
- emitted text changed — `examples/win/services.oro windows`
- emitted text changed — `examples/win/sessions.oro windows`
- compiler output changed — `examples/win/sessions.oro windows`
- emitted text changed — `examples/win/shades.oro windows`
- compiler output changed — `examples/win/shades.oro windows`
- emitted text changed — `examples/win/shares.oro windows`
- compiler output changed — `examples/win/shares.oro windows`
- emitted text changed — `examples/win/signed.oro windows`
- new source — `examples/win/signer.oro browser`
- new source — `examples/win/signer.oro go`
- new source — `examples/win/signer.oro java`
- new source — `examples/win/signer.oro windows`
- emitted text changed — `examples/win/sniff.oro windows`
- emitted text changed — `examples/win/sound.oro windows`
- compiler output changed — `examples/win/sound.oro windows`
- emitted text changed — `examples/win/spelled.oro windows`
- compiler output changed — `examples/win/spelled.oro windows`
- emitted text changed — `examples/win/squeeze.oro windows`
- compiler output changed — `examples/win/squeeze.oro windows`
- emitted text changed — `examples/win/streams.oro windows`
- compiler output changed — `examples/win/streams.oro windows`
- emitted text changed — `examples/win/stretch.oro windows`
- emitted text changed — `examples/win/sums.oro windows`
- emitted text changed — `examples/win/tasks.oro windows`
- compiler output changed — `examples/win/tasks.oro windows`
- compiler output changed — `examples/win/timed.oro browser`
- compiler output changed — `examples/win/timed.oro go`
- compiler output changed — `examples/win/timed.oro java`
- emitted text changed — `examples/win/timed.oro windows`
- emitted text changed — `examples/win/tongues.oro windows`
- new source — `examples/win/traced.oro browser`
- new source — `examples/win/traced.oro go`
- new source — `examples/win/traced.oro java`
- new source — `examples/win/traced.oro windows`
- emitted text changed — `examples/win/turn.oro windows`
- compiler output changed — `examples/win/turn.oro windows`
- emitted text changed — `examples/win/uncovered.oro windows`
- compiler output changed — `examples/win/uncovered.oro windows`
- emitted text changed — `examples/win/uuid.oro windows`
- emitted text changed — `examples/win/vault.oro windows`
- emitted text changed — `examples/win/version.oro windows`
- emitted text changed — `examples/win/voice.oro windows`
- compiler output changed — `examples/win/voice.oro windows`
- new source — `examples/win/vouched.oro browser`
- new source — `examples/win/vouched.oro go`
- new source — `examples/win/vouched.oro java`
- new source — `examples/win/vouched.oro windows`
- emitted text changed — `examples/win/walk.oro windows`
- compiler output changed — `examples/win/walk.oro windows`
- emitted text changed — `examples/win/ways.oro windows`
- compiler output changed — `examples/win/ways.oro windows`
- emitted text changed — `examples/win/web.oro windows`
- compiler output changed — `examples/win/web.oro windows`
- emitted text changed — `examples/win/wellformed.oro windows`
- compiler output changed — `examples/win/wellformed.oro windows`
- emitted text changed — `examples/win/whereis.oro windows`
- emitted text changed — `examples/win/wireless.oro windows`
- emitted text changed — `examples/win/words.oro windows`
- emitted text changed — `examples/win/zones.oro windows`
- emitted text changed — `gauntlet/differential/cases/eq.oro browser`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro browser`
- new source — `lib/next/exact.oro browser`
- new source — `lib/next/exact.oro go`
- new source — `lib/next/exact.oro java`
- new source — `lib/next/exact.oro windows`
- new source — `lib/next/keyed.oro browser`
- new source — `lib/next/keyed.oro go`
- new source — `lib/next/keyed.oro java`
- new source — `lib/next/keyed.oro windows`
