# Tables

Status: built, but for what §15 names ([ADR 0018](../decisions/0018-immutable-values-linear-buffers.md),
[0031](../decisions/0031-a-builds-result-is-a-product.md), [0052](../decisions/0052-a-buffer-is-a-state-binder-holding-a-table.md),
[0074](../decisions/0074-a-segment-is-its-function-restricted-wherever-its-table-is.md),
[0119](../decisions/0119-a-store-owes-its-tables-domain.md),
[0189](../decisions/0189-a-table-is-represented-position-by-position.md)). Rewritten in J 2026-12-12, section numbers kept; the document in the
notation J replaced, with the reasons each name and the memory model were chosen by, is in git at 5982cfeb. A block marked `oro` is read, and one with
an entry point compiled, by `TestTheSpecificationsBlocksAreJ`. Buffers as state are [local.md](local.md)'s, maps [maps.md](maps.md)'s.

```oro
fn dot(a, b) {
    loop i = 0, s = 0 {
        i < len(a) && i < len(b) -> again(i + 1, s + a[i] * b[i])
        else                     -> s
    }
}

export fn f(a ∈ Array(0..99)) (Int) {
    evens = array { 2 * k : k ∈ 0..len(a) - 1 }
    dot(a, evens)
}
```

`evens` takes no memory: it is a rule, and the loop computes each element where it reads it.

---

## 1. A table is a function on 0..n−1

`Array(V)` is the functions from [0, n) to V, n any natural: a length and a value at each index (Σ(n). [0, n) → V). It is one point of data.md §1's scale of
domains. So reading is application, the index's bound is the domain's, and two tables of one length that agree at each index are one table.

**It is given in two ways, which are one value**:

| | | memory |
|---|---|---|
| a **graph** | `array { e₀, …, eₙ₋₁ }` | its size |
| a **rule** | `array { e : k ∈ 0..n-1 }` | none, until something must hold it |

## 2. The surface

| J | |
|---|---|
| `array { a, b }` | a graph |
| `array { e : k ∈ 0..n-1 }` | a rule, e of k (`#table`, its size and the function); `_` for k where e does not read it |
| `t[i]` | the element at i |
| `len(t)` | n |
| `t[lo:hi]`, `t[lo:]` | a segment, `array { t[lo + k] : k ∈ 0..hi-lo-1 }` |
| `alloc(t)` | the same table, held in memory |
| `var b := t` | a buffer that starts as t ([local.md](local.md)) |
| `b := t`, for a `var` b | b holds the value t; the first store into b goes into a copy of it, and t stays as it was |
| `b[i] := v` | a store |

Everything else, a sum, a reversal, a zip, is a program's or a library's.

### 2.2 `alloc`

It says where the memory is spent: `alloc(t)` is t, computed once and held. Of a table that is held already and cannot change it is that table. Of a buffer it is a
copy, its elements as they are now. A rule read many times whose element costs something is what it is for; the compiler holds a rule itself only where it must, at
an entry point's result and at a host's argument ([ADR 0115](../decisions/0115-a-rule-at-an-exports-boundary-is-its-extension.md), 0176).

### 2.3 `len`

The number of elements, of a table of tables the number of its rows.

#### 2.3.1 How long a table can be

`len(t)` is a word of the target, and no more than the target says (`axiom ∀ a ∈ Array(A) : len(a) <= N`): 2³¹ − 1 on the JVM, the address space on windows. It is a fact of every table, so a
counter up to a length is proven in the word.

### 2.4 A buffer's scope

`var b := array { 0 : _ ∈ 0..n-1 }` opens a scope to the end of its block, where b may be written; the block's value is a table again, or another value. The core's form is
`#build`, a size and the function of the buffer, which no program writes. Several buffers of one block are alive together.

### 2.5 What a scope gives

One of its buffers, frozen; a value with no buffer in it; or a product of these:

```oro
fn digits(n ∈ 0..) {
    var d := array { 0 : _ ∈ 0..19 }
    loop k = 0, m = n {
        k < 20 && m > 0 -> { d[k] := m % 10; again(k + 1, m / 10) }
        else            -> (d, k)
    }
}

export fn digit_sum(n ∈ 0..2^62) (Int) {
    (d, k) = digits(n)
    loop i = 0, s = 0 { i < k && i < len(d) -> again(i + 1, s + d[i]); else -> s }
}
```

**The freeze copies nothing** (ADR 0031), since at the scope's end the buffer is the one reference to its memory and no store can name it after. Three refusals make that so, and one rule:

