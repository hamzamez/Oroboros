# Accepted emission changes

Every change to the baseline in this directory, with its reason. Written by `go run ./cmd/check -accept`; the rule is in [README.md](README.md).

## 2026-11-19 — on 1b73f88e, with uncommitted changes

**Reason:** windows32's initial baseline: cmd/check -tier2, the second tier (hamza 2026-11-19)

177 runs: 118 emitted, 59 refused; 3057 of 3067 integer operations bounded, 417 of 433 loops proven. compiler pass, differential-windows32 pass, tooling pass.

The initial baseline.

The initial compile-time baseline, the minimum of two sweeps.

## 2026-11-19 — on 5858116c, with uncommitted changes

**Reason:** print_int stops past 20 digits where it printed the low 20 (a wrong answer, print-2026-11-19); num/u128 in ℤ pinned as refused (examples/u128/inz.oro); a closed ≠ decided in ℤ (u128-2026-11-19)

178 runs: 118 emitted, 60 refused; 3057 of 3067 integer operations bounded, 417 of 433 loops proven. compiler pass, differential-windows32 pass, tooling pass.

8 change(s):

- emitted text changed — `examples/io/cmp.oro windows32`
- emitted text changed — `examples/io/count.oro windows32`
- emitted text changed — `examples/io/roundtrip.oro windows32`
- emitted text changed — `examples/io/wc.oro windows32`
- emitted text changed — `examples/native/shortcircuit-win.oro windows32`
- emitted text changed — `examples/native/wndproc-win.oro windows32`
- emitted text changed — `examples/table/sieve-win.oro windows32`
- new source — `examples/u128/inz.oro windows32`

## 2026-11-19 — on 895863b7, with uncommitted changes

**Reason:** ADR 0138: a remainder or quotient by a constant of a proven natural is srem/sdiv (point(b)), measured on the corpus first (srem-2026-11-19); lib/rt/i686.ll's one udiv by 2^31 now sdiv, its i686 assembly identical; ADR 0137's typing marks change no outcome

178 runs: 118 emitted, 60 refused; 3057 of 3067 integer operations bounded, 417 of 433 loops proven. compiler pass, differential-windows32 pass, tooling pass.

34 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows32`
- emitted text changed — `examples/big/fact.oro windows32`
- emitted text changed — `examples/big/fib.oro windows32`
- emitted text changed — `examples/big/limbs.oro windows32`
- emitted text changed — `examples/big/pair.oro windows32`
- emitted text changed — `examples/big/power.oro windows32`
- emitted text changed — `examples/errors/expect.oro windows32`
- emitted text changed — `examples/errors/slots.oro windows32`
- emitted text changed — `examples/hash/crc32.oro windows32`
- emitted text changed — `examples/hash/fnv.oro windows32`
- emitted text changed — `examples/io/cmp.oro windows32`
- emitted text changed — `examples/io/count.oro windows32`
- emitted text changed — `examples/io/freq.oro windows32`
- emitted text changed — `examples/io/jsonfmt.oro windows32`
- emitted text changed — `examples/io/roundtrip.oro windows32`
- emitted text changed — `examples/io/wc.oro windows32`
- emitted text changed — `examples/native/shortcircuit-win.oro windows32`
- emitted text changed — `examples/native/wndproc-win.oro windows32`
- emitted text changed — `examples/num/ledger.oro windows32`
- emitted text changed — `examples/table/sieve-win.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows32`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows32`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows32`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows32`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows32`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro windows32`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows32`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows32`
- emitted text changed — `gauntlet/differential/cases/render.oro windows32`
- emitted text changed — `lib/rt/i686.oro windows32`

## 2026-11-19 — on 895863b7, with uncommitted changes

**Reason:** ADR 0138 by the corpus's measurement: a power-of-two divisor keeps urem/udiv (srem by 2^k was 1.13x on the limbs' factorial, srem-2026-11-19); a constant's typing claim decided (ADR 0137)

