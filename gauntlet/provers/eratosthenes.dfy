function left(n: nat, k: nat): int requires k >= 1 { if n < k then n else left(n - k, k) }
function many(n: nat, k: nat): int requires k >= 1 { if n < k then 0 else many(n - k, k) + 1 }
function clean(n: nat, k: nat): int { if k < 2 then 1 else if left(n, k) == 0 then 0 else clean(n, k - 1) }

lemma less(n: nat, k: nat) requires k >= 1 && n >= k ensures left(n, k) == left(n - k, k) { }
lemma whole(n: nat, k: nat) requires k >= 1 ensures n == many(n, k) * k + left(n, k) && many(n, k) >= 0 { if n >= k { whole(n - k, k); } }
lemma times(q: nat, k: nat) requires k >= 1 ensures q * k >= 0 && left(q * k, k) == 0 { if q > 0 { times(q - 1, k); less(q * k, k); } }
lemma add(a: nat, b: nat, q: nat) requires q >= 1 && left(a, q) == 0 && left(b, q) == 0 ensures left(a + b, q) == 0
{ if b >= q { less(b, q); add(a, b - q, q); less(a + b, q); } }
lemma through(n: nat, k: nat, q: nat) requires k >= 1 && q >= 1 && left(n, k) == 0 && left(k, q) == 0 ensures left(n, q) == 0
{ if n >= k { less(n, k); through(n - k, k, q); add(n - k, k, q); } }
lemma between(m: nat, p: nat) requires p >= 1 && left(m, p) == 0 ensures forall i :: m <= i < m + p ==> left(i, p) == i - m
{ if m >= p { less(m, p); between(m - p, p); } }
lemma bit(n: nat, k: nat) ensures clean(n, k) == 0 || clean(n, k) == 1 { if k >= 2 { bit(n, k - 1); } }
lemma falls(n: nat, j: nat, k: nat) requires j <= k && clean(n, j) == 0 ensures clean(n, k) == 0 { if k > j { falls(n, j, k - 1); } }
lemma below(n: nat, k: nat, q: nat) requires q >= 2 && clean(n, k) == 1 && q <= k ensures left(n, q) != 0 { if q < k { below(n, k - 1, q); } }
lemma passes(i: nat, p: nat, k: nat) requires p >= 1 && left(i, p) == 0 && clean(p, k) == 0 ensures clean(i, k) == 0
{ if k >= 2 { if left(p, k) == 0 { through(i, p, k); } else { passes(i, p, k - 1); } } }
lemma already(n: nat, p: nat) requires p >= 2 && clean(p, p - 1) == 0 ensures forall i :: p <= i <= n && left(i, p) == 0 ==> clean(i, p - 1) == 0
{ if n >= p { already(n - 1, p); if left(n, p) == 0 { passes(n, p, p - 1); } } }
lemma other(n: nat, k: nat) requires n >= 1 && k >= 1 && left(n, k) == 0 ensures many(n, k) >= 1 && left(n, many(n, k)) == 0
{ whole(n, k); assert many(n, k) >= 1; times(k, many(n, k)); }
lemma pos(a: nat, b: nat) ensures a * b >= 0 { if a > 0 { pos(a - 1, b); } }
lemma least(q: nat, k: nat) requires q >= 1 && q * k > k ensures q >= 2 { }
lemma most(q: nat, k: nat, p: nat) requires q >= 1 && q * k < p * p && k >= p ensures q < p { if q >= p { pos(q - p, k); pos(p, k - p); } }
lemma small(i: nat, p: nat, k: nat) requires i >= 2 && p >= 2 && k >= 1 && i < p * p && k < i && p <= k && left(i, k) == 0 ensures clean(i, p - 1) == 0
{
  if clean(i, p - 1) == 1 { other(i, k); whole(i, k); least(many(i, k), k); most(many(i, k), k, p); below(i, p - 1, many(i, k)); }
  else { bit(i, p - 1); }
}
lemma before(p: nat, n: nat) requires p >= 2 && n <= p * p ensures forall i :: p + 1 <= i < n && left(i, p) == 0 ==> clean(i, p - 1) == 0
{ if n > p + 1 { before(p, n - 1); if left(n - 1, p) == 0 { small(n - 1, p, p); } } }
lemma stays(i: nat, p: nat, k: nat) requires i >= 2 && p >= 2 && i < p * p && p - 1 <= k < i ensures clean(i, k) == clean(i, p - 1)
{ if k >= p { stays(i, p, k - 1); if left(i, k) == 0 { small(i, p, k); } } }
lemma after(p: nat, n: nat) requires p >= 2 && n <= p * p ensures forall i :: p <= i < n ==> clean(i, i - 1) == clean(i, p - 1)
{ if n > p { after(p, n - 1); stays(n - 1, p, n - 2); } }

method sieve(n: nat) returns (t: array<int>)
  requires 2 <= n <= 10000000
  ensures t.Length == n && forall i :: 2 <= i < n ==> t[i] == clean(i, i - 1)
{
  t := new int[n](k => 1);
  var p := 2;
  while p * p < n
    invariant 2 <= p <= n
    invariant forall i :: 2 <= i < p ==> t[i] == clean(i, i - 1)
    invariant forall i :: p <= i < n ==> t[i] == clean(i, p - 1)
    decreases n - p
  {
    if t[p] == 0 { already(n, p); }
    else {
      before(p, p * p); times(p, p); pos(p - 2, p);
      var m := p * p;
      while m < n
        invariant p * p <= m && left(m, p) == 0
        invariant forall i :: 2 <= i <= p ==> t[i] == clean(i, i - 1)
        invariant forall i :: p + 1 <= i < n && i < m ==> t[i] == clean(i, p)
        invariant forall i :: m <= i < n ==> t[i] == clean(i, p - 1)
        decreases n - m
      { between(m, p); t[m] := 0; less(m + p, p); m := m + p; }
    }
    p := p + 1;
  }
  after(p, n);
}
