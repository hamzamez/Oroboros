# Leaving `next`

2026-12-31. What `lib/next/` holds, module by module, held to its own rule and to the library's design, and the order its names can leave it in. Nothing is renamed or moved here. What was measured to write it is in
[leavingnext-2026-12-31](../gauntlet/results/leavingnext-2026-12-31.md); every other time is of the document named beside it.

## 1. What leaving is

`next` is "where a thing may still change". Its rule ([ADR 0297](decisions/0297-the-librarys-design.md)): a module enters with the program that needed it, its laws under test with a planted fault, and its time against the same
algorithm by hand; **it leaves when a second program used it unchanged**. Leaving is a promise: a name outside `next` changes by a decision, and one inside by an edit. So what has to be right beforehand is what a program can see: the
names, the order of the arguments, what is owed (`where`), and what comes back. What is inside may be written anew at any time.

By dependence there is one more condition: a module that has left may use none that has not, or its promise rests on what may change. So the order is a linear extension of `use`, §5.

**The move itself is safe.** Tried: a copy of the library with all of `lib/next/` one folder up and every `next/` struck out, and the 43 examples that use it compiled, on Go, or on Windows or for a page where the program is of those. All 43
are accepted. Of five compared by their Go text four are the same byte for byte, and `num/period` differs in the names of its functions (`XNextResiduePrime` is `XResiduePrime`) and so in their order. So the baseline changes by names alone.

**No name collides.** None of the 46 is a module of `lib/`, nor a name at the root of a target. Eleven are names in a host's tree, and those are written with their path: `go/container/heap`, `go/container/list`,
`go/container/ring`, `go/encoding/csv`, `go/encoding/hex`, `go/encoding/json`, `go/unicode/utf16`, `go/path`, `go/go/format`. Three are words of a target's file (`call`, `console`, `ordered`, [inventory](spec/inventory.md)); those are
words only there, and the programs above use the three as names. One collision is of another kind, §4, question 1.

## 2. The modules

**Laws**: *proven* where a header's `ensure` says it, *tried* where a test asks it of random values under a planted fault; "both" is the common case. **Programs** are those of `examples/` that say `use next/…`; *by* counts the modules of
the library that use it. **Targets** G, B, W, J: where one of those programs is accepted, by the check's baseline (`gauntlet/check/outcomes.txt`). J is the plain JVM, to be archived, and blocks nothing. **Time** is the library's over the same
algorithm by hand, Go / Windows; under 15% is no difference.

### Algebras and folds

| module | what it is | laws | programs | targets | time | outside |
|---|---|---|---|---|---|---|
| `algebra` | monoids, groups, semirings, codecs as sets with their laws | proven where given | 6, by 4 | GBWJ | none of its own | `algebra` |
| `power` | x with itself n times, by squares | *tried* in `matrix` and `residue`; its header says the law is not asked | 0, by 2 | with those | .86/.86, of `residue.power` ([numbers](../gauntlet/results/numbers-2026-12-26.md)) | `power` |
| `fold` | folds with their joins, stages, groups | both | 5, by 2 | GBWJ | 1.05/1.02 ([byhand](../gauntlet/results/library-byhand-2026-12-27.md)) | `fold` |
| `stat` | mean and variance of whole numbers, rounded down | both | 1 | GBWJ | owed | `stat` |
| `compare` | an order of any set by its parts | asked where it is used | 1 | GBWJ | owed ([comparing](../gauntlet/results/comparing-2026-12-30.md)) | `compare` |
| `show` | any value as a program writes it | tried; **asked since today** (§3) | 2 | GBWJ | the code is as by hand, line for line ([setcase](../gauntlet/results/setcase-2026-12-29.md)) | `show` |

### Containers

