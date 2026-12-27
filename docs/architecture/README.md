# How Oroboros works

Written 2026-12-27, from the code at `898c3067e`. Three documents, to be read in this order:

1. this page: the whole in one picture, and where each part lives;
2. [compiler.md](compiler.md): one program followed from its text to Go, JavaScript and Windows code;
3. [check.md](check.md): what `go run ./cmd/check` does, step by step, what it reuses, and where its time goes.

They describe what is built. Why it was built that way is in the [decisions](../decisions/README.md), and the exact rules are in the
[specifications](../spec/).

## The whole in one picture

```
  program.oro      lib/          targets/go, browser, windows …
      │             │                    │
      │             │                    │  what the host offers, as data:
      ▼             ▼                    ▼  each function's header and how it is written
 ┌─────────────────────────┐    ┌─────────────────┐
 │ core/   read the text,  │◄───┤ emit/  load the │
 │ find what names mean    │    │ target          │
 └───────────┬─────────────┘    └────────┬────────┘
             │ definitions as terms      │
             ▼                           │
 ┌─────────────────────────┐             │
 │ eval/   run what is     │◄────────────┤
 │ known now, write down   │             │
 │ the rest                │             │
 └───────────┬─────────────┘             │
             │ IR, stage A: what the     │
             │ program does, and what    │
             │ it claims                 │
             ▼                           │
 ┌─────────────────────────┐             │
 │ ir/   1. prove or refuse│◄────────────┤
 │       2. choose how each│             │
 │          value is held  │◄──► presburger/  answers questions
 │          and freed      │             │    about whole numbers
 └───────────┬─────────────┘             │
             │ IR, stage P: ready        │
             │ to print, and verified    │
             ▼                           │
 ┌─────────────────────────┐             │
 │ ir/golang  ir/js        │◄────────────┘
 │ ir/java    ir/llvm      │
 └───────────┬─────────────┘
             ▼
   Go / JavaScript / Java / LLVM text ──► the host's own tools (go, clang …)
```

Three ideas explain most of it.

**The compiler runs your program as far as it can.** What is known while compiling is computed and disappears: functions passed to functions,
records, modules, constants. What depends on the input is written down as simple code. So the output has no closures and no wrappers left in it.

**Proving and choosing are separate.** First the compiler decides whether the program is right: each index inside its table, each number inside
its range, each promise kept. Only then does it choose how to hold each value. A choice can make a program faster and can never change what it
answers, or whether it is accepted.

**A target is data.** No Go code in the compiler says what `strings.Compare` is. A file under `targets/` says it.

## Where each part lives

Lines of Go, tests apart, comments included:

| folder | lines | what it does |
|---|---:|---|
| [`core/`](../../core/) | 26,700 | reads the language, resolves names and modules, turns the text into terms |
| [`emit/`](../../emit/) | 20,700 | loads a target and checks its declarations (the name is from the old compiler: it emits nothing now) |
| [`eval/`](../../eval/) | 26,400 | the evaluator: computes what is known, writes the IR for the rest, records every claim |
| [`ir/`](../../ir/) | 80,000 | the IR, the proofs, the choice of representations, memory, the verifier |
| [`presburger/`](../../presburger/) | 3,600 | decides questions about whole numbers |
| `ir/golang` `ir/js` `ir/java` `ir/llvm` `ir/plan` | 11,700 | the four printers, and what they share |
| [`ir/judge/`](../../ir/judge/) | 1,900 | reads the finished IR and believes nothing that made it |
| [`targets/`](../../targets/), [`lib/`](../../lib/) | | the hosts as data, and the library, in Oroboros itself |
| [`cmd/oro/`](../../cmd/oro/), `cmd/gen`, `cmd/build` | 2,100 | the command, and what `gen` and `build` do |
| [`cmd/check/`](../../cmd/check/) | 9,000 | the check |

`ir/` is by far the largest. Proving is most of what this compiler does.

## What is about to change

- **What the check runs before a merge.** Decided on 2026-12-27, and being built ([check.md](check.md#8-what-is-wrong-with-it)).
- **One evaluator.** An experiment, begun on 2026-12-28: the evaluator would also find the ranges, ask the proofs and choose the representations, and write IR that is ready to print. It is in a folder of its own, and may end in nothing.
