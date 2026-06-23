package circuit_test

import (
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	hostperm "github.com/consensys/gnark-crypto/ecc/bn254/fr/poseidon2"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	circperm "github.com/consensys/gnark/std/permutation/poseidon2"

	"github.com/BetweenBits-org/zk-pos-ext/core/poseidon/safeparams"
)

// width16PermKAT freezes the width-16 Poseidon2 permutation output (lane 0) for
// the input state [1,2,...,16]. This is the permutation underlying the engine's
// SAFE sponge; pinning it catches any upstream parameter/constant drift. The
// permutation is upstream gnark-crypto, reused verbatim and structurally
// anchored to the Poseidon2 paper by upstream's own TestExternalMatrix (the MDS
// matrix is checked against ePrint 2023/323). A definitive external cross-check
// against the HorizenLabs Rust reference is an external-audit step.
const width16PermKAT = "8114213766392025941471779440677213164607911129977874322319977596355010680429"

// permWidth16Circuit runs the in-circuit width-16 permutation on the same input
// and exposes lane 0.
type permWidth16Circuit struct {
	In  [16]frontend.Variable
	Out frontend.Variable `gnark:",public"`
}

func (c *permWidth16Circuit) Define(api frontend.API) error {
	perm, err := circperm.NewPoseidon2FromParameters(api, safeparams.Width, safeparams.RF, safeparams.RP)
	if err != nil {
		return err
	}
	state := make([]frontend.Variable, 16)
	for i := range state {
		state[i] = c.In[i]
	}
	if err := perm.Permutation(state); err != nil {
		return err
	}
	api.AssertIsEqual(state[0], c.Out)
	return nil
}

// TestWidth16PermutationKAT cross-checks the host (gnark-crypto) and circuit
// (gnark) width-16 Poseidon2 permutations — two independent implementations —
// against each other and against the frozen regression vector. This is
// verification leg (i) of M2-revision (docs/M2R_POSEIDON2_ARITY.md §6): the
// permutation that the SAFE sponge wraps is correct and host==circuit at the
// permutation level, independent of the sponge mode.
func TestWidth16PermutationKAT(t *testing.T) {
	// Host permutation on [1..16].
	state := make([]fr.Element, 16)
	for i := range state {
		state[i].SetUint64(uint64(i + 1))
	}
	if err := hostperm.NewPermutation(16, 8, 57).Permutation(state); err != nil {
		t.Fatalf("host perm: %v", err)
	}
	want, ok := new(big.Int).SetString(width16PermKAT, 10)
	if !ok {
		t.Fatal("bad KAT literal")
	}
	var wantFe fr.Element
	wantFe.SetBigInt(want)
	if !state[0].Equal(&wantFe) {
		t.Fatalf("host width-16 perm lane0 = %s, want %s", state[0].String(), width16PermKAT)
	}

	// Circuit permutation must reproduce the same lane-0 value.
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &permWidth16Circuit{})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	var in permWidth16Circuit
	for i := 0; i < 16; i++ {
		in.In[i] = i + 1
	}
	in.Out = want
	w, err := frontend.NewWitness(&in, ecc.BN254.ScalarField())
	if err != nil {
		t.Fatalf("witness: %v", err)
	}
	if _, err := ccs.Solve(w); err != nil {
		t.Fatalf("circuit width-16 perm != host: %v", err)
	}
}
