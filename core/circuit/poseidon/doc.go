// Package poseidon is the engine's in-circuit Poseidon2 hash gadget over BN254
// (frontend.Variable). It is the circuit-side counterpart of the host hasher
// (core/poseidon) used for Merkle-proof verification, the commitment scheme,
// and account-leaf hashing inside the zk circuit.
//
// Implementation (M2-revision, v2 sovereign line): upstream gnark v0.15
// std/permutation/poseidon2, reused verbatim under two arity-adaptive modes —
// a width-16 SAFE sponge (Poseidon, for variable-length leaf / commitment
// hashes) and a width-2 Compress (compress.go, for fixed Merkle 2-to-1 nodes).
// Both are byte-identical to the host hasher (TestEnginePoseidonArities,
// TestEngineCompressHostMatchesCircuit), so the circuit reconstructs exactly the
// digests the host bound into the witness. M2 shipped a rate-1 Merkle-Damgard
// gadget; M2-revision replaced it to recover the constraints it inflated — a
// deliberate hash-identity change.
//
// Do NOT change the construction or parameters — any change is a hash-identity
// change requiring re-ceremony + re-audit (G21). See docs/M2R_POSEIDON2_ARITY.md.
package poseidon
