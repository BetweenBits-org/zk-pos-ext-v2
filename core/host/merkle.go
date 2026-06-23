// Package host contains off-circuit (native) helpers used by zkpor
// services to compute hashes and verify proofs without going through
// gnark's frontend. Helpers in this package are universal across
// solvency models. Model-specific off-circuit helpers (e.g. t4_tiered_haircut_margin_3pool
// commitment packing) live under each model's sibling host subpackage
// such as core/solvency/t4_tiered_haircut_margin_3pool/host.
package host

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/poseidon"
	"github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
)

// VerifyMerkleProof traverses the sibling chain in proof from the leaf
// node up to the implied root and reports whether it matches root.
// accountIndex is the leaf's path expressed LSB-first: bit i selects
// the sibling at level i, where 0 means the node is the left child and
// 1 the right.
//
// proof MUST have length spec.AccountTreeDepth — a shorter or longer
// proof returns false without hashing. Internal 2-to-1 nodes use the
// Poseidon2 width-2 Compress (one permutation per level), matching the
// in-circuit Compressor and the account SMT (core/tree).
//
// Universal across solvency models — the sparse Merkle tree shape is
// part of the engine standard (spec.AccountTreeDepth) and Poseidon over
// BN254 is the engine's only host hasher.
func VerifyMerkleProof(root []byte, accountIndex uint32, proof [][]byte, node []byte) bool {
	if len(proof) != spec.AccountTreeDepth {
		return false
	}
	for i := range spec.AccountTreeDepth {
		var left, right fr.Element
		if accountIndex&(1<<i) == 0 {
			left.SetBytes(node)
			right.SetBytes(proof[i])
		} else {
			left.SetBytes(proof[i])
			right.SetBytes(node)
		}
		h := poseidon.Compress(&left, &right).Bytes()
		node = h[:]
	}
	return string(node) == string(root)
}
