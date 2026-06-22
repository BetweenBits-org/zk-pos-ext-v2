package circuit

import (
	"math/big"
)

// AssertLessOrEqual constrains v <= bound, where both v and bound are
// assumed to already be range-checked to maxBits (the caller's
// responsibility — the engine's comparison sites range-check their operands
// before comparing). This is the sovereign re-home of the bnb-fork
// frontend extension api.AssertIsLessOrEqualNOp(v, bound, maxBits, true):
// a faithful, semantics-preserving 1:1 port using only standard gnark
// primitives, so the engine no longer depends on a fork-specific API.
//
// Encoding (identical to the fork): with c = 2^maxBits,
//
//	res = v + c - bound - 1
//	if v <= bound: res in [0, 2^maxBits - 1]      -> bit maxBits == 0
//	if v >  bound: res in [2^maxBits, 2^(maxBits+1)-2] -> bit maxBits == 1
//
// so asserting the top bit is 0 enforces v <= bound. Soundness rests on the
// same precondition the fork's omitRangeCheck=true path relied on.
//
// NOTE (M3 seam): the COGS optimization (~46% fewer constraints) replaces
// this body with r.Check(api.Sub(bound, v), maxBits) — a single rangecheck
// of the difference, equivalent under the same precondition. That change is
// soundness-sensitive (per-site precondition + direction audit) and is
// deferred to M3 (PRODUCTION_ROADMAP §3, docs/M0_DERISK_REPORT.md §4).
func AssertLessOrEqual(api API, v, bound Variable, maxBits int) {
	c := new(big.Int).Lsh(big.NewInt(1), uint(maxBits)) // 2^maxBits
	res := api.Sub(api.Add(v, c), bound, 1)             // v + 2^maxBits - bound - 1
	resBits := api.ToBinary(res, maxBits+1)
	api.AssertIsEqual(resBits[maxBits], 0)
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
