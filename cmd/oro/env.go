package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/hamzamez/oroboros/library"
)

// version is the compiler's: the module's, where it was installed by its address, and the commit where it was built in a tree.
func version() string {
	v := "oro"
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return v
	}
	if m := info.Main.Version; m != "" && m != "(devel)" {
		v += " " + m
	} else {
		for _, s := range info.Settings {
			if s.Key == "vcs.revision" && len(s.Value) >= 12 {
				v += " " + s.Value[:12]
			}
		}
	}
	return v + " (" + runtime.GOOS + "/" + runtime.GOARCH + ", " + info.GoVersion + ")"
}

// tools are what each platform's programs are built and run with.
var tools = []struct {
	target string
	names  []string
}{
	{"go", []string{"go"}},
	{"browser", []string{"node"}},
	{"java", []string{"javac", "java"}},
	{"windows", []string{"clang", "lld-link", "llvm-dlltool"}},
}

// envCmd says what a person asked for help would be asked first.
func envCmd(c *command, args []string) error {
	f := newFlags(c.name)
	words, err := f.parse(args)
	if err != nil {
		return err
	}
	if len(words) > 0 {
		return &usageError{"it takes no file"}
	}
	root := f.root
	if root == "" {
		if root, err = library.Root(); err != nil {
			return err
		}
	}
	fmt.Println(version())
	fmt.Println("library", root)
	for _, t := range tools {
		var missing []string
		where := ""
		for _, n := range t.names {
			p := tool(n)
			if p == "" {
				missing = append(missing, n)
			} else if where == "" {
				where = filepath.Dir(p)
			}
		}
		if len(missing) > 0 {
			fmt.Printf("%-8s not ready: %s not found\n", t.target, strings.Join(missing, ", "))
		} else {
			fmt.Printf("%-8s ready, %s in %s\n", t.target, strings.Join(t.names, ", "), where)
		}
	}
	return nil
}

// tool is where a program is, "" where it is not found: LLVM's where its release puts itself, as the windows target looks for it.
func tool(name string) string {
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		p := filepath.Join(d, "Programs", "LLVM", "bin", name+".exe")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}
