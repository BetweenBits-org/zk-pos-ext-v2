package poseidon

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/poseidon/safeparams"
	"github.com/consensys/gnark/frontend"
	gnarkposeidon2 "github.com/consensys/gnark/std/permutation/poseidon2"
)

// Poseidon hashes the input variables with the engine's in-circuit Poseidon2
// SAFE sponge over BN254 (width 16, capacity 2, rate 14). It is the circuit-side
// counterpart of the host hasher core/poseidon.Poseidon and is byte-identical to
// it (TestEnginePoseidonArities), so the circuit reconstructs exactly the
// digests the host bound into the witness.
//
// M2-revision (v2 sovereign line) replaced the M2 rate-1 Merkle-Damgard gadget
// (one permutation per input) with this arity-adaptive SAFE sponge — a
// deliberate hash-identity change absorbed by re-ceremony (M5) / re-audit (M6).
// Fixed 2-to-1 Merkle nodes use Compress (one permutation) instead. The capacity
// tag (safeparams.DeriveTag) is a compile-time constant since len(input) is
// known when Define runs, so no tag is computed in-circuit. See
// docs/M2R_POSEIDON2_ARITY.md §5.
func Poseidon(api frontend.API, input ...frontend.Variable) frontend.Variable {
	if len(input) == 0 {
		panic("Not supported input size")
	}

	perm, err := gnarkposeidon2.NewPoseidon2FromParameters(api, safeparams.Width, safeparams.RF, safeparams.RP)
	if err != nil {
		panic(err)
	}

	// State: rate lanes S[0..Rate) = 0, capacity lanes S[Rate..Width) = tag
	// (constants — len(input) is known at circuit-construction time).
	state := make([]frontend.Variable, safeparams.Width)
	for i := range state {
		state[i] = frontend.Variable(0)
	}
	tag := safeparams.DeriveTag(len(input))
	t0, t1 := tag[0], tag[1]
	state[safeparams.Rate] = &t0
	state[safeparams.Rate+1] = &t1

	// Absorb (add into rate lanes, permute when the rate fills); the tag binds
	// the length so no explicit padding is needed.
	pos := 0
	for _, v := range input {
		state[pos] = api.Add(state[pos], v)
		pos++
		if pos == safeparams.Rate {
			if err := perm.Permutation(state); err != nil {
				panic(err) // state length == Width by construction
			}
			pos = 0
		}
	}
	if pos > 0 {
		if err := perm.Permutation(state); err != nil {
			panic(err)
		}
	}

	// Squeeze one element.
	return state[0]
}
