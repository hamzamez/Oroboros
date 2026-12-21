package build

import (
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/emit"
)

// A RESULT IN Arrayₙ IS SLICED BY ITS SET (fixedtable-research.md; hamza, 2026-12-09: "isn't our type system capable of
// expressing the constant arrays?"): `sha256.Sum256`'s declaration states its result's set, `(r ∈ Array(0..255)) ensure
// len(r) == 32`, the tables of length 32, and its template is the host's call as it is; the printer reads the set, receives the
// call into a variable and slices it, `v[:]` converting Go's `[32]byte` to the table (and the identity on a slice of that
// length). No closure, and no pattern in a template: the declaration's own claim decides it. The digest of "abc" handed to
// `hex.EncodeToString`, which takes a slice, is its hex. An array parameter is the template's conversion, `[32]uint8(t)`, its
// length a `where` the call owes: ChaCha8 from the seed 0..31 prints what Go's own program prints, and a seed of 31 bytes is
// refused. THE PLANTED FAULT reads no declaration's result length, so the array reaches `hex.EncodeToString` and Go refuses it.
func TestAnArrayResultIsSlicedByItsSet(t *testing.T) {
	tg, err := emit.LoadTarget("../../targets/go")
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]int64{"go/crypto/sha256.Sum256": 32, "go/crypto/sha512.Sum512": 64, "go/crypto/md5.Sum": 16, "go/strings.Fields": -1} {
		q, ok := tg.Prims.Get(name)
		if !ok {
			t.Fatalf("%s is not declared", name)
		}
		n, ok := q.ResultLength()
		if (want < 0 && ok) || (want >= 0 && (!ok || n != want)) {
			t.Errorf("%s: result length %d %v, want %d", name, n, ok, want)
		}
		if strings.Contains(q.Form, "[:]") || strings.Contains(q.Form, "func(") {
			t.Errorf("%s: the template should be the host's call as it is, got %s", name, q.Form)
		}
	}
	const src = "use go/crypto/sha256\nuse go/encoding/hex\nuse go/fmt\n\nexport fn main() {\n    d = sha256.Sum256(utf8_encode(\"abc\"))\n" +
		"    fmt.Println(len(d), d[0], hex.EncodeToString(d))\n}\n"
	const want = "32 186 ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	gen, err := genGo(t, src)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(gen, "func(a [") || !strings.Contains(gen, "h := sha256.Sum256(") {
		t.Errorf("want the call bound and sliced, no closure:\n%s", gen)
	}
	if out, err := runOn(t, src, "go"); err != nil || strings.TrimSpace(out) != want {
		t.Errorf("want %s, got %q, %v", want, out, err)
	}
	const seeded = "use go/math/rand/v2 as rand\nuse go/math/rand/v2/ChaCha8 as cc\nuse go/math/rand/v2/Rand as rr\nuse go/fmt\n\n" +
		"export fn main() {\n    seed = array { k : k ∈ 0..31 }\n    c = rand.NewChaCha8(seed)\n    r = rand.New(c)\n" +
		"    fmt.Println(cc.Uint64(c), rr.IntN(r, 100))\n}\n"
	if out, err := runOn(t, seeded, "go"); err != nil || strings.TrimSpace(out) != "12537355132343524571 60" {
		t.Errorf("ChaCha8 from the seed 0..31: want Go's 12537355132343524571 60, got %q, %v", out, err)
	}
	short := strings.Replace(seeded, "0..31", "0..30", 1)
	if _, err := genGo(t, short); err == nil || !strings.Contains(err.Error(), "len(seed) == 32") {
		t.Errorf("a seed of 31 bytes should be refused for its length, got %v", err)
	}
	emit.PlantResultLengthUnread = true
	defer func() { emit.PlantResultLengthUnread = false }()
	if out, err := runOn(t, src, "go"); err == nil {
		t.Errorf("with the result's length unread Go should refuse the array where a slice is owed, and it printed %q", out)
	}
}
