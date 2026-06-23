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

type compressCircuit struct {
	L, R frontend.Variable
	Out  frontend.Variable `gnark:",public"`
}

func (c *compressCircuit) Define(api frontend.API) error {
	api.AssertIsEqual(circposeidon.Compress(api, c.L, c.R), c.Out)
	return nil
}

// TestEngineCompressHostMatchesCircuit checks host core/poseidon.Compress ==
// circuit core/circuit/poseidon.Compress for the Merkle 2-to-1 nodes. Both call
// the same upstream Poseidon2 width-2 permutation, so a host-built SMT root
// equals what the circuit folds from the same siblings. Compile+Solve only
// (runs under -short).
func TestEngineCompressHostMatchesCircuit(t *testing.T) {
	cases := [][2]uint64{{1, 2}, {0, 0}, {123456789, 987654321}}

	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &compressCircuit{})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	for _, c := range cases {
		var l, r fr.Element
		l.SetUint64(c[0])
		r.SetUint64(c[1])
		host := hostposeidon.Compress(&l, &r)
		out := new(big.Int)
		host.BigInt(out)

		w, err := frontend.NewWitness(&compressCircuit{L: c[0], R: c[1], Out: out}, ecc.BN254.ScalarField())
		if err != nil {
			t.Fatalf("witness (%d,%d): %v", c[0], c[1], err)
		}
		if _, err := ccs.Solve(w); err != nil {
			t.Errorf("Compress(%d,%d): host != circuit (host=%s): %v", c[0], c[1], host.String(), err)
		} else {
			t.Logf("Compress(%d,%d): host==circuit OK (=%s)", c[0], c[1], host.String())
		}
	}
}
