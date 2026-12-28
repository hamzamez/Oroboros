function sum(t: seq<int>, n: nat): int requires n <= |t| { if n == 0 then 0 else sum(t, n - 1) + t[n - 1] }

lemma bounded(t: seq<int>, n: nat)
  requires n <= |t| && forall i :: 0 <= i < |t| ==> 0 <= t[i] <= 100
  ensures 0 <= sum(t, n) <= 100 * n
{ if n > 0 { bounded(t, n - 1); } }

method total(t: array<int>) returns (r: int)
  requires t.Length <= 1000 && forall i :: 0 <= i < t.Length ==> 0 <= t[i] <= 100
  ensures r == sum(t[..], t.Length) && 0 <= r <= 100000
{
  var i, s := 0, 0;
  while i < t.Length
    invariant 0 <= i <= t.Length && s == sum(t[..], i)
  { s := s + t[i]; i := i + 1; }
  bounded(t[..], i);
  return s;
}
