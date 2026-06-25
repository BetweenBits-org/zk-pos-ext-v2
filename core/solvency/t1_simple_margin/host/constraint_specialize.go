package host

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	t1spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// Specialize wraps a model-agnostic alpha.UniversalModule as a T1-typed
// ConstraintModule, so a universal module (written once against
// alpha.UniversalBase) can be set on the T1 circuit slot / registered in
// this model's registry. The wrapper presents T1's ConstraintContext as a
// UniversalBase via AsUniversal().
//
// A module that reads model-specific witness (none on T1, but collateral /
// tier ratios on T2..T4) is NOT a UniversalModule — it implements
// t1spec.ConstraintModule directly — so Specialize never bypasses model
// typing.
func Specialize(u alpha.UniversalModule) t1spec.ConstraintModule {
	return specializedModule{u: u}
}

type specializedModule struct{ u alpha.UniversalModule }

func (s specializedModule) ID() corespec.ConstraintModuleID { return s.u.ID() }

func (s specializedModule) Define(api frontend.API, own alpha.AlphaInputs, ctx t1spec.ConstraintContext) error {
	return s.u.Define(api, own, ctx.AsUniversal())
}
