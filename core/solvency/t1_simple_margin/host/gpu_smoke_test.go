//go:build icicle

package host

import (
	"bytes"
	"math/big"
	"os"
	"strconv"
	"testing"
	"time"

	corecircuit "github.com/BetweenBits-org/zk-pos-ext/core/circuit"
	corehost "github.com/BetweenBits-org/zk-pos-ext/core/host"
	t1circuit "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/circuit"
	t1spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/spec"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/constraint/solver"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
)

// TestT1GPUProveSmoke validates the M4 GPU seam END TO END on real CUDA
// hardware (docs/M4_GPU.md part B). It is built ONLY with `-tags icicle`,
// so it never runs in the default CPU build / CI — run it on a GPU box:
//
//	CGO_ENABLED=1 LD_LIBRARY_PATH=/usr/local/lib:/usr/local/cuda-12.8/lib64 \
//	  ICICLE_BACKEND_INSTALL_DIR=/usr/local/lib/backend \
//	  go test -tags icicle -run TestT1GPUProveSmoke -v \
//	  ./core/solvency/t1_simple_margin/host/
//
// It mirrors the production prover flow exactly:
//
//	standard groth16.Setup (= keygen) → serialize raw .pk bytes →
//	corehost.NewProvingKey + UnsafeReadFrom (= prover load, ICICLE pk) →
//	corehost.Prove (GPU) → groth16.Verify.
//
// A passing run proves the rewired seam (1) compiles against
// icicle-gnark v3.2.2 and (2) produces a GPU proof that verifies — the
// two things that cannot be checked on a CUDA-less dev box.
func TestT1GPUProveSmoke(t *testing.T) {
	const (
		capacity        = 5
		userAssetCounts = 5
		usersPerBatch   = 10
	)
	tiers := []int{userAssetCounts}

	solver.RegisterHint(corecircuit.IntegerDivision)

	// Compile + standard Setup — the keygen path. keygen always uses the
	// standard backend; only the prover's load + Prove differ on GPU.
	shape := t1circuit.NewBatchCreateUserCircuit(userAssetCounts, capacity, usersPerBatch)
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, shape, frontend.IgnoreUnconstrainedInputs())
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	pk, vk, err := groth16.Setup(ccs)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}

	// Round-trip the proving key through raw serialization into the
	// ICICLE key VIA THE SEAM — exactly what cmd/prover does at load
	// time (pkg/prover/load.go: corehost.NewProvingKey + UnsafeReadFrom).
	var buf bytes.Buffer
	if _, err := pk.WriteRawTo(&buf); err != nil {
		t.Fatalf("pk WriteRawTo: %v", err)
	}
	gpuPK := corehost.NewProvingKey(ecc.BN254)
	if _, err := gpuPK.UnsafeReadFrom(&buf); err != nil {
		t.Fatalf("gpu pk UnsafeReadFrom: %v", err)
	}

	// Build a valid full-batch witness via the shared helper (tamper_test.go).
	cw := buildT1CircuitWitness(t, validT1Accounts(), t1CexAssets(), tiers, usersPerBatch)
	w, err := frontend.NewWitness(cw, ecc.BN254.ScalarField())
	if err != nil {
		t.Fatalf("witness: %v", err)
	}
	pubW, err := frontend.NewWitness(cw, ecc.BN254.ScalarField(), frontend.PublicOnly())
	if err != nil {
		t.Fatalf("public witness: %v", err)
	}

	// GPU prove via the seam (corehost.Prove → icicle backend, MSM/NTT on GPU).
	start := time.Now()
	proof, err := corehost.Prove(ccs, gpuPK, w)
	if err != nil {
		t.Fatalf("corehost.Prove (GPU): %v", err)
	}
	t.Logf("GPU prove took %s", time.Since(start))

	if err := groth16.Verify(proof, vk, pubW); err != nil {
		t.Fatalf("verify: %v", err)
	}
	t.Log("GPU proof verified")
}

