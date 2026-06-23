package poseidon_test

import (
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	upstream "github.com/consensys/gnark-crypto/ecc/bn254/fr/poseidon2"

	vp "github.com/BetweenBits-org/zk-pos-ext/core/poseidon"
	"github.com/BetweenBits-org/zk-pos-ext/core/poseidon/safeparams"
)

// traceSponge is an INDEPENDENT re-implementation of the SAFE sponge from the
// docs/M2R_POSEIDON2_ARITY.md §5 spec, written from the prose rather than
// reusing core/poseidon's production loop. It anchors the production hasher to
// the written specification: width-16 permutation, capacity = DeriveTag, absorb
// (add into rate lanes, permute when full), final permute on a partial chunk,
// squeeze S[0]. If the production Poseidon and this trace disagree, either the
// code or the spec drifted.
func traceSponge(t *testing.T, input []*fr.Element) *fr.Element {
	t.Helper()
	const (
		width = 16
		rate  = 14
	)
	perm := upstream.NewPermutation(width, 8, 57)

	state := make([]fr.Element, width)
	tag := safeparams.DeriveTag(len(input))
	// capacity lanes are the last two (indices 14, 15)
	state[14].SetBigInt(&tag[0])
	state[15].SetBigInt(&tag[1])

	count := 0
	for _, x := range input {
		// overwrite vs add: spec uses add; rate lanes start at 0 so the first
		// chunk's add is an assignment, later chunks add onto perm output.
		state[count].Add(&state[count], x)
		count++
		if count == rate {
			if err := perm.Permutation(state); err != nil {
				t.Fatalf("perm: %v", err)
			}
			count = 0
		}
	}
	if count != 0 {
		if err := perm.Permutation(state); err != nil {
			t.Fatalf("perm: %v", err)
		}
	}
	out := state[0]
	return &out
}

// TestSpongeMatchesSAFETrace proves the production host sponge equals the
// independent spec trace for arities spanning the chunk boundaries.
func TestSpongeMatchesSAFETrace(t *testing.T) {
	for _, n := range []int{1, 4, 5, 13, 14, 15, 16, 28, 29, 50} {
		in := make([]*fr.Element, n)
		for i := range in {
			in[i] = new(fr.Element).SetUint64(uint64(i*7 + 1))
		}
		got := vp.Poseidon(in...)
		want := traceSponge(t, in)
		if !got.Equal(want) {
			t.Fatalf("arity %d: production sponge %s != SAFE trace %s", n, got.String(), want.String())
		}
	}
}

// TestDeriveTagInjective checks the capacity tag is distinct for distinct input
// lengths (the length-separation property the SAFE tag provides in place of
// Merkle-Damgard padding). It also confirms tag[1] (parameter-set binding) is
// length-independent.
func TestDeriveTagInjective(t *testing.T) {
	seen := map[string]int{}
	var tag1Ref *big.Int
	for _, L := range []int{1, 2, 3, 14, 15, 100, 1000, 1<<31 - 1} {
		tag := safeparams.DeriveTag(L)
		key := tag[0].String()
		if prev, ok := seen[key]; ok {
			t.Fatalf("tag[0] collision: L=%d and L=%d both give %s", prev, L, key)
		}
		seen[key] = L
		if tag1Ref == nil {
			tag1Ref = new(big.Int).Set(&tag[1])
		} else if tag1Ref.Cmp(&tag[1]) != 0 {
			t.Fatalf("L=%d: tag[1] (param-set binding) must be length-independent", L)
		}
	}
}