178 runs: 118 emitted, 60 refused; 3057 of 3067 integer operations bounded, 417 of 433 loops proven. compiler pass, differential-windows32 pass, tooling pass.

26 change(s):

- emitted text changed — `examples/big/fact-limbs.oro windows32`
- emitted text changed — `examples/big/fact.oro windows32`
- emitted text changed — `examples/big/fib.oro windows32`
- emitted text changed — `examples/big/limbs.oro windows32`
- emitted text changed — `examples/big/pair.oro windows32`
- emitted text changed — `examples/big/power.oro windows32`
- emitted text changed — `examples/errors/expect.oro windows32`
- emitted text changed — `examples/errors/slots.oro windows32`
- emitted text changed — `examples/hash/crc32.oro windows32`
- emitted text changed — `examples/hash/fnv.oro windows32`
- emitted text changed — `examples/io/cmp.oro windows32`
- emitted text changed — `examples/io/count.oro windows32`
- emitted text changed — `examples/io/freq.oro windows32`
- emitted text changed — `examples/io/jsonfmt.oro windows32`
- emitted text changed — `examples/io/roundtrip.oro windows32`
- emitted text changed — `examples/io/wc.oro windows32`
- emitted text changed — `examples/num/ledger.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows32`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows32`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows32`
- emitted text changed — `gauntlet/differential/cases/render.oro windows32`
- emitted text changed — `lib/rt/i686.oro windows32`

## 2026-11-19 — on da1c4134, with uncommitted changes

**Reason:** ADR 0139: an again after a join point accepted, read as a let of several names (joinlet-2026-11-19), examples/os/wc-nested.oro new; ADR 0140's primed result, emission identical

179 runs: 118 emitted, 61 refused; 3057 of 3067 integer operations bounded, 417 of 433 loops proven. compiler pass, differential-windows32 pass, tooling pass.

1 change(s):

- new source — `examples/os/wc-nested.oro windows32`

## 2026-11-19 — on 8f8dcbe9, with uncommitted changes

