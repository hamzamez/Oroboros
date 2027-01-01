# The target file

Status: built ([ADR 0006](../decisions/0006-ir-file-format.md), [0020](../decisions/0020-uniqueness-on-parameters.md),
[0022](../decisions/0022-host-declarations-are-written-by-hand.md), [0070](../decisions/0070-a-header-is-the-callers-view-of-a-borrow.md),
[0088](../decisions/0088-a-target-states-its-realizations-and-a-host-operation-is-declared-as-it-is.md),
[0191](../decisions/0191-what-a-call-is-lent-is-a-formula.md), [0220](../decisions/0220-a-target-file-is-the-static-level-run-as-phase-0.md),
[0222](../decisions/0222-a-throwing-method-is-a-kleisli-arrow-and-its-run-is-the-targets.md),
[0226](../decisions/0226-a-target-states-its-residues-its-shift-and-its-equalities.md)). The file a person writes to say what a host offers: data, read before any
program, with no line of the compiler's code. Rewritten in J 2026-12-12, section numbers kept; the document in the notation J replaced is in git, at 5982cfeb. A block marked
`oro` is read by `TestTheSpecificationsBlocksAreJ`. What a target is, and how its files come together, is [target-system.md](target-system.md)'s; what a declaration means,
[theories.md](theories.md)'s.

```oro
module go/encoding/hex {
    use result

    pub fn EncodeToString(src ∈ Array(0..255)) (r ∈ bytestring) pure ensure len(r) == 2 * len(src) {
        host expr "hex.EncodeToString(${src})" import "encoding/hex"
    }

    pub fn DecodeString(s ∈ bytestring) (result.Result(Array(0..255), error)) {
        host expr "hex.DecodeString(${s})" import "encoding/hex"
    }
}
```

---

## 1. What a file holds

| a line of the target's own | |
|---|---|
| `backend js` | its code generator, one of the compiler's ([target-system.md](target-system.md) §1.1) |
| `printer "../toglsl.oro"` | in its place, the program in the language that writes its code (the same) |
| `glue win32` | another target's declarations, with these |
| `set Int = host "int"`, `set Array(A) = host "[]${A}"` | how a set of the language is written (§2) |
| `repr …` | how values are held (§2b to §2e) |
| `axiom ∀ a ∈ Array(A) : len(a) <= 2^31-1` | a length's bound |
| ``realize `+` = go.`+` checked lang.add_exact`` | what computes an operation of the language (§9) |
| `axiom S ⊆ T` | a host's set given where another is wanted (§2a) |
| `build "go build -o %s %s"`, `artifact "main.exe"` | how what is emitted becomes a program |
| `triple "x86_64-pc-windows-msvc"`, `cpu`, `runtime` | a machine's, on the LLVM layer ([llvm.md](llvm.md)) |
| ``window `windows/winuser`.GetMessageA``, ``console `windows/processenv`.standard`` | the calls that make a program a window's, and those that make it a console's ([ADR 0264](../decisions/0264-a-windows-program-opens-no-console.md)) |

| in a `module go/strings { … }` | |
|---|---|
| `set Builder = host "*strings.Builder"` | a host's type |
| `set int32 = -2^31..2^31-1` | a name for a set |
| `fn f(…) (R) clauses { host … }` | a host's operation (§3) |
| `fn f(…) (R) { e }` | an operation the target makes, in the language |
| `window f`, `console g` | which of the module's own calls wait for a window's messages, and which use the console: a library's `provides` says it here ([ADR 0264](../decisions/0264-a-windows-program-opens-no-console.md), item 5) |
| `MaxRune ∈ set { 1114111 } = host "utf8.MaxRune"` | a host's constant |
| `fn size(a ∈ S) (0..2^63-1)` | a fact's name, known only where a host gives it |
| `module Builder { … }`, `axiom Builder ⊆ Writer` | a set's operations, another's with them |
| `use result` | what its headers name of other modules |

A file may hold any of these in any order, and a target's files are one file cut anywhere.

### 1a. A module in a module

`module go/encoding/hex { module InvalidByteError { … } }` is `go/encoding/hex/InvalidByteError`, and may be written apart by its path.

### 1d. What a program may name

What is marked `pub` in a module. The rest is the target's: an operation with a protocol a program could break, a search that must be closed, is used by the target's own definitions and is hidden behind
them.

## 2. Sets

