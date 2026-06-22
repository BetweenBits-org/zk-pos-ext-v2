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
// core/circuit/poseidon.Poseidon for several input arities (the engine hashes
// 1,2,3,...,15 inputs across leaf/commitment/asset-id paths). The 2-input
// spike alone does not cover multi-block MD behaviour.
func TestEnginePoseidonArities(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 5, 15} {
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
