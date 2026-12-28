use vstd::prelude::*;
verus! {
spec fn left(n: nat, k: nat) -> int decreases n { if k < 1 || n < k { n as int } else { left((n - k) as nat, k) } }
spec fn many(n: nat, k: nat) -> int decreases n { if k < 1 || n < k { 0 } else { many((n - k) as nat, k) + 1 } }
spec fn clean(n: nat, k: nat) -> int decreases k { if k < 2 { 1 } else if left(n, k) == 0 { 0 } else { clean(n, (k - 1) as nat) } }

proof fn less(n: nat, k: nat) requires k >= 1, n >= k ensures left(n, k) == left((n - k) as nat, k) { }
proof fn whole(n: nat, k: nat) requires k >= 1 ensures n == many(n, k) * k + left(n, k), many(n, k) >= 0 decreases n
{ if n >= k { whole((n - k) as nat, k); assert((many((n - k) as nat, k) + 1) * k == many((n - k) as nat, k) * k + k) by (nonlinear_arith); } }
proof fn times(q: nat, k: nat) requires k >= 1 ensures left(q * k, k) == 0 decreases q
{ if q > 0 { times((q - 1) as nat, k); assert(q * k == (q - 1) * k + k) by (nonlinear_arith); assert((q - 1) * k >= 0) by (nonlinear_arith) requires q > 0; less(q * k, k); assert((q * k - k) as nat == ((q - 1) as nat) * k); } else { assert(q * k == 0) by (nonlinear_arith) requires q == 0; } }
proof fn add(a: nat, b: nat, q: nat) requires q >= 1, left(a, q) == 0, left(b, q) == 0 ensures left(a + b, q) == 0 decreases b
{ if b >= q { less(b, q); add(a, (b - q) as nat, q); less(a + b, q); assert((a + b - q) as nat == a + (b - q) as nat); } }
proof fn through(n: nat, k: nat, q: nat) requires k >= 1, q >= 1, left(n, k) == 0, left(k, q) == 0 ensures left(n, q) == 0 decreases n
{ if n >= k { less(n, k); through((n - k) as nat, k, q); add((n - k) as nat, k, q); assert((n - k) as nat + k == n); } }
proof fn between(m: nat, p: nat) requires p >= 1, left(m, p) == 0 ensures forall|i: nat| m <= i < m + p ==> #[trigger] left(i, p) == i - m decreases m
{ if m >= p { less(m, p); between((m - p) as nat, p); assert forall|i: nat| m <= i < m + p implies #[trigger] left(i, p) == i - m by { less(i, p); assert(left((i - p) as nat, p) == (i - p) - (m - p)); } } }
proof fn bit(n: nat, k: nat) ensures clean(n, k) == 0 || clean(n, k) == 1 decreases k { if k >= 2 { bit(n, (k - 1) as nat); } }
proof fn below(n: nat, k: nat, q: nat) requires q >= 2, clean(n, k) == 1, q <= k ensures left(n, q) != 0 decreases k { if q < k { below(n, (k - 1) as nat, q); } }
proof fn passes(i: nat, p: nat, k: nat) requires p >= 1, left(i, p) == 0, clean(p, k) == 0 ensures clean(i, k) == 0 decreases k
{ if k >= 2 { if left(p, k) == 0 { through(i, p, k); } else { passes(i, p, (k - 1) as nat); } } }
proof fn already(n: nat, p: nat) requires p >= 2, clean(p, (p - 1) as nat) == 0 ensures forall|i: nat| p <= i <= n && left(i, p) == 0 ==> #[trigger] clean(i, (p - 1) as nat) == 0 decreases n
{ if n >= p { already((n - 1) as nat, p); if left(n, p) == 0 { passes(n, p, (p - 1) as nat); } } }
proof fn other(n: nat, k: nat) requires n >= 1, k >= 1, left(n, k) == 0 ensures many(n, k) >= 1, left(n, many(n, k) as nat) == 0
{ whole(n, k); assert(many(n, k) >= 1) by { if many(n, k) == 0 { assert(many(n, k) * k == 0) by (nonlinear_arith) requires many(n, k) == 0; } } times(k, many(n, k) as nat); assert(k * (many(n, k) as nat) == many(n, k) * k) by (nonlinear_arith) requires many(n, k) >= 0; }
proof fn least(q: int, k: nat) requires q >= 1, q * k > k ensures q >= 2 { if q < 2 { assert(q * k == k) by (nonlinear_arith) requires q == 1; } }
proof fn most(q: int, k: nat, p: nat) requires q >= 1, q * k < p * p, k >= p ensures q < p { if q >= p { assert(q * k >= p * p) by (nonlinear_arith) requires q >= p, k >= p; } }
proof fn small(i: nat, p: nat, k: nat) requires i >= 2, p >= 2, k >= 1, i < p * p, k < i, p <= k, left(i, k) == 0 ensures clean(i, (p - 1) as nat) == 0
{ if clean(i, (p - 1) as nat) == 1 { other(i, k); whole(i, k); least(many(i, k), k); most(many(i, k), k, p); below(i, (p - 1) as nat, many(i, k) as nat); } else { bit(i, (p - 1) as nat); } }
proof fn before(p: nat, n: nat) requires p >= 2, n <= p * p ensures forall|i: nat| p + 1 <= i < n && left(i, p) == 0 ==> #[trigger] clean(i, (p - 1) as nat) == 0 decreases n
{ if n > p + 1 { before(p, (n - 1) as nat); if left((n - 1) as nat, p) == 0 { small((n - 1) as nat, p, p); } } }
proof fn stays(i: nat, p: nat, k: nat) requires i >= 2, p >= 2, i < p * p, p - 1 <= k < i ensures clean(i, k) == clean(i, (p - 1) as nat) decreases k
{ if k >= p { stays(i, p, (k - 1) as nat); if left(i, k) == 0 { small(i, p, k); } } }
proof fn after(p: nat, n: nat) requires p >= 2, n <= p * p ensures forall|i: nat| p <= i < n ==> #[trigger] clean(i, (i - 1) as nat) == clean(i, (p - 1) as nat) decreases n
{ if n > p { after(p, (n - 1) as nat); stays((n - 1) as nat, p, (n - 2) as nat); } }

fn sieve(n: usize) -> (t: Vec<u8>)
    requires 2 <= n <= 10000000,
    ensures t.len() == n, forall|i: int| 2 <= i < n ==> #[trigger] t[i] == clean(i as nat, (i - 1) as nat),
{
    let mut t: Vec<u8> = vec![1; n];
    let mut p: usize = 2;
    while p * p < n
        invariant 2 <= p <= n <= 10000000, p * p <= 3163 * 3163, t.len() == n,
            forall|i: int| 2 <= i < p ==> #[trigger] t[i] == clean(i as nat, (i - 1) as nat),
            forall|i: int| p <= i < n ==> #[trigger] t[i] == clean(i as nat, (p - 1) as nat),
        decreases n - p,
    {
        proof { assert((p + 1) * (p + 1) <= 3163 * 3163) by (nonlinear_arith) requires p * p < 10000000, p >= 2; assert(p < p * p) by (nonlinear_arith) requires p >= 2; }
        if t[p] == 0 {
            proof { already(n as nat, p as nat); }
        } else {
            proof { bit(p as nat, (p - 1) as nat); before(p as nat, (p * p) as nat); times(p as nat, p as nat); }
            let mut m: usize = p * p;
            while m < n
                invariant 2 <= p < n <= 10000000, p < p * p <= m <= n + p, t.len() == n, left(m as nat, p as nat) == 0,
                    forall|i: int| 2 <= i <= p ==> #[trigger] t[i] == clean(i as nat, (i - 1) as nat),
                    forall|i: int| p + 1 <= i < n && i < m ==> #[trigger] t[i] == clean(i as nat, p as nat),
                    forall|i: int| m <= i < n ==> #[trigger] t[i] == clean(i as nat, (p - 1) as nat),
                decreases n + p - m,
            {
                proof { between(m as nat, p as nat); less((m + p) as nat, p as nat); assert((m + p - p) as nat == m as nat);
                    assert forall|i: nat| m < i < m + p implies #[trigger] left(i, p as nat) != 0 by { } }
                t.set(m, 0);
                m = m + p;
            }
        }
        p = p + 1;
    }
    proof { after(p as nat, n as nat); }
    t
}
fn main() {}
}
