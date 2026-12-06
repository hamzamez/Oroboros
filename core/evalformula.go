package core

// A CLOSED FORMULA IS DECIDED BY EVALUATION (refinements.md §3a, the third
// route, over the logic's formers): ∀ x ∈ lo..hi : φ with lo and hi closed is
// the finite conjunction of φ's instances, and ∃ the disjunction, so over a
// literal table each read is an entry and each instance a comparison of
// literals. The base64 alphabet's distinctness, ∀ i ∈ 0..63 : ∀ j ∈ 0..i−1 :
// a[j] ≠ a[i], is 2,016 of them. The array property fragment decides the same
// formula over a table the program does not write out; here nothing is searched.
