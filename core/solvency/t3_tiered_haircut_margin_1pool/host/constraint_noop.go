package host

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	t3spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// noopConstraintModule is the engine-default ConstraintModule for the
// T3 model. Same shape as t1/t4 — only the ConstraintContext type
// differs (T3 carries a single tiered collateral pool).
//
// Added in M8 S1 (registry symmetry across the 4-model catalog).
type noopConstraintModule struct{}

// NewNoopConstraint returns the engine-default no-op ConstraintModule
// for T3.
func NewNoopConstraint() t3spec.ConstraintModule { return noopConstraintModule{} }

func (noopConstraintModule) ID() corespec.ConstraintModuleID {
	return corespec.ConstraintModuleID(corespec.NoExtensionID)
}

func (noopConstraintModule) Define(api frontend.API, own alpha.AlphaInputs, ctx t3spec.ConstraintContext) error {
	_ = api
	_ = own
	_ = ctx
	return nil
}
