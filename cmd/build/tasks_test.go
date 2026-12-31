package build

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestTasksAreKeptBetweenRuns: examples/json/tasks.oro over a session of runs, on Go and on Windows. What it wrote is read by Go's encoding/json, which refuses a field nobody named, and a file that is no list of tasks is left byte for byte.
func TestTasksAreKeptBetweenRuns(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"go", "windows"} {
		t.Run(target, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			exe := filepath.Join(dir, "tasks.exe")
			if err := run("../../targets", "../../examples/json/tasks.oro", target, exe, "../../lib", false, false, ""); err != nil {
				t.Fatalf("build: %v", err)
			}
			list := filepath.Join(dir, "list.json")
			day := regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
			said := func(want string, args ...string) {
				t.Helper()
				out, _ := program(exe, args...).CombinedOutput() // a complaint is no 0
				got := day.ReplaceAllString(strings.ReplaceAll(strings.TrimSpace(string(out)), "\r\n", "\n"), "DAY")
				if got != want {
					t.Errorf("%v: %q, want %q", args[1:], got, want)
				}
			}
			said("", list)
			said("1  buy \"good\" bread  (open)", list, "add", "buy", "\"good\"", "bread")
			said("1  buy \"good\" bread  (open)\n2  ship é \\ 😀  (open)", list, "add", "ship é \\ 😀")
			said("1  buy \"good\" bread  (done DAY)\n2  ship é \\ 😀  (open)", list, "done", "1")
			said("1  buy \"good\" bread  (done DAY)\n2  ship é \\ 😀  (waits: for wind)", list, "wait", "2", "for", "wind")
			said("there is no task 7", list, "done", "7")
			said("a task is said by its number", list, "done", "x")
			said("a task is said by its number", list, "done", "0")

			b, err := os.ReadFile(list)
			if err != nil {
				t.Fatal(err)
			}
			var l struct {
				Next  int `json:"next"`
				Tasks []struct {
					ID   int `json:"id"`
					Task struct {
						What  string         `json:"what"`
						State map[string]any `json:"state"`
					} `json:"task"`
				} `json:"tasks"`
			}
			d := json.NewDecoder(strings.NewReader(string(b)))
			d.DisallowUnknownFields()
			if err := d.Decode(&l); err != nil {
				t.Fatalf("%s: %v", b, err)
			}
			if l.Next != 3 || len(l.Tasks) != 2 || l.Tasks[0].Task.What != "buy \"good\" bread" || l.Tasks[1].Task.What != "ship é \\ 😀" ||
				l.Tasks[1].ID != 2 || l.Tasks[1].Task.State["waiting"] != "for wind" || !day.MatchString(l.Tasks[0].Task.State["done"].(string)) {
				t.Errorf("Go reads %s as %+v", b, l)
			}
			for _, bad := range []string{`{"next":0,"tasks":[]}`, `{"next":3}`, "[1, 2", "", "\xff\xfe"} {
				p := filepath.Join(dir, "bad.json")
				if err := os.WriteFile(p, []byte(bad), 0o644); err != nil {
					t.Fatal(err)
				}
				said(p+" is no list of tasks, and is left as it is", p, "add", "one")
				if now, _ := os.ReadFile(p); string(now) != bad {
					t.Errorf("%q became %q", bad, now)
				}
			}
		})
	}
}
