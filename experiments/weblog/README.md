# weblog: a program that waits for the order on strings

[weblog.oro](weblog.oro) is a reader of web server logs, 307 lines on 25 modules of Go's packages. Its compile did not end ([weblog-2026-12-22](../../gauntlet/results/weblog-2026-12-22.md)) and now does, in 30 s ([bigcompile-2026-12-23](../../gauntlet/results/bigcompile-2026-12-23.md)): it is refused, since nothing says that `order.compare_strings`, which its report sorts by, is an order. [request.oro](request.oro) is its line's reader cut out, which compiles.

They go to `examples/lines/` when they compile.
