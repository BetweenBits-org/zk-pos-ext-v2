// Package poseidon is the engine's host-side Poseidon2 hash over the BN254
// scalar field (fr.Element). It computes the account-leaf hash, SMT node hash,
// and batch commitment on the prover/verifier host — the values the in-circuit
// hasher (core/circuit/poseidon) must reproduce.
//
// Implementation (M2-revision, v2 sovereign line): upstream gnark-crypto v0.20
// ecc/bn254/fr/poseidon2 permutation, reused verbatim under two arity-adaptive
// modes — a width-16 SAFE sponge (Poseidon, for the variable-length leaf /
// commitment hashes) and a width-2 Compress (compress.go, for fixed Merkle
// 2-to-1 nodes). The engine owns the hash *choice* (and its re-ceremony/
// re-audit), not a vendored copy; the upstream paired libs + the engine's
// matching mode guarantee host==circuit (TestEnginePoseidonArities,
// TestEngineCompressHostMatchesCircuit). M2 shipped a rate-1 Merkle-Damgard
// hasher (one permutation per input); M2-revision replaced it to recover the
// constraints it inflated — a deliberate hash-identity change.
//
// Do NOT change the construction or parameters — any change is a hash-identity
// change requiring re-ceremony + re-audit (G21). See docs/M2R_POSEIDON2_ARITY.md.
package poseidon
