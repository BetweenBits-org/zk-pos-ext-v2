package poseidon_test

import (
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"

	cp "github.com/BetweenBits-org/zk-pos-ext/core/circuit/poseidon"
)

// poseidon2Circuit asserts the in-circuit SAFE-sponge Poseidon of (In0, In1)
// equals a public expected value.
type poseidon2Circuit struct {
	In0, In1 frontend.Variable
	Out      frontend.Variable `gnark:",public"`
}

func (c *poseidon2Circuit) Define(api frontend.API) error {
	api.AssertIsEqual(cp.Poseidon(api, c.In0, c.In1), c.Out)
	return nil
}

// TestCircuitPoseidonMatchesHostKAT proves the in-circuit Poseidon2 SAFE sponge
// reproduces the host hash identity (the host↔circuit invariant the engine
// relies on): Poseidon(1,2) must equal the frozen host KAT[0]. Uses
// Compile+Solve (no Setup/Prove), so it runs under -short and guards the circuit
// gadget that the heavy e2e/setup smokes skip in short mode.
func TestCircuitPoseidonMatchesHostKAT(t *testing.T) {
	want, ok := new(big.Int).SetString(
		"1805360947960376545644094472034869394322795142972126159881195413188388053331", 10)
	if !ok {
		t.Fatal("bad expected literal")
	}

	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &poseidon2Circuit{})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	w, err := frontend.NewWitness(&poseidon2Circuit{In0: 1, In1: 2, Out: want}, ecc.BN254.ScalarField())
	if err != nil {
		t.Fatalf("witness: %v", err)
	}
	if _, err := ccs.Solve(w); err != nil {
		t.Fatalf("circuit Poseidon(1,2) != host KAT: %v", err)
	}
}
