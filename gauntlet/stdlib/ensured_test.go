package stdlib

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math"
	"math/big"
	"math/rand"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/hamzamez/oroboros/core"
	"github.com/hamzamez/oroboros/emit"
	"github.com/hamzamez/oroboros/planted"
)

// WHAT A HOST DECLARATION SAYS OF GO IS BELIEVED: its `ensure`, the set each result is in, that a pure call answers, and
// that a table it was not lent `inout` is as it was. No compiler can prove any of it, and a false one proves anything
// (`bytes.Index` promised r ≤ len(s) − len(sep) at r = −1 until 2026-12-24, and a program that read past the empty table was
// accepted). So each is asked of the Go function itself.
//
// A program of Go's holds one function a declaration, the declaration's own template at its parameters, and answers what it
// is asked. The test draws the arguments, asks, and reads the claims: they are terms over ℤ, tables and texts, read here at
// the values themselves and never by Go's words. An object of Go's (an Addr, a Hash) is a value some declared function
// answered, kept in the program and named by a number; a symbol of the logic over one (`go/hash`.size) is what `means` says
// it is in Go.

// asked are the packages whose functions are called: they compute on the values they are given. A package that touches files,
// the network, processes, the environment, signals or the program's own running is not here. The impure ones among them
// (a buffer's writes, an encoder's) are asked only where the second list has the package.
var askedPure = strings.Fields(`cmp bytes strings strconv unicode unicode/utf8 unicode/utf16 math math/bits math/cmplx math/big
	math/rand math/rand/v2 sort slices maps container/list container/ring hash hash/adler32 hash/crc32 hash/crc64 hash/fnv
	hash/maphash index/suffixarray encoding/ascii85 encoding/asn1 encoding/base32 encoding/base64 encoding/binary encoding/csv
	encoding/hex encoding/json encoding/json/v2 encoding/json/jsontext encoding/pem encoding/xml crypto crypto/aes crypto/cipher
	crypto/des crypto/ecdh crypto/ecdsa crypto/ed25519 crypto/elliptic crypto/hkdf crypto/hmac crypto/md5 crypto/mldsa
	crypto/mlkem crypto/pbkdf2 crypto/rc4 crypto/rsa crypto/sha1 crypto/sha256 crypto/sha3 crypto/sha512 crypto/subtle
	html path path/filepath net/netip net/url net/textproto net/mail mime mime/quotedprintable text/scanner text/tabwriter
	text/template/parse mime/multipart regexp regexp/syntax time image image/color image/color/palette image/draw image/gif image/png
	image/jpeg go/token go/constant go/scanner go/version go/types go/ast go/build/constraint uuid reflect log/slog errors unique
	io bufio fmt compress/flate compress/gzip compress/zlib compress/lzw compress/bzip2 archive/tar debug/elf debug/macho
	debug/pe debug/dwarf`)

var askedImpure = strings.Fields(`bytes strings strconv unicode/utf8 unicode/utf16 math/big math/rand math/rand/v2 sort slices maps
	container/list container/ring hash hash/adler32 hash/crc32 hash/crc64 hash/fnv hash/maphash index/suffixarray
	encoding/ascii85 encoding/base32 encoding/base64 encoding/binary encoding/csv encoding/hex encoding/json/jsontext encoding/pem
	crypto crypto/aes crypto/cipher crypto/des crypto/ed25519 crypto/hmac crypto/md5 crypto/rc4 crypto/sha1 crypto/sha256 crypto/sha3
	crypto/sha512 crypto/subtle net/netip net/url mime/quotedprintable text/tabwriter regexp image image/color image/draw go/token
	uuid crypto/ecdh crypto/ecdsa crypto/mldsa crypto/mlkem archive/tar encoding/xml go/constant go/types mime/multipart net/mail net/textproto regexp/syntax
	text/scanner text/template/parse image/gif image/png image/jpeg bufio compress/flate compress/gzip compress/zlib compress/lzw io`)

// askedToo are the impure declarations asked of the packages the second list has not.
var askedToo = strings.Fields(`go/fmt.Append go/fmt.Appendf go/fmt.Appendln go/time/Time.AppendFormat #raw:go/log/slog/Level:AppendText
	go/reflect.Append go/reflect.AppendSlice go/reflect.MakeMap go/reflect.MakeSlice go/reflect.New go/reflect/Value.Convert`)

// means is each symbol of the logic over Go's objects as Go says it, its arguments $0, $1, ….
var means = map[string]string{
	"go/crypto.available":            "$0.Available()",
	"go/crypto.number":               "uint64($0)",
	"go/crypto/cipher.blocks":        "$0.BlockSize()",
	"go/crypto/cipher.modes":         "$0.BlockSize()",
	"go/crypto/cipher.nonces":        "$0.NonceSize()",
	"go/crypto/cipher.overhead":      "$0.Overhead()",
	"go/crypto/elliptic.on":          "$0.IsOnCurve($1, $2)",
	"go/crypto/ecdsa.curve":          "$0.Curve",
	"go/crypto/ecdsa.scalars":        "$0.Curve",
	"go/crypto/rsa.factors":          "len($0.Primes)",
	"go/encoding/json/jsontext.kind": "uint8($0.Kind())",
	"go/hash.factorySize":            "$0().Size()",
	"go/hash.size":                   "$0.Size()",
	"go/image/gif.frames":            "len($0.Image)",
	"go/math/big.sign":               "$0.Sign()",
	"go/net/netip.bits":              "$0.BitLen()",
	"go/net/netip.mapped":            "$0.Is4In6()",
	"go/reflect.exported":            "$0.CanInterface()",
	"go/reflect.head":                "uint($0.Kind())",
	"go/reflect.kind":                "uint($0.Kind())",
	"go/reflect.settable":            "$0.CanSet()",
	"go/regexp/syntax.insts":         "len($0.Inst)",
	"go/regexp/syntax.simple":        "simple($0)",
	"go/sort.places":                 "$0.Len()",
}

// hostValue is a value as the two programs write it to each other: K its kind (i an integer, b a truth value, s a text, y a
// table of bytes, l a table, m a map, f a double's bits, c a complex, p what a cell holds, h an object of Go's, by its number,
// fn a function that answers one of those given, n none).
type hostValue struct {
	K string
	N string      `json:",omitempty"`
	S []byte      `json:",omitempty"`
	L []hostValue `json:",omitempty"`
	H int         `json:",omitempty"`
}

func (v hostValue) String() string {
	switch v.K {
	case "i":
		return v.N
	case "b":
		return strconv.FormatBool(v.N == "1")
	case "s":
		return strconv.Quote(string(v.S))
	case "y":
		return fmt.Sprintf("array%v", v.S)
	case "f":
		return fmt.Sprint(doubleOf(v.N))
	case "h":
		return fmt.Sprintf("object %d", v.H)
	case "n":
		return "nil"
	case "fn":
		return fmt.Sprintf("a function answering among %v", v.L)
	}
	return fmt.Sprintf("%s%v", map[string]string{"l": "array", "m": "map", "c": "complex", "p": "cell"}[v.K], v.L)
}

func intValue(n *big.Int) hostValue { return hostValue{K: "i", N: n.String()} }
func textValue(s string) hostValue  { return hostValue{K: "s", S: []byte(s)} }
func doubleValue(f float64) hostValue {
	return hostValue{K: "f", N: strconv.FormatUint(math.Float64bits(f), 16)}
}
func boolValue(b bool) hostValue {
	if b {
		return hostValue{K: "b", N: "1"}
	}
	return hostValue{K: "b", N: "0"}
}

func doubleOf(s string) float64 {
	u, _ := strconv.ParseUint(s, 16, 64)
	return math.Float64frombits(u)
}

// ---------------------------------------------------------------- the sets

// integers is the range a set of integers is, nil at an end it has none.
func integers(tg *emit.Target, ty string) (lo, hi *big.Int, ok bool) {
	switch ty {
	case "int":
		return big.NewInt(math.MinInt64), big.NewInt(math.MaxInt64), true
	case core.U64Type:
		return new(big.Int), new(big.Int).SetUint64(math.MaxUint64), true
	case core.BigType:
		return nil, nil, true
	}
	return core.IntRangeBig(ty)
}

// argType is Go's spelling of what a template is given at a set: an integer is held as the word that holds it, which the
// template converts, and an element or a callback's parameter as the set is spelled.
func argType(tg *emit.Target, ty string) (string, error) {
	if _, _, ok := integers(tg, ty); ok {
		ty = tg.ValueType(ty)
	}
	if n, ok := strings.CutPrefix(ty, emit.CallbackPrefix); ok {
		c, sig, ok := tg.CallbackDecl(n)
		if !ok || sig.Lent || sig.Raw || strings.HasPrefix(c.Result, "prod(") && c.Result != "prod()" {
			return "", fmt.Errorf("a function whose answer is a product, or that is lent a buffer")
		}
		var ps []string
		for _, t := range c.Params {
			s, err := spelledHost(tg, t)
			if err != nil {
				return "", err
			}
			ps = append(ps, s)
		}
		r := ""
		if c.Result != "" && c.Result != "prod()" {
			var err error
			if r, err = spelledHost(tg, c.Result); err != nil {
				return "", err
			}
		}
		return "func(" + strings.Join(ps, ", ") + ") " + r, nil
	}
	return spelledHost(tg, ty)
}

func spelledHost(tg *emit.Target, ty string) (string, error) {
	s := tg.HostType(ty)
	if s == "" || strings.Contains(s, "/*") {
		return "", fmt.Errorf("a set with no spelling in Go, %s", ty)
	}
	return s, nil
}

// shapeOf is the shape a value of the set crosses in.
func shapeOf(tg *emit.Target, ty string) string {
	if _, _, ok := integers(tg, ty); ok {
		return "i"
	}
	switch ty {
	case "bool":
		return "b"
	case "string", "go.bytestring":
		return "s"
	case "f64", "go.float64":
		return "f"
	case "go.complex128":
		return "c"
	}
	if k, e, ok := core.MapTypes(ty); ok {
		if a, b := shapeOf(tg, k), shapeOf(tg, e); a != "h" && !strings.Contains(b, "h") {
			return "{" + a + b
		}
		return "h"
	}
	if e := core.ArrayElem(ty); e != "" {
		if e == "int 0 255" {
			return "y"
		}
		return "[" + shapeOf(tg, e)
	}
	if e := core.CellElem(ty); e != "" {
		return "*" + shapeOf(tg, e)
	}
	return "h"
}

// aRounding says a set is F64 or a format within it.
func aRounding(ty string) bool { _, ok := core.FloatGrid(ty); return ok }

// outside says what of a value is not in its declared set, "" for nothing.
func outside(tg *emit.Target, ty string, v hostValue) string {
	if lo, hi, ok := integers(tg, ty); ok {
		if v.K == "n" {
			return "nil is no integer"
		}
		n, _ := new(big.Int).SetString(v.N, 10)
		if lo != nil && (n.Cmp(lo) < 0 || n.Cmp(hi) > 0) {
			return fmt.Sprintf("%s is not in %s..%s", n, lo, hi)
		}
		return ""
	}
	switch ty {
	case "string":
		if !utf8.Valid(v.S) {
			return fmt.Sprintf("%q is no text of Unicode's scalars", v.S)
		}
	case "f64":
		if f := doubleOf(v.N); math.IsNaN(f) || math.IsInf(f, 0) {
			return fmt.Sprintf("%v is no number", f)
		}
	default:
		if g, ok := core.FloatGrid(ty); ok {
			if s := outside(tg, "f64", v); s != "" {
				return s
			}
			if x := new(big.Rat).SetFloat64(doubleOf(v.N)); !g.Contains(x) || !g.InRange(x) {
				return fmt.Sprintf("%s is not in %s", v.N, ty)
			}
		}
	}
	if k, e, ok := core.MapTypes(ty); ok && v.K == "m" {
		for i := 0; i+1 < len(v.L); i += 2 {
			if s := outside(tg, k, v.L[i]) + outside(tg, e, v.L[i+1]); s != "" {
				return s
			}
		}
	}
	if e := core.ArrayElem(ty); e != "" && v.K == "l" {
		for _, x := range v.L {
			if s := outside(tg, e, x); s != "" {
				return s
			}
		}
	}
	return ""
}

