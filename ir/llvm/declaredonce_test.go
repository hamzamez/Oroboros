package llvm

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// A HOST'S FUNCTION THE TARGET DECLARES AT TWO TYPES IS ONE to LLVM, which refused the second as "invalid redefinition of function". One whose places are of two sizes is left for it to refuse.
func TestAFunctionDeclaredAtTwoTypesIsOne(t *testing.T) {
	planted.Beside(t)
	for _, c := range []struct{ triple, in, want string }{
		{"x86_64-pc-windows-msvc", "declare dllimport i64 @S(i64, i32, i64, i64)|declare dllimport i64 @S(i64, i32, i64, ptr)|declare dllimport i32 @T(ptr)", "declare dllimport i64 @S(i64, i32, i64, i64)|declare dllimport i32 @T(ptr)"},
		{"x86_64-pc-windows-msvc", "declare dllimport void @S(ptr)|declare dllimport i32 @S(i64)", "declare dllimport i32 @S(i64)"},
		{"x86_64-pc-windows-msvc", "declare dllimport i32 @S(ptr)|declare dllimport void @S(ptr)", "declare dllimport i32 @S(ptr)"},
		{"x86_64-pc-windows-msvc", "declare i32 @S(i32)|declare i32 @S(i64)", "declare i32 @S(i32)|declare i32 @S(i64)"},
		{"i686-pc-windows-msvc", `declare dllimport x86_stdcallcc i32 @"\01_S@4"(i32)|declare dllimport x86_stdcallcc i32 @"\01_S@4"(ptr)`, `declare dllimport x86_stdcallcc i32 @"\01_S@4"(i32)`},
		{"i686-pc-windows-msvc", "declare i32 @S(i64)|declare i32 @S(ptr)", "declare i32 @S(i64)|declare i32 @S(ptr)"},
	} {
		if got := strings.Join(declaredOnce(&emit.Target{Triple: c.triple}, strings.Split(c.in, "|")), "|"); got != c.want {
			t.Errorf("%s: %s; want %s", c.in, got, c.want)
		}
	}
	if !planted.Due(t) {
		return
	}
	PlantDeclaredTwice = true
	defer func() { PlantDeclaredTwice = false }()
	if got := declaredOnce(&emit.Target{Triple: "x86_64"}, []string{"declare i32 @S(i64)", "declare i32 @S(ptr)"}); len(got) != 2 {
		t.Error("with each written, want two declarations: the test sees nothing")
	}
}
