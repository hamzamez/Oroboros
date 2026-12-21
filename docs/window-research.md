# What a host call takes and gives: the claims of ADR 0191, derived for building

2026-11-29. The order's item 1 (hamza: "I agree to the order, start item 1 when the check passes"). ADR 0191 decides
the meaning; this note derives the procedure, the claims' places and the faults, before anything is built.

## 1. The triple a declaration states

A host call is {P} r = f(x̄) {Q} over memory. Its parameters that have memory are tables, maps, cells and host objects;
integers, Booleans, floats and strings have none (a host's string is a value: Go's and Java's are immutable, JavaScript's
is primitive, ours is B\*). Four claims are possible about one argument's memory and one about the result's:

| | formula | spelled |
|---|---|---|
| the call reads x | x ↦{½} v … x ↦{½} v | no mode, and for a call that is not pure `ensure x' == x` |
| the call writes x and gives it back | x ↦ v … x ↦ v′ | `linear` (a table), `inout` (a cell) |
| the call takes x | x ↦ v … emp | `kept`, item 5's |
| the call touches nothing | emp … emp | `pure` |
| the result is new | … r ↦ v | `ensure r ↦ _` |

A pure call's parameters are read by definition (effects.md §1), so nothing is asked of the 752 pure declarations but to
be pure. **The weakest triple** over a declaration that says nothing is: every argument's memory may be written, and the
result may share any of it. That is ADR 0191 item 2, and this note's two defaults.

## 2. A table given to a call that may write it

**D1.** At a call that is not pure, a parameter whose set is a table or a map, with no `linear` and no `ensure x' == x`,
may be written. What may stand there is a buffer, consumed, since nothing says it comes back. A frozen table may not: it
is immutable, and every name that shares it would see the write (ADR 0018). It is `bufferArgs`' rule, whose premise was
"declared a buffer" and is now "not claimed unwritten".

*The claim's reading.* `x' == x` is the diagonal (ADR 0186) of x's contents after and before, the prime ADR 0140's. It
needs no new symbol and no procedure: it is believed, as a host's `ensure` is, and recognized by its shape.

**Where a table meets a parameter that is no table**, `go.Value` or JavaScript's `Any`, the same question stands, and
ADR 0190 item 4 answers it first for `any` (a table is refused there unconverted). Until that is built D1 is asked only
where the parameter's set is a table or a map, and this is the gap it leaves, named.

## 3. A result that may be a window

**D2.** A call that is not pure, given a host object, whose result has a component with memory, answers a **window**
there unless the declaration says `ensure r ↦ _` (r the result, every component of it).

A call given no host object reads the world (`os.ReadFile`, `os.Environ`) and its result shares no argument's memory;
that it may share the host's own hidden state is the same question, and D2 asks it of it too: *given a host object, or
none*. The claim is then written on every impure declaration that answers a table. The count decides whether that is
right (§7): a script read 6 with an object argument; the ones without are to be counted.

**Theorem W.** Let v be a window made by the call o₀ with owners O (its host-object arguments). If every read of v and of
every value that may share its memory happens before the first call after o₀ that may write what O reaches, the program
means what it means with v a copy taken at o₀.

*Proof.* borrow-research's Theorem L with e⁺ the first event that may write v's memory. v's memory is reached from O (the
host answers a part of its object) or is new. Between o₀ and e⁺ no event writes it, so a read finds what the copy
holds. ∎

**What may write what O reaches.** Let the connection graph of a function have its host values as vertices and an edge
between every two values that meet in one impure call, as arguments or as an argument and a result. A call **reaches** v
when one of its arguments, or the object it is a method of, is connected to an owner of v, or when some owner is not
new, or has *escaped*: passed to a call with no result it could be found in again (`log.SetOutput(b)`), stored in a table
or a cell of host values, or received as a parameter. An owner is new when its defining call claims `ensure r ↦ _`, or
is a pure constructor's.

*Why connection and not direction.* A call f(x, y) may store y in x or x in y, and which is the host's. The graph is
undirected, so it can only end a window early.

*Why an owner not new falls back to every impure call.* Another name may hold it, met before the function began.
`NewReaderSize(r, n)` returns r where r is already a Reader, so without the claim b and r are one object, and the edge
between them is there; what is not there is a third name r already had.

**The graph is an over-approximation over a flow-insensitive function body**, so it is computed once, by union-find over
the IR's values (π, joins and loop variables unite with what flows into them).

## 4. The check, on the IR

A(v), what may share v's memory: v; every π, join result and loop variable a member flows into; the result of a call
that is given a member and whose result has memory (`bytes.TrimSpace(v)`); a segment or a rule over a member; a build a
member is stored into as an element. Not: an integer, a Boolean, a float, a string; a copy by a host whose result is
claimed new. **Corrected 2026-12-20** ([unzip](../gauntlet/results/unzip-2026-12-20.md)): nor a handle read out of v, which is a value,
the same in a copy; but a call given it, or what is made of it, may write what v's owners reach. And a use of a π is a use of the value
it names.

**W18.** For every window v, every operation o after v's that may write what v's owners reach, and every member a ∈ A(v):
a is not live after o, and is an argument of o only where o's parameter is claimed unwritten and o is not an owner's
call. No member is a result of the function, is yielded into a loop that contains such an o, is stored where it outlives
v's scope, or is given to a call that keeps it.

Liveness is exact on structured SSA: a member is live after o when an operation that may run after o reads it, by the
regions' order and by the loop's back edge. The refusal names the read, the call that ended the window, and the copy to
write.

## 5. The reducer

A pure term that reads v moves past an effect by β (effects.md §7c), which is the wrong answer `SECON`: the copy
`string_of_bytes(v)` was substituted past the write. §7c's rule, *a term that reads a table through a bound variable is
not substituted into an impure body*, is stated for `v[i]` and for observers. It is owed for **any pure host call given a
bound variable**: `string_of_bytes(v)`, `bytes.TrimSpace(v)`. Whether a binder is a window is the declaration's
knowledge, and the rule is needed only in a program that makes one, so it is asked **only where the program calls a
declaration that answers a window**. Every program of today calls none, and reduces as it does.

## 6. The faults to plant

| | fault | what must be caught |
|---|---|---|
| F1 | D1 off: an unclaimed parameter takes a frozen table | `io.ReadFull` declared plain: a[0] is 97 and not 46 |
| F2 | D2 off: the result an ordinary table | `SECON` |
| F3 | §5 off | the copy moved past the write: `SECON`, in a program written correctly |
| F4 | the loop's back edge ignored | `uniq`: the previous line read after the next `Scan` |
| F5 | connection ignored | `NewWriter(b)`, then a write through it |
| F6 | escape ignored | `log.SetOutput(b)`, then `log.Print` |
| F7 | an owner not new read as new | two names of one Reader through `NewReaderSize` |
| F8 | A(v) without `TrimSpace`'s result | `t = TrimSpace(v)`, `Scan`, then t |

and what must stay: count, `grep` (write the line out), `comm` (two scanners interleaved), `Peek` then read.

## 7. The order of building

1. **The census**, by the compiler and not by a script: the impure declarations of every target that take a table with
   no mode, and those that answer memory, with and without an object argument; and the pure ones that answer memory and
   are given a host object, each read for whether its answer is the object's (a window hidden by `pure`).
2. **The syntax**: `x ↦ _` in a host's `ensure`, and `x' == x`; the specs (effects.md, target-files, j.md), the inventory.
3. **D1**, its claims, F1.
4. **D2 with W18 at its coarsest** (every impure call ends a window), §5, F2–F4, F8; `bufio` and `bytes`' window functions
   declared.
