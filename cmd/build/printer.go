package build

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/hamzamez/oroboros/emit"
)

// A TARGET'S OWN PRINTER (ADR 0315). A printer is a function of the IR's text (ADR 0006, 0038), and what is a function of a text can be written in the language: `printer "../toglsl.oro"` names a module beside the target's
// folder, whose `print` answers the code, or why the target has none for this program. So a target is made with nothing changed in the compiler, and nothing it has to be told.
//
// It is compiled as any program is, for this machine, and kept: a compile of a shader is then the shader's own. That it is a function is asked of it by the language, `print` being given at a pure arrow: it may keep
// tables of its own, and neither write nor read anything else, so that one text has one code, as of the four printers in the compiler (cmd/check's `ir` step).

// printerMain is the program that a printer is run by: the IR's text in one file and the code in another. It ends with 3 where the printer refuses, its reason in place of the code.
//
// THE CODE IS A TEXT OR BYTES (ADR 0330 item 3): `print` answers `result.Result(String, String)`, or `result.Result(Array(0..255), String)` where what it writes is no text, as a class file is none. Which of the two it is, is
// found at its own header (ADR 0317), and nothing else of the language's is a printer's answer: a table of numbers past a byte is refused at the arrow.
const printerMain = `use io
use console
use os
use result
use %s as printer

// a text's bytes, or the bytes that were answered
fn bytes(S, s ∈ S) { case S { String -> utf8_encode(s); Array(T) -> s } }

fn printed(f ∈ fn(ir ∈ String) (result.Result(Array(0..255), String)) pure, ir ∈ String) { f(ir) }

fn written(file, b, code ∈ 0..3) {
    case os.WriteFile(file, b) { result.'err(_) -> console.finish(2); result.'ok(_) -> if code > 0 { console.finish(code) } else { () } }
}

export fn main() () {
    a = os.Args()
    if len(a) < 3 { console.finish(2) } else {
        case os.ReadFile(a[1]) {
            result.'err(_) -> console.finish(2)
            result.'ok(b) -> if len(b) > 2^30 || !utf8_valid(b) { console.finish(2) } else {
                case printed(fn(ir) { case printer.print(ir) { result.'err(why) -> result.'err(why); result.'ok(s) -> result.'ok(bytes(s)) } }, utf8_decode(b)) {
                    result.'err(why) -> written(a[2], utf8_encode(why), 3)
                    result.'ok(b) -> written(a[2], b, 0)
                }
            }
        }
    }
}
`

