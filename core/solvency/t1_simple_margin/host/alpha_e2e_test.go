package host

import (
	"math/big"
	"strings"
	"testing"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	corecircuit "github.com/BetweenBits-org/zk-pos-ext/core/circuit"
	"github.com/BetweenBits-org/zk-pos-ext/core/snapshot/alphasidecar"
	t1circuit "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/circuit"
	t1spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/BetweenBits-org/zk-pos-ext/core/tree"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/constraint/solver"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
)

// demoLimitModule is a self-contained T1 alpha module that constrains its
// OWN public input (own.Public[0] == 42) and ignores the base view — the
// snapshot-scope analogue of core/alpha's S3b probe, but exercised through
// the real witness builder + prover path. Its own input is sourced from the
// alpha sidecar (a snapshot-scope `limit` field), so this proves the whole
// M8 S3b-2b chain: sidecar → Project → BatchCreateUserWitness.Alpha →
// SetBatchCreateUserCircuitWitness → groth16.Prove/Verify.
type demoLimitModule struct{}

func (demoLimitModule) ID() corespec.ConstraintModuleID { return "demo.public_eq_42_v1" }
func (demoLimitModule) Shape() alpha.AlphaShape          { return alpha.AlphaShape{NbPublic: 1} }
func (demoLimitModule) Define(api frontend.API, own alpha.AlphaInputs, _ t1spec.ConstraintContext) error {
	api.AssertIsEqual(own.Public[0], 42)
	return nil
}

const demoAlphaManifest = `module_id,scope,field_name,field_type,required,description
demo.public_eq_42_v1,snapshot,limit,uint64,1,daily limit
`

// demoAlphaPlan builds a one-field snapshot-scope sidecar plan whose `limit`
// value is `value`, matching demoLimitModule.Shape().
func demoAlphaPlan(t *testing.T, value string) *alphasidecar.Plan {
	t.Helper()
	values := "module_id,scope,subject,field_name,value\n" +
		"demo.public_eq_42_v1,snapshot,snapshot,limit," + value + "\n"
	sc, err := alphasidecar.Parse(strings.NewReader(demoAlphaManifest), strings.NewReader(values))
	if err != nil {
		t.Fatalf("parse demo sidecar: %v", err)
	}
	return &alphasidecar.Plan{
		Sidecar:  sc,
		ModuleID: string(demoLimitModule{}.ID()),
		Shape:    demoLimitModule{}.Shape(),
	}
}

