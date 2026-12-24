# 0284 — An object the host calls is a record of functions, each owing its method's header

Date: 2026-12-24
Status: Accepted (hamza, 2026-12-24, [methods-research](../methods-research.md)), built on Go ([objects](../../gauntlet/results/objects-2026-12-24.md)). How it is built is this decision's, and is not the research's §6.

## Context

`io.Copy(w, r)` takes a `Writer` and calls its `Write`. A program could give it Go's own values and none of its own. [methods-research](../methods-research.md) §8 decided what is written: a record of functions over what is in scope, each owing the header the target declares for calling that method.

## Decision

1. **A record of functions given where an interface is taken is an object of it**, with the interface's methods, all of them and no other:

   ```oro
   var age := array { 31, 42, 17, 26 }
   sort.Sort(record {
       Len : fn() { len(age) },
       Less : fn(i, j) { age[i] < age[j] },
       Swap : fn(i, j) { t = age[i]; age[i] := age[j]; age[j] := t }
   })
   ```

2. **The target's file says which interfaces may be**, `repr Interface record { Len, Less, Swap }`, a line written by who has read what the host asks of one who implements it.
3. **F at a record is another operation, F ∘ (1 × mk × 1)**, which takes the functions themselves where F takes the object. The loader derives it from F's declaration and the methods' headers. So nothing is new in the call: it is a host's function given functions, and all that is known of those holds of these, the cells and tables they
   write, their answers, their order. In Go mk is what a programmer writes, a type whose fields are what the functions read, the cells they write among them, and whose methods are their text.
4. **A method's header, read from the other side, is its function's claim**: its parameters' sets and its `where` are given, its results' sets and its `ensure` are owed, and `pure` is owed too.
5. **When the methods run is said where the object is given**, by the words a function has: `ensure w' ↦ _` gives it back at the return, and without it the object is kept; `w ∈ Writer ordered` says its methods are called one after another on the caller's thread. Unsaid, their calls may overlap, and they hold only what may be shared (ADR 0267).
6. **What a header says of the object itself is said by the method that answers it.** `Len … ensure n == places(self)` makes places(self) what the record's own `Len` answers, so `where i < places(self)` tells `Less` that i < Len(). That stays true while nobody changes what `Len` answers, so a method that leaves it alone says so,
   `ensure places(self') == places(self)`, and owes it. In a heap, `Push` and `Pop` do not say it, and `Less` and `Swap` do.
7. **The functions of one call are one loop**: the host may call any of them next, so a table or a cell that one writes is read by the others as all their stores leave it.
8. **What holds a function that is called in order is called in order too.** `bufio.NewWriter(w ∈ Writer ordered)` keeps w and calls it on the thread of whoever calls the writer it answers. That writer, or anything made of it, is refused where a host takes an interface with no `ordered`, `Cmd.SetStdout`, which writes from a thread of its own: the cell w writes has no lock. Given to that function itself, the record's cells are behind one.

## Why not

- **An object made before the call**, by a constructor that is a host operation of its own: the draft of this decision, and built first. What a function writes is read back when the call it was given to is over; the constructor is over before `Fprintf` begins, and the count was read as 0.
- **A struct that holds the functions, with methods that call them**, for every object: built first, and one text for all. `sort.Sort` took 1.28 times what a type written by hand takes, and a `Writer` over a counter 1.46, with three allocations for one ([objects](../../gauntlet/results/objects-2026-12-24.md)). It is what a *kept* object is still, for the next reason.
- **The methods' own text for a kept object too**: `flag.PrintDefaults` makes a zero value of the object's type and asks its `String`, which would answer from the program's own cell, or from no table at all. A kept object's methods answer their zeros where it holds none, so a zero `flag.Value` says "", and Go prints the default as it should.
- **`ordered` on the interface**: `io`'s documentation says a client is not to assume a `Writer` may be called by two at once. That binds who calls, and `exec.Cmd` gives Stdout and Stderr to two goroutines. It is each function's to say.
- **`i < Len()` assumed and nothing owed**: a `Swap` that shortens the table makes it false at the next `Less`, and all that is read by it with it.
- **`Less` declared `pure`**: Go's documentation does not ask it, and a `Less` that counts its calls is a program people write.

## Consequences

- A claim may name a result that is a variant, `ensure r == 'ok(()) ⇒ n == len(p)`, as `io.Writer`'s own rule does, in a definition's header and in a host's.
- Not built: another target than Go; a method that answers an object (`slog.Handler`'s `WithAttrs`), proposed in [answered-objects-research](../answered-objects-research.md); a kept object that writes a table; a header that is generic or variadic.
