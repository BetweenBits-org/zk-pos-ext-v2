package circuit

import (
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"testing"
	"time"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	rspec "github.com/BetweenBits-org/zk-pos-ext/core/reserves/t2_static_haircut_reserve/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/constraint"
	cs_bn254 "github.com/consensys/gnark/constraint/bn254"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
)

// TestSetupSmoke compiles BatchReserveCircuit at a deliberately tiny shape
// (numPositions=4) and runs groth16.Setup. Purpose: surface IR-level
// defects and record the FIRST R1CS hash baseline for the poa.t2
// (t2_static_haircut_reserve) model. This is the deployment artifact a
// future regression test / audit would lock against — the reserve-side
// analog of the PoL t2_static_haircut_margin baseline, and the haircut
// enrichment of the poa.t1 baseline.
func TestSetupSmoke(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping setup smoke in -short mode")
	}

	const numPositions uint32 = 4

	c := NewBatchReserveCircuit(numPositions)

	startCompile := time.Now()
	r1csObj, err := frontend.Compile(
		ecc.BN254.ScalarField(),
		r1cs.NewBuilder,
		c,
		frontend.IgnoreUnconstrainedInputs(),
	)
	if err != nil {
		t.Fatalf("frontend.Compile: %v", err)
	}
	nbConstraints := r1csObj.GetNbConstraints()
	t.Logf("compile took %s, NbConstraints=%d", time.Since(startCompile), nbConstraints)
	if nbConstraints == 0 {
		t.Fatal("Compile produced 0 constraints — Define() likely didn't emit any AssertIsEqual")
	}

	// R1CS + coefficient hashes — poa.t2 baseline. No comparison target
	// yet; just log them (mirrors the PoL t2 / poa.t1 setup_test).
	r1csSlice := bn254R1Cs(t, r1csObj)
	t.Logf("R1CS sha256         = %s", hex.EncodeToString(hashR1Cs(r1csSlice)))
	t.Logf("coefficients sha256 = %s", hex.EncodeToString(hashCoefficients(r1csObj)))

	startSetup := time.Now()
	if _, _, err := groth16.Setup(r1csObj); err != nil {
		t.Fatalf("groth16.Setup: %v", err)
	}
	t.Logf("groth16.Setup took %s", time.Since(startSetup))
}

// TestSetupSmokeWithNoopModule sets a no-op ConstraintModule and verifies
// the resulting NbConstraints matches the no-module baseline — the
// alpha-layer zero-cost guard for poa.t2 (mirrors the PoL / poa.t1 guard).
func TestSetupSmokeWithNoopModule(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping setup smoke in -short mode")
	}

	const numPositions uint32 = 4

	cBaseline := NewBatchReserveCircuit(numPositions)
	csBaseline, err := frontend.Compile(
		ecc.BN254.ScalarField(), r1cs.NewBuilder, cBaseline,
		frontend.IgnoreUnconstrainedInputs(),
	)
	if err != nil {
		t.Fatalf("baseline Compile: %v", err)
	}
	baseline := csBaseline.GetNbConstraints()

	cNoop := NewBatchReserveCircuit(numPositions)
	cNoop.SetConstraintModule(noopModule{})
	csNoop, err := frontend.Compile(
		ecc.BN254.ScalarField(), r1cs.NewBuilder, cNoop,
		frontend.IgnoreUnconstrainedInputs(),
	)
	if err != nil {
		t.Fatalf("noop Compile: %v", err)
	}
	withNoop := csNoop.GetNbConstraints()

	if baseline != withNoop {
		t.Fatalf("NbConstraints drift with noop module: baseline=%d, withNoop=%d (must be equal)",
			baseline, withNoop)
	}
	t.Logf("noop module is zero-cost: NbConstraints=%d", baseline)
}

// noopModule is the in-package no-op ConstraintModule used to verify the
// alpha-layer hook is zero-cost.
type noopModule struct{}

func (noopModule) ID() corespec.ConstraintModuleID { return corespec.ConstraintModuleID("test.noop") }
func (noopModule) Define(api frontend.API, _ alpha.AlphaInputs, ctx rspec.ConstraintContext) error {
	_ = api
	_ = ctx
	return nil
}

// bn254R1Cs unwraps a compiled ConstraintSystem into its underlying bn254
// R1CS and returns the L·R == O constraint slice.
func bn254R1Cs(t *testing.T, cs constraint.ConstraintSystem) []constraint.R1C {
	t.Helper()
	r, ok := cs.(*cs_bn254.R1CS)
	if !ok {
		t.Fatalf("ConstraintSystem is not *bn254.R1CS (got %T)", cs)
	}
	return r.GetR1Cs()
}

// hashR1Cs is the canonical R1CS hash: each constraint contributes three
// length-prefixed term streams (L, R, O), each term writing its
// (CoeffID, WireID) pair. Identical bytes ⇔ identical A, B, C matrices.
func hashR1Cs(r1cs []constraint.R1C) []byte {
	h := sha256.New()
	writeUint64(h, uint64(len(r1cs)))
	for i := range r1cs {
		writeLinearExpr(h, r1cs[i].L)
		writeLinearExpr(h, r1cs[i].R)
		writeLinearExpr(h, r1cs[i].O)
	}
	return h.Sum(nil)
}

func writeLinearExpr(h hash.Hash, le constraint.LinearExpression) {
	writeUint64(h, uint64(len(le)))
	for _, t := range le {
		writeUint64(h, uint64(t.CID))
		writeUint64(h, uint64(t.VID))
	}
}

func hashCoefficients(cs constraint.ConstraintSystem) []byte {
	h := sha256.New()
	nCoeff := cs.GetNbCoefficients()
	writeUint64(h, uint64(nCoeff))
	for i := 0; i < nCoeff; i++ {
		el := cs.GetCoefficient(i)
		b := el.Bytes()
		writeUint64(h, uint64(len(b)))
		h.Write(b[:])
	}
	return h.Sum(nil)
}

func writeUint64(h hash.Hash, v uint64) {
	var b [8]byte
	for i := 0; i < 8; i++ {
		b[i] = byte(v >> (8 * (7 - i)))
	}
	h.Write(b[:])
}
