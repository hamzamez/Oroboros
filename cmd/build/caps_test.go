package build

import (
	"database/sql"
	"database/sql/driver"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/cmd/gen"
)

// someDriver is a driver in Go, standing for a user's: a session that may be pinged, reset and begun at a level, that takes a query with its context, and
// is neither asked whether it is valid nor given a statement with its context.
const someDriver = `package main

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
)

func main() { CapsMain() }

func init() { sql.Register("some", some{}) }

type some struct{}

func (some) Open(name string) (driver.Conn, error) {
	if name == "away" {
		return nil, errors.New("nobody there")
	}
	return some{}, nil
}
func (some) Prepare(string) (driver.Stmt, error)                               { return nil, errors.New("no statements") }
func (some) Close() error                                                      { return nil }
func (some) Begin() (driver.Tx, error)                                         { return nil, errors.New("no level") }
func (some) BeginTx(_ context.Context, o driver.TxOptions) (driver.Tx, error)   { return some{}, nil }
func (some) Commit() error                                                     { return nil }
func (some) Rollback() error                                                   { return nil }
func (some) Ping(context.Context) error                                        { return nil }
func (some) ResetSession(context.Context) error                                { return nil }
func (some) QueryContext(_ context.Context, q string, a []driver.NamedValue) (driver.Rows, error) {
	if q == "bad" {
		return nil, errors.New("a syntax error")
	}
	return &answer{}, nil
}

type answer struct{ n int }

func (*answer) Columns() []string { return []string{"id", "name", "price", "note"} }
func (*answer) Close() error      { return nil }
func (a *answer) Next(d []driver.Value) error {
	if a.n++; a.n > 2 {
		return io.EOF
	}
	d[0], d[1], d[2], d[3] = int64(a.n), []byte("ab"), 1.5, nil
	return nil
}
func (*answer) ColumnTypeDatabaseTypeName(i int) string    { return []string{"INTEGER", "VARCHAR", "DECIMAL", "TEXT"}[i] }
func (*answer) ColumnTypeLength(i int) (int64, bool)       { return 40, i == 1 }
func (*answer) ColumnTypeNullable(i int) (bool, bool)      { return i > 1, i != 1 }
func (*answer) ColumnTypePrecisionScale(i int) (int64, int64, bool) { return 10, 2, i == 2 }
`

// examples/db/caps.oro SAYS WHAT A DRIVER CAN DO, asked of the driver's own session in Conn.Raw (targets/go/database/sql.oro; golib-hosted-2026-12-23), and what
// the driver says of a query's columns. The driver is the test's.
func TestCapsSaysWhatADriverCanDo(t *testing.T) {
	t.Parallel()
	exe := withDriver(t, "../../examples/db/caps.oro", "caps", someDriver)
	can := "ping yes\nreset yes\nvalid no\nlevels yes\nprepare-context no\nexec no\nquery yes\n"
	for _, c := range []struct {
		args      []string
		out, errs string
		status    int
	}{
		{[]string{"some", "x"}, can, "", 0},
		{[]string{"some", "x", "SELECT"}, can + "id INTEGER not null\nname VARCHAR(40) null?\nprice DECIMAL(10,2) null\nnote TEXT null\n", "", 0},
		{[]string{"some", "x", "bad"}, can, "caps: a syntax error\n", 1},
		{[]string{"some", "away"}, "", "caps: nobody there\n", 1},
		{[]string{"none", "x"}, "", "caps: sql: unknown driver \"none\" (forgotten import?)\n", 1},
		{nil, "", "usage: caps DRIVER DSN [QUERY]\n", 2},
	} {
		if out, errs, status := ranFor(t, exe, "", c.args...); out != c.out || errs != c.errs || status != c.status {
			t.Errorf("%q: status %d\n%s%s\nwant %d\n%s%s", c.args, status, out, errs, c.status, c.out, c.errs)
		}
	}
}

// withDriver is the program src made a function of a Go program, whose text is main.
func withDriver(t *testing.T, src, name, main string) string {
	t.Helper()
	dir := t.TempDir()
	for f, text := range map[string]string{"go.mod": "module p\n\ngo 1.27\n", "driver.go": main} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := gen.Run(gen.Options{Targets: "../../targets", Path: "../../lib", Src: src, Target: "go",
		Out: filepath.Join(dir, "p.go"), Name: name, Package: "main", PackageSaid: true}); err != nil {
		t.Fatalf("gen: %v", err)
	}
	exe := filepath.Join(dir, "p.exe")
	build := exec.Command("go", "build", "-o", exe, ".")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return exe
}

