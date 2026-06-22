package circuit_test

import (
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	"github.com/consensys/gnark/std/rangecheck"

	corecircuit "github.com/BetweenBits-org/zk-pos-ext/core/circuit"
)

const cmpTestBits = 64

type leqCircuit struct{ A, B frontend.Variable }

func (c *leqCircuit) Define(api frontend.API) error {
	r := rangecheck.New(api)
	corecircuit.AssertLessOrEqual(api, r, c.A, c.B, cmpTestBits)
	return nil
}

type cmpCircuit struct {
	A, B     frontend.Variable
	Expected frontend.Variable
}

func (c *cmpCircuit) Define(api frontend.API) error {
	api.AssertIsEqual(corecircuit.Cmp(api, c.A, c.B, cmpTestBits), c.Expected)
	return nil
}

// solve compiles `circuit` and attempts to solve it with `assignment`,
// returning the solver error (nil ⟺ the assignment satisfies the circuit).
func solve(t *testing.T, circuit, assignment frontend.Circuit) error {
	t.Helper()
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, circuit)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	w, err := frontend.NewWitness(assignment, ecc.BN254.ScalarField())
	if err != nil {
		t.Fatalf("witness: %v", err)
	}
	_, err = ccs.Solve(w)
	return err
}

// TestAssertLessOrEqual is the soundness gate for the sovereign ≤ helper:
// valid (a ≤ b) must be accepted, invalid (a > b) must be rejected. The
// a > b rejection is what proves the encoding direction is correct (a
// reversed difference would have wrapped and wrongly rejected valid cases).
func TestAssertLessOrEqual(t *testing.T) {
	cases := []struct {
		a, b int
		ok   bool
	}{
		{5, 10, true},  // a < b
		{10, 10, true}, // a == b (≤ accepts equality)
		{0, 0, true},
		{10, 5, false},  // a > b  -> MUST reject
		{1, 0, false},   // a > b
	}
	for _, tc := range cases {
		err := solve(t, &leqCircuit{}, &leqCircuit{A: tc.a, B: tc.b})
		switch {
		case tc.ok && err != nil:
			t.Errorf("AssertLessOrEqual(%d,%d): want accept, got %v", tc.a, tc.b, err)
		case !tc.ok && err == nil:
			t.Errorf("AssertLessOrEqual(%d,%d): want reject, got accept", tc.a, tc.b)
		}
	}
}

// TestCmp is the correctness gate for the sovereign 3-way comparator:
// it must return -1/0/1 for a<b / a==b / a>b, and reject any other claimed
// result.
func TestCmp(t *testing.T) {
	cases := []struct {
		a, b, want int
	}{
		{5, 10, -1},
		{10, 10, 0},
		{10, 5, 1},
	}
	for _, tc := range cases {
		if err := solve(t, &cmpCircuit{}, &cmpCircuit{A: tc.a, B: tc.b, Expected: tc.want}); err != nil {
			t.Errorf("Cmp(%d,%d): want %d accepted, got %v", tc.a, tc.b, tc.want, err)
		}
		// A definitely-wrong claimed result (outside the actual value) must reject.
		wrong := tc.want + 2
		if err := solve(t, &cmpCircuit{}, &cmpCircuit{A: tc.a, B: tc.b, Expected: wrong}); err == nil {
			t.Errorf("Cmp(%d,%d): claimed wrong result %d should reject", tc.a, tc.b, wrong)
		}
	}
}
