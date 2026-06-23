//go:build !icicle

package host

import (
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/backend/witness"
	"github.com/consensys/gnark/constraint"
)

// NewProvingKey and Prove are the engine's GPU-acceleration seam. GPU
// acceleration is a BUILD-TIME concern, not a runtime engine flag
// (PRODUCTION_ROADMAP G21/M4, core philosophy): the default build (no
// `icicle` tag) compiles this file — a pure CPU prover with no CGO/CUDA
// dependency. Building with `-tags icicle` swaps in prove_icicle.go,
// which routes the same two calls through upstream gnark's ICICLE
// (GPU) backend. The model runners are byte-identical in both builds —
// only this one-file seam differs, so the CPU binary never imports the
// icicle backend.
//
// M4 NOTE: upstream gnark v0.15 DEPRECATED the old
// backend.WithIcicleAcceleration() prover option (it errors at runtime)
// and replaced it with a SEPARATE backend package,
// backend/accelerated/icicle/groth16, that has its own Prove and a
// proving-key type carrying GPU device pointers. The seam therefore
// must wrap key construction AND the Prove call, not just append an
// option (docs/M4_GPU.md §1-2).

// NewProvingKey returns an empty proving key for deserialization. The
// CPU build returns a standard gnark proving key; the icicle build
// returns an ICICLE proving key (which embeds the standard one, so the
// .pk artifact bytes are identical — keygen and the trusted-setup
// contract are unchanged).
func NewProvingKey(curveID ecc.ID) groth16.ProvingKey {
	return groth16.NewProvingKey(curveID)
}

// Prove generates a Groth16 proof on the CPU. The icicle build routes
// the same call through the GPU backend.
func Prove(cs constraint.ConstraintSystem, pk groth16.ProvingKey, fullWitness witness.Witness) (groth16.Proof, error) {
	return groth16.Prove(cs, pk, fullWitness)
}
