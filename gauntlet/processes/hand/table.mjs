// table by hand (../table.oro). FORM: mailbox, a typed array made for each message; calls, one filled again each time.
import { Mailbox, run } from "./mailbox.mjs";

function fill(t, x) { for (let j = 0; j < t.length; j++) t[j] = x + j; }
function total(t) {
	let s = 0;
	for (let j = 0; j < t.length; j++) s += t[j];
	return s;
}

async function adder(me) {
	for (;;) {
		const m = await me.receive();
		if (m === null) return;
		m.from.send(total(m.t) % 1000003);
	}
}

async function mailbox(n) {
	const a = new Mailbox(), me = new Mailbox();
	adder(a);
	let x = 1;
	for (let i = 0; i < n; i++) {
		const t = new Uint32Array(1000);
		fill(t, x);
		a.send({ t, from: me });
		x = await me.receive();
	}
	a.send(null);
	return x;
}

function calls(n) {
	const t = new Uint32Array(1000);
	let x = 1;
	for (let i = 0; i < n; i++) {
		fill(t, x);
		x = total(t) % 1000003;
	}
	return x;
}

await run({ mailbox, calls });
