package core

// A STATEMENT'S CONDITIONAL IS A JOIN. η for the terminal object takes a binding of a unit apart into no
// components, (let V (fn (_) B)) ⟶ (V (fn () B)), and a conditional pushes its eliminator into each arm (case-of-case,
// Prawitz's commuting conversion), so B is copied once for each arm. That is the law for a sum or a tuple, where an arm's
// value is known and B reduces against it. The unit has one value: **B reduces against nothing**, the copies are equal,
// and n statements are 2ⁿ of them. So a conditional that is the unit in each arm, and does something in one, is bound
// where it stands, its arms' values a word nothing reads: V is sequenced before B, which is what a statement is, and
// the point after it is a join point (Maurer, Downen, Ariola and Peyton Jones 2017) that no name is needed for.