// ---------------------------------------------------------------- the claims

// THE MEANING OF A CLAIM. An integer is a *big.Int, a double a float64, a table a []any, a text a string, an object its
// hostValue; a rational, which only the inside of a `round` is, a *big.Rat.

type cannotRead string

func lift(v hostValue) any {
	switch v.K {
	case "i":
		n, _ := new(big.Int).SetString(v.N, 10)
		return n
	case "b":
		return v.N == "1"
	case "s":
		return string(v.S)
	case "f":
		return doubleOf(v.N)
	case "y":
		t := make([]any, len(v.S))
		for i, b := range v.S {
			t[i] = big.NewInt(int64(b))
		}
		return t
	case "l":
		t := make([]any, len(v.L))
		for i, x := range v.L {
			t[i] = lift(x)
		}
		return t
	}
	return v
}

// made is a constructor's value, 'ok(x), and the unit one of no name.
type made struct {
	by string
	of []any
}

func alike(a, b any) bool {
	switch a := a.(type) {
	case *big.Int:
		b, ok := b.(*big.Int)
		return ok && a.Cmp(b) == 0
	case []any:
		b, ok := b.([]any)
		return ok && slices.EqualFunc(a, b, alike)
	case hostValue:
		return true // an object is what it is; no table of them is compared
	case made:
		b, ok := b.(made)
		return ok && a.by == b.by && alike(a.of, b.of)
	case float64:
		b, ok := b.(float64)
		return ok && (a == b || math.IsNaN(a) && math.IsNaN(b))
	}
	return a == b
}

// meaning reads a claim at the values its names have; call asks Go for a function or a symbol of the logic at some.
type meaning struct {
	names map[string]any
	call  func(name string, args []hostValue) (hostValue, error)
	raw   map[string]hostValue
	// before is what a symbol said of the arguments before the call, by the term as it is written: read in an `ensure` that says of one what it is after, x'
	before map[string]any
}

func (m *meaning) holds(t *core.Term) (ok bool, err error) {
	defer func() {
		if e := recover(); e != nil {
			c, is := e.(cannotRead)
			if !is {
				panic(e)
			}
			err = fmt.Errorf("%s", string(c))
		}
	}()
	return m.at(t, nil).(bool), nil
}

func (m *meaning) at(t *core.Term, bound [][]any) any {
	cannot := func(f string, a ...any) any { panic(cannotRead(fmt.Sprintf(f, a...))) }
	switch t.Kind {
	case core.KInt:
		return big.NewInt(t.Int)
	case core.KBool:
		return t.Int != 0
	case core.KStr:
		return t.Str
	case core.KDec:
		if t.Dec.Q.IsInt64() && t.Dec.Q.Int64() == 1 {
			return t.Dec.P
		}
		return new(big.Rat).SetFrac(t.Dec.P, t.Dec.Q)
	case core.KBound:
		return bound[len(bound)-1-t.Depth][t.Index]
	case core.KName:
		if v, ok := m.names[t.Name]; ok {
			return v
		}
		if strings.Contains(t.Name, "'") {
			return made{by: t.Name}
		}
		return cannot("the name %s", t.Name)
	case core.KApp:
	default:
		if core.ShowTerm(t) == "()" {
			return made{}
		}
		return cannot("%s", core.ShowTerm(t))
	}
	if len(m.before) > 0 {
		if v, ok := m.before[core.ShowTerm(t)]; ok {
			return v
		}
	}
	op, as := t.Kids[0], t.Kids[1:]
	if op.Kind == core.KName && op.Name == "sort.count" && len(as) == 4 { // of a set, which says nothing of a table's own elements
		as = as[1:]
	}
	if op.Kind != core.KName || m.names[op.Name] != nil { // a table at an index
		tab, ok := m.at(op, bound).([]any)
		if !ok || len(as) != 1 {
			return cannot("an application of %s", core.ShowTerm(op))
		}
		i := m.at(as[0], bound).(*big.Int)
		if i.Sign() < 0 || i.Cmp(big.NewInt(int64(len(tab)))) >= 0 {
			return cannot("a claim that reads past a table: %s at %s", core.ShowTerm(t), i)
		}
		return tab[i.Int64()]
	}
	if strings.Contains(op.Name, ".'") || strings.HasPrefix(op.Name, "'") {
		v := made{by: op.Name}
		for _, a := range as {
			v.of = append(v.of, m.at(a, bound))
		}
		return v
	}
	truth := func(i int) bool { return m.at(as[i], bound).(bool) }
	switch op.Name {
	case "if":
		if truth(0) {
			return m.at(as[1], bound)
		}
		return m.at(as[2], bound)
	case "#implies":
		return !truth(0) || truth(1)
	case "#iff":
		return truth(0) == truth(1)
	case "#forall", "#exists":
		all := op.Name == "#forall"
		for _, x := range m.over(as[0], bound) {
			if m.at(as[1].Kids[0], append(slices.Clone(bound), []any{x})).(bool) != all {
				return !all
			}
		}
		return all
	}
	var vs []any
	for _, a := range as {
		vs = append(vs, m.at(a, bound))
	}
	switch op.Name {
	case "len":
		switch x := vs[0].(type) {
		case []any:
			return big.NewInt(int64(len(x)))
		case string:
			return big.NewInt(int64(utf8.RuneCountInString(x)))
		}
	case "bytes-of-string", "go.bytes-of-string", "utf8-encode":
		return lift(hostValue{K: "y", S: []byte(vs[0].(string))})
	case "utf8-valid":
		var b []byte
		for _, x := range vs[0].([]any) {
			b = append(b, byte(x.(*big.Int).Int64()))
		}
		return utf8.Valid(b)
	case "go.finite":
		f := vs[0].(float64)
		return !math.IsNaN(f) && !math.IsInf(f, 0)
	case "elems": // is the second among the first's
		return slices.ContainsFunc(vs[0].([]any), func(x any) bool { return alike(x, vs[1]) })
	case "sort.count": // how many of a table's first n are v
		n := 0
		for _, x := range vs[0].([]any)[:vs[1].(*big.Int).Int64()] {
			if alike(x, vs[2]) {
				n++
			}
		}
		return big.NewInt(int64(n))
	case "hamming.weight": // how many of the n lowest digits of x are 1
		n := 0
		for i := range vs[0].(*big.Int).Int64() {
			n += int(vs[1].(*big.Int).Bit(int(i)))
		}
		return big.NewInt(int64(n))
	case "round":
		if vs[0] == "f64" && vs[2] == "nearest" {
			f, _ := rational(vs[1]).Float64()
			return f
		}
		if ty, ok := vs[0].(string); ok && vs[2] == "nearest" {
			if g, isFloat := core.FloatGrid(ty); isFloat { // a format within F64 (ADR 0291), by the compiler's one procedure
				f, _ := g.Round(rational(vs[1]), "nearest").Float64()
				return f
			}
		}
	}
	if len(vs) == 2 {
		if r, ok := arithmetic(op.Name, vs[0], vs[1]); ok {
			return r
		}
	}
	if op.Name == "-" && len(vs) == 1 {
		return new(big.Int).Neg(vs[0].(*big.Int))
	}
	var args []hostValue
	for _, v := range vs {
		args = append(args, lower(v))
	}
	v, err := m.call(op.Name, args)
	if err != nil {
		return cannot("%s", err)
	}
	return lift(v)
}

// over is what a bound variable ranges over: an interval, or ℤ, which only a count of a table's elements is stated over and
// whose instances but the elements are 0 = 0; those, and one that is no element.
func (m *meaning) over(set *core.Term, bound [][]any) []any {
	if set.Kind == core.KApp && set.Kids[0].Name == ".." {
		lo, hi := m.at(set.Kids[1], bound).(*big.Int), m.at(set.Kids[2], bound).(*big.Int)
		if n := new(big.Int).Sub(hi, lo); n.Cmp(big.NewInt(1<<16)) > 0 {
			panic(cannotRead("a ∀ over more than 65,536"))
		}
		var out []any
		for i := new(big.Int).Set(lo); i.Cmp(hi) <= 0; i = new(big.Int).Add(i, big.NewInt(1)) {
			out = append(out, i)
		}
		return out
	}
	if set.Kind == core.KName && (set.Name == "int" || set.Name == "Int") {
		out := []any{big.NewInt(424242)}
		for _, v := range m.names {
			if t, ok := v.([]any); ok {
				for _, x := range t {
					if n, ok := x.(*big.Int); ok {
						out = append(out, n)
					}
				}
			}
		}
		return out
	}
	panic(cannotRead("a ∀ over " + core.ShowTerm(set)))
}

func rational(x any) *big.Rat {
	switch x := x.(type) {
	case *big.Rat:
		return x
	case *big.Int:
		return new(big.Rat).SetInt(x)
	case float64:
		if r := new(big.Rat).SetFloat64(x); r != nil {
			return r
		}
	}
	panic(cannotRead(fmt.Sprintf("%v as a rational", x)))
}

// arithmetic is Σ_L's operations of two arguments: ℤ's, a quotient truncated toward 0 and mod in [0, m) (integers.md); an
// order of two doubles is theirs, and a sum of them ℚ's.
func arithmetic(op string, x, y any) (any, bool) {
	a, ok1 := x.(*big.Int)
	b, ok2 := y.(*big.Int)
	if ok1 && ok2 {
		switch op {
		case "+":
			return new(big.Int).Add(a, b), true
		case "-":
			return new(big.Int).Sub(a, b), true
		case "*":
			return new(big.Int).Mul(a, b), true
		case "/", "%", "mod":
			if b.Sign() == 0 {
				panic(cannotRead("a quotient by 0"))
			}
			if op == "/" {
				return new(big.Int).Quo(a, b), true
			}
			if op == "%" {
				return new(big.Int).Rem(a, b), true
			}
			return new(big.Int).Mod(a, new(big.Int).Abs(b)), true
		}
	}
	switch op {
	case "=", "==":
		return alike(x, y), true
	case "!=":
		return !alike(x, y), true
	case "<", "<=", ">", ">=":
		c, unordered := 0, false
		switch {
		case ok1 && ok2:
			c = a.Cmp(b)
		default:
			for i, z := range []any{x, y} { // ±∞ and NaN are Go's order's, and what is finite ℚ's
				if f, is := z.(float64); is && (math.IsNaN(f) || math.IsInf(f, 0)) {
					unordered = math.IsNaN(f)
					if c = 1; (f > 0) != (i == 0) {
						c = -1
					}
					return !unordered && slices.Contains(map[int][]string{-1: {"<", "<="}, 1: {">", ">="}}[c], op), true
				}
			}
			c = rational(x).Cmp(rational(y))
		}
		return !unordered && map[string]bool{"<": c < 0, "<=": c <= 0, ">": c > 0, ">=": c >= 0}[op], true
	case "+":
		return new(big.Rat).Add(rational(x), rational(y)), true
	case "-":
		return new(big.Rat).Sub(rational(x), rational(y)), true
	case "*":
		return new(big.Rat).Mul(rational(x), rational(y)), true
	case "/", "÷":
		if d := rational(y); d.Sign() != 0 {
			return new(big.Rat).Quo(rational(x), d), true
		}
		panic(cannotRead("a quotient by 0"))
	}
	return nil, false
}

