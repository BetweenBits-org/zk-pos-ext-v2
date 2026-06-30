package kernel

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/kernel/poseidon"
)

// VerifyMerkleProof asserts that `node` is the leaf at the path
// described by `helper` inside the sparse Merkle tree rooted at
// `merkleRoot`. `helper` MUST be IndexToMerkleHelper(idx, depth).
// `proofSet` is the sibling at each level (len == tree depth).
//
// Universal across all pillars and solvency models.
func VerifyMerkleProof(api API, merkleRoot Variable, node Variable, proofSet, helper []Variable) {
	c := poseidon.NewCompressor(api)
	for i := 0; i < len(proofSet); i++ {
		api.AssertIsBoolean(helper[i])
		d1 := api.Select(helper[i], proofSet[i], node)
		d2 := api.Select(helper[i], node, proofSet[i])
		node = c.Compress(d1, d2)
	}
	api.AssertIsEqual(merkleRoot, node)
}

// UpdateMerkleProof returns the new tree root after replacing the
// leaf at the path described by `helper` with `node`. `helper` MUST
// be IndexToMerkleHelper(idx, depth).
//
// Universal across all pillars and solvency models.
func UpdateMerkleProof(api API, node Variable, proofSet, helper []Variable) (root Variable) {
	c := poseidon.NewCompressor(api)
	for i := 0; i < len(proofSet); i++ {
		api.AssertIsBoolean(helper[i])
		d1 := api.Select(helper[i], proofSet[i], node)
		d2 := api.Select(helper[i], node, proofSet[i])
		node = c.Compress(d1, d2)
	}
	return node
}

// IndexToMerkleHelper converts a leaf index into the boolean
// direction-bit vector consumed by VerifyMerkleProof / UpdateMerkleProof.
// `depth` is the tree depth (one direction bit per sibling level) —
// callers pass len(proofSet), e.g. len(AccountProof).
//
// Kernel-level: the depth comes from the caller so this helper carries
// no model/pillar-specific tree-size constant. (M9 S1 — core/kernel
// decoupled from core/spec; the PoL pillar resolves depth to
// corespec.AccountTreeDepth via its fixed-size AccountProof array.)
func IndexToMerkleHelper(api API, leafIndex Variable, depth int) []Variable {
	return api.ToBinary(leafIndex, depth)
}
