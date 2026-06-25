package ceremony_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"

	"github.com/BetweenBits-org/zk-pos-ext/core/io/vfs/osvfs"
	"github.com/BetweenBits-org/zk-pos-ext/core/setupmeta"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/BetweenBits-org/zk-pos-ext/pkg/ceremony"
	"github.com/BetweenBits-org/zk-pos-ext/profile/declarative"
)

// tinyCircuit asserts A*B == C. Trivial circuit used to de-risk the MPC ceremony
// PLUMBING (init → contribute → seal → working keys) independently of the heavy
// solvency-model circuits.
type tinyCircuit struct {
	A, B frontend.Variable
	C    frontend.Variable `gnark:",public"`
}

func (c *tinyCircuit) Define(api frontend.API) error {
	api.AssertIsEqual(api.Mul(c.A, c.B), c.C)
	return nil
}

// TestCeremonyProducesWorkingKeys is the M7 de-risk gate: the in-process
// multi-party MPC rehearsal (gnark Powers-of-Tau Phase 1 + circuit Phase 2 with
// multiple simulated contributors) must yield a (pk, vk) pair that actually
// proves and verifies — and rejects a false statement. If this passes, the
// ceremony wrapper produces interchangeable Groth16 keys, so the same code path
// applied to the solvency-model circuits yields production-shaped keys.
func TestCeremonyProducesWorkingKeys(t *testing.T) {
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &tinyCircuit{})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	// Multiple contributors in BOTH phases — the multi-party path, not 1.
	pk, vk, err := ceremony.RehearseCCS(ccs, 3, 2, []byte("m7 de-risk beacon"))
	if err != nil {
		t.Fatalf("RehearseCCS: %v", err)
	}

	// A satisfying assignment (3 * 4 == 12) must prove and verify.
	good, err := frontend.NewWitness(&tinyCircuit{A: 3, B: 4, C: 12}, ecc.BN254.ScalarField())
	if err != nil {
		t.Fatalf("witness: %v", err)
	}
	proof, err := groth16.Prove(ccs, pk, good)
	if err != nil {
		t.Fatalf("prove with ceremony pk failed: %v", err)
	}
	pub, err := good.Public()
	if err != nil {
		t.Fatalf("public witness: %v", err)
	}
	if err := groth16.Verify(proof, vk, pub); err != nil {
		t.Fatalf("verify with ceremony vk failed: %v", err)
	}

	// Soundness sanity: the proof must NOT verify against a different public
	// input (C = 13). A vk that accepts this would be broken.
	badPub, err := frontend.NewWitness(&tinyCircuit{A: 3, B: 4, C: 13}, ecc.BN254.ScalarField(), frontend.PublicOnly())
	if err != nil {
		t.Fatalf("bad public witness: %v", err)
	}
	if err := groth16.Verify(proof, vk, badPub); err == nil {
		t.Fatal("ceremony vk verified a proof against the WRONG public input")
	}
}

// TestRunWritesTripletAndSidecar exercises the full profile-driven Run path —
// shape walk, injected CircuitBuilder port, artifact + provenance writing —
// without the heavy solvency-model circuit: a tiny circuit is injected, so the
// MPC compute is instant. It asserts the .pk/.vk/.r1cs triplet AND the
// .setup.json provenance sidecar are written with the expected ceremony-mode
// metadata.
func TestRunWritesTripletAndSidecar(t *testing.T) {
	t.Setenv("ZKPOR_BATCH_SHAPE_OVERRIDE", "5_10") // single small shape
	prof, err := declarative.Load(filepath.Join("..", "..", "profile", "t1_reference", "t1_reference.toml"))
	if err != nil {
		t.Fatalf("load profile: %v", err)
	}
	dir := t.TempDir()

	err = ceremony.Run(context.Background(), ceremony.Options{
		Profile: prof,
		Keys:    osvfs.KeyDirSink(dir),
		// Inject a tiny circuit so Run's wiring is exercised without the
		// expensive model circuit / Powers-of-Tau at production domain sizes.
		BuildCircuit: func(corespec.SolvencyModelID, corespec.BatchShape, int, string) (frontend.Circuit, error) {
			return &tinyCircuit{}, nil
		},
		NbPhase1: 1, NbPhase2: 1,
		Beacon:           "run-test-beacon",
		CapacityOverride: 5,
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	stem := "zkpor.t1_simple_margin.5_10"
	for _, ext := range []string{".pk", ".vk", ".r1cs", ".setup.json"} {
		if _, err := os.Stat(filepath.Join(dir, stem+ext)); err != nil {
			t.Fatalf("missing artifact %s%s: %v", stem, ext, err)
		}
	}

	var prov setupmeta.Provenance
	b, err := os.ReadFile(filepath.Join(dir, stem+".setup.json"))
	if err != nil {
		t.Fatalf("read sidecar: %v", err)
	}
	if err := json.Unmarshal(b, &prov); err != nil {
		t.Fatalf("parse sidecar: %v", err)
	}
	if prov.Mode != setupmeta.ModeCeremonyRehearsal {
		t.Errorf("sidecar mode = %q, want %q", prov.Mode, setupmeta.ModeCeremonyRehearsal)
	}
	if prov.R1CSSHA256 == "" || prov.NbPhase1 != 1 || prov.NbPhase2 != 1 || prov.Beacon != "run-test-beacon" {
		t.Errorf("sidecar fields unexpected: %+v", prov)
	}
}

// TestRehearseCCSRejectsBadParams guards the contributor-count validation.
func TestRehearseCCSRejectsBadParams(t *testing.T) {
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, &tinyCircuit{})
	if err != nil {
		t.Fatalf("compile: %v", err)
	}
	if _, _, err := ceremony.RehearseCCS(ccs, 0, 1, []byte("b")); err == nil {
		t.Fatal("expected error for NbPhase1 < 1")
	}
	if _, _, err := ceremony.RehearseCCS(ccs, 1, 0, []byte("b")); err == nil {
		t.Fatal("expected error for NbPhase2 < 1")
	}
}
