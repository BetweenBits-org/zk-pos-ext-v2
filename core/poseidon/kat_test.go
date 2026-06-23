package poseidon_test

import (
	"math/big"
	"testing"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"

	vp "github.com/BetweenBits-org/zk-pos-ext/core/poseidon"
)

// Known-answer vectors freezing the host Poseidon2 SAFE-sponge hash identity
// (M2-revision). These values are the engine's account-leaf / commitment hash
// contract — any change here is a hash-identity change requiring re-ceremony +
// re-audit (G21). They deliberately differ from the M2 rate-1 Merkle-Damgard
// vectors; the circuit KAT (core/circuit/poseidon) cross-checks the first
// against the in-circuit sponge so host==circuit stays frozen. (Merkle 2-to-1
// nodes use Compress — see compress_test.go.)
func mk(u uint64) *fr.Element { return new(fr.Element).SetUint64(u) }

var hostPoseidonKAT = []struct {
	in   []*fr.Element
	want string // decimal
}{
	{[]*fr.Element{mk(1), mk(2)}, "1805360947960376545644094472034869394322795142972126159881195413188388053331"},
	{[]*fr.Element{mk(0), mk(0), mk(0)}, "12672312770679561010153613977784866963826344913134634777876501678672782592737"},
	{[]*fr.Element{mk(123456789), mk(987654321), mk(555)}, "289718689905058187338256373668215959515209380074736449762459041964102670654"},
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
