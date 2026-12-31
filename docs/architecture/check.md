# The check

`go run ./cmd/check` answers one question: **did this change break something that worked?** It is a Go program of its own, in
[cmd/check/](../../cmd/check/). The detailed rules, with their history, are in [gauntlet/check/README.md](../../gauntlet/check/README.md); this
page is the shape of it.

## 1. The flow

```
 go run ./cmd/check
        │
        ▼
 which files changed?  ──►  steps whose files did not change: earlier verdict reused
        │
        ▼
 the quick rules: does the tree break one of its own rules?     (from scratch only; seconds)
 vet, endings, gauntlet
        │  if one of these fails, stop here
        ▼
 emission: compile every program on every target
        │
        │  its output is read by ──► ir, assemble, eval
        ▼
 compiler, differential, book, tooling, acceptance              (at once, as memory allows)
        │
        ▼
 summary: pass, REVIEW or FAIL for each step, and the record saved in .check/verdict.json
```

The emission step runs alone when its result will be kept (`-accept`), when compile times are judged (`-timing`), or when little memory is free.
Otherwise it runs beside the others.

## 2. The twelve steps

The times are those of the full run of 2026-12-27, on the batch then waiting to be merged. Several steps wait for memory, and that waiting is in
their times.

| step | what it does | what it can catch | time |
|---|---|---|---:|
| `vet` | Go's own checker and formatter | careless Go | 10 s |
| `endings` | line endings, and the rules for CLAUDE.md | files a tool rewrote | 5 s |
| `gauntlet` | makes the benchmark files again and compares them | benchmarks timing old code | 12 s |
| `emission` | compiles every program on every target and compares with last time | any change in what the compiler produces | 16 min |
| `ir` | reads the finished IR again, verifies it, and prints each program from it | an IR that does not say everything | 9 min |
| `assemble` | gives every Windows file to `clang` | text that LLVM refuses | 1 min |
| `eval` | **runs** every proven function on test values | a proof of something false | see §5 |
| `differential` | builds and runs small programs on Go, JavaScript, Java and Windows | targets that disagree | 5 min |
| `compiler` | about 2,700 tests of the compiler and library | everything else | 2 h 7 min |
| `book` | runs every example of the book | a chapter that is no longer true | 5 min |
| `tooling` | compares hand-written declarations with the real Go, Java, browser and Windows | a wrong declaration | 17 min |
| `acceptance` | builds programs that use those declarations | declarations that cannot be used | 3 min |

## 3. The baseline: comparing with last time

This is the centre of the check. [gauntlet/check/](../../gauntlet/check/) holds what every program gave last time, on every target:

- its emitted code, byte for byte;
- or its refusal, word for word;
- and how much was proven of it.

The emission step compiles all of them again, 2,824 compiles tonight, and compares. A difference is not a failure. It is a **REVIEW**: somebody has
to look and say that the new result is right and no slower. `-accept "why"` then makes it the new baseline and records the reason. It is refused if
another step failed in the same run.

So a proof that becomes weaker, or a program that stops compiling, shows up at once, even if no test was written for it.

## 4. The compiler step: the tests

This is where the time goes. The tests are divided into groups, and each group is one process.

- **By measured time.** The check knows how long each test took before, and divides them so that the processes end at about the same time.
- **Short ones first**, so that a simple mistake is reported early.
- **Side by side where possible.** A test that changes nothing of its process runs with five others in the same one. A test that does
  change something, such as switching a fault on, runs alone in its process, because it changes the compiler for everyone there.

**Planted faults.** A test that always passes proves nothing. So for each rule there is a switch that breaks it on purpose, `PlantSomething`, and the
test must fail with the switch on. A full run plants the faults of the files the branch changed. A run with `-night` plants all of them.

**Random tests.** Some tests invent programs, claims and loops, and compare what they give with what they should mean.

## 5. The two judges

A compiler that is wrong can be wrong twice in the same way. So two parts of the check share as little as possible with what they judge:

- **`eval` runs what was proven.** For each function whose claims were all proven, it makes up inputs, runs the function, and looks at each claim. A
  claim that was proven and is false here means that a proof is wrong, or that the test was given a value the program never could. Tonight it ran
  23,339 functions for Windows and looked at 8 million claims.
- **[ir/judge](../../ir/judge/) reads the finished IR** and asks a reason for each range written in it, believing nothing the compiler said. A few
  have none yet. Their number may not grow.

## 6. What is not run again

Every verdict is remembered with a *key*, a hash of everything it depends on. If the key is the same, the verdict is used again.

| what | depends on |
|---|---|
| a step | the files it reads |
| a chapter of the book | that chapter, and the compiler |
| a test | its own code, the code it calls, and the target files it can reach |
| one program on one target | the compiler, the target, the library, and the program's folder |

