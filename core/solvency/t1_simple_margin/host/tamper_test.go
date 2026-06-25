package host

import (
	"math/big"
	"testing"

	corecircuit "github.com/BetweenBits-org/zk-pos-ext/core/circuit"
	t1circuit "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/circuit"
	t1spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/spec"
	"github.com/BetweenBits-org/zk-pos-ext/core/tree"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	"github.com/consensys/gnark/constraint/solver"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
)

// TestT1FullBatchTamperRejection is the M6 audit full-batch soundness
// gate (docs/M6_AUDIT.md §4): it closes the M3 §6 leftover by proving
// that tampered *whole* witnesses are rejected by the solver — not just
// the isolated mini-circuits in core/circuit/cmp_test.go.
//
// Coverage map (docs/M6_AUDIT.md §4 taxonomy):
//
//   - valid baseline ............. the honest batch MUST solve (guard)
//   - P1 insolvency (≤) .......... isolated: only the account-level
//     AssertLessOrEqual(totalUserDebt, totalUserEquity) trips
//   - P2 asset ordering (strict <) non-increasing AssetIndex rejected
//   - commitment binding ......... wrong public BatchCommitment rejected
//   - account-root binding ....... tampered AfterAccountTreeRoot rejected
//
// The fixture uses ccs.Solve (not Setup+Prove): the solver reports
// constraint satisfiability directly and far faster. Heavy under
// -short (compile of the full t1 r1cs), so skipped there — same policy
// as TestT1ProverEndToEnd.
func TestT1FullBatchTamperRejection(t *testing.T) {
	if testing.Short() {
		t.Skip("full-batch compile+solve is heavy under -short")
	}

	const (
		capacity        = 5
		userAssetCounts = 5
		usersPerBatch   = 10
	)
	tiers := []int{userAssetCounts}

	// Register the engine's integer-division hint so the solver resolves
	// it (the prove path performs the same registration).
	solver.RegisterHint(corecircuit.IntegerDivision)

	// Compile the circuit shape ONCE; every case solves the same
	// constraint system against a different assignment.
	shape := t1circuit.NewBatchCreateUserCircuit(userAssetCounts, capacity, usersPerBatch)
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, shape, frontend.IgnoreUnconstrainedInputs())
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	// solves reports nil iff every constraint is satisfied (⟺ a valid
	// proof would exist for this assignment).
	solves := func(cw *t1circuit.BatchCreateUserCircuit) error {
		w, werr := frontend.NewWitness(cw, ecc.BN254.ScalarField())
		if werr != nil {
			t.Fatalf("NewWitness: %v", werr)
		}
		_, serr := ccs.Solve(w)
		return serr
	}

	// --- valid baseline: the honest batch MUST solve. This also proves
	//     the tamper cases below differ from valid in exactly one place. ---
	if err := solves(buildT1CircuitWitness(t, validT1Accounts(), t1CexAssets(), tiers, usersPerBatch)); err != nil {
		t.Fatalf("valid batch must solve, got: %v", err)
	}

	// --- P1 (≤ reformulation), ISOLATED. The insolvent account mirrors
	//     a proven-valid account exactly except for one bumped debt field,
	//     so every hash / root / CEX sum / asset order stays consistent;
	//     the ONLY constraint that flips is the account-level ≤ check. A
	//     reversed difference (debt-equity vs equity-debt) would have
	//     wrongly accepted this — so rejection also re-confirms direction.
	//
	//     totalUserEquity = 1.01e14 (Σ equity×basePrice). debtQty×1e8:
	//       2.00e6 → debt 2.00e14 > equity → MUST reject
	//       1.01e6 → debt 1.01e14 == equity → MUST accept (≤ boundary)
	//     The accept case proves the insolvent batch is otherwise fully
	//     valid, so the reject is attributable to the ≤ check alone. ---
	t.Run("P1_insolvency_le", func(t *testing.T) {
		if err := solves(buildT1CircuitWitness(t, t1AccountsWithAsset2Debt(2000000), t1CexAssets(), tiers, usersPerBatch)); err == nil {
			t.Error("insolvent batch (totalUserDebt > totalUserEquity) must be rejected by the ≤ reformulation")
		}
	})
	t.Run("P1_solvency_boundary_accept", func(t *testing.T) {
		if err := solves(buildT1CircuitWitness(t, t1AccountsWithAsset2Debt(1010000), t1CexAssets(), tiers, usersPerBatch)); err != nil {
			t.Errorf("debt == equity must be accepted by the ≤ reformulation (isolation guard), got: %v", err)
		}
	})

	// --- P2 (strict < asset ordering): duplicate the first asset index
	//     into the second slot so the per-user strictly-increasing check
	//     (AssertLess) is violated. ---
	t.Run("P2_asset_order_strict_less", func(t *testing.T) {
		cw := buildT1CircuitWitness(t, validT1Accounts(), t1CexAssets(), tiers, usersPerBatch)
		cw.CreateUserOps[0].Assets[1].AssetIndex = cw.CreateUserOps[0].Assets[0].AssetIndex
		if err := solves(cw); err == nil {
			t.Error("non-increasing AssetIndex must be rejected by the strict-< reformulation")
		}
	})

	// --- commitment binding: the public input must equal
	//     Poseidon2(beforeRoot, afterRoot, beforeCEX, afterCEX). ---
	t.Run("commitment_binding", func(t *testing.T) {
		cw := buildT1CircuitWitness(t, validT1Accounts(), t1CexAssets(), tiers, usersPerBatch)
		cw.BatchCommitment = new(big.Int).SetInt64(1)
		if err := solves(cw); err == nil {
			t.Error("wrong public BatchCommitment must be rejected")
		}
	})

	// --- account-root binding: the after-root is folded into the public
	//     commitment and chained across ops. ---
	t.Run("account_root_binding", func(t *testing.T) {
		cw := buildT1CircuitWitness(t, validT1Accounts(), t1CexAssets(), tiers, usersPerBatch)
		cw.AfterAccountTreeRoot = new(big.Int).SetInt64(1)
		if err := solves(cw); err == nil {
			t.Error("tampered AfterAccountTreeRoot must be rejected")
		}
	})
}