`set F64 = host "float64"` gives the host's spelling of a set, written as it is in headers and declarations of what is emitted. A host's type belongs to its module, `go/io.Writer`, and has one declaration. The language's
`Array(A)`, `Map(K, V)` and `cell(A)` are spelled once, at the target's root; a host that writes no types spells none.

`Any` is the host's value of every type, Go's `any`, and no set of the language's.

### 2a. `axiom S ⊆ T`

`` axiom `go/os`.File ⊆ `go/io`.Reader ∩ `go/io`.Writer `` says a file goes where a reader is wanted. What is emitted is the value as it is, the host making any change itself. The relation is reflexive and transitive, and is not deduced from
the operations two sets share: it is said, and for Go the tooling has Go's own compiler confirm each. `axiom Any ⊆ go.Value` says every host value goes into Go's empty interface.

### 2b. How a table's integers are stored

`repr 0..255 host "byte"`: the narrowest that holds every element is taken, the widths in the order written. A host that cannot hold 0..255 in its byte as it is, the JVM's being −128..127, says how it reads and writes one:
`repr 0..255 host "byte" read "(${x} & 0xFF)" write "(byte) ${x}"`. A value outside a table is in a word whatever its range.

### 2c. A length's bound

`axiom ∀ a ∈ Array(A) : len(a) <= N`, where the host has one of its own, the JVM's 2³¹ − 1.

### 2d. Integers past the word

`repr big host`, where the host has them, their operations declared (`big+` and the rest); the LLVM layer has none and the language's own are used ([integers.md](integers.md) §1b, §1c).

### 2e. A shift for a division

``repr shift 63 by go.`>>`, go.`&` ``: on 0..2⁶³−1 the host's shift is the quotient by a power of two and its mask the remainder, so a division proven to be of a natural is one. JavaScript's says 31. The LLVM family states
none: LLVM does it.

## 3. A host's operation

`fn f(params) (result) clauses { host KIND "template" import "…" }`.

### `expr`

A value. `${x}` is the argument at x, written as an expression and in parentheses where it needs them. The template is the host's call and no more: a conversion the host's types ask for is in it, `uint64(${x})`.

### Several results

`(n ∈ 0..2^63-1, r ∈ result.Result((), error))`, a result the host's call gives each. A failure the host gives as an error beside the value is one, a `Result` ([errors.md](errors.md) §4).

**A `host stmt` has no value of its own.** Its result is `()`, or the set of its first argument, which is what is read after it, `Any` or ∅; another is refused where it is declared ([stmtvalue](../../gauntlet/results/stmtvalue-2026-12-24.md)).

### `throws`

A method that throws is marked `throws`, its template the call alone and its result a `Result`; the target says once how such a call is run, `repr throws host expr "try { ${r}0 = ${call}; … }"` (ADR 0222), and beside it how one that answers nothing is, `repr throws host stmt "try { ${call}; ${r}0 = null; } …"`, for a
method declared `(result.Result((), js.Error)) throws { host stmt … }`.

### What a call does to what it is lent

```oro
module go/encoding/hex {
    pub fn Encode(dst ∈ Array(0..255) inout, src ∈ Array(0..255)) (n ∈ 0..2^63-1)
            where 2 * len(src) <= len(dst) ensure len(dst') == len(dst) && n == 2 * len(src) {
        host expr "hex.Encode(${dst}, ${src})" import "encoding/hex"
    }
}

module go/strconv {
    pub fn AppendInt(dst ∈ Array(0..255) inout, i ∈ -2^63..2^63-1, base ∈ 2..36) (dst' ∈ Array(0..255))
            ensure len(dst') > len(dst) {
        host expr "strconv.AppendInt(${dst}, int64(${i}), ${base})" import "strconv"
    }
}
```

