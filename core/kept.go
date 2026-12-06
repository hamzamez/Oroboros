package core

import ()

// A FUNCTION THE HOST KEEPS (ADR 0191, 0193; browser-research §2). A `kept` parameter's
// triple takes the function's view and does not give it back: addEventListener returns,
// and the function runs at every later event, after every scope of the program has ended.
//
// THEOREM 1 (a kept λ's state is static). A cell it captures must outlive its scope, and a
// cell is a binder of a block (ADR 0047), so the cells with that extent are those of a
// block nothing encloses in time: an entry point's own. There is one of each, so the cell
// is its static slot, ADR 0133's, read by a load and written by a store in program order,
// and every kept λ over it shares it. A cell of a loop's body, of another λ or of a
// definition, which runs once for each call, would be one machine for each, and a buffer
// is frozen or released where its scope ends: each refused.
//
// What else it captures is a value, the one at the call that gave it to the host.
