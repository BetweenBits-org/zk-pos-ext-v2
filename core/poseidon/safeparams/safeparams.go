// Package safeparams holds the parameters and capacity-tag derivation for the
// engine's Poseidon2 SAFE sponge (M2-revision, B-full). It is a pure package
// (math/big only) imported by BOTH the host hasher (core/poseidon) and the
// in-circuit hasher (core/circuit/poseidon), so the two implement the
// byte-identical sponge required for host==circuit.
//
// The sponge follows the SAFE framework (Sponge API for Field Elements, IACR
// ePrint 2023/522): the permutation's capacity lanes are initialized with a
// "tag" that binds the IO pattern (here: absorb L, squeeze 1) and a domain
// separator, which gives length-separation and removes the Merkle-Damgard
// length-extension/padding ambiguity without explicit padding bits. The
// permutation itself is upstream Poseidon2 over BN254 (ePrint 2023/323),
// reused verbatim — see docs/M2R_POSEIDON2_ARITY.md §5.
//
// The tag depends only on L (the input length, a compile-time constant for
// every engine hash) and fixed parameters, so DeriveTag is a pure function and
// the in-circuit sponge embeds the tag as constants — no in-circuit tag
// computation. Any change to these values is a hash-identity change requiring
// re-ceremony + re-audit (G21).
package safeparams

import "math/big"

const (
	// Width is the Poseidon2 permutation width (t). Width 16 uses the
	// upstream gnark-crypto hardcoded, audited round constants.
	Width = 16
	// RF is the number of full rounds for the width-16 instance.
	RF = 8
	// RP is the number of partial rounds for the width-16 instance.
	RP = 57
	// Capacity is the number of capacity lanes (c). c=2 gives the
	// conventional 128-bit security margin over the ~254-bit BN254 field
	// (2*128/floor(log2 p) ≈ 2 elements).
	Capacity = 2
	// Rate is the number of rate lanes (r = t - c) absorbed per permutation.
	Rate = Width - Capacity // 14

	// Domain is the engine's single global sponge domain separator. ASCII
	// "ZPR2" (zk-PoR Poseidon2). All sponge hashes share it; the public
	// Poseidon API is therefore unchanged across call sites. Each digest is
	// checked against a specific bound value, so per-family domains are not
	// required for soundness (see docs/M2R_POSEIDON2_ARITY.md §5.2).
	Domain = 0x5A505232 // "ZPR2"

	// squeezeWord encodes the fixed IO pattern's squeeze step (squeeze 1).
	squeezeWord = 0x00000001
	// absorbFlag is OR'd into the input length to mark the absorb step.
	absorbFlag = 0x80000000

	// maxLen bounds the encodable input length (the absorb word reserves the
	// top bit as the absorb flag).
	maxLen = absorbFlag - 1 // 2^31 - 1
)

// shift helpers for the injective tag packing.
var (
	two32 = new(big.Int).Lsh(big.NewInt(1), 32)
	two48 = new(big.Int).Lsh(big.NewInt(1), 48)
	two56 = new(big.Int).Lsh(big.NewInt(1), 56)
	two64 = new(big.Int).Lsh(big.NewInt(1), 64)
)

// DeriveTag returns the two capacity-lane initialization constants for a sponge
// hashing exactly L field elements (L >= 1) down to one output. The encoding is
// injective in (L, IO-pattern, domain, parameter set):
//
//	tag[0] = absorb_word + squeeze_word·2^32 + Domain·2^64
//	         where absorb_word = 0x80000000 | L,  squeeze_word = 1
//	tag[1] = Width + RF·2^16 + RP·2^32 + Capacity·2^48 + Rate·2^56
//
// tag[0] binds the IO pattern (one absorb of L, one squeeze) and the domain;
// tag[1] binds the parameter set so a different parameterization cannot collide.
// Both fit well under the BN254 modulus. Panics if L is out of range.
func DeriveTag(L int) [2]big.Int {
	if L < 1 || L > maxLen {
		panic("safeparams: input length out of range [1, 2^31-1]")
	}

	absorbWord := uint64(absorbFlag | uint32(L))

	// tag[0] = absorbWord + squeezeWord*2^32 + Domain*2^64
	var tag0 big.Int
	tag0.SetUint64(absorbWord)
	tag0.Add(&tag0, new(big.Int).Mul(big.NewInt(squeezeWord), two32))
	tag0.Add(&tag0, new(big.Int).Mul(big.NewInt(Domain), two64))

	// tag[1] = Width + RF*2^16 + RP*2^32 + Capacity*2^48 + Rate*2^56
	var tag1 big.Int
	tag1.SetUint64(Width)
	tag1.Add(&tag1, new(big.Int).Lsh(big.NewInt(RF), 16))
	tag1.Add(&tag1, new(big.Int).Mul(big.NewInt(RP), two32))
	tag1.Add(&tag1, new(big.Int).Mul(big.NewInt(Capacity), two48))
	tag1.Add(&tag1, new(big.Int).Mul(big.NewInt(Rate), two56))

	return [2]big.Int{tag0, tag1}
}
