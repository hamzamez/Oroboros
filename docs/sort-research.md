# Research: a sort by a comparator, one answer on every target (the logic's stage 4)

2026-11-25. hamza: "Go ahead, always mathematical and algebraic, if the algebra points somewhere
better follow it", on the plan's item 4, whose first stage reads "congruence closure and the
combination, with a comparator's law through a host's sort, one answer on every target"
(logic-research §4.3–§4.5, §7). **Research; one defect found on the way fixed, nothing else built**
when written. **Decided** (hamza, 2026-11-25: "Agreed", decisions 1–5, ADR 0173); step 1 built
([sortby](../gauntlet/results/sortby-2026-11-25.md)).
The probes and benchmarks were run at 84c6f886 on this machine, their sources in the session's
scratchpad, quoted below where they matter. Time limit: one working session, kept.

**The short version:**
- **A comparator's law is decided by what is built** (§2). For a λ written at the call, β puts its
  body into the three laws, and what is left is a sentence of Presburger arithmetic over the body's
  terms, which stage 2's procedures decide. One defect stood in the way, and is fixed: a valid
  law was refused after a proven one, since a closed ∀ in Γ was one more block of Cooper's
  elimination ([factors](../gauntlet/results/factors-2026-11-25.md), the book's finding 140).
- **Congruence closure has no program here** (§3). A comparator by a key, key(x) − key(y), obeys
  the laws as linear formulas over the atoms key(·), whatever key is: every total preorder is the
  pullback of a total order along its quotient, and the key is that quotient. Reads of a table
  already have Ackermann's congruence (arrays.go). Stage 4's procedure waits on a law whose proof
  needs x = y ⇒ f(x) = f(y) for an f that is no table.
- **One answer on every target is a question of the sort, not of the law** (§4). Under a total
  order every correct sort gives the same table: sort factors through the bag. Under a total
  preorder with ties only a stable sort is a function of the list. Go's `SortFunc` is unstable, and
  on 40 integers by the last digit it puts 34 of them elsewhere than its stable sort does.
- **The algebra goes further than the plan stated** (§5): a sort written in the language is one
  function on every target for every comparator, since it is the same program, and measured with a
  total comparator it is the fastest stable comparator sort on all three hosts, 1.7–2.9× theirs. The law is then not
  what makes the answer one; it is what makes the answer *sorted*, the sort's `ensure`, and that
  is the logic's real work here: an invariant over a buffer written in a loop (stage 3's owed
  "reads over writes") and, for "a permutation of the input", multisets (BAPA).
- **And the host's own sort where the comparator is proven the order itself** (§5.3): `x - y`'s
  sign is sgn(x − y), decided by the logic, and then the sort is `slices.Sort`, `Arrays.sort`,
  a typed array's `sort()`, 1.5–2.8× faster than each host's fastest comparator sort.

## 1. The question

The plan's stage 4 pairs a procedure with a program: congruence closure and Nelson–Oppen, first
needed by "a sort through a host with its comparator's law", which retires "a host sort as Tier 1:
one answer on every target" (logic-research §4.5). Three things are asked of it:
1. what a comparator's law is, and how it is decided;
2. which sort gives one answer on every target, and under which law;
3. which procedure that takes.

## 2. A comparator's law

**The hosts state one law three ways.** Go (`go doc slices.SortFunc`): "SortFunc requires that cmp
is a strict weak ordering". The JDK (`Comparator.compare`, src.zip):

- "signum(compare(x, y)) == -signum(compare(y, x)) for all x and y" (A);
- "((compare(x, y)>0) && (compare(y, z)>0)) implies compare(x, z)>0" (T);
- "compare(x, y)==0 implies that signum(compare(x, z))==signum(compare(y, z)) for all z" (E).

