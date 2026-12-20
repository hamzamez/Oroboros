package build

import "strings"

// says reports err to name one of why's reasons, `A|B`. While two compilers existed (step 5 of the rewrite, rewrite-research
// §6) a test of a refusal stated each one's words; the old compiler's path went at step 5(e1), and each `A|B` narrowed to the
// evaluator's words is owed (stepfive-2026-12-03, (e1)).
func says(err error, why string) bool {
	if err == nil {
		return false
	}
	for _, r := range strings.Split(why, "|") {
		if strings.Contains(err.Error(), r) {
			return true
		}
	}
	return false
}
