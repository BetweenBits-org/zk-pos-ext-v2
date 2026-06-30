// Package spec holds the frozen contract of the t1_simple_reserve PoA
// model (poa.t1) — the reserve-side (proof-of-assets) counterpart to the
// PoL t1_simple_margin model. poa.t1 proves an attested cash reserve
// composition covers the circulating issuance (cash 1:1, no haircut).
//
// See docs/M9_POA_PILLAR.md §10 for the design lock (leaf shape, public
// statement, extension seam). Haircut / instrument-class valuation is the
// poa.t2 (t2_static_haircut_reserve) enrichment, not present here.
package spec

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	"github.com/BetweenBits-org/zk-pos-ext/core/kernel"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// ConstraintModule is the t1_simple_reserve-typed alpha extension hook —
// the reserve-pillar mirror of solvency/<model>/spec.ConstraintModule
// (M8 / docs/M8_ALPHA_EXTENSIBILITY.md). It adds stricter or
// issuer/regulator-specific constraints on top of the base reserve
// circuit (e.g. per-custodian concentration limits, minimum cash ratio).
//
// Composing the base circuit with a module forks the trusted setup — the
// resulting .pk/.vk are unique to the (t1_simple_reserve, module) pair.
// Modules CANNOT remove or weaken base constraints (coverage, root, the
// per-position commitment) — only add.
type ConstraintModule interface {
	// ID returns the stable filesystem-safe module identifier, embedded
	// into key file names alongside the model ID.
	ID() corespec.ConstraintModuleID

	// Define adds the module's constraints. ctx is a read-only view of
	// the standard reserve witness at the point the hook runs (after all
	// base constraints have been emitted). own carries the module's own
	// inputs (M8 §3/§4, param-as-public-input).
	Define(api frontend.API, own alpha.AlphaInputs, ctx ConstraintContext) error
}

// ConstraintContext is the read-only view of t1_simple_reserve witness
// data that a ConstraintModule sees. Reserve-flavored (positions,
// reserve total, issuance) — distinct from the PoL ConstraintContext
// (no users, no per-asset CEX totals), which is why a PoL debt-cap
// module cannot compose onto poa.t1.
type ConstraintContext struct {
	// Positions is the after-state custody composition the base circuit
	// operated on (length == circuit position capacity).
	Positions []CircuitReservePosition

	// TotalReserve is Σ Positions[i].Amount (after-state), the value the
	// base coverage constraint compared against issuance.
	TotalReserve kernel.Variable

	// Issuance is the after-state circulating issuance the coverage
	// constraint bounded (a circuit public input via BatchCommitment).
	Issuance kernel.Variable

	// R is the shared range-checker. Modules SHOULD reuse it rather than
	// instantiate their own, to keep total constraint count down.
	R frontend.Rangechecker
}

// CircuitReservePosition is the gnark-Variable view of one custody
// position exposed to constraint modules. poa.t1 (cash-only): no
// haircut, no instrument class.
type CircuitReservePosition struct {
	CustodianID       kernel.Variable
	Amount            kernel.Variable
	AttestationCommit kernel.Variable
}
