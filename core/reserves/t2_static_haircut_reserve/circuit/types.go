// Package circuit implements the gnark in-circuit definition of the
// t2_static_haircut_reserve PoA model (poa.t2): an attested reserve
// composition proven to cover the circulating issuance under a static
// per-instrument-class haircut, with a transition-shaped public
// commitment (before/after epoch roots).
//
// poa.t2 = poa.t1 + per-position HaircutBp (basis points): the valued
// contribution of a position is ValuedAmount = Amount * HaircutBp / 10000
// (10000 bp = 100% = no haircut). It is the reserve-side analog of the
// PoL t2_static_haircut_margin model. The reserve composition is small and
// dense, so all positions live in-circuit and the root is a balanced
// Merkle fold — no per-position Merkle-proof verification
// (docs/M9_POA_PILLAR.md §10.1, §10.3). Maturity-tiered haircut valuation
// is the poa.t3 enrichment.
package circuit

import "github.com/BetweenBits-org/zk-pos-ext/core/kernel"

// Type aliases so this package doesn't need to import gnark/frontend
// just to satisfy in-circuit signatures (mirrors the PoL circuit pkgs).
type (
	API      = kernel.API
	Variable = kernel.Variable
)

// ReservePositionInfo is one custody position in gnark-Variable form
// (poa.t2). Amount is the value in the deployment's reporting unit;
// HaircutBp is the static per-instrument-class collateral weight in basis
// points ([0, 10000], 10000 = no haircut); AttestationCommit is the
// in-circuit anchor to the off-chain bank/custody attestation hash
// (M9 §10.3, ⓐ).
type ReservePositionInfo struct {
	CustodianID       Variable
	Amount            Variable
	HaircutBp         Variable
	AttestationCommit Variable
}
