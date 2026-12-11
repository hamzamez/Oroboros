# 0222. A throwing method is a Kleisli arrow of the exception monad, and its run is stated once by the target

Date: 2026-12-11
Status: Accepted (by the algebra, ADR 0221's item 2; fraghost-research §3, class B)

## Context

A fallible host call is a partial map, and the language receives it as a total one into a coproduct,
`result.result(B, error)` (ADR 0040). Go's host gives the coproduct as a pair, `(B, error)` with `nil` the niche, so a Go
declaration's template is the call alone (`os.ReadFile(${name})`) and the target states the niche once
(`repr error niche host expr "%s == nil"`). The JVM's host signals failure out of band, by throwing, so each JVM fragment's
template wrote the catch itself: `try { ${r}0 = Files.readAllBytes(Path.of(${path})); ${r}1 = null; } catch (Exception
$oroE) { ${r}0 = null; ${r}1 = $oroE; }`, the same text around three different calls in `lib/os/java.oro`, and none of the
calls a declaration of the target's checked against the host (ADR 0221 item 2).

## Decision

1. **A method that throws is a Kleisli arrow A → T B of the exception monad T X = X + E**, and catching is its run,
   the bijection Kl(T)(A, B) ≅ Set(A, B + E), the same natural transformation at every such method.
2. **A declaration says what the host says**: `throws` after its header, its template the call alone, its result the
   coproduct `result.result(B, error)`:
   `pub fn readAllBytes(p ∈ Path) (r ∈ result.result(Array(0..255), error)) throws { host expr "java.nio.file.Files.readAllBytes(${p})" }`.
3. **The target states the run once**, `repr throws host expr "…"` with `${call}` the declaration's call, and the loader
   composes the two: the declaration's form is the run with its call substituted, its results the run's destinations.
   On the JVM: `try { ${r}0 = ${call}; ${r}1 = null; } catch (Exception $oroE) { ${r}0 = null; ${r}1 = $oroE; }`.
   A declaration marked `throws` on a target that states no run is refused, naming the missing statement.
4. **The check compares the call**: a `throws` declaration agrees with the survey's declaration of the same member with
   its result's success component, B, against the host's return type.

## Why not

- **The catch in each declaration** (today's form): the run written at every call, n copies of one natural transformation,
  and the call inside it hidden from the check.
- **`try` as a function over a thunk**, `java.attempt(fn() { Files.readAllBytes(p) })` through a callback parameter (ADR
  0143), Haskell's `try :: IO a -> IO (Either e a)`: no new word, but the host refuses it. A Java lambda implementing
  `Supplier.get` may not throw a checked exception, so `readAllBytes` inside one does not compile; the run must be
  syntax around the call, which is what a template is.
- **A Java-specific loader rule** recognizing `try { … }` templates: a list of cases where the algebra has one transformation.
- **Catching `Throwable`**: an `Error` (out of memory, a stack overflow) is no value of the call's coproduct; `error` is
  `Exception` on this target (targets/java/java.oro), and the run catches what `error` holds.

## Consequences

- `lib/os/java.oro`'s ReadFile, WriteFile and ReadAt become calls of `Files` and `FileChannel` declarations at the JDK's
  paths, checked; the run is in `targets/java/java.oro` once.
- Node's `fs` calls throw too, and its run is `try { … } catch (e) { … }`, the same statement, when Node's declarations are
  checked (fraghost-research §1).
- The emitted text is today's: the run with the call substituted is the template it replaces.