| written | the call |
|---|---|
| `b ∈ Array(V) inout` | writes b, in place |
| a result `b' ∈ Array(V)` | gives back other memory in b's place, as an append does |
| `b'` in `ensure` | is b after the call |
| `x ∈ S inout` | writes a cell ([local.md](local.md) §5) |
| nothing, the operation not `pure` | may write the table it is given, so that is the program's to spare |
| `ensure x' == x` | leaves x as it was |
| `ensure x' ↦ _` | keeps no part of x |
| `where x ↦ _` | takes x, a host object, and does not give it back: a program gives it up once, on every path, and reads it no more ([lock](../../gauntlet/results/lock-2026-12-22.md)) |
| `ensure t.l ↦ _`, `where t.l ↦ _` | the same, said of a part of a C struct that it answers or is given: a texture's `id`; the part is of a kind ([ADR 0305](../decisions/0305-a-c-struct-owns-what-its-parts-own.md)); `t'.l ↦ _` of a struct it writes in place, and with `where t.l ↦ _` beside it, it takes the one that was there and puts another |
| `ensure (r != 0 ⇒ h ↦ _)` | gives what it leaves in the cell h, or in a struct's part, where its answer r is so: a comparison of r with a number, or several with `&&` and `\|\|`. A path that knows r is not owes nothing, and has nothing to give up ([ADR 0306](../decisions/0306-what-a-call-gives-it-gives-where-it-succeeded.md)) |
| `ensure k ↦ x && x' == x` | gives k, a host object that holds the table x: the host reads x until a call takes k ([ADR 0292](../decisions/0292-what-a-view-holds-is-said-and-a-pure-function-may-end-one.md)), as below |
| `ensure r ↦ _` | gives memory no one writes after; without it a table it answers is a **window**, the host's to write again ([ADR 0191](../decisions/0191-what-a-call-is-lent-is-a-formula.md)) |

### What an answer holds

    pub fn prepare(w ∈ mmeapi.HWAVEOUT, sound ∈ Array(0..255)) (k ∈ Option(Queued), r ∈ mmsyscom.MMRESULT) … ensure k ↦ sound { … }
    pub fn unprepare(k ∈ Queued) () { … }        // its last call takes k, `where k ↦ _`

`k ↦ sound` says that k is new, and that it has the sound's permission until a call takes it. The right of `↦` says what is held, and nothing else: what k is used with, its device, is in k itself, one word or a record of several. In a record, a pair or an `Option`, what is
held is by the parts some call takes. So of a program:

- the table is read while k is held, and no store is made in it, by any of its names, a call that may write it included;
- k is given up once, on every path, and used no more, as anything a call gives is ([lock](../../gauntlet/results/lock-2026-12-22.md));
- after that the table is the program's, to write or to be given back. Its storage is given back after k's end and not before;
- a definition that answers such a k says so in its own header, `ensure k ↦ x`, and is refused where it does not.

**In a cell of the program's state**, `s.playing ∈ Option(Queued)`, the cell is `'none` or has what it names, wherever a function of the program's may begin. So what it has is taken out, `s.playing := 'none`, and ended after; the cell is asked what it has before it is written over;
and what was read out of it is read again after a call that may run another of the program's functions. A table held by what is put there is kept until the program ends.

The declaration is refused where nothing takes k, where x is no table, where the call is `pure`, and where `x' == x` is not said: a host that writes what it holds, as a recording does, is not built.

### A kind the compiler ends

    pub fn free(b ∈ Text) () implicit where b ↦ _ { … }                              // how one ends
    pub fn AddRef(p ∈ IUnknown) (q ∈ IUnknown) implicit ensure q == p && q ↦ _ { … }  // how one is had twice

`implicit` says that the compiler may write the call. A program that has such a value says nothing, and nothing of it can be forgotten:

- **the ending** is written at the value's last use on every path, and no later: after the call, or as an arm that does not use it is entered. An arm that only stops the program, an `abandon`'s, ends nothing;
- a value a host may answer as NULL is asked first, but where the path knows;
- **the program may write it too**, and its call is then the last use, which is how a value is held longer. What reads the value after it is refused, as for anything taken;
- **a second owner** is made where a value is given away, by `where p ↦ _`, by a choice or by a loop's round, and is used after, and where what is given away was only lent to the function. A kind with no such call has one owner, and the program that needs two is refused;
- put in a cell of the program's state, the value is the cell's: what the cell had is the program's to end, as above.

Refused where the target loads: `implicit` on a call that is neither of the two, or of anything beside one host object, or that is `pure`; an ending, or a sharing, said twice for one kind; a sharing where nothing ends the kind; and either said by a module that does not declare the set, for it would change every program that uses it.
Such a call is not `pure`, so it is never dropped, merged, moved or made twice ([views](../../gauntlet/results/views-2026-12-26.md)).

### A result's set

`(0..64)` is known of what the call gives. A host's operation has no body to derive it from, so without it nothing is known and nothing may be computed of it in the word.

### `stmt`

A statement, whose value is `()`, or what the header lends.

### `call`

A C function, by its prototype: `host expr call WriteFile(h, s, len(s), &n, NULL) stdcall lib "kernel32"` ([llvm.md](llvm.md) §6).

### `where` and `ensure`

