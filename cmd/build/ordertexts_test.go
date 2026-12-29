package build

import (
	"testing"

	"github.com/hamzamez/oroboros/eval"
	"github.com/hamzamez/oroboros/planted"
)

// AN ORDER IS OF WHAT IT COMPARES: `c ∈ order.Preorder(String)` is laws at texts, and one of records at records. The element a claim is proven at was an integer whatever its set, and a claim said by a definition's name was
// one part with a call in it.
func TestAnOrderIsOfTexts(t *testing.T) {
	planted.Beside(t)
	const ofSet = "use io\nuse order\nfn at(S, c ∈ order.Preorder(S), x ∈ S) (r ∈ Int) { c(x, x) }\nexport fn main() () { io.print_int(at(order.compare_strings, \"b\")) }\n"
	const ofTexts = "use io\nuse order\nfn at(c ∈ order.Preorder(String), x ∈ String) (r ∈ Int) { c(x, x) }\nexport fn main() () { io.print_int(at(order.compare_strings, \"b\")) }\n"
	const inASet = "use io\nuse order\nset H(S, c) = set { t ∈ Array(S) : ok(t, c) }\nfn ok(t, c) { ∀ k ∈ 1..len(t) - 1 : c(t[k - 1], t[k]) <= 0 }\n" +
		"fn at(S, t ∈ H(S, c), c ∈ order.Preorder(S)) (r ∈ S) where len(t) > 0 { t[0] }\nexport fn main() () { io.print_line(at(array { \"c\" }, order.compare_strings)) }\n"
	const ofRecords = "use io\nuse next/heap\nuse order\nuse time\nset Job = record { name ∈ String, rank ∈ 0..99 }\nexport fn main() () {\n    n = if time.unix() < 0 { 3 } else { 5 }\n" +
		"    var q := record { items : array { record { name : \"\", rank : 0 } : _ ∈ 0..9 }, size : 0 }\n    by = order.key(fn(j) { j.rank })\n" +
		"    heap.push(q, record { name : \"a\", rank : n }, by)\n    heap.push(q, record { name : \"b\", rank : 2 }, by)\n    io.print_line(heap.pop(q, by).name)\n}\n"
	answersOn(t, ofSet, "0", "go", "windows", "browser")
	answersOn(t, ofTexts, "0", "go")
	answersOn(t, inASet, "c", "go", "windows")
	answersOn(t, ofRecords, "b", "go", "windows", "browser")
	if !planted.Due(t) {
		return
	}
	withFault(t, &eval.PlantElementAnInteger, ofSet, "0", "go")
	withFault(t, &eval.PlantElementAnInteger, ofTexts, "0", "go")
	withFault(t, &eval.PlantElementAnInteger, ofRecords, "b", "go")
	withFault(t, &eval.PlantNamedClaimWhole, inASet, "c", "go")
}
