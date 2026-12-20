package golang_test

// THE EVALUATOR IS LINKED INTO THESE TESTS (step 4a, reducerdel-2026-12-06): a realization's term and a theory's instance are
// staged by the evaluator alone (ir.StageEntry); an external test file may import it, and its init registers the staging for
// the package's internal tests, linked into the one test binary.
import _ "github.com/hamzamez/Oroboros/eval"
