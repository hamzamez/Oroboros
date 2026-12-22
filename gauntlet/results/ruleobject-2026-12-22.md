# What a rule and a call's function read, they read where they are written: 2026-12-22

The plan's item 1, every reader of `pure` asked whether it means "does nothing" or "always the same". **Three wrong answers, in main too**. The first:

    l = mk(3)
    t = array { size(l) + k : k ∈ 0..3 }
    push(l)
    t[0]                                    // 4, where the table was written with 3

## The cause

A rule is staged where its table is read, as often as it is read. That is right of a term whose value never changes. [ruleeffect](ruleeffect-2026-12-22.md) took out the terms that do something, and left `size(l)`, which does nothing and answers of the list as it is
where the call stands ([ADR 0256](../../docs/decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md)). The walk that asks what a function does (`eval/purity.go`) says now whether it asks an object, and such a rule is made where it is written.
A `var` or a map read by a rule is kept as it was (`ruleOf`), and a buffer's read after a store is refused; an object can be neither kept nor followed.

Wrong the same way: the rule through a definition, read in a loop that changes the object, and out of the definition that made it.

## Two more: a call moved past a store to what its function reads

    i = strings.IndexFunc("0123456789", fn(c) { c - 48 >= b[0] })     // b[0] is 3
    b[0] := 5
    i                                                                 // 5, where 3 was asked

A printer writes a pure call where its answer is used, past no store to what the call reads, and asked that of what the call is *given*. A function it is given reads too. The rule for what a call **does** has read its function since
[ADR 0143](../../docs/decisions/0143-a-callback-during-the-call-is-a-region-and-its-markers-are-the-hosts-promises.md) (`CallEffect`, the latent effect), and the rule for what it **reads** had not (`ir/plan`, `Inlinable`). Wrong of a buffer, of a map's count and of a host's object, on the three printers of expressions;
LLVM's moves nothing. This one is no reader of "always the same": it was found by asking them.

## The other readers

There are about 60, in 30 files, all read. Those of "does nothing" (what is dropped when unread, what may stand in a claim, what traps, what writes a table) are right of an object. Those of "always the same" (congruence, the printers' moves, the epochs, the laws, the prover's names) ask whether an argument is an object.
Twenty-four small programs asked both kinds, an object, a buffer, a map or a cell read before a change and after. The 586 pure calls of no argument were listed, and those that are no plain constant read: none reads what a declared call changes.

**The book's finding 345** is no fault of these: `refill(b, …)` does not say `b' ↦ _`, so its shelf may be kept anywhere, for the whole function. With the sentence the program is accepted. That what is given away on a last line is anyone's from the first is known ([madealike](madealike-2026-12-22.md)) and not built.

## Witnesses

`TestARuleReadsAnObjectWhereItIsWritten`, six shapes run on Go; `PlantRuleReadsObjectLate` makes each of the six wrong. `TestACallReadsWhatItsFunctionReads`, three; `PlantLatentReadMoves` makes each wrong.

## Paid and bought

- **Bought**: three wrong answers. **Compiler**: about 40 lines. **Language**: none, ADR 0256 said it.
- **Emitted text**: one of the corpus' 961, `examples/text/mixed` on Go. Its two tables are made once, before its loops, where each was worked out again at every read, for each character of the text. On 72,053 lines of output, the same, 590 ms became 265 (three runs each, serial).
- **Run time elsewhere**: such a table is allocated, where a rule read once was not. No other program of the corpus has one.
- **Owed**: a rule that only compares strings is made too, `go.==` taking `Any`, which an object is. Safe, and more than is needed: what is asked is the declared set of the parameter and not the sort of what it is given.
- **Not built**: leaving the rule as it is where nothing changes the object before the last read, which staging cannot see ahead; and a type whose objects never change, which would need no table.
