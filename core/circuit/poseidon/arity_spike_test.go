package poseidon

import (
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	gnarkposeidon2 "github.com/consensys/gnark/std/permutation/poseidon2"
)

// SPIKE (M2-revision / B) — HISTORICAL diagnostic. It quantified the M2 rate-1
// Merkle-Damgard regression (ONE permutation per input element) that justified
// B-full; that change is now implemented (the engine Poseidon is the width-16
// SAFE sponge, Merkle uses width-2 Compress). mdSpikeCircuit below therefore now
// exercises the SAFE sponge, not the old MD hasher; the per-width permutation
// costs in section (B) still hold. Kept as the evidence trail referenced by the
// M2-revision handoff; production recovery is measured via tools/hashshare.
//
// gnark-crypto BN254 supports widths 2,3 (hardcoded matrix) + 4,8,12,16
// (constants table, audited rF/rP). A width-w permutation absorbs (w-1)
// elements per call (rate w-1), so a wider width cuts the permutation count.
//
// Run: go test ./core/circuit/poseidon/ -run Spike -v

func spikeCount(t *testing.T, c frontend.Circuit) int {
	t.Helper()
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, c)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	return ccs.GetNbConstraints()
}

// mdSpikeCircuit hashes n inputs through the engine's current hasher
// (Poseidon = Poseidon2 width-2 Merkle-Damgard, rate 1).
type mdSpikeCircuit struct {
	In  []frontend.Variable
	Out frontend.Variable `gnark:",public"`
}

func (c *mdSpikeCircuit) Define(api frontend.API) error {
	api.AssertIsEqual(c.Out, Poseidon(api, c.In...))
	return nil
}

// permSpikeCircuit runs ONE width-w Poseidon2 permutation (the cost of a
// single compression / one absorb of up to w-1 elements).
type permSpikeCircuit struct {
	In            []frontend.Variable
	Out           frontend.Variable `gnark:",public"`
	width, rF, rP int
}

func (c *permSpikeCircuit) Define(api frontend.API) error {
	perm, err := gnarkposeidon2.NewPoseidon2FromParameters(api, c.width, c.rF, c.rP)
	if err != nil {
		return err
	}
	state := make([]frontend.Variable, c.width)
	for i := range state {
		if i < len(c.In) {
			state[i] = c.In[i]
		} else {
			state[i] = 0
		}
	}
	if err := perm.Permutation(state); err != nil {
		return err
	}
	api.AssertIsEqual(c.Out, state[0])
	return nil
}

func TestPoseidon2AritySpike(t *testing.T) {
	// (A) current MD hasher (width-2, rate-1) cost by input count.
	t.Log("--- (A) current engine hasher: Poseidon2 width-2 Merkle-Damgard (rate 1) ---")
	mdCost := map[int]int{}
	for _, n := range []int{1, 2, 5, 16, 50, 200} {
		c := spikeCount(t, &mdSpikeCircuit{In: make([]frontend.Variable, n)})
		mdCost[n] = c
		t.Logf("MD  n=%3d inputs : %6d constraints", n, c)
	}

	// (B) single permutation cost per available width (rate = width-1).
	t.Log("--- (B) single Poseidon2 permutation by width (rate = width-1) ---")
	// width: {rF, rP} per gnark-crypto bn254 table (2 = default; 4,8,16 = table)
	widths := []struct{ w, rF, rP int }{
		{2, 6, 50}, {4, 8, 56}, {8, 8, 57}, {16, 8, 57},
	}
	permCost := map[int]int{}
	for _, p := range widths {
		c := spikeCount(t, &permSpikeCircuit{In: make([]frontend.Variable, p.w), width: p.w, rF: p.rF, rP: p.rP})
		permCost[p.w] = c
		t.Logf("1×perm width=%2d (rate %2d): %5d constraints  → %.1f /absorbed-elem",
			p.w, p.w-1, c, float64(c)/float64(p.w-1))
	}

	// (C) optimized hash estimate = ceil(n/rate) perms at width 16 (rate 15),
	//     vs the current MD rate-1 cost, for the engine's hot arities.
	t.Log("--- (C) recovery estimate: width-16 sponge (rate 15) vs current MD ---")
	for _, n := range []int{2, 5, 16, 50, 200} {
		perms := (n + 14) / 15 // ceil(n/15)
		opt := perms * permCost[16]
		t.Logf("n=%3d : MD=%6d  width16(%dperm)=%6d  recovery=%.2fx",
			n, mdCost[n], perms, opt, float64(mdCost[n])/float64(opt))
	}
}