// buildT1CircuitWitness builds a full in-circuit assignment from the
// given accounts + CEX state through the REAL host buildBatch path (the
// same helper RunWitness uses per batch). Every hash, Merkle root and
// commitment is therefore computed honestly from the inputs — so any
// single tampered input (e.g. an insolvent account) is the only
// inconsistency the solver can see.
func buildT1CircuitWitness(
	t *testing.T,
	accounts []t1spec.AccountInfo,
	cexAssets []t1spec.CexAssetInfo,
	tiers []int,
	usersPerBatch int,
) *t1circuit.BatchCreateUserCircuit {
	t.Helper()

	_, accounts = PaddingAccounts(accounts, tiers[0], len(accounts), usersPerBatch)
	if len(accounts) != usersPerBatch {
		t.Fatalf("padding: got %d accounts, want %d", len(accounts), usersPerBatch)
	}

	accountTree, err := tree.NewAccountTree("memory", "")
	if err != nil {
		t.Fatalf("NewAccountTree: %v", err)
	}

	// buildBatch mutates cexAssets (running AfterCex accumulation) — copy.
	cexCopy := make([]t1spec.CexAssetInfo, len(cexAssets))
	copy(cexCopy, cexAssets)

	wit, err := buildBatch(accounts, cexCopy, accountTree, tiers, nil)
	if err != nil {
		t.Fatalf("buildBatch: %v", err)
	}
	cw, err := t1circuit.SetBatchCreateUserCircuitWitness(wit, tiers)
	if err != nil {
		t.Fatalf("SetBatchCreateUserCircuitWitness: %v", err)
	}
	return cw
}

// t1CexAssets mirrors TestT1ProverEndToEnd's CEX state: 3 real assets
// (btc/eth/usdt) + 2 reserved padding slots.
func t1CexAssets() []t1spec.CexAssetInfo {
	return []t1spec.CexAssetInfo{
		{TotalEquity: 100, TotalDebt: 0, BasePrice: 6500000000000, Symbol: "btc", Index: 0},
		{TotalEquity: 1000, TotalDebt: 0, BasePrice: 350000000000, Symbol: "eth", Index: 1},
		{TotalEquity: 100000, TotalDebt: 0, BasePrice: 100000000, Symbol: "usdt", Index: 2},
		{TotalEquity: 0, TotalDebt: 0, BasePrice: 0, Symbol: "reserved", Index: 3},
		{TotalEquity: 0, TotalDebt: 0, BasePrice: 0, Symbol: "reserved", Index: 4},
	}
}

// validT1Accounts is the honest 10-account batch (3 assets each, spot
// debt = 0), identical in shape to TestT1ProverEndToEnd. TotalEquity is
// the USD-scaled Σ equity×basePrice the account leaf binds.
func validT1Accounts() []t1spec.AccountInfo {
	scaled := new(big.Int)
	scaled.Add(scaled, new(big.Int).Mul(big.NewInt(10), big.NewInt(6500000000000)))
	scaled.Add(scaled, new(big.Int).Mul(big.NewInt(100), big.NewInt(350000000000)))
	scaled.Add(scaled, new(big.Int).Mul(big.NewInt(10000), big.NewInt(100000000)))

	patterns := []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99, 0xaa}
	accounts := make([]t1spec.AccountInfo, len(patterns))
	for i, p := range patterns {
		raw := make([]byte, 32)
		for k := range raw {
			raw[k] = p
		}
		canonical := new(fr.Element).SetBytes(raw).Marshal()
		accounts[i] = t1spec.AccountInfo{
			AccountIndex: uint32(i),
			AccountID:    canonical,
			TotalEquity:  new(big.Int).Set(scaled),
			TotalDebt:    big.NewInt(0),
			Assets: []t1spec.AccountAsset{
				{Index: 0, Equity: 10, Debt: 0},
				{Index: 1, Equity: 100, Debt: 0},
				{Index: 2, Equity: 10000, Debt: 0},
			},
		}
	}
	return accounts
}

// t1AccountsWithAsset2Debt returns a single-account batch (the valid
// account[0]) with its usdt-slot (cex slot 2) debt set to debtQty and
// the matching USD-scaled TotalDebt the leaf binds. The account differs
// from a proven-valid account in exactly these two coupled fields, so
// the witness stays fully self-consistent and the account-level ≤
// solvency check is the only constraint sensitive to debtQty. Used to
// straddle the ≤ boundary (accept at debt==equity, reject above) and so
// isolate P1. PaddingAccounts fills the rest of the batch.
func t1AccountsWithAsset2Debt(debtQty uint64) []t1spec.AccountInfo {
	const usdtBP = 100000000 // cex slot 2 base price

	accounts := validT1Accounts()
	accounts[0].Assets[2].Debt = debtQty
	accounts[0].TotalDebt = new(big.Int).Mul(new(big.Int).SetUint64(debtQty), big.NewInt(usdtBP))
	return accounts[:1]
}
