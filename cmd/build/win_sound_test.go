package build

import (
	"encoding/binary"
	"fmt"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// THE SOUND DEVICES (examples/win/sound.oro) are those winmm says of itself in UTF-16: as many of each kind, of the same names, channels and voices. None is opened. A machine may have none.
func TestTheSoundDevicesAreNamed(t *testing.T) {
	winmm := syscall.NewLazyDLL("winmm.dll")
	var want strings.Builder
	kind := func(says, f string, size int, end func(b []byte) string) {
		n, _, _ := winmm.NewProc(f + "GetNumDevs").Call()
		fmt.Fprintf(&want, "%s %d\n", says, n)
		for i := range n {
			// two words, a version, 32 characters of a name, and then what the kind has
			b := make([]byte, 128)
			if r, _, _ := winmm.NewProc(f+"GetDevCapsW").Call(i, uintptr(unsafe.Pointer(&b[0])), uintptr(size)); r != 0 {
				want.WriteString("?\n")
				continue
			}
			name := make([]uint16, 32)
			for k := range name {
				name[k] = binary.LittleEndian.Uint16(b[8+2*k:])
			}
			want.WriteString(syscall.UTF16ToString(name) + end(b[72:]) + "\n")
		}
	}
	waves := func(b []byte) string {
		if binary.LittleEndian.Uint32(b)&0x800 != 0 {
			return fmt.Sprintf(" %d cd", binary.LittleEndian.Uint16(b[4:]))
		}
		return fmt.Sprintf(" %d other", binary.LittleEndian.Uint16(b[4:]))
	}
	kind("play", "waveOut", 84, waves)
	kind("record", "waveIn", 80, waves)
	kind("midi out", "midiOut", 84, func(b []byte) string { return fmt.Sprintf(" voices %d", binary.LittleEndian.Uint16(b[2:])) })
	kind("midi in", "midiIn", 76, func([]byte) string { return "" })
	for _, target := range []string{"windows", "windows32"} {
		if got := winRun(t, "sound", target, "."); got != want.String() {
			t.Errorf("%s:\n%s\nwant\n%s", target, got, want.String())
		}
	}
}
