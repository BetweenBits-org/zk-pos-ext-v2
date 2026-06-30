package circuit

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	"github.com/BetweenBits-org/zk-pos-ext/core/kernel"
	"github.com/BetweenBits-org/zk-pos-ext/core/kernel/poseidon"
	rspec "github.com/BetweenBits-org/zk-pos-ext/core/reserves/t1_simple_reserve/spec"
	"github.com/consensys/gnark/std/rangecheck"
)

const (
	// positionAmountBits bounds a single custody position's cash amount.
	positionAmountBits = 64
	// valueBits bounds the aggregate reserve total and the issuance for
	// the coverage comparison (Σ of position amounts + headroom). Mirrors
	// the PoL scaled-total width.
	valueBits = 128
)

// BatchReserveCircuit is the gnark Circuit type for the t1_simple_reserve
// PoA model (poa.t1). It proves, for one epoch, that the attested cash
// reserve composition covers the circulating issuance.
//
// Public statement (transition-shaped, mirrors the PoL batch commitment —
// docs/M9_POA_PILLAR.md §10.3):
//
//	BatchCommitment == kernel.BatchCommitment(
//	    BeforeReserveRoot, AfterReserveRoot, BeforeIssuance, AfterIssuance)
//
// The single public input is BatchCommitment; the four constituents are
// secret witness bound by it. The before-values carry the previous
// epoch's after-values so a verifier chains epochs off-circuit
// (beforeRoot_{n+1} == afterRoot_n) for a gapless, tamper-evident reserve
// history. In-circuit delta validity (depth B) is deferred.
//
// module is the unexported alpha-layer ConstraintModule hook. gnark's
// frontend reflects only on exported, Variable-bearing fields, so this
// field is invisible to Compile and adds no in-circuit cost when nil or
// set to a noop module. Wire via SetConstraintModule before Compile.
type BatchReserveCircuit struct {
	BatchCommitment Variable `gnark:",public"`

	BeforeReserveRoot Variable
	AfterReserveRoot  Variable
	BeforeIssuance    Variable
	AfterIssuance     Variable

	// Positions is the after-state custody composition (cash positions).
	Positions []ReservePositionInfo

	// Alpha carries the alpha-layer module's own inputs (M8 S3b). Empty
	// (nil slices) on the no-extension path → zero witness, identity
	// unchanged. keygen sizes it from the module's Shape().
	Alpha alpha.AlphaInputs

	module rspec.ConstraintModule
}

// SetConstraintModule wires the alpha-layer ConstraintModule hook invoked
// at the end of Define after every base constraint has been emitted.
// Setting nil (the default) reverts to the no-hook shape.
//
// Composing a non-nil module forks the trusted setup: the resulting
// .pk/.vk pair is unique to the (t1_simple_reserve, module) pair.
func (c *BatchReserveCircuit) SetConstraintModule(m rspec.ConstraintModule) { c.module = m }

// NewBatchReserveCircuit allocates a zero-valued circuit instance sized
// for numPositions custody positions. Used during trusted setup and as
// the witness template at proving time.
func NewBatchReserveCircuit(numPositions uint32) *BatchReserveCircuit {
	return &BatchReserveCircuit{
		Positions: make([]ReservePositionInfo, numPositions),
	}
}

// NewVerifyBatchReserveCircuit returns a circuit instance with only the
// public BatchCommitment populated — used on the verifier side to check a
// serialized proof. alphaVals carries the module's public alpha params;
// empty on the no-extension path → zero AlphaInputs.
func NewVerifyBatchReserveCircuit(commitment []byte, alphaVals alpha.Values) *BatchReserveCircuit {
	return &BatchReserveCircuit{
		BatchCommitment: commitment,
		Alpha:           alphaVals.Assign(),
	}
}

// Define emits the t1_simple_reserve constraint set:
//
//  1. Per position: leaf = Poseidon(CustodianID, Amount, AttestationCommit);
//     Amount range-checked.
//  2. AfterReserveRoot == balanced Merkle fold over the position leaves.
//  3. Coverage (base mandatory): AfterIssuance <= Σ Amount (after-state).
//  4. BatchCommitment == kernel.BatchCommitment(before/after roots + issuance).
//  5. ConstraintModule hook (if non-nil) fires last with the read-only
//     reserve view the base circuit produced.
func (c BatchReserveCircuit) Define(api API) error {
	r := rangecheck.New(api)

	// 1 + (Σ for 3). Build the module's read-only view alongside (Go-only,
	// no constraints) so the hook sees the same positions.
	leaves := make([]Variable, len(c.Positions))
	modulePositions := make([]rspec.CircuitReservePosition, len(c.Positions))
	var afterTotalReserve Variable = 0
	for i := range c.Positions {
		p := c.Positions[i]
		r.Check(p.Amount, positionAmountBits)
		leaves[i] = poseidon.Poseidon(api, p.CustodianID, p.Amount, p.AttestationCommit)
		afterTotalReserve = api.Add(afterTotalReserve, p.Amount)
		modulePositions[i] = rspec.CircuitReservePosition{
			CustodianID:       p.CustodianID,
			Amount:            p.Amount,
			AttestationCommit: p.AttestationCommit,
		}
	}

	// 2. reserve root = balanced Merkle fold (no per-position Merkle proof).
	api.AssertIsEqual(c.AfterReserveRoot, merkleRootFold(api, leaves))

	// 3. coverage: issuance <= total reserve. AssertLessOrEqual range-checks
	//    (total - issuance); range-check both operands first (precondition).
	r.Check(c.AfterIssuance, valueBits)
	r.Check(afterTotalReserve, valueBits)
	kernel.AssertLessOrEqual(api, r, c.AfterIssuance, afterTotalReserve, valueBits)

	// 4. transition-shaped public commitment (PoL-symmetric).
	actualBatchCommitment := kernel.BatchCommitment(
		api, c.BeforeReserveRoot, c.AfterReserveRoot, c.BeforeIssuance, c.AfterIssuance,
	)
	api.AssertIsEqual(c.BatchCommitment, actualBatchCommitment)

	// 5. alpha hook (nil/noop = zero-cost).
	if c.module != nil {
		ctx := rspec.ConstraintContext{
			Positions:    modulePositions,
			TotalReserve: afterTotalReserve,
			Issuance:     c.AfterIssuance,
			R:            r,
		}
		if err := c.module.Define(api, c.Alpha, ctx); err != nil {
			return err
		}
	}
	return nil
}

// merkleRootFold builds a balanced binary Merkle root over the position
// leaves, padding to the next power of two with the in-circuit empty leaf
// (Poseidon(0,0,0)). poa.t1's positions are few and fully in-circuit, so
// this replaces per-position Merkle-proof verification (M9 §10.3) while
// still yielding a genuine reserve Merkle root for off-circuit selective
// disclosure / on-chain anchoring against the same root.
func merkleRootFold(api API, leaves []Variable) Variable {
	empty := func() Variable { return poseidon.Poseidon(api, 0, 0, 0) }
	if len(leaves) == 0 {
		return empty()
	}
	n := 1
	for n < len(leaves) {
		n <<= 1
	}
	level := make([]Variable, n)
	copy(level, leaves)
	for i := len(leaves); i < n; i++ {
		level[i] = empty()
	}
	comp := poseidon.NewCompressor(api)
	for len(level) > 1 {
		next := make([]Variable, len(level)/2)
		for i := range next {
			next[i] = comp.Compress(level[2*i], level[2*i+1])
		}
		level = next
	}
	return level[0]
}
