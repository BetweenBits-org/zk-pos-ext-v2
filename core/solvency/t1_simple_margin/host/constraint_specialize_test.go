package host_test

import (
	"testing"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	t1host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/host"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// universalShapedMod is a universal module that carries own inputs (M8 axis
// ①). Specialize must forward its Shape so keygen sizes the circuit's
// AlphaInputs and the witness builder projects the sidecar.
type universalShapedMod struct{}

func (universalShapedMod) ID() corespec.ConstraintModuleID { return "demo.universal_shaped_v1" }
func (universalShapedMod) Shape() alpha.AlphaShape {
	return alpha.AlphaShape{NbPublic: 2, PerUser: 1}
}
func (universalShapedMod) Define(_ frontend.API, _ alpha.AlphaInputs, _ alpha.UniversalBase) error {
	return nil
}

// universalBareMod is a universal module with no own inputs — not
// alpha.Shaped — so the specialized wrapper reports a zero shape.
type universalBareMod struct{}

func (universalBareMod) ID() corespec.ConstraintModuleID { return "demo.universal_bare_v1" }
func (universalBareMod) Define(_ frontend.API, _ alpha.AlphaInputs, _ alpha.UniversalBase) error {
	return nil
}

// TestSpecialize_ForwardsShape proves the M8 4b fix: a universal module's
// AlphaShape survives Specialize (otherwise keygen could not size a
// universal own-input module's witness).
func TestSpecialize_ForwardsShape(t *testing.T) {
	mod := t1host.Specialize(universalShapedMod{})
	sh, ok := mod.(alpha.Shaped)
	if !ok {
		t.Fatal("specialized module must implement alpha.Shaped")
	}
	want := alpha.AlphaShape{NbPublic: 2, PerUser: 1}
	if got := sh.Shape(); got != want {
		t.Errorf("Shape() = %+v, want %+v", got, want)
	}
}

// TestSpecialize_BareModuleZeroShape locks the no-own-input case: a universal
// module that is not alpha.Shaped specializes to a zero shape (empty
// AlphaInputs, no-extension identity unchanged).
func TestSpecialize_BareModuleZeroShape(t *testing.T) {
	mod := t1host.Specialize(universalBareMod{})
	sh, ok := mod.(alpha.Shaped)
	if !ok {
		t.Fatal("specialized module always implements alpha.Shaped")
	}
	if got := sh.Shape(); got != (alpha.AlphaShape{}) {
		t.Errorf("bare module Shape() = %+v, want zero", got)
	}
}
