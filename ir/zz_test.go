package ir

import (
	"fmt"
	"os"
	"testing"

	"oroboros/emit"
)

func TestZZ(t *testing.T) {
	f := os.Getenv("ORO_IRA")
	if f == "" {
		t.Skip()
	}
	b, _ := os.ReadFile(f)
	p, err := Read(string(b))
	if err != nil {
		t.Fatal(err)
	}
	tgn := p.Target
	tg, err := emit.LoadTargetLayers(tgn, []string{"../targets"}, []string{"../lib"})
	if err != nil {
		t.Fatal(err)
	}
	fn := p.Funcs[0]
	leg := DecideExpanded(tg, fn, false)
	for v := range fn.Types {
		if v < 40 {
			fmt.Println(v, fn.Types[v], show(fn.facts[v].v))
		}
	}
	fmt.Println(leg.Proven, leg.Ops, leg.Halts, leg.Loops)
}
