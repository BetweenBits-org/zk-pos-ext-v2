package circuit_test

import (
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	hostp2 "github.com/consensys/gnark-crypto/ecc/bn254/fr/poseidon2"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	circp2 "github.com/consensys/gnark/std/hash/poseidon2"
)

// p2Circuit hashes (In0,In1) with the in-circuit Poseidon2 MD hasher and
// asserts it equals a public expected value.
type p2Circuit struct {
	In0, In1 frontend.Variable
	Out      frontend.Variable `gnark:",public"`
}

func (c *p2Circuit) Define(api frontend.API) error {
	h, err := circp2.New(api)
	if err != nil {
		return err
	}
	h.Write(c.In0, c.In1)
	api.AssertIsEqual(h.Sum(), c.Out)
	return nil
}

// TestPoseidon2HostMatchesCircuit is the M2 de-risk gate: the host
// gnark-crypto Poseidon2 MD hasher and the in-circuit gnark Poseidon2 MD
// hasher must produce identical digests for the same field-element inputs.
// If they don't, host-computed witnesses won't satisfy the circuit.
func TestPoseidon2HostMatchesCircuit(t *testing.T) {
	var e0, e1 fr.Element
	e0.SetUint64(1)
	e1.SetUint64(2)

	h := hostp2.NewMerkleDamgardHasher()
	b0 := e0.Marshal()
	b1 := e1.Marshal()
	h.Write(b0)
	h.Write(b1)
	var hostOut fr.Element
	hostOut.SetBytes(h.Sum(nil))
	t.Logf("host Poseidon2-MD(1,2) = %s", hostOut.String())

	out := new(big.Int)
	hostOut.BigInt(out)

	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &p2Circuit{})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	w, err := frontend.NewWitness(&p2Circuit{In0: 1, In1: 2, Out: out}, ecc.BN254.ScalarField())
	if err != nil {
		t.Fatalf("witness: %v", err)
	}
	if _, err := ccs.Solve(w); err != nil {
		t.Fatalf("host Poseidon2 digest does NOT match circuit: %v", err)
	}
}
