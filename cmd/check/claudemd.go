package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// CLAUDE.md STATES WHERE THE PROJECT IS, and it is prose, which no step but this reads, so its rule is asked where every file is (endings). It was rewritten three times, at 60,000, 17,300 and 14,200 words, and
// had 32,500 again in a month: what was added was each time the truth, and what it replaced stayed.

// claudeMdFaults says what makes it a history instead.
func claudeMdFaults(text string) []string {
	var out []string
	if n := len(strings.Fields(text)); n > 8000 {
		out = append(out, "it is past 8,000 words: a finished step belongs to its result, a decision to its ADR, what is open to not-built.md")
	}
	if strings.Contains(text, "~~") {
		out = append(out, "it has text struck through: what is finished goes")
	}
	if n := len(regexp.MustCompile(`(?mi)^#+ .*\bplan in force\b`).FindAllString(text, -1)); n != 1 {
		out = append(out, "it has not one plan in force")
	}
	if regexp.MustCompile(`(?i)\bthe (one|plan) before\b`).MatchString(text) {
		out = append(out, "it has a plan or an assessment that is over")
	}
	return out
}

// namesNoFile are the documents text links to that are not under root.
func namesNoFile(root, text string) []string {
	var out []string
	for _, m := range regexp.MustCompile(`\]\(([^)#]+)\)`).FindAllStringSubmatch(text, -1) {
		if strings.Contains(m[1], "://") {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(m[1]))); err != nil {
			out = append(out, "it names "+m[1]+", which is not there")
		}
	}
	return out
}

// claudeMd is what is wrong with root's.
func claudeMd(root string) []string {
	b, err := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if err != nil {
		return []string{err.Error()}
	}
	return append(claudeMdFaults(string(b)), namesNoFile(root, string(b))...)
}
