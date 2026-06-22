package poseidon_test

import (
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"

	vp "github.com/BetweenBits-org/zk-pos-ext/core/poseidon"
)

// Known-answer vectors freezing the host Poseidon2 hash identity (M2). These
// values are the engine's account-leaf / SMT-node / commitment hash contract —
// any change here is a hash-identity change requiring re-ceremony + re-audit
// (G21). They deliberately differ from the M1 original-Poseidon vectors; the
// circuit KAT (core/circuit/poseidon) cross-checks the first against the
// in-circuit hasher so host==circuit stays frozen.
func mk(u uint64) *fr.Element { return new(fr.Element).SetUint64(u) }

var hostPoseidonKAT = []struct {
	in   []*fr.Element
	want string // decimal
}{
	{[]*fr.Element{mk(1), mk(2)}, "4443443265955166080716935670700081889283598504231460571509928329665379862364"},
	{[]*fr.Element{mk(0), mk(0), mk(0)}, "9289224863158494330721120939755508857328918736253634981188530476773697459667"},
	{[]*fr.Element{mk(123456789), mk(987654321), mk(555)}, "14337106944203884748956979194946946614259495444197777158969562485181058884902"},
}

func TestHostPoseidonKAT(t *testing.T) {
	for i, c := range hostPoseidonKAT {
		got := vp.Poseidon(c.in...)
		wantInt, ok := new(big.Int).SetString(c.want, 10)
		if !ok {
			t.Fatalf("KAT[%d]: bad expected literal", i)
		}
		var want fr.Element
		want.SetBigInt(wantInt)
		if !got.Equal(&want) {
			t.Fatalf("KAT[%d]: got %s want %s", i, got.String(), c.want)
		}
	}
}
