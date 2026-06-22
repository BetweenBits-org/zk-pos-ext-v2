package circuit

import (
	"math/big"

	"github.com/consensys/gnark/frontend"
)

// AssertLessOrEqual constrains v <= bound, where v and bound are assumed
// already range-checked to maxBits (the caller's responsibility — the
// engine's comparison sites range-check their operands before comparing).
//
// M3 reformulation: v <= bound  ⟺  rangecheck(bound - v, maxBits) under the
// precondition v,bound ∈ [0,2^maxBits). If v <= bound, bound-v ∈ [0,2^maxBits)
// and the rangecheck passes; if v > bound, bound-v wraps to ≈ p-(v-bound) ≫
// 2^maxBits and the rangecheck fails. The direction (bound-v, NOT v-bound) is
// the soundness crux — verified by TestAssertLessOrEqual. This is ~7-9× cheaper
// than the bit-decomposition comparator it replaces, under the SAME
// precondition the fork's omitRangeCheck=true path relied on
// (docs/M3_REFORMULATION.md §0/§2-P1).
//
// r must be the circuit's shared rangechecker (one rangecheck.New(api) per
// circuit) so the commit-based lookup table amortizes; never pass a fresh one.
func AssertLessOrEqual(api API, r frontend.Rangechecker, v, bound Variable, maxBits int) {
	r.Check(api.Sub(bound, v), maxBits)
}

// Cmp returns the three-way comparison of i1 and i2 (assumed range-checked
// to maxBits by the caller): 0 if i1 == i2, 1 if i1 > i2, -1 if i1 < i2.
// Sovereign re-home of the bnb-fork extension api.CmpNOp(i1, i2, maxBits,
// true) — a faithful 1:1 port using standard gnark primitives.
//
// Encoding (identical to the fork): with c = 2^maxBits,
//
//	res    = i1 + c - i2
//	bit maxBits of res is 1 iff i1 > i2 (when i1 != i2)
//
// The IsZero on (i1 - i2) selects the equality case. This is the one
// comparison shape that is NOT a single-rangecheck reformulation target
// (it returns a value consumed downstream — see the sentinel-tier sites
// t4/t3 utils); its M3 optimization needs a dedicated per-site audit.
func Cmp(api API, i1, i2 Variable, maxBits int) Variable {
	c := new(big.Int).Lsh(big.NewInt(1), uint(maxBits)) // 2^maxBits
	isEqual := api.IsZero(api.Sub(i1, i2))
	res := api.Sub(api.Add(i1, c), i2) // i1 + 2^maxBits - i2
	resBits := api.ToBinary(res, maxBits+1)
	return api.Select(isEqual, 0, api.Select(resBits[maxBits], 1, -1))
}
