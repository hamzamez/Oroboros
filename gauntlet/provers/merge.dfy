ghost predicate preorder(c: (int, int) -> int) { (forall x, y :: c(x, y) <= 0 || c(y, x) <= 0) && (forall x, y, z :: c(x, y) <= 0 && c(y, z) <= 0 ==> c(x, z) <= 0) }

method merge(x: array<int>, y: array<int>, c: (int, int) -> int) returns (b: array<int>)
  requires preorder(c)
  requires forall p, q :: 0 <= p <= q < x.Length ==> c(x[p], x[q]) <= 0
  requires forall p, q :: 0 <= p <= q < y.Length ==> c(y[p], y[q]) <= 0
  ensures b.Length == x.Length + y.Length && forall p, q :: 0 <= p <= q < b.Length ==> c(b[p], b[q]) <= 0
{
  b := new int[x.Length + y.Length];
  var i, j := 0, 0;
  while i < x.Length || j < y.Length
    decreases x.Length - i + y.Length - j
    invariant 0 <= i <= x.Length && 0 <= j <= y.Length
    invariant forall p, q :: 0 <= p <= q < i + j ==> c(b[p], b[q]) <= 0
    invariant forall p, s :: 0 <= p < i + j && i <= s < x.Length ==> c(b[p], x[s]) <= 0
    invariant forall p, s :: 0 <= p < i + j && j <= s < y.Length ==> c(b[p], y[s]) <= 0
  {
    if i < x.Length && (j >= y.Length || c(x[i], y[j]) <= 0) { b[i + j] := x[i]; i := i + 1; }
    else { b[i + j] := y[j]; j := j + 1; }
  }
}
