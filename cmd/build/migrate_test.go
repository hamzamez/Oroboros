package build

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
)

// fakeDatabase is a driver in Go, standing for a user's: its data source is a file that holds, as JSON, the names remembered and the statements
// run, written at a commit and at no other time. A statement with BAD in it fails, after it has been recorded, as a server's may.
const fakeDatabase = `package main

import (
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"strings"
)

func main() { MigrateMain() }

func init() { sql.Register("fake", fake{}) }

type state struct{ Names, Ran []string }

type fake struct{}

type conn struct {
	path string
	now  state
	tx   bool
}

func (fake) Open(path string) (driver.Conn, error) {
	c := &conn{path: path}
	return c, c.load()
}

func (c *conn) load() error {
	c.now = state{}
	b, err := os.ReadFile(c.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, &c.now)
}

func (c *conn) save() error {
	b, err := json.Marshal(c.now)
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, b, 0o644)
}

func (c *conn) Prepare(q string) (driver.Stmt, error) { return &stmt{c, q}, nil }
func (c *conn) Close() error                          { return nil }
func (c *conn) Begin() (driver.Tx, error)             { c.tx = true; return c, nil }
func (c *conn) Commit() error                         { c.tx = false; return c.save() }
func (c *conn) Rollback() error                       { c.tx = false; return c.load() }

type stmt struct {
	c *conn
	q string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return strings.Count(s.q, "?") }

func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	switch {
	case strings.HasPrefix(s.q, "CREATE TABLE IF NOT EXISTS migrations "):
		return driver.ResultNoRows, nil
	case s.q == "INSERT INTO migrations (name) VALUES (?)":
		s.c.now.Names = append(s.c.now.Names, args[0].(string))
	default:
		s.c.now.Ran = append(s.c.now.Ran, s.q)
		if strings.Contains(s.q, "BAD") {
			return nil, errors.New("a syntax error")
		}
	}
	if !s.c.tx {
		return nil, errors.New("outside a transaction: " + s.q)
	}
	return driver.RowsAffected(1), nil
}

func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	if s.q != "SELECT COUNT(*) FROM migrations WHERE name = ?" {
		return nil, errors.New("not a query of this database: " + s.q)
	}
	n := int64(0)
	if slices.Contains(s.c.now.Names, args[0].(string)) {
		n = 1
	}
	return &rows{n: n}, nil
}

type rows struct {
	n    int64
	read bool
}

func (r *rows) Columns() []string { return []string{"COUNT(*)"} }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.read {
		return io.EOF
	}
	r.read, dest[0] = true, r.n
	return nil
}
`

// examples/db/migrate.oro RUNS WHAT A DATABASE HAS NOT HAD, each file and its name one transaction (targets/go/database/sql.oro;
// golib-net-2026-12-22). The program is a function of a Go program with a driver of the test's: a first run, a second with nothing to do, a file
// that fails and leaves the state as it was, and the run after it is mended, which goes on from there.
func TestMigrateRunsEachFileOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	write := func(name, text string) {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module migrate\n\ngo 1.27\n")
	write("fake.go", fakeDatabase)
	if err := gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: "../../examples/db/migrate.oro", Target: "go",
		Out: filepath.Join(dir, "migrate.go"), Name: "migrate", Package: "main", PackageSaid: true}); err != nil {
		t.Fatalf("gen: %v", err)
	}
	exe := filepath.Join(dir, "migrate.exe")
	build := exec.Command("go", "build", "-o", exe, ".")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	db := filepath.Join(dir, "state.json")
	step := func(what, wantOut, wantErr string, status int, names, ran []string) {
		t.Helper()
		cmd := program(exe, "fake", db, filepath.Join(dir, "sql"))
		var out, errs bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errs
		err := cmd.Run()
		got := 0
		if ee, ok := err.(*exec.ExitError); ok {
			got = ee.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		if out.String() != wantOut || errs.String() != wantErr || got != status {
			t.Errorf("%s: status %d, %q and %q; want %d, %q and %q", what, got, out.String(), errs.String(), status, wantOut, wantErr)
		}
		var s struct{ Names, Ran []string }
		if b, err := os.ReadFile(db); err == nil {
			if err := json.Unmarshal(b, &s); err != nil {
				t.Fatal(err)
			}
		}
		if !slices.Equal(s.Names, names) || !slices.Equal(s.Ran, ran) {
			t.Errorf("%s: the database has %q and ran %q; want %q and %q", what, s.Names, s.Ran, names, ran)
		}
	}
	write("sql/0002_it's.sql", "CREATE B")
	write("sql/0001_a.sql", "CREATE A")
	write("sql/notes.txt", "BAD")
	two, both := []string{"0001_a.sql", "0002_it's.sql"}, []string{"CREATE A", "CREATE B"}
	step("the first run", "0001_a.sql\n0002_it's.sql\n", "", 0, two, both)
	step("the second", "", "", 0, two, both)
	write("sql/0003_c.sql", "BAD C")
	write("sql/0004_d.sql", "CREATE D")
	step("a file that fails", "", "migrate: 0003_c.sql: a syntax error\n", 1, two, both)
	write("sql/0003_c.sql", "CREATE C")
	step("mended", "0003_c.sql\n0004_d.sql\n", "", 0, append(two, "0003_c.sql", "0004_d.sql"), append(both, "CREATE C", "CREATE D"))
	if out, err := program(exe, "none", db, filepath.Join(dir, "sql")).CombinedOutput(); err == nil || !bytes.Contains(out, []byte("unknown driver")) {
		t.Errorf("a driver nobody has: %v, %s", err, out)
	}
}
