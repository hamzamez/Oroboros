package java

import "testing"

// AN UNUSED VALUE IS A STATEMENT (JLS §14.8): a statement expression stands alone, anything else is bound in a block of its
// own. An unread os.Args() printed `oroArgs;`, which javac refuses (targetforms-2026-12-11); PlantDiscardBare is that.
func TestAnUnusedHostValueIsAStatement(t *testing.T) {
	cases := []struct{ expr, want string }{
		{"oroArgs", "{ var oroD = oroArgs; }"},
		{"System.getenv().getOrDefault(k, \"\")", "System.getenv().getOrDefault(k, \"\");"},
		{"(System.out.flush())", "(System.out.flush());"},
		{"new StringBuilder()", "new StringBuilder();"},
		{"x = f(y)", "x = f(y);"},
		{"i++", "i++;"},
		{"(int) Math.abs(x)", "{ var oroD = (int) Math.abs(x); }"},
		{"((java.util.function.Function<byte[],String>) (a) -> { return \"=\"; }).apply(b)", "((java.util.function.Function<byte[],String>) (a) -> { return \"=\"; }).apply(b);"},
		{"1 + f(x)", "{ var oroD = 1 + f(x); }"},
		{"a.b == c.d()", "{ var oroD = a.b == c.d(); }"},
		{"(e instanceof java.nio.file.NoSuchFileException)", "{ var oroD = (e instanceof java.nio.file.NoSuchFileException); }"},
		{"s.charAt(\")\")", "s.charAt(\")\");"},
		{"arr[f(i)]", "{ var oroD = arr[f(i)]; }"},
	}
	// THE FAULT FIRST: the bare form fails a case, so the table can fail
	PlantDiscardBare = true
	bare := 0
	for _, c := range cases {
		if discard(c.expr) != c.want {
			bare++
		}
	}
	PlantDiscardBare = false
	if bare == 0 {
		t.Fatal("with PlantDiscardBare every case still passes: the table witnesses nothing")
	}
	for _, c := range cases {
		if got := discard(c.expr); got != c.want {
			t.Errorf("discard(%q) = %q, want %q", c.expr, got, c.want)
		}
	}
}