// WHAT A COLUMN MAY BE, AND NULL (targets/go/database/sql.oro): a value read in each of the Null types and in the driver's own bytes, what each says it is, and a
// value scanned by the program, against what Go's own methods answer.
func TestNullsAreGos(t *testing.T) {
	t.Parallel()
	src := filepath.Join(t.TempDir(), "caps.oro") // someDriver calls CapsMain
	if err := os.WriteFile(src, []byte(`use go
use go/database/sql
use go/database/sql/DB
use go/database/sql/NullBool
use go/database/sql/NullByte
use go/database/sql/NullFloat64
use go/database/sql/NullInt16
use go/database/sql/NullInt32
use go/database/sql/NullInt64
use go/database/sql/NullString
use go/database/sql/RawBytes
use go/database/sql/Rows
use go/database/sql/driver
use go/database/sql/driver/NamedValue
use go/database/sql/driver/TxOptions
use go/fmt
use result

fn show(r) { case r { result.'ok(v) -> ignore(fmt.Printf("%v,%T ", v, v)); result.'err(e) -> ignore(fmt.Printf("%v ", e)) } }

export fn main() {
    show(NullString.Scan(12)); show(NullInt64.Scan("12")); show(NullByte.Scan(300)); show(NullBool.Scan("true")); show(NullFloat64.Scan("x"))
    show(NullInt16.Value(NullInt16.Of(-7, true))); show(NullInt32.Value(NullInt32.Of(9, false))); show(NullString.Value(NullString.Of("a", true)))
    ignore(fmt.Println())
    a = NamedValue.Of("n", 2, case NullString.Value(NullString.Of("v", true)) { result.'ok(v) -> v; result.'err(e) -> { ignore(e); abandon("a text") } })
    ignore(fmt.Println(NamedValue.Name(a), NamedValue.Ordinal(a), NamedValue.Value(a), TxOptions.Isolation(TxOptions.new(6, true)), TxOptions.ReadOnly(TxOptions.new(6, true))))
    case sql.Open("some", "x") {
        result.'err(e) -> ignore(fmt.Println(e))
        result.'ok(db) -> case DB.Query(db, "q") {
            result.'err(e) -> ignore(fmt.Println(e))
            result.'ok(rows) -> {
                loop i = 0 { !Rows.Next(rows) -> (); else -> {
                    (id, name, price, note, e) = Rows.Scan(rows, out sql.NullInt64, out sql.RawBytes, out sql.NullString, out sql.RawBytes)
                    case e { result.'err(x) -> ignore(fmt.Println(x)); result.'ok(u) -> {
                        case NullInt64.get(id) { 'some(n) -> ignore(fmt.Print(n, " ")); 'none -> () }
                        case NullString.get(price) { 'some(s) -> ignore(fmt.Print(s, " ")); 'none -> () }
                        ignore(fmt.Print(RawBytes.is_null(name), " ", RawBytes.is_null(note), " "))
                        ignore(fmt.Println(go.string_of_bytes(RawBytes.bytes(name))))
                    } }
                    again(if i < 9 { i + 1 } else { i })
                } }
            }
        }
    }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	exe := withDriver(t, src, "caps", someDriver)
	var want strings.Builder
	show := func(v any, err error) {
		if err != nil {
			fmt.Fprintf(&want, "%v ", err)
		} else {
			fmt.Fprintf(&want, "%v,%T ", v, v)
		}
	}
	scanned := func(n sql.Scanner, v any) {
		err := n.Scan(v)
		show(reflect.ValueOf(n).Elem().Interface(), err)
	}
	scanned(new(sql.NullString), 12)
	scanned(new(sql.NullInt64), "12")
	scanned(new(sql.NullByte), 300)
	scanned(new(sql.NullBool), "true")
	scanned(new(sql.NullFloat64), "x")
	show(sql.NullInt16{Int16: -7, Valid: true}.Value())
	show(sql.NullInt32{Int32: 9}.Value())
	show(sql.NullString{String: "a", Valid: true}.Value())
	fmt.Fprintf(&want, "\nn 2 v %d true\n", driver.TxOptions{Isolation: driver.IsolationLevel(sql.LevelSerializable)}.Isolation)
	want.WriteString("1 1.5 false true ab\n2 1.5 false true ab\n") // someDriver's two rows
	out, _, _ := ranFor(t, exe, "")
	if out != want.String() {
		t.Errorf("%s\nwant\n%s", out, want.String())
	}
}
