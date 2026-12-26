package main

import "strings"

// whyFailed is what a test said, of a group's output: the lines it wrote itself, the last twelve. A failure is said when it happens, so that the mend need not wait for the run's end; its name alone had the
// mend wait all the same (modular-2026-12-26). PlantFailureByName.
func whyFailed(text, test string) string {
	if PlantFailureByName {
		return ""
	}
	var out []string
	at := ""
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, "\r\n")
		if f := strings.Fields(line); len(f) == 3 && f[0] == "===" {
			at = f[2]
			continue
		}
		if s := strings.TrimSpace(line); strings.HasPrefix(s, "--- ") {
			if _, name, ok := strings.Cut(s, ": "); ok {
				at, _, _ = strings.Cut(name, " ")
			}
			continue
		}
		if (at == test || strings.HasPrefix(at, test+"/")) && strings.HasPrefix(line, "    ") {
			if len(line) > 400 {
				line = line[:400] + " …"
			}
			out = append(out, "   "+line)
		}
	}
	return strings.Join(out[max(0, len(out)-12):], "\n")
}

// PlantFailureByName says a failure's test and not why (TestAFailureSaysWhyAtOnce).
var PlantFailureByName bool
