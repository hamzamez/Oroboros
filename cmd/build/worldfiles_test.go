//go:build windows

package build

import (
	"bufio"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/hamzamez/oroboros/planted"
)

// FILES (lib/next/files) ON GO AND ON WINDOWS, held to its laws on the disk itself, which Go looks at. Nothing is touched outside the test's own folder.

// fileDriver answers questions on its input, one line each.
const fileDriver = `use io
use next/console
use next/files
use next/split
use result

fn ok(r) (String) { case r { result.'ok(_) -> "ok"; result.'err(f) -> files.said(f) } }

// a file by parts of size bytes, each said by its length, and the sum of its bytes; not more parts than most
fn parts(p ∈ String, size ∈ 1..2^30, most ∈ Nat) (String) {
    var n := 0
    var sum := 0
    var said := ""
    r = files.reading(p, size, fn(b, k) {
        sum := loop i = 0, s = sum { i >= k || i >= len(b) -> s; else -> again(i + 1, (s * 31 + b[i]) mod 1000003) }
        if n < 4 { said := said ++ decimal(k) ++ " " } else { () }
        n := (n + 1) mod 2^40
        n < most
    })
    ok(r) ++ " " ++ said ++ decimal(n) ++ " " ++ decimal(sum)
}

fn whole(p ∈ String) (String) {
    case files.read(p) {
        result.'err(f) -> files.said(f)
        result.'ok(b) -> "ok " ++ decimal(len(b)) ++ " " ++ decimal(loop i = 0, s = 0 { i >= len(b) -> s; else -> again(i + 1, (s * 31 + b[i]) mod 1000003) })
    }
}

fn put(w, text ∈ Array(0..255), times ∈ Nat) (Bool) { loop i = 0 { i >= times -> w.good(); else -> { w.put(text); again(i + 1) } } }

fn kind(p ∈ String) (String) {
    case files.about(p) {
        result.'err(f) -> files.said(f)
        result.'ok(a) -> (case a.kind { files.'file -> "file"; files.'folder -> "folder"; files.'link -> "link"; files.'special -> "special" }) ++ " " ++ decimal(a.size) ++ " " ++ decimal(a.changed)
    }
}

// what is asked, on the place p and with the word w
fn answer(what ∈ String, p ∈ String, w ∈ String, n ∈ Nat) (String) {
    case what {
        "about" -> kind(p)
        "read" -> whole(p)
        "parts" -> parts(p, if n < 1 || n > 1000000 { 1 } else { n }, 2^40)
        "some" -> parts(p, 1, n)
        "write" -> ok(files.write(p, utf8_encode(w)))
        "writing" -> ok(files.writing(p, fn(f) { put(f, utf8_encode(w), n) }))
        "new" -> ok(files.writing_new(p, fn(f) { put(f, utf8_encode(w), n) }))
        "make" -> ok(files.make(p))
        "remove" -> ok(files.remove(p))
        "rename" -> ok(files.rename(p, w))
        else -> "?"
    }
}

fn number(s ∈ String) (Nat) {
    b = utf8_encode(s)
    loop i = 0, n = 0 invariant 0 <= n && n <= 10000000 { i >= len(b) || n > 900000 -> n; b[i] < 48 || b[i] > 57 -> n; else -> again(i + 1, 10 * n + b[i] - 48) }
}

// each line of the input is a question, what, the place, a word and a number with "|" between, and is answered by one line
export fn main() {
    loop more = true {
        !more -> ()
        else -> case console.read_line() {
            'none -> again(false)
            'some(s) -> {
                q = split.cut(s, "|")
                if len(q) == 4 { ignore(io.print_line(answer(q[0], q[1], q[2], number(q[3])))) } else { console.complain("what|place|word|number") }
                again(true)
            }
        }
    }
}
`

// fileWorld is a driver that runs: ask gives it a question and has its answer.
type fileWorld struct {
	t   *testing.T
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
}

