// Package alphamodules is the in-repo REFERENCE for an external alpha
// distribution repo (M8 S4 / docs/M8_ALPHA_EXTENSIBILITY.md §5). In
// production this package lives in a SEPARATE Go module that pins the engine
// as a versioned dependency; here it sits under examples/ so the
// distribution seam is exercised by the normal build+test sweep without a
// second repo (see README.md for the production shape and its caveats).
//
// What it demonstrates: a ConstraintModule living OUTSIDE the engine core
// self-registers in each model's host registry from its init(). A
// distribution main (cmd/zkpor-keygen) pulls it in with a SINGLE
// blank-import; the engine's pkg/keygen.Run then resolves the module by the
// profile's [constraint].module id and composes it onto the base circuit —
// with the core's source unmodified. That blank-import is the only seam; no
// dynamic loading (.so) is ever used (the §6.2 lock is retained).
package alphamodules

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	corecircuit "github.com/BetweenBits-org/zk-pos-ext/core/circuit"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"

	t1host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/host"
	t1spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/spec"
	t2host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t2_static_haircut_margin/host"
	t2spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t2_static_haircut_margin/spec"
	t3host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/host"
	t3spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/spec"
	t4host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t4_tiered_haircut_margin_3pool/host"
	t4spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t4_tiered_haircut_margin_3pool/spec"
)

// RegulatorDailyCapID is this reference module's id. External modules use a
// "<exchange-or-regulator>.<rule>_v<version>" id (M8 §3.5 / G3 freeze rule);
// the engine encodes it into the ceremony key name (BatchShape.StandardKeyName),
// so a (model, module) pair forks its own trusted-setup artifacts.
const RegulatorDailyCapID = "acme.regulator_daily_cap_v1"

// regulatorDailyCap is a UNIVERSAL alpha module (M8 §3.2): it carries its
// OWN public input (axis ①, the regulator's per-user debt cap) and reads
// only the model-agnostic alpha.UniversalBase (axis ②), so the same code
// composes onto every cataloged model through each model's host.Specialize
// adapter. It is add-only (introduces a new range constraint, never weakens
// a base constraint) and reads the base witness read-only.
//
// Constraint: for every user in the batch, total debt <= cap. The cap is a
// circuit PUBLIC input (M8 §4 param-as-public-input) so one ceremony per
// (model, shape) is reused across cap values — the verifier checks the cap.
type regulatorDailyCap struct{}

func (regulatorDailyCap) ID() corespec.ConstraintModuleID {
	return corespec.ConstraintModuleID(RegulatorDailyCapID)
}

// Shape declares one public scalar (the cap) and no private inputs, so
// keygen sizes the circuit's AlphaInputs.Public to length 1 (M8 axis ①).
func (regulatorDailyCap) Shape() alpha.AlphaShape {
	return alpha.AlphaShape{NbPublic: 1}
}

// Define adds the cap constraint. The cap and each user's total debt are
// range-checked to 128 bits — the engine's own width for per-user totals
// (cf. the base t1 circuit's r.Check(totalUserDebt, 128)) — and the
// reformulated <= (rangecheck of the difference) reuses the engine's shared
// helper so the module matches the base circuit's comparison style.
func (regulatorDailyCap) Define(api frontend.API, own alpha.AlphaInputs, base alpha.UniversalBase) error {
	rc := base.Rangechecker()
	dailyCap := own.Public[0]
	rc.Check(dailyCap, 128)
	for i := 0; i < base.NumUsers(); i++ {
		corecircuit.AssertLessOrEqual(api, rc, base.UserTotalDebt(i), dailyCap, 128)
	}
	return nil
}

// init is the distribution seam: importing this package (the blank-import in
// each distribution main) self-registers the module onto all four models.
// Each model's registry is model-typed, so the universal module is wrapped
// by that model's host.Specialize. The core never imports this package, so
// the core binaries carry only the noop — registration is opt-in per build.
func init() {
	t1host.RegisterConstraintModule(RegulatorDailyCapID,
		func() t1spec.ConstraintModule { return t1host.Specialize(regulatorDailyCap{}) })
	t2host.RegisterConstraintModule(RegulatorDailyCapID,
		func() t2spec.ConstraintModule { return t2host.Specialize(regulatorDailyCap{}) })
	t3host.RegisterConstraintModule(RegulatorDailyCapID,
		func() t3spec.ConstraintModule { return t3host.Specialize(regulatorDailyCap{}) })
	t4host.RegisterConstraintModule(RegulatorDailyCapID,
		func() t4spec.ConstraintModule { return t4host.Specialize(regulatorDailyCap{}) })
}
