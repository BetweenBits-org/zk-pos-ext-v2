package circuit_test

import (
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"

	hostposeidon "github.com/BetweenBits-org/zk-pos-ext/core/poseidon"
	circposeidon "github.com/BetweenBits-org/zk-pos-ext/core/circuit/poseidon"
)

type arityCircuit struct {
	In  []frontend.Variable
	Out frontend.Variable `gnark:",public"`
}

func (c *arityCircuit) Define(api frontend.API) error {
	api.AssertIsEqual(circposeidon.Poseidon(api, c.In...), c.Out)
	return nil
}

// TestEnginePoseidonArities checks host core/poseidon.Poseidon == circuit
// core/circuit/poseidon.Poseidon across input arities, including the SAFE
// sponge's rate-14 chunk boundaries (13 = single chunk, 14 = exactly one
// permutation, 15/16 = spill into a second chunk, 28 = two full chunks, 29 =
// spill into a third, 100 = large multi-chunk like the per-user commitments).
func TestEnginePoseidonArities(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 5, 13, 14, 15, 16, 28, 29, 100} {
		hostIn := make([]*fr.Element, n)
		circIn := make([]frontend.Variable, n)
		for i := 0; i < n; i++ {
			hostIn[i] = new(fr.Element).SetUint64(uint64(i + 1))
			circIn[i] = i + 1
		}
		host := hostposeidon.Poseidon(hostIn...)
		out := new(big.Int)
		host.BigInt(out)

		ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder,
			&arityCircuit{In: make([]frontend.Variable, n)})
		if err != nil {
			t.Fatalf("arity %d compile: %v", n, err)
		}
		w, err := frontend.NewWitness(&arityCircuit{In: circIn, Out: out}, ecc.BN254.ScalarField())
		if err != nil {
			t.Fatalf("arity %d witness: %v", n, err)
		}
		if _, err := ccs.Solve(w); err != nil {
			t.Errorf("arity %d: host != circuit (host=%s): %v", n, host.String(), err)
		} else {
			t.Logf("arity %d: host==circuit OK", n)
		}
	}
}
