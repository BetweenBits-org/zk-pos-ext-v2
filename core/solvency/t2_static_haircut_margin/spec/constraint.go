package spec

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	"github.com/BetweenBits-org/zk-pos-ext/core/kernel"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// ConstraintModule is the t2-typed extension hook. Same alpha-layer
// interface as t1 / t3 / t4; the model-specific difference is the
// ConstraintContext field set.
type ConstraintModule interface {
	ID() corespec.ConstraintModuleID
	Define(api frontend.API, own alpha.AlphaInputs, ctx ConstraintContext) error
}

// ConstraintContext is the read-only view of t2 standard witness
// data that ConstraintModule sees.
type ConstraintContext struct {
	BeforeCexAssets []CircuitCexAsset
	AfterCexAssets  []CircuitCexAsset
	UserOps         []CircuitUserOp
	R               frontend.Rangechecker
}

// CircuitCexAsset is the gnark Variable view of CexAssetInfo as
// exposed to constraint modules. Single Haircut Variable (vs T3's
// CollateralRatios slice).
type CircuitCexAsset struct {
	TotalEquity kernel.Variable
	TotalDebt   kernel.Variable
	BasePrice   kernel.Variable
	Collateral  kernel.Variable
	Haircut     kernel.Variable
}

// CircuitUserOp is the gnark Variable view of a per-user batch entry.
type CircuitUserOp struct {
	AccountIndex            kernel.Variable
	AccountIDHash           kernel.Variable
	TotalUserEquity         kernel.Variable
	TotalUserDebt           kernel.Variable
	TotalUserCollateralReal kernel.Variable
}
