# A library fragment's host templates, by what each one is (ADR 0221 item 2), 2026-12-11

**Status**: §4's step 1 built ([jvmhand](../gauntlet/results/jvmhand-2026-12-11.md)), step 2 built with
[ADR 0222](decisions/0222-a-throwing-method-is-a-kleisli-arrow-and-its-run-is-the-targets.md)
([jvmthrows](../gauntlet/results/jvmthrows-2026-12-11.md)); ReadAt kept a template (its ByteBuffer keeps the lent buffer, P4).
Next step 3.

ADR 0221 item 2: a fragment calls its target's declared API, a `host` template the exception. 24 templates remain, all in the
JVM's, Node's and the browser's fragments (Go's and windows' call their targets' declarations already). Before any is moved,
what each one *is*: five classes, each decided by a different piece of algebra, and one fact about the targets that
decides the order.

## 1. The fact: no JVM or Node declaration is checked against its host

ADR 0022: a host declaration is written by hand and checked against the host by the generator. That holds for Go
(`TestHandDeclarationsAgreeWithTheHost`, the survey and Go's manifest), Win32 (`TestWin32DeclarationsAreTheirPrototypes`)
and the browser (`TestTheBrowsersDeclarationsAreItsInterfaces`, WebIDL and TypeScript's). The JVM's survey exists and emits
J (`gauntlet/stdlib/jvm.go` over `jdk/Dump.java`'s reflection, 222 files, module `java/java/nio/file` for `java.nio.file`),
but no hand declaration is compared with it: `targets/java`'s modules (`java/System.out_println`, `java/Math`) are named
for our use, not the host's. Node's survey (`jsdump.mjs`) records names, kinds and a lower bound on arity, no types,
and the machine has no second source (no `@types/node`).

So "a declaration of the target's, checked" is not yet a thing on the JVM or Node. Moving a template into `targets/java`
unchecked would only move it. **The first step is the JVM's check**: `handDeclared` entries with host `jvm`, a hand file at
the host's path (`targets/java/java/nio/file.oro`, module `java/java/nio/file`, as `targets/go/os.oro` is `go/os`),
compared name by name with the survey's.

## 2. The five classes

| class | what it is | the algebra | templates |
|---|---|---|---|
| A | a host call alone | a declaration in the target, checked; the fragment calls it | Getenv (JVM, Node), Args (Node), print's write and flush (JVM, Node, browser) |
| B | a call that throws, reified into `Result` | the exception monad T X = X + E: a throwing method is a Kleisli arrow A → T B, and `try { r = f(a) } catch (e) { … }` is its run, the isomorphism Kl(T)(A, B) ≅ Set(A, B + E). The same natural transformation at every such call, so stated once by the target (ADR 0190: a value reaches a host by a representation stated once), the declaration the call alone | ReadFile, WriteFile, ReadAt (JVM, Node) |
| C | a test of an error's kind | the retraction of an inclusion, NoSuchFileException ⊆ Exception, as Go's `x.(T)` is `go.as(I, T)` (golibmodel-2026-12-09): `instanceof` is its domain's characteristic function; Node's `e.code === "ENOENT"` a field read composed with the language's `==` | not_found?, exists?, permission? (JVM, Node) |
| D | a function the language owns, realized by the host | d, the total decode (ADR 0030), and the order on strings (ADR 0187) are language names; their host forms are realizations, `realize` in the target (ADR 0088), plan item 5's, not a library's | text_of (JVM, Node), compare_strings (JVM, browser) |
| E | the program's layout | the JVM's `main(String[] args)` is the entry point's parameter, which the program writer binds (`oroArgs`): a fact of the target's entry, not a host function | Args (JVM) |

Each class's count: A 7, B 6, C 6, D 4 (`text_of` on the JVM and Node, `compare_strings` on the JVM and the browser), E 1;
24 in all.

## 3. What each class needs

- **A** needs only §1's check: the declaration at the host's path, the fragment calling it (`lib/order/go.oro`'s shape).
- **B** needs the target to state the reification once: a declaration of a method `B m(A) throws` is
  `fn m(a ∈ A) (r ∈ result.result(B, error))` with the template the call alone, and the JVM target's one statement of how a
  call into `result(B, error)` is run when its host signals by throwing. Go's `(B, error)` is the same coproduct under
  another representation, a pair with `nil` the niche (ADR 0040), which the target already states once
  (`repr error niche`). The new statement is the representation's other half: how the pair is produced from a throwing
  call. An ADR, amending 0040's encoding for a host that signals out of band.
- **C** needs `java.is(e, T)`: the JVM's `instanceof` as a target operation over a class the declarations name, by
  golibmodel's construction (a static parameter T ⊆ the operand's set); Node's needs a field read of `code`, a declaration.
- **D** is plan item 5's: the JVM and JavaScript stating their realizations of the language's names. `text_of` is d, and a
  library fragment holding d's host form is ADR 0088's "until restated". Moved there, not to a declaration.
- **E** stays the target's own, declared in `targets/java` as the entry point's argument table (the one name whose
  implementation the program writer provides), its template the target's, not the library's.

## 4. The order

1. The JVM's hand-declaration check (§1), with the first module it checks: `java/java/lang/System`'s `getenv`, and
   `java/io/PrintStream`'s `write` and `flush` (class A on the JVM; `lib/io/java.oro`'s print over them, the UTF-8 bytes the
   language's `utf8_encode`, ADR 0187).
2. Class B by an ADR (the exception monad's run stated once by the JVM target), then `java/java/nio/file/Files` and
   `FileChannel`, and `lib/os/java.oro`'s three calls over them.
3. Class C on the JVM, `java.is`.
4. Node: its check needs a typed source the machine lacks (§1); set aside for hamza with its options.
5. Classes D and E with plan item 5.

## Time limit

Steps 1–3 by the end of 2026-12-12; if step 1's check cannot compare a hand file with the survey in a day (the survey's
names, a static method as a module function, a byte table's two readings), stop and record why.