// Printed is the code tg's own printer writes of text.
func Printed(tg *emit.Target, text, targets, path string) (string, error) {
	file := tg.PrinterFile
	said := func(err error) error { return fmt.Errorf("the printer of target %q, %s: %w", tg.Name, file, err) }
	dir, err := os.MkdirTemp("", "oro-print-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	exe := filepath.Join(dir, "print.exe")
	key, keyed := printerKey(file, targets, path)
	if !keyed || !hostRecall(key, exe) {
		stem := strings.TrimSuffix(filepath.Base(file), ".oro")
		src := filepath.Join(dir, "printed.oro")
		if err := os.WriteFile(src, []byte(fmt.Sprintf(printerMain, stem)), 0o644); err != nil {
			return "", err
		}
		// its own folder first, so it may have modules beside it
		at := strings.Join(append([]string{filepath.Dir(file)}, filepath.SplitList(path)...), string(os.PathListSeparator))
		if err := Run(Options{Targets: targets, Path: at, Src: src, Target: printerHost(), Out: exe, Notes: io.Discard}); err != nil {
			return "", said(err)
		}
		if keyed {
			hostStore(key, exe)
		}
	}
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out")
	if err := os.WriteFile(in, []byte(text), 0o644); err != nil {
		return "", err
	}
	var heard bytes.Buffer
	cmd := exec.Command(exe, in, out)
	cmd.Stdout, cmd.Stderr = &heard, &heard
	err = cmd.Run()
	var ended *exec.ExitError
	switch refused := errors.As(err, &ended) && ended.ExitCode() == 3; {
	case err != nil && !refused:
		return "", said(fmt.Errorf("it stopped: %s", stopped(err, heard.String())))
	case refused:
		why, err := os.ReadFile(out)
		if err != nil {
			return "", said(err)
		}
		return "", fmt.Errorf("target %q has no code for this program: %s", tg.Name, why)
	}
	b, err := os.ReadFile(out)
	if err != nil {
		return "", said(err)
	}
	return string(b), nil
}

// stopped is why a printer ended before it answered: what its `abandon` says, where the host shows that among words of its own (Go's `panic: … goroutine 1 [running]`, with a stack of the code nobody wrote), and else all that was heard.
func stopped(err error, heard string) string {
	heard = strings.TrimSpace(strings.ReplaceAll(heard, "\r\n", "\n"))
	if why, ok := strings.CutPrefix(heard, "panic: "); ok && !strings.HasPrefix(why, "runtime error") && !PlantPrintersStackShown {
		why, _, _ = strings.Cut(why, "\n\ngoroutine ")
		return strings.TrimSpace(why)
	}
	return fmt.Sprintf("%v\n%s", err, heard)
}

// PlantPrintersStackShown shows a printer's `abandon` as its host does, as before (TestATargetsOwnPrinter).
var PlantPrintersStackShown bool

// printerHost is the target a printer is compiled for: this machine, by Go where Go is, as `oro run` is.
func printerHost() string {
	if _, err := emit.ToolPath("go"); err != nil && runtime.GOOS == "windows" {
		return "windows"
	}
	return "go"
}

// PlantPrinterKeptByName keeps a printer by its name alone (TestATargetsOwnPrinter: the code is the old one's after it is changed).
var PlantPrinterKeptByName bool

// printerKey is the hash of what a printer's program is made from: the compiler, and every file of the language in the printer's folder and in the folders of the library and the targets, by its place, size and time of
// writing. False where the store is off.
//
// OF THE PRINTER'S FOLDER, WHAT IT CAN REACH. The programs it prints lie beside it, and one of them edited had the printer compiled again, 18 seconds of raylib's shaders (wall 37). A file there is read by the printer's
// compile in three ways: by a `use` of its name, from the printer or from what that uses, or as a module of the library or the targets that it hides, `sort.oro` beside a printer whose library uses sort, or for what it `provides` a target. The rest is not in the
// key. A file is told by the first part of its place, so `vec/two.oro` is reached where `vec` is. PlantPrinterReadsAlone.
func printerKey(file, targets, path string) (string, bool) {
	exe, err := os.Executable()
	if err != nil || os.Getenv("ORO_NOCACHE") != "" {
		return "", false
	}
	h := sha256.New()
	fmt.Fprintf(h, "oro-printer-1\x00%s\x00%s\x00", file, printerHost())
	of := func(p string, st fs.FileInfo) { fmt.Fprintf(h, "%q %d %d\x00", p, st.Size(), st.ModTime().UnixNano()) }
	st, err := os.Stat(exe)
	if err != nil {
		return "", false
	}
	of(exe, st)
	if PlantPrinterKeptByName {
		return hex.EncodeToString(h.Sum(nil)), true
	}
	own, others := filepath.Dir(file), append(filepath.SplitList(path), filepath.SplitList(targets)...)
	reached := printerReaches(file, others)
	for _, root := range append([]string{own}, others...) {
		if root == "" {
			continue
		}
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".oro") {
				return err
			}
			if root == own && !reached(p) {
				return nil
			}
			st, err := d.Info()
			if err != nil {
				return err
			}
			of(p, st)
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			return "", false
		}
	}
	return hex.EncodeToString(h.Sum(nil)), true
}

// PlantPrinterReadsAlone keys a printer on its own file and no other of its folder (TestATargetsOwnPrinter: a module of its changed is not seen).
var PlantPrinterReadsAlone bool

// used is a `use`, and the first part of what it names.
var used = regexp.MustCompile(`(?m)(?:^|;)[ \t]*use[ \t]+([^ \t\r\n/(;]+)`)

// printerReaches says which files of the printer's folder its compile may read.
func printerReaches(file string, others []string) func(string) bool {
	dir := filepath.Dir(file)
	first := func(p string) string { // the first part of a file's place, without its ending
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return p
		}
		part, _, _ := strings.Cut(filepath.ToSlash(rel), "/")
		return strings.TrimSuffix(part, ".oro")
	}
	reached := map[string]bool{first(file): true}
	var read func(p string)
	name := func(n string) {
		if reached[n] || PlantPrinterReadsAlone {
			return
		}
		reached[n] = true
		read(filepath.Join(dir, n+".oro"))
		filepath.WalkDir(filepath.Join(dir, n), func(p string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(p, ".oro") {
				read(p)
			}
			return nil
		})
	}
	read = func(p string) {
		b, err := os.ReadFile(p)
		if err != nil {
			return
		}
		for _, m := range used.FindAllStringSubmatch(string(b), -1) {
			name(m[1])
		}
	}
	read(file)
	hides := func(n string) bool { // a name of the library's or the targets' too
		for _, o := range others {
			for _, at := range []string{n, n + ".oro"} {
				if _, err := os.Stat(filepath.Join(o, at)); o != "" && err == nil {
					return true
				}
			}
		}
		return false
	}
	return func(p string) bool {
		n := first(p)
		if reached[n] || PlantPrinterReadsAlone {
			return reached[n]
		}
		b, err := os.ReadFile(p)
		return err != nil || hides(n) || bytes.Contains(b, []byte("provides")) // which a load of the target reads wherever it stands
	}
}