func lower(x any) hostValue {
	switch x := x.(type) {
	case *big.Int:
		return intValue(x)
	case bool:
		return boolValue(x)
	case string:
		return textValue(x)
	case float64:
		return doubleValue(x)
	case hostValue:
		return x
	case []any:
		v := hostValue{K: "l"}
		for _, e := range x {
			v.L = append(v.L, lower(e))
		}
		return v
	}
	panic(cannotRead(fmt.Sprintf("a %T given to a function", x)))
}

// ---------------------------------------------------------------- Go's program

// asking is one declaration and what was asked of it.
type asking struct {
	name string // as the target holds it
	p    emit.Prim
	why  string // why it cannot be asked, "" while it can

	made, tried, unmet, full, deep int
	bad                            *badCall
	without                        string // what it was not given, or why its `where` could not be read
	unread                         string // a clause that could not be read
	public                         bool   // a program may name it
	ended                          bool   // a call of it ended Go's program: it is asked no more
}

type badCall struct {
	args, results, what string
	times               int
}

var goPath = regexp.MustCompile("`?go/([a-z0-9/]+)`?")

// packageOf is the Go package a declaration is of, "" where it is of none.
func packageOf(name string) string {
	n := name
	if strings.HasPrefix(n, "#") {
		n = strings.Replace(n[strings.Index(n, ":")+1:], ":", ".", 1)
	}
	n, ok := strings.CutPrefix(n, "go/")
	if !ok {
		return ""
	}
	n = n[:strings.Index(n+".", ".")]
	for n != "." && n != "" && path.Base(n)[0] >= 'A' && path.Base(n)[0] <= 'Z' {
		n = path.Dir(n)
	}
	return n
}

// ownResults are the results the host itself gives, the others a buffer it was lent and wrote.
func ownResults(p emit.Prim) []string {
	if p.Kind == "stmt" { // its value is an argument, which it changed
		return nil
	}
	if len(p.Results) == 0 {
		if p.Result == "prod()" || p.Result == "" {
			return nil
		}
		return []string{p.Result}
	}
	var out []string
	for j, r := range p.Results {
		if !inPlaceComponent(p, j) {
			out = append(out, r)
		}
	}
	return out
}

// function is the declaration's call as Go's text, and the packages it names.
func function(tg *emit.Target, name string, p emit.Prim) (string, []string, error) {
	paths := map[string]bool{"math/big": true}
	for _, s := range append(append([]string{p.Import}, p.Externs...), p.TypeImports...) {
		if s != "" {
			paths[s] = true
		}
	}
	mod := packageOf(name)
	if mod != "" {
		paths[mod] = true
	}
	of := func(ty string) {
		if n, ok := strings.CutPrefix(ty, emit.CallbackPrefix); ok {
			c, _, _ := tg.CallbackDecl(n)
			ty = strings.Join(append(slices.Clone(c.Params), c.Result), " ")
		}
		for _, m := range goPath.FindAllStringSubmatch(ty, -1) {
			paths[m[1]] = true
		}
		if s := tg.HostType(ty); strings.Contains(s, "time.") {
			paths["time"] = true
		}
	}
	var b strings.Builder
	var xs []string
	fmt.Fprintf(&b, "\ttable[%q] = func(a []V, c *call) {\n", name)
	for i, ty := range p.Args {
		s, err := argType(tg, ty)
		if err != nil {
			return "", nil, err
		}
		of(ty)
		xs = append(xs, fmt.Sprintf("x%d", i))
		fmt.Fprintf(&b, "\t\tx%d := arg[%s](a[%d])\n", i, s, i)
	}
	fmt.Fprintf(&b, "\t\tc.began = true\n")
	form := emit.Fill(p.Form, xs...)
	rs := ownResults(p)
	if len(rs) == 0 {
		fmt.Fprintf(&b, "\t\t%s\n", form)
	} else {
		if _, hi, ok := integers(tg, rs[0]); ok && len(p.Args) == 0 && hi != nil && !hi.IsInt64() {
			form = "uint64(" + form + ")"
		}
		for j := range rs {
			if j > 0 {
				b.WriteString(", ")
			} else {
				b.WriteString("\t\t")
			}
			fmt.Fprintf(&b, "r%d", j)
		}
		fmt.Fprintf(&b, " := %s\n", form)
		for j, r := range rs {
			fmt.Fprintf(&b, "\t\tout(c, r%d, %q)\n", j, shapeOf(tg, r))
		}
	}
	var tables []string
	for i, ty := range p.Args {
		if sh := shapeOf(tg, ty); core.ArrayElem(ty) != "" {
			tables = append(tables, xs[i])
			if !strings.Contains(sh, "h") {
				fmt.Fprintf(&b, "\t\tpost(c, %d, x%d, %q)\n", i, i, sh)
			}
		}
	}
	for _, n := range p.New {
		j := max(n, 0)
		if len(p.Results) > 0 {
			for k := range n { // its place among the host's own
				if inPlaceComponent(p, k) {
					j--
				}
			}
		}
		if n >= 0 && len(p.Results) > 0 && inPlaceComponent(p, n) || j >= len(rs) || core.ArrayElem(rs[j]) == "" || len(tables) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\t\tfresh(c, r%d, %s)\n", j, strings.Join(tables, ", "))
	}
	b.WriteString("\t}\n")
	return b.String(), slices.Sorted(maps.Keys(paths)), nil
}

// symbol is a symbol of the logic as Go computes it.
func symbol(tg *emit.Target, name string, p emit.Prim, meant string) (string, []string, error) {
	for i := range p.Args {
		meant = strings.ReplaceAll(meant, "$"+strconv.Itoa(i), "%["+strconv.Itoa(i+1)+"]s")
	}
	p.Kind, p.Form, p.Results, p.InPlace, p.New = "expr", meant, nil, nil, nil
	if strings.Contains(meant, "Can") || strings.Contains(meant, ".Is") || strings.Contains(meant, "Avail") || strings.HasPrefix(meant, "simple") {
		p.Result = "bool"
	}
	return function(tg, name, p)
}

// written is Go's program: the harness, and a file a package, its imports those its text names.
func written(tg *emit.Target, as []*asking) map[string]string {
	text, imports, helpers := map[string][]string{}, map[string]map[string]bool{}, map[string]bool{}
	var put func(f, src string, paths []string)
	put = func(f, src string, paths []string) {
		text[f] = append(text[f], src)
		if imports[f] == nil {
			imports[f] = map[string]bool{}
		}
		for _, p := range paths {
			name := emit.GoHelper(p)
			if name == "" {
				imports[f][p] = true
			} else if !helpers[name] { // a function of Go's text that the template calls
				helpers[name] = true
				put("func_"+name+".go", p+"\n", slices.DeleteFunc(slices.Clone(paths), func(q string) bool { return emit.GoHelper(q) != "" }))
			}
		}
	}
	file := func(name string) string { return "of_" + strings.ReplaceAll(packageOf(name), "/", "_") + ".go" }
	for _, a := range as {
		if a.why != "" {
			continue
		}
		src, paths, err := function(tg, a.name, a.p)
		if err != nil {
			a.why = err.Error()
			continue
		}
		put(file(a.name), src, paths)
	}
	for _, n := range slices.Sorted(maps.Keys(means)) {
		if p, ok := tg.Prims.Get(n); ok {
			if src, paths, err := symbol(tg, n, p, means[n]); err == nil {
				put(file(n), src, paths)
			}
		}
	}
	for n, p := range tg.Prims.All() { // what tells a set's none from its objects, where it is no nil
		if strings.HasPrefix(n, "#niche:") && p.Kind == "expr" && p.Form != "%s == nil" {
			if src, paths, err := function(tg, n, p); err == nil {
				put(file(n), src, paths)
			}
		}
	}
	out := map[string]string{"main.go": hostHarness}
	for f, fs := range text {
		body := strings.Join(fs, "")
		var b strings.Builder
		b.WriteString("package main\n\nimport (\n")
		for _, p := range slices.Sorted(maps.Keys(imports[f])) {
			base := emit.GoPackageName(p)
			body = strings.ReplaceAll(body, tg.GoMark(p)+".", base+".")
			if regexp.MustCompile(`\b` + base + `\.[A-Z]`).MatchString(body) {
				fmt.Fprintf(&b, "\t%q\n", p)
			}
		}
		if strings.HasPrefix(f, "of_") {
			body = "func init() {\n" + body + "}\n"
		}
		b.WriteString(")\n\n" + body)
		out[f] = b.String()
	}
	return out
}

// ---------------------------------------------------------------- the questions

// asker draws, asks and reads.
type asker struct {
	t       *testing.T
	tg      *emit.Target
	rng     *rand.Rand
	exe     string
	wait    time.Duration
	cmd     *exec.Cmd
	in      io.WriteCloser
	replies chan hostReply
	stderr  *bytes.Buffer
	most    *big.Int         // no integer above it is given to a call whose work is as much as the integer
	begun   int              // how many times Go's program was started
	pools   map[string]*pool // objects some call answered, by their set
	kinds   []string         // the sets that have one, as they came
	from    map[int]string
	heard   map[string][]heard  // what a package's functions answered last
	feeds   map[string][]string // the sets whose objects are in a set
}

// pool is some objects of one set, by the declaration that answered them.
type pool struct {
	by []string
	of map[string][]hostValue
}

// heard is some answer, by the sets of its parts.
type heard struct {
	sets []string
	vs   []hostValue
}

type hostReply struct {
	R, P  []hostValue
	Panic string
	Wrong string
	ended bool
}

func (h *asker) start() {
	h.begun++
	h.kinds = nil
	h.heard, h.from = map[string][]heard{}, map[int]string{}
	h.pools, h.feeds, h.stderr = map[string]*pool{}, map[string][]string{}, &bytes.Buffer{}
	h.cmd = exec.Command(h.exe)
	h.cmd.Dir = filepath.Dir(h.exe)
	h.cmd.Stderr = h.stderr
	h.cmd.Env = append(os.Environ(), "TMP="+h.cmd.Dir, "TEMP="+h.cmd.Dir, "TMPDIR="+h.cmd.Dir)
	in, err := h.cmd.StdinPipe()
	if err != nil {
		h.t.Fatal(err)
	}
	out, err := h.cmd.StdoutPipe()
	if err != nil {
		h.t.Fatal(err)
	}
	if err := h.cmd.Start(); err != nil {
		h.t.Fatal(err)
	}
	replies := make(chan hostReply)
	h.in, h.replies = in, replies
	go func() {
		d := json.NewDecoder(bufio.NewReaderSize(out, 1<<16))
		for {
			var r hostReply
			if d.Decode(&r) != nil {
				replies <- hostReply{ended: true}
				return
			}
			replies <- r
		}
	}()
}

func (h *asker) stop() {
	if h.cmd != nil {
		h.in.Close()
		h.cmd.Process.Kill()
		h.cmd.Wait()
		h.cmd = nil
	}
}

