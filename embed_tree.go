//go:build tree

package oroboros

import "embed"

// Library is empty: the compiler is the tree's, and is told where its library lies (`-root`).
var Library embed.FS