// TestT1GPUProveScale measures CPU vs GPU prove time at a large shape to
// confirm the v2 stack reproduces the R13 crossover/speedup (docs/M4_GPU.md
// part B; R13 baseline = 2.65× overall @ 4.4M on L4). Skipped unless
// ZKPOR_GPU_SCALE_USERS is set, e.g. (cap50 / 50 assets / 200 users ≈ 4.4M):
//
//	ZKPOR_GPU_SCALE_USERS=200 ZKPOR_GPU_SCALE_CAP=50 \
//	  go test -tags icicle -run TestT1GPUProveScale -v -timeout 30m \
//	  ./core/solvency/t1_simple_margin/host/
func TestT1GPUProveScale(t *testing.T) {
	usersEnv := os.Getenv("ZKPOR_GPU_SCALE_USERS")
	if usersEnv == "" {
		t.Skip("set ZKPOR_GPU_SCALE_USERS to run the GPU-vs-CPU scale benchmark")
	}
	users, err := strconv.Atoi(usersEnv)
	if err != nil {
		t.Fatalf("ZKPOR_GPU_SCALE_USERS: %v", err)
	}
	capacity := 50
	if c := os.Getenv("ZKPOR_GPU_SCALE_CAP"); c != "" {
		if capacity, err = strconv.Atoi(c); err != nil {
			t.Fatalf("ZKPOR_GPU_SCALE_CAP: %v", err)
		}
	}
	assets := capacity // each user holds all CEX slots
	tiers := []int{assets}

	solver.RegisterHint(corecircuit.IntegerDivision)

	shape := t1circuit.NewBatchCreateUserCircuit(uint32(assets), uint32(capacity), uint32(users))
	compileStart := time.Now()
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, shape, frontend.IgnoreUnconstrainedInputs())
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	t.Logf("shape cap=%d assets=%d users=%d → constraints=%d (compile %s)",
		capacity, assets, users, ccs.GetNbConstraints(), time.Since(compileStart))

	setupStart := time.Now()
	pk, vk, err := groth16.Setup(ccs)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	t.Logf("groth16.Setup %s", time.Since(setupStart))

	cw := buildT1CircuitWitness(t, genT1Accounts(users, assets), genT1CexAssets(capacity), tiers, users)
	w, err := frontend.NewWitness(cw, ecc.BN254.ScalarField())
	if err != nil {
		t.Fatalf("witness: %v", err)
	}
	pubW, err := frontend.NewWitness(cw, ecc.BN254.ScalarField(), frontend.PublicOnly())
	if err != nil {
		t.Fatalf("public witness: %v", err)
	}

	// Witness-solve phase, measured standalone. groth16.Prove internally
	// solves (r1cs.Solve) then does the proof compute (FFT/NTT + MSM); the
	// solve is CPU-only and identical for both backends. So the GPU-relevant
	// PROVER PHASE = Prove_total − solve (comparable to R13's "prover phase
	// (MSM/NTT)" split, e.g. 5.18× @ 4.4M on L4). The overall speedup is
	// diluted by this CPU solve, so prover-phase is the meaningful metric.
	solveStart := time.Now()
	if _, err := ccs.Solve(w); err != nil {
		t.Fatalf("solve: %v", err)
	}
	solveDur := time.Since(solveStart)

	// prove twice per backend → report the WARM (2nd) run. The first run
	// pays one-time costs (GPU: warmUpDevice + pk device-pointer setup + NTT
	// domain init; CPU: domain/JIT warmup). A long-lived prover pod proves
	// many batches warm, so the steady-state (warm) number is the COGS-
	// relevant one and the fair match to R13's warm-service prover phase.
	prove := func(name string, fn func() (groth16.Proof, error)) (cold, warm time.Duration) {
		t0 := time.Now()
		p1, err := fn()
		cold = time.Since(t0)
		if err != nil {
			t.Fatalf("%s prove (cold): %v", name, err)
		}
		if err := groth16.Verify(p1, vk, pubW); err != nil {
			t.Fatalf("%s verify (cold): %v", name, err)
		}
		t1 := time.Now()
		p2, err := fn()
		warm = time.Since(t1)
		if err != nil {
			t.Fatalf("%s prove (warm): %v", name, err)
		}
		if err := groth16.Verify(p2, vk, pubW); err != nil {
			t.Fatalf("%s verify (warm): %v", name, err)
		}
		return cold, warm
	}

	// CPU prove (standard backend).
	_, cpuWarm := prove("CPU", func() (groth16.Proof, error) { return groth16.Prove(ccs, pk, w) })

	// GPU prove via the seam (ICICLE pk loaded from the standard pk bytes).
	var buf bytes.Buffer
	if _, err := pk.WriteRawTo(&buf); err != nil {
		t.Fatalf("pk WriteRawTo: %v", err)
	}
	gpuPK := corehost.NewProvingKey(ecc.BN254)
	if _, err := gpuPK.UnsafeReadFrom(&buf); err != nil {
		t.Fatalf("gpu pk UnsafeReadFrom: %v", err)
	}
	gpuCold, gpuWarm := prove("GPU", func() (groth16.Proof, error) { return corehost.Prove(ccs, gpuPK, w) })

	cpuPhase := cpuWarm - solveDur
	gpuPhase := gpuWarm - solveDur
	t.Logf("RESULT constraints=%d solve(CPU)=%s", ccs.GetNbConstraints(), solveDur)
	t.Logf("  CPU  warm total=%s prover-phase=%s", cpuWarm, cpuPhase)
	t.Logf("  GPU  cold total=%s | warm total=%s prover-phase=%s", gpuCold, gpuWarm, gpuPhase)
	t.Logf("  SPEEDUP(warm)  overall=%.2fx  PROVER-PHASE=%.2fx  (R13 v1 L4: 2.65x overall / 5.18x phase @4.4M)",
		float64(cpuWarm)/float64(gpuWarm), float64(cpuPhase)/float64(gpuPhase))
}

// genT1Accounts builds `users` distinct solvent accounts, each holding
// `assetsPerUser` assets (indices 0..n-1, equity 10, no debt). USD-scaled
// TotalEquity = assetsPerUser×10×basePrice (basePrice 100, genT1CexAssets).
func genT1Accounts(users, assetsPerUser int) []t1spec.AccountInfo {
	const bp = 100
	out := make([]t1spec.AccountInfo, users)
	for i := range out {
		assets := make([]t1spec.AccountAsset, assetsPerUser)
		for j := range assets {
			assets[j] = t1spec.AccountAsset{Index: uint16(j), Equity: 10, Debt: 0}
		}
		out[i] = t1spec.AccountInfo{
			AccountIndex: uint32(i),
			AccountID:    new(fr.Element).SetUint64(uint64(i + 1)).Marshal(),
			TotalEquity:  big.NewInt(int64(assetsPerUser * 10 * bp)),
			TotalDebt:    big.NewInt(0),
			Assets:       assets,
		}
	}
	return out
}

// genT1CexAssets builds `capacity` CEX slots with uniform basePrice 100.
func genT1CexAssets(capacity int) []t1spec.CexAssetInfo {
	out := make([]t1spec.CexAssetInfo, capacity)
	for i := range out {
		out[i] = t1spec.CexAssetInfo{BasePrice: 100, Index: uint32(i), Symbol: "a"}
	}
	return out
}
