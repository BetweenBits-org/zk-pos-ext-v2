package host

import (
	"math/big"
	"testing"

	corecircuit "github.com/BetweenBits-org/zk-pos-ext/core/circuit"
	t3circuit "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/circuit"
	t3spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/spec"
	"github.com/BetweenBits-org/zk-pos-ext/core/tree"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	"github.com/consensys/gnark/constraint/solver"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
)

// TestT3FullBatchTamperRejection is the M6 audit full-batch gate for the
// P3 sentinel-tier reformulation (docs/M6_AUDIT.md §4) — the one
// comparison pattern t1 cannot exercise (t1 has no collateral tiers).
// It closes the M3 §6 leftover for P3 in a full-batch context.
//
// Coverage:
//
//   - valid baseline ......... the honest collateralised batch MUST solve
//   - P3 sentinel ............ over-claiming a higher collateral tier
//     (CollateralIndex bumped) is rejected: the tier's lower bound then
//     exceeds the user's collateral value, so collDiff < 0 wraps and the
//     r.Check(collDiff, 128) sentinel fails (docs/M3_REFORMULATION.md §2-P3)
//   - P1 insolvency .......... totalUserDebt > haircut(collateral) is
//     rejected by the t3 account-level ≤ reformulation (a different ≤ site
//     than t1's: debt ≤ tiered-haircut collateral)
//
// The tier curve is configured as a pass-through (Ratio = 100, single
// tier band) so the in-circuit haircut equals the raw collateral value —
// this lets the test set account.TotalCollateral exactly (Σ collateral ×
// basePrice) and keep the leaf hash self-consistent. PrecomputedValue is
// re-derived in-circuit (generateRapidArithmeticForCollateral), so the
// witness need not supply it. Heavy under -short; skipped there.
func TestT3FullBatchTamperRejection(t *testing.T) {
	if testing.Short() {
		t.Skip("full-batch compile+solve is heavy under -short")
	}

	const (
		capacity        = 3
		userAssetCounts = 3
		usersPerBatch   = 4
	)
	tiers := []int{userAssetCounts}

	solver.RegisterHint(corecircuit.IntegerDivision)

	shape := t3circuit.NewBatchCreateUserCircuit(userAssetCounts, capacity, usersPerBatch)
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, shape, frontend.IgnoreUnconstrainedInputs())
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	solves := func(cw *t3circuit.BatchCreateUserCircuit) error {
		w, werr := frontend.NewWitness(cw, ecc.BN254.ScalarField())
		if werr != nil {
			t.Fatalf("NewWitness: %v", werr)
		}
		_, serr := ccs.Solve(w)
		return serr
	}

	// --- valid baseline: the honest collateralised batch MUST solve. ---
	if err := solves(buildT3CircuitWitness(t, validT3Accounts(), t3CexAssets(), tiers, usersPerBatch)); err != nil {
		t.Fatalf("valid t3 batch must solve, got: %v", err)
	}

	// --- P3 sentinel: claim a higher collateral tier than the user's
	//     collateral value supports. The sentinel demands
	//     collateralValue ≥ tier_lower_bound; the bumped index points at a
	//     band whose lower bound (2^118) far exceeds collateralValue, so
	//     collDiff underflows and the rangecheck rejects. A valid index is
	//     0 (single pass-through band). ---
	t.Run("P3_sentinel_over_tier", func(t *testing.T) {
		cw := buildT3CircuitWitness(t, validT3Accounts(), t3CexAssets(), tiers, usersPerBatch)
		cw.CreateUserOps[0].Assets[0].CollateralIndex = uint32(1)
		if err := solves(cw); err == nil {
			t.Error("over-claimed collateral tier must be rejected by the sentinel reformulation (collDiff < 0)")
		}
	})

	// --- P1 (t3 account-level ≤): debt exceeds the haircut collateral. ---
	t.Run("P1_insolvency_debt_gt_haircut", func(t *testing.T) {
		if err := solves(buildT3CircuitWitness(t, insolventT3Accounts(), t3CexAssets(), tiers, usersPerBatch)); err == nil {
			t.Error("totalUserDebt > haircut(collateral) must be rejected by the ≤ reformulation")
		}
	})
}

