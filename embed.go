//go:build !tree

// Package oroboros is what the compiler carries with it: its library and its targets, which are part of it as its passes are (ADR 0259). They are here because `go:embed` reads no folder above a package's own.
//
// Built with `-tags tree` a compiler carries none, and is told where they lie by `-root`: the check's, which compiles with the tree's own and keeps what it stores by the compiler's code alone.
package oroboros

import "embed"

// Library is `lib/` and `targets/`.
//
//go:embed all:lib all:targets
var Library embed.FS
