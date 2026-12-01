# 0206 — An entry point states its sets

Date: 2026-12-01
Status: Accepted (hamza, [rewrite-research.md](../rewrite-research.md) L4). Not built: with the evaluator.

## Context

An entry point's parameter with no set was typed by its uses, so adding a use could change what a program is, and a parameter with none was refused for its
uses (*cannot determine a type*). An unknown of the evaluator is born with its kind (spec/eval.md §1).

## Decision

Each parameter of a **compiled** entry point states its set. A definition that is no entry point states what it claims, as before: it is a template. A program
only reduced (`oro`) states nothing.

## Why not

- **Inference kept**: a whole pass for 6 of the 104 exports of the corpus and 2 of the book's 358, the book's both meant to be refused.
- **Every definition**: it would take the templates away.

## Consequences

`AscribeParams`, `addressInferred` and the parameter half of `typing.go` go.
