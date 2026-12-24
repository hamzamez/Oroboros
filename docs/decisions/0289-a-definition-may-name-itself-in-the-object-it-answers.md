# 0289 — A definition may name itself in the object it answers

Date: 2026-12-24
Status: Accepted (hamza, 2026-12-24, [answered-objects-research](../answered-objects-research.md)), built on Go ([answered](../../gauntlet/results/answered-2026-12-24.md)).

## Context

`Logger.With("job", 7)` asks a handler of `slog`'s for another handler. Under [ADR 0284](0284-an-object-the-host-calls-is-a-record-of-functions.md) a program gives a host a record of functions, and a method could answer only what was the host's already. 45 of the 171 interfaces of Go's library
that a program could implement have a method that answers an interface.

## Decision

1. **A function of a record given to a host may answer a record where its method answers an interface**, of its own kind or of another, by itself, in an `Option` or in a `Result`, and in any arm beside a value of the host's.

2. **A definition that says it answers an interface may name itself inside a function of the record it answers**, or go round with others that do:

   ```oro
   fn handler(before ∈ String) (slog.Handler) {
       record {
           Enabled : fn(ctx, level) { true },
           Handle : fn(ctx, r) { ignore(fmt.Println(before ++ go.text(Record.Message(r)))); 'none },
           WithAttrs : fn(as) { handler(before ++ shown(as)) },
           WithGroup : fn(name) { handler(before ++ go.text(name) ++ ".") }
       }
   }
   ```

   It is no recursion that runs. The definition is a map c : S → F(S), S its parameters' sets and F the interface, and what it means is c's one unfold S → νF; the name stands under a function that only the host calls, which is Coquand's guard. Anywhere else it is refused, as
   [ADR 0014](0014-no-recursion.md) has it.

3. **Such a definition is a function of the program**, and its call is one, inside the record and outside. So its parameters say their sets, each call owes them, and what it is given is kept.

4. **It has no `var` of its own.** What the object holds is what it was made with, and does not change.

5. **What it is made with may be shared**, where the host may run its methods at once (ADR 0267): `slog` does, and Go's walk of a tree does not.

## Why not

- **An object with a `var` of its own.** It is wanted: a file that knows how far it is read (`fs.FS.Open`), a listener's connections. Its cell lives as long as the host has the object, and nobody has said who gives it back, nor what two of its methods run at once may do. Set aside by hamza until that is researched.
- **A word for it**, `object` or `self`. The record is one already, and a definition has a name.
- **Any recursion under a function.** `fn f() { fn() { f() } }` runs only if somebody calls what it answers, and in this language the program may: then it needs a stack and a proof that it ends. The guard is that the *host* calls.
- **The knot refused at compile time.** A `Handle` that logs asks the host to call the object it is in, and may never stop. It is so of every function given to a host; the language proves that each call's own work ends.
- **On the other targets.** The browser takes no object of methods from a program yet, and on windows an object is COM's, after ownership ([ownership-research](../ownership-research.md)).
