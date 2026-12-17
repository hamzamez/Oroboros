# What the compiler writes for your program

As an addition to the MIT license in [`LICENSE`](LICENSE): code from this repository that the compiler places in the
output of compiling your program, as source or as a binary, may be used, copied, modified and distributed for any
purpose, without the copyright notice and without the license's text.

The compiler copies code of this repository into what it writes: the library modules a program uses (`lib/`), the
definitions a target makes for the language's names (`targets/`, `targets/llvm/nat.oro`'s numerals among them) and the
runtime a target links. This permission covers that code where it is so placed, and nothing else; the repository itself
stays under [`LICENSE`](LICENSE), and [`examples/trp/`](examples/trp/) under its own (see its `NOTICE.md`).