| module | what it is | laws | programs | targets | time | outside |
|---|---|---|---|---|---|---|
| `heap` | the least first, of any set by any order | both | 2, by 1 | GBWJ | .86/.64 (byhand) | `heap` |
| `ring` | a queue in a round table | both | 1 | GBWJ | .67/1.34, mended on Windows since (byhand) | `ring` |
| `fenwick` | the first k put together, while they change | both | 1 | GBWJ | .99/1.01 (byhand) | `fenwick` |
| `union` | classes that are joined | both | 1 | GBWJ | .87/.91 (byhand) | `union` |
| `keyed` | the least first, whose keys change | both | 1 | GBWJ | owed; its program is written today | `keyed` |
| `sequence` | a table that grows | both | 3, by 3 | GBWJ | 1.24/1.26 (byhand, as `list`) | `sequence` |
| `list` | `cons`, `head`, `tail`, ends shared | both | 1 | GBWJ | of a slice of Go's: made .82/.46, gone over .64/.74 ([conslist](../gauntlet/results/conslist-2026-12-29.md)) | `list` |
| `names` | a number for each text, as they come | proven that it is below `size()`; the map tried | 2 | GBWJ | 1.05/.88 ([libowed](../gauntlet/results/libowed-2026-12-26.md)) | `names` |
| `ordered` | a table in order: first where, runs, merge, the k least | both | 2, by 1 | GBWJ | 1.09/.94, of `sort` (byhand) | with `sort`, question 6 |

### Numbers

| module | what it is | laws | programs | targets | time | outside |
|---|---|---|---|---|---|---|
| `numeral` | a number's digits in any base | both | **0** | tried on GBW | none | `numeral` |
| `residue` | arithmetic modulo n, primes, factors | proven, but that `prime` is right for every word, which is cited and tried | 2 | GBWJ | .86 to 1.06 / .83 to .86 (numbers) | `residue` |
| `ratio` | fractions in lowest terms | that they are the right one is tried | 1 | GBWJ | **2.93/3.23**, 60 equations of Hilbert's (numbers): Euclid for Lehmer | `ratio` |
| `matrix` | tables of rows, over a ring given | sizes proven, laws tried and not asked | 5, by 1 | GBWJ | 1.23/.90 (byhand) | `matrix` |
| `exact` | determinant, solution and kernel in whole numbers | solution and kernel proven, the rest tried | 2 | GBWJ | 1.04 to 1.5 / .94 to 2.8 ([exact](../gauntlet/results/exact-2026-12-27.md)) | `exact` |
| `random` | xoshiro128\*\*, a draw below n, a shuffle | draw and shuffle proven, the numbers tried, a period cited; **one seed one state, asked since today** | 1 | GBWJ | 1.00/1.00 (byhand) | `random` |
| `units` | a number with metres, kilograms, seconds | refused where wrong, tried | 1, by 1 | GBWJ | none; its header says it costs nothing, which was not measured | `units` |
| `formula` | `formula { 1/2 * g * t^2 }` | tried | 1 | GBWJ | as above | with `units`, question 6 |

### Places and relations

| module | what it is | laws | programs | targets | time | outside |
|---|---|---|---|---|---|---|
| `reach` | where one gets to from a place, and how | proven, but that a way is a shortest, tried | 1, by 1 | GBWJ | 1.05/1.07 (byhand) | `reach` |
| `road` | the best way from a place | proven of the answer, by a certificate | 1 | GBWJ | .82/.95 (libowed) | `road` |
| `ways` | the best of all ways, over a semiring | laws asked where given; that it is the best tried | 2 | GBWJ | 1.72/1.18 ([fourtimes](../gauntlet/results/fourtimes-2026-12-31.md)) | `ways` |
| `relation` | pairs of names as sets | both | 1, by 1 | GBWJ | 1.01/1.03 (byhand) | `relation` |
| `rules` | Datalog | tried against all that follows | 1 | GBWJ | owed | `rules` |
| `prolog` | rules that take things apart | tried against another reading | 1 | GBWJ | 1.6 to 2.4 ([prolog](../gauntlet/results/prolog-2026-12-26.md)) | `prolog` |

### Texts and codecs

