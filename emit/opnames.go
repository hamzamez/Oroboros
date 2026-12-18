package emit

import "strings"

// WHICH OPERATION A NAME IS. A target spells the language's integer operations
// its own way (`go.+`, `Math.addExact`, `x64.imul-checked`), and several passes
// ask the same question of a name: the IR's lowering and the postconditions.
// They ask it here.

// arithOp is the integer operation a primitive named `name` applied to n
// arguments computes: "add", "sub", "mul", "div", "rem", "neg", the mask
// "and" and the shift "shr" (which SelectShifts writes), or "".
//
// A CHECKED FORM IS STILL THE OPERATION: under `-checked` a target's spelling
// is `add-exact` or `Math.addExact`, and it computes the same integer or traps.
// The mask and the shift are matched here and not in `opAlias`, which the
// linear fragment reads: `x & m` is not a linear term.
func arithOp(name string, n int) string {
	if base, ok := uncheckedName(name); ok {
		name = base
	}
	switch {
	case n == 2 && (isOp(name, "add") || name == "+" || strings.HasSuffix(name, ".add")):
		return "add"
	case n == 2 && (isOp(name, "sub") || name == "-" || strings.HasSuffix(name, ".sub")):
		return "sub"
	case n == 2 && (isOp(name, "mul") || name == "*" || strings.HasSuffix(name, ".imul")):
		return "mul"
	case n == 2 && (name == "/" || strings.HasSuffix(name, ".idiv") || isOp(name, "div")):
		return "div"
	case n == 2 && (name == "%" || strings.HasSuffix(name, ".irem") || isOp(name, "rem")):
		return "rem"
	case n == 1 && (isOp(name, "neg") || strings.HasSuffix(name, ".neg")):
		return "neg"
	case n == 2 && (name == "&" || strings.HasSuffix(name, ".&") || isOp(name, "and")):
		return "and"
	case n == 2 && (name == ">>" || strings.HasSuffix(name, ".>>") ||
		isOp(name, "shr") || isOp(name, "sar")):
		return "shr"
	}
	return ""
}

// uncheckedName maps a target's checked spelling back to the operation it
// checks. The spellings are the targets' own: `add-exact` and `mul-exact` on
// Go, `addExact` and `multiplyExact` on the JVM, `add-checked` and
// `imul-checked` on x86, `mul-checked` on LLVM, matched by their last segment.
func uncheckedName(name string) (string, bool) {
	seg := name
	if i := strings.LastIndex(seg, "."); i >= 0 {
		seg = seg[i+1:]
	}
	switch seg {
	case "add-exact", "addExact", "add-checked":
		return "add", true
	case "sub-exact", "subtractExact", "sub-checked":
		return "sub", true
	case "mul-exact", "multiplyExact", "imul-checked", "mul-checked":
		return "mul", true
	case "div-exact", "divideExact", "div-checked":
		return "div", true
	}
	return "", false
}

// wordOps are the unsigned word's operations (ADR 0026 (10), ADR 0033). A
// target that realizes U declares them in its own file, the way it declares
// its bignum's, and the loader finds them by spelling.
var wordOps = []string{
	"u64+", "u64-", "u64*", "u64/", "u64%",
	"u64<", "u64<=", "u64>", "u64>=", "u64=",
	"u64-of", "int-of-u64",
	// ADR 0082 and 0083: the right shift in U, and U's boxing where a host
	// boxes the word's type signed (the JVM's `long` as a `Long`)
	"u64>>", "u64-box", "u64&", "u64|", "u64^", "u64<<",
	// a pair's digits leaving it (ADR 0083, ir/pairs.go), and entering them
	// from an entry point's BigInt (pairsel-2026-11-21's gap 1)
	"pair-box", "pair-bigint", "pair-hi", "pair-lo",
	// ι_U : U ↪ ℤ, the inclusion of the unsigned word, where the host's bignum takes one (U ↪ ℤ, assessment-2026-12-04)
	"big-of-u64",
}

func wordOpArity(op string) int {
	if op == "u64-of" || op == "int-of-u64" || op == "u64-box" || op == "pair-hi" || op == "pair-lo" || op == "big-of-u64" {
		return 1
	}
	return 2
}

// HasBigDest reports whether this target's bignum can be written into, which
// is the destination rule's premise (ir/bigreuse.go). Go's can; Java's
// BigInteger and JavaScript's BigInt are immutable, a fact about those hosts
// rather than a gap in their target files.
func (tg *Target) HasBigDest() bool {
	_, ok := tg.Prims.Get("big+!")
	return ok
}

