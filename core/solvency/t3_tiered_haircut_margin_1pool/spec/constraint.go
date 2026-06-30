package spec

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	"github.com/BetweenBits-org/zk-pos-ext/core/kernel"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// ConstraintModule is the t3-typed extension hook. Same alpha-layer
// interface as t1 / t4; the model-specific difference is the
// ConstraintContext field set.
//
// Modules CANNOT remove or weaken base-circuit constraints — only add.
type ConstraintModule interface {
	ID() corespec.ConstraintModuleID
	Define(api frontend.API, own alpha.AlphaInputs, ctx ConstraintContext) error
}

// ConstraintContext is the read-only view of t3 standard witness
// data that ConstraintModule sees. Single Collateral aggregate (vs
// T4's three buckets).
type ConstraintContext struct {
	BeforeCexAssets []CircuitCexAsset
	AfterCexAssets  []CircuitCexAsset
	UserOps         []CircuitUserOp
	R               frontend.Rangechecker
}

// CircuitCexAsset is the gnark Variable view of CexAssetInfo as
// exposed to constraint modules.
type CircuitCexAsset struct {
	TotalEquity      kernel.Variable
	TotalDebt        kernel.Variable
	BasePrice        kernel.Variable
	Collateral       kernel.Variable
	CollateralRatios []CircuitTierRatio
}

// CircuitTierRatio mirrors a single tier-ratio entry.
type CircuitTierRatio struct {
	BoundaryValue    kernel.Variable
	Ratio            kernel.Variable
	PrecomputedValue kernel.Variable
}

// CircuitUserOp is the gnark Variable view of a per-user batch entry.
type CircuitUserOp struct {
	AccountIndex            kernel.Variable
	AccountIDHash           kernel.Variable
	TotalUserEquity         kernel.Variable
	TotalUserDebt           kernel.Variable
	TotalUserCollateralReal kernel.Variable
}
