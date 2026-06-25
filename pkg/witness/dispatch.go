// Model dispatch. The witness engine is model-blind in Run; per-model
// snapshot construction + RunWitness invocation lives here. Adding a
// new solvency model means adding a case here plus the matching
// <model>/host runner — nothing else in this package changes.

package witness

import (
	"context"
	"fmt"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	corehost "github.com/BetweenBits-org/zk-pos-ext/core/host"
	"github.com/BetweenBits-org/zk-pos-ext/core/io/vfs"
	"github.com/BetweenBits-org/zk-pos-ext/core/snapshot/alphasidecar"
	t1host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/host"
	t2host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t2_static_haircut_margin/host"
	t3host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/host"
	t4host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t4_tiered_haircut_margin_3pool/host"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	bsmt "github.com/bnb-chain/zkbnb-smt"
)

// dispatchInput bundles every shared dependency the model-typed
// snapshot + RunWitness invocation needs.
type dispatchInput struct {
	model           corespec.SolvencyModelID
	ctx             context.Context
	sourceType      string
	snapshot        vfs.Opener
	snapID          string
	capacity        int
	pricing         corespec.PriceScaleProvider
	accountTree     bsmt.SparseMerkleTree
	witnessStore    corehost.WitnessQueue
	shapeProvider   corespec.BatchShapeProvider
	assetCountTiers []int
	dumpFinalCex    string
	// moduleID is the profile's alpha-layer ConstraintModule id ("" → none).
	// alphaSidecar holds the parsed own-input values (nil when absent). The
	// per-case dispatch resolves the module's Shape and builds a Plan.
	moduleID     string
	alphaSidecar *alphasidecar.Sidecar
}

// alphaPlan resolves the per-model alpha projection from the dispatch input.
// Returns nil when no module is configured; otherwise pairs the module's
// circuit-authoritative Shape (the same one keygen sized AlphaInputs from)
// with the parsed sidecar. mod is the model-typed ConstraintModule resolved
// by <model>host.NewConstraintModule.
func alphaPlan(moduleID string, mod any, sc *alphasidecar.Sidecar) *alphasidecar.Plan {
	if moduleID == "" {
		return nil
	}
	var shape alpha.AlphaShape
	if sh, ok := mod.(alpha.Shaped); ok {
		shape = sh.Shape()
	}
	return &alphasidecar.Plan{Sidecar: sc, ModuleID: moduleID, Shape: shape}
}

// dispatchRunWitness builds the model-typed snapshot and invokes the
// matching <model>/host.RunWitness. The host runners hold the
// model-typed bucketing + commitment math; this dispatch just plugs
// shared deps in.
func dispatchRunWitness(d dispatchInput) error {
	switch d.model {
	case "t1_simple_margin":
		snapshot := t1host.NewSnapshot(d.sourceType, d.snapshot, d.snapID, d.capacity, d.pricing)
		return t1host.RunWitness(t1host.WitnessRunnerConfig{
			Ctx:             d.ctx,
			Snapshot:        snapshot,
			AccountTree:     d.accountTree,
			WitnessStore:    d.witnessStore,
			ShapeProvider:   d.shapeProvider,
			AssetCountTiers: d.assetCountTiers,
			DumpFinalCex:    d.dumpFinalCex,
			AlphaPlan:       alphaPlan(d.moduleID, t1host.NewConstraintModule(d.moduleID), d.alphaSidecar),
		})
	case "t2_static_haircut_margin":
		snapshot := t2host.NewSnapshot(d.sourceType, d.snapshot, d.snapID, d.capacity, d.pricing)
		return t2host.RunWitness(t2host.WitnessRunnerConfig{
			Ctx:             d.ctx,
			Snapshot:        snapshot,
			AccountTree:     d.accountTree,
			WitnessStore:    d.witnessStore,
			ShapeProvider:   d.shapeProvider,
			AssetCountTiers: d.assetCountTiers,
			DumpFinalCex:    d.dumpFinalCex,
			AlphaPlan:       alphaPlan(d.moduleID, t2host.NewConstraintModule(d.moduleID), d.alphaSidecar),
		})
	case "t3_tiered_haircut_margin_1pool":
		snapshot := t3host.NewSnapshot(d.sourceType, d.snapshot, d.snapID, d.capacity, d.pricing)
		return t3host.RunWitness(t3host.WitnessRunnerConfig{
			Ctx:             d.ctx,
			Snapshot:        snapshot,
			AccountTree:     d.accountTree,
			WitnessStore:    d.witnessStore,
			ShapeProvider:   d.shapeProvider,
			AssetCountTiers: d.assetCountTiers,
			DumpFinalCex:    d.dumpFinalCex,
			AlphaPlan:       alphaPlan(d.moduleID, t3host.NewConstraintModule(d.moduleID), d.alphaSidecar),
		})
	case "t4_tiered_haircut_margin_3pool":
		snapshot := t4host.NewSnapshot(d.sourceType, d.snapshot, d.snapID, d.capacity, d.pricing)
		return t4host.RunWitness(t4host.WitnessRunnerConfig{
			Ctx:             d.ctx,
			Snapshot:        snapshot,
			AccountTree:     d.accountTree,
			WitnessStore:    d.witnessStore,
			ShapeProvider:   d.shapeProvider,
			AssetCountTiers: d.assetCountTiers,
			DumpFinalCex:    d.dumpFinalCex,
			AlphaPlan:       alphaPlan(d.moduleID, t4host.NewConstraintModule(d.moduleID), d.alphaSidecar),
		})
	default:
		return fmt.Errorf("witness: unsupported solvency model %q", d.model)
	}
}
