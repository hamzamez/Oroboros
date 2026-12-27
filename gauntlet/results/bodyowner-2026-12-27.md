# What a body gives, takes and holds is found, as its sets are

2026-12-27, after [closedwin](closedwin-2026-12-27.md). A definition's body is compiled once in a program of 300 statements or more, and its header is inferred: the sets of what it is given and of what it answers. That a handle it answers is its caller's to close was no part of it, so the body was refused, and opened at each of its calls.

## The algebra

A body's triple in separation logic has three things that no set says, and each is found where the body is refused without it:

| the body | its triple | the refusal that shows it |
|---|---|---|
| `fn opened() (HANDLE) { … CreateFileA(…) }` | `{emp} h = opened() {h ↦ _}` | what it was given is not given up here |
| `fn shut(h) { CloseHandle(h) }` | `{h ↦ _} shut(h) {emp}` | what it gives up is not its own |
| `fn part(h) { … a view of h … }` | `{emp} g = part(h) {g ↦ h}` | the answer is read after what it is of has ended |

What is given may be given under a tag, as a host's call gives it where it succeeds (ADR 0306): `'some(h)`, `'ok(h)`. The body then owes nothing, and its callers owe what the declaration of a host's function would have them owe. Nothing is written by a program, and a definition that writes `ensure r ↦ _` is read as it was.

A body whose loop calls one that is hidden can count past every word. What the loop calls is opened first, and the body stays.

## Measured

142 Windows programs, before and after, on a machine in use:

| | before | after |
|---|---|---|
| bodies opened | 95 | 36 |
| programs compiled the old way after an attempt | 28 | 25 |
| lines of LLVM | 832,609 | 826,634 |

No program's outcome changed. 21 programs' text did: `expenses` 60,679 to 59,696 with none of its five opened, `web` 8,777 to 7,808 with none of twelve, `devices` 2,915 to 1,986, `relay` 5,975 to 5,311. `schedule`, `events`, `measure` and `squeeze` were compiled the old way and stand now. Two grew: `serves` by 242 lines and `pe` by 23.

## A judge of what lies between a body and its caller

Two of the faults of closedwin were of a table or a text a body answers, and only a Windows program built and run could show them. The run with storage (`ir/heaprun_test.go`), which says of each cell who gave it back, now runs programs with every body apart: eight forms of an arm's answer in 10 s, none used after its end, given back twice or lost, and with the fault of the kept text it says so (`TestWhatABodyApartMakesIsGivenBackOnce`).

## The words of a table a body answers

The same run on the whole corpus, every body apart (276 programs, 519 entries, 3,567 runs, 13 min): no storage used after its end or given back twice, and 15 programs that lose some. Twelve of them lose the words of `os.Args()`: a body that answers a table of texts, whose caller gave back the table and kept every word, for it saw no one put them there. Compiled whole, the caller saw it.

It is the question a message already answers. A function now says, of each table of texts it answers, that every word in it is the table's own (`Prim.Words`, `ir/answerwords.go`): moved in or a literal's, none given to what keeps it, and nothing answered beside the table a part of it. Its caller then has the table as it has a message's. And a second loss was found under it, in the whole form too: an EMPTY text that has storage, what a loop answers that grew it by nothing, was skipped as a literal. The term that ends a word asks already whether the word is the program's data, so the test of its length is gone.

100,000 calls of a function that answers a table of one to three texts, private memory before and after, KB:

| compiler | whole | bodies apart |
|---|---|---|
| main (898c3067e) | 452, 572 | 448, 568 |
| the batch of closedwin | 448, 568 | **804, 34,948** |
| now | 456, 464 | 452, 460 |

So from the merge of closedwin until this one a Windows program of 300 statements or more that calls such a function often grows: 0.34 KB a call here. `TestTheWordsAFunctionAnswersAreGivenBack` runs six such functions with storage, and two faults: one that says nothing of the words, which are lost, and one that says it always, where a word answered beside its table is read after its end. That last function keeps its words: a word of two answers is neither's.

## What failed first

- A table that a function reads was taken for one it writes, since every table given to a function of the program was taken for a buffer.
- A cell at its zero was read as holding what the body had been given.
- A text that calls something with a stop of its own was "no function", and a claim that names it was refused. Whether a body does nothing but answer is asked of it as it is written.

## Paid and bought

| | |
|---|---|
| bought | 59 openings of 95; 5,975 lines of LLVM |
| compile time | owed, on a quiet machine: the two sweeps ran under different loads |
| run time | owed; opened bodies are what changed |
| proofs, refusals | no outcome changed over 142 programs |
| the compiler | ir/bodygives.go, and eval/bodies.go's search for the three |
| the language | nothing |

## Not built

- A slot *taken* under a tag: `traced`'s `named(h ∈ Option(HANDLE))`.
- What a body asks of a text or a number it is given, found as what it answers is: `nulfree(name)`, a divisor that is not 0.