// ending is the line of what a program wrote that says why it ended, some package's own messages before it.
var ending = regexp.MustCompile(`^(runtime: |fatal error: |panic: |more than a gigabyte)`)

// send asks Go's program for one call. A call that ends the program, or does not answer in time, is told as a panic is.
func (h *asker) send(f string, args []hostValue) hostReply {
	if h.cmd == nil {
		return hostReply{Panic: "Go's program had ended"}
	}
	b, err := json.Marshal(struct {
		F string
		A []hostValue
	}{f, args})
	if err != nil {
		h.t.Fatal(err)
	}
	if _, err := h.in.Write(append(b, '\n')); err != nil {
		h.stop()
		return hostReply{Panic: "Go's program had ended"}
	}
	clock := time.NewTimer(h.wait)
	defer clock.Stop()
	select {
	case r := <-h.replies:
		if r.ended {
			h.cmd.Wait()
			h.cmd = nil
			said := strings.Split(strings.TrimSpace(h.stderr.String()), "\n")
			i := max(0, slices.IndexFunc(said, func(s string) bool { return ending.MatchString(s) }))
			return hostReply{ended: true, Panic: "it ended the program: " + said[i]}
		}
		return r
	case <-clock.C:
		h.stop()
		return hostReply{ended: true, Panic: fmt.Sprintf("it did not answer in %s", h.wait)}
	}
}

// observe is a pure function or a symbol of the logic at some values, as a claim names one.
func (h *asker) observe(name string, args []hostValue) (hostValue, error) {
	p, ok := h.tg.Prims.Get(name)
	if !ok || !p.Spec && (!p.Pure || len(p.Results) > 0) {
		return hostValue{}, fmt.Errorf("the function %s", name)
	}
	if p.Form == "%s == nil" && len(args) == 1 { // whether a host's error is none, asked here
		n := "0"
		if args[0].K == "n" {
			n = "1"
		}
		return hostValue{K: "b", N: n}, nil
	}
	r := h.send(name, args)
	if len(r.R) != 1 {
		return hostValue{}, fmt.Errorf("the function %s, which answers %s%s", name, r.Panic, r.Wrong)
	}
	if p.SpecBool { // a truth value of the logic is 0 or 1
		return hostValue{K: "i", N: r.R[0].N}, nil
	}
	return r.R[0], nil
}

// texts are those worth asking of a function that reads one: numerals, addresses, times, paths, expressions, documents.
var texts = []string{"A", "Name", "", "a", "0", "-1", "1", "42", "007", "0x1F", "1e3", "3.25", "-0.5", "Inf", "NaN", "true", "false", "T", " ", "a b  c", ",", "a,b,c",
	"abcabc", "aaaa", "ABC abc", "é", "日本語", "ß", "İ", "\xff\xfe", "a\xffb", "\x00", "a\nb\n", "\t x \r\n", "\"q\"", "'c'", "`r`", "\"a\\n\\u00e9\"", "127.0.0.1", "10.0.0.0/8",
	"::1", "::ffff:1.2.3.4", "fe80::1%eth0", "1.2.3.4:80", "[::1]:80", "http://u:p@h.com:8/a/b?q=1&r=%20#f", "/a/b/../c/./d.txt", "a/b.c", "C:\\x\\y.z", "*.txt", "[a-z]?",
	"a(b)*c|d", "(?P<n>x+)y", "$1-${n}", "text/html; charset=utf-8", "a@b.co", "Bob <bob@x.org>", "{\"a\":[1,2.5,null,true]}", "[1,2]", "null", "<a b=\"c\">d</a>",
	"&lt;&#39;&amp;", "2006-01-02", "2024-02-29T12:30:00Z", "1h30m", "Mon", "UTC", "6ba7b810-9dad-11d1-80b4-00c04fd430c8", "go1.21.3", "%d %s %v", "a=b;c=d", "QUJD", "4142", "x*y+1", "main"}

// plain are the streams given where any is asked: they hold their own bytes. One that reads another may be given back to it, and
// neither ends.
var plain = []string{"go/bytes.Reader", "go/strings.Reader", "go/strings.Builder"}

func (h *asker) text(valid bool) string {
	switch h.rng.Intn(6) {
	case 0, 1, 2:
		if s := texts[h.rng.Intn(len(texts))]; !valid || utf8.ValidString(s) {
			return s
		}
	case 3:
		if !valid {
			b := make([]byte, h.rng.Intn(9))
			h.rng.Read(b)
			return string(b)
		}
	}
	var b strings.Builder
	for range h.rng.Intn(9) {
		b.WriteRune([]rune("aab bc01.,/-:=AZ\n\"é€𝄞")[h.rng.Intn(21)])
	}
	return b.String()
}

// integer draws from a range: its ends and what is beside them, what is near 0, and any.
func (h *asker) integer(lo, hi *big.Int, wide bool) *big.Int {
	if lo == nil && h.most != nil {
		return new(big.Int).Rand(h.rng, h.most)
	}
	if lo == nil {
		n := new(big.Int).Rand(h.rng, new(big.Int).Lsh(big.NewInt(1), uint(1+h.rng.Intn(200))))
		if h.rng.Intn(2) == 0 {
			n.Neg(n)
		}
		return n
	}
	if h.most != nil && hi.Cmp(h.most) > 0 && lo.Cmp(h.most) < 0 {
		hi = h.most
	}
	if h.most != nil && lo.Cmp(new(big.Int).Neg(h.most)) < 0 {
		lo = new(big.Int).Neg(h.most)
	}
	in := func(n *big.Int) bool { return n.Cmp(lo) >= 0 && n.Cmp(hi) <= 0 }
	for range 20 {
		var n *big.Int
		switch h.rng.Intn(7) {
		case 0:
			n = new(big.Int).Add(lo, big.NewInt(int64(h.rng.Intn(2))))
		case 1:
			n = new(big.Int).Sub(hi, big.NewInt(int64(h.rng.Intn(2))))
		case 2, 3:
			n = big.NewInt(int64(h.rng.Intn(20) - 3))
		case 4:
			n = big.NewInt(int64(h.rng.Intn(300)))
		default:
			if !wide {
				continue
			}
			n = new(big.Int).Rand(h.rng, new(big.Int).Lsh(big.NewInt(1), uint(1+h.rng.Intn(64))))
			if h.rng.Intn(2) == 0 {
				n.Neg(n)
			}
		}
		if in(n) && (wide || new(big.Int).Abs(n).Cmp(big.NewInt(1<<15)) < 0 || h.rng.Intn(2) == 0 && (n.Cmp(lo) == 0 || n.Cmp(hi) == 0)) {
			return n
		}
	}
	n := new(big.Int).Sub(hi, lo)
	return n.Add(lo, n.Rand(h.rng, n.Add(n, big.NewInt(1))))
}

var doubles = []float64{0, math.Copysign(0, -1), 1, -1, 0.5, 0.1, 1.5, 3.25, -2.75, 1e10, 1e-10, 1e300, 5e-324, math.MaxFloat64, 1 << 53, math.Pi}

// draw is a value of a set, false where there is none to give: no object of the set was made yet.
func (h *asker) draw(ty string, wide bool) (hostValue, bool) {
	if lo, hi, ok := integers(h.tg, ty); ok {
		return intValue(h.integer(lo, hi, wide)), true
	}
	if n, ok := strings.CutPrefix(ty, emit.CallbackPrefix); ok {
		v := hostValue{K: "fn", N: strconv.Itoa(h.rng.Int())}
		if c, _, _ := h.tg.CallbackDecl(n); c.Result != "" && c.Result != "prod()" {
			var among []hostValue
			for range 1 + h.rng.Intn(4) {
				x, ok := h.draw(c.Result, false)
				if !ok {
					return x, false
				}
				among = append(among, x)
			}
			v.L = []hostValue{{K: "l", L: among}}
		}
		return v, true
	}
	switch ty {
	case "bool":
		return boolValue(h.rng.Intn(2) == 0), true
	case "string", "go.bytestring":
		return textValue(h.text(ty == "string")), true
	case "f64", "go.float64":
		switch h.rng.Intn(8) {
		case 0:
			if ty != "f64" {
				return doubleValue([]float64{math.NaN(), math.Inf(1), math.Inf(-1)}[h.rng.Intn(3)]), true
			}
		case 1, 2:
			return doubleValue(h.rng.NormFloat64() * 100), true
		}
		return doubleValue(doubles[h.rng.Intn(len(doubles))]), true
	case "go.complex128":
		x, _ := h.draw("go.float64", wide)
		y, _ := h.draw("go.float64", wide)
		return hostValue{K: "c", L: []hostValue{x, y}}, true
	case "any", "go.Value":
		if len(h.kinds) > 0 && h.rng.Intn(5) == 0 {
			return h.draw(h.kinds[h.rng.Intn(len(h.kinds))], wide)
		}
		return h.draw([]string{"int -9223372036854775808 9223372036854775807", "string", "bool", "go.float64", "array int 0 255"}[h.rng.Intn(5)], wide)
	}
	if e := core.ArrayElem(ty); e != "" {
		n := h.rng.Intn(6)
		if e == "int 0 255" {
			if h.rng.Intn(3) == 0 {
				return hostValue{K: "y", S: []byte(h.text(false))}, true
			}
			b := make([]byte, h.rng.Intn(20))
			h.rng.Read(b)
			if h.rng.Intn(2) == 0 { // few letters, so that one table is found in another
				for i := range b {
					b[i] = 'a' + b[i]%2
				}
				b = b[:min(len(b), 1+h.rng.Intn(8))]
			}
			return hostValue{K: "y", S: b}, true
		}
		v := hostValue{K: "l"}
		for range n {
			x, ok := h.draw(e, wide)
			if !ok {
				return v, false
			}
			v.L = append(v.L, x)
		}
		return v, true
	}
	if k, e, ok := core.MapTypes(ty); ok {
		v := hostValue{K: "m"}
		for range h.rng.Intn(4) {
			x, ok1 := h.draw(k, wide)
			y, ok2 := h.draw(e, wide)
			if !ok1 || !ok2 {
				return v, false
			}
			v.L = append(v.L, x, y)
		}
		return v, true
	}
	if e := core.CellElem(ty); e != "" {
		x, ok := h.draw(e, wide)
		return hostValue{K: "p", L: []hostValue{x}}, ok
	}
	from, known := h.feeds[ty]
	if !known {
		for _, k := range h.kinds {
			if h.feedsOn(ty, k) {
				from = append(from, k)
			}
		}
		h.feeds[ty] = from
	}
	if len(from) == 0 {
		return hostValue{}, false
	}
	p := h.pools[from[h.rng.Intn(len(from))]]
	by := p.of[p.by[h.rng.Intn(len(p.by))]]
	return by[h.rng.Intn(len(by))], true
}

// feedsOn says that an object of k is one of ty. A stream asked for is given a plain one.
func (h *asker) feedsOn(ty, k string) bool {
	return k == ty || h.tg.Subsumes(k, ty) && (!strings.HasPrefix(ty, "go/io.") || slices.Contains(plain, k))
}