func startFiles(t *testing.T, exe string) *fileWorld {
	t.Helper()
	w := &fileWorld{t: t, cmd: program(exe)}
	w.in, _ = w.cmd.StdinPipe()
	out, _ := w.cmd.StdoutPipe()
	w.out = bufio.NewReader(out)
	if err := w.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	return w
}

func (w *fileWorld) end() { w.in.Close(); w.cmd.Wait() }

func (w *fileWorld) ask(what, place, word string, n int) string {
	w.t.Helper()
	fmt.Fprintf(w.in, "%s|%s|%s|%d\n", what, place, word, n)
	s, err := w.out.ReadString('\n')
	if err != nil {
		w.t.Fatalf("%s %s: no answer: %v", what, place, err)
	}
	return strings.TrimRight(s, "\r\n")
}

var (
	worldKernel = syscall.NewLazyDLL("kernel32.dll")
	handleCount = worldKernel.NewProc("GetProcessHandleCount")
	lockFile    = worldKernel.NewProc("LockFileEx")
)

// handles is how many the driver has open.
func (w *fileWorld) handles() int {
	w.t.Helper()
	h, err := syscall.OpenProcess(0x1000, false, uint32(w.cmd.Process.Pid)) // PROCESS_QUERY_LIMITED_INFORMATION
	if err != nil {
		w.t.Fatal(err)
	}
	defer syscall.CloseHandle(h)
	n := uint32(0)
	if ok, _, err := handleCount.Call(uintptr(h), uintptr(unsafe.Pointer(&n))); ok == 0 {
		w.t.Fatal(err)
	}
	return int(n)
}

func bytesHash(b []byte) int {
	s := 0
	for _, c := range b {
		s = (s*31 + int(c)) % 1000003
	}
	return s
}

