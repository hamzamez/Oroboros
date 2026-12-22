# A type whose objects never change, measured and left for concurrency: 2026-12-22

The plan asked for "a sentence for a type whose objects never change", for hamza. [ADR 0256](../../docs/decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md) had refused such a mark on a type: it is the declarer's word where a wrong one is a wrong answer, and nothing measured asked for it. Since then a pure
call reads objects in six more places, so it was measured again.

**What it would say.** An object is a name and a state, and a pure call is a function of both; of a type whose objects never change it is a function of the name alone, as of a number. What follows is no copy, no rule made early, no fact ended: `Time.Year(t)` after any call is what it was.

**What it would buy**: a compiler that takes 33 of Go's types as such (`time.Time`, `big.Int`, `fs.FileInfo`, `netip.Addr`, `regexp.Regexp`, `constant.Value`, `image.Rectangle` …), without asking whether each is, against the one that does not, over the 102 examples that use the packages they are in:

| | |
|---|---:|
| examples that use such a type | 42 |
| whose IR, code or messages differ | **1**, `tarls`, by its text |

So no mark is added. The measurement is of programs that were accepted, which were written under the rules as they are; a program that met one and was changed is not in it.

**Where it is wanted**: two processes may share what neither can change, and there the question is asked of every type a message carries. It is concurrency's ([ADR 0081](../../docs/decisions/0081-concurrency-is-typed-processes.md)), with its rule and its check, and goes to it.

**An accessor that gives the same object each time** is said already: a `spec` is given the name alone (ADR 0256 item 4).

**Paid and bought**: nothing built; the plan one item shorter.
