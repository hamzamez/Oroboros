# The wrong answers, and what let each through

Every program that compiled and answered wrongly, every false claim that was proven, and the correct programs refused that were found beside them, since 2026-11-16. **One found goes ahead of the plan** (assessment-2026-11-16 §3.4). It was kept in CLAUDE.md until
2026-12-13 and is brought here as it stood; a new one is added at the end with its result, and with its cause, since the causes are few:

| what was lost | among them |
|---|---|
| **where a fact holds**: said of every index, of every name, or past the sets it was proven in | the spec past its sets, two elements of a rule, the invariant of what is made later, a choice's range (2026-12-13); a loop, a table and an assumption of the arm not taken (2026-12-14); a product of a bound variable, said of every value of it, and a definition of a reading that failed (2026-12-15); what is known of a value, left on another the statement came to compute (2026-12-20, 2026-12-22); a buffer's old length (2026-12-09); a lemma with no end (2026-12-12) |
| **how a value is held**, decided in one place and read in another | the operation in a conditional's arm, the row of a table of tables (2026-12-12); `m / 2^32` (2026-12-13); a variant's unselected table slot as null at a non-null parameter (2026-12-16) |
| **who owns a storage** | the table of words freed while another held them (2026-12-12); a storage written again while an answer, a message, a kept function or a segment has it (2026-12-25) |
| **a claim**, owed and asked of no one | a variant's payload (2026-12-12), an arm's own (2026-12-13), an export's own under `-checked` (2026-12-15) and without it (2026-12-22), a body's own where a claim applies it (2026-12-22), a λ's set, a table's elements (2026-11-25); eleven found by numbering the claims, and a claim whose number has no end is now a fault the compiler tells (2026-12-25); an end in the header of a function that is given, dropped before it had a number (2026-12-26) |
| **whose name it is** | a tag taken by a variable, a file beside the program read as the target's (2026-12-12) |

They are the reason for the plan set on 2026-12-13: what is known is to be carried, and not worked out again.

---

