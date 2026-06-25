package spec

import (
	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
)

// CreateUserOperation is the witness-side per-user batch entry for
// the t3 model.
type CreateUserOperation struct {
	BeforeAccountTreeRoot []byte
	AfterAccountTreeRoot  []byte
	Assets                []AccountAsset
	AccountIndex          uint32
	AccountIDHash         []byte
	AccountProof          [corespec.AccountTreeDepth][]byte
}

// BatchCreateUserWitness is the snapshot-shaped witness for one batch
// proof under the t3 model.
type BatchCreateUserWitness struct {
	BatchCommitment           []byte
	BeforeAccountTreeRoot     []byte
	AfterAccountTreeRoot      []byte
	BeforeCEXAssetsCommitment []byte
	AfterCEXAssetsCommitment  []byte

	BeforeCexAssets []CexAssetInfo
	CreateUserOps   []CreateUserOperation

	// Alpha carries the alpha-layer module's projected own inputs (M8
	// S3b-2b), populated by the witness builder from the alpha sidecar.
	// Empty (zero value) on the no-extension path — the prover then
	// assigns a zero AlphaInputs and circuit identity is unchanged. gob
	// round-trips the *big.Int values into the prover process.
	Alpha alpha.Values
}

// IsAccountAssetEmpty reports whether the per-user, per-asset 4-tuple
// has no balances of any kind.
func IsAccountAssetEmpty(a *AccountAsset) bool {
	return a.Equity == 0 && a.Debt == 0 && a.Collateral == 0
}

// CountNonEmptyAssets returns the number of non-empty AccountAssets.
func CountNonEmptyAssets(assets []AccountAsset) int {
	n := 0
	for i := range assets {
		if !IsAccountAssetEmpty(&assets[i]) {
			n++
		}
	}
	return n
}

// PickAssetCountTier returns the smallest tier value in `tiers` that
// is >= count, or 0 if no tier accommodates the count. `tiers` MUST
// be sorted ascending.
func PickAssetCountTier(count int, tiers []int) int {
	for _, v := range tiers {
		if count <= v {
			return v
		}
	}
	return 0
}
