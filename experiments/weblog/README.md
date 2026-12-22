# weblog: a program the compiler does not finish

[weblog.oro](weblog.oro) is a reader of web server logs, 307 lines on 25 modules of Go's packages. It is here and not in `examples/` because its compile does not end in nine minutes, and the check would compile it on
every target. [request.oro](request.oro) is its line's reader cut out, where one definition's claim is enough. What was measured is in [weblog-2026-12-22](../../gauntlet/results/weblog-2026-12-22.md).

They go to `examples/lines/` when they compile.
