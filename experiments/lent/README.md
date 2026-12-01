# What a callback is lent: the programs of docs/callback-lent-research.md

Each was built and run on 2026-12-01. The target files here are research layers, over addresses, which only a target has
(finding 213): they stand for what is not built, and nothing uses them but these programs.

- `ref.c`: the C program doing all four messages; `who.c`: who can put what at `lParam`; `cost.c`: a read in place and a copy.
- `a/`: the readers that take an integer. `p` runs; `made`, `wrong` crash; `stale` prints `something else`.
- `b/`: `l` a kind of its own. Its target is the whole of `targets/`, with `LENT = host "LPARAM__*"` in minwindef, WNDPROC's
  and DefWindowProcA's `l` in it, and `a`'s layer reading a LENT. `wrong` crashes, `stale` prints `something else`.
- `c/`: the message a variant, over `a`'s layer.
- `d/`: the membership in the logic, all four messages, on both triples. `p` runs; every other program is refused.
- `sent/`: what a program sends. Over `targets/` as it is; and again with SendMessageA and PostMessageA `where 32768 <= m && m <= 49151`.
- `class/`: §12: a member sent to another class, the kinds (`k_right`, `k_wrong`, over a `targets/` with RICHEDIT), the dialog's bytes, the text with no 0.
- `audit/`: docs/win32-audit-2026-12-01.md's programs, each built at 870f707b; what the declarations refuse since no longer compiles.

A program is built with its layer before the built-in targets:

    go run ./cmd/build -target=windows -targets "experiments/lent/d/targets;targets" -path lib -o p.exe experiments/lent/d/p.oro
