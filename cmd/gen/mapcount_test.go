package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/ir/js"
	"github.com/hamzamez/oroboros/planted"
)

// asModule compiles src for the browser and answers its text, and what the script ask says of it, where M is the module and say writes a word.
func asModule(t *testing.T, src, ask string) (text, said string, err error) {
	t.Helper()
	dir := t.TempDir()
	f := filepath.Join(dir, "p")
	if err := os.WriteFile(f+".oro", []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run("../../targets", f+".oro", "browser", f+".mjs", "a", "../../lib", false, ""); err != nil {
		t.Fatalf("%v of\n%s", err, src)
	}
	b, err := os.ReadFile(f + ".mjs")
	if err != nil {
		t.Fatal(err)
	}
	main := "const L = []; const out = console.log; const say = (...xs) => L.push(...xs.map(String)); console.log = say;\nconst M = Object.fromEntries(Object.entries(await import('./p.mjs')).map(([k, f]) => [k.slice(1).toLowerCase(), f]));\n" +
		ask + "\nout(L.join(' '));\n"
	if err := os.WriteFile(filepath.Join(dir, "main.mjs"), []byte(main), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("node", filepath.Join(dir, "main.mjs")).Output()
	return string(b), strings.TrimSpace(string(out)), err
}

// A MAP'S COUNT GOES WHERE THE MAP GOES on JavaScript (ir/js/count.go): through a process's column, an arm's result, a copy, a literal whose keys are known only when it runs, a removal, and a store of the count itself; it is not believed of a
// map from outside, nor handed to one. Each way it could be wrong is planted.
func TestAMapsCountGoesWithIt(t *testing.T) {
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	const kept = `use int
use io
set ToCount = 'key(0..999) ∪ 'end(Address(Nat))
fn counts() () receive ToCount {
    var m := map(8)
    loop {
        receive {
            'key(k) -> { if len(m) < 8 { m[k / 3] := 1 } else { () }; again() }
            'end(to) -> send(to, len(m))
        }
    }
}
export fn main() () receive Nat {
    c = start(counts())
    loop i = 0 { i >= 16 -> (); else -> { send(c, 'key(i)); again(i + 1) } }
    send(c, 'end(self))
    receive { k -> io.print_line(int.decimal(k)) }
}
`
	const grown = "fn grown(n ∈ 0..50) (Map(Int, Int)) { var a := map(64); loop i = 0 { i >= n -> (); else -> { a[i / 2] := i; again(i + 1) } }; a }\n"
	cases := []struct {
		what, src, ask, want string
		plant                *bool
	}{
		{"a map a process holds", kept, "await M.main()", "6", &js.PlantCountLeftOfColumn},
		{"a key that was there", kept, "await M.main()", "6", &js.PlantCountEveryStore},
		{"an arm's result", grown + "export fn f(n ∈ 0..50) (Int) { m = if n > 5 { grown(n) } else { grown(40) }; loop i = 0, s = 0 { i >= 3 -> s; else -> again(i + 1, s + len(m)) } }",
			"say(M.f(9), M.f(0))", "15 60", &js.PlantLengthOutOfItsBlock},
		{"the count is what is stored", "export fn f(n ∈ 0..9) (Int) { var m := map(64); loop i = 0 { i >= 9 || len(m) >= 60 -> (); else -> { m[i * 3] := len(m); again(i + 1) } }; case m[n * 3] { 'some(x) -> x; 'none -> 99 } }",
			"say(M.f(0), M.f(8), M.f(9))", "0 8 99", &js.PlantCountBeforeStore},
		{"a key that is not there is removed", "export fn f(n ∈ 0..9) (Int) { var m := map(8); m[1] := 1; m[2] := 2; remove(m, n); if len(m) < 8 { m[7] := 1 } else { () }; len(m) }",
			"say(M.f(1), M.f(5))", "2 3", &js.PlantCountEveryRemoval},
		{"a literal's two keys are one", "export fn f(j ∈ 0..9, k ∈ 0..9) (Int) { m = if j < 5 { map { j : 1, k : 2 } } else { map { 1 : 1 } }; loop i = 0, s = 0 { i >= 2 -> s; else -> again(i + 1, s + len(m)) } }",
			"say(M.f(3, 3), M.f(3, 4), M.f(6, 6))", "2 4 2", &js.PlantCountRows},
		{"a copy of a map given", "export fn f(a ∈ Map(Int, Int), k ∈ 0..9) (Int) { if len(a) < 5 { var b := a; b[k] := 3; len(b) } else { 0 } }",
			"say(M.f({ 1: 2, 3: 4 }, 3), M.f(Object.freeze({ 1: 2, 3: 4 }), 5))", "2 3", &js.PlantCountOfCopyLost},
		{"a map given", "export fn f(a ∈ Map(Int, Int)) (Int) { len(a) }", "const m = { 1: 2 }; say(M.f(m)); m[4] = 5; say(M.f(m))", "1 2", &js.PlantCountOfOutside},
		{"a map a function given writes", "use js/Array\nexport fn f(n ∈ 0..9) (Int) { t = array { 1, 2, 1, 3, n }; var m := map(64); loop i = 0 { i >= n -> (); else -> { m[i + 20] := 1; again(i + 1) } }; Array.forEach(t, fn(x) { if len(m) < 60 { m[x] := 1 } else { () } }); len(m) }",
			"say(M.f(1), M.f(5))", "4 9", &js.PlantCountEveryStore},
		{"a map a function given reads", "use js/Array\nexport fn f(n ∈ 0..9) (Int) { t = array { 1, 2, 1, 3, n }; var m := map(8); m[1] := 1; m[n] := 1; Array.findIndex(t, fn(x) { x > len(m) }) }",
			"say(M.f(1), M.f(5))", "1 3", &js.PlantCountEveryStore},
		{"a map in a map given", "export fn f(a ∈ Map(Int, Map(Int, Int)), k ∈ 0..9) (Int) { case a[k] { 'some(x) -> len(x); 'none -> 99 } }",
			"say(M.f({ 1: { 2: 3, 4: 5 } }, 1), M.f({}, 1))", "2 99", &js.PlantCountOfHeldOutside},
		{"a map asked after it is answered", "use browser\nuse browser/window\nuse io\nexport fn f(n ∈ 0..50) (Map(Int, Int)) { m = { var a := map(64); loop i = 0 { i >= n || len(a) >= 60 -> (); else -> { a[i / 2] := i; again(i + 1) } }; a }; " +
			"ignore(window.requestAnimationFrame(fn(x) { ignore(x); ignore(io.print_int(len(m))) })); m }",
			"let g; globalThis.window = globalThis; globalThis.requestAnimationFrame = (f) => { g = f; return 1 }; const m = M.f(9); g(0); say(Reflect.ownKeys(m).length)", "5 5", &js.PlantCountAskedAfter},
		{"a map answered", "export fn f(n ∈ 0..50) (Map(Int, Int), Int) { var m := map(64); loop i = 0 { i >= n || len(m) >= 60 -> (); else -> { m[i / 2] := i; again(i + 1) } }; (m, len(m)) }",
			"const { f0, f1 } = M.f(9); say(f1, Object.keys(f0).length, Reflect.ownKeys(f0).length)", "5 5 5", &js.PlantCountHandedOver},
		{"the answer after it was asked", "export fn f(n ∈ 0..50) (Map(Int, Int)) { var m := map(64); m[n] := 1; if len(m) < 3 { m[60] := 2 } else { () }; m }",
			"const m = M.f(3); say(JSON.stringify(m), Reflect.ownKeys(m).length)", `{"3":1,"60":2} 2`, &js.PlantCountHandedOver},
	}
	for _, c := range cases {
		text, got, err := asModule(t, c.src, c.ask)
		if err != nil || got != c.want {
			t.Errorf("%s: %q, %v; want %s of\n%s", c.what, got, err, c.want, text)
		}
	}
	if text, _, _ := asModule(t, kept, ""); strings.Contains(text, "Object.keys(") {
		t.Errorf("the keys of a map a process holds are listed:\n%s", text)
	}
	if !planted.Due(t) {
		return
	}
	for _, c := range cases {
		*c.plant = true
		text, got, err := asModule(t, c.src, c.ask)
		*c.plant = false
		if err == nil && got == c.want {
			t.Errorf("%s: under its fault it is right, so the case cannot fail:\n%s", c.what, text)
		}
	}
}

// A REMAINDER BY A POWER OF TWO THAT IS NEVER NEGATIVE IS A NUMBER'S LOW BITS, whatever its size below 2⁵³, by ECMAScript's ToInt32 up to 2³¹ and by ToUint32 at 2³²; of a number that may be negative, and past 2³², it is the division.
func TestARemainderByAPowerOfTwoIsAMask(t *testing.T) {
	planted.Beside(t)
	if _, err := exec.LookPath("node"); err != nil {
		t.Skip("no node")
	}
	const src = `export fn up(x ∈ 0..2^53-1) (Int, Int, Int, Int, Int) { (x % 2, x % 2^26, x % 2^31, x % 2^32, x % 2^33) }
export fn any(x ∈ -(2^53)+1..2^53-1) (Int, Int, Int) { (x % 2, x % 2^26, x % 2^32) }
`
	const ask = `const big = [0, 1, 2 ** 26, 2 ** 26 + 5, 2 ** 31 - 1, 2 ** 31, 2 ** 32 - 1, 2 ** 32, 2 ** 33 - 1, 2 ** 52 + 2 ** 31 + 7, 2 ** 53 - 1];
for (let i = 0; i < 1000; i++) big.push(Math.floor(Math.random() * 2 ** 53));
let bad = 0;
const is = (r, x, cs) => cs.forEach((c, i) => { if (BigInt(r["f" + i]) !== BigInt(x) % BigInt(c) || Object.is(r["f" + i], -0)) bad++; });
for (const x of big) { is(M.up(x), x, [2, 2 ** 26, 2 ** 31, 2 ** 32, 2 ** 33]); for (const y of [x, -x]) is(M.any(y), y, [2, 2 ** 26, 2 ** 32]); }
say(bad);`
	text, got, err := asModule(t, src, ask)
	if err != nil || got != "0" {
		t.Errorf("%s wrong, %v:\n%s", got, err, text)
	}
	for _, w := range []string{"& 1)", "& 67108863)", "& 2147483647)", ">>> 0)", "% 8589934592)"} {
		if !strings.Contains(text, w) {
			t.Errorf("no %q in\n%s", w, text)
		}
	}
	if !planted.Due(t) {
		return
	}
	js.PlantRemainderDivided = true
	text, _, _ = asModule(t, src, ask)
	js.PlantRemainderDivided = false
	if strings.Contains(text, "& 67108863)") {
		t.Error("a remainder left to its division is a mask")
	}
	for _, p := range []*bool{&js.PlantMaskOfAnySign, &js.PlantMaskPastTheWidth} {
		*p = true
		text, got, err := asModule(t, src, ask)
		*p = false
		if err == nil && got == "0" {
			t.Errorf("under a fault every remainder is right:\n%s", text)
		}
	}
}
