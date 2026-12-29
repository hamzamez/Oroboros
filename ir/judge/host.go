package judge

import (
	"math/big"
	"strings"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/ir"
)

// HostOf is what a target says of itself and of its operations, which the judge believes: its word, the longest table it holds, what each host operation gives and which of the language's it realizes.
func HostOf(tg *emit.Target) Host {
	wrap := int(tg.WrapWidth)
	if wrap == 0 {
		wrap = 64
	}
	h := Host{MaxLen: tg.MaxLenOf(), Lo: big.NewInt(tg.Word.Lo), Hi: big.NewInt(tg.Word.Hi), Wrap: wrap, Unsigned: tg.Word.Unsigned}
	var of *ir.Func
	var part func(*ir.Stmt) string
	h.Part = func(f *ir.Func, s *ir.Stmt) string {
		if f != of {
			of, part = f, ir.PartsOf(tg, f)
		}
		return part(s)
	}
	h.Fn = func(claim string) []string {
		d, _, _ := tg.CallbackDecl(strings.TrimPrefix(claim, core.CallbackPrefix))
		return d.Params
	}
	h.Call = func(name string) Call {
		d, ok := tg.Prims.Get(name)
		as, stated := tg.StatedOp(name)
		if !stated && !tg.States() { // the plain JVM's are found by spelling (ADR 0088)
			as = name[strings.LastIndex(name, ".")+1:]
		}
		switch {
		case !ok:
			return Call{As: as}
		case d.Kind == "stmt":
			return Call{IsArg: true, Arg: d.Value}
		case len(d.Results) > 0:
			return Call{As: as, Results: d.Results}
		}
		return Call{As: as, Results: []string{d.Result}}
	}
	return h
}