ECMA-262 calls it a "consistent comparator" (Array.prototype.sort; the page is not on this machine,
and not read for this note). With x ≲ y :⇔ c(x, y) ≤ 0, (A), (T) and (E) say exactly that ≲ is a
**total preorder**: total and transitive, its strict part x < y :⇔ c(x, y) < 0 a strict weak order,
its kernel x ~ y :⇔ c(x, y) = 0 an equivalence, and X/~ totally ordered (Roberts, *Measurement
Theory*, 1979, §3.1; the weak orders of Birkhoff's *Lattice Theory*).

**A law for a λ written at the call is a sentence over its body.** By β, c(x, y) in each law is the
λ's body at (x, y). Probed with `assert`, which is a sequent at its point (logic-research §5), for
the last digit's comparator `x % 10 - y % 10` over 0..999:

```
assert ∀ x ∈ 0..999 : ∀ y ∈ 0..999 : (cmp(x, y) < 0 ⇔ cmp(y, x) > 0)
assert ∀ x ∈ 0..999 : ∀ y ∈ 0..999 : ∀ z ∈ 0..999 : (cmp(x, y) > 0 && cmp(y, z) > 0 ⇒ cmp(x, z) > 0)
assert ∀ x ∈ 0..999 : ∀ y ∈ 0..999 : ∀ z ∈ 0..999 : (cmp(x, y) == 0 ⇒ (cmp(x, z) < 0 ⇔ cmp(y, z) < 0))
```

Each is a sentence of Presburger arithmetic, `%` by a constant exact (formula.go), and each was
proven alone in about 150 ms. Together the second was refused, which was the defect: the first,
a closed ∀ in Γ, was one more block of Cooper's elimination beside the second's goal, past the
budget. Fixed by deciding Γ ∧ ¬φ factor by factor, the classes of shared symbols, a closed factor
through its negation (factors-2026-11-25): the three now prove in 550 ms. The false laws are
refused: `x % 10 - y` fails (A), `(x - y) % 10` is antisymmetric and fails (T) (c(10, 5) = 5 and
c(5, 0) = 5, but c(10, 0) = 10 % 10 = 0).

## 3. Congruence closure has no program here

**A key comparator obeys the laws over atoms.** Probed for `key[x] - key[y]`, key a table parameter
of any contents: (A), (T) and (E) are proven (207 ms), each read key(·) an unknown. That is no
accident. A total preorder is the pullback of a total order along its quotient map q : X → X/~,
c(x, y)'s sign being that of q(x) against q(y), and a comparator written as key(x) − key(y) is the
pullback of ℤ's order along key. (A), (T) and (E) for it are the laws of ℤ's order at the three
values key(x), key(y), key(z), which hold for every value of the three: valid over the atoms,
needing nothing about key.

**Where congruence is needed, it is built.** formula.go keys an uninterpreted term by its printed
form, so a term written two ways is two unknowns, and identifying them needs
s̄ = t̄ ⇒ f(s̄) = f(t̄). For table reads, arrays.go already adds Ackermann's reduction (1954), every
pair of reads of one table, e₁ = e₂ ⇒ a[e₁] = a[e₂], which reduces equality with uninterpreted
functions over linear arithmetic to linear arithmetic, completely (Kroening and Strichman,
*Decision Procedures*, 2nd ed., §4.2). That makes Nelson–Oppen unnecessary for these theories:
Ackermann's reduction is the combination, done by translation. Generalizing it from reads to every
uninterpreted application (a host's pure function, a kept call) is the same code over a wider
index; no program here needs it, so it waits on one: a law whose proof needs x = y ⇒ f(x) = f(y)
with f no table.

## 4. One answer: a question of the sort

**Under a total order, sort factors through the bag.** Let ≲ be a total order on the values the
table holds (A, T, E, and (K) c(x, y) = 0 ⇒ x = y). A table sorted by it is the unique sorted
representative of its multiset: sort = rep ∘ bag, bag : X* → ℕ^X the free commutative monoid's
quotient and rep its section by the order (the Boom hierarchy's bag; formers-research §5). Every
correct sort, stable or not, computes it, so every host gives one answer.

**Under a total preorder with ties, only a stable sort is a function of the list.** Elements in
one class of ~ are unequal values the order cannot tell apart; any permutation within a class is
sorted. A stable sort chooses the input's order within each class, a function of the list (not of
the bag); an unstable sort chooses by its algorithm, a relation. Measured: 3ᵏ mod 1000, k = 1…40, by
the last digit, Go's `slices.SortFunc` against `slices.SortStableFunc`: **34 of the 40 positions
differ**. Its documentation promises nothing of ties, so the answer is Go's release's, the
`strings.FieldsFunc` hazard of the book's §18.6 again.

**The hosts' sorts by a comparator** (go doc; src.zip; ECMA-262 not read here):

| host | unstable | stable | on a comparator that is no order |
|---|---|---|---|
| Go | `slices.SortFunc` | `slices.SortStableFunc` | unspecified ("requires that cmp is a strict weak ordering") |
| JVM | none for `long[]` (no comparator form) | `Arrays.sort(T[], c)`, a stream's `sorted(c)`: objects only, `long[]` boxed | "IllegalArgumentException (optional)" |
| JavaScript | none | `Array.prototype.sort(c)`, stable since ES2019 (not verified on this machine) | "implementation-defined" (not verified) |

So a host's sort gives one answer under (K) for an unstable one and under (A, T, E) for a stable
one, and on the JVM a table of integers is boxed to be sorted by a comparator at all.

## 5. The algebra goes further: the language's own sort

### 5.1 A sort written in the language is one function everywhere

A sort written in the language is the same program on every target, so its answer is one for
**every** comparator, an order or not: no law is needed for that. The language writes one today.
A stable insertion sort taking its comparator as a λ, the λ expanded at each call by staging (the
static level, closures-direction), probed on all four targets:

```oro
fn sort_by(b ∈ Array(Int) linear, c) { … c(b[j - 1], b[j]) <= 0 -> () … }
sort_by(b, fn(x, y) { x % 10 - y % 10 })   // 13 22 3 41 5
```

prints **41 22 13 3 5** on Go, JavaScript, the JVM and windows. `examples/io/freq.oro` and
`gauntlet/differential/cases/merge-sort.oro` are bottom-up merge sorts already, a loop over levels
(karatsuba-2026-08-30's rule).

### 5.2 And it is the fastest comparator sort, measured

10⁶ random integers below 10⁹, best of ten rounds after two, every form interleaved in one process
(the process's age, jsontok-2026-11-19); "merge" is a stable bottom-up merge sort written by hand in
the host's language, the shape a library in J prints:

| | plain sort, no comparator | host, unstable, comparator | host, stable, comparator | merge, comparator |
|---|---|---|---|---|
| Go, total comparator | 66.5 ms | 97.5 | 240.5 | **117.7** |
| JVM (`long[]`), total | 59.6 | — | 357.1 (boxed stream), 401.1 (`Long[]`) | **137.4** |
| JavaScript, total | 54.0 (`Float64Array`) | — | 286.7 (`Array`), 299.7 (typed array) | **151.3** (typed array), 164.1 (`Array`) |
| Go, by the last digit | 66.2 | 23.1 | 90.7 | **84.0** |
| JVM, by the last digit | 56.6 | — | 201.1, 198.2 | **78.3** |
| JavaScript, by the last digit | 119.6 | — | 787.7, 1,853.1 | 1,739.7, 1,766.6 |

Against each host's stable comparator sort the merge sort is 2.0× faster on Go, 2.6–2.9× on the
JVM and 1.7–2.0× on JavaScript (an `Array` against an `Array`, a typed array against a typed array)
with a total comparator. By the last digit, ten keys, pdqsort's
handling of equal keys makes Go's unstable sort the fastest (23 ms), and on JavaScript the host's
`Array` sort is 2.2× the merge sort; neither is a stable sort with the answer every target gives,
except JavaScript's, which is. So the measured case for the host is one cell: JavaScript's stable
`Array.prototype.sort` on many ties. The measurement's limits: one size, two comparators, the
merge sort written by hand, not printed by the compiler; the printed one is owed before a claim.

### 5.3 The host's plain sort where the comparator is the order itself

A comparator whose sign is sgn(x − y) is ℤ's order, and sorting by it is the plain sort, faster
than each host's fastest comparator sort with a total comparator: 1.5× on Go (97.5 ms, the unstable
one), 2.3× on the JVM and 2.8× on JavaScript (the merge sort). Whether c is that order is a sentence,
∀ x, y ∈ S : (c(x, y) < 0 ⇔ x < y) ∧ (c(x, y) == 0 ⇔ x == y), decided as §2's laws are. So the plain
sort is a realization of the language's sort chosen per instance by proof, which is ADR 0088's
rule for a realization ("each later one a host operation chosen per instance where the facts
prove its domain"). The descending order, sgn c(x, y) = sgn(y − x), is the plain sort reversed, or
the host's own descending form where it has one.

### 5.4 What the law is for: the sort's `ensure`

With the sort the language's own, the law moves from the host's precondition to the sort's
postcondition. `sort_by(b, c)` promises, where c is a total preorder on the table's values:
1. **sorted**: ∀ i ∈ 0..len(b′) − 2 : c(b′[i], b′[i + 1]) ≤ 0, which binary search's `where`
   (examples/logic/bsearch.oro) then reads;
2. **stable**: within a class, the input's order;
3. **a permutation**: bag(b′) = bag(b).

Proving them of the body is the logic's work, and none of it is congruence closure:
- (1) is a loop invariant over a buffer written in the loop: a run sorted, the merged prefix
  sorted and no greater than either run's head. That is stage 3's owed "reads over writes under a
  ∀" (logic3-2026-11-20: "an invariant over a buffer written in the loop"), the array property
  fragment with stores (Bradley, Manna and Sipma 2006 take writes by the read-over-write axioms);
- (3) is an equality of multisets, outside every fragment built: BAPA (Kuncak, Nguyen and Rinard
  2006), whose quantifier-free part reduces to Presburger, or the bag as its count function,
  ∀ v : #{i : b′[i] = v} = #{i : b[i] = v}, a cardinality constraint (settypes-research's map
  row);
- (2) needs the input's positions, a permutation's own statement: (3) with indices.

The order of difficulty is (1), then (3) and (2) together.

## 6. Candidates

- **A. The host's comparator sort, the law on its claim** (the plan as written). Each host's sort
  declared with a callback claim carrying (A, T, E), and (K) where the host is unstable. *Against*:
  the JVM has no comparator sort of a `long[]`, and boxing is 2.6–2.9× the merge sort; Go's stable
  sort is 2.0× and JavaScript's 1.9×; a comparator that is no order is the host's behaviour
  (Java's optional exception); and the law guards the host while promising the program nothing.
- **B. The language's sort, a library in J, stable** (recommended). `lib/sort.oro`: a bottom-up
  merge sort over a buffer by a comparator λ, expanded at each call. One answer on every target for
  every comparator, by construction; the fastest comparator sort measured on all three hosts but in
  one cell; its `ensure` the law's consequence, decided in stages (§5.4); the host's plain sort its
  realization where c is proven the order (§5.3).
- **C. B, and the host's comparator sorts declared beside it** for a program that wants a host's
  own (Tier 2, its answer the host's): not needed by any program.

## 7. Decisions for hamza, and the order of building

1. **B: the language's sort**, `lib/sort.oro`'s stable merge sort by a comparator λ, on every
   target (freq's and merge-sort.oro's shape). Recommended: one answer by construction, and the
   measurement's.
2. **The law spelled by separation** (ADR 0061's `set { x ∈ S : P }`, on a set of functions): a
   library set `Preorder(S) = set { c ∈ fn(x ∈ S, y ∈ S) (r ∈ Int) : (A) ∧ (T) ∧ (E) }` and
   `Order(S)`, Preorder's with (K), a set over a set (ADR 0063, 0066); a comparator's membership
   owed at the call and decided by β and the logic (§2). Recommended, since it is the decided
   former applied to a function space, and no new word; the alternative, a marker per law
   (`preorder`, `order` after a claim's arrow), names cases of a predicate the logic states.
3. **The host's plain sort by proof** (§5.3): `sort_by`'s realization where c is proven ℤ's order
   (or its reverse). Recommended.
4. **The `ensure` in stages** (§5.4): (1) sorted, by an invariant over a buffer written in a loop,
   the array property fragment with stores; then (3) and (2), multisets, a research note of its own
   (BAPA or count functions). Recommended in that order.
5. **Stage 4's congruence closure deferred**, its trigger a law needing x = y ⇒ f(x) = f(y) for an
   f that is no table, and then built as Ackermann's reduction over every uninterpreted
   application, not Nelson–Oppen (§3). Recommended.
6. **ECMA-262's sort, read** (Array.prototype.sort's "consistent comparator" and stability),
   needed only under A or C: hamza's permission to read the page, as on 2026-11-20.

The order of building under 1–5, each step a program, its planted faults and its book section:
1. **`lib/sort.oro`**: `sort_by` on every target, a differential case on four, freq's own sort
   replaced by it (a measurement that it costs nothing there);
2. **the law as a separation**, `Preorder(Int)` at `sort_by`'s parameter, decided at each call; the
   last digit's comparator accepted, `(x - y) % 10` refused at the call;
3. **the plain sort by proof**: `fn(x, y) { x - y }` printed as `slices.Sort`, `Arrays.sort`, a
   typed array's `sort()`;
4. **sorted**, the `ensure`'s first part, and binary search after the sort with no `where` of its
   own.

## 8. Not here

- A comparator on strings (freq's bytes): the comparator a λ over offsets, as freq writes it; a
  string order as a law is the same algebra over Σ*'s lexicographic order, when a program asks.
- A sort of a map's keys, a table of records by a field, a partial sort, top-k.
- Stage 5 and 6 (`spec`, recursive `lemma`, `-checked`'s loop): unchanged, after this.

## References

- Ackermann, W. *Solvable Cases of the Decision Problem*. North-Holland, 1954.
- Bird, R. and Meertens, L. on the Boom hierarchy: lists, bags and sets as the free monoid, the free
  commutative monoid and the free semilattice (Meertens, "Algorithmics", 1986).
- Birkhoff, G. *Lattice Theory*. AMS, 1940; weak orders.
- Bradley, A., Manna, Z. and Sipma, H. "What's decidable about arrays?" VMCAI 2006.
- Cooper, D. "Theorem proving in arithmetic without multiplication." Machine Intelligence 7, 1972.
- Kroening, D. and Strichman, O. *Decision Procedures*, 2nd ed., Springer 2016, ch. 4.
- Kuncak, V., Nguyen, H. and Rinard, M. "Deciding Boolean algebra with Presburger arithmetic."
  JAR 2006.
- Nelson, G. and Oppen, D. "Simplification by cooperating decision procedures." TOPLAS 1979.
- Roberts, F. *Measurement Theory*. Addison-Wesley, 1979, §3.1.
