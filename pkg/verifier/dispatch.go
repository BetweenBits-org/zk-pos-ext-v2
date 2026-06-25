// Model dispatch helpers. The verifier is model-blind in its outer
// loop; per-model logic (CEX commitment build, public-witness
// construction, user-leaf reconstruction) is reached through these
// three switch funnels. Adding a new solvency model means adding a
// case here plus the matching <model>/host runner — nothing else in
// this package changes.

package verifier

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	corehost "github.com/BetweenBits-org/zk-pos-ext/core/host"
	"github.com/BetweenBits-org/zk-pos-ext/core/io/vfs"
	t1host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/host"
	t2host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t2_static_haircut_margin/host"
	t3host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/host"
	t4host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t4_tiered_haircut_margin_3pool/host"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	"github.com/consensys/gnark/backend/witness"
)

// dispatchBuildCexCommitments routes raw CexAssetsInfo through the
// model's typed unmarshal + commitment computation.
func dispatchBuildCexCommitments(model corespec.SolvencyModelID, raw json.RawMessage, capacity int) (empty, final []byte, err error) {
	switch model {
	case "t1_simple_margin":
		return t1host.BuildCexCommitments(raw, capacity)
	case "t2_static_haircut_margin":
		return t2host.BuildCexCommitments(raw, capacity)
	case "t3_tiered_haircut_margin_1pool":
		return t3host.BuildCexCommitments(raw, capacity)
	case "t4_tiered_haircut_margin_3pool":
		return t4host.BuildCexCommitments(raw, capacity)
	default:
		return nil, nil, fmt.Errorf("verifier: unsupported model %q", model)
	}
}

// dispatchNewVerifyPublicWitness builds the model-specific public
// witness for groth16.Verify. alphaPublic carries the module's public
// alpha params (M8 §4); empty (zero Values) on the no-extension path.
func dispatchNewVerifyPublicWitness(model corespec.SolvencyModelID, batchCommitment []byte, alphaPublic alpha.Values) (witness.Witness, error) {
	switch model {
	case "t1_simple_margin":
		return t1host.NewVerifyPublicWitness(batchCommitment, alphaPublic)
	case "t2_static_haircut_margin":
		return t2host.NewVerifyPublicWitness(batchCommitment, alphaPublic)
	case "t3_tiered_haircut_margin_1pool":
		return t3host.NewVerifyPublicWitness(batchCommitment, alphaPublic)
	case "t4_tiered_haircut_margin_3pool":
		return t4host.NewVerifyPublicWitness(batchCommitment, alphaPublic)
	default:
		return nil, fmt.Errorf("verifier: unsupported model %q", model)
	}
}

// dispatchModuleShape resolves the alpha-layer module's AlphaShape via the
// model's host registry (the same authority keygen sized the circuit from).
// moduleID MUST be non-empty and registered or NewConstraintModule panics;
// a module that carries no own inputs is not alpha.Shaped → zero shape.
func dispatchModuleShape(model corespec.SolvencyModelID, moduleID string) alpha.AlphaShape {
	var mod any
	switch model {
	case "t1_simple_margin":
		mod = t1host.NewConstraintModule(moduleID)
	case "t2_static_haircut_margin":
		mod = t2host.NewConstraintModule(moduleID)
	case "t3_tiered_haircut_margin_1pool":
		mod = t3host.NewConstraintModule(moduleID)
	case "t4_tiered_haircut_margin_3pool":
		mod = t4host.NewConstraintModule(moduleID)
	default:
		return alpha.AlphaShape{}
	}
	if sh, ok := mod.(alpha.Shaped); ok {
		return sh.Shape()
	}
	return alpha.AlphaShape{}
}

// dispatchVerifyUserInclusion runs the model-typed user-leaf
// reconstruction + Merkle inclusion check. The user-config bytes are
// read by the caller (cmd/verifier) via a vfs.ByteSource and threaded
// in, so the runners stay IO-free.
func dispatchVerifyUserInclusion(model corespec.SolvencyModelID, plan *corehost.VerifierPlan, userConfigBytes []byte) error {
	switch model {
	case "t1_simple_margin":
		return t1host.VerifyUserInclusion(plan, userConfigBytes)
	case "t2_static_haircut_margin":
		return t2host.VerifyUserInclusion(plan, userConfigBytes)
	case "t3_tiered_haircut_margin_1pool":
		return t3host.VerifyUserInclusion(plan, userConfigBytes)
	case "t4_tiered_haircut_margin_3pool":
		return t4host.VerifyUserInclusion(plan, userConfigBytes)
	default:
		return fmt.Errorf("verifier: unsupported model %q", model)
	}
}

// loadVerifyingKey streams a groth16 BN254 verifying key from the
// injected vfs.KeyOpener. The opener joins the logical stem against its
// directory and the ".vk" extension; gnark reads straight from the
// stream. osvfs is stateless/goroutine-safe, so concurrent loads across
// the verify worker pool are fine.
func loadVerifyingKey(ctx context.Context, keys vfs.KeyOpener, stem string) (groth16.VerifyingKey, error) {
	r, err := keys.Open(ctx, stem, ".vk")
	if err != nil {
		return nil, err
	}
	defer r.Close()
	vk := groth16.NewVerifyingKey(ecc.BN254)
	if _, err := vk.ReadFrom(r); err != nil {
		return nil, err
	}
	return vk, nil
}
