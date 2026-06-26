package alphamodules_test

// These tests are the M8 S4 evidence (docs/M8_ALPHA_EXTENSIBILITY.md §5):
// importing the alpha module package (the distribution main does this with a
// blank-import) self-registers the module onto every model's host registry,
// and the engine's production keygen path then composes it onto the base
// circuit — with the core unmodified. Importing alphamodules here runs its
// init() exactly as the cmd/zkpor-keygen blank-import does in a real build.

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	"github.com/BetweenBits-org/zk-pos-ext/core/io/vfs/osvfs"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/BetweenBits-org/zk-pos-ext/examples/zkpor-alpha/alphamodules"
	"github.com/BetweenBits-org/zk-pos-ext/pkg/keygen"
	"github.com/BetweenBits-org/zk-pos-ext/profile/declarative"

	t1host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/host"
	t2host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t2_static_haircut_margin/host"
	t3host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/host"
	t4host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t4_tiered_haircut_margin_3pool/host"
)

const profilePath = "../profile/regulator_cap.toml"

// TestSeam_RegistersAllModels proves the import populated every model's
// constraint registry (the universal module Specialize-d onto each), and
// that the engine's lookup path (NewConstraintModule) resolves it with the
// module's own Shape — so keygen will size the AlphaInputs.
func TestSeam_RegistersAllModels(t *testing.T) {
	id := alphamodules.RegulatorDailyCapID

	registries := map[string][]string{
		"t1": t1host.RegisteredConstraintModules(),
		"t2": t2host.RegisteredConstraintModules(),
		"t3": t3host.RegisteredConstraintModules(),
		"t4": t4host.RegisteredConstraintModules(),
	}
	for model, ids := range registries {
		if !slices.Contains(ids, id) {
			t.Errorf("%s registry missing %q after import (have %v)", model, id, ids)
		}
	}

	// The keygen lookup path resolves it on every model, and the resolved
	// module forwards Shape (NbPublic==1) so the circuit's AlphaInputs is
	// sized — universal Shape forwarding (S3c 4b) through Specialize.
	mods := map[string]corespec.ConstraintModuleID{
		"t1": t1host.NewConstraintModule(id).ID(),
		"t2": t2host.NewConstraintModule(id).ID(),
		"t3": t3host.NewConstraintModule(id).ID(),
		"t4": t4host.NewConstraintModule(id).ID(),
	}
	for model, got := range mods {
		if string(got) != id {
			t.Errorf("%s NewConstraintModule(%q).ID() = %q", model, id, got)
		}
	}
	if sh, ok := t1host.NewConstraintModule(id).(alpha.Shaped); !ok {
		t.Error("resolved module is not alpha.Shaped — keygen cannot size AlphaInputs")
	} else if sh.Shape().NbPublic != 1 {
		t.Errorf("Shape().NbPublic = %d, want 1", sh.Shape().NbPublic)
	}
}

// TestSeam_ComposesOntoBaseCircuit drives the SAME function keygen.Run calls
// (keygen.NewCircuit) with the registered module id and shows it composes
// onto the real base circuit: the module-extended circuit compiles to MORE
// constraints than the bare circuit. This is the production keygen path
// minus groth16.Setup, so it is cheap enough to run unconditionally.
func TestSeam_ComposesOntoBaseCircuit(t *testing.T) {
	prof, err := declarative.Load(profilePath)
	if err != nil {
		t.Fatalf("load profile: %v", err)
	}
	shapes, err := declarative.BuildBatchShape(prof.BatchShapes)
	if err != nil {
		t.Fatalf("BuildBatchShape: %v", err)
	}
	model := corespec.SolvencyModelID(prof.Profile.Model)
	capacity := prof.Profile.AssetCapacity
	shape := shapes[0]

	compile := func(moduleID string) int {
		c, err := keygen.NewCircuit(model, shape, capacity, moduleID)
		if err != nil {
			t.Fatalf("NewCircuit(module=%q): %v", moduleID, err)
		}
		cs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, c,
			frontend.IgnoreUnconstrainedInputs())
		if err != nil {
			t.Fatalf("Compile(module=%q): %v", moduleID, err)
		}
		return cs.GetNbConstraints()
	}

	bare := compile(corespec.NoExtensionID)
	withMod := compile(alphamodules.RegulatorDailyCapID)
	if withMod <= bare {
		t.Errorf("module did not add constraints: bare=%d, with-module=%d", bare, withMod)
	}
	t.Logf("base=%d, with %s=%d (+%d)", bare, alphamodules.RegulatorDailyCapID, withMod, withMod-bare)
}

// TestSeam_KeygenRunEndToEnd runs the full production keygen.Run with the
// module-naming profile and asserts the trusted-setup artifacts (.pk/.vk/
// .r1cs/.setup.json) are produced — the whole distribution path, including
// groth16.Setup and the provenance sidecar, via the registry alone.
func TestSeam_KeygenRunEndToEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("keygen.Run runs groth16.Setup — heavy under -short")
	}
	prof, err := declarative.Load(profilePath)
	if err != nil {
		t.Fatalf("load profile: %v", err)
	}
	outDir := t.TempDir()
	if err := keygen.Run(context.Background(), keygen.Options{
		Profile: prof,
		Keys:    osvfs.KeyDirSink(outDir),
	}); err != nil {
		t.Fatalf("keygen.Run: %v", err)
	}

	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("ReadDir(%s): %v", outDir, err)
	}
	want := map[string]bool{".pk": false, ".vk": false, ".r1cs": false, ".setup.json": false}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
		// The module id is encoded into the key stem, so every artifact name
		// must carry it — proving keygen forked a (model, module) setup.
		if !strings.Contains(e.Name(), alphamodules.RegulatorDailyCapID) {
			t.Errorf("artifact %q does not encode the module id", e.Name())
		}
		for ext := range want {
			if strings.HasSuffix(e.Name(), ext) {
				want[ext] = true
			}
		}
	}
	for ext, found := range want {
		if !found {
			t.Errorf("no %s artifact produced (got %v)", ext, names)
		}
	}
}