// keep adds an object to those of its set, a few of each declaration that answers one. A function of the target's own, which no
// program names, may answer what no program is given.
func (h *asker) keep(a *asking, ty string, v hostValue) {
	if v.K != "h" || ty == "any" || ty == "go.Value" || !a.public || unkept[a.name] {
		return
	}
	h.from[v.H] = a.name
	p := h.pools[ty]
	if p == nil {
		p = &pool{of: map[string][]hostValue{}}
		h.pools[ty], h.kinds = p, append(h.kinds, ty)
		for t := range h.feeds {
			if h.feedsOn(t, ty) {
				h.feeds[t] = append(h.feeds[t], ty)
			}
		}
	}
	switch vs := p.of[a.name]; {
	case len(vs) == 0:
		p.by = append(p.by, a.name)
		p.of[a.name] = []hostValue{v}
	case len(vs) < 8:
		p.of[a.name] = append(vs, v)
	default:
		vs[h.rng.Intn(len(vs))] = v
	}
}

// shown is said with what an object is.
func (h *asker) shown(v hostValue) string {
	s := h.said(v)
	if v.K == "h" && h.cmd != nil {
		if r := h.send("#show", []hostValue{v}); len(r.R) == 1 {
			s += " " + strconv.Quote(string(r.R[0].S))
		}
	}
	return s
}

// isNone says that what is to be an object is Go's nil, or what the target declares is a set's none.
func (h *asker) isNone(ty string, v hostValue) bool {
	if shapeOf(h.tg, ty) != "h" || ty == "error" || ty == "any" || ty == "go.Value" || strings.HasPrefix(ty, emit.CallbackPrefix) {
		return false
	}
	if v.K == "n" {
		return !slices.Contains(nilIsOne, ty)
	}
	niche := "#niche:" + strings.Replace(ty, ".", ":", 1)
	if p, ok := h.tg.Prims.Get(niche); !ok || p.Form == "%s == nil" {
		return false
	}
	r := h.send(niche, []hostValue{v})
	return len(r.R) == 1 && r.R[0].N == "1"
}

// said is a value as a failure tells it, an object by what answered it.
func (h *asker) said(v hostValue) string {
	if v.K == "h" {
		return "an object of " + h.from[v.H]
	}
	if v.K == "l" {
		var xs []string
		for _, x := range v.L {
			xs = append(xs, h.said(x))
		}
		return "array[" + strings.Join(xs, " ") + "]"
	}
	return v.String()
}

func (h *asker) meaning(p emit.Prim, args []hostValue) *meaning {
	m := &meaning{names: map[string]any{}, call: h.observe}
	for i, n := range p.Names {
		m.names[n] = lift(args[i])
	}
	return m
}

// arguments draws a declaration's, until its `where` holds of them: an equality or an order of a length or of an integer is
// met by making it so.
func (h *asker) arguments(a *asking) (args []hostValue, met bool, err error) {
	p := a.p
	wide := p.Pure
	if most := costly[declaration(a.name)]; most > 0 {
		h.most = big.NewInt(most)
		defer func() { h.most = nil }()
	}
	for _, r := range ownResults(p) {
		if s := shapeOf(h.tg, r); s == "h" || s == "s" || s[0] == '[' || s == "y" {
			wide = false
		}
	}
	args = make([]hostValue, len(p.Args))
	for i, ty := range p.Args {
		if i < len(p.Bounds) && p.Bounds[i] != "" {
			bs := strings.Split(p.Bounds[i], "|")
			b := bs[h.rng.Intn(len(bs))]
			lo, hi, _ := core.IntRangeBig(b)
			if l, u, ok := integers(h.tg, ty); ok && l != nil { // both hold
				if l.Cmp(lo) > 0 {
					lo = l
				}
				if u.Cmp(hi) < 0 {
					hi = u
				}
			}
			args[i] = intValue(h.integer(lo, hi, wide))
			continue
		}
		v, ok := h.draw(ty, wide)
		if !ok {
			return nil, false, fmt.Errorf("no call made an object of %s", core.ShowSet(ty))
		}
		for _, w := range args[:i] {
			if v.K == "h" && w.K == "h" && w.H == v.H && !p.Pure { // two names of one object that is written
				return nil, false, nil
			}
		}
		args[i] = v
	}
	if noTypeParam[a.name] && slices.ContainsFunc(args, h.typeParam) {
		return nil, false, nil
	}
	if h.most == nil && h.rng.Intn(3) == 0 { // what one function of a package answers another takes
		for i := 0; i < len(args); i++ {
			var fit []heard
			for _, x := range h.heard[packageOf(a.name)] {
				if k := len(x.sets); i+k <= len(args) && slices.Equal(p.Args[i:i+k], x.sets) && (i >= len(p.Bounds) || p.Bounds[i] == "") {
					fit = append(fit, x)
				}
			}
			if len(fit) > 0 {
				i += copy(args[i:], fit[h.rng.Intn(len(fit))].vs) - 1
			}
		}
	}
	for n, v := range given[declaration(a.name)] {
		i := slices.Index(p.Names, n)
		if i < 0 {
			h.t.Errorf("%s is given a %s here, and its declaration has none: its parameters are %v", a.name, n, p.Names)
			continue
		}
		if len(v) == 1 || h.rng.Intn(4) > 0 {
			args[i] = v[h.rng.Intn(len(v))]
		}
	}
	if p.Where == nil {
		return args, true, nil
	}
	cs := ensureConjuncts(p.Where)
	if t := small(a.name); t != nil {
		cs = append(cs, t)
	}
	for range 6 {
		all := true
		m := h.meaning(p, args)
		for _, c := range cs {
			ok, err := m.holds(c)
			if err != nil {
				return nil, false, err
			}
			if !ok {
				all = false
				if !h.mend(p, args, m, c) {
					return args, false, nil
				}
				m = h.meaning(p, args)
			}
		}
		if all {
			return args, true, nil
		}
	}
	return args, false, nil
}

// typeParam says that a value is one of Go's type parameters, or holds one.
func (h *asker) typeParam(v hostValue) bool {
	if v.K == "l" {
		return slices.ContainsFunc(v.L, h.typeParam)
	}
	if v.K != "h" || h.cmd == nil {
		return false
	}
	r := h.send("#show", []hostValue{v})
	return len(r.R) == 1 && regexp.MustCompile(`^\*types\.(TypeParam|Alias) `).Match(r.R[0].S)
}

// mend changes one argument so that a comparison of its length, or of itself, holds.
func (h *asker) mend(p emit.Prim, args []hostValue, m *meaning, c *core.Term) bool {
	if c.Kind != core.KApp || len(c.Kids) != 3 || c.Kids[0].Kind != core.KName {
		return false
	}
	flip := map[string]string{"=": "=", "<=": ">=", "<": ">", ">=": "<=", ">": "<"}
	op, l, r := c.Kids[0].Name, c.Kids[1], c.Kids[2]
	if flip[op] == "" {
		return false
	}
	set := func(op string, l, r *core.Term) (done bool) {
		length := l.Kind == core.KApp && len(l.Kids) == 2 && l.Kids[0].Kind == core.KName && l.Kids[0].Name == "len"
		if length {
			l = l.Kids[1]
		}
		if l.Kind != core.KName {
			return false
		}
		i := slices.Index(p.Names, l.Name)
		if i < 0 {
			return false
		}
		defer func() {
			if e := recover(); e != nil {
				if _, is := e.(cannotRead); !is {
					panic(e)
				}
				done = false
			}
		}()
		n, ok := m.at(r, nil).(*big.Int)
		if !ok {
			return false
		}
		more := big.NewInt(int64(h.rng.Intn(3)))
		switch op {
		case ">=":
			n = new(big.Int).Add(n, more)
		case ">":
			n = new(big.Int).Add(n, more.Add(more, big.NewInt(1)))
		case "<=":
			n = new(big.Int).Sub(n, more)
		case "<":
			n = new(big.Int).Sub(n, more.Add(more, big.NewInt(1)))
		}
		if !length {
			if args[i].K != "i" || outside(h.tg, p.Args[i], intValue(n)) != "" {
				return false
			}
			args[i] = intValue(n)
			return true
		}
		if n.Sign() < 0 || n.Cmp(big.NewInt(1<<16)) > 0 {
			return false
		}
		k := int(n.Int64())
		switch args[i].K {
		case "y":
			b := make([]byte, k)
			h.rng.Read(b)
			copy(b, args[i].S)
			args[i] = hostValue{K: "y", S: b}
		case "l":
			v := hostValue{K: "l", L: slices.Clone(args[i].L[:min(k, len(args[i].L))])}
			for len(v.L) < k {
				x, ok := h.draw(core.ArrayElem(p.Args[i]), false)
				if !ok {
					return false
				}
				v.L = append(v.L, x)
			}
			args[i] = v
		default:
			return false
		}
		return true
	}
	if h.rng.Intn(4) == 0 {
		return set(flip[op], r, l) || set(op, l, r)
	}
	return set(op, l, r) || set(flip[op], r, l)
}

