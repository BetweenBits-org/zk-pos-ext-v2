// Package poseidon is the engine's host-side original Poseidon hash over
// the BN254 scalar field (fr.Element). It computes the account-leaf hash,
// SMT node hash, and batch commitment on the prover/verifier host — the
// values the in-circuit Poseidon (core/circuit/poseidon) must reproduce.
//
// Provenance: vendored verbatim (M1, v2 sovereign line) from the
// bnb-chain/gnark-crypto fork's ecc/bn254/fr/poseidon at
// v0.14.1-0.20240910145340-609ab3a7eb9b. Upstream gnark-crypto v0.20 drops
// the original single-permutation Poseidon (only poseidon2 remains), so the
// engine owns this copy to preserve hash identity across the upstream move.
// Behaviour is byte-identical to the fork (poseidon_equivalence_test.go
// freezes this). The hash-identity change to Poseidon2 is M2, not M1.
//
// Do NOT edit the round constants or permutation here — any change is a
// hash-identity change requiring re-ceremony + re-audit (G21).
package poseidon
