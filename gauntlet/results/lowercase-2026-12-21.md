# The module's name, lowercase, 2026-12-21

hamza ran `go install github.com/hamzamez/oroboros/cmd/oro@latest` and Go refused it: *module declares its path as
github.com/hamzamez/Oroboros but was required as github.com/hamzamez/oroboros*. The download worked, GitHub serving the repository
under any case; the module's own name did not match, and Go's module paths are case-sensitive.

**What was done**: the module is `github.com/hamzamez/oroboros`, as Go spells a module (lowercase, the convention every published
module keeps), in `go.mod`, the baseline module's `go.mod`, 734 Go files' imports, the compiler step's test-weight table, and the
install lines of the README, chapter 0, CLAUDE.md, ADR 0259 and install-research. The repository's URLs (its Discussions and issues)
are unchanged: GitHub answers them in any case. No emitted text names the module, so the recorded baseline is unchanged.

**Paid**: one mechanical rename, its `gofmt` over the sources alone (a lowercase name sorts differently among imports), never over
recorded output. A clone made before it keeps working until it pulls, when its imports and its `go.mod` change together.
