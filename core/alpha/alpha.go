// Package alpha is the model-agnostic SDK surface for M8 alpha-layer
// ConstraintModules (G22 / docs/M8_ALPHA_EXTENSIBILITY.md §3).
//
// The 2-axis module model: a module's Define receives
//   - own AlphaInputs — the module's OWN inputs (model-agnostic), and
//   - a base view — either a model-typed ConstraintContext (a
//     model-specific module) or this package's UniversalBase (a universal
//     module, written once and Specialize-d onto any model).
//
// This package holds the agnostic half (AlphaInputs, UniversalBase,
// UniversalModule). The model-typed half (per-model ConstraintModule /
// ConstraintContext) lives in each core/solvency/<model>/spec, which also
// provides ConstraintContext.AsUniversal() and the host Specialize adapter.
//
// M8 S3 scope: AlphaInputs is defined but not yet sourced from the alpha
// sidecar (the witness sizing + prover projection is a later slice); the
// no-extension path passes an empty AlphaInputs, so circuit identity is
// unchanged.
package alpha

import (
	corecircuit "github.com/BetweenBits-org/zk-pos-ext/core/circuit"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// AlphaInputs carries a module's OWN circuit inputs — axis ① of the
// 2-axis model. All fields are empty for the no-extension/noop path
// (zero witness, circuit identity unchanged). When a parameterized module
// ships, a later slice sizes these at NewCircuit time and projects the
// alpha sidecar (core/snapshot StandardAlphaSchema) into them.
//
// Public values MUST be circuit public inputs (verifier-checked) so one
// (model, module, shape) ceremony is reused across all parameter values
// (M8 §4 param-as-public-input).
type AlphaInputs struct {
	// Public are module public-input scalars (e.g. a regulator's
	// daily_limit). Verifier-checked.
	Public []corecircuit.Variable
	// PerUser[i] holds the module's private inputs for user i.
	PerUser [][]corecircuit.Variable
	// PerAsset[j] holds the module's private inputs for asset j.
	PerAsset [][]corecircuit.Variable
}

// UniversalBase is the model-agnostic read-only view of the base witness
// — axis ② for UNIVERSAL modules. It exposes only the fields common to
// every cataloged model (account id/index, per-user net equity & debt,
// per-asset global totals before/after, base price, the shared range
// checker). Model-specific witness (collateral pools, tier ratios) is
// intentionally absent — a module needing those is model-typed and reads
// the concrete ConstraintContext instead.
//
// Each model's ConstraintContext provides AsUniversal() returning this
// view; that is why a collateral-reading module cannot be Specialize-d
// onto T1 (T1's view has no such accessor — a compile error, not a
// runtime one).
type UniversalBase interface {
	NumUsers() int
	UserAccountIndex(i int) corecircuit.Variable
	UserAccountIDHash(i int) corecircuit.Variable
	UserTotalEquity(i int) corecircuit.Variable
	UserTotalDebt(i int) corecircuit.Variable

	NumAssets() int
	AssetBasePrice(j int) corecircuit.Variable
	AssetTotalEquityBefore(j int) corecircuit.Variable
	AssetTotalDebtBefore(j int) corecircuit.Variable
	AssetTotalEquityAfter(j int) corecircuit.Variable
	AssetTotalDebtAfter(j int) corecircuit.Variable

	Rangechecker() frontend.Rangechecker
}

// UniversalModule is an alpha module written against UniversalBase — it
// composes onto ANY cataloged model via that model's host Specialize
// adapter, which wraps it as a model-typed ConstraintModule. Add-only
// (cannot weaken base constraints); the view is read-only.
type UniversalModule interface {
	ID() corespec.ConstraintModuleID
	Define(api frontend.API, own AlphaInputs, base UniversalBase) error
}