// ask asks one call of a declaration, and says what of its answer is not as declared.
func (h *asker) ask(a *asking) {
	p := a.p
	var args []hostValue
	var met bool
	var err error
	for i := 0; i < 8 && !met; i++ {
		if args, met, err = h.arguments(a); err != nil {
			break
		}
	}
	a.tried++
	if err != nil {
		a.without = err.Error()
		return
	}
	if !met {
		a.unmet++
		return
	}
	before := h.before(p, args)
	r := h.send(a.name, args)
	if strings.HasPrefix(r.Wrong, "harness: an object, a ") { // two packages' types of one spelling (rand.Source), which the loader takes for one
		a.unmet++
		return
	}
	if strings.HasPrefix(r.Wrong, "harness: ") {
		a.unread = r.Wrong
		return
	}
	a.made++
	a.without = ""
	wrong := func(results []hostValue, f string, xs ...any) {
		b := &badCall{what: fmt.Sprintf(f, xs...), times: 1}
		for _, x := range args {
			b.args += " " + h.shown(x)
		}
		for _, x := range results {
			b.results += " " + h.shown(x)
		}
		if a.bad != nil {
			b.times += a.bad.times
			if len(a.bad.args) <= len(b.args) {
				a.bad.times++
				return
			}
		}
		a.bad = b
	}
	if strings.Contains(r.Panic, "more than a gigabyte") { // what the calls before it keep, or its own once and again: no declaration says what room there is
		a.full++
		a.ended = a.full > 1
		return
	}
	if strings.Contains(r.Panic, "stack exceeds") && a.deep == 0 { // a stream made of itself, by a Reset to one that reads it: once is the draw's, twice the declaration's
		a.deep++
		return
	}
	if r.Panic != "" {
		a.ended = a.ended || r.ended
		if panics[declaration(a.name)] != "" && !r.ended {
			return
		}
		wrong(nil, "it panics: %s", r.Panic)
		return
	}
	// the results as the declaration numbers them, a buffer it was lent among them
	var rs []hostValue
	sets := p.Results
	if len(sets) == 0 && p.Result != "" && p.Result != "prod()" {
		sets = []string{p.Result}
	}
	own := r.R
	for j := range sets {
		switch at := slices.IndexFunc(p.InPlace, func(ip emit.InPlace) bool { return ip.Result == j }); {
		case at >= 0:
			rs = append(rs, r.P[p.InPlace[at].Arg])
		case p.Kind == "stmt" && len(args) == 0:
			return
		case p.Kind == "stmt":
			if p.Value < len(r.P) && r.P[p.Value].K != "" {
				rs = append(rs, r.P[p.Value])
			} else {
				rs = append(rs, args[p.Value])
			}
		default:
			rs = append(rs, own[0])
			own = own[1:]
		}
	}
	if !a.public && len(rs) == 1 && aRounding(p.Result) && outside(h.tg, "f64", rs[0]) != "" { // a rounding, which only the compiler calls, where it has proven the term finite
		a.made--
		a.unmet++
		return
	}
	if r.Wrong != "" {
		wrong(rs, "%s", r.Wrong)
	}
	// a result beside an error, or beside a false one of a declaration the loader takes apart, is dropped: it is no result
	failed := nils[a.name] != "" && rs[0].K == "n"
	if k := len(sets) - 1; k > 0 {
		failed = failed || sets[k] == "error" && rs[k].K != "n" || sets[k] == "bool" && rs[k].N == "0" && strings.HasPrefix(a.name, "#raw:")
	}
	for j, ty := range sets {
		if s := outside(h.tg, ty, rs[j]); s != "" && !failed {
			wrong(rs, "its result is not in its set: %s", s)
			failed = true
		}
		if h.isNone(ty, rs[j]) {
			// an Option's, which the loader takes apart; of a declaration that is none, no object where one is said
			if !strings.HasPrefix(a.name, "#raw:") && !failed {
				wrong(rs, "it answers none, which its set does not say")
			}
		} else if !failed {
			h.keep(a, ty, rs[j])
		}
	}
	if pkg := packageOf(a.name); !failed && p.Kind == "expr" && len(rs) > 0 && !slices.ContainsFunc(rs, func(v hostValue) bool { return v.K == "n" || v.K == "h" || len(v.L) > 64 || len(v.S) > 4096 }) {
		if hs := h.heard[pkg]; len(hs) < 40 {
			h.heard[pkg] = append(hs, heard{sets, rs})
		} else {
			hs[h.rng.Intn(len(hs))] = heard{sets, rs}
		}
	}
	for i, ty := range p.Args {
		if core.ArrayElem(ty) != "" && core.BufferElem(ty) == "" && i < len(r.P) && r.P[i].K != "" && !alike(lift(r.P[i]), lift(args[i])) {
			wrong(rs, "it writes its table %s", p.Names[i])
		}
	}
	if p.Ensures == nil {
		return
	}
	m := h.meaning(p, args)
	m.before = before
	for i, n := range p.Names { // an object is its name in the host, which says what it is now
		if args[i].K == "h" {
			m.names[n+"'"] = m.names[n]
		}
	}
	for j := range rs {
		m.names[core.ResultComponent(j)] = lift(rs[j])
	}
	if len(rs) == 1 {
		m.names[core.ResultName] = lift(rs[0])
	}
	for _, c := range ensureConjuncts(p.Ensures) {
		ok, err := m.holds(c)
		if err != nil {
			a.unread = "its `ensure`: " + err.Error()
			continue
		}
		if !ok {
			wrong(rs, "it ensures %s", core.ShowTerm(c))
		}
	}
}

// ---------------------------------------------------------------- the test

