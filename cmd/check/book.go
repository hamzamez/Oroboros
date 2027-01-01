package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// THE BOOK STEP: every committed chapter of docs/book is re-run against the
// compiler by docs/book/check.go, which compares each example's file, output,
// refusal and emitted code with what the chapter prints. A chapter is a set of
// claims about the language, and a claim nothing re-runs goes stale the first
// time a message changes: chapters 1, 5 and 6 each quoted a refusal the
// compiler no longer gave (chapters56-2026-11-15). Committed chapters only: a
// chapter being written lives in the working tree, and is its author's to run.

// isChapter is whether a file is one: every Markdown file of docs/book itself but its README, whatever its name says of its
// place. A chapter's number in its name was the rule, and a chapter without one would have been checked by nobody.
func isChapter(p string) bool {
	in, ok := strings.CutPrefix(p, "docs/book/")
	return ok && strings.HasSuffix(in, ".md") && !strings.Contains(in, "/") && in != "README.md"
}

// chapters is every committed chapter, in order.
func (c *checker) chapters() ([]string, error) {
	cmd := exec.Command("git", "ls-files", "docs/book")
	cmd.Dir = c.root
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git ls-files docs/book: %v", err)
	}
	var list []string
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if isChapter(l) {
			list = append(list, l)
		}
	}
	sort.Strings(list)
	return list, nil
}

// buildBookTools builds the book's checker and the compiler it asks ONCE for the step: each chapter's
// check used to build its own (and `go run` the checker itself), 126 builds
// for one tree (docs/check-research.md §3, item 3). The checker takes it from ORO_BOOK_TOOLS.
func (c *checker) buildBookTools() (checker string, tools string, err error) {
	dir := filepath.Join(c.work, "book-tools")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", "", err
	}
	exe := func(n string) string {
		if runtime.GOOS == "windows" {
			return filepath.Join(dir, n+".exe")
		}
		return filepath.Join(dir, n)
	}
	builds := [][]string{{"-o", exe("bookcheck"), filepath.FromSlash("docs/book/check.go")}, {"-tags", "tree", "-buildvcs=false", "-o", exe("oro"), "./cmd/oro"}}
	for _, b := range builds {
		cmd := exec.Command("go", append([]string{"build"}, b...)...)
		cmd.Dir = c.root
		if out, err := cmd.CombinedOutput(); err != nil {
			return "", "", fmt.Errorf("building %s: %v\n%s", b[len(b)-1], err, out)
		}
	}
	return exe("bookcheck"), dir, nil
}

func (c *checker) book() result {
	list, err := c.chapters()
	if err != nil {
		return result{status: fail, detail: err.Error()}
	}
	if len(list) == 0 {
		return result{status: fail, detail: "no committed chapter in docs/book"}
	}
	type verdict struct {
		ok             bool
		summary, fails string
		reused         bool
	}
	vs := make([]verdict, len(list))
	// A CHAPTER WHOSE KEY PASSED IS THAT RUN'S (keys.go): its key hashes the base
	// and the chapter, so it is unchanged exactly when neither is
	var todo []int
	for i, ch := range list {
		if rec, ok := c.prior.Chapters[ch]; c.incremental && ok && rec.Key != "" && (rec.Key == c.keys.chapters[ch] || PlantKeyIgnored) {
			vs[i] = verdict{ok: true, summary: rec.Summary, reused: true}
			continue
		}
		todo = append(todo, i)
	}
	if len(todo) > 0 {
		checker, tools, err := c.buildBookTools()
		if err != nil {
			return result{status: fail, detail: err.Error()}
		}
		var wg sync.WaitGroup
		sem := make(chan struct{}, 3)
		for _, i := range todo {
			ch := list[i]
			wg.Add(1)
			go func() {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				cmd := exec.Command(checker, ch)
				cmd.Dir = c.root
				cmd.Env = append(os.Environ(), "ORO_BOOK_TOOLS="+tools)
				out, err := cmd.CombinedOutput()
				text := strings.TrimSpace(string(out))
				last := text
				if k := strings.LastIndex(text, "\n"); k >= 0 {
					last = text[k+1:]
				}
				vs[i] = verdict{ok: err == nil, summary: last}
				if err != nil {
					vs[i].fails = firstLines(text, 12)
				}
			}()
		}
		wg.Wait()
	}
	blocks := regexp.MustCompile(`(\d+) block\(s\) checked`)
	var failed []string
	checked, reused := 0, 0
	c.chapterRuns = map[string]chapterRecord{}
	for i, v := range vs {
		if m := blocks.FindStringSubmatch(v.summary); m != nil {
			var n int
			fmt.Sscan(m[1], &n)
			checked += n
		}
		if v.reused {
			reused++
		}
		if !v.ok {
			failed = append(failed, list[i]+":\n      "+strings.ReplaceAll(v.fails, "\n", "\n      "))
			continue
		}
		c.chapterRuns[list[i]] = chapterRecord{Key: c.keys.chapters[list[i]], Summary: v.summary, Reused: v.reused}
	}
	c.chaptersReused = reused
	if len(failed) > 0 {
		return result{status: fail, log: "   " + strings.Join(failed, "\n   "),
			detail: fmt.Sprintf("%d of %d chapter(s) do not hold", len(failed), len(list))}
	}
	note := ""
	if reused > 0 {
		note = fmt.Sprintf(" (%d unchanged since a run they passed)", reused)
	}
	return result{status: pass, detail: fmt.Sprintf("%d chapters, %d blocks, each what the compiler gives%s", len(list), checked, note)}
}
