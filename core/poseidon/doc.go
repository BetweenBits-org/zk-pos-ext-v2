// Package poseidon is the engine's host-side Poseidon2 hash over the BN254
// scalar field (fr.Element). It computes the account-leaf hash, SMT node hash,
// and batch commitment on the prover/verifier host — the values the in-circuit
// hasher (core/circuit/poseidon) must reproduce.
//
// Implementation (M2, v2 sovereign line): upstream gnark-crypto v0.20
// ecc/bn254/fr/poseidon2, Merkle-Damgard, default parameters. The engine owns
// the hash *choice* (and its re-ceremony/re-audit), not a vendored copy — the
// upstream paired libs guarantee host==circuit (TestPoseidon2HostMatchesCircuit).
// M1 vendored the original Poseidon to cross the upstream move hash-neutrally;
// M2 replaced it with Poseidon2 — a deliberate hash-identity change.
//
// Do NOT change the construction or parameters — any change is a hash-identity
// change requiring re-ceremony + re-audit (G21). See docs/M2_POSEIDON2.md.
package poseidon
