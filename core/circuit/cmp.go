package circuit

import (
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

// AssertLess constrains a < b (strict), where a and b are assumed already
// range-checked to maxBits by the caller.
//
// M3 reformulation: a < b  ⟺  a ≤ b-1  ⟺  rangecheck(b - a - 1, maxBits) under
// the precondition a,b ∈ [0,2^maxBits). The -1 makes it strict: if a == b then
// b-a-1 = -1 wraps below 0 and the rangecheck fails; if a > b it wraps further.
// This replaces the 3-way Cmp at the strictly-increasing asset-ordering sites
// (which asserted Cmp(next,cur)==1). See docs/M3_REFORMULATION.md §2-P2.
//
// r must be the circuit's shared rangechecker (see AssertLessOrEqual).
func AssertLess(api API, r frontend.Rangechecker, a, b Variable, maxBits int) {
	r.Check(api.Sub(b, a, 1), maxBits)
}
