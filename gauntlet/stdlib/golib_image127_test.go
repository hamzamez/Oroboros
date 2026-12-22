//go:build go1.27

// uuid is a package of Go 1.27, and the module's language is 1.26 (golib127_test.go).
package stdlib

import (
	"testing"
	"uuid"
)

// A TEXT THAT IS NO UUID LEAVES THE CELL AS IT WAS, as targets/go/uuid.oro says of UnmarshalText: one wrong in its last digit, whose fifteen bytes before it were read, in the spelling with
// dashes and bare.
func TestAFailedUUIDLeavesTheCell(t *testing.T) {
	for _, text := range []string{"01234567-89ab-cdef-0123-456789abcdeg", "0123456789abcdef0123456789abcdeg", ""} {
		id := uuid.Max()
		if err := id.UnmarshalText([]byte(text)); err == nil || id != uuid.Max() {
			t.Errorf("%q: %v, and the cell %v", text, err, id)
		}
	}
}
