//go:build icicle

package host

import (
	"github.com/consensys/gnark-crypto/ecc"
	iciclegroth16 "github.com/consensys/gnark/backend/accelerated/icicle/groth16"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/backend/witness"
	"github.com/consensys/gnark/constraint"
)

// NewProvingKey and Prove are the GPU (ICICLE) build of the prove seam,
// selected only by `-tags icicle`. The tag links upstream gnark's
// backend/accelerated/icicle/groth16 backend and, transitively, the CGO
// native CUDA/ICICLE libraries (icicle-gnark/v3 v3.2.2; see
// scripts/ec2/bootstrap-gpu.sh and docs/M4_GPU.md). The CPU build
// (prove_cpu.go) never compiles this file, so it never imports icicle.
//
// M4: this REPLACES the v1 seam (which returned the now-deprecated
// backend.WithIcicleAcceleration() option — broken under upstream
// gnark v0.15). The v0.15 ICICLE backend is a separate package with its
// own Prove + proving-key type, so the seam wraps both calls.

// NewProvingKey returns an ICICLE proving key for deserialization. It
// embeds the standard gnark proving key (identical .pk bytes); GPU
// device pointers are set up lazily on the first Prove.
func NewProvingKey(curveID ecc.ID) groth16.ProvingKey {
	return iciclegroth16.NewProvingKey(curveID)
}

// Prove generates a Groth16 proof with the MSM/NTT run on GPU via the
// ICICLE backend. The proving key must be the ICICLE key returned by
// NewProvingKey (device pointers are initialized on first use). Options
// default to CUDA, device 0.
func Prove(cs constraint.ConstraintSystem, pk groth16.ProvingKey, fullWitness witness.Witness) (groth16.Proof, error) {
	return iciclegroth16.Prove(cs, pk, fullWitness)
}
