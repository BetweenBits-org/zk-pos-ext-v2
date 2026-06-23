package poseidon

import (
	"errors"
	"hash"
	"math/big"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	poseidon2 "github.com/consensys/gnark-crypto/ecc/bn254/fr/poseidon2"
)

// compressPerm is the upstream Poseidon2 width-2 permutation (default
// parameters: width 2 / rf 6 / rp 50) used for Merkle 2-to-1 compression.
// (*Permutation).Compress mutates only a local buffer, so a single shared
// instance is safe for concurrent use.
var compressPerm = poseidon2.NewDefaultPermutation()

// Compress is the engine's Merkle 2-to-1 one-way compression function
// (M2-revision, v2 sovereign line): the upstream Poseidon2 width-2 compression
//
//	Compress(left, right) = perm([left, right])[1] + right
//
// (Davies-Meyer style feed-forward), computed with a SINGLE permutation. It is
// the host counterpart of the in-circuit core/circuit/poseidon.Compressor and
// produces byte-identical results (both call the same upstream width-2
// permutation), so a host-built Merkle tree root equals what the circuit folds
// from the same siblings.
//
// This replaces the M2 rate-1 Merkle-Damgard hashing of 2-to-1 nodes (two
// permutations per node) — see docs/M2R_POSEIDON2_ARITY.md §4. Compress is used
// ONLY for fixed 2-to-1 Merkle nodes (account SMT, verifier Merkle path); every
// other hash goes through the variable-length SAFE sponge (Poseidon).
//
// Do NOT change the construction or parameters — any change is a hash-identity
// change requiring re-ceremony + re-audit (G21).
func Compress(left, right *fr.Element) *fr.Element {
	lb := left.Bytes()
	rb := right.Bytes()
	out, err := compressPerm.Compress(lb[:], rb[:])
	if err != nil {
		// left/right are canonical field elements by construction, so the
		// upstream canonical-decode guard never fires here.
		panic(err)
	}
	var res fr.Element
	res.SetBytes(out)
	return &res
}

// compressHasher is a hash.Hash that buffers exactly two field-element blocks
// and returns their Compress on Sum. It is the hasher the account SMT
// (core/tree) installs for internal 2-to-1 nodes, so every internal node costs
// a single permutation instead of the M2 two-permutation Merkle-Damgard fold.
//
// The SMT always calls Reset, then Write(left), Write(right), then Sum — a pure
// 2-to-1 with no domain/prefix bytes (bnb-chain/zkbnb-smt hasher.go) — so this
// matches the in-circuit Compressor exactly. Sum panics on any block count
// other than two to catch unexpected non-2-to-1 use.
type compressHasher struct{ blocks [][]byte }

// NewCompressHasher returns a hash.Hash that folds exactly two field-element
// blocks with Compress. Used by core/tree for the account SMT's internal nodes.
func NewCompressHasher() hash.Hash { return &compressHasher{} }

// Reset clears the buffered blocks.
func (d *compressHasher) Reset() { d.blocks = d.blocks[:0] }

// Write buffers one field-element block. The block must encode a value less
// than the BN254 scalar modulus.
func (d *compressHasher) Write(p []byte) (int, error) {
	num := new(big.Int).SetBytes(p)
	if num.Cmp(fr.Modulus()) >= 0 {
		return 0, errors.New("poseidon: compress block exceeds modulus")
	}
	b := make([]byte, len(p))
	copy(b, p)
	d.blocks = append(d.blocks, b)
	return len(p), nil
}

// Sum folds the two buffered blocks with Compress and appends the digest to b.
// It flushes the buffer so the hasher can be reused (matching the streaming
// NewPoseidon hasher's behaviour).
func (d *compressHasher) Sum(b []byte) []byte {
	if len(d.blocks) != 2 {
		panic("poseidon: compress hasher requires exactly two blocks")
	}
	var l, r fr.Element
	l.SetBytes(d.blocks[0])
	r.SetBytes(d.blocks[1])
	out := Compress(&l, &r).Bytes()
	d.blocks = d.blocks[:0]
	return append(b, out[:]...)
}

// Size returns the digest size in bytes.
func (d *compressHasher) Size() int { return BlockSize }

// BlockSize returns the block size in bytes.
func (d *compressHasher) BlockSize() int { return BlockSize }