**Reason:** ADR 0141 (ADR 0084's P5): SendMessageA's members, a C call's constant; examples/native/status-win.oro new (family-2026-11-19)

180 runs: 119 emitted, 61 refused; 3086 of 3096 integer operations bounded, 426 of 442 loops proven. compiler pass, differential-windows32 pass, tooling pass.

1 change(s):

- new source — `examples/native/status-win.oro windows32`

## 2026-11-19 — on 376400a1, with uncommitted changes

**Reason:** ADR 0082 above the word (bigbits-2026-11-19): stein, popcount and three cases new; power and status-win gain nuw/samesign from guardDiff, more proven

185 runs: 124 emitted, 61 refused; 6663 of 6673 integer operations bounded, 735 of 814 loops proven. compiler pass, differential-windows32 pass, tooling pass.

8 change(s):

- new source — `examples/big/popcount.oro windows32`
- emitted text changed — `examples/big/power.oro windows32`
- new source — `examples/big/stein.oro windows32`
- emitted text changed — `examples/native/status-win.oro windows32`
- compiler output changed — `examples/native/status-win.oro windows32`
- new source — `gauntlet/differential/cases/big-bits.oro windows32`
- new source — `gauntlet/differential/cases/big-popcount.oro windows32`
- new source — `gauntlet/differential/cases/big-stein.oro windows32`

## 2026-11-19 — on 51abeda8, with uncommitted changes

**Reason:** ADR 0142 (cpu-2026-11-19): examples/table/idot.oro new, the integer dot product; no existing target states a CPU

186 runs: 125 emitted, 61 refused; 6672 of 6682 integer operations bounded, 739 of 818 loops proven. compiler pass, differential-windows32 pass, tooling pass.

1 change(s):

- new source — `examples/table/idot.oro windows32`

1 compile(s) recorded FASTER:

- `examples/big/stein.oro windows32` 115578 → 73906 ms, 0.64x

## 2026-11-20 — on 047c5a7e, with uncommitted changes

**Reason:** callbacks tier 1 on windows (ADR 0143): examples/callbacks/allwindows.oro new, emitted on windows and windows32, refused on go, js and java; the callbacks programs new on windows32

189 runs: 126 emitted, 63 refused; 6685 of 6695 integer operations bounded, 741 of 820 loops proven. compiler pass, differential-windows32 pass, tooling pass.

3 change(s):

- new source — `examples/callbacks/allwindows.oro windows32`
- new source — `examples/callbacks/caesar.oro windows32`
- new source — `examples/callbacks/prefix.oro windows32`

## 2026-11-20 — on 7e01ed51, with uncommitted changes

**Reason:** callbacks tier 1 on JavaScript and the JVM (ADR 0143): examples/callbacks/quantifiers.oro (js) and semilattice.oro (java) new

191 runs: 126 emitted, 65 refused; 6685 of 6695 integer operations bounded, 741 of 820 loops proven. compiler pass, differential-windows32 pass, tooling pass.

2 change(s):

- new source — `examples/callbacks/quantifiers.oro windows32`
- new source — `examples/callbacks/semilattice.oro windows32`

## 2026-11-20 — on 757e9666, with uncommitted changes

**Reason:** written cells on JavaScript, the JVM and windows (ADR 0143), a definition applied to a λ that writes a cell expanded (ADR 0144): four new programs, every operation and loop proven; prefix's refusal elsewhere changed only in the closure message's corrected text

195 runs: 128 emitted, 67 refused; 6720 of 6730 integer operations bounded, 747 of 826 loops proven. compiler pass, differential-windows32 pass, tooling pass.

5 change(s):

- new source — `examples/callbacks/dyck.oro windows32`
- new source — `examples/callbacks/horner.oro windows32`
- new source — `examples/callbacks/kadane.oro windows32`
- new source — `examples/callbacks/once.oro windows32`
- compiler output changed — `examples/callbacks/prefix.oro windows32`

## 2026-11-20 — on 31ea4be3, with uncommitted changes

**Reason:** the book's findings 100 and 101: a map read then stored to, a literal table of tuples and of tables read at an unknown index, built on every target; four new programs

199 runs: 132 emitted, 67 refused; 6869 of 6879 integer operations bounded, 777 of 858 loops proven. compiler pass, differential-windows32 pass, tooling pass.

4 change(s):

- new source — `examples/map/collatz.oro windows32`
- new source — `examples/map/twosum.oro windows32`
- new source — `examples/table/magic.oro windows32`
- new source — `examples/table/shoelace.oro windows32`

## 2026-11-20 — on 0dd91ef3, with uncommitted changes

**Reason:** the logic's stage 2 (ADR 0145): formulas and assert, decided by polarity and the Omega test; a definition's ensure relating its result to its parameters decided; two new programs

201 runs: 134 emitted, 67 refused; 6887 of 6897 integer operations bounded, 779 of 860 loops proven. compiler pass, differential-windows32 pass, tooling pass.

2 change(s):

- new source — `examples/logic/leap.oro windows32`
- new source — `examples/logic/midpoint.oro windows32`

## 2026-11-20 — on 32f542cb, with uncommitted changes

**Reason:** the logic's stage 3 (ADR 0145): five new programs in examples/logic (a sorted table's ends, a table's maximum, binary search, a window's text and a segment's by GetWindowTextA's promise); no existing program's emitted text changed; every new operation proven, binary search's loops left (hi - lo from both ends)

206 runs: 139 emitted, 67 refused; 6945 of 6955 integer operations bounded, 786 of 868 loops proven. compiler pass, differential-windows32 pass, tooling pass.

5 change(s):

- new source — `examples/logic/bsearch.oro windows32`
- new source — `examples/logic/maximum.oro windows32`
- new source — `examples/logic/segment.oro windows32`
- new source — `examples/logic/sorted.oro windows32`
- new source — `examples/logic/windowtext.oro windows32`

1 compile(s) recorded FASTER:

- `examples/logic/leap.oro windows32` 843 → 390 ms, 0.46x

## 2026-11-20 — on a8b8388f, with uncommitted changes

