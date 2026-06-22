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

type lessCircuit struct{ A, B frontend.Variable }

func (c *lessCircuit) Define(api frontend.API) error {
	r := rangecheck.New(api)
	corecircuit.AssertLess(api, r, c.A, c.B, cmpTestBits)
	return nil
}

// sentinelCircuit replicates the P3 sentinel-tier reformulation
// (docs/M3_REFORMULATION.md §2-P3): Coll >= Lower, with equality allowed only
// when Coll == 0. Equivalent to the original Cmp(Coll,Lower)==Select(IsZero,0,1).
type sentinelCircuit struct{ Coll, Lower frontend.Variable }

func (c *sentinelCircuit) Define(api frontend.API) error {
	r := rangecheck.New(api)
	diff := api.Sub(c.Coll, c.Lower)
	r.Check(diff, 128)
	api.AssertIsEqual(api.IsZero(diff), api.IsZero(c.Coll))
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
		{10, 5, false}, // a > b  -> MUST reject
		{1, 0, false},  // a > b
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

// TestAssertLess is the soundness gate for the strict < reformulation (the
// asset-ordering sites): a < b accepted, a == b and a > b rejected. Rejecting
// equality is what makes it strict (b-a-1 = -1 wraps).
func TestAssertLess(t *testing.T) {
	cases := []struct {
		a, b int
		ok   bool
	}{
		{5, 10, true}, // a < b
		{0, 1, true},
		{10, 10, false}, // a == b -> reject (strict)
		{10, 5, false},  // a > b  -> reject
	}
	for _, tc := range cases {
		err := solve(t, &lessCircuit{}, &lessCircuit{A: tc.a, B: tc.b})
		switch {
		case tc.ok && err != nil:
			t.Errorf("AssertLess(%d,%d): want accept, got %v", tc.a, tc.b, err)
		case !tc.ok && err == nil:
			t.Errorf("AssertLess(%d,%d): want reject, got accept", tc.a, tc.b)
		}
	}
}

// TestSentinelLowerBound is the soundness gate for the P3 sentinel-tier
// reformulation: it must accept exactly the cases the original 3-way
// Cmp==Select(IsZero,0,1) accepted — coll>lower when nonzero, or coll==lower==0.
func TestSentinelLowerBound(t *testing.T) {
	cases := []struct {
		coll, lower int
		ok          bool
	}{
		{5, 3, true}, // coll > lower, nonzero
		{0, 0, true}, // sentinel: both zero (coll==lower==0)
		{1, 0, true},
		{5, 5, false}, // coll == lower but coll != 0 -> reject
		{0, 3, false}, // coll < lower (and coll==0, lower!=0) -> reject
		{3, 5, false}, // coll < lower -> reject
	}
	for _, tc := range cases {
		err := solve(t, &sentinelCircuit{}, &sentinelCircuit{Coll: tc.coll, Lower: tc.lower})
		switch {
		case tc.ok && err != nil:
			t.Errorf("sentinel(coll=%d,lower=%d): want accept, got %v", tc.coll, tc.lower, err)
		case !tc.ok && err == nil:
			t.Errorf("sentinel(coll=%d,lower=%d): want reject, got accept", tc.coll, tc.lower)
		}
	}
}
