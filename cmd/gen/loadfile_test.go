package main

import (
	"strings"
	"testing"

	"github.com/hamzamez/Oroboros/eval"
)

// A LOADING REFUSAL SAYS THE FILE (eval/compile.go's FileError): a name no module binds is refused before staging, and the
// refusal begins with the program's file, as the old route's loading said it; the book's `portable` blocks read it so
// (00-compiling's upper.oro). A refusal staging finds says its definition, and no file.
func TestALoadingRefusalSaysTheFile(t *testing.T) {
	const src = "use io\nuse go/strings\n\nexport fn main() {\n    io.print_line(strings.ToUpper(\"hello\"))\n}\n"
	gen := func() error {
		_, err := surfaceGen(t, "java", map[string]string{"p.oro": src})
		return err
	}
	err := gen()
	if err == nil || !strings.Contains(err.Error(), "p.oro: in main, line 5: `go/strings`.ToUpper is not bound") {
		t.Errorf("want the file before the refusal: %v", err)
	}
	eval.PlantLoadingUnfiled = true
	err = gen()
	eval.PlantLoadingUnfiled = false
	if err == nil || strings.Contains(err.Error(), "p.oro: in main") {
		t.Errorf("with PlantLoadingUnfiled, the refusal should lose its file, so the witness can fail: %v", err)
	}
	// a refusal staging finds says its definition: an entry point's parameter with no set (ADR 0206)
	_, err = surfaceGen(t, "go", map[string]string{"p.oro": "export fn f(n) { n }\n"})
	if err == nil || strings.Contains(err.Error(), "p.oro:") || !strings.Contains(err.Error(), "states no set") {
		t.Errorf("a staging refusal: want its definition and no file, got %v", err)
	}
}
