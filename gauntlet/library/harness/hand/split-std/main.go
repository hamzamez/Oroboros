// split by Go's strings, which asks nothing of the pieces before it joins them (oro/split.oro).
package main

import (
	"strings"

	"library/hand/bench"
)

func main() {
	bench.Fields(strings.Split, func([]string, string) bool { return true }, strings.Join)
}