What a call asks, proven at each, and what is known after one whose `where` was proven. An `ensure` a host makes is its documentation's sentence, kept with it in the tooling.

### `optional`

After a parameter's set, and after each one's that follows it: a call may leave it out ([ADR 0280](../decisions/0280-a-hosts-function-may-be-given-fewer-arguments.md)).

    pub fn open(url ∈ String optional, target ∈ String optional) () { host stmt "document.open(${url}, ${target})" }

`document.open()`, `document.open(u)` and `document.open(u, t)` are the host's calls with as many. In the text those that may be left out are the last before a `)`. A conjunct of `where` or `ensure` that names one is not there when it is not given.
What the call answers, `throws` and `pure` hold at every count: where the host's do not, there are two declarations.

### `index`, `variadic`, `comma_ok`, `niche`

A read of a container the host may drop its own check of; a host's list of arguments, given as a table ([variadic.md](variadic.md)); an `Option` the host gives as a value and a flag
([typevalues.md](typevalues.md) §7); and one it gives as a value kept apart ([errors.md](errors.md) §4.2).

### What a target may not declare

A construct of the language: `if`, `loop`, `array`, a set's former. It spells the sets and computes the operators, and declines none.

## 4. No new construct

A template says no binder and no path of control, so what has either is the language's, or the code generator's.

## 5. `pure`

The call is a function of its arguments and does nothing else, so it may be computed once or not at all ([effects.md](effects.md) §3). Not said, it is taken to do something: slower, and never wrong.

## 6. `import`

What the emitted file must name for the template to mean what it does, gathered from the operations a program uses.

One package or several, `import "flag" "time"`, where the printer imports each: Go's template names any packages its text spells
(`flag.Duration(${name}, time.Duration(${value}), ${usage})`), and LLVM's names its further module lines. A JavaScript or Java
template names one, and a second is refused there, not dropped (surveyk-2026-12-21).

### 6a. `lib`

The library a C function is in, `lib "user32"`: which DLL the name means, and not merely one that has it. The import library a link reads is made from these lines of the program's own calls
([ADR 0169](../decisions/0169-an-import-library-is-a-function-of-the-program.md)).

## 7. What its author promises

Nothing here is proven. Each is checked where a checker can be had, against the host's source, its types and its compiler (`gauntlet/stdlib`), and is otherwise believed:

1. the template is the host's, in the place its kind puts it;
2. the sets are its types';
3. `pure`, `ensure` and what is said of memory are true;
4. the import and the library are the ones meant;
5. an operation the language is computed by is the language's, where its sets say;
6. a library's operation given by a host computes what the library's definition does.

## 8. What is not in the file

Registers; which of two ways is faster, which is measured and kept in `gauntlet/results/`; a declaration that holds under a condition; an operation with several headers.

## 9. `realize`

``realize OP = A, B wrap W checked C``: A computes the language's OP, as it is or as a term over the host's operations; B is taken instead where its sets hold what is known of the operands and the result
([ADR 0225](../decisions/0225-a-realization-holds-where-its-result-is-in-its-codomain.md)); W where the result is asked `mod` the machine's width
([ADR 0226](../decisions/0226-a-target-states-its-residues-its-shift-and-its-equalities.md)); and C under `-checked`, which stops where A would leave the word.

```oro
realize `+` = js.`+` checked lang.add_exact
realize `&` = js.and_s53, js.and, js.and_u32
realize eq_string = js.eq_string
```

## 9b. The loader's words

What a line becomes when it is read, in messages of the compiler's own and in its tests, and in no file: `const` a host's constant, `implements` an `axiom S ⊆ T`,
`underlying` the integers a host's named type is over, `link` the libraries every
program is given, `big`, `limbs` and `shift` the subjects of a `repr`, `big+` and its like the host's operations on integers of any size, `text-grow`, `concat!`, `concat-char!` and `text-grown` a text written at its end (ADR 0295), `text-shared` the text that a table which changes no more is, and the backends `go`, `js`, `java` and `llvm`.

## 10. Edge cases, and what each says

| written | answer |
|---|---|
| an operation of the language that no `realize` names | refused, naming it, when the target is loaded |
| `${y}`, no parameter y | refused: a hole of nothing |
| a set in a header that no module gives | *"which is no set"* |
| a header and no body, in a target that no glued file completes | *"requires …, and no fragment defines it"* |
| `throws` on a target that says no run | refused, naming `repr throws` |
| a word of the notation J replaced | refused, with J's |
