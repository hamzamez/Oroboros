// ping by hand (../ping.oro). FORM: mailbox, two async functions; calls, an object asked.
import { Mailbox, run } from "./mailbox.mjs";

const P = 2 ** 31 - 1;

async function server(me) {
	for (let c = 0; ; c = (c + 1) % 1000) {
		const m = await me.receive();
		if (m === null) return;
		m.from.send((m.x * 48271 + c) % P);
	}
}

async function mailbox(n) {
	const s = new Mailbox(), me = new Mailbox();
	server(s);
	let x = 1;
	for (let i = 0; i < n; i++) {
		s.send({ x, from: me });
		x = await me.receive();
	}
	s.send(null);
	return x;
}

class Counter {
	#c = 0;
	ask(x) {
		const y = (x * 48271 + this.#c) % P;
		this.#c = (this.#c + 1) % 1000;
		return y;
	}
}

function calls(n) {
	const s = new Counter();
	let x = 1;
	for (let i = 0; i < n; i++) x = s.ask(x);
	return x;
}

await run({ mailbox, calls });