// buildT3CircuitWitness builds a full in-circuit assignment from the
// given accounts + CEX state through the real host buildBatch path, so
// every hash / root / commitment / tier index is computed honestly.
func buildT3CircuitWitness(
	t *testing.T,
	accounts []t3spec.AccountInfo,
	cexAssets []t3spec.CexAssetInfo,
	tiers []int,
	usersPerBatch int,
) *t3circuit.BatchCreateUserCircuit {
	t.Helper()

	_, accounts = PaddingAccounts(accounts, tiers[0], len(accounts), usersPerBatch)
	if len(accounts) != usersPerBatch {
		t.Fatalf("padding: got %d accounts, want %d", len(accounts), usersPerBatch)
	}

	accountTree, err := tree.NewAccountTree("memory", "")
	if err != nil {
		t.Fatalf("NewAccountTree: %v", err)
	}

	// buildBatch mutates the CEX slice (AfterCex accumulation) — copy.
	cexCopy := make([]t3spec.CexAssetInfo, len(cexAssets))
	copy(cexCopy, cexAssets)

	wit, err := buildBatch(accounts, cexCopy, accountTree, tiers, nil)
	if err != nil {
		t.Fatalf("buildBatch: %v", err)
	}
	cw, err := t3circuit.SetBatchCreateUserCircuitWitness(wit, tiers)
	if err != nil {
		t.Fatalf("SetBatchCreateUserCircuitWitness: %v", err)
	}
	return cw
}

// t3CexAssets returns 3 CEX slots, each with a single pass-through
// haircut band (Ratio = 100), so haircut(collateral) == collateral
// value. BasePrice is uniform (100) to keep the arithmetic legible.
func t3CexAssets() []t3spec.CexAssetInfo {
	mk := func(idx uint32) t3spec.CexAssetInfo {
		return t3spec.CexAssetInfo{
			TotalEquity:      0,
			TotalDebt:        0,
			BasePrice:        100,
			Collateral:       0,
			Symbol:           "a",
			Index:            idx,
			CollateralRatios: passthroughRatios(),
		}
	}
	return []t3spec.CexAssetInfo{mk(0), mk(1), mk(2)}
}

// passthroughRatios is reservedTierRatios with Ratio set to 100 — a
// well-formed TierCount-length curve (monotonic 2^118 boundaries, ratio
// ≤ 100) under which the piecewise-linear haircut returns the full
// collateral value.
func passthroughRatios() []t3spec.TierRatio {
	r := reservedTierRatios()
	for i := range r {
		r[i].Ratio = 100
	}
	return r
}

// validT3Accounts is a single solvent account holding 3 assets, each
// with collateral ≤ equity (per-asset sanity) and debt ≤ collateral
// (account-level solvency under pass-through haircut). Total* are the
// USD-scaled sums the account leaf binds.
func validT3Accounts() []t3spec.AccountInfo {
	const bp = 100

	raw := make([]byte, 32)
	for k := range raw {
		raw[k] = 0x11
	}
	canonical := new(fr.Element).SetBytes(raw).Marshal()

	return []t3spec.AccountInfo{{
		AccountIndex:    0,
		AccountID:       canonical,
		TotalEquity:     big.NewInt((100 + 100 + 100) * bp), // 30000
		TotalDebt:       big.NewInt((10 + 10 + 10) * bp),    // 3000
		TotalCollateral: big.NewInt((50 + 50 + 50) * bp),    // 15000 (pass-through)
		Assets: []t3spec.AccountAsset{
			{Index: 0, Equity: 100, Debt: 10, Collateral: 50},
			{Index: 1, Equity: 100, Debt: 10, Collateral: 50},
			{Index: 2, Equity: 100, Debt: 10, Collateral: 50},
		},
	}}
}

// insolventT3Accounts is the valid account with asset-0 debt bumped so
// totalUserDebt (22000) strictly exceeds the haircut collateral (15000).
// Collateral / equity are unchanged, so per-asset sanity and the leaf's
// TotalCollateral stay consistent and the only violated constraint is
// the account-level debt ≤ haircut check.
func insolventT3Accounts() []t3spec.AccountInfo {
	const bp = 100

	accounts := validT3Accounts()
	accounts[0].Assets[0].Debt = 200
	accounts[0].TotalDebt = big.NewInt((200 + 10 + 10) * bp) // 22000 > 15000
	return accounts
}
