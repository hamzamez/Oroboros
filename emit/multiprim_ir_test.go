package emit_test

import (
	"regexp"
	"strings"
	"testing"
)

// AND THE EMITTED FORM IS THE HOST'S OWN: a call of several results is Go's
// multiple assignment, both names, no product built. Printed by the compiler
// that ships (`os.ReadFile`, a definition over the host's raw call).
func TestSeveralResultsEmitTheHostsOwnForm(t *testing.T) {
	out, err := compiledCode(t, "go", "use os\nuse result\n"+
		"export fn read() (Int) { case os.ReadFile(\"f\") { result.'err(k) -> 0; result.'ok(src) -> len(src) } }\n")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`v\d+, v\d+ := os\.ReadFile\("f"\)`).MatchString(out) {
		t.Fatalf("expected Go's own multiple assignment:\n%s", out)
	}
	if strings.Contains(out, "struct") || strings.Contains(out, "[2]") {
		t.Errorf("a product was built where the host has several results:\n%s", out)
	}
	goBuilds(t, map[string]string{"read": out})
}

// A RESULT THE BODY NEVER READS is still received, because Go's multiple
// assignment is positional — and as `_`, because an unused variable is a
// compile error on that host.
func TestAnUnreadResultBecomesBlank(t *testing.T) {
	out, err := compiledCode(t, "go", "use os\nuse result\n"+
		"export fn read() (Int) { case os.ReadFile(\"f\") { result.'err(k) -> 7; result.'ok(src) -> 0 } }\n")
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`_, v\d+ := os\.ReadFile|v\d+, _ := os\.ReadFile`).MatchString(out) {
		t.Fatalf("the unread result must be `_`, or Go refuses the file:\n%s", out)
	}
	goBuilds(t, map[string]string{"read": out})
}
