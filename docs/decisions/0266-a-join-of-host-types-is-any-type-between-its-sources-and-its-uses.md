# 0266 — A join of host types is any type between its sources and its uses

Date: 2026-12-22
Status: Accepted (hamza, 2026-12-22: the plan's item), built ([hostjoin](../../gauntlet/results/hostjoin-2026-12-22.md)). Amends [types.md](../spec/types.md) §3.2, whose limits it lifts for the host's own types.

## Context

`w = if zip { gzip.NewWriter(out) } else { hex.Dumper(out) }` is of two of Go's types, and a program copies into it and closes it. The value was given the first arm's type, so it compiled or not by the order of its arms, refused in the verifier's words; and a table of two types was printed as one of the first's, which Go refused.
types.md had left it: a least upper bound of two incomparable types need not exist, and to choose one is inference the declared order does not license.

## Decision

1. **The constraints are S ≤ T ≤ D**: S the types that reach the value, D those its uses take, along the flows of a choice, a loop, a definition's result and a table's entries. A value one type alone reaches is of that type.
2. **Any declared T between is right.** A subsumption's coercion is the identity on the value (ADR 0030), so the program means the same at each: the choice is of a representation, which the compiler makes (ADR 0083's kind), and no inference of what the program says. The largest is taken, the first by name where there are several.
3. **The host's empty interface only where a use takes it** and nothing declared lies between.
4. **A table is invariant, and a map in its values**: the element is one type for every entry, store and read, and a claimed element is the claim's.
5. **None between is refused where it is found**, naming the types, the call and what it takes.
6. The verifier holds an entry and a store of a host's value to the table's element.

## Why not

- **The least upper bound**: the declared order is a poset and no lattice. A `*os.File` and a `*bytes.Buffer` are both a Reader, a Writer and a ReadWriter's.
- **The program says it**, `(w : io.WriteCloser)`: it can, by a definition's claimed result; asked everywhere, it is an annotation for what the uses already say.
- **An interface made of the uses' own**, Go's `interface{ io.Reader; io.Closer }`, where no declared one lies between: it completes the order (Dedekind and MacNeille's), on Go alone, and no program has met it.
- **The unifier's class, one type for all it holds**: a value with an operation of its own, used also in a join, lost the operation.

## Consequences

- The order of a choice's arms, and of a table's entries, is not observable in whether a program compiles.
- An edge missing from a target (`quotedprintable.Writer ⊆ WriteCloser` was) is a refusal that names both types.
