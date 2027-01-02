# 0330 — Android gets class files, from a printer in the language

Date: 2027-01-01
Status: Accepted (hamza, 2027-01-01: "yes, I agree"). **Its item 3 and its prototype are built**: a printer may answer bytes, and a printer in the language writes class files of the nine programs of the gauntlet, 0.90 to 1.06 of `javac`'s time and one at 1.27 ([classfile](../../gauntlet/results/classfile-2027-01-01.md)). They are not yet run by ART, which is the condition left.
Follows: [ADR 0039](0039-the-targets-are-go-windows-android-and-the-browser.md), [0315](0315-a-target-names-its-own-printer.md). Supersedes [0004](0004-first-targets.md)'s choice of Java source for Android. The research: [android-research.md](../android-research.md), its candidate A2.

## Context

Android runs DEX, and every road to it that the SDK supports passes through class files: `d8` and `R8` take them and nothing else. The compiler writes Java source today, which `javac` makes class files of. That link is the one that adds nothing an Android build needs, and it costs: a statement where Java wants an expression
becomes a lambda, and each lambda a class. A class file of version 50, with no stack maps, was taken by `d8` and run by ART on 2026-10-05.

A target may name its own printer since ADR 0315, a program in the language, and the one that does writes GLSL. Nobody has written a whole application's target so.

## Decision

1. **Android's code is class files**, version 50, which `d8` takes. No Java source is made and no `javac` is run.
2. **Its printer is a program in the language**, named by the target's file, and no Go is added to the compiler for it.
3. **A printer may answer bytes.** `print` answers a text today, and a class file is none: `pub fn print(ir ∈ String) (result.Result(Array(0..255), String))` is the second form it may have.
4. **A host call is what the class file says it is**: an owner, a name and a descriptor, `invokevirtual java/io/InputStream.read ([BII)I`, out of a declaration's own parts and no template of text.
5. **The Java printer is the judge.** Every program of the corpus that both can write is run from both, and answers the same. When that holds, the plain JVM target and its printer in Go are archived.
6. **The first step is a prototype** on a few of the gauntlet's programs. It is dropped if `d8` refuses or slows its files, or if ART runs them slower than the Java version's by more than the noise, with no mend found.
7. **The first application uses Views.** They are classes of the SDK and ask for nothing but this.

## Why not

- **Java source** (ADR 0004): it works, and was at parity on 9 of 10 pairs on ART. It has Java's rules to get around, and a compiler in every build that Android does not ask for.
- **DEX directly**: a larger format, and `d8` is in an application's build for its libraries anyway.
- **Kotlin source, for Compose**: the slowest compiler of the four and the largest language to write. An application that needs Compose has a thin layer of Kotlin beside it; the first one shows whether it does.
- **A fifth printer in Go**: it would be faster, and an Android build takes seconds in `d8` and the signing. Whoever wants a target of their own cannot add to the compiler, and a whole one written from outside is what shows that they need not.

## Consequences

- **An application is an object whose methods the system calls** ([0284](0284-an-object-the-host-calls-is-a-record-of-functions.md), [methods-research](../methods-research.md)), built on Go for five interfaces. An `Activity` extends a class, and that is to be designed first.
- It is not expected to run faster than the Java version. What is bought is the build, and the calls with no template.
- Its tests need the emulator, or a phone.