// opAlias maps a host's own operator spelling to the fragment's name for it.
//
// The decidable fragment was keyed to the portable layer — `int.le`, `logic.and`
// — so a target declaring Go's own `<=` and `&&` degraded every refinement to an
// opaque atom. The fragment is about the OPERATION, not about who named it.
var opAlias = map[string]string{
	"+": "add", "-": "sub", "*": "mul",
	// Division and remainder, in every spelling four hosts use. Their absence
	// here meant `go./` was not recognised as division AT ALL — so the digit
	// loop, exponentiation by squaring and every other geometric descent looked
	// like an unknown operation. Found by growing the corpus.
	"/": "div", "%": "rem", "idiv": "div", "irem": "rem",
	// x86 spells multiplication `imul`, and its absence here is the same bug
	// the division line above records: the sieve's `(setl (imul i i) n)` guard
	// was an OPAQUE ATOM, so the `x <= x*x` rule could not fire and a windows
	// program could not prove the index its own guard bounds. Found the moment
	// indexing became application on this target.
	"imul": "mul",
	// A LENGTH, in every spelling a target uses for one. Without this the
	// fragment knew `alen` — the retired portable layer's name — and nothing
	// else, so `(where (== (go.len p) (go.len q)))` became an opaque atom and
	// the gauntlet's oldest refinement stopped discharging the moment `dot`
	// moved to a native target. Found by moving it.
	"len": "alen", "strlen": "slen",
	"<": "lt", "<=": "le", ">": "gt", ">=": "ge", "==": "eq",
	// `=` is the LANGUAGE's equality, which every target now has injected
	// (docs/spec/match.md §6). Sums are what surfaced its absence here: an
	// error check is `(if (= b 0) (err …) (ok …))`, so the fact the else-branch
	// needs — `b != 0` — comes from negating the language's `=` and nothing
	// else. Without this line the division inside the ok-branch could not be
	// discharged even though the guard above it says exactly what is required.
	"=":   "eq",
	"===": "eq", "sete": "eq",
	"&&": "and", "||": "or", "!": "not",
	"!=": "ne", "ne": "ne", "setne": "ne", "!==": "ne",
	// x86's ORDERING comparisons, which were missing entirely. Only `sete` and
	// `setne` were here, and nothing noticed because this target's own indexing
	// — `x64.mov` — declares no bounds precondition, so no obligation had ever
	// needed to read an x86 guard. Making indexing APPLICATION generates the
	// obligation structurally, and then a windows program could not prove a
	// single one of its own indices.
	//
	// The SIGNED forms only. `setb`, `setbe`, `seta` and `setae` are unsigned
	// comparisons, which are a different relation on a signed value, and
	// mapping them here would let the fragment prove something false.
	"setl": "lt", "setle": "le", "setg": "gt", "setge": "ge",
	// LLVM's: `sdiv` and `srem` truncate as ℤ's `/` and `%` do (integers.md
	// §3), and `icmp`'s SIGNED predicates are the order; `ult` and kin are not
	// here, for the reason `setb` is not.
	"sdiv": "div", "srem": "rem", "slt": "lt", "sle": "le", "sgt": "gt", "sge": "ge",
	// The strict branchless connectives a target may declare under its own
	// name (ADR 0017 kept `x64.andb` for the Ada reason). As a PRECONDITION
	// they are conjunction and disjunction like any other, and a `where`
	// written with them should not degrade to an opaque atom.
	"andb": "and", "orb": "or", "notb": "not",
	"f<": "flt", "f<=": "fle", "f>": "fgt", "f>=": "fge",
	// THE UNSIGNED WORD'S OPERATIONS ARE THE LANGUAGE'S (wordsel.go): each is
	// emitted only where its result — or, for order and division, both of its
	// operands — is proven in U, and there it computes the integer itself. The
	// fragment is over ℤ, so reading them as +, −, ·, /, % and the comparisons
	// is exact, not an approximation. The two conversions are the identity on
	// the values they see, and asLinearIn reads them so.
	"u64+": "add", "u64-": "sub", "u64*": "mul", "u64/": "div", "u64%": "rem",
	"u64<": "lt", "u64<=": "le", "u64>": "gt", "u64>=": "ge", "u64=": "eq",
}

func isOp(name, want string) bool {
	if i := strings.LastIndex(name, "."); i >= 0 {
		name = name[i+1:]
	}
	if a, ok := opAlias[name]; ok {
		name = a
	}
	return name == want
}