5. **The graph**, F5–F7, the constructors' claims; `grep`, `comm`.
6. The book (chapters 15 and 18).

Each is its own check and commit. 4 is sound alone, and 5 accepts more.

## 8. What the census may change

If D1 or D2 asks for claims on hundreds of declarations, the default has the wrong grain, and the finding comes back to
hamza before anything is built on it.

## 9. The census (2026-11-29, by the compiler's own loaded targets)

Distinct declarations, derived variants folded into theirs. The Win32 C calls are not in it: they are declared by
prototype and the census did not read them.

| | Go | JavaScript | JVM |
|---|---|---|---|
| **D1**, not pure, a table given with no mode | 88 | 5 | 1 |
| **D2**, not pure, an object given, a table answered | 20 | 0 | 0 |
| not pure, no object given, a table answered | 8 | 2 | 2 |
| pure, an object given, a table answered | 32 | 0 | 0 |

ADR 0191 and the discussion rested on 12 for D1 and 6 for D2, a text script's, which read neither a result inside a
`result.Result` nor a declaration whose header spans lines. **The decision was taken on wrong figures, so it goes back to
hamza** (§8), with what the algebra makes of the right ones.

**D1's 88 are not 88 claims.** Three laws take most of them:
- **A law is inherited along a view.** 28 are `Write`, `WriteAt` and `WriteAll`, and `axiom X ⊆ io.Writer` already says X's
  method is io.Writer's. The claim is io.Writer's, where Go states it ("Write must not modify the slice data, even
  temporarily"), and the axiom's check carries it.
- **A variadic's list is the call's own.** 19 are `fmt`'s and `log`'s: the list is gathered at the call, so writing it
  writes nothing the program has. Only a spread passes a table of the program's.
- **C's `const T*` is the claim**, stated by the prototype and checked against it, so Win32's need nothing written.

41 are left on Go, 5 on JavaScript and 1 on the JVM, each read against its host's source.

**D2's 20 and the 8 given no object** are read one by one in any case, since each is a claim about the host's memory. By
their documentation I expect all but `csv.Reader.Read` (its record reused under `ReuseRecord`) to be new.

**The 32 pure ones** are 20 of `regexp`'s, 6 of `time`'s, 3 of `bytes`', 2 of the encodings' and `url`'s, over objects that do not change after they are
made. `Regexp.SubexpNames` answers the object's own slice, which is sound for that reason and no other, so the reading
is *is the object immutable*, and not *is the result new*.

## 10. As built (2026-11-29)

§3's graph was not built then: an owner the function has alone was reached by name only ([window](../gauntlet/results/window-2026-11-29.md)).
**Built 2026-12-21** ([conngraph](../gauntlet/results/conngraph-2026-12-21.md)): the objects a call is given and its answers are one
component, an argument given back whole (`x' ↦ _`) and an answer claimed new excepted, and a window ends at a call touching its owners'
component, or at every call where a member came from outside. Faults F5 and F6 are one, *handed to a parameter that is
no receiver*. Step 4 and 5 were one check. A printer keeps the IR's order of a window's reads (`ir/plan`, 2026-12-20). The read claim is `x' == x`, and `x' ↦ _` is the second one a call given a window
needs, that it keeps no part of it, which §1's table did not have.
