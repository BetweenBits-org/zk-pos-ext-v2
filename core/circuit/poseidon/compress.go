package poseidon

import (
	"github.com/consensys/gnark/frontend"
	gnarkposeidon2 "github.com/consensys/gnark/std/permutation/poseidon2"
)

// Compressor wraps an in-circuit Poseidon2 width-2 permutation for Merkle
// 2-to-1 compression. Build one per Merkle-path traversal (NewCompressor) and
// reuse it across the depth-28 levels — the underlying permutation parameters
// (round keys) are immutable, so a single instance folds every level.
type Compressor struct{ perm *gnarkposeidon2.Permutation }

// NewCompressor returns a reusable width-2 Compressor bound to api. The default
// gnark Poseidon2 parameters are width 2 / rf 6 / rp 50 — identical to the host
// core/poseidon.Compress permutation, so host and circuit agree.
func NewCompressor(api frontend.API) *Compressor {
	perm, err := gnarkposeidon2.NewPoseidon2(api)
	if err != nil {
		panic(err)
	}
	return &Compressor{perm: perm}
}

// Compress returns the Merkle 2-to-1 one-way compression of (left, right):
//
//	perm([left, right])[1] + right
//
// (feed-forward), a SINGLE permutation. Byte-identical to host
// core/poseidon.Compress (M2-revision §4) — the circuit folds the same Merkle
// root the host SMT built.
func (c *Compressor) Compress(left, right frontend.Variable) frontend.Variable {
	return c.perm.Compress(left, right)
}

// Compress is the one-off form of the Merkle 2-to-1 compression: it builds a
// width-2 permutation internally. Prefer NewCompressor when compressing many
// pairs (e.g. a Merkle path) to avoid rebuilding the parameters per level.
func Compress(api frontend.API, left, right frontend.Variable) frontend.Variable {
	return NewCompressor(api).Compress(left, right)
}
