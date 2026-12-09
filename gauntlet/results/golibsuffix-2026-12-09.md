# index/suffixarray by a program: Lookup is the occurrence set, decided by counting, 2026-12-09

**What it was.** A package new to the coverage list, chosen by its algebra: a suffix array is a permutation, and Lookup an
interval of it.

**The algebra** (suffixarray.oro's header).
- **A suffix array** of t is the permutation SA of [0, len(t)) that sorts t's suffixes in the order on B*.
- **Lookup is one interval of it.** The suffixes that begin with p share that prefix and the order is lexicographic, so they
  are contiguous. `Lookup(p, -1)` is {i : p is a prefix of t[i:]}, found by two binary searches and given in no documented
  order. `Lookup(p, n)` for n ≥ 0 is at most n of them.
- **An Index is the pair (t, SA)**: New keeps t (its Bytes, a window), and Read ∘ Write is the identity on what Lookup answers.

**How the program compares two sets without building one.** Let L be Lookup's offsets and N the scan's. Sorted, L is strictly
increasing, so its elements are distinct. Each is an occurrence, so L ⊆ N. A scan counts |N|. Then |L| = |N| with L ⊆ N and L
distinct gives L = N, and the scan's set is never made.

## Measured: the program's laws, Go the oracle

`gauntlet/stdlib/acceptance/suffixarray.oro`, and `suffixarrayReference` in golib_test.go, over "banana bandana".

| law | printed |
|---|---|
| \|L\|, \|N\| and L's distinctness and membership, for "an", "ana", "band", "a", "x" | 4 4 true · 3 3 true · 1 1 true · 6 6 true · 0 0 true |
| Lookup(p, 0) is empty, Lookup(p, 1) at most one | 0 true |
| Bytes is the text | true |
| the Index written and read back into a zero Index answers "an" alike | 4 4 true |

"ana" has 3 occurrences that overlap (1, 3 and 11): the suffix array counts every occurrence. The program's 60 operations and
30 loops are all proven.

## What failed first

- **A guard on one read reaches another only through a name.** `l[k] <= 64 && at(t, p, l[k])` was not proven at the call's
  `l[k]`, so the element is now bound once, `v = l[k]`.
- **A sorted buffer's elements are the word's.** `sort.Ints` takes `Array(Word) linear`, so after it the elements' set is the
  word's, and the call `at(t, p, v)` owed `v ≥ 0`. A guard states it. The sort keeps the multiset, so the elements' set before
  it could be kept: a law of `sort.Ints` the declaration does not state (`ensure` over a buffer's elements, ADR 0177's form),
  noted.
- **The host check refused a narrowed table element.** `Array(0..2^63-1)` as Lookup's result is not accepted as inside Go's
  `[]int`, though a scalar's narrowed range is, so the result is `Array(Word)`.
- **`Index.new`, the zero Index for Read**, the struct literal `new(suffixarray.Index)`, is a name the host has none of. The
  survey generates no constructor for a struct with no exported field, so it is exempted with that reason.

- **A host's formula needs its sentence.** Lookup's `ensure n >= 0 ⇒ len(r) <= n` is a formula of the logic, believed of the
  host, so it needs its row in `host-ensures-evidence.txt` (ADR 0145's L5): Go's "Lookup returns an unsorted list of at most n
  indices". The check's tooling step refused it until the row was written.

## Paid and bought

| | |
|---|---|
| compile time, run time, code size | the acceptance program only; no corpus program changed |
| compiler, language lines | none |
| declarations | index/suffixarray: `Index`, `New`, `Index.new`, `Bytes`, `Lookup`, `Write`, `Read` |
| coverage | 1,734 of 2,285 → 1,740 of 2,292 (the package's 7 names join the list; 6 declared) |
| rule made less general | none |

## Not built

- FindAllIndex: its answer is a table of a regexp's match pairs, a table of tables.
- `sort.Ints` keeping its buffer's element set (a permutation keeps the multiset): an `ensure` the logic could state.
- A narrowed element range at a host's table result, accepted by the host check as a scalar's is.
