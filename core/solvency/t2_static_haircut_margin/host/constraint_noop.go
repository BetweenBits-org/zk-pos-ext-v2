package host

import (
	t2spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t2_static_haircut_margin/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// noopConstraintModule is the engine-default ConstraintModule for the
// T2 model. Same shape as t1/t4 — only the ConstraintContext type
// differs (T2 carries a single static haircut per asset).
//
// Added in M8 S1 (registry symmetry across the 4-model catalog).
type noopConstraintModule struct{}

// NewNoopConstraint returns the engine-default no-op ConstraintModule
// for T2.
func NewNoopConstraint() t2spec.ConstraintModule { return noopConstraintModule{} }

func (noopConstraintModule) ID() corespec.ConstraintModuleID {
	return corespec.ConstraintModuleID(corespec.NoExtensionID)
}

func (noopConstraintModule) Define(api frontend.API, ctx t2spec.ConstraintContext) error {
	_ = api
	_ = ctx
	return nil
}