A document like this one is read by no step, so changing it costs nothing.

**The weak point is "the compiler".** It is one file as far as these keys go. Change one line of it, and every key that has the compiler in it is
new, so nearly everything runs again, whatever the line did.

## 7. The ways to run it

| command | what it runs | when |
|---|---|---|
| `check` | what the change affects; tests of 2 s or more only if their own file changed | rarely needed |
| `check -only emission,ir` | those steps | after changing the compiler |
| `check -short` | every step, reusing nothing; of the compiler's tests, those the change reaches | once, before a merge |
| `check -short -accept "why"` | the same, and keeps the new baseline | a merge that changes what is emitted |
| `check -full` | the same, with every test | when what a change reaches is in doubt |
| `check -night` | `-full`, with every planted fault, all the random tests, and every run of each compile's claims (`ORO_FALSE=whole`), a tenth of them by day | a free night |
| `check -timing` | compile times only | a quiet machine |

A full run that **fails**, or is **stopped**, can be continued: the same command runs only what did not pass, and what the mend affects.

**Memory.** At the start the check takes what is free, less a quarter of the machine for its user, or a tenth with `-alone`, which says that nobody works at it. Each step and each group of tests must fit in that
before it may begin. If the total comes too close to the limit, the newest group is stopped and run again later. The check runs below normal
priority, so the machine stays usable.

A group **claims** a third more than the most its heaviest test was seen to hold. So the heavy tests are put in groups of their own, and the rest claim
little. It is not **granted** all of its claim. A group holds about half of it most of the time, and a dozen groups do not come to their most at once. So
the groups that run are counted together ([roomclaims](../../gauntlet/results/roomclaims-2026-12-31.md)):

- each for half its claim, or for what it holds now where that is more;
- and once, beside that, 0.35 of the root of the sum of their claims' squares: what they may stand above their means together.

A step or a gate cannot be stopped and run again, so it is granted its whole claim. This is what bounds the risk: whatever the steps grow to, stopping
groups makes the room, and a stopped group costs time and never a verdict. After each stop the check counts a group for a tenth more of its claim, and after
five for all of it.

The gates of §5 ask late and are long, so they take the next free place.

## 8. What is wrong with it

The run of 2026-12-27 took 2 hours 25 minutes. (Continued that night, with room for 14 GB where it had begun with 2.9, what was left took 59 minutes and used 62% of the processors.) What it measured:

- **It used 29% of the processors.** Added up over all of them, its processes waited 54 hours for memory. It began with room for 2.9 GB, and was
  never given more than 8 of the machine's 32.
- **The tests are 6 hours 7 minutes of work**, about 23 minutes if 16 processors shared it perfectly.
- **78 tests of a minute or more are 45% of that.** 1,782 tests of under three seconds are 6%.
- **It runs far more than the change can have affected.** This batch gave 396 differences in 2,824 compiles. The programs behind the other results
  were built, run and proven again, and nothing about them had changed.

What will be done, in this order (hamza, 2026-12-27: "I agree to the proposals in check.md, implement them"). Built so far: a part of the first (an ordinary
run keeps the result of a host build or of `clang` where its input is the same), the second ([stopped](../../gauntlet/results/stopped-2026-12-28.md)), and of the fourth what each group asks for
and how far a test may fill its memory ([testmemory](../../gauntlet/results/testmemory-2026-12-28.md), [testroom](../../gauntlet/results/testroom-2026-12-28.md)),
and the check's own `ir` step, 4.8 GB before and 0.6 now ([irstep](../../gauntlet/results/irstep-2026-12-31.md)):

1. **Ask what the compiler produces, and not whether the compiler changed.** Where a program's code is the same as before, do not run the program.
   Where a proof's question is the same and the prover did not change, do not prove it again. This removes work.
2. **Save each test's result when it passes**, so that a stopped run loses nothing.
3. **Prove each function of the library once in a run**, and not once for each test that uses it.
4. **Use less memory in each test process**, so that more can run at once.
5. **Decide a merge by what the change affects**, and leave the random tests and the run from scratch to the night. First, both run side by side for a
   few batches, to see that the short one misses nothing the full one finds.
   Built: `check -short` (`cmd/check/short.go`), which decides a merge since 2026-12-29 (hamza: "Yes to the short check"). Three full checks had said at their end which
   of their tests the short one would have run, and it missed none of their failures. When each test is asked is written in `gauntlet/check/when.txt`: in each merge, only where the files it is about
   or the code made from them change, or at night. Reckoned for the first batch it leaves out 11% of the tests' time ([short](../../gauntlet/results/short-2026-12-28.md)): most of the time is 2,400 small tests, asked in each merge.
