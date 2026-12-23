package build

import (
	"github.com/hamzamez/oroboros/planted"
	"testing"

	"github.com/hamzamez/oroboros/ir/golang"
)

// AN IMPORT IS WHAT THE TEXT NAMES (goimport-2026-12-22). An image.Config is image/png's answer, and its field is read by a text that names no package: the program was accepted and written with an import of image, "imported and not used" to Go, which refused it.
// The bufio.Reader that net/textproto answers was another. Planted: PlantImportUnnamed.
func TestAnImportIsWhatTheTextNames(t *testing.T) {
	planted.Beside(t)
	const src = `use go/image/Config
use go/image/png
use go/os as gos
use io
use result
export fn main() {
    case png.DecodeConfig(gos.Stdin()) { result.'ok(c) -> io.print_int(Config.Width(c)); result.'err(e) -> io.print_int(7) }
    0
}
`
	if out, err := runWith(t, "", src); err != nil || out != "7" {
		t.Errorf("%q, %v; want 7", out, err)
	}
	if !planted.Due(t) {
		return
	}
	golang.PlantImportUnnamed = true
	defer func() { golang.PlantImportUnnamed = false }()
	if out, err := runWith(t, "", src); err == nil {
		t.Errorf("PlantImportUnnamed: Go took it and it says %q, so this test cannot fail", out)
	}
}