| module | what it is | laws | programs | targets | time | outside |
|---|---|---|---|---|---|---|
| `chars` | what a character is, by its number | proven | 0, by 6 | with those | .81/1.97, mended by half since ([choice](../gauntlet/results/choice-2026-12-28.md)) | `chars` |
| `texts` | trimmed, begins, ends, small letters | `inner` proven, the rest tried beside Go's | 4, by 3 | GBWJ | .80/**4.21**, mended by a quarter since (byhand) | `text`, decided |
| `occurs` | how many of a table's bytes are x | proven | 0, by 2 | with those | none | inside `split` and `csv`, question 6 |
| `split` | a text cut at another, and joined | tried | 3, by 1 | GBWJ | .83/.94 ([fourtimes](../gauntlet/results/fourtimes-2026-12-31.md)) | `split` |
| `format` | widths, columns, grouping, bases | tried | 5 | GBWJ | 1.16/1.57, mended since ([render](../gauntlet/results/render-2026-12-28.md)) | `format` |
| `hex` | bytes in base 16 | proven in `codec/hexlaw` | 9 | GBWJ | 1.16 of one pass, 1.8 of Go's own ([onepass](../gauntlet/results/onepass-2026-12-29.md)) | `hex` |
| `utf16` | a text in units of 16 bits | a pair proven, texts tried | 2 | GBWJ | 1.15/1.33 ([fourtimes](../gauntlet/results/fourtimes-2026-12-31.md)) | `utf16` |
| `csv` | a sheet: whole, by pieces, by its rows' record | tried, and beside Go's; **rows by record, asked since today** | 2 | GW; the module on B by its tests | .95 on Go (onepass) | `csv` |
| `json` | any value as JSON and back | tried; **false until today** (§3) | 1 | GW; the module on B by its tests | owed | `json` |
| `calendar` | a moment as a date, and back | proven, and beside Go's | 4 | GBWJ | 1.18/.73 ([fourtimes](../gauntlet/results/fourtimes-2026-12-31.md)) | `calendar` |

### The world