**Reason:** P3 (ADR 0146): a handle a host type, a failed call's handle a niche; lib/os's ReadFile/WriteFile with CreateFileA's option eliminated where made (smaller code, outputs equal Go's); the converted window programs; save-win new; a struct cell in an arm keeps its leaves; every new operation and loop proven

207 runs: 140 emitted, 67 refused; 6998 of 7008 integer operations bounded, 795 of 877 loops proven. compiler pass, differential-windows32 pass, tooling pass.

18 change(s):

- emitted text changed — `examples/errors/ignore.oro windows32`
- emitted text changed — `examples/hash/crc32.oro windows32`
- emitted text changed — `examples/hash/fnv.oro windows32`
- emitted text changed — `examples/io/count.oro windows32`
- emitted text changed — `examples/io/freq.oro windows32`
- emitted text changed — `examples/io/jsonfmt.oro windows32`
- emitted text changed — `examples/io/roundtrip.oro windows32`
- compiler output changed — `examples/io/roundtrip.oro windows32`
- emitted text changed — `examples/io/wc.oro windows32`
- emitted text changed — `examples/logic/segment.oro windows32`
- compiler output changed — `examples/logic/segment.oro windows32`
- emitted text changed — `examples/logic/windowtext.oro windows32`
- compiler output changed — `examples/logic/windowtext.oro windows32`
- new source — `examples/native/save-win.oro windows32`
- emitted text changed — `examples/native/status-win.oro windows32`
- emitted text changed — `examples/native/wndproc-win.oro windows32`
- emitted text changed — `examples/num/ledger.oro windows32`
- compiler output changed — `examples/pe/pe.oro windows32`

## 2026-12-10 — on 014a2ac4, with uncommitted changes

**Reason:** the count is a quotient, no more proven than counted: the representations add their terms' operations and a kept definition's nodes follow its instances, fnv and pe on windows counting 2 and 3 operations the difference hid, every one proven; windows32's baseline, unrun since 11-20, the evaluator's: its differential 113 of 113, none newly refused, pe newly emitted, 2692 of 2692 proven; its run time not measured, owed (owedsweep-2026-12-10)

272 runs: 196 emitted, 76 refused; 2692 of 2692 integer operations bounded, 704 of 743 loops proven. compiler pass, differential-windows32 pass, tooling pass.

213 change(s), 2 of them a renaming alone, α-equivalent to the baseline (alpha.go):

