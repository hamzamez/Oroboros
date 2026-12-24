package build

import (
	"encoding/binary"
	"fmt"
	"testing"
)

// AN ACCESS LIST (examples/win/acl.oro) is winnt.h's layout, written here by Go: the header, the denial first, and each entry a type, its flags, its length, a mask and a SID; and the list is
// full when its bytes are.
func TestAnAccessListIsItsLayout(t *testing.T) {
	ace := func(kind, flags byte, mask uint32, authority byte, parts ...uint32) []byte {
		b := []byte{kind, flags, byte(16 + 4*len(parts)), 0}
		b = binary.LittleEndian.AppendUint32(b, mask)
		b = append(b, 1, byte(len(parts)), 0, 0, 0, 0, 0, authority)
		for _, p := range parts {
			b = binary.LittleEndian.AppendUint32(b, p)
		}
		return b
	}
	const all, read = 0x1f01ff, 0x120089
	entries := append(append(ace(1, 0, all, 5, 32, 546), ace(0, 0, read, 1, 0)...), ace(0, 1, all, 5, 18)...)
	want := fmt.Sprintf("%x\nfull\n", append([]byte{2, 0, byte(8 + len(entries)), 0, 3, 0, 0, 0}, entries...))
	for _, target := range []string{"windows", "windows32"} {
		if s := winRun(t, "acl", target, "."); s != want {
			t.Errorf("%s: %q, and by the layout %q", target, s, want)
		}
	}
}
