// keyed by hand: a binary heap that knows where each thing stands, the keys beside the things (oro/keyed.oro).
#include "bench.h"

static uint32_t *to;
static uint16_t *road;

// items are all the things, the first `size` of them in the heap; rank[i] is the key of the one at i, and place says where each stands
typedef struct { uint32_t *items, *rank, *place, *key; int64_t size; } queue;

static inline void trade(queue *q, int64_t i, int64_t j) {
	uint32_t x = q->items[i], y = q->items[j], k = q->rank[i];
	q->rank[i] = q->rank[j]; q->rank[j] = k;
	q->items[i] = y; q->items[j] = x;
	q->place[y] = (uint32_t)i; q->place[x] = (uint32_t)j;
}

static void rise(queue *q, int64_t i) {
	while (i > 0) {
		int64_t p = (i - 1) / 2;
		if (q->rank[i] >= q->rank[p]) break;
		trade(q, p, i);
		i = p;
	}
}

static void sink(queue *q, int64_t i) {
	while (2 * i + 1 < q->size) {
		int64_t j = 2 * i + 1;
		if (j + 1 < q->size && q->rank[j + 1] < q->rank[j]) j++;
		if (q->rank[j] >= q->rank[i]) break;
		trade(q, i, j);
		i = j;
	}
}

static void set(queue *q, int64_t x, uint32_t k) {
	int64_t i = q->place[x];
	uint32_t was = q->rank[i];
	q->key[x] = q->rank[i] = k;
	if (i >= q->size) {
		trade(q, q->size++, i);
		rise(q, q->size - 1);
	} else if (k < was) rise(q, i);
	else sink(q, i);
}

static inline void offer(queue *q, int64_t x, uint32_t k) { if (k < q->key[x]) set(q, x, k); }

static int64_t pop(queue *q) {
	int64_t x = q->items[0];
	trade(q, 0, --q->size);
	sink(q, 0);
	return x;
}

static void setup(void) {
	to = room(4 * n * sizeof *to), road = room(4 * n * sizeof *road);
	int64_t s = 1;
	for (int64_t e = 0; e < 4 * n; e++) {
		int64_t x = next(s);
		s = next(x);
		to[e] = (uint32_t)(x % n), road[e] = (uint16_t)(s % 1000);
	}
}

static int64_t work(int64_t r) {
	queue q = {room(n * sizeof *q.items), room(n * sizeof *q.rank), room(n * sizeof *q.place), room(n * sizeof *q.key), 0};
	for (int64_t i = 0; i < n; i++) q.items[i] = q.place[i] = (uint32_t)i, q.rank[i] = q.key[i] = 0x7fffffff;
	set(&q, r % n, 0);
	int64_t a = 0;
	while (q.size > 0) {
		int64_t p = pop(&q);
		for (int64_t e = 4 * p; e < 4 * p + 4; e++) offer(&q, to[e], q.key[p] + road[e]);
		a = MOD31(a * 3 + p + q.key[p]);
	}
	free(q.items), free(q.rank), free(q.place), free(q.key);
	return a;
}
