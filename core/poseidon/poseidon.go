package poseidon

import (
	"errors"
	"hash"
	"math/big"

	"github.com/BetweenBits-org/zk-pos-ext/core/poseidon/safeparams"
	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	poseidon2 "github.com/consensys/gnark-crypto/ecc/bn254/fr/poseidon2"
)

const (
	BlockSize = fr.Bytes // BlockSize size that poseidon consumes
)

// spongePerm is the upstream Poseidon2 width-16 permutation backing the SAFE
// sponge. (*Permutation).Permutation mutates only its argument slice, not the
// instance, so a single shared instance is safe for concurrent use.
var spongePerm = poseidon2.NewPermutation(safeparams.Width, safeparams.RF, safeparams.RP)

// Poseidon hashes the input field elements with the engine's Poseidon2 SAFE
// sponge over BN254 (width 16, capacity 2, rate 14). It is byte-identical to
// the in-circuit hasher in core/circuit/poseidon (TestEnginePoseidonArities),
// so a host-computed digest equals what the circuit reconstructs from the same
// inputs.
//
// M2-revision (v2 sovereign line) replaced the M2 rate-1 Merkle-Damgard hasher
// (one permutation per input, which inflated hashing ~2x and cancelled the M3
// reformulation) with this arity-adaptive SAFE sponge — a deliberate
// hash-identity change absorbed by re-ceremony (M5) / re-audit (M6). Fixed
// 2-to-1 Merkle nodes use Compress instead (one permutation). See
// docs/M2R_POSEIDON2_ARITY.md. Do NOT change the construction or parameters
// here without treating it as a hash-identity change.
func Poseidon(input ...*fr.Element) *fr.Element {
	if len(input) == 0 {
		panic("No support for dummy input")
	}

	// State: rate lanes S[0..Rate) = 0, capacity lanes S[Rate..Width) = tag.
	state := make([]fr.Element, safeparams.Width)
	tag := safeparams.DeriveTag(len(input))
	state[safeparams.Rate].SetBigInt(&tag[0])
	state[safeparams.Rate+1].SetBigInt(&tag[1])

	// Absorb: add each element into the next rate lane, permuting whenever the
	// rate fills. The tag encodes the length, so no explicit padding is needed.
	pos := 0
	for _, e := range input {
		state[pos].Add(&state[pos], e)
		pos++
		if pos == safeparams.Rate {
			if err := spongePerm.Permutation(state); err != nil {
				panic(err) // state length == Width by construction
			}
			pos = 0
		}
	}
	// Final permutation for a partial last chunk (skipped when len is a
	// multiple of Rate, which already permuted on the last full chunk).
	if pos > 0 {
		if err := spongePerm.Permutation(state); err != nil {
			panic(err)
		}
	}

	// Squeeze one element.
	out := state[0]
	return &out
}

// PoseidonBytes hashes byte-encoded field elements (each must be < modulus),
// returning the digest bytes. Element conversion + the modulus guard are
// preserved from the original host hasher; only the underlying permutation
// changed to Poseidon2 (via Poseidon).
func PoseidonBytes(input ...[]byte) []byte {
	inputElements := make([]*fr.Element, len(input))
	for i, ele := range input {
		num := new(big.Int).SetBytes(ele)
		if num.Cmp(fr.Modulus()) >= 0 {
			panic("not support bytes bigger than modulus")
		}
		e := fr.Element{0, 0, 0, 0}
		e.SetBigInt(num)
		inputElements[i] = &e
	}
	res := Poseidon(inputElements...).Bytes()
	return res[:]
}

type digest struct {
	h    fr.Element
	data [][]byte // data to hash
}

// NewPoseidon returns a streaming hash.Hash that buffers written field-element
// blocks and folds them with Poseidon (Poseidon2) on Sum. Behaviour is
// unchanged from the original host hasher (Sum flushes the buffer so the
// hasher can be reused, e.g. by the Merkle-proof loop).
func NewPoseidon() hash.Hash {
	d := new(digest)
	d.Reset()
	return d
}

// Reset resets the Hash to its initial state.
func (d *digest) Reset() {
	d.data = nil
	d.h = fr.Element{0, 0, 0, 0}
}

// Only receive byte slice less than fr.Modulus()
func (d *digest) Write(p []byte) (n int, err error) {
	n = len(p)
	num := new(big.Int).SetBytes(p)
	if num.Cmp(fr.Modulus()) >= 0 {
		return 0, errors.New("not support bytes bigger than modulus")
	}
	d.data = append(d.data, p)
	return n, nil
}

func (d *digest) Size() int {
	return BlockSize
}

// BlockSize returns the number of bytes Sum will return.
func (d *digest) BlockSize() int {
	return BlockSize
}

// Sum appends the current hash to b and returns the resulting slice.
// It does not change the underlying hash state.
func (d *digest) Sum(b []byte) []byte {
	e := fr.Element{0, 0, 0, 0}
	e.SetBigInt(new(big.Int).SetBytes(PoseidonBytes(d.data...)))
	d.h = e
	d.data = nil // flush the data already hashed
	hash := d.h.Bytes()
	b = append(b, hash[:]...)
	return b
}
