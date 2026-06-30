// Package host is the off-circuit side of the t1_simple_reserve PoA model
// (poa.t1): it builds the reserve Merkle root, the transition-shaped batch
// commitment, and the gnark witness assignment from a custody position set
// — using the host Poseidon (core/poseidon) that is byte-identical to the
// in-circuit hasher (core/kernel/poseidon), so the host-computed
// AfterReserveRoot / BatchCommitment match what the circuit recomputes.
//
// poa.t1 is cash-only (no haircut). See docs/M9_POA_PILLAR.md §10.
package host

import (
	"math/big"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	"github.com/BetweenBits-org/zk-pos-ext/core/poseidon"
	rcircuit "github.com/BetweenBits-org/zk-pos-ext/core/reserves/t1_simple_reserve/circuit"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
)

// ReservePosition is the host-side representation of one attested custody
// position backing the issuance (poa.t1, cash-only). CustodianID and
// AttestationCommit are field-element values (< bn254 modulus); Amount is
// the cash value in the deployment's reporting unit.
type ReservePosition struct {
	CustodianID       *big.Int
	Amount            uint64
	AttestationCommit *big.Int
}

// leaf computes the position leaf hash, matching the in-circuit
// poseidon.Poseidon(api, CustodianID, Amount, AttestationCommit).
func leaf(p ReservePosition) *fr.Element {
	var c, a, t fr.Element
	c.SetBigInt(p.CustodianID)
	a.SetUint64(p.Amount)
	t.SetBigInt(p.AttestationCommit)
	return poseidon.Poseidon(&c, &a, &t)
}

// emptyLeaf is Poseidon(0,0,0) — the in-circuit fold padding leaf.
func emptyLeaf() *fr.Element {
	var z fr.Element
	return poseidon.Poseidon(&z, &z, &z)
}

// ReserveRootFold reproduces the in-circuit balanced Merkle fold
// (merkleRootFold): pad leaves to the next power of two with emptyLeaf,
// then pairwise-Compress up to the root. poseidon.Compress is the host
// twin of the in-circuit poseidon.NewCompressor(api).Compress.
func ReserveRootFold(leaves []*fr.Element) *fr.Element {
	if len(leaves) == 0 {
		return emptyLeaf()
	}
	n := 1
	for n < len(leaves) {
		n <<= 1
	}
	level := make([]*fr.Element, n)
	copy(level, leaves)
	for i := len(leaves); i < n; i++ {
		level[i] = emptyLeaf()
	}
	for len(level) > 1 {
		next := make([]*fr.Element, len(level)/2)
		for i := range next {
			next[i] = poseidon.Compress(level[2*i], level[2*i+1])
		}
		level = next
	}
	return level[0]
}

// batchCommitment computes the transition-shaped public commitment,
// matching kernel.BatchCommitment(before, after, beforeIssuance, afterIssuance).
func batchCommitment(beforeRoot, afterRoot *fr.Element, beforeIssuance, afterIssuance uint64) *fr.Element {
	var bi, ai fr.Element
	bi.SetUint64(beforeIssuance)
	ai.SetUint64(afterIssuance)
	return poseidon.Poseidon(beforeRoot, afterRoot, &bi, &ai)
}

// BuildAssignment turns an attested after-state custody composition into a
// fully-assigned BatchReserveCircuit (the prover witness). beforeRoot /
// beforeIssuance carry the previous epoch's after-values for the
// off-circuit continuity chain. Returns the assignment and the public
// BatchCommitment bytes (for the verifier's public witness).
func BuildAssignment(
	positions []ReservePosition,
	beforeRoot *fr.Element,
	beforeIssuance, afterIssuance uint64,
) (*rcircuit.BatchReserveCircuit, []byte) {
	leaves := make([]*fr.Element, len(positions))
	for i, p := range positions {
		leaves[i] = leaf(p)
	}
	afterRoot := ReserveRootFold(leaves)
	commit := batchCommitment(beforeRoot, afterRoot, beforeIssuance, afterIssuance)
	commitBytes := commit.Marshal()

	c := rcircuit.NewBatchReserveCircuit(uint32(len(positions)))
	c.BatchCommitment = commitBytes
	c.BeforeReserveRoot = beforeRoot.Marshal()
	c.AfterReserveRoot = afterRoot.Marshal()
	c.BeforeIssuance = beforeIssuance
	c.AfterIssuance = afterIssuance
	for i, p := range positions {
		c.Positions[i] = rcircuit.ReservePositionInfo{
			CustodianID:       p.CustodianID,
			Amount:            p.Amount,
			AttestationCommit: p.AttestationCommit,
		}
	}
	return c, commitBytes
}

// NewVerifyAssignment returns the public-only verify circuit for a
// published BatchCommitment (poa.t1 has no module public inputs on the
// no-extension path → empty alpha.Values).
func NewVerifyAssignment(commitment []byte) *rcircuit.BatchReserveCircuit {
	return rcircuit.NewVerifyBatchReserveCircuit(commitment, alpha.Values{})
}

// GenesisRoot is the agreed initial before-root for the first epoch
// (empty composition).
func GenesisRoot() *fr.Element { return emptyLeaf() }
