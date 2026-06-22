package poseidon

import (
	"errors"
	"hash"
	"math/big"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	poseidon2 "github.com/consensys/gnark-crypto/ecc/bn254/fr/poseidon2"
)

const (
	BlockSize = fr.Bytes // BlockSize size that poseidon consumes
)

// Poseidon hashes the input field elements with Poseidon2 over BN254 using the
// Merkle-Damgard construction (upstream default parameters: width 2 / rf 6 /
// rp 50, initial state 0). It is byte-identical to the in-circuit hasher in
// core/circuit/poseidon (TestPoseidon2HostMatchesCircuit), so a host-computed
// digest equals what the circuit reconstructs from the same inputs.
//
// M2 (v2 sovereign line) replaced the original single-permutation Poseidon
// with Poseidon2 — a deliberate hash-identity change for the account-leaf /
// SMT-node / batch-commitment hashes, absorbed by re-ceremony (M5) and
// re-audit (M6). See docs/M2_POSEIDON2.md. Do NOT change the construction or
// parameters here without treating it as a hash-identity change.
func Poseidon(input ...*fr.Element) *fr.Element {
	if len(input) == 0 {
		panic("No support for dummy input")
	}
	h := poseidon2.NewMerkleDamgardHasher()
	for _, e := range input {
		b := e.Marshal()
		// MerkleDamgardHasher.Write never errors for fr.Bytes-sized blocks.
		_, _ = h.Write(b)
	}
	var out fr.Element
	out.SetBytes(h.Sum(nil))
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
