package eval_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"oroboros/core"
	"oroboros/emit"
)

func TestZZ(t *testing.T) {
	src := os.Getenv("ORO_F")
	if src == "" {
		t.Skip()
	}
	layers, _ := emit.SearchPath(src, "../targets")
	libs := []string{filepath.Dir(src), "../lib"}
	tg, _ := emit.LoadTargetLayers("go", layers, libs)
	text, _ := os.ReadFile(src)
	forms, _ := core.ReadModule(string(text), src, core.ModulePath(src, []string{"../lib"}))
	r, err := core.LoadResolved(forms, core.SearchPath(libs), tg)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range r.Exports {
		fmt.Println(q, r.Defs[q])
	}
}
