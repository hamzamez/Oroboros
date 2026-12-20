package ir

import "github.com/hamzamez/Oroboros/core"

// THE ROWS' REWRITE, ONCE (rho-research §10). The words (S, U) and the rung (S, ℤ) are each §6's three rules over a chain of two
// integer rows, lower < upper, with the conversions between them; what differs is each instance's: which values a row admits,
// how a value goes up and down the chain, and how it writes a call. The rules are written here once and each pass is an
// instance (words.go, big.go), run as the passes run, so the emitted values are numbered as before and the emission is the same.

const (
	lower = 0 // the chain's lower row: the signed word
	upper = 1 // its upper row: the unsigned word in the words, ℤ in the rung
)

// chain is a pass as an instance of the rules: its two rows and their conversions.
type chain interface {
	integer(v V) bool
	held(v V) int                        // the row v is held in, lower or upper
	setHeld(v V, r int)                  // v made in row r
	admits(v V, r int, s *Stmt) bool     // row r may compute s on v: its domain holds v's fact, or the pass's choice holds v there
	up(v V, where string) V              // v into the upper row, by the residue map or the inclusion
	down(v V, where string) V            // v into the lower row, the identity on the values that occur
	downInto(q, res V)                   // the upper row's q taken down into res, the lower row's value
	upperRow() intRow                    // the upper row's IR type and signature
	call(s *Stmt, name string, args []V) // s, rewritten as the upper row's operation name on args, appended
	fresh(ty string) V
	put(s Stmt)
	asConstant(s *Stmt) bool         // s written as its constant before anything moves (the rung's closed term, ADR 0157)
	lowerRing(s *Stmt)               // s computed in the lower row: the words by the residue map, the rung by the retraction
	into(v V, r int, where string) V // v into row r at a declared position: its fact owed there, refused by name if not
	declares(ty string) (int, bool)  // the row a host's parameter of type ty declares, if one of the chain's
}

// declared is §6's third rule at a host's argument a of type ty: the value in the row the position declares, an obligation
// discharged by its fact or refused naming it; a type the chain does not declare takes the value as it is.
func declared(c chain, a V, ty, where string) V {
	if r, ok := c.declares(ty); ok {
		return c.into(a, r, where)
	}
	return a
}

// received is the same rule where the position is a value of the program's own, a loop's variable: its row is the variable's.
func received(c chain, a, recv V, where string) V { return c.into(a, c.held(recv), where) }

// ring is §6's ring rule at s, + − · or −, a homomorphism ℤ → ℤ/2ⁿ for every n a carrier has: computed in its result's row,
// each operand taken there. In the upper row it is the row's operation (−a its 0 − a); in the lower, the instance's.
func ring(c chain, s *Stmt) {
	if c.asConstant(s) {
		return
	}
	if c.held(s.Res[0]) != upper {
		c.lowerRing(s)
		return
	}
	args := make([]V, 0, 2)
	if s.Op == ONeg {
		zero := c.fresh("int")
		c.put(Stmt{Op: OConst, Lit: core.Int(0), Res: []V{zero}})
		args = append(args, c.up(zero, "an operand"))
	}
	for _, a := range s.Args {
		args = append(args, c.up(a, "an operand"))
	}
	c.call(s, c.upperRow().ops[s.Op], args)
}

// order is §6's order rule at s, a quotient, a remainder or a comparison of two values. An order operation is no ring
// homomorphism, so it is computed in a row holding both operands, where the conversions are the identity on the values that
// occur: the lower row where it admits both (an operand held above taken down), else the upper where it has the operation and
// admits both (a quotient taken back down where its own value is the lower row's). It answers false where neither does, which is
// the instance's: the words decide it by the facts or refuse it, the rung takes it down to the word.
func order(c chain, s *Stmt) bool {
	a, b := s.Args[0], s.Args[1]
	if c.admits(a, lower, s) && c.admits(b, lower, s) {
		if c.held(a) == upper || c.held(b) == upper {
			s.Args[0], s.Args[1] = c.down(a, "an operand"), c.down(b, "an operand")
		}
		c.put(*s)
		return true
	}
	name, ok := c.upperRow().ops[s.Op]
	if !ok || !c.admits(a, upper, s) || !c.admits(b, upper, s) {
		return false
	}
	args := []V{c.up(a, "an operand"), c.up(b, "an operand")}
	res := s.Res[0]
	if s.Op.IsCmp() || c.held(res) == upper {
		c.call(s, name, args)
		return true
	}
	// the quotient or remainder is the upper row's; taken back where its own value is the lower row's
	q := c.fresh(c.upperRow().ty)
	c.setHeld(q, upper)
	c.put(Stmt{Op: OCall, Name: name, Args: args, Res: []V{q}})
	c.downInto(q, res)
	return true
}
