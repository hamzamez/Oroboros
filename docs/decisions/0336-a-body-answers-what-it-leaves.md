# 0336 — A body compiled once answers what it leaves in a place it is lent

Date: 2027-01-02
Status: Accepted. **Built for numbers, texts and variants of them** ([lentonce](../../gauntlet/results/lentonce-2027-01-02.md)); for a table and a map it is in [not-built.md](not-built.md).

## Context

A definition's body is compiled once in a large program ([0325](0325-one-way-of-sharing-a-body.md)), but not where the definition is lent a place: `fn put(s ∈ State inout, x ∈ Int) () { s.at := s.at + x }` was written out at each call. The worker that wrote the class-file printer threw its first version away for this: twelve calls of helpers lent one state were 5,393 statements, and it was written again as functions from tables to tables.

## Decision

`x ∈ T inout` means T → T × R, for a call as for an export ([0335](0335-an-export-answers-its-places.md)). So a body lent a place is a function of what the place holds, and answers what is left in it, then its own answer; the call writes the first back. What is left owes the place's set in the body, once, and each call may use that it is so.

## Why not

- **The place's address.** Two targets have none, and what is read through an address is known to no analysis. Two values in and two out is what the host's compiler makes of it at least as well.
- **A table the same way, now.** A table is answered by the storage it was given in, so the two must be held alike, element for element, where a table given to be read need only be included in what its reader takes. The pass that finds what a body is given takes a buffer for a table to be read. It has to keep the two apart first.