| module | what it is | laws | programs | targets | time | outside |
|---|---|---|---|---|---|---|
| `path` | names one in another, as a text | tried | 3, by 1 | GW; names alone on B | not worth one | `path` |
| `files` | read, write, list, remove | tried on the disk | 7 | GW, by name | 1.0, a folder listed 1.05/**1.8** ([world](../gauntlet/results/world-2026-12-26.md)) | `files`, decided |
| `console` | a line read, a complaint, a status | tried | 7 | GW, by name | none | `console`, decided |
| `web` | a page asked for | tried on GBW and in Chrome | 2 | GBW | 1.0 on Go, slower on Windows ([libnet](../gauntlet/results/libnet-2026-12-26.md)) | `web` |
| `call` | a question with an answer, a time and an end | tried in every order | 1, by 2 | GBW | 3 and 10 bare questions ([servers](../gauntlet/results/servers-2026-12-26.md)) | `call` |
| `server` | a process that answers | tried in every order | 1 | GBW | as `call` | `server` |
| `pool` | work given to several that may die | tried in every order; **first come, first served, asked since today** | 1 | GBW | one processor's (servers) | `pool` |

**By the rule, 22 have their second program**: `algebra`, `fold`, `show`, `heap`, `sequence`, `names`, `ordered`, `residue`, `matrix`, `exact`, `ways`, `texts`, `split`, `format`, `hex`, `utf16`, `csv`, `calendar`, `path`, `files`, `console`
and `web`. Of `csv` and `show` the parts by a set are of this week. Four have none of their own and are carried by those that use them: `power`, `chars`, `occurs`, and `numeral`, which nothing uses at all. The other twenty have one program each.

## 3. Laws that were said and not asked

What each file says at its head was held against what the tests say they ask, and what seemed asked by nothing, or by a handful of written texts, was tried. Four sentences were false or not quite true. All of these are asked now
(`cmd/build/librarysays_test.go`, `ir/staged/poolorder_test.go`):

- `json`: "`read(S, text(S, x)) == 'some(x)`". **It was false.** A text with one of the 27 control characters that have no letter of their own was written with it as it stands, which is no JSON, and `read` refused it. Mended. Found beside it:
  a letter past U+FFFF written `\ud83d\ude00`, as many programs write it, was read as two �. Mended too.
- `json`: "An Option of an Option … is refused". **It was taken**: `'some('none)` was written `null` and read as `'none`. Refused now, where it is written and where it is read.
- `rules` and `prolog`: "a name they do not have is refused where the program is compiled". `called` answers −1, and it is what is given the −1 that refuses it; `prolog.name_word` did not, and made a word of it. It does now, and the sentences say so.
- `show`: "put in a program, it is the value". True but for a text no source file may hold, one not in NFC or with a character that turns the line round; and the refusal of a function in a value does not name it, as was said. The sentences say what is.
- `csv`: "`records(S, the table of of(S, rows))` is `'ok(rows)`". True; and asking it found that `records` was refused in a larger program, the length of its table being `rows - 1` with no word of there being a row.
- `random`: "for no two the same". True, each step of the stirring having an inverse, by which the number is found again.
- `pool`: "begun first come, first served". True, of one worker; of two nobody says which begins first.
- `result.err_map`, in `lib/`, said of itself that nothing asks its two laws. Asked by running: a claim cannot say it, since the logic does not open `err_map` of a function given.

What stays cited and not asked: `random`'s period of 2¹²⁸ − 1, and that `residue.prime` is right of every word.

## 4. The headers against the design

**A container is one record of any set, lent `inout`, with a record of functions over it.** `heap`, `ring`, `sequence`, `list`, `keyed` and `fenwick` are. `union` is one table and needs no record. **`names` is not**: it has `new` alone, so a
function cannot be lent one. `prolog` has `new` alone too, and is a machine rather than a container.

**A set is said once.** `heap.push(q, x, c)` wants the order again at each call, and `fenwick.add(q, i, x, m)` its operation, since a function in a record that is lent is not there yet; the record of functions says it once. That is the
language's to give ([ADR 0297](decisions/0297-the-librarys-design.md), "a record of functions with laws"), and nothing a program writes would be wrong after.

**What is owed is said.** It is, everywhere looked at since [libaudit](../gauntlet/results/libaudit-2026-12-26.md). Three are left: `csv.records` reads a row that is too short as `""` where the field is a String, where a number there is refused;
`fold.of(m)` is of numbers alone and its comment says any way; `fold.by`'s key is refused at a line of the library.

**Names that say one thing in one place and another in the next.** The audit's 18 rows are mended. Those found now:

| what | today | the one name |
|---|---|---|
| is it in there | `relation.has`, `list.has`, `keyed.holds`, `names.known` (an Option) | `has` |
| all of it as a table | `sequence.table`, `list.table`, `names.all` | `table` |
| make one from its parts | `of` in seven; `ways.table` makes a matrix; `csv.of` makes a text | `ways.of`; `csv.text`, as `json.text` |
| the k-th, or i and j | `at` in four; `csv.text(t, i, j)` | `csv.at`, which frees `text` |
| small letters | `chars.lower` makes one and `chars.small` asks; `texts.small` makes | `texts.lower` |
| the greatest | `algebra.greatest`, `fold.most` | `greatest` |
| a theorem with a function's name | `heap.least` beside the record's `least`; `residue.first`; `algebra.split` beside the module `split` | `heap.none_less`, `residue.rest_first`, `algebra.parted` |
| the k least | `ordered.part`, beside `texts.part`, some bytes as a text | `ordered.least` |
| what went wrong, in words | `said` in three; `csv.lacks` for its second kind | `csv.said`, of either |

`put` and `take` for a queue and `push` and `pop` for the rest stand, by the audit's row 9; and `read` answers an `Option` in four and in `hex` a place, by its row 15.

**`pub` and the module's own.** Seventeen names are `pub` only because a claim or another module of the library reads them: `fold`'s `made`, `added`, `together`, `there`; `fenwick`'s `before`, `empty`; `keyed`'s `parent`, `sound`, `closed`; `relation`'s
`among`, `absent`, `among_alike`, `counted`; `csv`'s `after`, `cut`; `exact`'s `along`, `meet`. A program may use them today, and once outside `next` they are promised. The language has no word for "seen by a claim, and not for use".

**Written twice.** Bytes a to h as a text: `texts.part`, and private in `show`, `json` and `web`, each with another answer for bytes that are none. A text between quotes: `show` and `json`, rightly two, by two grammars. `swap` in `heap`,
`ordered` and `random`. The heap's `Tree` in `heap` and `keyed`. `Weight` in `ways` and `road`.

## 5. The order

By `use`, and then by what blocks. Each line needs only the lines before it.

1. **`chars`, `algebra`, `power`, `occurs`, `ordered`.** All the others stand on them. Blocked by names alone: `algebra.split`, `ordered.part`; and by questions 4 and 6 for `power`, `occurs`, `ordered`.
2. **`heap`, `sequence`, `calendar`, `utf16`, `hex`, `format`, `matrix`, `ways`, `residue`, `fold`, `texts`.** Second programs, laws and times are there. Blocked by the names above; `fold` by its four `pub`s and its two comments; `texts` by being joined to
   `text`; `ways` and `utf16` by a time, which the rule asks at entering.
3. **`names`, `split`, `exact`, `console`.** `names` by its one record and `has`; the others by those before.
4. **`path`, `files`.** After `split`, `texts` and `sequence`. `os.ReadFile` and its three stay until the plain JVM is archived ([not-built](decisions/not-built.md)); `files` can leave before that, with both there.
5. **`web`.** Second program; Windows' time is owed, and waits for nothing else.
6. **`show`, `json`, `csv`.** One shape, `text(S, x)` and `read(S, s)`, changed this week; `csv` has the short row and two names. `json` lacks a second program, `show` and `csv` a week in which nobody changes them.
7. **What lacks a second program**: `ring`, `fenwick`, `union`, `keyed`, `list`, `reach`, `road`, `relation`, `rules`, `stat`, `random`, `ratio`, `units`, `formula`, `compare`, `prolog`, and `call`, `server`, `pool`. The program first, and by need: `reach`
   and `relation` before `road` and `rules`; `call` before the other two. `ratio` and `prolog` are slow as well, and `call`'s three wait for processes between threads, which may change what `pool` says of itself.
8. **`numeral`**, which nothing uses. Question 5.

What each costs is the same: its name in `lib/`, `examples/`, the tests, the harness and two documents, and an accept of a baseline in which names changed. Today `next/…` is written 177 times in `lib/`, 136 in 43 examples, 307 in the tests, 52 in the harness, 10 in
the specification and 3 in the book. So all of a line at once, by one script, and one accept.

## 6. Questions for hamza

**1. A file beside a program hides a library module of its name.** Tried: `desk.oro` says `use ring`, and a `ring.oro` of the person's own stands beside it: `module ring has no member new`. `next/` keeps that from happening; `list`,
`names`, `files`, `path`, `call`, `pool` are what people call their own files. *(a)* bare names, as `sort` and `int` are, and the refusal says which file it read and that the library has one of the name. *(b)* a folder for good, `use std/ring`, which `sort`
and `int` would then join. *(c)* the library first, and a file of the name refused. **Recommended: (a)**. A program's own file nearest is what every other name does, and the harm was the silence. Cost: a line in the loader's refusal, and a test.

**2. The table of names in §4**, taken whole? *Example*: `if open.holds(x)` becomes `if open.has(x)`, `csv.text(t, i, j)` becomes `csv.at(t, i, j)` and `csv.of(Spent, rows)` becomes `csv.text(Spent, rows)`. **Recommended: yes**, each before its module leaves,
since afterwards it is a decision. Cost: some 10 modules and the programs that use them; what is emitted changes in names alone.

**3. A theorem is `pub`, and a program may call it.** *Example*: `csv.after(q, b, t)` stands beside `csv.rows(t)` for whoever reads the module. *(a)* leave them, and a line in each module over them, "for a proof". *(b)* a word in the language, seen by
claims only. **Recommended: (a) now**; (b) is a word for seventeen names, and no program was wrong for the lack of it. Cost of (a): a comment in six modules.

**4. "A second program used it unchanged": does a module of the library count?** *Example*: `power` has no program and two modules, `chars` none and six. **Recommended: yes**, for a module is a harder user than a program, being proven of every set. Cost: none; without it `chars` cannot leave and nothing
after it can.

**5. `numeral` has no program and no user.** *(a)* a program that needs it, *(b)* taken out, *(c)* left in `next`. *Example*: `format.in_base(255, 2)` gives the text, and `numeral.digits(255, 2)` the table and the proof that there is one alone. **Recommended: (b)**, by the
rule that a module enters with the program that needed it; git keeps it. Cost: 54 lines and the parts of two tests that ask it. What is lost is the one place where a number's digits are proven to be its digits.

**6. Three small ones that belong to a neighbour.** `ordered` in `sort` (*example*: `sort.merge`, `sort.first`), `formula` in `units` (`use units (formula, unit)`), `occurs` inside `split` and `csv`. **Recommended: the first two yes; `occurs` stays a module**, used by two. Cost: `sort`'s
proof is loaded with `ordered`'s, and by each program that sorts; that is to be measured first, and if a program that sorts compiles 15% slower the answer is no.

**7. A row that is too short, read by a record.** *Example*: a sheet whose third row lacks its last field, `Category ∈ String`: `records` answers `""` there and says nothing. *(a)* as it is, as an empty cell is; *(b)* refused, `row 3: Category`, unless the field is an `Option`. **Recommended:
(b)**: a cell that is not there is what `Option` is for, and a missing column is refused already. Cost: a line in `csv`, and people's sheets that leave out their last commas are refused where the last column is a text.
