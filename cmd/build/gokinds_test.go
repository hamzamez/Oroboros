package build

import (
	"strings"
	"testing"
)

// THE SURVEY'S K, DECLARED (surveyk-2026-12-21): "a type from a package with no file" where time and io/fs have files. A Duration
// is the integer it is, `type Duration int64`: flag.Duration's default, through a template that names two packages (flag, time),
// and a failed command's CPU times, each at least 0; os.DirEntry is Go's alias of fs.DirEntry, one set by two names, bound here
// to an entry os.ReadDir gives; and zip's and tar's Writer.AddFS write a directory's files, here into a buffer that is not empty.
func TestTheSurveysKDeclared(t *testing.T) {
	t.Parallel()
	const src = `use go/flag
use go/os as gos
use go/os/exec
use go/os/exec/Cmd
use go/os/exec/ExitError
use go/errors
use go/fmt
use go/archive/zip
use go/archive/zip/Writer
use go/archive/tar
use go/archive/tar/Writer as TarWriter
use go/bytes
use go/bytes/Buffer
use result

export fn main() () {
    d = flag.Duration("wait", 1500000000, "how long")
    flag.Parse()
    ignore(fmt.Println(flag.durationValue(d)))
    (t, e) = gos.ReadDir(".")
    ignore(e)
    n = loop i = 0, k = 0 { i >= len(t) -> k; else -> { x ∈ gos.DirEntry = t[i]; ignore(x); again(i + 1, k + 1) } }
    ignore(fmt.Println(n > 0))
    b = bytes.NewBufferString("")
    w = zip.NewWriter(b)
    ignore(Writer.AddFS(w, gos.DirFS(".")))
    ignore(Writer.Close(w))
    ignore(fmt.Println(Buffer.Len(b) > 0))
    c = bytes.NewBufferString("")
    tw = tar.NewWriter(c)
    ignore(TarWriter.AddFS(tw, gos.DirFS(".")))
    ignore(TarWriter.Close(tw))
    ignore(fmt.Println(Buffer.Len(c) > 0))
    case Cmd.Run(exec.Command("go", "tool", "no-such-tool")) {
        result.'ok(u) -> ignore(fmt.Println("ran"))
        result.'err(err) -> case errors.AsType(exec.ExitError)(err) {
            'some(x) -> ignore(fmt.Println(ExitError.SystemTime(x) >= 0, ExitError.UserTime(x) >= 0))
            'none -> ignore(fmt.Println("no exit error"))
        }
    }
}
`
	got, err := runOnMayFail(t, src, "go")
	if want := "1500000000 true true true true true"; err != nil || got != want {
		t.Fatalf("%q, %v; want %q", got, err, want)
	}
	if !strings.Contains(src, "flag.Duration") {
		t.Fatal("the program no longer reads a duration")
	}
}
