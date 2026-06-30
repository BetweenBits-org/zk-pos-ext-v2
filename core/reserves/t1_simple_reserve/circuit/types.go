// Package circuit implements the gnark in-circuit definition of the
// t1_simple_reserve PoA model (poa.t1): an attested cash reserve
// composition proven to cover the circulating issuance, with a
// transition-shaped public commitment (before/after epoch roots).
//
// poa.t1 is cash-only: ValuedAmount == Amount (no haircut, no instrument
// class). The reserve composition is small and dense, so all positions
// live in-circuit and the root is a balanced Merkle fold — no per-position
// Merkle-proof verification (docs/M9_POA_PILLAR.md §10.3). Haircut
// valuation is the poa.t2 enrichment.
package circuit

import "github.com/BetweenBits-org/zk-pos-ext/core/kernel"

// Type aliases so this package doesn't need to import gnark/frontend
// just to satisfy in-circuit signatures (mirrors the PoL circuit pkgs).
type (
	API      = kernel.API
	Variable = kernel.Variable
)

// ReservePositionInfo is one custody position in gnark-Variable form
// (poa.t1, cash-only). Amount is the cash value in the deployment's
// reporting unit; AttestationCommit is the in-circuit anchor to the
// off-chain bank/custody attestation hash (M9 §10.3, ⓐ).
type ReservePositionInfo struct {
	CustodianID       Variable
	Amount            Variable
	AttestationCommit Variable
}
