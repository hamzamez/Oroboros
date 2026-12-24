# COM: an object the host gives, counted

*2026-12-24, for hamza. A design, nothing built. It rests on [ownership-research](ownership-research.md) §4 and §5, [ADR 0261](decisions/0261-a-call-is-one-triple-and-the-frame-is-its-consequence.md) (what a call gives and takes), [ADR 0146](decisions/0146-a-handle-is-a-host-type-and-a-failed-calls-handle-is-its-niche.md) (a handle is a kind)
and [ADR 0284](decisions/0284-an-object-the-host-calls-is-a-record-of-functions.md) (an object of the program's is a record of functions).*

**The answer in short.** An interface pointer is a handle of a kind, and a method is a C function whose address is read out of the object. Each reference is a resource with one owner, so the ownership table already says when to release it. A program that makes a Windows shortcut, saves it, loads it and reads its target back **runs today** (§2), its methods declared by hand as LLVM's text.
What is to be built is the declaration's form, the generator that writes it from the SDK, the release written by the compiler, and, last, an object of the program's own. No word is added for a program to write, and one line to a target's file.

## 1. The program

`lnk FILE.lnk` says what a shortcut points to. As it should read:

```oro
use io
use os
use result
use windows/objidl/IPersistFile
use windows/shobjidl_core/IShellLinkW
use windows/shobjidl_core/ShellLink
use windows/winerror

fn target(path ∈ String) {
    try link = ShellLink.new(), file = IPersistFile.of(link), _ = IPersistFile.Load(file, path, 0) {
        var b := array { 0 : _ ∈ 0..259 }
        try _ = IShellLinkW.GetPath(link, b, IShellLinkW.SLGP_RAWPATH) { result.'ok(IShellLinkW.text(b)) }
    }
}

export fn main() {
    a = os.Args()
    if len(a) != 2 || !nulfree(a[1]) { ignore(io.print_line("lnk FILE.lnk")) } else {
        case target(a[1]) { result.'ok(t) -> ignore(io.print_line(t)); result.'err(e) -> ignore(io.print_line("lnk: " ++ winerror.said(e))) }
    }
}
```

One object is asked for two of its interfaces, each step may fail, and nothing says `Release`. In C each step that fails must give back what the steps before took. `said`, a failure's text by `FormatMessageA`, and `text`, UTF-16 to a text, are two small definitions that are not there yet.

## 2. What was tried

A module of my own beside the program, nothing in the tree changed. A method is written as the instructions it is:

```oro
pub set Link = host "IShellLinkA*"
pub fn SetHotkey(self ∈ Link, k ∈ 0..65535) (r ∈ -2^31..2^31-1) ensure self' ↦ _ {
    host expr "%t${#} = load ptr, ${self}\n%s${#} = getelementptr ptr, ptr %t${#}, i64 13\n%f${#} = load ptr, ptr %s${#}\n … call i32 %f${#}(${self}, i16 %k${#}) …" }
pub fn Release(self ∈ Link) (r ∈ 0..2^32-1) where self ↦ _ { … }
```

| program | outcome |
|---|---|
| make a link, set its path, ask it for `IPersistFile`, save; make another, load, read the path | right; the counts said 1 and then 0 |
| the count: `AddRef`, `Release` | 2, 1 |
| an object made and released in each of three rounds; one used through a loop; one replaced by the next in each round; one answered by a definition | right, the count 0 at the end of each |
| `Release` left out, on every path or on one | **refused**: *what com.Alone gives is not given up on every path* |
| the object used after `Release`, or released twice | **refused**: *is read after com.Release, which takes it* |
| objects in a table | refused: *it is read out of a table, whose other readers have it* |
| **`Release` left out, the object having come through a `Result`** | **accepted, and it leaks** |

So ADR 0261 is COM's rule for a client already, but for the last line. Two smaller things stopped it: `ensure p ↦ _` is refused of a result the call writes through `&p` (*it is no result of its*), which is how every COM function answers an object, so I gave it a second name (`Alone`, `getelementptr` by 0); and the text above is x86_64's alone, i686 wanting its convention on the call.

## 3. What it is

**The object.** An address whose first word is the address of a table of functions, each taking the object first. An interface I is a signature Σ_I = { mᵢ : Aᵢ → Bᵢ } **with an order**, for the place in the table is the method's name to the machine. An interface that extends another begins with its methods, so Σ_IUnknown, three methods, is a prefix of every one.
It is methods-research §3's object, read from the other side: a state nobody sees and one step for each method.

**The references.** With n references out, the object holds n tokens (Bornat, Calcagno, O'Hearn and Parkinson 2005):

| | |
|---|---|
| `AddRef(p)` | {tok p} → {tok p ∗ tok p} |
| `Release(p)` | {tok p} → {emp} |
| a method, or an argument `[in]` | {tok p} f {tok p}: lent |
| a result, `[out]` or returned | {emp} f {tok r}: new |
| `[in, out]` | {tok x} f {tok x'}: the old one is taken and a new one given |

These are Microsoft's own rules for reference counts, line for line. **The row for `[in]` holds even where the host keeps the object**, since it then takes a token of its own by `AddRef`. So in COM nothing is unsaid: every interface argument says `ensure p' ↦ _`, and a declaration can be made from the direction alone.
That is a better host than Win32, where 1,915 declarations do not say.

**`QueryInterface`.** Fix an object o, and let I(o) be the set of its interfaces. The rules are that I(o) never changes, that asking for any member of it from any other succeeds, and that `IUnknown` is always answered with the same address. So the relation *J is answered from K* on I(o) is reflexive, symmetric and transitive, an equivalence with one class, and `IUnknown`'s address is the object's name. For a program:

- `J.of(p)` is `'ok` for the same J each time it is asked of one object. It is not `pure`: each answer is a new token;
- **two references are the same object when their `IUnknown`s are the same address**, and not when the references themselves are. So `==` on two of a kind would answer something else than what is asked, and is refused, `same(p, q)` in its place.

**When a reference dies.** `Release` answers a count that Microsoft's page says is not to be relied upon, and `QueryInterface`'s page says that an object with something to do at its end that a client must know of gives it a method of its own. **So the contract itself makes a release unobservable**, and a death is the table's to place: at the last use, on every path (§8, question 1).
A second owner is an `AddRef`, which is contraction with the host's own count. Neither is then in a program.

## 4. How a type is declared

**Nothing of COM is in the compiler** (hamza asked, 2026-12-24, whether this was a general rule of a target or a patch for COM; the first version of this section, a line `repr T com "IID" BASE { … }` from which the compiler made `Release`, `AddRef`, `QueryInterface` and the places of the methods, was a patch). A kind of any host's may state its two
structural rules, and the rest is declarations as they are:

```oro
module IShellLinkW {
    pub set IShellLinkW = host "ptr"  ended by Release  shared by AddRef      // the spelling is to be decided
    fn Release(p ∈ IShellLinkW) (r ∈ basetsd.ULONG) where p ↦ _ { host expr call p[0][2](p) stdcall }
    fn AddRef(p ∈ IShellLinkW) (r ∈ basetsd.ULONG) ensure p' ↦ _ { host expr call p[0][1](p) stdcall }
    pub fn SetHotkey(p ∈ IShellLinkW, wHotkey ∈ minwindef.WORD) (result.Result((), winnt.HRESULT)) ensure p' ↦ _ { host expr call p[0][12](p, wHotkey) stdcall }
}
```

- **`ended by F`** is weakening: an owner nobody uses again is given to F, at the last use, on every path. Linear logic allows it of no resource by itself (Girard 1987), so a kind that does not say it is **linear**, as today: the program gives it up, and forgetting is refused. A kind that says it is affine. Rust's `Drop` is this, and Perceus's `drop` with F for `free`.
- **`shared by G`** is contraction: where two owners are wanted, G makes the second. A kind that does not say it has one owner, and a second is refused, or moved. Rust's `Clone`, Perceus's `dup`.
- **It serves whatever a host counts or gives back**, none of it COM: `BSTR` ended by `SysFreeString`, COM's texts by `CoTaskMemFree`, GDI's brushes and pens by `DeleteObject`, a loaded module `shared by` nothing and ended by `FreeLibrary`; and, on LLVM, a C library's own `X_ref` and `X_unref`.
- **What is checked when the target loads**: F takes one object, gives it up (`where p ↦ _`), and owes no other `where`; G is lent one and answers nothing else of note. **Of a program**: each owner is ended once on every path and not used after, which is the ownership table and W11, W19 as they are. **What is believed**: that the host's F does what it says, as every declaration is;
  a planted fault that forgets one is seen by the host's own count.
- **When a kind may say `ended by`**: where its ending tells the program nothing, as `Release`'s. (`DeleteObject` fails on a brush still selected into a device context, so GDI's kinds may say it only when `SelectObject`'s header says that the context holds what is selected: *k ↦ brush*, [ownership-research](ownership-research.md)'s third row.) A file's closing can fail, and a device context is one of a few, so theirs is no late and silent ending: such a kind stays linear, and the program writes it. That is Rust's lesson with files, whose `Drop` loses the error.

**A method is a call through an address**: `call p[0][12](p, …)`, the function read from the object's table, at a place that is written. The generator counts the places from the header, and the check asks the header again with `offsetof`. The form is C's own and no COM: a function from `GetProcAddress`, a library's struct of functions.
**`QueryInterface`** is a declared function, and `IPersistFile.of(p)` a definition over it in that kind's module, with its own IID. A base's methods are declared in each module, written by the generator; a program does not see the difference.

A `coclass` is a module with one definition, `new`, over `CoCreateInstance`: `CLSID_ShellLink`, and the interface the SDK's file gives it.

**What gives it, on this machine.** The SDK's headers write each interface for C as a struct, `IShellLinkWVtbl`, whose fields are the methods in order with their SAL: the same clang that gives `gauntlet/stdlib/win32` its rows reads these, and the order is then *checked*, `offsetof` against the place in the list, as the layouts are. The IDL beside them has what the headers lose, the `uuid`, the base, the `coclass`, and which way each argument goes.
There is no Win32 metadata here (`Windows.winmd` is WinRT's), and none is needed.

A script over the SDK's 561 IDL files finds 5,623 interfaces and about 31,000 methods. About 5,100 methods take a `BSTR`, 2,600 a `VARIANT`, 2,200 a UTF-16 text and 700 a floating-point number; most of the first two are of Internet Explorer's document. It is a count by pattern, not a parse. So **not all of it is to be drafted**: an interface is declared when a program wants one, by the generator asked for it by name.

## 5. What is given and answered

**`HRESULT`.** The sign is failure. A function whose answer is an object is a definition over the raw call, and tests the object, not the code: by COM's memory rules a function that fails sets it to NULL.

```oro
pub fn new() (result.Result(IShellLinkW, winnt.HRESULT)) { (p, hr) = create(…); case p { 'some(q) -> result.'ok(q); 'none -> result.'err(hr) } }
```

Where nothing else is answered it is `if hr < 0`. A success that says something, `S_FALSE` of an enumerator's `Next` for *no more*, is said by that method's own header, `(Option(T), …)`: no general rule gives it, and the generator leaves such a method's answer as the integer until a person has read its page.

**Memory.** Three allocators, each a kind whose death is its own function, by §5 of ownership-research:

| | who frees | its death |
|---|---|---|
| `[in]` text or table | the program, whose it is | as ever |
| `[out]` text (`LPOLESTR *`) | the program | `CoTaskMemFree` |
| `BSTR`, `[in]` | the program | `SysFreeString` |
| `BSTR`, `[out]` | the program | `SysFreeString` |

A **`BSTR`** is UTF-16 with its length before it. A program never has one: a parameter is a `String`, made by `SysAllocStringLen` and freed after the call; a result is copied to a text and freed. Its length is kept, so U+0000 is allowed and no `nulfree` is owed. UTF-16 that is no text, a lone surrogate, is refused by a total decode, as `go.text` does for Go's bytes.

A **`VARIANT`** is a sum with its tag written by the host: 0 *empty*, 3 a 32-bit integer, 8 a `BSTR`, 9 an object, 11 a Boolean, and some twenty more. It is a variant of the language with an arm for what is not read:

```oro
set Variant = 'empty ∪ 'int(winnt.LONG) ∪ 'text(String) ∪ 'bool(Bool) ∪ 'object(IDispatch) ∪ 'other(0..65535)
```

Read by copying out, then `VariantClear`; written by the same table. Its layout differs between the triples (24 bytes and 16), which the draft now leaves out for that reason. Nothing in §1 needs it.

## 6. One thread

A program is one thread, its processes too. So it is **one single-threaded apartment**: `CoInitializeEx(0, COINIT_APARTMENTTHREADED)`, called once before the first object is made. The compiler does not know it: `CoInitializeEx` answers an `Apartment`, and what makes an object asks for one, `ShellLink.new(com)`, so a program that forgot it is refused. (The first version had the compiler call it.) By the apartment's rule every call comes to that thread. So the program's functions never overlap (ADR 0267), and its counts need no atomic operation.

**The price is that waiting must let messages through.** Such a call is a window message, delivered when the thread asks for messages. COM asks while a call of the program's to another apartment runs. Nothing does while the program sleeps or reads a file, and an object that waits to be called then waits for ever. A `receive` that has nothing to do must therefore wait by `MsgWaitForMultipleObjects` and dispatch what comes.
And a call of the program's may be entered again during another, as a window's procedure is: what is known of a cell its functions write ends at every call that may let messages through, the rule ADR 0133 has.

*Not* the multithreaded apartment: calls would come on threads of the host's, which our emitted code has none for.

## 7. An object of the program's own

ADR 0284's record, with nothing new to write. XmlLite reads its input from an `ISequentialStream`, which a program can be:

```oro
try reader = xmllite.CreateXmlReader(), _ = IXmlReader.SetInput(reader, record {
    Read  : fn(pv) { … the next bytes of standard input into pv, and how many … },
    Write : fn(pv) { (0, winerror.E_NOTIMPL) }
}) { … }
```

Each function owes its method's header, read from the other side. The generated object is the address of `{ table, count, what the functions capture }`, the table a constant. **Its first three methods are nobody's to write**: `AddRef` and `Release` are what the kind says shares and ends it, so the compiler makes them, a count up and a count down, for any kind that says so; `QueryInterface` is a definition of the kind's module over the names it answers to. At 0 the captures die, each by its kind, as what is in any container does.

So the count answers what a kept object could not on windows: *who gives it back*. The host does, by the last `Release`. An object that answers an object ([answered-objects-research](answered-objects-research.md) §5, which waits for this) is the same thing again. A cell the functions write must still be `main`'s.
What is never released is a cycle, an object whose captures hold the host's object that holds it. COM leaks it in every language, and a person breaks it with the host's own `Unadvise` or `SetInput('none)`.

## 8. What the compiler lacks

1. **`ensure p ↦ _` of a result written through `&p`.** Wanted by any Win32 function too.
2. **A gift that passes through a variant is still owed**: §2's last line, a leak accepted. W19 loses it at the join.
3. **A call through an address**: `call p[0][k](…)`, on both triples.
4. **`ended by` and `shared by`** on a host's kind, and their checks at the load.
5. **A death that is a call**: `Release` placed by the ownership table, which has been asked only of storage. The kind says what its death does, and here it is a call.
6. **UTF-16 at a C call**: a text to a table of 16-bit words with its zero, and back. The table itself passes today (§2's `Load`).
7. **An object made on windows**: a constant table of functions, and a count.

## 9. The order

| | what | ends when |
|---|---|---|
| 1 | items 1 and 2, by themselves | §2's module needs no `Alone`, and its last line is refused |
| 2 | items 3, 4, 6; `IUnknown`, `IPersistFile`, `IShellLinkW`, `ShellLink`, by hand | §1's `lnk` runs with `Release` written, on x86_64 and i686, and the places are checked against the header |
| 3 | the generator, asked for an interface by name | the three written by hand come out of it the same |
| 4 | item 5, after ownership-research's steps 2 and 3 | `lnk` as §1 has it; a planted fault that forgets a release is caught by the count at the end |
| 5 | `BSTR`, then `VARIANT`, by a program that lists the scheduled tasks | it prints what `schtasks` does |
| 6 | item 7, and the wait of §6 | §7's reader, over standard input |

Step 2 alone gives programs COM, with the refusals of §2 to keep them right.

## For hamza

1. **Who writes `Release`?** The compiler, hamza 2026-12-24, if the solution is general. It is §4's: a kind states how it ends and how it is shared, and no name of COM's is in the compiler. **Asked: is that agreed**, and its spelling.

   ```oro
   try link = ShellLink.new(com), file = IPersistFile.of(link) { … }      // both are ended at their last use, on every path
   ```

2. **`J.of(p)`, for `QueryInterface`?** It reads *the IPersistFile of link*, and the kind asked for is the module's, so no program holds an IID. **Recommended.** The other is the host's name, `IUnknown.QueryInterface(link, IPersistFile.IID)`, whose answer's kind would depend on a value, which no header here can say.

3. **Is COM next, or after ownership's steps?** Steps 1 and 2 of §9 need none of them, and `lnk` runs in its longer form. Step 4 does. **Recommended: ownership's three wrong answers first**, then §9 in order.

## References

Girard, *Linear logic*, 1987, and Reinking, Xie, de Moura and Leijen, *Perceus*, 2021, as [ownership-research](ownership-research.md) cites them. 
Microsoft Learn, read 2026-12-24: *Rules for managing reference counts*; *Rules for implementing QueryInterface*; *Memory management rules*; *Single-threaded apartments*; *Allocating and releasing memory for a BSTR*. The SDK 10.0.26100.0: `ShObjIdl_core.idl` and `.h`, `objidl.idl`, `Unknwnbase.idl`. Bornat, Calcagno, O'Hearn and Parkinson, POPL 2005, as [pointers-research](pointers-research.md) cites it. ADR 0084 item 13; [lock-research](lock-research.md).
