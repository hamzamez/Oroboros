package main

import (
	"strings"
	"testing"

	"oroboros/emit"
)

// A λ AT A CALLBACK PARAMETER IS CHECKED UNDER ITS CLAIM AT A CALL OF SEVERAL
// RESULTS (ADR 0143, golib-sort-2026-11-28): sort.Find returns (int, bool), and
// its comparison λ is checked as a callback is at a call of one result. The
// claim is enforced: a result outside the arrow's set is refused naming the λ.
// THE PLANTED FAULT walks the λ against the callback type, the path before: the
// correct program is refused as "`-` is Int".
func TestACallbacksClaimIsCheckedAtACallOfSeveralResults(t *testing.T) {
	const ok = "use go\nuse go/sort\nuse go/fmt\nexport fn main() {\n" +
		"    (k, found) = sort.Find(10, fn(i) { if i > 7 { -1 } else { if i < 0 { 1 } else { 7 - i } } })\n" +
		"    fmt.Println(k, found)\n}\n"
	if out, err := runOn(t, ok, "go"); err != nil || strings.TrimSpace(out) != "7 true" {
		t.Fatalf("sort.Find by a guarded comparison: %q, %v", out, err)
	}
	overflow := strings.Replace(ok, "if i > 7 { -1 } else { if i < 0 { 1 } else { 7 - i } }", "7 - i", 1)
	if _, err := runOnMayFail(t, overflow, "go"); err == nil || !strings.Contains(err.Error(), "the claim's result") {
		t.Errorf("a comparison that can leave the word: want its claim refused, got %v", err)
	}
	defer oldPath()() // the old compiler's fault: its rule and this witness go at step 5(e1)
	emit.PlantMultiCallbackUnchecked = true
	defer func() { emit.PlantMultiCallbackUnchecked = false }()
	if _, err := runOnMayFail(t, ok, "go"); err == nil || !strings.Contains(err.Error(), "is required here") {
		t.Errorf("under the fault the correct program should be refused as before: %v", err)
	}
}
