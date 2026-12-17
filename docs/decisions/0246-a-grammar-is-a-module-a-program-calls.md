# 0246 — A grammar is a module a program calls, and J's syntax stays J's

Date: 2026-12-17
Status: Accepted (hamza, 2026-12-17: "yes, library first, no user syntax, go ahead with the plan"). Research:
[tower-research.md](../tower-research.md). Nothing built yet.

## Context

hamza asked for the direction of Shen, META II and OMeta/Ohm: a language written in layers, each lowered to the next, expressed
in a built-in compiler-compiler, and grammars as "modules that we can call". tower-research.md read Shen 43's kernel (four
languages, each compiled into the one below by a program in the one above) and set out the algebra: a layer a signature, a
lowering a homomorphism given by its delta, printing an algebra into strings and a grammar its inverse, a semantics a fold, a
fold over a term's postorder one loop with a stack, and the compiler-compiler the specializer staging already is (Futamura's
first projection). Two questions were hamza's: what the compiler-compiler serves first, and whether a grammar may extend J.

A third was withdrawn before it was asked: recursion at the static level. A grammar's recursion is by name, compiled as a call by
rule and never walked while compiling (Shen's `non-terminalcode` does the same), and a rule's right-hand side is a finite term,
folded by a static loop (ADR 0217) or built by combinators applied to their parts. ADR 0014 stands at both levels.

## Decision

1. **The compiler-compiler is a library first.** A grammar is a static value in a module a program calls on text,
   `lib/grammar`; its semantics are algebras kept apart from it (Ohm's separation), and staging compiles the pair into a
   parsing loop over a table, the semantics folded over the parse's postorder. It is measured against hand-written parsers of
   the same input. The compiler's own layers (the IR's text, J's reader, the passes as deltas) come after, each replacing Go that
   exists, held to the check's byte-identical output and refusal texts.
2. **No user syntax.** A grammar reads text a program gives it; it never extends or changes J, which stays the one surface (ADR
   0068), with no user macros (binding-surface §7.3).

## Why not

- **The compiler's own layers first** (J's reader as a grammar): the largest step and the one with the least to measure it by
  until a grammar library has been measured on a program; a library is what a program can ask for and the check can judge.
- **User syntax, a grammar that becomes part of J** (Racket's `#lang`, Shen's macros, OMeta's grammar-defined languages): every
  program could be a dialect, which the readability research argued against for people and for models (syntax-research.md), and
  every tool reading J (the book's checker, the highlighter, `jshow`) would read a language it cannot know.
- **A grammar formalism with semantic actions inside it** (META II's outputs, Shen-YACC's `:=`, OMeta's): one grammar then serves
  one meaning; apart, a grammar is the signature and each semantics a homomorphism out of it, as ADR 0050 has the language's own.
- **Prolog or search as the rule formalism** (Shen's type checker): ADR 0049's rejected alternative. Rules as data that the
  compiler runs are Datalog, decided, if a step asks for them.
- **Recursion at the static level** to write the grammar compiler (closures-direction §8's rule): not needed, by the Context's
  argument; it returns only if the first grammar written in J shows otherwise, named there.

## Consequences

- The first step is a grammar written in J with what fails named before anything is built (the plan, set 2026-12-17).
- A grammar's parse at run time is a loop with an explicit stack, first-order tables and loops; no recursion and no closure
  reaches the program.
- The algebra of tower-research §3 is the frame for the compiler's later layers; each is a decision of its own when its step
  comes.
