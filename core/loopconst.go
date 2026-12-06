package core

// A VARIABLE EVERY `again` PASSES ON UNCHANGED IS ITS INITIAL VALUE, by induction on the iterations: x₀ = a, and xₙ₊₁ = xₙ. So
// (loop (fn (x ȳ) B) a z̄) is (loop (fn (ȳ) B[x := a]) z̄) where a is a name or a literal. A cell a loop was found to write, whose
// write is then folded away, is such a variable; so is a buffer, and a loop that only passes a buffer on consumes it, where a read
// of the buffer written before the loop stands after it once the loop has no effect left.
