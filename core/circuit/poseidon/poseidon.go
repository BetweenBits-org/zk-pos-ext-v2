package poseidon

import (
	"github.com/consensys/gnark/frontend"
	poseidon2 "github.com/consensys/gnark/std/hash/poseidon2"
)

// Poseidon hashes the input variables with in-circuit Poseidon2 over BN254
// using the Merkle-Damgard construction (upstream default parameters). It is
// the circuit-side counterpart of the host hasher core/poseidon.Poseidon and
// is byte-identical to it (TestPoseidon2HostMatchesCircuit), so the circuit
// reconstructs exactly the digests the host bound into the witness.
//
// M2 (v2 sovereign line) replaced the original single-permutation Poseidon
// gadget with Poseidon2 — a deliberate hash-identity change absorbed by
// re-ceremony (M5) / re-audit (M6). See docs/M2_POSEIDON2.md.
func Poseidon(api frontend.API, input ...frontend.Variable) frontend.Variable {
	if len(input) == 0 {
		panic("Not supported input size")
	}
	h, err := poseidon2.New(api)
	if err != nil {
		panic(err)
	}
	h.Write(input...)
	return h.Sum()
}
