package poseidon_test

import (
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"

	vp "github.com/BetweenBits-org/zk-pos-ext/core/poseidon"
)

// Known-answer vectors freezing the host original-Poseidon hash identity.
// Generated from the vendored hasher and verified byte-identical to the
// bnb-chain fork at vendoring time (M1 slice 2). These values are the engine's
// account-leaf / SMT-node / commitment hash contract — any change here is a
// hash-identity change requiring re-ceremony + re-audit (G21). The M2
// Poseidon2 migration will deliberately replace these vectors.
func mk(u uint64) *fr.Element { return new(fr.Element).SetUint64(u) }

var hostPoseidonKAT = []struct {
	in   []*fr.Element
	want string // decimal
}{
	{[]*fr.Element{mk(1), mk(2)}, "7142104613055408817911962100316808866448378443474503659992478482890339429929"},
	{[]*fr.Element{mk(0), mk(0), mk(0)}, "17768273200467269691696191901389126520069745877826494955630904743826040320364"},
	{[]*fr.Element{mk(123456789), mk(987654321), mk(555)}, "2835525777435465910823229710079050029931148799514577294275425827249914124296"},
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
