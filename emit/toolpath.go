package emit

import (
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/hamzamez/oroboros/tally"
)

// toolsFound are the programs this process looked up, by their name and the folders they were looked for in.
var toolsFound sync.Map

// ToolsSought counts the looks along the PATH, PlantToolSoughtEach looks each time, as before, and PlantToolOfAnyPath answers with what another PATH had (TestAToolIsSoughtOnceAPath).
var (
	ToolsSought         tally.N
	PlantToolSoughtEach bool
	PlantToolOfAnyPath  bool
)

// ToolPath is where the system finds the program name, as exec.LookPath, looked for once under one PATH: each build asked three times where its host's builder is, of every folder of the PATH and every
// ending a program may have, a tenth of a small test's time (sought-2026-12-28). One that is gone since is looked for again, and one not found is not remembered.
func ToolPath(name string) (string, error) {
	if strings.ContainsAny(name, `/\:`) {
		return exec.LookPath(name)
	}
	key := [3]string{name, os.Getenv("PATH"), os.Getenv("PATHEXT")}
	if PlantToolOfAnyPath {
		key[1] = ""
	}
	if p, ok := toolsFound.Load(key); ok && !PlantToolSoughtEach {
		if _, err := os.Stat(p.(string)); err == nil {
			return p.(string), nil
		}
	}
	ToolsSought.Inc()
	p, err := exec.LookPath(name)
	if err == nil {
		toolsFound.Store(key, p)
	}
	return p, err
}
