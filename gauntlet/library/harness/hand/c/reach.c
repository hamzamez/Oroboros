// reach by hand: the walk of a graph, the nearest first, with the step each place was come to by (oro/reach.oro). A place is reached
// where it stands below t in a permutation, as the library does it (Briggs and Torczon).
#include "bench.h"

static uint32_t *tail, *head;

static uint32_t *starts(void) {
	uint32_t *at = room((n + 1) * sizeof *at);
	int64_t e = 0;
	for (int64_t v = 0; v <= n; v++) {
		while (e < 3 * n && tail[e] < v) e++;
		at[v] = (uint32_t)e;
	}
	return at;
}

static void setup(void) {
	tail = room(3 * n * sizeof *tail);
	head = numbers(3 * n);
	for (int64_t e = 0; e < 3 * n; e++) {
		tail[e] = (uint32_t)(e / 3);
		head[e] %= n;
	}
}

static int64_t work(int64_t r) {
	uint32_t s = (uint32_t)(r % n), *at = starts();
	uint32_t *order = room(n * sizeof *order), *place = room(n * sizeof *place), *via = zeros(n, sizeof *via), *back = zeros(n, sizeof *back);
	for (int64_t i = 0; i < n; i++) order[i] = place[i] = (uint32_t)i;
	order[0] = s, order[s] = 0;
	place[s] = 0, place[0] = s;
	int64_t t = 1;
	for (int64_t h = 0; h < t; h++) {
		uint32_t u = order[h];
		for (uint32_t e = at[u], end = at[u + 1]; e < end; e++) {
			uint32_t v = head[e], j = place[v];
			if (j < t) continue;
			via[t] = e, back[t] = (uint32_t)h;
			uint32_t x = order[t];
			order[t] = v, order[j] = x;
			place[x] = j, place[v] = (uint32_t)t;
			t++;
		}
	}
	uint32_t last = order[t - 1], i = place[last];
	uint32_t *way = room(i * sizeof *way), *w = way + i;
	int64_t d = 0;
	for (; i; i = back[i]) w[-++d] = via[i];
	int64_t a = MOD31(t + last + 1000 * d);
	free(at), free(order), free(place), free(via), free(back), free(way);
	return a;
}
