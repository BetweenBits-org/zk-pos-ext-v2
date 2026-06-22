// Package poseidon is the engine's in-circuit original Poseidon hash gadget
// over BN254 (frontend.Variable). It is the circuit-side counterpart of the
// host hasher (core/poseidon) used for Merkle-proof verification, the
// commitment scheme, and account-leaf hashing inside the zk circuit.
//
// Provenance: vendored verbatim (M1, v2 sovereign line) from the
// bnb-chain/gnark fork's std/hash/poseidon at
// v0.10.1-0.20240910145009-4b5261061f04 (poseidon.go + constants/). Upstream
// gnark v0.15 drops the original Poseidon (std/hash = mimc, poseidon2), so the
// engine owns this copy to preserve hash identity across the upstream move.
// The only edit vs the fork source is the constants import path (repointed to
// this vendored sub-package). The hash-identity change to Poseidon2 is M2.
//
// Do NOT edit the round constants or permutation here — any change is a
// hash-identity change requiring re-ceremony + re-audit (G21).
package poseidon
