package spec

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	corecircuit "github.com/BetweenBits-org/zk-pos-ext/core/circuit"
	"github.com/consensys/gnark/frontend"
)

// AsUniversal exposes this model's ConstraintContext as the model-agnostic
// alpha.UniversalBase, so a UniversalModule (written once) can be
// Specialize-d onto this model (see the host Specialize adapter). Only the
// cross-model-common witness is exposed; model-specific fields (collateral
// pools, tier ratios) are not.
func (c ConstraintContext) AsUniversal() alpha.UniversalBase { return universalView{c} }

// NoAlpha is the empty AlphaInputs the base circuit passes to a module on
// the no-extension path. Defined here (not constructed inline in the
// circuit) so the circuit need not import the alpha package — that import
// would shift circuit source line numbers, which gnark embeds in r1cs
// debug info, changing the module-less circuit-identity hash.
var NoAlpha = alpha.AlphaInputs{}

// universalView adapts ConstraintContext to alpha.UniversalBase.
type universalView struct{ c ConstraintContext }

func (v universalView) NumUsers() int                                { return len(v.c.UserOps) }
func (v universalView) UserAccountIndex(i int) corecircuit.Variable  { return v.c.UserOps[i].AccountIndex }
func (v universalView) UserAccountIDHash(i int) corecircuit.Variable { return v.c.UserOps[i].AccountIDHash }
func (v universalView) UserTotalEquity(i int) corecircuit.Variable   { return v.c.UserOps[i].TotalUserEquity }
func (v universalView) UserTotalDebt(i int) corecircuit.Variable     { return v.c.UserOps[i].TotalUserDebt }

func (v universalView) NumAssets() int                                    { return len(v.c.BeforeCexAssets) }
func (v universalView) AssetBasePrice(j int) corecircuit.Variable         { return v.c.BeforeCexAssets[j].BasePrice }
func (v universalView) AssetTotalEquityBefore(j int) corecircuit.Variable { return v.c.BeforeCexAssets[j].TotalEquity }
func (v universalView) AssetTotalDebtBefore(j int) corecircuit.Variable   { return v.c.BeforeCexAssets[j].TotalDebt }
func (v universalView) AssetTotalEquityAfter(j int) corecircuit.Variable  { return v.c.AfterCexAssets[j].TotalEquity }
func (v universalView) AssetTotalDebtAfter(j int) corecircuit.Variable    { return v.c.AfterCexAssets[j].TotalDebt }

func (v universalView) Rangechecker() frontend.Rangechecker { return v.c.R }