// declared are the target's host functions, each with why it is not asked where it is not. One over a set of the caller's is
// asked at ℤ's word and at Go's strings.
func declared(tg *emit.Target) []*asking {
	var names []string
	for n := range tg.Prims.All() {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []*asking
	for _, n := range names {
		p, _ := tg.Prims.Get(n)
		if p.Kind != "expr" && p.Kind != "stmt" || p.Form == "" || p.Spec {
			continue
		}
		if i := strings.Index(n, "#"); i > 0 || i == 0 && !strings.HasPrefix(n, "#raw:") || strings.Contains(n, "#seg") || strings.Contains(n, "#lend") {
			continue // another's image: a segment's, a lent buffer's, a niche's
		}
		if len(p.Static) == 0 {
			out = append(out, &asking{name: n, p: p, why: unasked(n, p), public: public(tg, n)})
			continue
		}
		if why := unasked(n, p); why != "" {
			out = append(out, &asking{name: n, p: p, why: why})
			continue
		}
		made := false
		for _, at := range []string{"int -9223372036854775808 9223372036854775807", "go.bytestring"} {
			ts := make([]string, len(p.Static))
			for i := range ts {
				ts[i] = at
			}
			if in, err := tg.Instantiate(n, ts); err == nil {
				q, _ := tg.Prims.Get(in)
				out = append(out, &asking{name: in, p: q, why: unasked(n, q), public: public(tg, n)})
				made = true
			}
		}
		if !made {
			out = append(out, &asking{name: n, p: p, why: "a set of the caller's that neither ℤ's word nor Go's strings is"})
		}
	}
	return out
}

// public says that a program may name a declaration, by the module's interface.
func public(tg *emit.Target, n string) bool {
	if raw, ok := strings.CutPrefix(n, "#raw:"); ok {
		n = strings.Replace(raw, ":", ".", 1)
	}
	i := strings.LastIndex(n, "/") + 1
	i += strings.Index(n[i:]+".", ".")
	return i < len(n) && tg.Interface[n[:i]][n[i+1:]]
}

func unasked(n string, p emit.Prim) string {
	pkg := packageOf(n)
	switch {
	case strings.HasPrefix(n, "proc/") || strings.HasPrefix(n, "#raw:proc/"):
		return "the compiler's own"
	case pkg == "" && !p.Pure:
		return "the language's own, impure"
	case p.Pure && pkg != "" && !slices.Contains(askedPure, pkg):
		return "its package is not among those asked"
	case !p.Pure && !slices.Contains(askedImpure, pkg) && !slices.Contains(askedToo, n):
		return "impure, and its package is not among those asked"
	case p.Result == "empty":
		return "it never returns"
	case len(p.CellParams) > 0 || len(p.Outs) > 0:
		return "it writes through a cell"
	case pkg == "" && slices.Contains(p.Args, "any"):
		return "an operation of the language's at every sort"
	case leftOut[declaration(n)] != "":
		return leftOut[declaration(n)]
	}
	return ""
}

// leftOut are declarations not asked, each with why.
var leftOut = map[string]string{
	"go/go/types/Named.SetUnderlying":     "a type may be made of itself, which Go measures without end",
	"#raw:go/image/gif:Encode":            "an image.Uniform has 10¹⁸ places",
	"go/go/types/TypeParam.SetConstraint": "a type parameter may be made its own constraint, which Go runs without end",
	"#raw:go/image/png:Encode":            "an image.Uniform has 10¹⁸ places", "#raw:go/image/png/Encoder:Encode": "an image.Uniform has 10¹⁸ places", "#raw:go/image/jpeg:Encode": "an image.Uniform has 10¹⁸ places",
	"go/net/textproto/Pipeline.StartRequest": "it waits for the request before it", "go/net/textproto/Pipeline.StartResponse": "it waits for the response before it",
	"#raw:go/math/big/Int:ModSqrt": "of an odd p that is no prime it may not answer, as its declaration says",
	"#raw:go/io/PipeReader:Read":   "it waits for the pipe's other end", "#raw:go/io/PipeWriter:Write": "it waits for the pipe's other end",
	"#raw:go/io:Copy": "it copies until its reader ends, and one that reads what is written to its writer does not",
	"#raw:go:as":      "it asserts what a value of any type is, of which there is none here",
}

// costly are the calls whose work or whose memory is as much as an integer they are given, with the most they are given. That a
// machine has the time and the memory is what no declaration says, and nothing asked here.
var costly = map[string]int64{
	"go/math/big/Rat.FloatString": 1000, "go/bufio.NewReaderSize": 1000, "go/bufio.NewWriterSize": 1000, "go/bufio/Scanner.BufferOf": 1000,
	"big<<": 1000, "go.big<<": 1000, "go/math/big/Int.Lsh": 1000, "go/math/big/Int.SetBit": 1000, "go/math/big/Int.Binomial": 60, "go/math/big/Int.MulRange": 200,
	"go/math/big/Float.SetPrec": 1000, "go/math/big/Float.Text": 100, "go/math/big/Float.Append": 100, "go/strconv.AppendFloat": 1000, "go/math.Jn": 1000, "go/math.Yn": 1000, "go/bytes/Buffer.Grow": 1000,
	"go/strings/Builder.Grow": 1000, "go/slices.Grow": 1000, "go/slices.Repeat": 1000, "go/bytes.Repeat": 1000, "go/container/ring.New": 100, "go/container/ring/Ring.Move": 1000,
	"go/container/ring/Ring.Unlink": 1000, "go/math/rand.Shuffle": 1000, "go/math/rand/v2.Shuffle": 1000, "go/math/rand/Rand.Shuffle": 1000,
	"go/math/rand/v2/Rand.Shuffle": 1000, "go/math/rand.Perm": 1000, "go/math/rand/v2.Perm": 1000, "go/math/rand/Rand.Perm": 1000, "go/math/rand/v2/Rand.Perm": 1000,
	"go/strconv.FormatFloat": 1000, "#raw:go/math/big:ParseFloat": 1000, "go/math/big/Int.Exp": 1000, "go/math/big/Int.ProbablyPrime": 20, "go/reflect.ArrayOf": 5, "go/text/tabwriter.NewWriter": 100, "go/text/tabwriter/Writer.Init": 100, "go/reflect.MakeSlice": 20, "go/go/types/Scope.WriteTo": 100, "go/strings.Repeat": 1000,
	"go/crypto/sha3.SumSHAKE128": 1000, "go/crypto/sha3.SumSHAKE256": 1000,
}

// small is what is asked besides of an image made here, which may have 2⁴⁴ places.
func small(name string) *core.Term {
	if !strings.HasPrefix(name, "go/image.New") || name == "go/image.NewUniform" {
		return nil
	}
	of := func(f string) *core.Term { return core.App(core.Name("go/image/Rectangle."+f), core.Name("r")) }
	return core.App(core.Name("<="), core.App(core.Name("*"), of("Dx"), of("Dy")), core.Int(1<<12))
}

// unkept are the declarations whose answer is given to no other: a Reader's DotReader reads the Reader, which may be told to
// read it; a Decoder's token is void once the Decoder has read on, and every question of it panics.
var unkept = map[string]bool{"#raw:go/encoding/json/jsontext/Decoder:ReadToken": true, "go/net/textproto/Reader.DotReader": true, "go/net/textproto/Conn.DotReader": true}

// noTypeParam are the declarations given no type parameter: Go lets one be made with it, and every question of what it made
// panics after ("For now we don't permit type parameters as constraints", go/types/typeset.go), which no declaration says.
var noTypeParam = map[string]bool{"go/go/types.NewTerm": true, "go/go/types.NewInterfaceType": true, "go/go/types.NewInterface": true}

// given are values worth giving a parameter that reads few of its set, and one that is always given where its set has more than
// Go's object allows: an index past a Paletted's palette is stored, and reading the pixel panics.
var given = map[string]map[string][]hostValue{
	"go/image/Paletted.SetColorIndex":  {"index": {intValue(big.NewInt(0))}},
	"#raw:go/math/big/Float:GobDecode": {"buf": {{K: "y", S: []byte{1, 0x18, 0, 0, 0, 53}}}}, // 0, of accuracy 2; of other bytes Go makes a Float whose next rounding panics
	"go/encoding/base64.NewEncoding":   {"encoder": {textValue("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"), textValue("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_")}},
	"go/encoding/base32.NewEncoding":   {"encoder": {textValue("ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"), textValue("0123456789ABCDEFGHIJKLMNOPQRSTUV")}},
}

// panics are the declarations that say in words where Go panics, a condition no `where` can state: a program that meets it
// ends there, and nothing it proved is false.
var panics = map[string]string{
	"go/reflect/Value.Equal": "an array of no element whose elements Go does not compare: Comparable says it is",
	"#raw:go/go/types:Eval":  "a package scope that holds what none has",
	"go/reflect.Append":      "a value that is none of the elements'", "go/reflect.AppendSlice": "a slice of other elements",
	"go/log/slog/Value.Equal": "two groups that hold what is not comparable", "go/log/slog/Attr.Equal": "two values that hold what is not comparable",
	"go/math/big/Float.Add": "∞ and −∞", "go/math/big/Float.Sub": "∞ and ∞", "#raw:go/mime/quotedprintable/Writer:Write": "a write before it failed", "#raw:go/mime/quotedprintable/Writer:Close": "a write before it failed",
	"go/text/scanner/Scanner.Scan": "a Scanner before its Init", "go/text/scanner/Scanner.Next": "a Scanner before its Init", "go/text/scanner/Scanner.Peek": "a Scanner before its Init",
	"#raw:go/reflect/Value:MapIndex":     "a key that is none of the map's",
	"go/encoding/csv/Reader.FieldPos":    "the record last read has no such field",
	"go/math/big/Float.Sqrt":             "a negative operand",
	"go/math/big/Float.Mul":              "0 by ∞",
	"#raw:go/encoding/json/v2:GetOption": "a setter of another option", "#raw:go/reflect/Value:FieldByIndexErr": "a path that is no field's",
	"go/container/list/List.PushBackList": "a list an element was taken from after its Init", "go/container/list/List.PushFrontList": "a list an element was taken from after its Init",
	"go/net/textproto/Pipeline.EndRequest": "a number that is not the one started", "go/net/textproto/Pipeline.EndResponse": "a number that is not the one started",
	"go/text/template/parse/Tree.ErrorContext": "a node of another tree",
	"go/math/big/Float.Quo":                    "0 by 0 or ∞ by ∞",
	"#raw:go/crypto/sha3/SHAKE:Write":          "a read came before", "#raw:go/hash/XOF:Write": "a read came before",
	"go/bufio/Scanner.Buffer": "the scan has begun", "go/bufio/Scanner.BufferOf": "the scan has begun", "go/bufio/Scanner.Split": "the scan has begun",
	"go/reflect.ArrayOf": "larger than the address space", "go/reflect.StructOf": "fields that are no struct's",
	"go/reflect.FuncOf":             "a variadic function whose last parameter is no slice",
	"go/reflect/Type.FieldByIndex":  "a path that is no field's",
	"go/reflect/Value.FieldByIndex": "a path that is no field's",
}

// nilIsOne are the sets whose nil is one of them: Go's go/types answers of a nil list as of one with no elements.
var nilIsOne = []string{"go/go/types.TypeList", "go/go/types.TypeParamList", "go/go/types.tupleType"}

// nils are the declarations whose nil is taken apart where they are used, by a test the target declares.
var nils = map[string]string{
	"go/crypto/elliptic.compressed":   "absent",
	"go/crypto/elliptic.uncompressed": "absent",
}

// furnish has every declaration that answers an object asked until none is new, so that what takes one has one to take: at the
// start, and after a call that ended the program and what it had kept.
func (h *asker) furnish(as []*asking) {
	h.start()
	for range 6 {
		sets, begun := len(h.pools), h.begun
		for _, a := range as {
			if a.why != "" || a.ended {
				continue
			}
			for _, ty := range append(ownResults(a.p), a.p.Result) {
				if shapeOf(h.tg, ty) == "h" && ty != "any" && ty != "go.Value" && (h.pools[ty] == nil || len(h.pools[ty].of[a.name]) < 8) {
					for i := 0; i < 3 && h.cmd != nil; i++ {
						h.ask(a)
					}
					break
				}
			}
			if h.cmd == nil {
				h.start()
			}
		}
		if len(h.pools) == sets && h.begun == begun {
			return
		}
	}
}

// round asks each declaration n times, one of no argument once.
func (h *asker) round(as []*asking, n int) {
	for _, a := range as {
		for i := 0; i < n && a.why == "" && !a.ended && (i == 0 || len(a.p.Args) > 0); i++ {
			h.ask(a)
			if h.cmd == nil {
				h.furnish(as)
			}
		}
	}
}

// declaration is the declaration's name, an instance's at its sets without them.
func declaration(n string) string {
	if i := strings.Index(n, "#["); i > 0 {
		return n[:i]
	}
	return n
}

func (h *asker) build(as []*asking) {
	dir := h.t.TempDir()
	files := []string{}
	for f, s := range written(h.tg, as) {
		if err := os.WriteFile(filepath.Join(dir, f), []byte(s), 0o644); err != nil {
			h.t.Fatal(err)
		}
		files = append(files, f)
	}
	sort.Strings(files)
	h.exe = filepath.Join(dir, "asked")
	if runtime.GOOS == "windows" {
		h.exe += ".exe"
	}
	if _, err := command(dir, append([]string{"go", "build", "-p", "2", "-trimpath", "-gcflags=-e", "-ldflags=-s -w", "-o", h.exe}, files...)...); err != nil {
		h.t.Fatal(err)
	}
}

// TestWhatIsEnsuredIsSo asks Go's own functions what their declarations say of them, at drawn arguments, and first that it
// would hear a false one.
func TestWhatIsEnsuredIsSo(t *testing.T) {
	t.Parallel()
	tg, err := emit.LoadTarget(filepath.Join(root, "targets", "go"))
	if err != nil {
		t.Fatal(err)
	}
	seed := planted.Seed(t)
	h := &asker{t: t, tg: tg, rng: rand.New(rand.NewSource(seed)), wait: 20 * time.Second}
	as := declared(tg)

	// the faults: false declarations of this test's own, each beside the true one it was made of
	var faults []*asking
	says := map[string]string{}
	plant := func(name, heard string, change func(p *emit.Prim)) {
		p, ok := tg.Prims.Get(name)
		if !ok {
			t.Fatalf("%s, which a fault is made of, is not declared", name)
		}
		change(&p)
		a := &asking{name: fmt.Sprintf("%s#[planted %d]", name, len(faults)), p: p}
		faults, says[a.name] = append(faults, a), heard
	}
	plant("go/bytes.Index", "it ensures result <= len(s) - len(sep)", func(p *emit.Prim) { // as it shipped until 2026-12-24, false of −1
		p.Ensures = p.Ensures.Kids[2]
	})
	plant("go/slices.Reverse", "it ensures ∀", func(p *emit.Prim) {
		p.Form = "slices.Sort(%s)"
	})
	plant("go/strings.Count", "its result is not in its set", func(p *emit.Prim) { p.Result = "int 1 9223372036854775807" })
	plant("go/strings.Repeat", "it panics: strings: negative Repeat count", func(p *emit.Prim) { p.Where = nil })
	plant("go/bytes.IndexByte", "it writes its table b", func(p *emit.Prim) {
		p.Form = "func(b []byte, c uint8) int { i := bytes.IndexByte(b, c); if i >= 0 { b[i]++ }; return i }(%s, uint8(%s))"
	})
	plant("go/bytes.Clone", "its result has memory of argument 0", func(p *emit.Prim) { p.Form = "%s" })
	plant("go/strings.ToUpper", "it did not answer", func(p *emit.Prim) {
		p.Form = "func(s string) string { for s != \"\" { }; return s }(%s)"
	})

	t0 := time.Now()
	h.build(append(slices.Clone(as), faults...))
	defer h.stop()
	built := time.Since(t0)
	h.furnish(as)
	for range planted.Sample(4) {
		h.round(as, 10)
	}
	for _, a := range faults {
		if a.why != "" {
			t.Errorf("the fault %s is not asked: %s", a.name, a.why)
			continue
		}
		if says[a.name] == "it did not answer" {
			h.wait = time.Second
		}
		for i := 0; i < 400 && a.bad == nil && !a.ended; i++ {
			if h.cmd == nil {
				h.start()
			}
			h.ask(a)
		}
		if a.bad == nil || !strings.Contains(a.bad.what, says[a.name]) {
			t.Errorf("the planted fault %s went unseen: %+v", a.name, a.bad)
		}
	}

	why := map[string]int{}
	calls, asked, pure, of, claimed, claims, quantified, alls := 0, 0, 0, 0, 0, 0, 0, 0
	for _, a := range as {
		calls += a.made
		if a.p.Pure {
			of++
		}
		if a.p.Ensures != nil {
			claims++
			if strings.ContainsAny(core.ShowTerm(a.p.Ensures), "∀∃") {
				alls++
			}
		}
		switch {
		case a.why != "":
			why[a.why]++
			continue
		case a.made == 0 && a.unmet > 0:
			why["no arguments drawn met its `where`"]++
			continue
		case a.made == 0:
			if strings.HasPrefix(a.without, "no call made an object") {
				a.without = "no call made an object it takes"
			}
			why[a.without]++
			continue
		}
		asked++
		if a.p.Pure {
			pure++
		}
		if a.p.Ensures != nil {
			claimed++
			if strings.ContainsAny(core.ShowTerm(a.p.Ensures), "∀∃") {
				quantified++
			}
		}
		if a.unread != "" {
			t.Errorf("%s: a claim could not be read: %s", a.name, a.unread)
		}
		if a.bad != nil {
			t.Errorf("%s: %s\n\tof%s\n\tit answers%s\n\t%d of the %d calls", a.name, a.bad.what, a.bad.args, a.bad.results, a.bad.times, a.made)
		}
	}
	t.Logf("%d of %d declarations asked (%d of %d pure, %d of %d with an `ensure`, %d of %d with a quantified one), %d calls, built in %s, seed %d",
		asked, len(as), pure, of, claimed, claims, quantified, alls, calls, built.Round(100*time.Millisecond), seed)
	for _, w := range slices.SortedFunc(maps.Keys(why), func(a, b string) int { return cmp.Or(why[b]-why[a], strings.Compare(a, b)) }) {
		t.Logf("not asked, %5d: %s", why[w], w)
	}
	// a declaration that stops being asked is seen here: raise them when more are
	if asked < leastAsked || claimed < leastClaimed || quantified < leastQuantified {
		t.Errorf("%d asked, %d with an `ensure`, %d of these quantified, where at least %d, %d and %d were", asked, claimed, quantified, leastAsked, leastClaimed, leastQuantified)
	}
}

// What was asked on 2026-12-24, less what a draw leaves out.
const (
	leastAsked      = 5900
	leastClaimed    = 450
	leastQuantified = 18
)

// hostHarness is what every such program holds beside its functions.
const hostHarness = `package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"math/big"
	"os"
	"reflect"
	"runtime"
	"regexp/syntax"
	"runtime/metrics"
	"slices"
	"strconv"
	"time"
)

type V struct {
	K string
	N string "json:\",omitempty\""
	S []byte "json:\",omitempty\""
	L []V    "json:\",omitempty\""
	H int    "json:\",omitempty\""
}

type request struct {
	F string
	A []V
}

type reply struct {
	R, P  []V
	Panic string "json:\",omitempty\""
	Wrong string "json:\",omitempty\""
}

// call is one call's record: its results, what its tables hold after it, and what was wrong with them.
type call struct {
	reply
	began bool
}

var (
	table   = map[string]func(a []V, c *call){}
	handles = []any{nil}
	handled = map[reflect.Type]bool{}
)

type harness string

// simple is of a regular expression in which nothing is repeated a counted number of times (regexp/syntax).
func simple(re *syntax.Regexp) bool {
	return re.Op != syntax.OpRepeat && !slices.ContainsFunc(re.Sub, func(s *syntax.Regexp) bool { return !simple(s) })
}

func fail(f string, a ...any) { panic(harness(fmt.Sprintf(f, a...))) }

func arg[T any](v V) T {
	var x T
	set(v, reflect.ValueOf(&x).Elem())
	return x
}

func num(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		fail("no integer %q", s)
	}
	return n
}

func f64(s string) float64 {
	u, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		fail("no double %q", s)
	}
	return math.Float64frombits(u)
}

func set(v V, d reflect.Value) {
	t := d.Type()
	if v.K == "n" {
		return
	}
	if v.K == "h" {
		h := reflect.ValueOf(handles[v.H])
		switch {
		case h.Type().AssignableTo(t):
			d.Set(h)
		case t.Kind() == reflect.Pointer && h.Type().AssignableTo(t.Elem()):
			d.Set(reflect.New(t.Elem()))
			d.Elem().Set(h)
		case h.Kind() == reflect.Pointer && h.Type().Elem().AssignableTo(t):
			d.Set(h.Elem())
		case h.Type().ConvertibleTo(t):
			d.Set(h.Convert(t))
		default:
			fail("an object, a %s, where a %s is asked", h.Type(), t)
		}
		return
	}
	if t.Kind() == reflect.Interface {
		var x any
		switch v.K {
		case "i":
			x = int(num(v.N).Int64())
		case "s":
			x = string(v.S)
		case "y":
			x = append([]byte{}, v.S...)
		case "b":
			x = v.N == "1"
		case "f":
			x = f64(v.N)
		default:
			fail("a %q where a %s is asked", v.K, t)
		}
		d.Set(reflect.ValueOf(x))
		return
	}
	if t == reflect.TypeFor[*big.Int]() {
		d.Set(reflect.ValueOf(num(v.N)))
		return
	}
	switch v.K {
	case "i":
		n := num(v.N)
		switch {
		case d.CanInt() && n.IsInt64():
			d.SetInt(n.Int64())
		case d.CanUint() && n.IsUint64():
			d.SetUint(n.Uint64())
		default:
			fail("%s where a %s is asked", v.N, t)
		}
	case "b":
		d.SetBool(v.N == "1")
	case "f":
		d.SetFloat(f64(v.N))
	case "c":
		d.SetComplex(complex(f64(v.L[0].N), f64(v.L[1].N)))
	case "s":
		d.SetString(string(v.S))
	case "y":
		d.Set(reflect.MakeSlice(t, len(v.S), len(v.S)))
		reflect.Copy(d, reflect.ValueOf(v.S))
	case "l":
		d.Set(reflect.MakeSlice(t, len(v.L), len(v.L)))
		for i, x := range v.L {
			set(x, d.Index(i))
		}
	case "m":
		d.Set(reflect.MakeMap(t))
		for i := 0; i+1 < len(v.L); i += 2 {
			k, e := reflect.New(t.Key()).Elem(), reflect.New(t.Elem()).Elem()
			set(v.L[i], k)
			set(v.L[i+1], e)
			d.SetMapIndex(k, e)
		}
	case "p":
		d.Set(reflect.New(t.Elem()))
		set(v.L[0], d.Elem())
	case "fn": // a function of its arguments, its answers among those given
		d.Set(reflect.MakeFunc(t, func(in []reflect.Value) []reflect.Value {
			h := fnv.New64a()
			fmt.Fprint(h, v.N)
			for _, x := range in {
				switch x.Kind() {
				case reflect.Pointer, reflect.Interface, reflect.Func, reflect.Chan, reflect.Map, reflect.UnsafePointer, reflect.Struct:
					fmt.Fprint(h, x.Type())
				default:
					fmt.Fprint(h, x.Interface())
				}
			}
			at := h.Sum64() >> 7
			out := make([]reflect.Value, t.NumOut())
			for i := range out {
				out[i] = reflect.New(t.Out(i)).Elem()
				if i < len(v.L) {
					set(v.L[i].L[at%uint64(len(v.L[i].L))], out[i])
				}
			}
			return out
		}))
	default:
		fail("a value of kind %q", v.K)
	}
}

// enc is a value of Go's at a shape: i an integer, b a truth value, s a text, f a double, c a complex, y a table of bytes,
// [x a table of x, {kv a map, *x what a pointer is to, h an object, kept and named by its number.
func enc(r reflect.Value, shape string) V {
	for r.Kind() == reflect.Interface && shape != "h" && !r.IsNil() {
		r = r.Elem()
	}
	switch shape[0] {
	case 'i':
		if b, ok := r.Interface().(*big.Int); ok {
			if b == nil {
				return V{K: "n"}
			}
			return V{K: "i", N: b.String()}
		}
		if r.CanInt() {
			return V{K: "i", N: strconv.FormatInt(r.Int(), 10)}
		}
		if r.CanUint() {
			return V{K: "i", N: strconv.FormatUint(r.Uint(), 10)}
		}
	case 'b':
		if r.Kind() == reflect.Bool {
			n := "0"
			if r.Bool() {
				n = "1"
			}
			return V{K: "b", N: n}
		}
	case 's':
		if r.Kind() == reflect.String {
			return V{K: "s", S: []byte(r.String())}
		}
	case 'f':
		if r.CanFloat() {
			return V{K: "f", N: strconv.FormatUint(math.Float64bits(r.Float()), 16)}
		}
	case 'c':
		if r.CanComplex() {
			c := r.Complex()
			return V{K: "c", L: []V{enc(reflect.ValueOf(real(c)), "f"), enc(reflect.ValueOf(imag(c)), "f")}}
		}
	case 'y', '[':
		if r.Kind() == reflect.Slice || r.Kind() == reflect.Array {
			if shape == "y" && r.Type().Elem().Kind() == reflect.Uint8 {
				b := make([]byte, r.Len())
				reflect.Copy(reflect.ValueOf(b), r)
				return V{K: "y", S: b}
			}
			e := "i"
			if shape != "y" {
				e = shape[1:]
			}
			v := V{K: "l"}
			for i := range r.Len() {
				v.L = append(v.L, enc(r.Index(i), e))
			}
			return v
		}
	case '{':
		if r.Kind() == reflect.Map {
			v := V{K: "m"}
			for it := r.MapRange(); it.Next(); {
				v.L = append(v.L, enc(it.Key(), shape[1:2]), enc(it.Value(), shape[2:]))
			}
			return v
		}
	case '*':
		if r.Kind() == reflect.Pointer {
			return V{K: "p", L: []V{enc(r.Elem(), shape[1:])}}
		}
	case 'h':
		switch r.Kind() {
		case reflect.Pointer, reflect.Interface, reflect.Func, reflect.Map, reflect.Slice, reflect.Chan, reflect.UnsafePointer:
			if r.IsNil() {
				return V{K: "n"}
			}
		}
		handles = append(handles, r.Interface())
		return V{K: "h", H: len(handles) - 1}
	}
	fail("Go gives a %s where the declaration says %s", r.Type(), shape)
	return V{}
}

func out[T any](c *call, r T, shape string) {
	c.R = append(c.R, enc(reflect.ValueOf(&r).Elem(), shape))
}

func post[T any](c *call, i int, x T, shape string) {
	for len(c.P) <= i {
		c.P = append(c.P, V{})
	}
	c.P[i] = enc(reflect.ValueOf(&x).Elem(), shape)
}

// memory is what a table of Go's reaches of its own, to the end of what was allocated.
func memory(x any) (lo, hi uintptr) {
	r := reflect.ValueOf(x)
	if r.Kind() != reflect.Slice || r.Cap() == 0 {
		return 0, 0
	}
	lo = r.Pointer()
	return lo, lo + uintptr(r.Cap())*r.Type().Elem().Size()
}

// fresh is said of a result whose memory no argument has.
func fresh(c *call, r any, args ...any) {
	lo, hi := memory(r)
	for i, x := range args {
		if a, b := memory(x); lo < b && a < hi {
			c.Wrong = fmt.Sprintf("its result has memory of argument %d", i)
		}
	}
}

func show(x any) (s string) {
	defer func() {
		if recover() != nil {
			s = "what does not print"
		}
	}()
	s = fmt.Sprintf("%T %+v", x, x)
	return s[:min(len(s), 160)]
}

func answer(q request) (r reply) {
	c := &call{}
	defer func() {
		if e := recover(); e != nil {
			if h, ok := e.(harness); ok {
				r = reply{Wrong: "harness: " + string(h)}
				return
			}
			msg := func() (s string) {
				defer func() {
					if recover() != nil {
						s = "a panic whose value does not print"
					}
				}()
				return fmt.Sprint(e)
			}()
			if !c.began {
				msg = "harness: before the call: " + msg
				r = reply{Wrong: msg}
				return
			}
			r = reply{Panic: msg}
		}
	}()
	if q.F == "#show" {
		return reply{R: []V{{K: "s", S: []byte(show(handles[q.A[0].H]))}}}
	}
	f := table[q.F]
	if f == nil {
		fail("%s is not in this program", q.F)
	}
	f(q.A, c)
	return c.reply
}

// greedy is the call after which the heap had grown the most, by greed.
var (
	greedy string
	greed  int64
)

func main() {
	in, w := bufio.NewReaderSize(os.Stdin, 1<<16), bufio.NewWriter(os.Stdout)
	os.Stdout, _ = os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	os.Stdin, _ = os.Open(os.DevNull)
	go func() {
		m := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
		for {
			time.Sleep(20 * time.Millisecond)
			if metrics.Read(m); m[0].Value.Uint64() > 1<<30 {
				runtime.GC()
				metrics.Read(m)
				if m[0].Value.Uint64() > 1<<30 {
					fmt.Fprintf(os.Stderr, "more than a gigabyte asked for, by %s the most, %d\n", greedy, greed)
					os.Exit(97)
				}
			}
		}
	}()
	m := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	dec, e := json.NewDecoder(in), json.NewEncoder(w)
	for {
		var q request
		if dec.Decode(&q) != nil {
			return
		}
		metrics.Read(m)
		had := int64(m[0].Value.Uint64())
		r := answer(q)
		metrics.Read(m)
		if n := int64(m[0].Value.Uint64()) - had; n > greed {
			greedy, greed = q.F, n
		}
		if err := e.Encode(r); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return
		}
		w.Flush()
	}
}
`

// before is what the symbols of a declaration's `ensure` say of its arguments, asked before the call where the `ensure` tells an object after it from the object before.
func (h *asker) before(p emit.Prim, args []hostValue) map[string]any {
	if p.Ensures == nil || !strings.Contains(core.ShowTerm(p.Ensures), "'") {
		return nil
	}
	out, m := map[string]any{}, h.meaning(p, args)
	var walk func(t *core.Term)
	walk = func(t *core.Term) {
		if t.Kind == core.KApp && t.Kids[0].Kind == core.KName {
			q, ok := h.tg.Prims.Get(t.Kids[0].Name)
			if ok && q.Spec && !slices.ContainsFunc(t.Kids[1:], func(k *core.Term) bool { return k.Kind != core.KName || !slices.Contains(p.Names, k.Name) }) {
				func() {
					defer func() { _ = recover() }() // what cannot be read is said so after the call
					out[core.ShowTerm(t)] = m.at(t, nil)
				}()
			}
		}
		for _, k := range t.Kids {
			walk(k)
		}
	}
	walk(p.Ensures)
	return out
}