| | refused |
|---|---|
| **S** | a store into a table |
| **R1** | a buffer inside another value that leaves: a table's element, a function |
| **R3** | a read or a store through a buffer an inner scope gave away |

**R2**: a buffer given twice, `(b, b)`, is frozen once and is one table with two names, where nothing is stored after it. With a store after it, it is the version before the store, and is refused as one read (ADR 0205, P3).

What is known of each component, a length, the range of its elements, is known of the name it is received by.

## 3. Reading is application

### 3.1 Why

A table is a function, so `t[i]` is its value at i, and a rule and a graph are read by the same text: `alloc` changes where the memory is and no other line. A table of tables is read
`t[i][j]`.

### 3.2 In a program's code

`t[i]` and `f(x)` are two notations, so a reader knows which is meant; a string is no table, and is not read by an index ([strings.md](strings.md)).

### 3.3 How a table is held is the target's, measured

Go's slice, the JVM's array, JavaScript's typed array or `Array` by element, a length and its elements in one region on windows. Its elements are held position by position
([integers.md](integers.md) §1d): a byte where every element is proven one, a word, two words, the host's integers. A table of tuples or records is their components one after
another.

## 4. Reading a rule

```
array { e : k ∈ 0..n-1 }[i]    =    e with i for k                      β-tab
array { e₀, …, eₙ₋₁ }[k]       =    eₖ                                  k a number written out
array { t[k] : k ∈ 0..len(t)-1 }    =    t                              η
```

(In the core a rule is `table`, which no program writes.)

**A rule is of the state it is bound in.** `t = array { x + k : k ∈ 0..3 }` of a cell x is the table of what x held there, whatever is written to x after, as
`array { x, x + 1, x + 2, x + 3 }` is; over a buffer written before the read it is refused, the old contents being in no copy, and `alloc` keeps one
([ADR 0253](../decisions/0253-a-table-by-a-rule-is-of-the-state-it-is-bound-in.md)). A function, `fn(k) { x + k }`, reads x when it runs.

So a rule read by a loop is the loop with the rule's body in it, and a chain of rules, a slice of a slice, is one addition. η holds because no table changes: a copy of one and the one
are the same value.

## 5. Sets and claims

### 5.1 `Array(V)`

Its elements' set is a claim of each: `t ∈ Array(0..9)` is ∀ k ∈ 0..len(t)−1 : t[k] ∈ 0..9, owed where a table is given for it and known in the body
([ADR 0170](../decisions/0170-a-tables-set-is-a-formula-at-a-call-and-in-a-body.md), [claims.md](claims.md)).

### 5.3 One set of elements

An index known only at run time reads an element nobody can name, so every element is of one set. `array { 1, "two" }` is refused; a tuple holds the two.

## 6. Bounds are the domain

`t[i]` asks 0 <= i and i < len(t), proven where it is written or the program is refused, as a store's index is. There is no check at run time and no value out of range: Go would stop,
the JVM throw, JavaScript answer `undefined` and windows read whatever is there.

```oro
export fn at(t ∈ Array(0..255), i ∈ 0..) (0..255) { if i < len(t) { t[i] } else { 0 } }
```

Known without being said: a rule's binder is in its range in its body, a loop's counter by its guard, and a literal's length.

## 7. A table of constants

A table whose elements are all constants is the program's one copy, in its read-only data, made by nobody ([ADR 0209](../decisions/0209-a-table-of-constants-is-static-data.md)). A rule is
not written out so: computing a cheap element costs less than loading one (staticdata-2026-08-20).

## 9. Memory

**A table never changes.** A buffer changes inside its scope, has one name at a time, and is a table after it. A rule says each element by its index, which is a gather; a store writes at an index
computed from the data, which is a scatter, and no rule says one: that is what buffers are for (the sieve, a histogram, sorting in place).

The heap has no cycles, so a target without a collector releases each table at its last use ([ADR 0096](../decisions/0096-a-values-storage-is-chosen-by-size-class-and-released-at-its-death.md)).

## 10. What each target emits

| | Go | the JVM | JavaScript | windows |
|---|---|---|---|---|
| a table | `[]byte`, `[]int`, … | `byte[]`, `long[]`, … | `Uint8Array`, `Array`, … | a region, its length in front |
| `t[i]` | `t[i]` | `t[i]` | `t[i]` | a load |
| `len(t)` | `len(t)` | `t.length` | `t.length` | a load |
| `var b := array { 0 : _ ∈ 0..n-1 }` | `make([]T, n)` | `new T[n]` | a zeroed array | a zeroed region |