// filesLaws asks a driver every law and answers what is wrong.
func filesLaws(t *testing.T, exe string, seed int64) (wrong []string) {
	t.Helper()
	dir := t.TempDir()
	w := startFiles(t, exe)
	defer w.end()
	at := func(name string) string { return dir + "/" + name }
	is := func(got, want string) {
		t.Helper()
		if got != want {
			wrong = append(wrong, fmt.Sprintf("%q, and it is %q", got, want))
		}
	}
	disk := func(name, want string) {
		t.Helper()
		if b, err := os.ReadFile(at(name)); err != nil || string(b) != want {
			wrong = append(wrong, fmt.Sprintf("the file %s holds %.40q, %v, and not %.40q", name, b, err, want))
		}
	}

	// what was written is what is read, whole and by parts, and what the disk holds
	is(w.ask("write", at("a.txt"), "hé 😀", 0), "ok")
	disk("a.txt", "hé 😀")
	is(w.ask("read", at("a.txt"), "", 0), fmt.Sprintf("ok 8 %d", bytesHash([]byte("hé 😀"))))
	is(w.ask("write", at("a.txt"), "x", 0), "ok") // shorter, and nothing of the old is left
	disk("a.txt", "x")
	is(w.ask("write", at("none"), "", 0), "ok")
	is(w.ask("read", at("none"), "", 0), "ok 0 0")
	is(w.ask("parts", at("none"), "", 7), "ok 0 0")
	is(w.ask("writing", at("many"), "abc", 5000), "ok")
	disk("many", strings.Repeat("abc", 5000))
	r := rand.New(rand.NewSource(seed))
	big := make([]byte, 300000+r.Intn(100000))
	r.Read(big)
	os.WriteFile(at("big"), big, 0o666)
	is(w.ask("read", at("big"), "", 0), fmt.Sprintf("ok %d %d", len(big), bytesHash(big)))
	for _, size := range []int{1 + r.Intn(5000), 65536, len(big) - 1, len(big), len(big) + 1} {
		said, n := "", 0
		for left := len(big); left > 0; left -= size {
			if n++; n <= 4 {
				said += fmt.Sprint(min(left, size)) + " "
			}
		}
		is(w.ask("parts", at("big"), "", size), fmt.Sprintf("ok %s%d %d", said, n, bytesHash(big)))
	}
	is(w.ask("some", at("big"), "", 3), fmt.Sprintf("ok 1 1 1 3 %d", bytesHash(big[:3])))

	// what is there
	when := time.Date(2001, 2, 3, 4, 5, 6, 789e6, time.UTC)
	os.Chtimes(at("big"), when, when)
	is(w.ask("about", at("big"), "", 0), fmt.Sprintf("file %d %d", len(big), when.UnixMilli()))
	is(w.ask("make", at("f"), "", 0), "ok")
	if got := w.ask("about", at("f"), "", 0); !strings.HasPrefix(got, "folder 0 ") {
		wrong = append(wrong, "a new folder is "+got)
	}
	is(w.ask("about", at("nothing"), "", 0), "there is none")

	// each refusal, by the same name on both, and what was there is as it was
	const none, there, denied, kind, noName = "there is none", "something is there already", "not allowed", "it is not of the kind that was asked for", "this system keeps no such name"
	is(w.ask("make", at("f"), "", 0), there)
	is(w.ask("make", at("no/g"), "", 0), none)
	is(w.ask("write", at("no/g"), "x", 0), none)
	is(w.ask("read", at("nothing"), "", 0), none)
	is(w.ask("remove", at("nothing"), "", 0), none)
	is(w.ask("rename", at("nothing"), at("b"), 0), none)
	is(w.ask("write", at("f/in"), "x", 0), "ok")
	is(w.ask("remove", at("f"), "", 0), there)
	is(w.ask("read", at("f"), "", 0), kind)
	is(w.ask("parts", at("f"), "", 10), kind+" 0 0")
	is(w.ask("write", at("f"), "x", 0), kind)
	is(w.ask("new", at("a.txt"), "new", 1), there)
	disk("a.txt", "x")
	is(w.ask("new", at("b.txt"), "new", 2), "ok")
	disk("b.txt", "newnew")
	for _, bad := range []string{"nul", "con.txt", "a.", "a ", "a?", "b:c", "b<"} {
		is(w.ask("write", at(bad), "x", 0), noName)
		is(w.ask("new", at(bad), "x", 1), noName)
		is(w.ask("make", at(bad), "", 0), noName)
		is(w.ask("rename", at("a.txt"), at(bad), 0), noName)
	}
	is(w.ask("rename", at("a.txt"), at("b.txt"), 0), "ok") // a file in the place of a file
	disk("b.txt", "x")
	is(w.ask("about", at("a.txt"), "", 0), none)
	is(w.ask("rename", at("f"), at("g"), 0), "ok")
	disk("g/in", "x")
	os.Chmod(at("b.txt"), 0o444)
	is(w.ask("write", at("b.txt"), "y", 0), denied)
	is(w.ask("remove", at("b.txt"), "", 0), "ok") // a file that only may be read is removed, as Go does it
	is(w.ask("about", at("b.txt"), "", 0), none)

	// a place of more than 260 characters, and a name of 255
	long := at(strings.Repeat("d", 100)) + "/" + strings.Repeat("e", 100) + "/" + strings.Repeat("é", 60)
	os.MkdirAll(long, 0o777)
	is(w.ask("write", long+"/f.txt", "deep", 0), "ok")
	is(w.ask("read", long+"/f.txt", "", 0), fmt.Sprintf("ok 4 %d", bytesHash([]byte("deep"))))
	is(w.ask("make", long+"/m", "", 0), "ok")
	is(w.ask("rename", long+"/f.txt", long+"/m/g.txt", 0), "ok")
	if b, err := os.ReadFile(long + "/m/g.txt"); string(b) != "deep" {
		wrong = append(wrong, fmt.Sprintf("far down: %q, %v", b, err))
	}
	is(w.ask("remove", long+"/m/g.txt", "", 0), "ok")
	is(w.ask("remove", long+"/m", "", 0), "ok")
	is(w.ask("about", long+"/m", "", 0), none)
	is(w.ask("write", at(strings.Repeat("n", 255)), "x", 0), "ok")

	// A FAILURE IN THE MIDDLE, by a lock of ours on the part from byte 70000: what was read before it is given, the failure is answered, and whatever happens the file is closed.
	f, err := os.OpenFile(at("big"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	o := syscall.Overlapped{Offset: 70000}
	if ok, _, err := lockFile.Call(f.Fd(), 3, 0, 100, 0, uintptr(unsafe.Pointer(&o))); ok == 0 {
		t.Fatal(err)
	}
	locked := w.ask("parts", at("big"), "", 10000)
	if want := fmt.Sprintf(" 10000 10000 10000 10000 7 %d", bytesHash(big[:70000])); !strings.HasSuffix(locked, want) || strings.HasPrefix(locked, "ok") {
		wrong = append(wrong, fmt.Sprintf("a file locked in its middle: %q, and it ends in %q", locked, want))
	}
	for _, ask := range [][3]string{{"read", "big"}, {"parts", "big"}, {"some", "big"}, {"read", "g"}, {"parts", "g"}, {"write", "g"}, {"new", "g/in"}, {"about", "nothing"}, {"write", "nul"}, {"writing", "out"}, {"about", "g"}} {
		w.ask(ask[0], at(ask[1]), "", 2) // what is made once is made
		before := w.handles()
		for i := 0; i < 200; i++ {
			w.ask(ask[0], at(ask[1]), "", 2)
		}
		if after := w.handles(); after > before+100 {
			wrong = append(wrong, fmt.Sprintf("%s of %s 200 times leaves %d handles open", ask[0], ask[1], after-before))
		}
	}
	return wrong
}

func TestAFileIsReadAsItWasWrittenAndAFailureIsNamed(t *testing.T) {
	planted.Beside(t)
	seed := planted.Seed(t)
	build := func(lib, target string) string {
		dir := t.TempDir()
		src, exe := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
		os.WriteFile(src, []byte(fileDriver), 0o644)
		if err := run("../../targets", src, target, exe, lib, false, false, ""); err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		return exe
	}
	for _, target := range []string{"go", "windows"} {
		for _, w := range filesLaws(t, build("../../lib", target), seed) {
			t.Errorf("%s: %s", target, w)
		}
	}
	if !planted.Due(t) {
		return
	}
	for _, f := range [][3]string{
		{"a file read by parts and never closed", "            ignore(host.close(h))\n            case bad { 'some(e) -> result.'err(refused(q, 0, e)); 'none -> result.'ok(()) }", "            case bad { 'some(e) -> result.'err(refused(q, 0, e)); 'none -> result.'ok(()) }"},
		{"a failure in the middle taken for the end", "                    bad := e\n", ""},
	} {
		if len(filesLaws(t, build(changedLibrary(t, "files.oro", f[1], f[2]), "go"), seed)) == 0 {
			t.Errorf("%s is not seen", f[0])
		}
	}
}

// worldTree makes a folder of files, folders in it, names of every sort, and what the library does not follow or cannot say: a junction to a folder outside, a name that is half a character, and one that
// Windows' own functions take for another. It answers how many are of the last two in each folder.
func worldTree(t *testing.T, root string, r *rand.Rand) map[string]int {
	t.Helper()
	unsaid := map[string]int{}
	folders := []string{root}
	names := []string{"a", "B", "b", "Z.txt", "é", "ｱ", "😀", "a b", "a-b", "a.b.c", "~", "_", "10", "9", "#1"}
	for i := 0; i < 2+r.Intn(8); i++ {
		d := filepath.Join(folders[r.Intn(len(folders))], names[r.Intn(len(names))]+fmt.Sprint("d", i))
		folders = append(folders, d)
	}
	for _, d := range folders {
		if err := os.MkdirAll(d, 0o777); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 30; i++ {
		p := filepath.Join(folders[r.Intn(len(folders))], names[r.Intn(len(names))])
		if _, err := os.Lstat(p); err == nil {
			continue
		}
		b := make([]byte, r.Intn(3000)*r.Intn(3))
		r.Read(b)
		if err := os.WriteFile(p, b, 0o666); err != nil {
			t.Fatal(err)
		}
		when := time.UnixMilli(r.Int63n(4e12) - 1e12)
		os.Chtimes(p, when, when)
	}
	out := t.TempDir()
	os.WriteFile(filepath.Join(out, "mine"), []byte("outside"), 0o666)
	if b, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(folders[len(folders)-1], "junction"), out).CombinedOutput(); err != nil {
		t.Fatalf("mklink: %v %s", err, b)
	}
	if os.Symlink(filepath.Join(out, "mine"), filepath.Join(root, "link")) != nil {
		t.Log("no right to make a symbolic link here, so none is asked about")
	}
	for _, name := range [][]uint16{{'h', 0xD800, 'x'}, {'a', '.'}} {
		d := folders[r.Intn(len(folders))]
		w, _ := syscall.UTF16FromString(`\\?\` + d + `\`)
		w = append(append(w[:len(w)-1], name...), 0)
		h, err := syscall.CreateFile(&w[0], syscall.GENERIC_WRITE, 0, nil, syscall.CREATE_NEW, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		syscall.CloseHandle(h)
		unsaid[d]++
	}
	return unsaid
}

// sayable are a folder's entries but those whose names cannot be said, sorted by their bytes.
func sayable(t *testing.T, d string) []os.FileInfo {
	t.Helper()
	es, err := os.ReadDir(d)
	if err != nil {
		t.Fatal(err)
	}
	var out []os.FileInfo
	for _, e := range es {
		if strings.ContainsRune(e.Name(), '\uFFFD') || strings.ContainsAny(e.Name(), "\xed") && strings.HasPrefix(e.Name(), "h\xed") || e.Name() == "a." {
			continue
		}
		i, err := os.Lstat(filepath.Join(d, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, i)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}

func worldLetter(i os.FileInfo) string {
	switch {
	case i.Mode().IsRegular():
		return "-"
	case i.IsDir():
		return "d"
	case i.Mode()&os.ModeSymlink != 0:
		return "l"
	}
	return "?"
}

func worldSize(i os.FileInfo) int64 {
	if i.Mode().IsRegular() {
		return i.Size()
	}
	return 0
}

// what ls and du say of root, by hand: their lines, and those of the error output
func lsByHand(t *testing.T, root string, unsaid map[string]int) (string, string) {
	var out, bad strings.Builder
	var walk func(d, p string)
	walk = func(d, p string) {
		if p == "" {
			fmt.Fprintf(&out, "%s:\n", root)
		} else {
			fmt.Fprintf(&out, "\n%s:\n", p)
		}
		is := sayable(t, d)
		for _, i := range is {
			fmt.Fprintf(&out, "%s %12d %s %s\n", worldLetter(i), worldSize(i), i.ModTime().UTC().Format("2006-01-02 15:04:05"), i.Name())
		}
		if n := unsaid[d]; n > 0 {
			fmt.Fprintf(&bad, "ls: %s: %d more, whose names cannot be said\n", strings.TrimSuffix(root+"/"+p, "/"), n)
		}
		for _, i := range is {
			if i.IsDir() {
				walk(filepath.Join(d, i.Name()), strings.TrimPrefix(p+"/"+i.Name(), "/"))
			}
		}
	}
	walk(root, "")
	return out.String(), bad.String()
}

func duByHand(t *testing.T, root string) string {
	var out strings.Builder
	var walk func(d, p string) int64
	walk = func(d, p string) int64 {
		sum := int64(0)
		for _, i := range sayable(t, d) {
			if sum += worldSize(i); i.IsDir() {
				sum += walk(filepath.Join(d, i.Name()), p+"/"+i.Name())
			}
		}
		fmt.Fprintf(&out, "%d\t%s\n", sum, p)
		return sum
	}
	walk(root, root)
	return out.String()
}

// said is what a program answers: its output, its error output, and its status.
func said(t *testing.T, exe string, args ...string) (string, string, int) {
	t.Helper()
	c := program(exe, args...)
	var out, bad strings.Builder
	c.Stdout, c.Stderr = &out, &bad
	c.Run()
	return strings.ReplaceAll(out.String(), "\r\n", "\n"), strings.ReplaceAll(bad.String(), "\r\n", "\n"), c.ProcessState.ExitCode()
}

// worldExample builds a program of examples/files.
func worldExample(t *testing.T, name, target string) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), name+".exe")
	if err := run("../../targets", "../../examples/files/"+name+".oro", target, exe, "../../lib", false, false, ""); err != nil {
		t.Fatalf("%s on %s: %v", name, target, err)
	}
	return exe
}

// WHAT IS IN A FOLDER: ls and du of random trees say what they are by hand, the same on both, an order of the names' bytes, a junction told and not gone into, and what cannot be said counted and not lost.
func TestAFolderIsListedAsItIs(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	var roots []string
	var unsaid []map[string]int
	for i := 0; i < 6; i++ {
		root := filepath.Join(t.TempDir(), "root")
		unsaid = append(unsaid, worldTree(t, root, r))
		roots = append(roots, root)
	}
	for _, target := range []string{"go", "windows"} {
		ls, du := worldExample(t, "ls", target), worldExample(t, "du", target)
		for i, root := range roots {
			out, bad := lsByHand(t, root, unsaid[i])
			if o, b, code := said(t, ls, root); o != out || b != bad || code != 0 {
				t.Errorf("%s: ls says, and ends with %d:\n%s%s\nand by hand it is\n%s%s", target, code, o, b, out, bad)
			}
			if o, b, code := said(t, du, root); o != duByHand(t, root) || b != "" || code != 0 {
				t.Errorf("%s: du says, and ends with %d:\n%s%s\nand by hand it is\n%s", target, code, o, b, duByHand(t, root))
			}
		}
		if o, b, code := said(t, du, filepath.Join(roots[0], "nothing")); o != "" || !strings.HasSuffix(b, "nothing: there is none\n") || code != 1 {
			t.Errorf("%s: du of nothing: %q %q %d", target, o, b, code)
		}
	}
}

// contents are the files and the folders under root, by their paths.
func contents(t *testing.T, root string) map[string]string {
	t.Helper()
	m := map[string]string{}
	var walk func(d, p string)
	walk = func(d, p string) {
		for _, i := range sayable(t, d) {
			q := p + "/" + i.Name()
			switch worldLetter(i) {
			case "d":
				m[q] = "a folder"
				walk(filepath.Join(d, i.Name()), q)
			case "-":
				b, err := os.ReadFile(filepath.Join(d, i.Name()))
				if err != nil {
					t.Fatal(err)
				}
				m[q] = "a file: " + string(b)
			}
		}
	}
	walk(root, "")
	return m
}

func sameContents(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// A FOLDER COPIED holds what it was made of; nothing is written over; what is no file and no folder is said, and the status is 1; a copy into the folder itself comes to an end.
func TestAFolderIsCopied(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	for _, target := range []string{"go", "windows"} {
		copy := worldExample(t, "copy", target)
		root := filepath.Join(t.TempDir(), "root")
		worldTree(t, root, r)
		big := make([]byte, 2500000)
		r.Read(big)
		os.WriteFile(filepath.Join(root, "big"), big, 0o666)
		want := contents(t, root)
		to := filepath.Join(t.TempDir(), "to")
		if o, b, code := said(t, copy, root, to); !sameContents(contents(t, to), want) || code != 1 || !strings.Contains(b, "/junction: neither a file nor a folder, not copied\n") {
			t.Errorf("%s: a copy that is not what it is of: %q %q %d", target, o, b, code)
		}
		if _, err := os.Lstat(filepath.Join(to, "junction")); err == nil {
			t.Errorf("%s: the junction was copied", target)
		}
		os.WriteFile(filepath.Join(to, "big"), []byte("kept"), 0o666)
		before := contents(t, to)
		if _, b, code := said(t, copy, root, to); code != 1 || !strings.HasSuffix(b, "is there already\n") || !sameContents(contents(t, to), before) {
			t.Errorf("%s: over a folder that is there: %q %d", target, b, code)
		}
		plain := filepath.Join(t.TempDir(), "plain")
		os.MkdirAll(filepath.Join(plain, "a", "b"), 0o777)
		os.WriteFile(filepath.Join(plain, "a", "f"), []byte("f"), 0o666)
		want = contents(t, plain)
		if o, b, code := said(t, copy, plain, filepath.Join(plain, "a", "b", "in")); code != 0 || b != "" || !sameContents(contents(t, filepath.Join(plain, "a", "b", "in")), want) {
			t.Errorf("%s: into itself: %q %q %d", target, o, b, code)
		}
	}
}

// PICTURES NAMED BY THEIR TIME: without --do nothing changes; with it each has its time's name, no file is lost, and a second time changes nothing.
func TestPicturesAreNamedByTheirTime(t *testing.T) {
	t.Parallel()
	for _, target := range []string{"go", "windows"} {
		photos, dir := worldExample(t, "photos", target), t.TempDir()
		at := time.Date(2024, 2, 29, 23, 59, 58, 0, time.UTC)
		for i, name := range []string{"IMG_1.JPG", "IMG_2.jpg", "x.png", "note.txt", "2024-02-29 23.59.58 2.jpg", "2024-02-29 23.59.59.jpeg"} {
			p := filepath.Join(dir, name)
			os.WriteFile(p, []byte(name), 0o666)
			when := at.Add(time.Duration(i/5) * time.Second)
			if name == "x.png" {
				when = time.Date(1999, 12, 31, 0, 0, 0, 0, time.UTC)
			}
			os.Chtimes(p, when, when)
		}
		before := contents(t, dir)
		plan, bad, code := said(t, photos, dir)
		if want := "IMG_1.JPG -> 2024-02-29 23.59.58.jpg\nIMG_2.jpg -> 2024-02-29 23.59.58 3.jpg\nx.png -> 1999-12-31 00.00.00.png\n"; plan != want || bad != "" || code != 0 || !sameContents(before, contents(t, dir)) {
			t.Errorf("%s: the plan is %q %q %d, or something changed", target, plan, bad, code)
		}
		if out, bad, code := said(t, photos, dir, "--do"); out != plan || bad != "" || code != 0 {
			t.Errorf("%s: done, it says %q %q %d", target, out, bad, code)
		}
		want := map[string]string{"/1999-12-31 00.00.00.png": "a file: x.png", "/2024-02-29 23.59.58.jpg": "a file: IMG_1.JPG", "/2024-02-29 23.59.58 2.jpg": "a file: 2024-02-29 23.59.58 2.jpg",
			"/2024-02-29 23.59.58 3.jpg": "a file: IMG_2.jpg", "/2024-02-29 23.59.59.jpeg": "a file: 2024-02-29 23.59.59.jpeg", "/note.txt": "a file: note.txt"}
		if got := contents(t, dir); !sameContents(got, want) {
			t.Errorf("%s: the folder holds %q", target, got)
		}
		if out, bad, code := said(t, photos, dir, "--do"); out != "" || bad != "" || code != 0 {
			t.Errorf("%s: a second time it says %q %q %d", target, out, bad, code)
		}
	}
}

// removing removes a place and all in it, or, given nothing, makes a temporary folder with something in it, says where, and leaves.
const removing = `use io
use next/files
use next/path
use os
use result

fn say(s ∈ String) () { ignore(io.print_line(s)) }

export fn main() {
    a = os.Args()
    if len(a) > 1 { case files.remove_all(a[1]) { result.'ok(_) -> say("ok"); result.'err(f) -> say(files.said(f)) } } else {
        r = files.temporary(fn(dir) {
            sub = path.in(dir, "sub")
            case files.make(sub) { result.'ok(_) -> (); result.'err(f) -> say(files.said(f)) }
            case files.write(path.in(sub, "f"), array { 1, 2, 3 }) { result.'ok(_) -> (); result.'err(f) -> say(files.said(f)) }
            case files.about(path.in(sub, "f")) { result.'ok(a) -> say(decimal(a.size)); result.'err(f) -> say(files.said(f)) }
            say(dir)
            7
        })
        case r { result.'ok(n) -> say(decimal(n)); result.'err(f) -> say(files.said(f)) }
    }
}
`

// ALL OF A FOLDER GOES AND NOTHING BESIDE IT: what a junction or a link in it stands for stays, a file that only may be read goes too, one held by another does not and is said, and the rest goes still. A
// temporary folder is a new one where the system keeps such, and is gone after.
func TestAFolderIsRemovedAndNothingBesideIt(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(planted.Seed(t)))
	for _, target := range []string{"go", "windows"} {
		dir := t.TempDir()
		src, exe := filepath.Join(dir, "p.oro"), filepath.Join(dir, "p.exe")
		os.WriteFile(src, []byte(removing), 0o644)
		if err := run("../../targets", src, target, exe, "../../lib", false, false, ""); err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		in, root := t.TempDir(), filepath.Join(dir, "root")
		plainTree := func() string {
			os.MkdirAll(filepath.Join(root, "a", "b", "c"), 0o777)
			out := filepath.Join(dir, "out")
			os.MkdirAll(out, 0o777)
			os.WriteFile(filepath.Join(out, "mine"), []byte("mine"), 0o666)
			if b, err := exec.Command("cmd", "/c", "mklink", "/J", filepath.Join(root, "a", "junction"), out).CombinedOutput(); err != nil {
				t.Fatalf("mklink: %v %s", err, b)
			}
			for i := 0; i < 40; i++ {
				os.WriteFile(filepath.Join(root, []string{"", "a", "a/b", "a/b/c"}[r.Intn(4)], fmt.Sprint("f", i)), nil, []os.FileMode{0o666, 0o444}[r.Intn(2)])
			}
			return filepath.Join(out, "mine")
		}
		mine := plainTree()
		if out, _, _ := said(t, exe, root); out != "ok\n" {
			t.Errorf("%s: %q", target, out)
		}
		if _, err := os.Lstat(root); err == nil {
			t.Errorf("%s: the folder is there still", target)
		}
		if b, _ := os.ReadFile(mine); string(b) != "mine" {
			t.Errorf("%s: what the junction stands for is gone", target)
		}
		// one that another keeps for itself: the folders to it stay, and the rest is gone
		plainTree()
		held, err := syscall.UTF16PtrFromString(filepath.Join(root, "a", "b", "held"))
		if err != nil {
			t.Fatal(err)
		}
		h, err := syscall.CreateFile(held, syscall.GENERIC_WRITE, 0, nil, syscall.CREATE_NEW, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		if out, _, _ := said(t, exe, root); out == "ok\n" || out == "" {
			t.Errorf("%s: with a file held: %q", target, out)
		}
		syscall.CloseHandle(h)
		var left []string
		filepath.Walk(root, func(p string, _ os.FileInfo, _ error) error {
			q, _ := filepath.Rel(root, p)
			left = append(left, filepath.ToSlash(q))
			return nil
		})
		if target == "windows" && !slices.Equal(left, []string{".", "a", "a/b", "a/b/held"}) {
			t.Errorf("%s: left are %q", target, left)
		}
		if out, _, _ := said(t, exe, filepath.Join(dir, "nothing")); out != "there is none\n" {
			t.Errorf("%s: of nothing: %q", target, out)
		}
		c := program(exe)
		c.Env = append(os.Environ(), "TMP="+in, "TEMP="+in)
		b, _ := c.CombinedOutput()
		lines := strings.Fields(string(b))
		if len(lines) != 3 || lines[0] != "3" || lines[2] != "7" || filepath.Dir(filepath.Clean(lines[1])) != filepath.Clean(in) {
			t.Errorf("%s: a temporary folder in %s: %q", target, in, b)
		}
		if es, _ := os.ReadDir(in); len(es) != 0 {
			t.Errorf("%s: %d left of a temporary folder", target, len(es))
		}
	}
}
