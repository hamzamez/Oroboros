# Two objects made alike were one, and a promise of one was a law: 2026-12-22

Found joining the eight branches of Go's library. **Two wrong answers.** The second is in main too; the first needs a pure maker and a writer of what it makes, `URL.Clone` and `net/url`'s setters, which no one branch had together.

    a = mk(3); b = mk(3); push(a)          a = mk(2)          // ensure size(r) == n
    same(size(a), size(b))                 push(a)
                                           two(a)             // where size(l) == 2

`same` claims its two numbers equal, and the program printed 4 and 3. `two` claims two elements, and the program printed 3.

## The causes

**A pure call is a function of its arguments, and which object it gives is no part of that.** The logic named a value by what made it, `mk(3)`, so two made alike were one, which is right of what is known of each as it was made. Once one is written the two differ, and
the name was the same. Now an object is named by its maker while nothing may have changed it since, and by its own value after (`apart`, `ir/epoch.go`). So was a `spec` read of two copies of a list that had grown between them: what never changes is the object asked of, and
what made it was given each argument as it was then.

**A law of what changes is no law.** `ensure size(r) == n` of a maker of one argument has the shape g(f(x)) = x, the inverse that `bytes_of_string(s) == b` states of a string, and `emit/hostlaw.go` read it as one: an equation true at any time. A string never changes and a list does.
It is a law where the answer is no object, and otherwise a promise of the object as it was made, met until a call may write it.

## What the fix refused, and what was missing

The name of an object inside a claim, `size(count(l))`, had to be the name its value has, or a guard on it was no fact of the next call's `where` (`TestAGenericTypeIsGos`). The four rules beside it were each a sentence the compiler did not read:

- **What a pure call makes is its caller's.** `ensure r ↦ _` was read of an impure call alone, so a `Rectangle` made by `image.Rect` was anyone's, and the next `Println` ended what was known of it.
- **An argument given back is stored nowhere**: `ensure x' ↦ _` was read for the objects that meet in a call, and not for whether another name may have it.
- **An element is its table's owner's**: `File.Decls(f)[i]` is a part of f, round a loop too, though the table is new. Where a table may be one object's or another source's, its element is a part of each that is known, and the function's own only where there is no other source. The first
  form of this left it a part of none, and `grow(ks[0])` ended nothing read of its object; found by asking what an older rule was still for (a handle read out of a window leads to its owner, 2026-12-20), which is deleted: every refusal it made is this one's.
- **A crash ends no window**: nothing follows a call into ∅ ([ADR 0090](../../docs/decisions/0090-a-function-into-the-empty-set-never-returns.md)).

## The tests

`TestTwoObjectsMadeAlikeAreTwo`, `TestALawIsOfWhatNeverChanges`, `TestAPureCallsNewObjectIsItsCallers`, `TestAnElementIsItsTablesOwners`, `TestACrashEndsNoWindow`: the false claims refused and the right programs accepted. Nine planted faults, each seen.
The second wrong answer was found by the third test: a case written to be refused was accepted.

## Paid and bought

- **Refusals changed**: the false proofs. Thirteen programs of the new library were refused by the window rule once the branches met: seven by a sentence their declarations did not say (a parsed file is new, a line reader keeps no entry), read in Go's source; four copy what Go keeps or may write (`mkcert`'s certificates, `godoc`'s lists);
  one reads a symbol before the section; one is the claim above.
- **Compiler**: about 110 lines, a rule of 20 deleted. **Language**: none.
- **Not built**: a sentence for a type whose objects never change, `image.Rectangle` or a compiled `Regexp`. Each maker says its answer is new, and each call given one that it keeps no part. An argument kept by the answer alone, `doc.NewFromFiles`' files, is anyone's.
- **A fact is asked of the whole function**: an object given away on its last line is anyone's from its first.