- emitted text changed — `examples/big/fact-limbs.oro windows32`
- emitted text changed — `examples/big/fact.oro windows32`
- emitted text changed — `examples/big/fib.oro windows32`
- compiler output changed — `examples/big/fib.oro windows32`
- emitted text changed — `examples/big/limbs.oro windows32`
- emitted text changed — `examples/big/pair.oro windows32`
- compiler output changed — `examples/big/pair.oro windows32`
- emitted text changed — `examples/big/popcount.oro windows32`
- compiler output changed — `examples/big/popcount.oro windows32`
- emitted text changed — `examples/big/power.oro windows32`
- compiler output changed — `examples/big/power.oro windows32`
- compiler output changed — `examples/big/render.oro windows32`
- emitted text changed — `examples/big/stein.oro windows32`
- compiler output changed — `examples/big/stein.oro windows32`
- emitted text changed — `examples/callbacks/allwindows.oro windows32`
- compiler output changed — `examples/callbacks/allwindows.oro windows32`
- new source — `examples/callbacks/csort.oro windows32`
- compiler output changed — `examples/callbacks/dyck.oro windows32`
- emitted text changed — `examples/callbacks/horner.oro windows32`
- compiler output changed — `examples/callbacks/horner.oro windows32`
- compiler output changed — `examples/callbacks/kadane.oro windows32`
- emitted text changed — `examples/callbacks/once.oro windows32`
- compiler output changed — `examples/callbacks/once.oro windows32`
- compiler output changed — `examples/callbacks/prefix.oro windows32`
- new source — `examples/callbacks/visitor.oro windows32`
- new source — `examples/case/calendar.oro windows32`
- compiler output changed — `examples/errors/discard.oro windows32`
- emitted text changed — `examples/errors/expect.oro windows32`
- compiler output changed — `examples/errors/expect.oro windows32`
- emitted text changed — `examples/errors/ignore.oro windows32`
- compiler output changed — `examples/errors/ignore.oro windows32`
- emitted text changed — `examples/errors/slots.oro windows32`
- emitted text changed — `examples/hash/crc32.oro windows32`
- compiler output changed — `examples/hash/crc32.oro windows32`
- emitted text changed — `examples/hash/fnv.oro windows32`
- compiler output changed — `examples/hash/fnv.oro windows32`
- emitted text changed — `examples/io/cmp.oro windows32`
- compiler output changed — `examples/io/cmp.oro windows32`
- emitted text changed — `examples/io/count.oro windows32`
- compiler output changed — `examples/io/count.oro windows32`
- emitted text changed — `examples/io/freq.oro windows32`
- compiler output changed — `examples/io/freq.oro windows32`
- emitted text changed — `examples/io/jsonfmt.oro windows32`
- compiler output changed — `examples/io/jsonfmt.oro windows32`
- emitted text changed — `examples/io/roundtrip.oro windows32`
- compiler output changed — `examples/io/roundtrip.oro windows32`
- emitted text changed — `examples/io/wc.oro windows32`
- compiler output changed — `examples/io/wc.oro windows32`
- emitted text changed — `examples/json/tokenize.oro windows32`
- compiler output changed — `examples/json/tokenize.oro windows32`
- emitted text changed — `examples/json/tree.oro windows32`
- compiler output changed — `examples/json/tree.oro windows32`
- emitted text changed — `examples/kara/workspace.oro windows32`
- compiler output changed — `examples/kara/workspace.oro windows32`
- emitted text changed — `examples/logic/bsearch.oro windows32`
- compiler output changed — `examples/logic/bsearch.oro windows32`
- emitted text changed — `examples/logic/leap.oro windows32`
- compiler output changed — `examples/logic/leap.oro windows32`
- emitted text changed — `examples/logic/maximum.oro windows32`
- compiler output changed — `examples/logic/maximum.oro windows32`
- new source — `examples/logic/merge.oro windows32`
- emitted text changed — `examples/logic/midpoint.oro windows32`
- compiler output changed — `examples/logic/midpoint.oro windows32`
- new source — `examples/logic/msort.oro windows32`
- emitted text changed — `examples/logic/segment.oro windows32`
- compiler output changed — `examples/logic/segment.oro windows32`
- emitted text changed — `examples/logic/sorted.oro windows32`
- compiler output changed — `examples/logic/sorted.oro windows32`
- emitted text changed — `examples/logic/windowtext.oro windows32`
- compiler output changed — `examples/logic/windowtext.oro windows32`
- emitted text changed — `examples/map/collatz.oro windows32`
- compiler output changed — `examples/map/collatz.oro windows32`
- emitted text changed — `examples/map/twosum.oro windows32`
- compiler output changed — `examples/map/twosum.oro windows32`
- new source — `examples/map/words.oro windows32`
- emitted text renamed (α) — `examples/native/centroid.oro windows32`
- emitted text changed — `examples/native/dot.oro windows32`
- new source — `examples/native/find-win.oro windows32`
- emitted text changed — `examples/native/generic-win.oro windows32`
- compiler output changed — `examples/native/generic-win.oro windows32`
- new source — `examples/native/header-win.oro windows32`
- emitted text changed — `examples/native/hello-win.oro windows32`
- compiler output changed — `examples/native/hello-win.oro windows32`
- new source — `examples/native/listview-win.oro windows32`
- emitted text changed — `examples/native/save-win.oro windows32`
- compiler output changed — `examples/native/save-win.oro windows32`
- emitted text renamed (α) — `examples/native/search.oro windows32`
- emitted text changed — `examples/native/shortcircuit-win.oro windows32`
- compiler output changed — `examples/native/shortcircuit-win.oro windows32`
- emitted text changed — `examples/native/smooth-go.oro windows32`
- compiler output changed — `examples/native/smooth-go.oro windows32`
- emitted text changed — `examples/native/status-win.oro windows32`
- compiler output changed — `examples/native/status-win.oro windows32`
- new source — `examples/native/tail-win.oro windows32`
- emitted text changed — `examples/native/wndproc-win.oro windows32`
- compiler output changed — `examples/native/wndproc-win.oro windows32`
- new source — `examples/native/wordcount-win.oro windows32`
- new source — `examples/num/closest.oro windows32`
- new source — `examples/num/heron.oro windows32`
- emitted text changed — `examples/num/ledger.oro windows32`
- compiler output changed — `examples/num/ledger.oro windows32`
- new source — `examples/num/ybc7289.oro windows32`
- new source — `examples/os/tree.oro windows32`
- new source — `examples/page/counter.oro windows32`
- now emits — `examples/pe/pe.oro windows32`
- emitted text changed — `examples/table/idot.oro windows32`
- compiler output changed — `examples/table/idot.oro windows32`
- emitted text changed — `examples/table/magic.oro windows32`
- compiler output changed — `examples/table/magic.oro windows32`
- new source — `examples/table/pascal.oro windows32`
- emitted text changed — `examples/table/shoelace.oro windows32`
- compiler output changed — `examples/table/shoelace.oro windows32`
- emitted text changed — `examples/table/sieve-win.oro windows32`
- compiler output changed — `examples/table/sieve-win.oro windows32`
- source removed — `examples/tally/host-go.oro windows32`
- source removed — `examples/tally/host-java.oro windows32`
- compiler output changed — `examples/tally/tally.oro windows32`
- new source — `examples/tally/tallyhost/go.oro windows32`
- new source — `examples/tally/tallyhost/java.oro windows32`
- new source — `examples/trp/dialogbytes.oro windows32`
- new source — `examples/trp/dialogs.oro windows32`
- new source — `examples/trp/document.oro windows32`
- new source — `examples/trp/file.oro windows32`
- new source — `examples/trp/find.oro windows32`
- new source — `examples/trp/font.oro windows32`
- new source — `examples/trp/goto.oro windows32`
- new source — `examples/trp/menus.oro windows32`
- new source — `examples/trp/printing.oro windows32`
- new source — `examples/trp/status.oro windows32`
- new source — `examples/trp/title.oro windows32`
- new source — `examples/trp/trp.oro windows32`
- new source — `examples/trp/window.oro windows32`
- compiler output changed — `examples/u128/inz.oro windows32`
- new source — `gauntlet/differential/cases/ascription-double.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-bits.oro windows32`
- compiler output changed — `gauntlet/differential/cases/big-bits.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-divmod.oro windows32`
- compiler output changed — `gauntlet/differential/cases/big-divmod.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-negmid.oro windows32`
- compiler output changed — `gauntlet/differential/cases/big-negmid.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-popcount.oro windows32`
- compiler output changed — `gauntlet/differential/cases/big-popcount.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-sign.oro windows32`
- compiler output changed — `gauntlet/differential/cases/big-sign.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-signed-ops.oro windows32`
- compiler output changed — `gauntlet/differential/cases/big-signed-ops.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-stein.oro windows32`
- compiler output changed — `gauntlet/differential/cases/big-stein.oro windows32`
- emitted text changed — `gauntlet/differential/cases/big-subdiv.oro windows32`
- compiler output changed — `gauntlet/differential/cases/big-subdiv.oro windows32`
- emitted text changed — `gauntlet/differential/cases/bits-edges.oro windows32`
- emitted text changed — `gauntlet/differential/cases/bits.oro windows32`
- new source — `gauntlet/differential/cases/bloch-midpoint.oro windows32`
- emitted text changed — `gauntlet/differential/cases/bytes-table.oro windows32`
- compiler output changed — `gauntlet/differential/cases/bytes-table.oro windows32`
- emitted text changed — `gauntlet/differential/cases/codecs.oro windows32`
- compiler output changed — `gauntlet/differential/cases/codecs.oro windows32`
- new source — `gauntlet/differential/cases/component-write.oro windows32`
- new source — `gauntlet/differential/cases/double-word.oro windows32`
- new source — `gauntlet/differential/cases/e-loop.oro windows32`
- new source — `gauntlet/differential/cases/elem-widths.oro windows32`
- new source — `gauntlet/differential/cases/eq.oro windows32`
- emitted text changed — `gauntlet/differential/cases/fnv32.oro windows32`
- emitted text changed — `gauntlet/differential/cases/fnv64-fold.oro windows32`
- emitted text changed — `gauntlet/differential/cases/fnv64.oro windows32`
- new source — `gauntlet/differential/cases/joins.oro windows32`
- new source — `gauntlet/differential/cases/lent-cell.oro windows32`
- new source — `gauntlet/differential/cases/lexorder.oro windows32`
- emitted text changed — `gauntlet/differential/cases/limb-subdiv.oro windows32`
- compiler output changed — `gauntlet/differential/cases/limb-subdiv.oro windows32`
- new source — `gauntlet/differential/cases/loopcarry.oro windows32`
- new source — `gauntlet/differential/cases/map-built.oro windows32`
- new source — `gauntlet/differential/cases/map-len-order.oro windows32`
- new source — `gauntlet/differential/cases/map-strings.oro windows32`
- new source — `gauntlet/differential/cases/nonempty.oro windows32`
- emitted text changed — `gauntlet/differential/cases/nulfree.oro windows32`
- emitted text changed — `gauntlet/differential/cases/pairs.oro windows32`
- compiler output changed — `gauntlet/differential/cases/pairs.oro windows32`
- new source — `gauntlet/differential/cases/pow-big.oro windows32`
- new source — `gauntlet/differential/cases/pow.oro windows32`
- emitted text changed — `gauntlet/differential/cases/quotient-corner.oro windows32`
- compiler output changed — `gauntlet/differential/cases/quotient-corner.oro windows32`
- new source — `gauntlet/differential/cases/quotients.oro windows32`
- new source — `gauntlet/differential/cases/read-order.oro windows32`
- emitted text changed — `gauntlet/differential/cases/render.oro windows32`
- compiler output changed — `gauntlet/differential/cases/render.oro windows32`
- new source — `gauntlet/differential/cases/segment-lent.oro windows32`
- emitted text changed — `gauntlet/differential/cases/shift-div.oro windows32`
- compiler output changed — `gauntlet/differential/cases/shift-div.oro windows32`
- new source — `gauntlet/differential/cases/sort-by.oro windows32`
- emitted text changed — `gauntlet/differential/cases/string-escapes.oro windows32`
- new source — `gauntlet/differential/cases/table-double.oro windows32`
- new source — `gauntlet/differential/cases/table-eq.oro windows32`
- new source — `gauntlet/differential/cases/table-past-word.oro windows32`
- new source — `gauntlet/differential/cases/tail-choice.oro windows32`
- emitted text changed — `gauntlet/differential/cases/utf8-widths.oro windows32`
- compiler output changed — `gauntlet/differential/cases/utf8-widths.oro windows32`
- new source — `gauntlet/differential/cases/var-around-jump.oro windows32`
- new source — `lib/eq.oro windows32`
- new source — `lib/io/node.oro windows32`
- new source — `lib/order.oro windows32`
- new source — `lib/order/go.oro windows32`
- new source — `lib/order/java.oro windows32`
- new source — `lib/order/js.oro windows32`
- new source — `lib/order/lex.oro windows32`
- new source — `lib/order/windows.oro windows32`
- source removed — `lib/os/js.oro windows32`
- new source — `lib/os/node.oro windows32`
- emitted text changed — `lib/rt/i686.oro windows32`
- compiler output changed — `lib/rt/i686.oro windows32`
- new source — `lib/sort.oro windows32`
- emitted text changed — `lib/win/print.oro windows32`
- compiler output changed — `lib/win/print.oro windows32`
