package host

import (
	"math/big"
	"testing"

	rcircuit "github.com/BetweenBits-org/zk-pos-ext/core/reserves/t1_simple_reserve/circuit"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
)

// TestPoAT1ProverEndToEnd is the host↔circuit end-to-end for poa.t1:
// build an attested cash reserve composition, prove the coverage
// statement (issuance ≤ Σ reserve) with a transition-shaped commitment,
// and verify it. It also confirms the host-computed AfterReserveRoot /
// BatchCommitment match the in-circuit recomputation (the AssertIsEqual
// constraints would fail at Prove otherwise), and that an over-issued
// witness (issuance > reserve) is rejected at Prove.
//
// Suppressed under -short — full Setup+Prove is heavy.
func TestPoAT1ProverEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("end-to-end Setup+Prove is heavy under -short")
	}

	const numPositions = 4

	// 4 attested cash custody positions; total reserve = 6,500,000.
	positions := []ReservePosition{
		{CustodianID: big.NewInt(1), Amount: 1_000_000, AttestationCommit: big.NewInt(0xa1)},
		{CustodianID: big.NewInt(2), Amount: 2_000_000, AttestationCommit: big.NewInt(0xa2)},
		{CustodianID: big.NewInt(3), Amount: 3_000_000, AttestationCommit: big.NewInt(0xa3)},
		{CustodianID: big.NewInt(4), Amount: 500_000, AttestationCommit: big.NewInt(0xa4)},
	}
	const totalReserve uint64 = 6_500_000
	const beforeIssuance uint64 = 0
	const afterIssuance uint64 = 6_000_000 // ≤ totalReserve → covered

	// Compile + Setup the circuit shape.
	shape := rcircuit.NewBatchReserveCircuit(numPositions)
	ccs, err := frontend.Compile(
		ecc.BN254.ScalarField(), r1cs.NewBuilder, shape,
		frontend.IgnoreUnconstrainedInputs(),
	)
	if err != nil {
		t.Fatalf("frontend.Compile: %v", err)
	}
	t.Logf("compiled: NbConstraints=%d", ccs.GetNbConstraints())

	pk, vk, err := groth16.Setup(ccs)
	if err != nil {
		t.Fatalf("groth16.Setup: %v", err)
	}

	// --- accept path: coverage holds ---
	assignment, commit := BuildAssignment(positions, GenesisRoot(), beforeIssuance, afterIssuance)
	w, err := frontend.NewWitness(assignment, ecc.BN254.ScalarField())
	if err != nil {
		t.Fatalf("NewWitness: %v", err)
	}
	vw, err := frontend.NewWitness(NewVerifyAssignment(commit), ecc.BN254.ScalarField(), frontend.PublicOnly())
	if err != nil {
		t.Fatalf("NewWitness (public): %v", err)
	}

	proof, err := groth16.Prove(ccs, pk, w)
	if err != nil {
		t.Fatalf("groth16.Prove (valid coverage): %v", err)
	}
	if err := groth16.Verify(proof, vk, vw); err != nil {
		t.Fatalf("groth16.Verify (valid coverage): %v", err)
	}
	t.Log("accept: issuance ≤ Σ reserve, host root/commitment match circuit, verify pass")

	// --- reject path: over-issued (issuance > reserve) must fail at Prove ---
	badAssignment, _ := BuildAssignment(positions, GenesisRoot(), beforeIssuance, totalReserve+1)
	bw, err := frontend.NewWitness(badAssignment, ecc.BN254.ScalarField())
	if err != nil {
		t.Fatalf("NewWitness (over-issued): %v", err)
	}
	if _, err := groth16.Prove(ccs, pk, bw); err == nil {
		t.Fatal("expected groth16.Prove to FAIL for over-issued reserve (issuance > Σ reserve), got nil")
	}
	t.Log("reject: issuance > Σ reserve rejected at Prove (coverage constraint unsatisfied)")
}