No target declares a table: it is the language's, and each printer knows its host's.

## 14. Three questions programs ask

### 14.1 A function in a table

Refused where its index is known only at run time: a function is a value of staging ([callbacks.md](callbacks.md) §1). `if` or `case` chooses between two.

### 14.2 One element changed

`array { if j == i { v } else { t[j] } : j ∈ 0..len(t)-1 }` is the table with v at i, and costs nothing until it is held. Many changes are a buffer's:

```oro
export fn with(t ∈ Array(0..99), i ∈ 0.., v ∈ 0..99) (Array(0..99)) where i < len(t) {
    var b := t
    b[i] := v
    b
}
```

copies t once, or not at all where nothing else holds it.

### 14.3 A fresh buffer is zero, and a table does not grow

`array { 0 : _ ∈ 0..n-1 }` as a buffer is the host's zeroed memory, with no loop to fill it, and every element never written is 0. It is the language's guarantee
(`gauntlet/differential/cases/build-zero.oro`).

`0` says the table is of numbers, and which of their sets is what is stored in it. A table of another set is made of a value of that set: `false`, `""`,
`(0, 0)`. A product of zeros is the product's zero, so it has no loop either; `""` is filled by one. A text stored in a table made of `0` is refused, since what was never written would read as `""` where the program says 0.

A table has the length it was made with. Where the size is not known, count first and then write, or make the buffer as long as it could be and give its segment:

```oro
export fn small(t ∈ Array(0..99)) (Array(0..99)) {
    var out := array { 0 : _ ∈ 0..len(t) - 1 }
    n = loop i = 0, k = 0 {
        i < len(t) && k < len(out) -> {
            if t[i] < 10 { out[k] := t[i]; again(i + 1, k + 1) } else { again(i + 1, k) }
        }
        else -> k
    }
    alloc(out[0:if n < len(out) { n } else { len(out) }])
}
```

### 14.5 A segment

`t[lo:hi]` owes 0 <= lo, lo <= hi and hi <= len(t), and is a rule: read in a loop it is an addition. Given to a host it is the host's own view, `t[lo:hi]` on Go, no element copied, which is safe
because the table under it never changes (ADR 0074).

A segment is its table and two ends, so three laws copy nothing ([arms](../../gauntlet/results/arms-2026-12-23.md)):

| | |
|---|---|
| a part of a part | `t[a:b][c:d]` is `t[a+c:a+d]` |
| a choice of parts | `if c { s[l:h] } else { t[m:k] }` is the part from `l` or `m` to `h` or `k` of the chosen table; a table whole is `t[0:len(t)]` |
| a loop's variable | a choice between what it enters with and what each round brings, so `again(s[1:len(s)])` changes a number |

```oro
fn first(q ∈ Nat, t ∈ Array(0..255)) { if q < len(t) { t[0:q] } else { t } }      // at most the first q

fn holds(t ∈ Array(0..255), x ∈ 0..255) (Bool) {                                   // t in ascending order
    loop s = t { len(s) == 0 -> false; else -> {
        m = len(s) / 2
        if s[m] == x { true } else { if s[m] < x { again(s[m + 1:len(s)]) } else { again(s[0:m]) } }
    } }
}
```

What a part holds is what its table holds between its ends, and is asked so: `b[1:n]` of a table in `Array(0..99)` is in it.

## 15. Edge cases, and what each says

Each answer is the compiler's, asked 2026-12-12.

| written | answer |
|---|---|
| `a[0]`, of a table that may be empty | *"a[0] is an indexing, and 0 < len(a) does not follow"* |
| `array { 1 }[1]` | *"its index is outside it"* |
| `t = array { 1, 2 }; t[0] := 3` | *"what is written here is a table, a value, which never changes: make it a buffer where it is bound, `var t := …`"* |
| `array { k : k ∈ 1..4 }` | *"a table's index ranges over 0..n-1, so its binder's set starts at 0"* |
| `array { 1, "two" }` | *"a table's elements are of one sort"* |
| `array { }` | the empty table, of length 0 |
| `(b, b)` of one buffer, from a scope | one table, with two names |
| a table of integers past the word, answered by an entry point on windows | refused at the operation that leaves the word: its caller is C's, which has none |

**Not built**: a buffer that grows; a copy of a table into a buffer by the host's own copy where that is faster, an element at a time today.
