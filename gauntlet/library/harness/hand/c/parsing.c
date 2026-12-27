// grammar by hand: the parsing machine of Medeiros and Ierusalimschy, running the program the library's grammar is (oro/parsing.oro).
#include "bench.h"

typedef enum { byte, set, span, any, choice, commit, call, ret, open, close, failtwice, fail, end, next_byte } what;
#define next next_byte
typedef struct { uint8_t what, arg, class; int16_t far; } ins;

#define START(r, x)
#define CLASS(c, ...)
#define INS(w, a, c, f) {w, a, c, f},
static const ins code[] = {
#include "../parsing/json.inc"
};
#undef START
#undef INS
#define INS(w, a, c, f)
#define START(r, x) [r] = x,
static const uint8_t starts[256] = {
#include "../parsing/json.inc"
};
#undef START
#undef CLASS
#define START(r, x)
#define CLASS(c, ...) {__VA_ARGS__},
static const uint64_t bits[][4] = {
#include "../parsing/json.inc"
};
#undef next

enum { ROOM = 1024 };

static bool in[8][256];
static uint8_t *f;
static int64_t w;

typedef struct { int32_t pc, pos, ne; } frame;
typedef struct { uint32_t what, at; } event;

// whether the text is of the grammar; its events are ev's first *count
static bool parse(const uint8_t *src, int64_t len, event *ev, int64_t cap, int64_t *count) {
	frame stack[ROOM];
	int64_t pc = 0, pos = 0, sp = 0, ne = 0;
	for (;;) {
		if (sp >= ROOM || ne >= cap) { *count = ne; return false; }
		ins i = code[pc];
		switch ((what)i.what) {
		case byte:
		case next_byte:
			if (pos == len || src[pos] != i.arg) goto failed;
			pos++, pc++;
			break;
		case set:
			if (pos == len || !in[i.class][src[pos]]) goto failed;
			pos++, pc++;
			break;
		case span:
			while (pos < len && in[i.class][src[pos]]) pos++;
			pc++;
			break;
		case any:
			if (pos == len) goto failed;
			pos++, pc++;
			break;
		case choice:
			stack[sp++] = (frame){(int32_t)(pc + i.far), (int32_t)pos, (int32_t)ne};
			pc++;
			break;
		case commit:
			sp--;
			pc += i.far;
			break;
		case call:
			stack[sp++] = (frame){(int32_t)(pc + 1), -1, 0};
			pc = starts[i.arg];
			break;
		case ret:
			pc = stack[--sp].pc;
			break;
		case open:
		case close:
			ev[ne++] = (event){2 * i.arg + (i.what == close), (uint32_t)pos};
			pc++;
			break;
		case end:
			*count = ne;
			return pos == len;
		case failtwice:
			sp--;
			goto failed;
		case fail:
		failed:
			while (sp > 0 && stack[sp - 1].pos < 0) sp--;
			if (sp == 0) { *count = ne; return false; }
			sp--;
			pc = stack[sp].pc, pos = stack[sp].pos, ne = stack[sp].ne;
			break;
		}
	}
}

static void setup(void) {
	for (int c = 0; c < 8; c++)
		for (int b = 0; b < 256; b++) in[c][b] = bits[c][b / 64] >> b % 64 & 1;
	const char *one = " {\"id\": 1000, \"name\": \"some \\\"one\\\"\", \"tags\": [1, 2.5, -3e2], \"on\": true},";
	w = (int64_t)strlen(one);
	f = room(n * w + 2);
	for (int64_t i = 0; i < n; i++) memcpy(f + 1 + i * w, one, w);
	f[0] = '[', f[n * w] = ']', f[n * w + 1] = ' ';
}

static int64_t work(int64_t r) {
	f[r % n * w + 9] = (uint8_t)('1' + r % 9);
	int64_t len = n * w + 2, cap = 4 * len + 64, ne;
	event *ev = room(cap * sizeof *ev);
	bool ok = parse(f, len, ev, cap, &ne);
	int64_t a = MOD31(ok + 2 * ne + (ne ? ev[ne / 2].at : 0));
	free(ev);
	return a;
}
