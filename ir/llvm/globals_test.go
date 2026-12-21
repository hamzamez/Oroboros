package llvm

import (
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// THE MODULE IS A FUNCTION OF ITS FUNCTIONS (ADR 0038): two functions, each
// reading a string, printed in either order make one module, since a global is
// numbered by its first appearance in the module's own order, the functions by
// name. cmd/gen prints entry points first and the text lists functions by name,
// so pe on windows, strings in a kept function, printed two modules before.
// THE PLANTED FAULT numbers the globals as the printer met them, and the two
// orders make two modules.
func TestTheModuleIsAFunctionOfItsFunctions(t *testing.T) {
	emit.ResetImports()
	tg, err := emit.LoadTargetLayers("windows", []string{"../../targets"}, []string{"../../lib"})
	if err != nil {
		t.Fatal(err)
	}
	// printed a then b: a's string met first; and b then a
	module := func(aFirst bool) string {
		emit.ResetImports()
		sa, sb := "@.str.0", "@.str.1"
		if !aFirst {
			sa, sb = "@.str.1", "@.str.0"
		}
		emit.LLVMStrings["from a"] = sa
		emit.LLVMStrings["from b"] = sb
		funcs := map[string]string{
			"a": "define void @a() {\n  %v = getelementptr i8, ptr " + sa + ", i64 0\n  ret void\n}\n",
			"b": "define void @b() {\n  %v = getelementptr i8, ptr " + sb + ", i64 0\n  ret void\n}\n",
		}
		return File(tg, funcs, "")
	}
	if one, two := module(true), module(false); one != two {
		t.Errorf("one module printed in two orders differs:\n%s\n---\n%s", one, two)
	}
	PlantGlobalsByPrinting = true
	one, two := module(true), module(false)
	PlantGlobalsByPrinting = false
	if one == two {
		t.Error("with the globals numbered by the printing the two orders should differ: the witness cannot fail")
	}
}
