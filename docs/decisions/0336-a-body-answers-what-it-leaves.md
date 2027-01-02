# 0336 — A body compiled once answers what it leaves in a place it is lent

Date: 2027-01-02
Status: Accepted. Built for numbers, texts, variants, tables and records of them ([lentonce](../../gauntlet/results/lentonce-2027-01-02.md)); a map is in [not-built.md](not-built.md).

## Context

A definition's body is compiled once in a large program ([0325](0325-one-way-of-sharing-a-body.md)), but not where the definition is lent a place: `fn put(s ∈ State inout, x ∈ Int) () { s.at := s.at + x }` was written out at each call. The worker that wrote the class-file printer threw its first version away for this: twelve calls of helpers lent one state were 5,393 statements, and it was written again as functions from tables to tables.

## Decision

`x ∈ T inout` means T → T × R, for a call as for an export ([0335](0335-an-export-answers-its-places.md)). So a body lent a place is a function of what the place holds, and answers what is left in it, then its own answer; the call writes the first back. What is left owes the place's set in the body, once, and each call may use that it is so. **A table is given and answered as the same storage**, first of what a body is given and first of what it answers.

## Why not

- **The place's address.** Two targets have none, and what is read through an address is known to no analysis. Two values in and two out is what the host's compiler makes of it at least as well.
- **A table given as one that is read, and answered as a new one.** What is read may be included in what its reader takes: a table of 0..9 is read by who takes one of 0..1000. What is written is one storage under two names, so its elements are of one set on both sides of the call, and as given and as left; taken for the other, a caller that held bytes had words written in it. So the header says which of its tables are lent, and the pass that finds what a body is given joins the two. It is the convention the IR had for a host's function that is lent buffers, and every rule that followed those follows these.
- **Refusing a program that lends what it also gives to be read.** The call is written out instead, as before.
