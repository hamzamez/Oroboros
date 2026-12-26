# COM's interfaces are drafted by their names, and the scheduled tasks are listed

*2026-12-26. [com-research](../../docs/com-research.md) §9, steps 3 and 5. The program is [examples/win/schedule.oro](../../examples/win/schedule.oro): every task Windows runs by itself, its path and what it is doing.*

```oro
(ts, _) = ITaskFolder.GetTasks(f, 1)
case ts {
    'none -> 0
    'some(ts) -> {
        (n, _) = IRegisteredTaskCollection.get_Count(ts)
        … (t, _) = IRegisteredTaskCollection.get_Item(ts, oaidl.int(i)) …
    }
}
```

It printed the 227 tasks in 154 folders that `schtasks` lists on this machine, with the same states, on x86_64 and on i686. No object, no name and no apartment is given back in the program: each is ended after its last use.

## What is built

1. **An interface is asked for by its name.** `gauntlet/stdlib/win32/interfaces.txt` names the ones wanted, and `wingen` reads each off the SDK's header: its GUID, its base, its methods in their places with their SAL. It writes a module an interface, with `Release` (`implicit`), `QueryInterface`, `of`, and its methods; and for a class, `new(a)`. The three written by hand in the step before are made by it now, and nothing in them is a person's.
2. **An interface is its base**, `axiom ITaskFolder ⊆ IUnknown`: any object is given where an `IUnknown` is asked for, which is what `of` takes. The order of the kinds was in the target already; the evaluator compared their names.
3. **A `BSTR` is a kind whose ending is `implicit`**, `bstr.Text`: `from(s)` and `read(b)`. What a method leaves in one is the program's, and it is freed after it is read.
4. **A `VARIANT` goes by value**, as a record: `oaidl.empty`, `oaidl.int(n)`. A method takes only the tags that hold no address, said once in the evidence and written into each `where`: a program cannot say *a text* with a number in it.

## What failed first

- **The first draft gave COM's rules to every function** that takes an object. `Release_Proxy` would have freed twice, and `SHSetThreadRef` keeps its object without a count of its own. The rules are of methods, where Microsoft states them; a DLL's functions stay left out.
- **A method that may answer no object was drafted as one that takes a null pointer**: `__deref_out_opt` says the first and was read as the second.
- **A method that leaves an `IUnknown` could not be loaded**, once a kind had kinds below it: its cell was read as Go's interface, a value of any of them.
- **A handle left through a pointer had no kind** once it was taken out of `'some`: a window's handle could be given where a menu's is asked for, and nothing said so. Found by the planted fault, which changed nothing. It is given its kind where the cell is read.
- **A module with a function named `string` could not say `String`** in a header, nor one with `int` say `Int`: the core's small word was looked for among the module's own. Any module had it, and it is mended for all of them; `array` and `map` stay refused as names, being the language's own.

## Tests

| test | sees |
|---|---|
| `TestTheScheduledTasksAreListed` | the program against `schtasks`, both triples, asked again where a task came or went between the two |
| `TestAnInterfaceIsItsBase` | a shortcut taken as an object; a window refused as one; the cell of an `IUnknown`; two planted faults |
| `TestAVariantIsGivenANumber` | the tag of a text with a number in it, refused |
| `TestAMethodIsThroughItsTable` | what the generator writes for an interface, a base's and a class's |
| `TestWin32sDraftsAreClangs` | the place and the type of each method, asked of clang on both triples |
| `TestASetOfTheLanguagesIsNoDefinitions` | the names, with its planted fault |

## Paid and bought

- **Bought**: an interface costs a line in a file. The scheduler's five came with their 37 methods; what a person wrote for this program is `VARIANT`'s record and two values, and `BSTR`'s two functions.
- **Compile time**: `schedule` 3.8 s for x86_64 and 4.0 s for i686, with the full check beside it; on a quiet machine, owed.
- **Code**: 13,824 bytes and 16,384. It runs in 0.3 s. Proofs: 37 of 37 operations, 13 of 13 loops.
- **Compiler**: 54 lines added and 7 removed, the faults' switches among them, and the generator's `com.go`, 255.
- **Language**: a definition may be named `string`, `int`, `bool`, `f64`, `option` or `buffer`, and the module still says those sets.
- **Emitted text of other programs**: none should change; the batch's check says.
- **A rule made less general**: none. One made stricter: a handle left through a pointer is of its own kind. No program of the corpus relied on it; the batch's check says.
- **Not built**: a text or a date in a `VARIANT`; a `VARIANT` answered; a method whose number is a floating-point one (a task's last run); an `HRESULT` as a `Result`, which is left as the integer and `hr < 0` asked; a second owner, `AddRef`; `IDispatch` by name. An object of the program's own, §9's step 6, is the next document's ([ownobject](ownobject-2026-12-26.md)).
