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
	"math/big"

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
	// daily_limit). Tagged public so the verifier checks them (M8 §4).
	Public []corecircuit.Variable `gnark:",public"`
	// PerUser[i] holds the module's private inputs for user i.
	PerUser [][]corecircuit.Variable
	// PerAsset[j] holds the module's private inputs for asset j.
	PerAsset [][]corecircuit.Variable
}

// AlphaShape declares the sizes of a module's AlphaInputs so NewCircuit can
// allocate the witness (and a prover can size its assignment). A module
// that carries own inputs implements Shaped; modules that only read base
// witness (or the noop) don't, and get an empty AlphaInputs.
type AlphaShape struct {
	NbPublic int // number of public scalar inputs
	PerUser  int // width of per-user private inputs
	PerAsset int // width of per-asset private inputs
}

// Shaped is implemented by a ConstraintModule that carries its own inputs.
// NewCircuit type-asserts for it to size the circuit's AlphaInputs field;
// modules without own inputs need not implement it (empty AlphaInputs,
// no-extension identity unchanged).
type Shaped interface {
	Shape() AlphaShape
}

// MakeInputs allocates an AlphaInputs of the given shape at the given batch
// dimensions. Zero-sized dimensions stay nil → no witness, so the
// no-extension path is unchanged. Used to build the keygen circuit template
// and (S3b-2) the prover's witness assignment.
func MakeInputs(shape AlphaShape, nbUsers, nbAssets int) AlphaInputs {
	var in AlphaInputs
	if shape.NbPublic > 0 {
		in.Public = make([]corecircuit.Variable, shape.NbPublic)
	}
	if shape.PerUser > 0 {
		in.PerUser = make([][]corecircuit.Variable, nbUsers)
		for i := range in.PerUser {
			in.PerUser[i] = make([]corecircuit.Variable, shape.PerUser)
		}
	}
	if shape.PerAsset > 0 {
		in.PerAsset = make([][]corecircuit.Variable, nbAssets)
		for j := range in.PerAsset {
			in.PerAsset[j] = make([]corecircuit.Variable, shape.PerAsset)
		}
	}
	return in
}

// Values is the host-side, gob-serializable form of a module's projected
// AlphaInputs — concrete *big.Int instead of the circuit's
// frontend.Variable (an interface gob cannot encode). The alpha sidecar
// projection (core/snapshot/alphasidecar.Project) produces it, the witness
// builder carries it in BatchCreateUserWitness, and the prover turns it
// back into a circuit AlphaInputs assignment via Assign().
//
// Field shape mirrors AlphaInputs (Public ∥ PerUser ∥ PerAsset) so the
// projection, the keygen circuit template, and the prover assignment share
// one layout. Empty (all nil) on the no-extension path → IsEmpty reports
// it and Assign yields a zero AlphaInputs, so circuit identity is unchanged.
type Values struct {
	Public   []*big.Int
	PerUser  [][]*big.Int
	PerAsset [][]*big.Int
}

// MakeValues allocates a Values of the given shape at the given batch
// dimensions, with nil *big.Int entries the projection fills. The host-side
// analogue of MakeInputs so projected values and the circuit template are
// sized by one rule; zero-sized dimensions stay nil (no-extension shape).
func MakeValues(shape AlphaShape, nbUsers, nbAssets int) Values {
	var v Values
	if shape.NbPublic > 0 {
		v.Public = make([]*big.Int, shape.NbPublic)
	}
	if shape.PerUser > 0 {
		v.PerUser = make([][]*big.Int, nbUsers)
		for i := range v.PerUser {
			v.PerUser[i] = make([]*big.Int, shape.PerUser)
		}
	}
	if shape.PerAsset > 0 {
		v.PerAsset = make([][]*big.Int, nbAssets)
		for j := range v.PerAsset {
			v.PerAsset[j] = make([]*big.Int, shape.PerAsset)
		}
	}
	return v
}

// IsEmpty reports the no-extension/no-module case: no projected values in
// any scope. The witness builder leaves Values empty when the deployment
// names no module, and the prover then assigns a zero AlphaInputs.
func (v Values) IsEmpty() bool {
	return len(v.Public) == 0 && len(v.PerUser) == 0 && len(v.PerAsset) == 0
}

// Assign builds the circuit-witness AlphaInputs from the projected values,
// lifting each *big.Int into a frontend.Variable. Empty Values → zero
// AlphaInputs (nil slices), matching MakeInputs' no-extension shape so the
// assignment lines up with the keygen template.
func (v Values) Assign() AlphaInputs {
	var in AlphaInputs
	if len(v.Public) > 0 {
		in.Public = make([]corecircuit.Variable, len(v.Public))
		for i, x := range v.Public {
			in.Public[i] = x
		}
	}
	if len(v.PerUser) > 0 {
		in.PerUser = make([][]corecircuit.Variable, len(v.PerUser))
		for i, row := range v.PerUser {
			in.PerUser[i] = make([]corecircuit.Variable, len(row))
			for j, x := range row {
				in.PerUser[i][j] = x
			}
		}
	}
	if len(v.PerAsset) > 0 {
		in.PerAsset = make([][]corecircuit.Variable, len(v.PerAsset))
		for i, row := range v.PerAsset {
			in.PerAsset[i] = make([]corecircuit.Variable, len(row))
			for j, x := range row {
				in.PerAsset[i][j] = x
			}
		}
	}
	return in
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