- **80/81, a false claim accepted** done ([claims](../gauntlet/results/claims-2026-11-16.md)).
- **93, `-checked` not trapping** done ([checked](../gauntlet/results/checked-2026-11-18.md)): wider than
JavaScript (an unproven `<<` unchecked on Go and the JVM too); under `-checked` every operation is
proven, trapped or closed on the word (Lemma C), or the program is refused.
- **the JVM's `os.ReadAt` reporting a missing file as `other`** done, found by `cmp`
([cmpprog](../gauntlet/results/cmpprog-2026-11-19.md)): it reads through `FileChannel`, whose `open`
throws `java.nio.file`'s exceptions, as the kinds read.
- **windows' `print_int` printing the low 20 digits of a value above the words** fail-stop
([print](../gauntlet/results/print-2026-11-19.md)): 25! printed 10043330985984000000; the body's 20-digit
field now stops the program with its reason; total on ℤ since U₆₄ ↪ ℤ (2026-12-04).
- **a λ bound to a name writing a cell** refused
([callbacks-derivation](../gauntlet/results/callbacks-derivation-2026-11-20.md)):
`add = fn(x) { n := n + x }; add(1); add(2)` printed n as 0, and `get = fn() { n }` a stale value;
the state translation's let kept a λ argument for β without local.md §3's check.
- **JavaScript printing a constant between its word and `int64` rounded** done
([intconst](../gauntlet/results/intconst-2026-11-22.md), ADR 0156): `io.print_int(4611686018427387904)`
printed 4611686018427388000; a constant outside S is supply, held exactly where a call or the
result reads it.
- **JavaScript's literal table past its word read rounded** refused
([hostconst](../gauntlet/results/hostconst-2026-11-23.md)): `[9223372036854775807, …]` was Numbers.
- **a binder of a language name capturing its construct** refused
([nobinder](../gauntlet/results/nobinder-2026-11-23.md)): `fn(`if`) { if c { 1 } else { 2 } }(fn(x, a, b) { 7 })`
compiled to `return 7` whatever c was.
- **a kept definition read as the target's operation** fixed
([sigma](../gauntlet/results/sigma-2026-11-23.md)): `fn lt(a, b) { a > b }` kept on windows was read as
`<`, and a table read it guarded compiled and read past the table's end.
- **a definition captured by
a representation operator** fixed ([apart](../gauntlet/results/apart-2026-11-23.md), ADR 0161):
`fn big_of(x) { x + 1 }` then `decimal(big_of(5))` printed 5 on Go, and a kept `big_mod` crashed windows' limb pass.
- **a tag inside a tag's pattern read as a binder** refused ([patterns](../gauntlet/results/patterns-2026-11-23.md), ADR 0162):
`'full('a)` matched `'full('b)`.
- **a dropped argument taking its marks** fixed ([tableset](../gauntlet/results/tableset-2026-11-25.md)):
`fn g(x ∈ 0..15) { 0 }` accepted g(20), and `array { 0 : k ∈ 0..15 }` read at 20 compiled to 0.
- **a table's element set unowed at a call** fixed ([elemclaim](../gauntlet/results/elemclaim-2026-11-25.md), ADR
0170): `fn g(t ∈ Array(0..9))` accepted `g(array { 3, 10 })`.
- **an unread call whose λ writes a cell
dropped** fixed ([over](../gauntlet/results/over-2026-11-25.md), the book's finding 139): `same =
slices.EqualFunc(a, b, fn(x, y) { k := k + 1; x == y })`, `same` unread, printed k as 0 on Go and
JavaScript's `every` likewise, since callbacks-written; a λ's latent effect is its call's.
- **Go's checked product** fixed ([templates](../gauntlet/results/templates-2026-11-26.md)): (−1)·(−2⁶³)
under `-checked` printed −2⁶³, the template's `t/a != b` blind at Go's −2⁶³ / −1.
- **a definition's false
claim on a rounding accepted** fixed ([numberclaim](../gauntlet/results/numberclaim-2026-11-29.md)): `fn tax(cents ∈ 0..10^12)
(0..5) { round(Int, cents * 0.08) }` printed 800000000, the claim decided before the numbers are integers, where a
rounding had no rule and its fact was the unset [0, 0].
- **the decision
reading `a ∧ (c ∨ y)` failing as ¬a** fixed (ADR 0183, [disjuncts](../gauntlet/results/disjuncts-2026-11-27.md)):
`m > 0 && (x < 10 || x > 20) -> …; m == 1 -> { t[0] := 1000 }` printed 232 on windows and −24 on
the JVM; an arm's value is its yield, a condition the join of its disjuncts (the zone's
differences among them), the enclosing lossy conditions applied again (Granger), and a proven
invariant assumed at its loop's head, so the 12 programs that leaned on the misreading (`repair`,
Go's `os/wc`) are proven by their stated invariants.
- **a write through a mode lost**
refused ([modes](../gauntlet/results/modes-2026-11-29.md)): `both(n, n)` on two `inout` parameters kept one write, a definition
with a mode bound or handed on wrote to a copy, a λ writing a cell at a call that lends a place was dropped; a mode is
read at a call, by the name of what is called, and what a call is lent it owns.
- **a map keyed by strings** refused, then built (mapstrings-2026-11-30)
([mapkey](../gauntlet/results/mapkey-2026-11-29.md)): JavaScript's `{}` answered for `toString`; `MapKeyOK` had said so and
nothing called it.
- **a variant read as another**
refused (ADR 0196, [tagset](../gauntlet/results/tagset-2026-11-29.md)): a tag was its place, so `f('x(5))` of a program's own
`'y ∪ 'x(Int)` at `f(o ∈ Option(Int))` printed 7, since variants were built.
- **a double of an integer a BigInt on JavaScript** fixed
([pastword](../gauntlet/results/pastword-2026-11-29.md)): `js.fint`'s set passed the word by a point, so 1 ÷ 1 == 1 was false.
- **a read printed after the store that follows it** fixed ([readorder](../gauntlet/results/readorder-2026-11-30.md)): on
JavaScript `x = t[0] + t[1]; t[0] := t[1]; t[1] := x` read `t[0]` after its store.
- **a map's length read after the inserts
that follow it** fixed (the same), on every target: W7 exempted every `len`, true of a table's.
- **a premise assumed and never owed** refused (ADR 0197,
[setclaims](../gauntlet/results/setclaims-2026-11-30.md)): a parameter in the whole word, a lent buffer's and a map's set, unchecked
at the call, made an `ensure` a false fact, and a read past a table's end compiled.
- **a length taken from one
arm where the other's is unknown** fixed (the same): `if c { a } else { strings.Fields(s) }` had `len(a)`.
- **a record reading its
next version's field** fixed ([openapart](../gauntlet/results/openapart-2026-12-01.md), found asking where else the law a random program broke was not kept): a rule opened a binder by its hint where its body
mentioned that name, and a block's `p.y` was the new `p.x` squared, since records were built.
- **two facts'
constants added and wrapped** fixed ([exactcomb](../gauntlet/results/exactcomb-2026-12-01.md)): `t[k]` at a window message's answer compiled,
`k <= 2^63-1` beside `-32 <= 0` read as `k <= -2^63+31`.
- **a C struct's
field claimed by nothing** fixed ([structleaf](../gauntlet/results/structleaf-2026-12-01.md)): 2^32 + 1 at a POINT's LONG was 1, since structs
were built.
- **what a value's own call wrote in a record lost** fixed ([putorder](../gauntlet/results/putorder-2026-12-01.md)): `s.a := bump(s)` put
the old `s.b` back, `s.a, s.b := 1, 2` left `s.a`, `i, b[i] := 2, 8` wrote `b[2]`, on every target, since records and concurrent writes were built.
- **a table of products' elements owed at no call**
refused ([prodelems](../gauntlet/results/prodelems-2026-12-01.md)): `f(t ∈ Array((0..9, 0..9))) (r ∈ 0..9)` of a table of others was believed in 0..9, and a
read past a table's end compiled.
- **an address made by a program** refused
([noaddress](../gauntlet/results/noaddress-2026-12-01.md)): `str.at(1234567)` was a String, `HeapFree` twice of a block corrupted the heap, a
window procedure read memory at its `lParam`, since the LLVM layer; the set `ptr` is abstract outside a target's own layers (ADR 0084 item 3).
- **a claim on what a body does not read, past the word** refused ([tails](../gauntlet/results/tails-2026-12-01.md), finding 224): `f(n ∈ 0..2^64-1)
ensure r <= n`, n unread, owed nothing of x ∈ -5..5, and `t[x]` after `f(x)` compiled, since 11-16; a parameter only an invariant or a ∀ read owed nothing either.
- **an effect at a loop's exit dropped** fixed ([effects](../gauntlet/results/effects-2026-12-01.md), finding 227): `{ o := 2; ignore(io.print_int(n)); () }` at an exit printed
nothing where o alone is read after.
- **both arms of a tuple pattern's conditional written** fixed (the same, 229): `(a, b) = if c { o := 2; (7, 2) } else { (1, 2) }` wrote o whatever c was,
on every target, since cells.
- **a call of a function not yet known dropped** fixed ([latent](../gauntlet/results/latent-2026-12-01.md), finding 235): `rep(fn(w) { ignore(io.print_int(w)) })` printed nothing,
since effects.
- **a definition's local read for a cell** fixed (the same, 234): a definition applied to a λ that reads a cell of one of its locals' name.
- **an operation in a conditional's arm printed by its default form** fixed ([exprform](../gauntlet/results/exprform-2026-12-12.md)):
on JavaScript `x = if a > b { a & b } else { 7 }; x + b` at (2^32 − 1, 2^32 − 2) answered 2^32 less, the chosen form read where a statement is
printed and not where an expression is, since 2026-10-27; a product fused under `mod 2^32` likewise rounded.
- **a variant's payload's set owed at no call** refused (ADR 0227, [sumclaims](../gauntlet/results/sumclaims-2026-12-12.md)): `t[g(result.'ok(n))]` at
g(r ∈ result.Result(0..3, Int)) read past t's end, an `Option` alone owed.
- **a tag taken by a variable of its name** fixed (the same): `fn pick(blue ∈ C) (C)
{ 'blue }` gave back its argument, since the surface had tags.
- **a row of a table of tables read at another width than it was stored** fixed ([nested](../gauntlet/results/nested-2026-12-12.md)): on windows
`t = alloc(array { array { b[3 * r + c] : c ∈ 0..2 } : r ∈ 0..2 })` of bytes was read eight bytes a cell, since a rule's table was a value; the verifier checks it now.
Random terms of ADR 0082's operations with an exact oracle since ([randombits](../gauntlet/results/randombits-2026-12-12.md)): 2,516 terms on JavaScript, 1,008 on Go and windows, no wrong answer; a Go program that did not build and four refusals fixed.
- **a file beside a program read as the target's own module** fixed ([ownlib](../gauntlet/results/ownlib-2026-12-12.md)): beside an `eq.oro` two tables that differ were `==` on windows, and on
Go past the word, since a realization could be a library's term (2026-11-27).
- **a table's words freed while another table held them** fixed ([ownfill](../gauntlet/results/ownfill-2026-12-12.md)): on windows `if c { alloc(array { t[3 - i] : i ∈ 0..3 }) } else { v }`, v a table of
words written, freed t's words at its death, since 2026-12-07; every way into a table is read now, and random tables of words run against Go.
- **a quotient by 2^32 of a word below 2^31 its dividend** fixed ([guards](../gauntlet/results/guards-2026-12-13.md)): on JavaScript `m / 2^32` was `m >> 32`, which is m, a shift's count read modulo 32, since 2026-09.
- **a map literal's run-time key its name** fixed (the same): on JavaScript `map { n : 20 }` was `{v0: 20}`, read nowhere, since 2026-09-25.
- **a spec's equation believed past its sets** fixed ([sieve](../gauntlet/results/sieve-2026-12-13.md)): `many(n, k) = many(n - k, k) + 1` at k = 0 proved `10 / k`
never divides by zero, since 2026-12-12.
- **an arm's claim lost** fixed (the same): `if c { assert x >= 0; x } else { assert x > 5; x }` was one arm, the second's claim owed by nobody, since 2026-12-05.
- **two elements of a rule's table equal** fixed ([rules](../gauntlet/results/rules-2026-12-13.md)): `h = alloc(array { if a[i] > 5 { 1 } else { 0 } : … }); assert h[0] == h[1]` was proven, since 2026-12-01.
- **a loop's invariant of what is made after it** fixed (the same), found by false claims drawn at random: a 5 and a 7 proven equal.
- **what a loop in the arm not taken ended with, believed** fixed ([reached](../gauntlet/results/reached-2026-12-14.md)): `t = if q > 5 { … loop … invariant i < q … } else { … }; assert t[0] < 0 || q > 0` was accepted of a q in 0..9, and the division by it, since 2026-12-01; found by running what the fits of the
integers' library were proven from.
- **an assumption known outside its arm** fixed ([holds](../gauntlet/results/holds-2026-12-14.md)), **a wrong answer with no false claim**: `y = if p / 2 >= 500 { 1 } else { loop … invariant p / 2 < 500 … }; p * p * 4 + y` was made in a word for a p up to 2^40, since 2026-12-07; and with it false claims, 13 of 9,000 drawn at random.
  What a table of the arm not taken holds was known outside it too.
- **a comparator's laws proven from themselves** fixed ([laws](../gauntlet/results/laws-2026-12-14.md)): a body that promised of any function given it that it is an order was believed, and called with `fn(u, v) { 7 }`, since 2026-12-05; found by listing every place the prover makes a fact.
- **an invariant proven on entry by what it is assumed for** fixed ([claims](../gauntlet/results/claims-2026-12-14.md)): `loop i = 0 invariant i == n` of any n was accepted, and then `t[n]` of a table of five, unchecked, since 2026-12-06; found by changing one relation of a proven program.
- **a product's low word taken for the product** fixed ([modes](../gauntlet/results/modes-2026-12-14.md)), a wrong answer: `(a * b) mod 2^40 + (a * b) mod 890181671`, its second remainder of the low word, on Go and windows, on 2026-12-14 alone; found by random terms.
- **a value given twice by one jump freed twice** fixed ([law](../gauntlet/results/law-2026-12-14.md), [ADR 0240](decisions/0240-a-value-given-and-kept-is-copied.md)): on windows `again(i + 1, b4, b3, b4, b1)` over integers of any size printed its answers and died of a corrupt heap, since
2026-12-07; found by the first run there of the random programs of big integers. A value used after a loop or a choice had taken it was never freed.
- **the residue of an integer of any size without its top bit** fixed ([ringdouble](../gauntlet/results/ringdouble-2026-12-14.md)): on windows `(v + q) mod 2^64` of a v of any size was 2^63 short wherever it is 2^63 or more, since 2026-11-15: the sum, computed exactly, was brought back by the map that is only defined on a word. On Go the same line read
  `big.Int.Int64()` outside its range, which its documentation calls undefined and which gave the right bits. Found by a generator of random numbers, PCG's.
- **a product of a bound variable one symbol** fixed ([ringrow](../gauntlet/results/ringrow-2026-12-15.md)), a false claim proven: `∃ i ∈ 0..4 : i * (3 + p) != i` of a p ∈ −5..5, false at p = −2. A product is a symbol of the prover's own, one value for every i, and the claim's negation, ∀ i : P = i, a false hypothesis; since
  before 2026-12-14, the oldest compiler asked. Found by a night's search of 47,000 false claims, one of them.
- **an export's own claim owed by no call under `-checked`** fixed ([bookfind](../gauntlet/results/bookfind-2026-12-15.md)), a false claim shipped: `export fn r(n ∈ 0..1000) (0..255) { n }` under `-checked` was `return v0`, neither tested nor refused, since ADR 0232 (2026-12-11). Found by the book session, its finding 317.
- **a definition kept from a reading that failed** fixed ([relkey](../gauntlet/results/relkey-2026-12-15.md)), a wrong answer: a loop's residue mod 2^65 of a value past 2^190 printed 0 on Go and windows. The relational decision read past its node budget, which reads a term as 0, and an ascription on the way defined it, falsely; from that the word followed, and the value's
  interval was empty. Since before 2026-12-14. Found by the check's random residues.
- **a variant's unselected table slot passed as null to a parameter marked non-null** fixed ([frames](../gauntlet/results/frames-2026-12-16.md)), a wrong answer: on i686 TinyRetroPad's save into a folder that is not there was taken for a written one, and `CloseHandle(1)` followed. Theorem R writes a table's zero into a slot its tag does not select, which the LLVM printer spelled `null`, while its own theorem marks every table parameter `nonnull dereferenceable(8)`: a kept function called with `'none` was undefined behaviour, and once the frame changed what LLVM inlined it deleted the path. A table's zero is now the empty table's global. Since the attribute (φ's third kind) met a kept function taking a variant. Found by the frame step's check.
- **a table by a rule changed with the cell it was made of** fixed ([rulevalue](../gauntlet/results/rulevalue-2026-12-19.md), [ADR 0253](decisions/0253-a-table-by-a-rule-is-of-the-state-it-is-bound-in.md)): `x := 1; t = array { x + k : k ∈ 0..3 }; x := 50; t[0]` was 50, the
  same table given by its values 1, since 2026-12-01; found by asking what a memo rests on before widening it.
- **an export stopped on a correct answer** fixed ([tablecopy](../gauntlet/results/tablecopy-2026-12-19.md)): on windows `export fn calc(n ∈ 0..6) (0..2^200)` with an intermediate of −10^30 crashed at n = 6, "the declared range is too small"; since ADR 0152 (2026-11-21) or before. Found by
  running the corpus's own IR: the differential calls it with a number written out, and the program folds.
- **a claim proven by another function's purity** fixed ([base64](../gauntlet/results/base64-2026-12-19.md)), a false claim shipped: a definition proven inside another's proof, its function not of integers, read the other's
  symbol, and a program promising 4 printed 1004; since ADR 0178 or 0231 (December 2026). Found by a name two definitions shared.
- **a program's `out` read as the language's** fixed ([base64](../gauntlet/results/base64-2026-12-19.md)): `fn out(b) { … }` was never called, its effects not done and nothing said, since `out T` was built (ADR 0048). Found by a test that printed nothing.
- **two texts always equal in a notation's run** fixed ([pegplace](../gauntlet/results/pegplace-2026-12-19.md)): `s == "one"` was true of every text where a notation is computed while compiling, compared as Booleans; since the run was built, earlier on 2026-12-19. Found by a message that named the same place for every fault.
- **a literal past 2^63 its 64 bits read signed** in a value of two words, on windows, for an hour of 2026-12-19 and in no commit ([constrow](../gauntlet/results/constrow-2026-12-19.md)): every step of the check that runs a program passed, none running the examples; they are compared now.
and what a message's lParam is the address of, with what a program sends, asked of the logic (ADR 0200,
[lent](../gauntlet/results/lent-2026-12-01.md)).
- **a window read again the next time round a loop, after its end** fixed ([unzip](../gauntlet/results/unzip-2026-12-20.md)): `x = v[i]; Buffer.Reset(b); …` over `v = Buffer.Bytes(b)` was accepted and read the next text, since W18 was built (2026-11-29): a π, the arm's name for the
  table, was asked from its arm on. Found by a refusal expected of the next program and not given.
- **a window's read printed after the call that writes it** fixed (the same): `s = bytes.Contains(v, …)`, the buffer written again, `s` printed was `false` for `true`, on Go and JavaScript, the check being of the IR's order and the printer moving a read of one use. Found by the number the last one printed.
- **a pure call of an object written after the call that changes it** fixed ([printermoves](../gauntlet/results/printermoves-2026-12-20.md), [ADR 0256](decisions/0256-a-pure-call-of-an-object-is-of-the-object-as-it-is.md)): on JavaScript `c = S.has(s, n); S.add(s, n); if c …` took the first arm always, and on Go a buffer
  formatted and then written to printed both, since a value read once is written where it is read. Found by asking of each thing a printer moves what licenses it.
- **an object's reading before a change and after it one value to the logic** fixed (the same), a false claim proven: `assert S.has(s, n) == before` after `S.add(s, n)`, and a `where S.has(s, n)` given by a guard a `delete` had made false, since a pure call was a symbol of its arguments' names. Found by asking the
  same of the logic.
- **an integer past JavaScript's word rounded before its low bits were taken**, twice, fixed ([demand](../gauntlet/results/demand-2026-12-20.md), [ADR 0257](decisions/0257-a-number-is-held-by-what-its-readers-ask.md)): `(x | a) mod 2^30` of an x of 98 bits was `Number(x | a) & (2^30 - 1)`, and `(b * ((x * y) mod 2^64)) mod 2^32` put
  a pair of digits back into a `Number` before it was masked, since ADR 0082 and ADR 0083 were built there (October and September 2026). An operation marked modulo the word was computed exactly where an operand was held so, its fact still its residue's. Found by asking random functions of four targets, where
  the browser's engine was to be the one believed.
- **a value of the unsigned word read signed, then taken whole into a big integer**, fixed ([residuerelate](../gauntlet/results/residuerelate-2026-12-21.md)), found 2026-12-21 by `TestATermOfTheRingIsItsValue`
  (seed 263022816689), on Go and windows, present at 1023c280 and so before that night's work: `x - y + b` with x and y the one value
  1000 + a, past the signed word, answered 2⁶⁴ + b. y's part was the unsigned word, read signed (`int-of-u64`), and converted to a big
  integer as if whole, while x was big and exact: a residue taken for a value. *How a value is held*, decided in one place and read in
  another: the demand's rewrite (ADR 0257) wrote u64-of over a residue, and the relational analysis read every u64-of as the identity, a
  premise only the words pass had kept.
- **a literal table a host call wrote was every equal literal's**, fixed ([literalwritten](../gauntlet/results/literalwritten-2026-12-21.md)),
  found 2026-12-21 by the book's session (finding 341), probing for a chapter on memory, on Go: `silent.fill(utf8_encode("...."), "abcd")`,
  a host that may write its table and says nothing of it, then `utf8_encode("....")[i]`, printed 97 where the language says 46. The
  program is the language's, a table made where it stands being the call's own (unwritten-2026-11-29); the realization gave the call the
  program's one static copy of the literal (consttables-research), which every equal literal reads. *A value shared by its realization*:
  sharing a constant is sound only where nothing writes it, and the call that may write was given it.
- **an entry point declared `()` returned a value**, fixed ([unitjoin](../gauntlet/results/unitjoin-2026-12-21.md)), found 2026-12-21 by
  the emission check after the join's fix, on the browser: `report-js` and `sieve-js`, each `export fn main()`, returned to their caller the
  sum and the line they had printed (`return v22`), where the language says the unit. A host call declared `()` answered a value of no
  sort, which no check read as other than the unit, and the printer returned the body's last value. *A representation taken for a
  value*: the unit had two in the evaluator, the empty product and a value of no sort, and only the first was checked as `()`.
- **an exported function's false claim, compiled** done ([exportclaim](../gauntlet/results/exportclaim-2026-12-22.md)): `export fn f(n ∈ 0..9) (r ∈ Int) ensure r == 7 { 1 }`, and any claim beside a map of a claimed set. A claim that is not decided at the unknowns is each call's to owe, and an export's
call is its host's: it was owed at the entry under `-checked` alone, since finding 317, whose cause was read as `-checked`'s.
- **a result beside a buffer handed back, claimed of nothing** done (the same document): `(w' ∈ Array(0..255) linear, k ∈ 0..3)` of a body ending in an n of 0..99. The header's results were matched with the body's value, which does not say w' again, and where their numbers differed no set was asked. *An empty case read as "everything"*.
- **half a character decoded as text** done ([segwhole](../gauntlet/results/segwhole-2026-12-22.md)): `go.utf8_decode(b[0:2])` compiled where b was UTF-8, and gave a `String` ending in the first byte of an é. A host's claims are read of a segment by its length and its reads, and a table given whole to a function,
  `utf8_valid(b)`, was left all of b. *Where a fact holds*: said of a whole and taken of its part.
- **a quotient by a negative constant, and the numbers beside it 0** done ([quotfact](../gauntlet/results/quotfact-2026-12-22.md)), on windows: m / −5 is computed as −(m / 5), and what was known of the first was left on the second, a natural number said to be negative. So no execution was thought to come there, and what
  none computes is 0. *Where a fact holds*: said of one value and left on another. Go refused the same programs, which hid it; a run's every value is now asked of its fact after the rewrites too.
- **a claim resting on a promise whose body was not proven** done ([promisewhole](../gauntlet/results/promisewhole-2026-12-22.md)), of this branch alone: `ensure r == 5` followed from the body's own `assert c == 5`, which is each call's to owe, and a claim that applies the definition makes no call.
- **a failure dropped in silence** done ([relevance](../gauntlet/results/relevance-2026-12-22.md)), in main too: `r = half(n); 0` compiled where half's result was said to be in `Result(0..9, 0..9)`, and was refused in `Result(Int, Int)`. That a value has to be used was kept by its address, and a value put in its set is made again. *Where a fact holds*: kept beside the value and not in it.
- **a failure held and lost** done ([heldfailure](../gauntlet/results/heldfailure-2026-12-22.md)), in main too: put in a `var` and written over, or in a pair, a record or a table and never read, it was dropped in silence. *A rule for one form of binder*: a `var`'s versions, and a product's components, are names too.
- **a table's rule done twice, or never** done ([ruleeffect](../gauntlet/results/ruleeffect-2026-12-22.md)), in main too: `t = array { { io.print_int(k); k } : k ∈ 0..3 }` printed at each read, and nothing where t was not read; a `var` written in a rule given to `alloc` kept its old value; and a table nothing read was taken out with its effects. *A law of pure terms used of every term*: a table's rule is a term.
- **an object's fact kept past the call that changed it** done ([madeobject](../gauntlet/results/madeobject-2026-12-22.md)), in main too, found by the worker declaring `flag`: `c = flag.CommandLine()`, `count(c) == 0` tested, `c` filled, and `count(c) == 0` proven still. ADR 0256 names an object with its state, and one named by what gave it, a pure call or a table's element, was named without. *A rule for one way of naming a thing*: the state is put on the name now, whatever made it.
- **a table a pure call reads of an object, used after the object changed** done ([purewindow](../gauntlet/results/purewindow-2026-12-22.md)), in main too, found by the worker declaring `go/ast`: `ds = File.Decls(f)`, `FileExports(f)`, and `ds[0]` was another declaration. The window's end was asked of calls that are not pure, from before a pure call could read an object that changes. *One rule moved and its neighbour not*.
- **two appends to one table, each written over the other** done (the same result), in main too: `Time.AppendText` and `AppendBinary` declared pure over a frozen table, where Go appends in the room past its end; two days came out equal. *A declaration that says less than the host does*; the class is checked now.
- **a program given Go 1.21's behaviour** done ([goline](../gauntlet/results/goline-2026-12-22.md)), in main too, found by the worker declaring `net/http`: its `go.mod` said 1.21, so a ServeMux read `/{$}` as a plain path. *A constant nobody read since it was written*.
- **two objects made alike taken for one** done ([madealike](../gauntlet/results/madealike-2026-12-22.md)), never in main: `a = mk(3); b = mk(3); push(a)`, and `size(a) == size(b)` proven. A pure call is a function of its arguments, and which object it gives is no part of that. *A name that says less than the thing*.
- **a table's rule asking an object where the table is read** done ([ruleobject](../gauntlet/results/ruleobject-2026-12-22.md)), in main too: `t = array { size(l) + k : … }; push(l); t[0]` gave the size after the push. Found by asking every reader of `pure` which of its two meanings it takes. *A law of what never changes used of what does*, the same as the four before it.
- **a call moved past a store to what its function reads** done (the same result), in main too: `i = strings.IndexFunc(s, fn(c) { … b[0] … }); b[0] := 5` was printed after the store, and the same of a map's count and of a host's object. *One rule given a function's body and its neighbour not*: what a call does had it, what it reads had not.
- **a maker's promise read as a law** done (the same result), in main too: `ensure size(r) == n` of a maker of one argument has the shape of an inverse, as `bytes_of_string(s) == b` has, and was used at any time: a list made with 2 elements and written to was proven to have 2. *A law of what never changes used of what does*.
- **a call of what never ends, dropped where nothing read it** done ([effect](../gauntlet/results/effect-2026-12-23.md)), in main too, on Go: `ignore(strings.IndexFunc("abc", fn(r) { spin(3) })); io.print_int(1)`, spin never ending, printed 1 and ended. The pruner kept the call, since its function's loop acts, and the printer dropped it, since its own rule had no loop in it. *One rule given a case and its neighbour not*: eleven walks asked what a statement does, and there is one now (ADR 0269).
- **a false claim accepted where it calls a function with a loop** done ([strorder](../gauntlet/results/strorder-2026-12-23.md)), never in main: `assert order.compare(a, b) == 0` of any two tables. A claim proven at its elements stands in a λ no call is given, and the pruner dropped such a λ, its claims undecided. *A rule for one kind of thing used of another that looks like it*; and the count of claims, made for this, was taken after the first pruning. Pruning counts them itself now.
- **a constant past 2¹¹³ short of its higher digits** done ([rescut](../gauntlet/results/rescut-2026-12-23.md)), in main too, on Go and windows, found by a random residue at a fresh seed: `(2^64 * m) mod 2^130` was written as two digits in base 10¹⁵, the higher cut to a word. *One rule written several times, and grown in one*: four passes wrote a constant, and one of them had it right.
- **a claim of what a table or a map holds, asked of no one** done ([innerkinds](../gauntlet/results/innerkinds-2026-12-23.md)), in main too: `g(m)` with `m ∈ Map(String, Int)` took a map of integers, and `t ∈ Array(String)` a table of them; `m[1] := 2; m["a"] := 3` was one map with keys of two kinds, which Go's compiler refused and a browser ran. *A claim, owed and asked of no one*: a call asked a table whether it is one, and not of what.
- **a table made of 0 that held texts** done ([zeros](../gauntlet/results/zeros-2026-12-23.md)), in main too, on every target: `var b := array { 0 : _ ∈ 0..3 }; b[n] := "a"; b[1]` answered `""` where 1 was never written, and `false` with truth values. A fresh buffer is the host's zeroed memory, and `0` was read as the zero of whatever is stored. *A claim, owed and asked of no one.*
- **a table of pairs answered as one of integers, twice as long** done ([onekind](../gauntlet/results/onekind-2026-12-23.md)), in main too, on every target: `export fn g(n ∈ 0..9) (Array(Int)) { array { (n, n), (n, 1) } }` gave four integers. What a definition answers was asked where it was read, and an export's is read by its host. *A claim, owed and asked of no one*; found by asking every place of every kind of value, 1,501 programs, which found a compile without end too.
- **a comparator that reads the table being sorted**, a second name of a buffer read after a call that took it, and a finished map given to a call that may write it
  ([underwrite](../gauntlet/results/underwrite-2026-12-23.md)): the first, reached by `slices.SortFunc` as shipped, proved an index by what the table held before the sort
  and stopped the program; the others printed what the call had left. *Who owns a storage*: a call owns what it writes for as long as it runs, and that was asked of the
  statements before and after it, never of what runs inside it, nor of a value's second name.
- **`out 0..5` believed of what a host wrote there** ([outwhole](../gauntlet/results/outwhole-2026-12-23.md)): json.Unmarshal of 85 into it, and 85 was a digit. *A claim,
  owed and asked of no one*: the set was the program's, the write the host's, and the host is given the cell alone.
- **a race accepted: a Buffer in a `sync.Map`, written by two goroutines** ([golib2](../gauntlet/results/golib2-2026-12-23.md)): the map is `Shared` on Go's word, and what it holds was
  not asked. *Who owns a storage*: what a shared object hands out is held by all who hold it.
- **`305` from a definition answering `0..255`** ([recordpart](../gauntlet/results/recordpart-2026-12-23.md)): a record's part said to be `Array(0..255)` was never asked for its set, nor a pair's.
  *A claim assumed and not owed*: membership in a set was two functions, one for a value and one for its parts.
- **`48` given to a host for 304 said to be in 0..255** ([callbackanswers](../gauntlet/results/callbackanswers-2026-12-23.md)): the answer of a λ that also writes its caller's buffer was not decided. *A shape a rule
  does not know is passed over*: the check read exits of one value. No shipped declaration reached it.
- **`bytes.Index` promised what Go does not** (`targets/go/bytes.oro`, found by a worker 2026-12-23): `r ≤ len(s) − len(sep)`, false where nothing is found and sep is longer than s by two or more, r being −1.
  `r = bytes.Index(s, array { 1, 2, 3 }); s[r + 1]` was proven inside s and panics on an empty one. It is said of an r that is found. *A host's promise believed*: it was one of the promises no test runs.
- **`\a\bc` from a table that held `abc`** ([keptin](../gauntlet/results/keptin-2026-12-23.md), found by a worker 2026-12-23): given to `Block.ref`, which keeps it, it was written by `json.Unmarshal` through the block. *Who owns a storage*: "a call writes no table" was said of
  the call it is given to, and believed of every later one.
- **a table changed through reflect** ([golib3-refl](../gauntlet/results/golib3-refl-2026-12-23.md)), never in main, found by the worker declaring `reflect`: `t = go.bytes_of_string("ab")`, a pkix.Extension made
  of it, and `Value.SetUint` at the first element of that field of `reflect.ValueOf` of the struct: t was `$b`. The struct was made by a call that says it keeps the table, and the writer was given a Value got
  from the struct: a table inside a host's object is reached by a writer nothing related to it. *Who owns a storage*. Closed in the declarations: no function of `reflect` writes an element of a slice where it
  lies, a setter gives the place a new slice.
- **a claim proven because an empty slot had two lengths** done ([unchosen](../gauntlet/results/unchosen-2026-12-24.md)), in main since 2026-12-01, on every target, found by running what the prover takes as known: `s = if n == 3 { 'data(array { n, 2, 3 }) } else { 'dot }; case s { 'dot -> 0;
  'data(t) -> len(t) }` was proven to be 3, and is 0. The slot for the table is empty where `'dot` was made; the intervals gave it the length of the arm that chose it, the prover the length 0, and from both the arm that made `'dot` was come to by nobody. *Where a fact holds*: said of a value no one
  reads, by two rules that did not agree on what it is. Its search, which had drawn no variant that holds a table, then found the other half: where the arm that would choose the slot is
  come to by nobody, `if m < 0 { 'tab(…) } else { 'dot }` with m in 0..3, the slot's length was said to be in no interval at all, and any claim was proven.
- **a definition took a host's object of any set** done ([objectset](../gauntlet/results/objectset-2026-12-24.md)), as old as host objects, on every target, found by the worker of the browser's network: `fn show(t ∈ Array(0..255)) () { console.log(decimal(len(t))) }` given a `Blob` printed `undefined`; Go
  refused the code emitted, and an answer nothing reads was a false claim that compiled. *A claim, owed and asked of no one*: a host's own parameter asked it, a definition's header asked only that an object is no number and no text.
- **a finished table given at `Any` to a call that changes it, still believed unchanged**, on a branch, 2026-12-24 ([browsersilent](../gauntlet/results/browsersilent-2026-12-24.md)): `Array.pop(ns)`, and `len(ns)` was
what it had been. What a call may write was asked of the parameter's set, and `Any` is no set of tables: it is asked of what is given. Beside it, a listener that was never removed, 88 names written as subtractions, and floats written into a copy.
- **a claim about doubles decided as one about integers** done ([doubleclaim](../gauntlet/results/doubleclaim-2026-12-24.md)), in main as long as an `F64` could stand in a `where`, on every target, found through a browser worker's refused volume of 0.5: from `x < 1` the prover had `x <= 0`, as in ℤ.
A comparison is now read where its terms lie, and a double's is the grid of 2⁻¹⁰⁷⁴. *How a value is held*: its sort was dropped where a claim became arithmetic.
- **a statement that said it answered something else** done ([stmtvalue](../gauntlet/results/stmtvalue-2026-12-24.md)), in main, on JavaScript: `Set.delete(s, 1)`, declared to answer a Bool and run as a command, answered the set. *A claim, owed and asked of no one*: a declaration is asked it where it is read.
- **a host's string read from a table as a `String`, and NaN as a number** done ([hostdouble](../gauntlet/results/hostdouble-2026-12-24.md)), the first in main since 2026-10-01, on Go: `array { s, h }[i]` was a `String` where `h` is any bytes of the host's. A choice and a loop took the larger of two sets,
a table its first entry's. Beside it, every double a host computes was said to be of F64: a header `(F64)` over `math.Sqrt(x)` was taken, and `y == y` read as true. *A claim, owed and asked of no one*: a declaration said more than its host does.
- **a loop over a table a host had written, run while compiling on the zeros it was made of** done ([closedwritten](../gauntlet/results/closedwritten-2026-12-24.md)), in main since 2026-12-18, on Go and windows: a host writes in place, and the IR has one name for the table before and after. *Where a fact holds*: said of a storage, true of it at one time.
- **a table written through a variable that was given it** done ([celltable](../gauntlet/results/celltable-2026-12-24.md)), on Go: `var box := t; json.Unmarshal(…, box)` changed `t`, since the reference to a fresh copy copied the slice and not what is in it. *Who owns a storage*.
- **two values that are nothing said to differ, above the word** done ([reviewfaults](../gauntlet/results/reviewfaults-2026-12-24.md)), in main, on every target, found by the book's session: `m[2] == 'none` of a map of integers past the word was false on windows and the browser, and a nil pointer on Go. *A slot no arm chose*: the payloads were compared whatever the tags.
- **a zero that was −0** done ([reviewfaults](../gauntlet/results/reviewfaults-2026-12-24.md)), in main, found by the book's session: an integer's product on JavaScript, and a double on every target, which a host's `pure` function told from 0. *A representation with two names for one value, given to who can tell them apart*.
- **a number written into a host's text and read otherwise** done ([reviewfaults](../gauntlet/results/reviewfaults-2026-12-24.md)), in main, on the browser: `-5` before `.toFixed(2)`. *A term put in a place of another's without its parentheses*.
- **an object two functions may both have, put where both get it** done ([reviewfaults](../gauntlet/results/reviewfaults-2026-12-24.md)), on a branch, 2026-12-24, found by the full check: a fact of the whole target asked of the part a program names. *The question's domain was the part*.
- **half a character held as a text** done ([jsstring](../gauntlet/results/jsstring-2026-12-24.md)), in main, on the browser, found by the book's session: `String.fromCharCode(55357)` and `(55358)` were two `String`s with one encoding, so `utf8_decode(utf8_encode(s)) == s` was false. *The host's larger set declared as ours*.
- **a list given to a statement of an object** done ([jslist](../gauntlet/results/jslist-2026-12-24.md)), on a branch, for an afternoon: `Array.push(a, 5)`, given a list, was worth nothing and read as 0. *A rule stated of the case it was made for*.
- **a pair read as an `Option`** done ([plainvalue](../gauntlet/results/plainvalue-2026-12-24.md)), in main, on every target: `f(if c { (0, 7) } else { (1, 5) })` at `x ∈ Option(Int)` printed 5, and so did a host's two answers: the first number was read as the tag. A pair written there was refused since 2026-12-23. *A rule asked of a value as it is written, and lost where the value is chosen or answered*.
- **a cell two functions of one call both have** done ([sharedcell](../gauntlet/results/sharedcell-2026-12-24.md)), in main, on Go: `strings.FieldsFuncSeq(s, f, yield)`, whose f reads what yield writes, read it as it was before the call. *One place with two names, each held apart*.
- **what a function given to a host writes at its second call** done ([objects](../gauntlet/results/objects-2026-12-24.md)), in main, on every target whose hosts call a function: `var n := 0; var m := 0; Ring.Do(r, fn(x) { if n == 0 { n := 1 } else { m := 5 } })` left m at 0. What it writes was read off its first
call, staged from what is known where it is given. *A least fixed point stopped at its first step*.
- **one variable for every request of a handler** done ([objects](../gauntlet/results/objects-2026-12-24.md)), in main, on Go: a handler's own `var`, given to a host's function to write, was declared around the handler, and two requests at once counted in one place. *Who owns a storage*: it was declared where the text ends, and not where the call begins.
- **the length of a text read out of a table** done ([entrykind](../gauntlet/results/entrykind-2026-12-24.md)), in main: `len(t[0])`, t ∈ Array(String), was the host's own, bytes on Go and UTF-16's units on JavaScript, where `len(s)` of a parameter was refused. *A rule asked of a value as it is written, and lost where the value is read out of a table*.
- **a table given whole to one lent to a host's function** done ([lentwhole](../gauntlet/results/lentwhole-2026-12-24.md)), in main: `rand.Shuffle(2, fn(i, j) { t := array { 1, 2 } })` left t as it was, on every host whose calls are ordered, and in the table a host lends a method. *What a function hands back was read as a value, and a host hands none
on: only the storage is.* Who owns a storage.
- **a message sent from outside every process** refused ([outsidesend](../gauntlet/results/outsidesend-2026-12-24.md)), in main: `time.AfterFunc(1000, fn() { send(me, 'tick) })` put its message in the scheduler's queue on another goroutine, with no lock, and of 20,000 a run took 897; or the program stopped with "nothing can happen" while the timer was still due. *The world was built closed, and nothing asked whether a program was.*
- **an object of everybody's changed by a function that asked for it itself** refused ([roundtripper](../gauntlet/results/roundtripper-2026-12-24.md)), in main: a handler that sets `http.DefaultClient`'s timeout, which every request wrote at once. *A permission was asked for only of what a function was given.* Who owns a storage.
- **a number held by a function the host keeps** done ([owned](../gauntlet/results/owned-2026-12-24.md)), in main: six goroutines each printing its round's number, past the word, printed the last two rounds' (Go). *What a kept function captures was lent to the call that is given it.* Who owns a storage.
- **a key read out of `keys(m)`** done ([owned](../gauntlet/results/owned-2026-12-24.md)), in main: read after m was given back, on windows. *A table lent an element only where it owned it.* Who owns a storage.
- **a table a definition gives to a host that keeps it** done ([owned](../gauntlet/results/owned-2026-12-24.md)), in main: given back under the host, on windows, and right where the definition is written out inline. *A function of the program was said to keep nothing.* Who owns a storage.
- **a word that is one of two tables'** done ([lentword](../gauntlet/results/lentword-2026-12-24.md)), in main: `w = if c { a[1] } else { b[2] }` was read after one of the two was given back, on windows, and was another text's bytes. *A relation held as a function: of two owners the last met was kept.* Who owns a storage.
- **a host's optional table left out** done ([owned](../gauntlet/results/owned-2026-12-24.md)), met by no program: the address 8, and not NULL. *A conversion of what is there, made of what is not.*
- **a table read by a guard of a `receive`** done ([walls](../gauntlet/results/walls-2026-12-25.md)), in main: a message no arm takes is left, and the next is asked by the same guards; a table whose last use was one of them was given back between the two, on windows, and the program ended in the heap's own check. *A way back to the `receive` was read as a path that ends.* Who owns a storage.
- **an ascription whose end has no bound** done ([reviewed](../gauntlet/results/reviewed-2026-12-25.md)), in main: `at ∈ 0..n - 1 = m` of an n in Nat was said to be 0 at most, and a false claim was proven of it. *An absent end read as the number its field holds.*
- **a shift of a long number by more than 200** done ([reviewed](../gauntlet/results/reviewed-2026-12-25.md)), in main: `x >> 255` of an x of 256 bits was said to be 2⁵⁵ at least, and is 1. *A bound right of the domain as it was, and the domain grew.* Where a fact holds.
- **a false claim first asked within another definition** done ([reviewed](../gauntlet/results/reviewed-2026-12-25.md)), in main: accepted where neither is called and the caller comes first in the alphabet. A claim, owed and asked of no one.
- **an int shifted by a count in a long, on the JVM** done ([reviewed](../gauntlet/results/reviewed-2026-12-25.md)), in main: `1000 >> 32` was 1000. *A shift's width is its left operand's in Java, and was taken from both.* How a value is held.
- **a subtraction whose ends differ past 2⁵³, on windows** done ([reviewed](../gauntlet/results/reviewed-2026-12-25.md)), in main: `nuw` was printed of one that may wrap, whose value LLVM then leaves undefined. *An order between integers asked of doubles.*
- **what a loop's head assumes in an arm, still believed past the arm** done ([loops](../gauntlet/results/loops-2026-12-25.md)), in main, on every target: a loop inside an arm says `invariant x <= y`, and past the arm `d ∈ 0..10 = y - x` was proven, of any x and y, where both stand in a loop. A body evaluated again under the same facts is replayed from its record, and the replay wrote the difference back with nothing to take it away. Where a fact holds.
- **an empty slot's storage used again as the other arm's** done ([corners](../gauntlet/results/corners-2026-12-25.md)), in main, on windows: `'none` beside a `'some` of 200,000 bytes was a block of 9, given to the next table of 200,000, and the program ended in a segmentation fault. *A fact said of nobody, since nobody reads it, and then a pass that reads it.* Where a fact holds.
- **an entry's unsigned word in a sum of two words, on the JVM** done ([corners](../gauntlet/results/corners-2026-12-25.md)), in main: `x + y` of a y in 0..2^64-1 was less by 2⁶⁴ where y is past 2⁶³. *Two types for one set: the entry's own range, and the unsigned word's name, and one of them asked.* How a value is held.
- **a number shifted, on the JVM** done ([corners](../gauntlet/results/corners-2026-12-25.md)), in main: `x + 2^64` of a 32-bit x was `1 << 32` in its higher part, which is 1, and `(2^64-1) >> k` was `-1 >>> k`, an int's. *A shift's width is its left operand's in Java, and a literal is an int.* How a value is held.
- **a product under `mod` that LLVM was told does not wrap** done ([corners](../gauntlet/results/corners-2026-12-25.md)), in main on windows: `((x * y) mod 2^64 * x) mod 2^65` of an x of 101 bits was printed `nsw`, asked of the residue's range and not the product's. No run was seen to answer wrongly; the value was LLVM's to choose. *A premise read off a result that is not the operation's.*
- **a C function declared `pure` that answers through a cell** done ([numbersets](../gauntlet/results/numbersets-2026-12-25.md)), in main, the book's finding 377: a struct it answers was the zeros of its cell, the call left out, and so was what `frexp(x, &e)` leaves in `e` where its own answer is not read. *Pure said of the declaration as a program sees it, and read of the call, which writes the caller's cell.* Where a fact holds.
- **a result declared in a set of numbers** done ([numbersets](../gauntlet/results/numbersets-2026-12-25.md)), in main, the book's finding 376: `fn half(x ∈ F64) (num.F32) { x }`, `fn g(x ∈ fixed(1000, 0..1000)) (fixed(100, 0..1000)) { x }` of 0.255, a double between two ends, and each of them in a tuple, a record, an option or a table. *A result said something where its set was a range of integers alone, and a membership asked of a table's element was answered "true".* A claim, owed and asked of no one.
- **an object a host hands to a function** done ([states](../gauntlet/results/states-2026-12-25.md)), in main: `ast.Preorder(f, fn(node) { … ds = File.Decls(g); ast.FileExports(f); ds[0] … })`, whose first node is f itself, answered another declaration than the first, 30 for 12. *A parameter of the program's function was anyone's, and a parameter of a function given to a host was the function's own.* Who owns a storage. Found by the states of ADR 0294, on the first program they refused.
- **an object a host's call left in a cell** done ([states](../gauntlet/results/states-2026-12-25.md)), a false claim proven in main: `(v, _) = reg.fill(out reg.L)`, then `size(v)` before and after a call given nothing were proven equal, and the program printed 97 and 98. *An answer that no declaration says is new was anyone's, and what a call leaves in a cell, an answer too, was the function's own.* Who owns a storage. Found where the states and the logic's names of one object disagreed.
- **a cell lent to a parameter whose set it is not in** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): `fn bump(x ∈ 0..5 inout) (0..5) { x }` given a cell of 500 answered 500. What the body leaves in the cell was asked, and not what it finds. A claim, owed and asked of no one.
- **a map of records of another kind** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): a map given a number, or a record of two texts, was taken for a `Map(String, record { a ∈ Int, b ∈ String })`. *Kinds were asked of one column, and a record is several.* A claim, owed and asked of no one.
- **an invariant taken as known in a definition proven whole** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): where the definition's `where` calls another that is proven first, the outer forgot that it was a proof, and `invariant i == 9` of an i that begins at 5 was believed. *A flag of the program's written by a proof within a proof.*
- **a result in a set of numbers with fractions** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): `fn price(c ∈ 0..10^6) (Price) { c ÷ 100 }` with Price the hundredths up to 1 was accepted, and a table's elements, and a double's range. *What says a set claims something knew the integers' ranges alone.* A claim, owed and asked of no one.
- **a number with a fraction for an integer** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): a cell a loop sets to `i ÷ 2` was given to `d ∈ 0..100`, where only the typing of the whole knows its kind. *A question put before its answer could be known, and not put again.* A claim, owed and asked of no one.
- **what a set says of the table a host writes** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): of `out set { t ∈ Array(0..5) : len(t) <= 4 && t[0] == 7 }` the length was read, and the elements' set and the rest were neither asked nor refused. A claim, owed and asked of no one.
- **a function at a host's set the host does not call** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): `f ∈ browser.Event` was given `fn(_) { () }`. A claim, owed and asked of no one.
- **a rule whose table is never made, of another kind** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): `fn w(n ∈ 0..100) (Array(String)) { array { k : k ∈ 0..n - 1 } }` was accepted where its length alone is read, and `Array(Option(Int))` of `'some("a")`. *A kind was asked of a table made, or of a rule of known length whose elements are of one kind.* A claim, owed and asked of no one.
- **a target's definition under a farther layer's header** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): a nearer layer's `max_len() (0..100) { 500 }` was held to the base's set and its own was asked of nobody. *The last header written was read.* Whose name it is.
- **what a target's definition answers in its own module's set** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): in a module of a target with `pub set CODE = 0..9`, `pub fn f(n ∈ 0..100) (CODE) { n }` was accepted, and so was one that answers `"a"`. *A result's set was read as the program's names are, and a name that is no set there claims nothing.* A claim, owed and asked of no one.
- **a claim in a notation's block** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): a block is run while compiling and its value alone is kept, so `invariant s <= 60 * i`, false at that run, in what the notation calls, was accepted. *The code went before the prover came, and its claims with it.* The run now asks each claim it meets. A claim, owed and asked of no one.
- **a Boolean a notation puts in a table read back false** done ([claimends](../gauntlet/results/claimends-2026-12-25.md)): a block that marks `seen[b[i] % 4] := true` and reads `seen[1]` answered as if it had seen nothing, and one that answers the table crashed the compiler. *A run while compiling holds a table's entries as integers, and a Boolean has none.* Found asking the kinds of what such a run makes.
- **a view read by the next entry of a table's rule** done ([epochs](../gauntlet/results/epochs-2026-12-25.md)): in `array { { c = v[0]; ignore(Buffer.Reset(b)); ignore(Buffer.WriteByte(b, 100)); c } : j ∈ 0..4 }` with v a window of b, each entry after the first read what the one before it had written: 100 for 97. A loop's rounds were asked and a rule's entries were not. Found by running the function against a made-up host.
- **a function that answers the negation of a double** done (the book's finding 380, 2026-12-25): `export fn back(x ∈ F64) (F64) { -x }` wrote Go with no type for its result, which Go refuses, and was refused for windows. The value was retyped as the double it is, and the function's result had been typed before it. Beside it, a negation read in a sum (`y = -x; round(F64, y + 1)`) was refused, since no target has that sum as one operation: it is a double of its own there too (381).
- **what a pure call answers, holding what it was given** done ([oneowner](../gauntlet/results/oneowner-2026-12-25.md)): on Go, `slog.Any("k", x)` in a loop whose x is an integer of any size printed the next round's x, 6 for 3; on windows, an address a pure call answers inside a table was read after the table's storage was another's. *A call that changes nothing was read as one that keeps nothing.* Found by comparing the pool's own rule with the one of ownership, which disagreed. Who owns a storage.
- **a loop's table written again while it is still read** done ([oneowner](../gauntlet/results/oneowner-2026-12-25.md)): on Go, a loop that makes a table each round writes into the one before the last. Sent in a message, given to a function the host keeps, or carried on as a segment `t[0:2]`, that one is still read: five messages printed 4, 5, 4, 5, 4 for 1, 1, 2, 3, 4. *The rule asked whether the table goes round under its own name.* It asks now whether its storage ends with the round. Who owns a storage.
- **a function the host keeps, run by a later call** done ([oneowner](../gauntlet/results/oneowner-2026-12-25.md)): a function put in a queue writes b; a window on b is taken, the queue is run, and the window answered 100 for 97. In the same way a function read what had been given up, `where t ↦ _`, after it was: 0 for 5. *What such a function does was said of the call that is given it and of no later one.* And so with any part of what is given up: a reader of t put in a queue, t given up, and the queue read, 0 for 5. *Whether a call may keep it was asked of t and not of what is made of t*; a function that has t is such a part, so the one question answers both. Who owns a storage.
- **`ensure t' ↦ _` of a program's function, believed** done ([oneowner](../gauntlet/results/oneowner-2026-12-25.md)): that t is given back was asked of the host's calls alone, and not of a message, a table of the caller's that t is put in, or a function the host keeps. No program was found to answer wrongly by it. A claim, owed and asked of no one.
- **a read in an arm of a choice, used after a store** done ([sentwords](../gauntlet/results/sentwords-2026-12-25.md)), in main, on windows: `x = if i < 8 { b[i] } else { 0 }; b[i] := y; use(x)`, of texts or of integers past the word, used x when the store had ended it: 809071683 for 220849316. *Whether a write may come between a read and its use was asked in the arm where the read stands, and not of the name the choice gives it.* Who owns a storage.
- **a table put in another, and stored into after** done ([nextrepairs](../gauntlet/results/nextrepairs-2026-12-26.md), the book's finding 383), on every target: `all = array { line, … }; line[0] := 14; all[0][0]` answered 14 for 12. A table put in another is the table it was then (ADR 0205), and the other held its storage. It is refused now, naming both places, and `alloc(line)` is the copy. *A store asked who else holds the storage of names, of messages and of kept functions, and not of tables.* Who owns a storage.
- **a set asked of a table and not of a row** done ([nextrepairs](../gauntlet/results/nextrepairs-2026-12-26.md), 384 beside it): no program answered wrongly, the compiler stopping at a claim nobody was asked of, which is what numbering the claims is for: `head(all[0])` of a `var` table of tables, whose rows are owed `Array(0..255)`. A claim, owed and asked of no one.
- **a set with a parameter, taking another's name** done ([setnames](../gauntlet/results/setnames-2026-12-26.md)), in main, on every target: with `set Q = 0..100` in the file, `set Box(Q) = 'full(Q) ∪ 'empty` held 0..100 whatever it was given, so 50 was accepted in `Box(0..5)`; `set From(n) = set { x ∈ Int : x >= n }`, applied to a caller's own x, asked `x >= x`, and 3 was accepted at 5 or more; and a set whose definition says a constant of the file, used in a block with a constant of that name, was read with the block's. *A definition unfolded by its text: its parameters did not bind, its binders took the argument's names, and its free names were read where it is used.* Whose name it is.
- **what a given function says it answers, where that ends at a parameter** done ([ascribed](../gauntlet/results/ascribed-2026-12-26.md)), in main, on every target: `g ∈ fn(k ∈ Nat) (0..n - 1) pure` was given `fn(k) { 5 }` with n = 5, and accepted; so was a result written `set { x ∈ 0..8 : x < n }`. No program computed wrongly by it, since nothing was concluded of g either: the `ensure` that rests on it was refused. *A function's result was read for its two numbers, and what was no number was dropped, before the header's claims were counted.* A claim, owed and asked of no one.
