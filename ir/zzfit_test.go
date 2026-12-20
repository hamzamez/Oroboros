package ir

import (
	"fmt"
	"os"
	"testing"

	"github.com/hamzamez/Oroboros/emit"
)

func TestZZFit(t *testing.T) {
	FitsAsked = func(tg *emit.Target, f *Func) {
		for _, v := range []V{41, 42, 44, 45, 50, 51, 21} {
			if int(v) < len(f.facts) {
				fmt.Println("FACT", v, f.facts[v].v)
			}
		}
	}
	defer func() { FitsAsked = nil }()
	fmt.Println(CompileWhole(os.Getenv("ORO_SRC"), "go"))
}
