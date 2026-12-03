# The double word's theory on the JVM, measured again: two causes found, one general (2026-12-03)

The plan's item 2 (assessment-2026-12-02c §5): the JVM's U operations, then the JVM by the theory. [iotajvm](iotajvm-2026-12-02.md)
measured the theory on the JVM 1.02–1.36× the printer's and asked first for σ to be free. Since then σ is the centered residue
(residue-2026-12-02), so the measurement was taken again, with a time limit of an hour, and spent.

## What was measured

The same method as iotajvm: the expansion switched on for the JVM by an environment switch (removed), `double-word`'s seven
exports as the old printer's class (`Old`) and the theory's (`Neu`), in one JVM (Java 17.0.12, C2), interleaved and alternating
the order, 5 warm-up rounds and 9 measured, the median of 2,048,000 calls each, ns per call. The answers were checked equal first
on 2,048 inputs. The theory's ratio to the old printer:

| export | as printed | `int`s widened by hand | and constant digits specialized |
|---|---|---|---|
| q7 | 1.39 | 1.23 | 1.20 |
| m7 | 1.37 | 1.28 | 1.32 |
| three_quarters | 1.84 | 1.43 | 1.47 |
| mid | 2.16 | 1.09 | 1.08 |
| cmp | 2.76 | 2.82 | 1.14 |
| overflows | 1.30 | 0.99 | 1.09 |
| fits | 0.97 | 1.04 | 1.00 |

## What it found

1. **The JVM printer's `int` by range costs the theory up to 2×.** Every value whose range lies in [−2³¹, 2³¹) is a Java `int`
   (ir/java's `jty`, since the IR's Java printer, 2026-09-26). That was measured for indices: no cast at an array's index,
   1.04–1.45× (ir.md, native-java-2026-08-25). In the theory a sign digit, a carry or a borrow is in {−1, 0, 1}, so it is an
   `int`, and every use is `long` arithmetic. Each such edge is an `L2I` and an `I2L`, and C2 does not see through them. With
   every `int` in the theory's methods made `long` by hand, `mid` went from 2.16× to 1.03×.

   The algebra: a value's representation is chosen by place (ADR 0083), and a narrow value pays a conversion at each edge to a
   wide use. So the choice between `int` and `long` per value is a minimum cut on the def-use graph: an index wants `int`, `long`
   arithmetic wants `long`, and the cut counts the conversions. Built, it would be ρ's on the JVM, not the printer's.
2. **The theory's instances at constant digits were never folded.** `d < 0` is `lts(h, l, 0, 0)`, inlined whole: 342 bytes of
   bytecode, past C2's `FreqInlineSize` (325), "hot method too big", and not inlined into its caller. The instance at its
   constant digits, partially evaluated by the reducer, is 319 bytes and inlined: `cmp` 2.82× → 1.14×. That specialization is
   built ([dspec](dspec-2026-12-03.md)) and shrinks Go's output too.
3. **What is left is the kernel's row.** The theory multiplies digits of U, and the JVM's product of two U digits is the signed
   `Math.multiplyHigh` corrected by two sign terms; the theory then adds the signed operand's high-digit term back. The
   corrections cancel algebraically, but C2 does not see it. Java 18's `Math.unsignedMultiplyHigh` is not in Java 17 (installed),
   nor, as far as I know, in Android's library, the JVM backend's runtime of record (ADR 0039). On the JVM the natural kernel is
   the product of two *words* into E, each read in its own row, signed by `multiplyHigh` directly. That changes the kernel's
   definition, which is Go's too.

## Paid and bought

Nothing changed on the JVM: the switch and the hand edits were in the scratchpad and are reverted. The specialization (2) is its own
step. Time: about an hour, the limit.

## Not built

- **ρ's `int` on the JVM by a minimum cut**, a note first: the cut's weights (an index, a host's `int` parameter, a `long`
  operation), the gauntlet's JVM programs measured before and after. It would change many JVM programs' text.
- **The kernel's product of two words in their rows**: Go's printer would hold the signed product's corrections again (the code
  gokernel deleted, now the kernel's), and the JVM's would be `multiplyHigh` alone. Measured on both before it is taken.
- **The JVM by the theory**, after both, measured again: `q7`, `m7` and `three_quarters` are 1.20–1.47× still.
