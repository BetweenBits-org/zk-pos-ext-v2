// Package poseidon is the engine's in-circuit Poseidon2 hash gadget over BN254
// (frontend.Variable). It is the circuit-side counterpart of the host hasher
// (core/poseidon) used for Merkle-proof verification, the commitment scheme,
// and account-leaf hashing inside the zk circuit.
//
// Implementation (M2, v2 sovereign line): upstream gnark v0.15
// std/hash/poseidon2, Merkle-Damgard, default parameters — byte-identical to
// the host hasher (TestPoseidon2HostMatchesCircuit), so the circuit reconstructs
// exactly the digests the host bound into the witness. M1 vendored the original
// Poseidon to cross the upstream move hash-neutrally; M2 replaced it with
// Poseidon2 — a deliberate hash-identity change.
//
// Do NOT change the construction or parameters — any change is a hash-identity
// change requiring re-ceremony + re-audit (G21). See docs/M2_POSEIDON2.md.
package poseidon
