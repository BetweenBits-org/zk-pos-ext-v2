package host

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	t2spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t2_static_haircut_margin/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// Specialize wraps a model-agnostic alpha.UniversalModule as a T2-typed
// ConstraintModule, so a universal module (written once against
// alpha.UniversalBase) can be set on the T2 circuit slot / registered in
// this model's registry. The wrapper presents T2's ConstraintContext as a
// UniversalBase via AsUniversal().
//
// A module that reads model-specific witness (T2 collateral / haircut) is
// NOT a UniversalModule — it implements t2spec.ConstraintModule directly —
// so Specialize never bypasses model typing.
func Specialize(u alpha.UniversalModule) t2spec.ConstraintModule {
	return specializedModule{u: u}
}

type specializedModule struct{ u alpha.UniversalModule }

func (s specializedModule) ID() corespec.ConstraintModuleID { return s.u.ID() }

func (s specializedModule) Define(api frontend.API, own alpha.AlphaInputs, ctx t2spec.ConstraintContext) error {
	return s.u.Define(api, own, ctx.AsUniversal())
}
