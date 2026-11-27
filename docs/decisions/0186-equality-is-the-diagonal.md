# 0186 — Equality is the diagonal

Date: 2026-11-27
Status: Accepted. This is the plan's item 5, assessment-2026-11-26 §5: "equality the diagonal, derived for every
first-order sort, refused on functions". The book's §5.7 "`==` compares integers, and nothing else" was
read by hamza as a rule nobody had decided (assessment-2026-11-26 §2.3: "agree"), and hamza said "go
ahead with item 5" on 2026-11-27. It reverses match.md's "integer equality only" and amends ADR 0042's
reading of an unselected slot. **Built**: [eq-2026-11-27](../../gauntlet/results/eq-2026-11-27.md).

## Context

`==` was ℤ's equality alone. It had two stated reasons. First, floats, because NaN is not equal to
itself; but the language's numbers have no NaN (ADR 0086). Second, strings, because "no two of the
four targets agree on comparing them"; but strings.md §4 had already derived that every host's string
equality computes Σ*'s. A tuple or record was refused, and so was a Boolean. The book taught the
narrowness as a principle, and its §12.10 gave a third reason, that a record of floats or strings
could have none. That reason fell with the other two.

## The derivation

1. **Equality on a set S is its diagonal** Δ_S = {(x, x) : x ∈ S}, and its characteristic function is
   what `==` computes. A sort built from others has the diagonal its construction gives it:
   - Δ_{A×B} = Δ_A × Δ_B, up to the swap: componentwise;
   - Δ_{A+B} = Δ_A + Δ_B: the tags equal, then the payload the tag carries;
   - Δ_{Array(V)} = ⋃ₙ Δ_V^n, since Array(V) = ∐ₙ V^[0,n): the lengths, then every element;
   - Δ_{Map(K,V)}: a finite partial function, so the domains are equal, and the values at each key.
     Both domains are finite, so |dom a| = |dom b| together with dom a ⊆ dom b decides dom a = dom b;
   - Δ_{Σ*}: the free monoid's, generator by generator; Δ_𝔹 is ⇔.

   A function's is extensional: f = g iff ∀x f(x) = g(x). It is undecidable, by Rice's theorem.
2. **A host's equality is the diagonal where its representation is injective.** If d : H → S is
   injective on the sort, then d(x) = d(y) ⇔ x = y. So the carrier's equality is the sort's:
   - Go's `==` on strings and Booleans, and its `slices.Equal` and `maps.Equal`;
   - the JVM's `equals`, `Arrays.equals` and `Map.equals`;
   - JavaScript's `===` on strings and Booleans.

   UTF-8 and UTF-16 are injective on scalar sequences. A table's or a map's `===` on JavaScript is the
   reference's, no diagonal of their values. The LLVM layer's map is the table of its cells, where a
   key's place depends on the order of insertion, so it is not injective either. Where the host has no
   injective carrier, Δ is the derived term of item 1, written in the language (`lib/eq.oro`).
3. **Δ is invariant under an isomorphism of representations.** Currying a table of pairs into two
   tables is the iso (A × B)ⁿ ≅ Aⁿ × Bⁿ, and Δ transports along it. So a product's equality never
   needs its representation: the reducer takes it apart. Two products give
   a(λx̄. b(λȳ. ⋀ᵢ xᵢ = yᵢ)), with the unit's empty conjunction true.
4. **A sum's representation is the injective section** s(ιᵢx) = (i, x in its slot, the zero in every
   other) (data.md §5.5.5). Under s, Δ_{A+B} = s*Δ of the tuple, so the sum is the product's case.
   Every producer must write s: a constructor writes `#any`, realized as the zero, and a host's
   retraction is built from constructors. A map read's absent payload must be that zero as well: it
   is on Go, the JVM and LLVM, and it was `undefined` on JavaScript. One law more: in the sum's
   diagonal the tags are compared first, and a slot one side's constructor leaves unselected carries
   no part of either value once the tags agree. So (= x #any) is true, and no junk is compared.
5. **A rule is a function f : [0, n) → V**, so Δ(f, b) = (n = len b) ∧ ∀i < n : f(i) = b(i). It is
   computed pointwise. The rule is fused, and no table is stored only to be compared.

## Decision

1. `==` is Δ_S at every first-order sort. The checker types it:
   - two values of one sort, Bool, String, a table or a map, whose elements and values are integers,
     Booleans or strings;
   - two products, componentwise;
   - ℤ and N, as before.

   It refuses two sorts, with the reason that Δ_S is on one, and a function, with the reason that
   extensional equality is undecidable.
2. In the reducer, a product's equality is its components' (item 3). That includes a record, a sum
   through its section, and an option a map read gives, which is a map buffer's name applied to one
   key. A rule's equality is pointwise (item 5), commuted inside the `let` that binds the table it
   reads. Reflexivity folds one pure term on both sides to true, and an unselected slot to true
   (item 4).
3. In the IR, once typing has given each operand its sort, an `OEq` at a sort other than ℤ's becomes
   that sort's realization (`diagonals`, generalizing `handleEqs`):
   - the host's equality, found by spelling as `eq_bool`, `eq_string`, `eq_table` or `eq_map`;
   - or a definition's instance, inlined and checked once against its header: the target's own
     (`lang.eq_string` on the LLVM layer, UTF-8's tables) or the language's (`lib/eq.oro`).

   A π on its operands is renamed to its source.
4. JavaScript's map read writes the zero of its payload's type where the key is absent, and the JVM's
   zero of a string is `""`, the section of item 4.

## Why not

- **Equality as each host's `==`, everywhere.** JavaScript's `===` on two tables is reference identity,
  and so is the JVM's `==` on two strings. Each is a wrong answer where two equal values are two
  objects.
- **A host's equality on a non-injective carrier.** The LLVM map's table gives two equal maps two
  layouts.
- **The sum compared through its declaration's layout,** the tag deciding which slots count. The
  representation does not carry the layout past the reducer, and the section makes it unnecessary.
- **Junk compared as it falls.** A read `'none` against a constructed one differed on JavaScript,
  `undefined` against 0. That was the witness's failure under its planted fault.
- **A rule materialized to be compared.** That is an allocation the program never wrote, where
  pointwise needs none.
- **Every sort refused but those the hosts agree on by accident.** That is a list of cases where the
  construction gives a derivation.
- **Tables of tables and maps of tables now.** Their Δ is Δ of Δ, recursive, and no program asks. They
  are refused with that reason, and owed.

## Consequences

- `s == t` on strings, tuples, records, variants, options, Booleans, tables and maps compiles on four
  targets. A function's `==` is refused with Rice's theorem as its reason, and two sorts' as two.
- The book teaches it in §5.7, chapter 10 (strings), chapter 11 (tuples, options), §12.10 (records),
  §14.6 (tables) and §15.9 (maps).
- A map's key still needs a hash agreeing with Δ on every host, which is built for integers only, so
  maps keyed by strings stay where assessment-2026-11-26 put them.
- The order on strings, ADR 0181 decision 3, is next: derived with this equality, freq's `wcmp` its
  pullback.
- Found on the way, older than this step, fixed with it: on windows, a guard comparing two maps'
  lengths did not verify (a π on `len` of a map kept through its realization). A kept definition's
  map result did not verify either; fixing that alone printed 96 or 0 for 3 until its class was fixed
  as the realization's table of the word.
- Found and not fixed: an option read inside its map buffer's own scope is no product an eliminator
  takes apart, `case` included (HEAD refuses it too).
