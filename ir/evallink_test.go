package ir_test

// THE EVALUATOR IS LINKED INTO ir'S TESTS (step 4a, reducerdel-2026-12-06): a theory's instance and a realization's term are
// staged by the evaluator alone (ir.StageEntry), which imports ir and so cannot be imported by it. An external test file may,
// and it is linked into the one test binary, so eval's init registers its staging for ir's internal tests as for a program.
import _ "oroboros/eval"
