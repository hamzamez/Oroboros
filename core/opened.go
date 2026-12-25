package core

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
)

// WHAT THE COMPILER READS OF A TARGET IS SAID WHERE A TEST'S VERDICT IS TO BE KEPT (testreads-2026-12-25). The check keys a test on the target files its programs can reach, which it works out from the test's text, and each run is asked whether that held: with
// ORO_READS naming a folder, a process of the compiler, a test's or one a test starts, writes there each target it loads, for which test and of which files, and each file of a target it opens. Go's own log of a test program's opens (testing's -test.testlogfile)
// has every one of the process's; one that is there and not here was opened by a test itself.

// ReadSource is os.ReadFile of a declarations' file.
func ReadSource(p string) ([]byte, error) {
	if readsDir != "" && strings.Contains(absolute(p), "targets") {
		sayRead("open", absolute(p))
	}
	return os.ReadFile(p)
}

// ReadListed is ReadSource by one who asks a file for what is in it, to know whether to read it: of a load that leaves it out no more reaches a program than that, and the closure that names a load's files has asked it too.
func ReadListed(p string) ([]byte, error) {
	if readsDir != "" && strings.Contains(absolute(p), "targets") {
		sayRead("listed", absolute(p))
	}
	return os.ReadFile(p)
}

// ListDir is os.ReadDir by the compiler, WalkDir filepath.WalkDir and WalkPaths filepath.Walk: each says the folders of a target it lists, so that one a test lists itself is told from them.
func ListDir(d string) ([]fs.DirEntry, error) {
	sayListed(d)
	return os.ReadDir(d)
}

func WalkDir(root string, fn fs.WalkDirFunc) error {
	return filepath.WalkDir(root, func(p string, e fs.DirEntry, err error) error {
		r := fn(p, e, err)
		if r == nil && err == nil && e.IsDir() { // it is listed next
			sayListed(p)
		}
		return r
	})
}

func WalkPaths(root string, fn filepath.WalkFunc) error {
	return filepath.Walk(root, func(p string, i os.FileInfo, err error) error {
		if i != nil && i.IsDir() { // it has been listed
			sayListed(p)
		}
		return fn(p, i, err)
	})
}

func sayListed(d string) {
	if readsDir != "" && strings.Contains(absolute(d), "targets") {
		sayRead("listed", absolute(d))
	}
}

// SayLoad says a target was loaded, for whom: files those whose text the load has, or all under these folders.
func SayLoad(whole bool, files []string) {
	if readsDir == "" {
		return
	}
	what := "part"
	if whole {
		what = "whole"
	}
	abs := make([]string, len(files))
	for i, f := range files {
		abs[i] = absolute(f)
	}
	sayRead(what, forTest(), strings.Join(abs, "\t"))
}

// readsDir is where a process writes what it reads, "" where nobody asked. ReadsTo sets it, for a test of this.
var readsDir = os.Getenv("ORO_READS")

// ReadsTo has the process write what it reads in dir from now on, or nothing where dir is "", and gives what ends that.
func ReadsTo(dir string) (end func()) {
	was := readsDir
	set := func(d string) {
		reads.Lock()
		defer reads.Unlock()
		if reads.file != nil {
			reads.file.Close()
			reads.file = nil
		}
		readsDir = d
	}
	set(dir)
	return func() { set(was) }
}

func absolute(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		p = a
	}
	return filepath.ToSlash(p)
}

var reads struct {
	sync.Mutex
	file *os.File
}

func sayRead(words ...string) {
	reads.Lock()
	defer reads.Unlock()
	if reads.file == nil {
		f, err := os.CreateTemp(readsDir, fmt.Sprintf("reads-%d-*", os.Getpid()))
		if err != nil {
			fmt.Fprintln(os.Stderr, "ORO_READS:", err) // nobody may think it read nothing
			os.Exit(2)
		}
		reads.file = f
		args := strings.NewReplacer("\n", " ", "\t", " ")
		fmt.Fprint(f, "process")
		for _, a := range os.Args {
			fmt.Fprint(f, "\t", args.Replace(a))
		}
		fmt.Fprintln(f)
	}
	fmt.Fprintf(reads.file, "%s\n", strings.Join(words, "\t"))
}

// forTest is the test a load is for: the one a parent process says (ORO_READS_BY), or the one this goroutine came from, by the stacks of those that began it, which GODEBUG=tracebackancestors keeps. "" where nothing says, and where the load is once for several (sync.Once): the check then takes it as every test's of the process.
func forTest() string {
	if t := os.Getenv("ORO_READS_BY"); t != "" {
		return t
	}
	for n := 1 << 16; ; n *= 2 {
		b := make([]byte, n)
		if m := runtime.Stack(b, false); m < n {
			return testIn(string(b[:m]))
		}
	}
}

var reTest = regexp.MustCompile(`(?m)^\S*\.((?:Test|Fuzz|Example)[^\s.(]*)(?:\.\S*)?\(`)

func testIn(stack string) string {
	if strings.Contains(stack, "sync.(*Once).") && !PlantOnceIsOneTests {
		return ""
	}
	var last string
	for _, m := range reTest.FindAllStringSubmatch(stack, -1) {
		if m[1] != "TestMain" {
			last = m[1] // the outermost
		}
	}
	return last
}

// PlantOnceIsOneTests says a load made once for several tests is the first's (TestARunSaysWhatItRead).
var PlantOnceIsOneTests bool
