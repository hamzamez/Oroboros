package build

import (
	"os"
	"strings"
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/ir"
	"github.com/hamzamez/oroboros/planted"
)

// A DEFINITION'S BODY IS STAGED ONCE AND IS A FUNCTION (docs/modular-research.md §4, items 2 to 4; eval/bodies.go). Each program here is compiled so, and does what it does with every body at its calls.

// closing has the calls of small programs closed too, until t ends. It sets what is the process's, so a test that says it stands beside no other.
func closing(t *testing.T) {
	t.Helper()
	was := eval.CloseFrom
	eval.CloseFrom = 1
	t.Setenv("ORO_CLOSED", "1") // of the compiler run as a program
	t.Cleanup(func() { eval.CloseFrom = was })
}

// digits is called at three texts none of which is known while compiling, and 47 is in its body alone.
const digitsThrice = `use io
use time
fn digits(b ∈ Array(0..255)) (r ∈ Nat) ensure r <= len(b) {
    loop i = 0, n = 0 invariant 0 <= n && n <= i && i <= len(b) {
        i >= len(b) -> n
        b[i] > 47 && b[i] < 58 -> again(i + 1, n + 1)
        else -> again(i + 1, n)
    }
}
export fn main() () {
    late = time.unix() < 0
    a = if late { "1" } else { "a1b22" }
    b = if late { "2" } else { "" }
    c = if late { "3" } else { "2026-12-27" }
    io.print_int(digits(utf8_encode(a)) * 10000 + digits(utf8_encode(b)) * 100 + digits(utf8_encode(c)))
}
`

func TestABodyIsStagedOnce(t *testing.T) {
	closing(t)
	answersOn(t, digitsThrice, "30008", "go", "windows", "browser")
	if n := strings.Count(emittedFor(t, digitsThrice, "go", ""), " > 47)"); n != 1 {
		t.Errorf("the body stands %d times in the text", n)
	}
	t.Setenv("ORO_CLOSED", "0")
	if n := strings.Count(emittedFor(t, digitsThrice, "go", ""), " > 47)"); n != 3 {
		t.Errorf("with no call closed the body stands %d times, and there are 3 calls: the count above says nothing", n)
	}
}

// A LARGE PROGRAM HAS EACH BODY ONCE, and a small one, or one whose bodies are called once, none apart.
func TestALargeProgramHasEachBodyOnce(t *testing.T) {
	closing(t)
	bodies := func(from, src string) int {
		t.Setenv("ORO_CLOSED", from)
		return strings.Count(emittedFor(t, src, "go", ""), "func ")
	}
	once := strings.Replace(digitsThrice, "digits(utf8_encode(a)) * 10000 + digits(utf8_encode(b)) * 100 + digits(utf8_encode(c))", "digits(utf8_encode(a ++ b ++ c))", 1)
	for _, c := range []struct {
		from, src string
		n         int
	}{{"10", digitsThrice, 2}, {"10000", digitsThrice, 1}, {"", digitsThrice, 1}, {"0", digitsThrice, 1}, {"10", once, 1}, {"1", once, 2}} {
		if n := bodies(c.from, c.src); n != c.n {
			t.Errorf("from %q statements: %d functions, want %d, of\n%s", c.from, n, c.n, c.src)
		}
	}
}

// WHAT A BODY IS GIVEN IS WHAT ALL ITS CALLS GIVE, asked again of each once it is found. Told of its first call alone, a body would be held in a byte that a later call does not fit.
func TestABodyIsProvenOfAllItsCalls(t *testing.T) {
	closing(t)
	const src = `use io
use time
fn turned(n) { loop i = 0, r = 0, n = n { i >= 9 || n <= 0 -> r; else -> again(i + 1, r * 10 + n % 10, n / 10) } }
export fn main() () {
    late = time.unix() < 0
    a = if late { 3 } else { 12 }
    b = if late { 4 } else { 5432100 }
    io.print_int(turned(a) * 1000 + turned(b))
}
`
	answersOn(t, src, "33345", "go", "windows", "browser")
	if !planted.Due(t) {
		return
	}
	fell := eval.Bodies.Fell.Get()
	eval.PlantGivenOfOneCall = true
	defer func() { eval.PlantGivenOfOneCall = false }()
	answersOn(t, src, "33345", "go")
	if eval.Bodies.Fell.Get() == fell {
		t.Error("told of one call alone the body stands: what the other gives was not asked again")
	}
}