// TestT1AlphaModuleEndToEnd is the M8 S3b-2b end-to-end proof: a registered
// alpha module's own input flows from the sidecar all the way into a real
// groth16 proof. The circuit is compiled WITH the module (so the keygen
// template sizes Alpha and the module asserts own.Public[0]==42); the
// witness is built by the production buildBatch with an alpha plan, so the
// projected value (not a hand-set field) drives the proof.
//
//   - sidecar limit=42 → Prove + Verify pass (own input satisfies the module)
//   - sidecar limit=43 → r1cs.IsSolved fails (the module constraint bites)
//
// Note: AlphaInputs.Public is a circuit public input (M8 §4 param-as-public
// input), so the verify witness must also carry Alpha.Public — this test
// constructs it inline, which is what a module-aware verifier runner will do.
func TestT1AlphaModuleEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("end-to-end Setup+Prove is heavy under -short")
	}

	const (
		capacity        = 5
		userAssetCounts = 5
		usersPerBatch   = 10
	)
	field := ecc.BN254.ScalarField()
	tiers := []int{userAssetCounts}
	mod := demoLimitModule{}

	// cex_assets: 3 real + 2 reserved padding (same shape as the base e2e).
	cexAssets := []t1spec.CexAssetInfo{
		{TotalEquity: 100, TotalDebt: 0, BasePrice: 6500000000000, Symbol: "btc", Index: 0},
		{TotalEquity: 1000, TotalDebt: 0, BasePrice: 350000000000, Symbol: "eth", Index: 1},
		{TotalEquity: 100000, TotalDebt: 0, BasePrice: 100000000, Symbol: "usdt", Index: 2},
		{TotalEquity: 0, TotalDebt: 0, BasePrice: 0, Symbol: "reserved", Index: 3},
		{TotalEquity: 0, TotalDebt: 0, BasePrice: 0, Symbol: "reserved", Index: 4},
	}

	// USD-scaled per-user total (Σ equity × basePrice), bound by the leaf.
	scaled := new(big.Int)
	scaled.Add(scaled, new(big.Int).Mul(big.NewInt(10), big.NewInt(6500000000000)))
	scaled.Add(scaled, new(big.Int).Mul(big.NewInt(100), big.NewInt(350000000000)))
	scaled.Add(scaled, new(big.Int).Mul(big.NewInt(10000), big.NewInt(100000000)))

	buildAccounts := func() []t1spec.AccountInfo {
		patterns := []byte{0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99, 0xaa}
		accounts := make([]t1spec.AccountInfo, len(patterns))
		for i, p := range patterns {
			raw := make([]byte, 32)
			for k := range raw {
				raw[k] = p
			}
			accounts[i] = t1spec.AccountInfo{
				AccountIndex: uint32(i),
				AccountID:    new(fr.Element).SetBytes(raw).Marshal(),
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

	// buildRawWitness runs the production witness builder (buildBatch) with
	// the given alpha plan on a fresh tree + cex copy (buildBatch mutates
	// both), asserting the projection populated Alpha.
	buildRawWitness := func(plan *alphasidecar.Plan) *t1spec.BatchCreateUserWitness {
		accountTree, err := tree.NewAccountTree("memory", "")
		if err != nil {
			t.Fatalf("NewAccountTree: %v", err)
		}
		cexCopy := make([]t1spec.CexAssetInfo, len(cexAssets))
		copy(cexCopy, cexAssets)
		wit, err := buildBatch(buildAccounts(), cexCopy, accountTree, tiers, plan)
		if err != nil {
			t.Fatalf("buildBatch: %v", err)
		}
		if wit.Alpha.IsEmpty() {
			t.Fatal("buildBatch produced empty Alpha — projection did not run")
		}
		return wit
	}

	// toCircuit maps a raw witness into the in-circuit assignment.
	toCircuit := func(wit *t1spec.BatchCreateUserWitness) *t1circuit.BatchCreateUserCircuit {
		cw, err := t1circuit.SetBatchCreateUserCircuitWitness(wit, tiers)
		if err != nil {
			t.Fatalf("SetBatchCreateUserCircuitWitness: %v", err)
		}
		return cw
	}

	// Compile + Setup the circuit WITH the module composed on (mirrors keygen
	// NewCircuit: SetConstraintModule + size Alpha from the module's Shape).
	template := t1circuit.NewBatchCreateUserCircuit(userAssetCounts, capacity, usersPerBatch)
	template.SetConstraintModule(mod)
	template.Alpha = alpha.MakeInputs(mod.Shape(), usersPerBatch, capacity)
	r1csObj, err := frontend.Compile(field, r1cs.NewBuilder, template, frontend.IgnoreUnconstrainedInputs())
	if err != nil {
		t.Fatalf("frontend.Compile: %v", err)
	}
	t.Logf("compiled with module: NbConstraints=%d", r1csObj.GetNbConstraints())

	pk, vk, err := groth16.Setup(r1csObj)
	if err != nil {
		t.Fatalf("groth16.Setup: %v", err)
	}
	solver.RegisterHint(corecircuit.IntegerDivision)

	// GOOD: sidecar limit=42 → projected own.Public[0]=42 → Prove + Verify.
	goodWit := buildRawWitness(demoAlphaPlan(t, "42"))
	good := toCircuit(goodWit)
	gw, err := frontend.NewWitness(good, field)
	if err != nil {
		t.Fatalf("NewWitness(good): %v", err)
	}
	proof, err := groth16.Prove(r1csObj, pk, gw)
	if err != nil {
		t.Fatalf("groth16.Prove (limit=42 must satisfy the module): %v", err)
	}

	// Verify through the production verifier-runner path (A2): the verify
	// witness carries BOTH public inputs — BatchCommitment and the module's
	// Alpha.Public param (M8 §4) — supplied from the projected alpha values
	// (goodWit.Alpha is what a standalone verifier re-projects from the
	// sidecar). Without this the verify witness shape mismatches the .vk.
	vw, err := NewVerifyPublicWitness(goodWit.BatchCommitment, goodWit.Alpha)
	if err != nil {
		t.Fatalf("NewVerifyPublicWitness: %v", err)
	}
	if err := groth16.Verify(proof, vk, vw); err != nil {
		t.Fatalf("groth16.Verify: %v", err)
	}
	t.Log("limit=42: prove + verify (via NewVerifyPublicWitness with projected alpha) pass")

	// A1: the production prover path. DecodeAndProve runs the same
	// SetBatchCreateUserCircuitWitness + Prove and then SELF-verifies; with
	// a public-input module that self-verify needs Alpha.Public, which the
	// prover now supplies from the witness's projected Alpha. Without the A1
	// wiring this call fails at the internal groth16.Verify.
	encoded, err := EncodeBatchWitness(goodWit)
	if err != nil {
		t.Fatalf("EncodeBatchWitness: %v", err)
	}
	if _, err := DecodeAndProve(encoded, r1csObj, pk, vk, tiers, 0); err != nil {
		t.Fatalf("DecodeAndProve (prover self-verify must supply Alpha.Public): %v", err)
	}
	t.Log("limit=42: DecodeAndProve (prover self-verify with Alpha.Public) pass")

	// BAD: sidecar limit=43 → projected own.Public[0]=43 → module unsatisfied.
	bad := toCircuit(buildRawWitness(demoAlphaPlan(t, "43")))
	bw, err := frontend.NewWitness(bad, field)
	if err != nil {
		t.Fatalf("NewWitness(bad): %v", err)
	}
	if err := r1csObj.IsSolved(bw); err == nil {
		t.Error("limit=43 must violate the module constraint (own.Public[0]==42)")
	} else {
		t.Logf("limit=43: correctly rejected (%v)", err)
	}
}
