package build

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// A driver whose every query answers the one value it is opened by, or NULL.
const oneRow = `package main

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"io"
)

type one struct{ v driver.Value; read bool }

func (o one) Open(name string) (driver.Conn, error) {
	if name == "" { return &one{}, nil }
	return &one{v: name}, nil
}
func (o *one) Prepare(string) (driver.Stmt, error)            { return o, nil }
func (o *one) Begin() (driver.Tx, error)                      { return nil, io.EOF }
func (o *one) Close() error                                   { return nil }
func (o *one) NumInput() int                                  { return 0 }
func (o *one) Exec([]driver.Value) (driver.Result, error)     { return nil, io.EOF }
func (o *one) Query([]driver.Value) (driver.Rows, error)      { return &one{v: o.v}, nil }
func (o *one) Columns() []string                              { return []string{"v"} }
func (o *one) Next(to []driver.Value) error {
	if o.read { return io.EOF }
	to[0], o.read = o.v, true
	return nil
}

func main() {
	sql.Register("one", one{})
	for _, v := range []string{"0007_z.sql", ""} {
		db, _ := sql.Open("one", v)
		fmt.Println(LastLast(db))
	}
}
`

// AN OUT CELL MAY BE OF A SET A CONSTRUCTOR MAKES (outformer-2026-12-23), `out sql.Null(go.bytestring)`, and what a host wrote there is
// known by its set, as its answer is.
func TestAnOutCellOfAFormersSet(t *testing.T) {
	const last = `use go
use go/database/sql
use go/database/sql/DB
use go/database/sql/Row
use go/database/sql/Null
use go/time
export fn last(db ∈ sql.DB) (go.bytestring) {
    (n, e) = Row.Scan(DB.QueryRow(db, "SELECT MAX(name) FROM migrations"), out sql.Null(go.bytestring))
    ignore(e)
    case Null.get(go.bytestring)(n) { 'some(s) -> s; 'none -> "nothing yet" }
}
`
	dir := t.TempDir()
	emit := func(src string) error {
		if err := os.WriteFile(filepath.Join(dir, "last.oro"), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		return gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: filepath.Join(dir, "last.oro"), Target: "go",
			Out: filepath.Join(dir, "last.go"), Name: "last", Package: "main", PackageSaid: true})
	}
	refused := func(what, src, want string) {
		t.Helper()
		if err := emit(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: want %q, got %v", what, want, err)
		}
	}
	other := strings.Replace(last, "Null.get(go.bytestring)(n)", "Null.get(time.Time)(n)", 1)
	const text = "use go/time\nuse go/encoding/json\nuse go/strings/Reader\n" +
		"export fn f(b ∈ Array(0..255)) (Int) { (v, r) = json.Unmarshal(b, out time.Time); ignore(r); Reader.Len(v) }\n"
	refused("another constructor's argument", other, "n is the host's `go/database/sql`.Null(go.bytestring), but `go/database/sql`.Null(`go/time`.Time) is required here")
	refused("a set nobody declares", strings.Replace(last, "out sql.Null(go.bytestring)", "out sql.Null(Name)", 1), "Name is not bound")
	refused("a constructor nobody declares", strings.Replace(last, "out sql.Null(", "out sql.Nul(", 1), "Nul is not bound")
	refused("a cell's host value where another is wanted", text, "v is the host's `go/time`.Time, but `go/strings`.Reader is required here")
	if planted.Due(t) {
		core.PlantSetsNamedOnly = true
		refused("with a constructor's set asked as a call", last, "Null is not bound")
		core.PlantSetsNamedOnly = false
		eval.PlantOutsSetUnknown, eval.PlantKindLeftUnasked = true, true // the typing, asked every claim of a kind the staging does not know (ADR 0294), says it too
		refused("with what a host wrote of no set", text, "does not verify")
		eval.PlantOutsSetUnknown, eval.PlantKindLeftUnasked = false, false
	}
	if err := emit(last); err != nil {
		t.Fatalf("gen: %v", err)
	}
	for name, text := range map[string]string{"go.mod": "module last\n\ngo 1.27\n", "one.go": oneRow} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	exe := filepath.Join(dir, "last.exe")
	c := exec.Command("go", "build", "-o", exe, ".")
	c.Dir = dir
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	out, err := program(exe).CombinedOutput()
	if got := strings.ReplaceAll(string(out), "\r\n", "\n"); err != nil || got != "0007_z.sql\nnothing yet\n" {
		t.Errorf("a column with a value, then with none: %q (%v)", got, err)
	}
}
