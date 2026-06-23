package poseidon_test

import (
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"

	vp "github.com/BetweenBits-org/zk-pos-ext/core/poseidon"
)

// compressKAT freezes the host Merkle 2-to-1 compression identity (M2-revision).
// Compress(left,right) = upstream Poseidon2 width-2 perm([left,right])[1]+right.
// Any change here is a hash-identity change requiring re-ceremony + re-audit
// (G21); the circuit guard (core/circuit) cross-checks host==circuit.
var compressKAT = []struct {
	l, r uint64
	want string // decimal
}{
	{1, 2, "1313337560616139085277676701856612540166622156368305732529371734734451176752"},
	{0, 0, "18622970401557034651033185129330286139447343337105683528700775943440799145467"},
}

func TestCompressKAT(t *testing.T) {
	for i, c := range compressKAT {
		got := vp.Compress(new(fr.Element).SetUint64(c.l), new(fr.Element).SetUint64(c.r))
		wantInt, ok := new(big.Int).SetString(c.want, 10)
		if !ok {
			t.Fatalf("KAT[%d]: bad expected literal", i)
		}
		var want fr.Element
		want.SetBigInt(wantInt)
		if !got.Equal(&want) {
			t.Fatalf("KAT[%d]: Compress(%d,%d) got %s want %s", i, c.l, c.r, got.String(), c.want)
		}
	}
}

// TestCompressHasherMatchesCompress checks the SMT hasher (NewCompressHasher:
// Write(left), Write(right), Sum) returns exactly Compress(left,right). This is
// the contract the account SMT (core/tree) relies on for internal 2-to-1 nodes.
func TestCompressHasherMatchesCompress(t *testing.T) {
	cases := [][2]uint64{{1, 2}, {0, 0}, {123456789, 987654321}}
	for _, c := range cases {
		var l, r fr.Element
		l.SetUint64(c[0])
		r.SetUint64(c[1])
		lb := l.Bytes()
		rb := r.Bytes()

		h := vp.NewCompressHasher()
		h.Write(lb[:])
		h.Write(rb[:])
		viaHasher := h.Sum(nil)

		want := vp.Compress(&l, &r).Bytes()
		if string(viaHasher) != string(want[:]) {
			t.Fatalf("hasher(%d,%d)=%x != Compress=%x", c[0], c[1], viaHasher, want)
		}
	}
}
