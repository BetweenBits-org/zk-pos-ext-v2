// Model dispatch. The keygen engine is model-blind in Run; per-model
// circuit construction lives here. Adding a new solvency model means
// adding a case here plus the matching <model>/circuit + <model>/host
// packages — nothing else in this package changes.

package keygen

import (
	"fmt"

	t1circuit "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/circuit"
	t1host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/host"
	t2circuit "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t2_static_haircut_margin/circuit"
	t2host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t2_static_haircut_margin/host"
	t3circuit "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/circuit"
	t3host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/host"
	t4circuit "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t4_tiered_haircut_margin_3pool/circuit"
	t4host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t4_tiered_haircut_margin_3pool/host"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// NewCircuit returns the gnark circuit for the model at the given shape,
// with the alpha-layer ConstraintModule named by moduleID composed onto
// it (M8 S1 last-mile wiring).
//
// moduleID semantics:
//   - empty (corespec.NoExtensionID) — the circuit's module hook is left
//     unset (b.module == nil). The compiled R1CS is byte-identical to the
//     bare base circuit, so the no-extension deployment path — every
//     current profile — is unchanged. This is why the noop is NOT set
//     here: an unset hook and a zero-constraint noop are equivalent, and
//     leaving it unset keeps the default path provably identical.
//   - non-empty — resolved through the model's host registry
//     (<model>host.NewConstraintModule), which panics on an unknown ID.
//     The (model, module) pair forks the trusted setup; the resulting
//     .pk/.vk/.r1cs are unique to it (StandardKeyName already encodes the
//     module into the stem).
//
// Exported so pkg/estimate can compile the same circuit a shape would
// key-gen, to count constraints without running Setup.
func NewCircuit(model corespec.SolvencyModelID, s corespec.BatchShape, assetCapacity int, moduleID string) (frontend.Circuit, error) {
	switch model {
	case "t1_simple_margin":
		c := t1circuit.NewBatchCreateUserCircuit(
			uint32(s.AssetCountTier),
			uint32(assetCapacity),
			uint32(s.UsersPerBatch),
		)
		if moduleID != "" {
			c.SetConstraintModule(t1host.NewConstraintModule(moduleID))
		}
		return c, nil
	case "t2_static_haircut_margin":
		c := t2circuit.NewBatchCreateUserCircuit(
			uint32(s.AssetCountTier),
			uint32(assetCapacity),
			uint32(s.UsersPerBatch),
		)
		if moduleID != "" {
			c.SetConstraintModule(t2host.NewConstraintModule(moduleID))
		}
		return c, nil
	case "t3_tiered_haircut_margin_1pool":
		c := t3circuit.NewBatchCreateUserCircuit(
			uint32(s.AssetCountTier),
			uint32(assetCapacity),
			uint32(s.UsersPerBatch),
		)
		if moduleID != "" {
			c.SetConstraintModule(t3host.NewConstraintModule(moduleID))
		}
		return c, nil
	case "t4_tiered_haircut_margin_3pool":
		c := t4circuit.NewBatchCreateUserCircuit(
			uint32(s.AssetCountTier),
			uint32(assetCapacity),
			uint32(s.UsersPerBatch),
		)
		if moduleID != "" {
			c.SetConstraintModule(t4host.NewConstraintModule(moduleID))
		}
		return c, nil
	default:
		return nil, fmt.Errorf("keygen: unsupported solvency model %q (add a case in NewCircuit)", model)
	}
}
