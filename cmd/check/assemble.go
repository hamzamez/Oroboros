package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"github.com/hamzamez/oroboros/emit"
)

// THE ASSEMBLY STEP: every windows file the sweep emitted goes through clang,
// at the flags the target's own build uses (emit/target.go's build.bat), into
// an object. The emission step compares TEXT, and text can be wrong in a way
// no comparison sees: `search`'s windows file was accepted printing
// `icmp sgt double`, which clang refuses (llvmf64-2026-11-06). So an emitted
// .ll is checked by the one reader that decides whether it is LLVM IR. A file
// clang refuses fails the step, baseline or none.

// clangPath is the official LLVM release's clang, where it installs it, or
// clang on PATH, as build.bat finds it; "" when there is none.
func clangPath() string {
	if p := filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "LLVM", "bin", "clang.exe"); fileExists(p) {
		return p
	}
	if p, err := exec.LookPath("clang"); err == nil {
		return p
	}
	return ""
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// assembleOne compiles one module to an object at the build's flags, and
// returns clang's diagnostics when it refuses.
func assembleOne(clang, ll, obj string) error {
	cmd := exec.Command(clang, "-O2", "-Wno-override-module", "-c", "-o", obj, ll)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v\n%s", err, out)
	}
	return nil
}

// freeSymbol is a symbol an object names and does not define, its imports aside.
type freeSymbol struct{ object, symbol string }

// undefinedIn is every free symbol of the objects in dir, by LLVM's own reader
// beside the clang that made them.
func undefinedIn(clang, dir string, objects []string) ([]freeSymbol, error) {
	nm := strings.TrimSuffix(clang, "clang.exe")
	if nm == clang {
		nm = "llvm-nm"
	} else {
		nm = filepath.Join(nm, "llvm-nm.exe")
	}
	cmd := exec.Command(nm, append([]string{"-u", "-A"}, objects...)...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("llvm-nm: %v", err)
	}
	var free []freeSymbol
	for _, l := range strings.Split(string(out), "\n") {
		// `OBJECT:                  U SYMBOL`
		obj, rest, ok := strings.Cut(strings.TrimSpace(l), ":")
		f := strings.Fields(rest)
		if ok && len(f) == 2 && !strings.HasPrefix(f[1], "__imp_") {
			free = append(free, freeSymbol{obj, f[1]})
		}
	}
	return free, nil
}

func (c *checker) assemble() result {
	if !c.emissionRan {
		return result{status: skip, detail: "needs the emission sweep"}
	}
	clang := clangPath()
	if clang == "" {
		return result{status: skip, detail: "no clang: the windows target cannot build here either"}
	}
	objs := filepath.Join(c.work, "objects")
	if err := os.RemoveAll(objs); err != nil {
		return result{status: fail, detail: err.Error()}
	}
	if err := os.MkdirAll(objs, 0o755); err != nil {
		return result{status: fail, detail: err.Error()}
	}
	var files []string
	for _, o := range c.emitted {
		if o.Target == "windows" && o.Emitted {
			files = append(files, emittedName(o.Source, o.Target))
		}
	}
	errs := make([]string, len(files))
	var wg sync.WaitGroup
	sem := make(chan struct{}, max(c.jobs/2, 1))
	// EACH FILE'S OBJECT BY ITS TEXT AND THE ASSEMBLER (sweepmemo.go's itemMemo): a file unchanged is its object restored
	memo := c.newItemMemo("assemble", c.memoized() && !c.timing)
	tool := ""
	if st, err := os.Stat(clang); err == nil {
		tool = fmt.Sprintf("%s %d %d", clang, st.Size(), st.ModTime().UnixNano())
	}
	for i, name := range files {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			ll := filepath.Join(c.work, "emitted", name)
			obj := filepath.Join(objs, strings.TrimSuffix(name, ".ll")+".obj")
			text, _ := os.ReadFile(ll)
			k := memo.key(tool, string(text))
			var held bool
			if memo.recall(k, &held) && copyFile(filepath.Join(memo.dir, k+".obj"), obj) == nil {
				return
			}
			if err := assembleOne(clang, ll, obj); err != nil {
				errs[i] = fmt.Sprintf("%s: %s", name, firstLines(err.Error(), 4))
				return
			}
			if copyFile(obj, filepath.Join(memo.dir, k+".obj")) == nil {
				memo.store(k, true)
			}
		}()
	}
	wg.Wait()
	memo.trim()
	var refused []string
	for _, e := range errs {
		if e != "" {
			refused = append(refused, e)
		}
	}
	if len(refused) > 0 {
		return result{status: fail, log: "   " + strings.Join(refused, "\n   "),
			detail: fmt.Sprintf("clang refuses %d of %d windows file(s)", len(refused), len(files))}
	}
	// WHAT AN OBJECT LEAVES FREE IS THE TRIPLE'S RUNTIME'S (ADR 0123, 0194): an
	// import, or a symbol the target defines. A corpus file is assembled and not
	// linked, so a free symbol no target defined was seen by nobody: five files
	// on doubles left _fltused, and a program that computed with one did not link
	// (sigmart-2026-11-29).
	tg, err := emit.LoadTargetLayers("windows", []string{"targets"}, []string{"lib"})
	if err != nil {
		return result{status: fail, detail: err.Error()}
	}
	declared, err := tg.RuntimeSymbols()
	if err != nil {
		return result{status: fail, detail: err.Error()}
	}
	declared["__ImageBase"], declared["___ImageBase"] = true, true // THE LINKER'S OWN: where the image is loaded, which it defines in every one (lld COFF's synthetic symbols), with i686's underscore before it
	var names []string
	for _, f := range files {
		names = append(names, strings.TrimSuffix(f, ".ll")+".obj")
	}
	free, err := undefinedIn(clang, objs, names)
	if err != nil {
		return result{status: fail, detail: err.Error()}
	}
	var open []string
	used := map[string]int{}
	for _, f := range free {
		used[f.symbol]++
		if !declared[f.symbol] {
			open = append(open, fmt.Sprintf("%s leaves %s free, which the target defines nowhere", f.object, f.symbol))
		}
	}
	if len(open) > 0 {
		return result{status: fail, log: "   " + strings.Join(open, "\n   "),
			detail: fmt.Sprintf("%d symbol(s) no definition closes", len(open))}
	}
	return result{status: pass, detail: fmt.Sprintf("all %d windows files assemble (clang -O2 -c), each closed by the triple's runtime (%d name one of its symbols)",
		len(files), len(free))}
}
