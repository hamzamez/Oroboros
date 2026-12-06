package emit

// FACTS ABOUT ONE COMPONENT OF A STRIDED TABLE — array-facts.md §5.3.
//
// THEOREM (currying). Π_{s < k·n} V ≅ Π_{c < k} Π_{j < n} V: a table read at
// stride k is k tables, component c holding the slots s ≡ c (mod k). So a fact
//
//	∀s. s ≡ c (mod k) ∧ 0 ≤ s < len t → φ(t[s])
//
// is an ordinary F-D₁ fact about component c, and the periodic fragment
// (Habermehl, Iosif & Vojnar 2008) is never needed: the modular guard is decided
// by the INDEX, syntactically, not by the solver. It is written `(#at k c φ)`, and
// a bare φ is the case k = 1, so every other piece of the content machinery —
// printed-form intersection, fingerprints, Houdini — carries it unchanged.
//
// DECIDING THE GUARD IS A RING HOMOMORPHISM. Reduction mod m, ℤ → ℤ/mℤ, commutes
// with + and ×, so an index's residue is computed structurally:
//
//	L            exactly L
//	x + y, x − y (gcd(mx, my), rx ± ry)
//	L · x        (|L|·mx, L·rx)
//	if c a b     (gcd(ma, mb, |ra − rb|), ra)     — both branches are ≡ ra mod that
//	Σ aᵥ·v + b   (gcd(aᵥ), b)                     — a name's linear form
//
// with m = 1 meaning nothing is known and m = 0 meaning the value is exactly r.
// The fact applies at index i when k | m and r ≡ c (mod k); a store at i leaves
// component c untouched when k | m and r ≢ c (mod k) — McCarthy's second axiom,
// with the disequality i ≠ s proved by the congruence.

// residue is i ≡ r (mod m); m = 0 means i = r exactly, m = 1 means nothing.
type residue struct{ m, r int64 }
