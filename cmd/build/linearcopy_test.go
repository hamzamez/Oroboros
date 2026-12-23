package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A RESULT THAT IS ITS PARAMETER IS A COPY WHERE IT IS WRITTEN (emitstaged-2026-12-06): `fn bad(s) (r ∈ Array(…)) { s }` gives
// back the table it was lent, and the `var` that takes it begins with that table's contents, its own storage only where
// nothing else holds the table (eval's adopt); here a name holds it and is read after, so the buffer is a copy and the
// write `b[0] := 3` leaves a[0] as it was: 1·10 + 3. The old compiler refused the definition ("moves out a region it
// owns"); the compiler that ships accepts it, and this is the answer that makes accepting it sound. PLANTED:
// PlantAdoptShares takes the held table as the buffer, so the write reaches a.
func TestAResultThatIsItsParameterIsACopy(t *testing.T) {
	planted.Beside(t)
	const src = "use io\n" +
		"fn bad(s ∈ Array(0..255)) (r ∈ Array(0..255)) { s }\n" +
		"export fn main() {\n" +
		"    a = { var c := array { 1, 2 }; c[1] := 5; c }\n" +
		"    var b := bad(a)\n" +
		"    b[0] := 3\n" +
		"    io.print_int(a[0] * 10 + b[0])\n" +
		"}\n"
	for _, tg := range []string{"go", "windows"} {
		if out, err := runOn(t, src, tg); err != nil || out != "13" {
			t.Errorf("%s: want 13, got %q, %v", tg, out, err)
		}
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantAdoptShares = true
	defer func() { eval.PlantAdoptShares = false }()
	if out, err := runOn(t, src, "go"); err == nil && out == "13" {
		t.Errorf("with the held table taken as the buffer it should print otherwise or be refused, so the test can see the copy")
	}
}
