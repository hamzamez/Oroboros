// relation by hand: rows in order in one table, made by the library's own merge sort, from the bottom up (oro/relation.oro).
#include "bench.h"

enum { NAMES = 1 << 23 };

typedef struct { uint64_t *t; int64_t n; } rows;

// t in order, in a table of its own: runs of 1, 2, 4 … merged from one table into another
static uint64_t *sorted(const uint64_t *t, int64_t m) {
	uint64_t *a = room(m * sizeof *a), *b = room(m * sizeof *b);
	memcpy(a, t, m * sizeof *a);
	for (int64_t w = 1; w < m; w *= 2) {
		for (int64_t lo = 0; lo < m; lo += 2 * w) {
			int64_t mid = lo + w < m ? lo + w : m, hi = mid + w < m ? mid + w : m, i = lo, j = mid;
			for (int64_t k = lo; k < hi; k++) b[k] = i < mid && (j == hi || a[j] >= a[i]) ? a[i++] : a[j++];
		}
		uint64_t *c = a; a = b; b = c;
	}
	free(b);
	return a;
}

// the rows of t in order, each once
static rows of(const uint64_t *t, int64_t m) {
	uint64_t *a = sorted(t, m);
	int64_t k = 0;
	for (int64_t i = 0; i < m; i++) if (i == 0 || a[i] != a[k - 1]) a[k++] = a[i];
	return (rows){a, k};
}

// two relations read side by side, and a row kept by where it is: in r alone, in s alone, in both
static inline rows beside(rows r, rows s, bool in_r, bool in_s, bool in_both) {
	uint64_t *b = room((r.n + s.n) * sizeof *b);
	int64_t i = 0, j = 0, k = 0;
	while (i < r.n || j < s.n) {
		if (j == s.n || (i < r.n && r.t[i] < s.t[j])) {
			if (in_r) b[k++] = r.t[i];
			i++;
		} else if (i == r.n || s.t[j] < r.t[i]) {
			if (in_s) b[k++] = s.t[j];
			j++;
		} else {
			if (in_both) b[k++] = r.t[i];
			i++, j++;
		}
	}
	return (rows){b, k};
}

// where the first row is that is x or after it
static int64_t place(rows r, uint64_t x) {
	int64_t lo = 0, hi = r.n;
	while (lo < hi) {
		int64_t m = lo + (hi - lo) / 2;
		if (r.t[m] >= x) hi = m; else lo = m + 1;
	}
	return lo;
}

// (a, c) for every (a, b) in r and (b, c) in s: counted, then written, then put in order
static rows compose(rows r, rows s) {
	int64_t *from = room(r.n * sizeof *from), *many = room(r.n * sizeof *many), all = 0, k = 0;
	for (int64_t i = 0; i < r.n; i++) {
		uint64_t b = r.t[i] % NAMES;
		from[i] = place(s, b * NAMES);
		many[i] = place(s, (b + 1) * NAMES) - from[i];
		all += many[i];
	}
	uint64_t *t = room(all * sizeof *t);
	for (int64_t i = 0; i < r.n; i++)
		for (int64_t j = 0; j < many[i]; j++) t[k++] = r.t[i] / NAMES * NAMES + s.t[from[i] + j] % NAMES;
	rows c = of(t, all);
	free(from), free(many), free(t);
	return c;
}

static int64_t middle(rows r) { return r.n ? (int64_t)r.t[r.n / 2] : 0; }

static uint64_t *t;

static void setup(void) {
	t = room(2 * n * sizeof *t);
	int64_t s = 1;
	for (int64_t i = 0; i < 2 * n; i++) {
		int64_t x = next(s);
		s = next(x);
		t[i] = (uint64_t)(x % n * NAMES + s % n);
	}
}

static int64_t work(int64_t k) {
	uint64_t x = t[k % n];
	t[k % n] = x % NAMES * NAMES + x / NAMES;
	rows r = of(t, n), s = of(t + n, n);
	rows u = beside(r, s, true, true, true), d = beside(r, s, true, false, false), c = compose(r, s);
	int64_t a = MOD31(u.n + 3 * d.n + middle(u) + MOD31(c.n + middle(c)));
	free(r.t), free(s.t), free(u.t), free(d.t), free(c.t);
	return a;
}
