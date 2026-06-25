package host

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	t3spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// Specialize wraps a model-agnostic alpha.UniversalModule as a T3-typed
// ConstraintModule, so a universal module (written once against
// alpha.UniversalBase) can be set on the T3 circuit slot / registered in
// this model's registry. The wrapper presents T3's ConstraintContext as a
// UniversalBase via AsUniversal().
//
// A module that reads model-specific witness (T3 tiered collateral pool) is
// NOT a UniversalModule — it implements t3spec.ConstraintModule directly —
// so Specialize never bypasses model typing.
func Specialize(u alpha.UniversalModule) t3spec.ConstraintModule {
	return specializedModule{u: u}
}

type specializedModule struct{ u alpha.UniversalModule }

func (s specializedModule) ID() corespec.ConstraintModuleID { return s.u.ID() }

func (s specializedModule) Define(api frontend.API, own alpha.AlphaInputs, ctx t3spec.ConstraintContext) error {
	return s.u.Define(api, own, ctx.AsUniversal())
}

// Shape forwards the wrapped universal module's AlphaShape so keygen sizes
// the circuit's AlphaInputs (and the witness builder projects the sidecar)
// for a universal module that carries own inputs (M8 axis ①). A universal
// module with no own inputs is not alpha.Shaped → zero shape → empty
// AlphaInputs, no-extension identity unchanged.
func (s specializedModule) Shape() alpha.AlphaShape {
	if sh, ok := s.u.(alpha.Shaped); ok {
		return sh.Shape()
	}
	return alpha.AlphaShape{}
}