// WHAT A HEADER SAYS OF AN ANSWER THE BODY OWES, once, of all it is given; and where it does not follow there it is owed at the calls, of what each gives.
func TestAClosedBodyOwesItsAnswer(t *testing.T) {
	closing(t)
	const head = `use io
use time
fn most(n) (r ∈ Int) ensure r <= 50 { loop i = 0, k = 0 invariant 0 <= i && k == i { i >= n -> k; else -> again(i + 1, k + 1) } }
export fn main() () {
    late = time.unix() < 0
    a = if late { 3 } else { 12 }
`
	const holds = head + "    io.print_int(most(a) + most(a + 1))\n}\n"
	const fails = head + "    io.print_int(most(a) + most(a + 45))\n}\n"
	const why = "!does not establish its `ensure`"
	answersOn(t, holds, "25", "go", "windows", "browser")
	answersOn(t, fails, why, "go")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantClosedAnswerUnowed, fails, why, "go")
	withFault(t, &ir.PlantOpenTaken, fails, why, "go")
}

// A CRASH IN WHAT A PROCESS CALLS ENDS THAT PROCESS and no other, so a body that may crash is in the process's own text (examples/processes/total.oro, whose workers die of an empty line).
func TestACrashInABodyEndsItsProcess(t *testing.T) {
	closing(t)
	b, err := os.ReadFile("../../examples/processes/total.oro")
	if err != nil {
		t.Fatal(err)
	}
	answersOn(t, string(b), "4340 and 20 lines lost", "go", "windows", "browser")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantCrashInABody, string(b), "4340 and 20 lines lost", "go")
}

// A TABLE OF CONSTANTS IS KNOWN TO THE BODY IT IS GIVEN TO, which looks up in it while compiling: what is found is a number the compiler has, and it is of the set the next header asks.
func TestABodyKnowsTheConstantsItIsGiven(t *testing.T) {
	closing(t)
	const src = `use io
use time
fn at(codes, code) { loop i = 0 { i >= len(codes) -> 0 - 1; codes[i] == code -> i; else -> again(i + 1) } }
fn told(k ∈ 0..2, n) { loop i = 0, s = 0 { i >= n || i > 50 -> s; else -> again(i + 1, s + k) } }
fn all(codes, n) {
    a = told(at(codes, 70), n)
    b = told(at(codes, 90), n)
    loop i = 0, s = a + 100 * b { i >= 5 || s > 5000 -> s; else -> again(i + 1, s + i * (n % 2)) }
}
export fn main() () {
    n = if time.unix() < 0 { 3 } else { 12 }
    io.print_int(all(array { 70, 80, 90 }, n))
}
`
	stood := func() int { return eval.Bodies.Fell.Get() + eval.Bodies.Opened.Get() }
	was := stood()
	answersOn(t, src, "2400", "go", "browser")
	if stood() != was {
		t.Error("the program does not stand with its bodies apart")
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantConstantsGiven = true
	defer func() { eval.PlantConstantsGiven = false }()
	answersOn(t, src, "2400", "go")
	if stood() == was {
		t.Error("given as any table, the names are found by the run, and nothing there says the number is of the set: a body should have been opened")
	}
}

// THE KINDS ARE ASKED ONCE (eval/entry.go): what a program defines and nothing calls is asked its kinds when the whole is compiled, and not at each body compiled apart, where what is called later is not called yet.
func TestTheKindsAreAskedOnce(t *testing.T) {
	closing(t)
	asked := func() int64 {
		eval.KindsAsked.Zero()
		if _, err := runOnMayFail(t, digitsThrice, "go"); err != nil {
			t.Fatal(err)
		}
		return int64(eval.KindsAsked.Get())
	}
	if got := asked(); got != 1 {
		t.Errorf("asked %d times, want once", got)
	}
	if _, err := buildOnly(t, digitsThrice+"\nfn unused(n ∈ Int) (Int) { n ++ \"a\" }\n", "go"); err == nil {
		t.Error("a definition nothing calls takes a number for a text and is accepted")
	}
	if !planted.Due(t) {
		return
	}
	eval.PlantKindsAtEachBody = true
	defer func() { eval.PlantKindsAtEachBody = false }()
	if got := asked(); got < 2 {
		t.Errorf("asked at each body, %d times: this test sees nothing", got)
	}
}
