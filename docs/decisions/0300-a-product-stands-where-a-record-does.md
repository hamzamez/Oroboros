# 0300 — A product stands where a record does

Date: 2026-12-26
Status: Accepted (follows [0020](0020-mutable-buffers.md), [0128](0128-a-record-is-built-whole-and-a-host-struct-is-its-layout.md) and [0271](0271-a-constructors-arguments-are-one-product-and-a-modules-set-is-its-definition.md))

## Context

`(A, B)` was an element of a table, the payload of a constructor, the answer of a function, and nothing else. A definition's parameter could not be one, nor a part of another product, nor a map's value: "a product is an ELEMENT type", "is not a type". The reasons were of 2026-09 ([products.md](../spec/products.md) §3): a product
alone had no representation, and one in another needed a layout.

ADR 0128 gave both to records. A record is held as its leaves, in order, at a parameter, in another record, in a table, a map and a message. So each refused program was taken with `record { a ∈ A, b ∈ B }` written for `(A, B)`, and the library's servers, whose questions are a set Q of their user's, took any Q but a pair.

## Decision

**A × B is the record of its two parts, labelled 0 and 1**: Π over a finite index set, whose names are places. It stands wherever a record does: at a parameter, in a product, in a constructor, as a map's value, in a message, at an entry point, whose host sees its leaves in order.

```oro
fn at(p ∈ ((0..9, 0..9), Int)) (Int) { (place, n) = p; (row, col) = place; row * 10 + col + n }

export fn f(n ∈ 0..9) (Int) { at(((n, 1), 100)) }
```

Each part owes its own set, where the product is given and where it is answered. The unit is no factor: 1 × A holds nothing more than A, and a map to the unit is a set of keys, which has its own form when a program asks for one.

## Consequences

- No analysis and no printer changed: they read leaves already.
- (A × B) × C and A × (B × C) have the same leaves and are two sets: a value of one is not given for the other. A host sees no difference.
- A pattern takes one product apart at a time, `(q, n) = m; (a, b) = q`.
- A map answered by an entry point compares its values' sets part by part.

## Why not

- **Flattening the set, `((A, B), C)` as `(A, B, C)`.** They are isomorphic and not equal: `(q, n) = m` would have no q.
- **Leaving it, since a record says more.** A name says more, and a program should give one where it helps. But a definition of any set Q, a fold's state or a server's question, cannot choose what its user writes.
- **Nested patterns, `((a, b), n) = m`, in the same step.** They are sugar for the two bindings, and no program has asked.
