# Java's `int` and `long` per value, by a minimum cut (2026-12-03)

[jvmtheory](../gauntlet/results/jvmtheory-2026-12-03.md) measured the JVM printer's rule, "a value whose range lies in
[−2³¹, 2³¹) is a Java `int`", costing the double word's theory up to 2×. In the theory a carry, a borrow or a sign digit is in
{−1, 0, 1}, so it is an `int`, while every use is `long` arithmetic. C2 does not see through the `L2I` and `I2L` at each edge. The
rule was measured for one place, an index: an `int` index takes no cast, and C2's range-check elimination wants an `int`
induction variable (1.04–1.45×, ir.md's table, native-java-2026-08-25). It was never measured for arithmetic.

## 1. What the choice is

The JVM has two integer carriers, `int` and `long`. A value whose fact lies in [−2³¹, 2³¹) may be held in either: both represent
it exactly (ADR 0083: a representation is an abstraction function, chosen by place). A value outside must be `long`. The printer
already prints any labeling correctly:
- `arith` widens a 32-bit operand first where the result is `long`, and narrows a `long` result into an `int` by a cast, exact
  because the result's fact is in `int`;
- `coerce` casts at every assignment, return, call argument and store;
- `index` casts a `long` index, sound because an index is below a length.

So the choice changes no answer. It changes only where the conversions are, and what C2 can see.

## 2. The cost, and why a cut is exact

Each statement relates its integer values. Where two related values carry different labels, a conversion is paid: an `I2L`
widening an `int` operand of a `long` operation, an `L2I` narrowing. The places that fix a preference:
- **an `int` place**: an index or a length (`a.length` is an `int`, `a[i]` takes one), an element read from or stored into an
  `int[]`, a host's `int` parameter or result;
- **a `long` place**: an element of a `long[]`, a host's `long`, any value whose fact leaves `int`.

The cost of a labeling ℓ : V → {int, long} is

    C(ℓ) = Σ over related pairs (u, v) of w(u, v)·[ℓ(u) ≠ ℓ(v)] + Σ over v of p_v(ℓ(v))

with w(u, v) the edge's frequency (a statement in a loop nested d deep counts 8^d) and p_v a place's preference, ∞ for a value
outside `int`. A pairwise term [ℓ(u) ≠ ℓ(v)] with w ≥ 0 is submodular. So C is minimized exactly by a minimum s–t cut on the
graph whose terminals are `int` and `long`, each value a node, each related pair an edge of capacity w, each preference an edge
to its terminal (Greig, Porteous and Seheult 1989; Kolmogorov and Zabih 2004, "What energy functions can be minimized via graph
cuts?"). Two labels and Potts costs are the case where the cut is the global optimum, not an approximation.

Range-check elimination is a preference too. An induction variable used as an index prefers `int` with the weight of its uses in
the loop, so the cut keeps an index's chain `int` wherever the old rule did, unless the chain feeds more `long` arithmetic than it
indexes.

## 3. Where it lives

It is a function of IR_P: windows32's ρ₃₂ is read off IR_P's ranges by its printer (ADR 0127), and this is the JVM's ρ₃₂ by
place. `ir/java` computes the labeling once per function (`narrow`) and `jty` reads it. The IR's text and every other printer
are untouched.

## 4. What is measured before it is kept

- the gauntlet's JVM programs, before and after, in one window (each emitted text changes where the labels move);
- the double word's theory on the JVM with the expansion switched on, against jvmtheory's table;
- the emission sweep's JVM files that change, each correct by the differential.

## 5. Why not

- **Keep the rule and widen only the theory's values.** That would be a list of cases: a carry is no different from any small
  value feeding `long` arithmetic, and the cut decides both by one cost.
- **Everything `long`.** That loses the index's 1.04–1.45× the rule was measured for.
- **The IR's ρ choosing `int`.** The JVM's `int` is a host carrier no other target has. On IR_P it would be a type only one
  printer reads, where ADR 0127 already put ρ₃₂ in the printer, as a function of IR_P.
