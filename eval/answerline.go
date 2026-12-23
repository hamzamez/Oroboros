package eval

// answerLine is the line of what a body answers: a promise about a result is asked once the body is done, where the node being
// evaluated is the call or none, and the line that breaks it is the body's last. A choice's is the choice's own, neither arm being
// known to be at fault; a tree with no line of its own is said by the last one around it that has one.
func answerLine(t Exp) int32 {
	last := int32(0)
	for t != nil {
		if l := t.at(); l != 0 {
			last = l
		}
		switch x := t.(type) {
		case App:
			f, ok := x.F.(Lam)
			if !ok {
				return last
			}
			t = f.Body
		case Cell:
			t = x.Body
		case Build:
			t = x.Body
		case Adopt:
			t = x.Body
		case Borrow:
			t = x.Body
		case Where:
			t = x.Body
		default:
			return last
		}
	}
	return last
}

// owesResult is owesOwn at the line of what the body answers.
func (e *ev) owesResult(body Exp, own func()) {
	was := e.line
	if l := answerLine(body); l != 0 && !PlantAnswerLineIsTheCalls {
		e.line = l
	}
	own()
	e.line = was // not deferred: a refusal raised in it says the line as it was at the raise (eval)
}

// PlantHeaderLineUnsaid refuses an entry point for its header, and a constant for its claim, with no line (TestARefusedClaimSaysItsLine).
var PlantHeaderLineUnsaid bool

// PlantAnswerLineIsTheCalls asks a result's claims at the line being evaluated, the call's or none (TestARefusedClaimSaysItsLine).
var PlantAnswerLineIsTheCalls bool
