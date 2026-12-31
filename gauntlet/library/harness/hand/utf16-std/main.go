// utf16 by Go's unicode/utf16, which goes by a table of characters; it has no units as bytes, so those are by hand (oro/utf16.oro).
package main

import (
	"unicode/utf16"

	"library/hand/bench"
)

func main() {
	bench.Units(func(s string) []uint16 { return utf16.Encode([]rune(s)) }, func(u []uint16) (string, bool) { return string(utf16.Decode(u)), true })
}
