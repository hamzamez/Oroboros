// a sequence by hand: a table exchanged for one of twice the length and sixteen more when it is full (oro/sequence.oro).
#include "bench.h"

typedef struct { uint32_t *t; int64_t n, cap; } list;

static void push(list *l, uint32_t x) {
	if (l->n == l->cap) {
		l->cap = 2 * l->n + 16;
		l->t = realloc(l->t, l->cap * sizeof *l->t);
		if (!l->t) exit(2);
	}
	l->t[l->n++] = x;
}

static void setup(void) {}

static int64_t work(int64_t r) {
	list l = {room(16 * sizeof *l.t), 0, 16};
	int64_t s = 1 + r % 1000, a = 0;
	for (int64_t i = 0; i < n; i++) push(&l, (uint32_t)(s = next(s)));
	for (int64_t i = 0; i < l.n; i++) a = MOD31(a * 3 + l.t[i]);
	free(l.t);
	return a;
}
