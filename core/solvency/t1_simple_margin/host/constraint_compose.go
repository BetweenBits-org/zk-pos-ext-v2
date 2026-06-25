package host

import (
	"sort"
	"strings"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	t1spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// ComposeModules combines N T1 ConstraintModules into one (M8 S2 / G16,
// docs/M8 §4, module-architecture §2.3-2.5). The composite is itself a
// ConstraintModule so the circuit slot, registry, and Specialize handle
// it uniformly.
//
//   - ID() = constituent IDs sorted lexicographically and joined with "+".
//     N=1 returns that module's ID unchanged (identity); N=0 is the noop ID.
//   - Define() emits each member in the SAME sorted order, so the R1CS
//     bytes — and thus the ceremony (.pk/.vk) — are independent of the
//     argument order: {A,B} and {B,A} key to one artifact.
//
// Composition is add-only (each member only adds constraints). Members
// must have compatible assumed invariants; that check is a G16 review
// before a composite's ceremony, not enforced here.
//
// NOTE (S3b): every member currently receives the same `own` AlphaInputs.
// Per-member partitioning of alpha inputs arrives with the sidecar→witness
// projection slice; until then `own` is empty on the no-extension path.
func ComposeModules(members []t1spec.ConstraintModule) t1spec.ConstraintModule {
	sorted := make([]t1spec.ConstraintModule, len(members))
	copy(sorted, members)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].ID() < sorted[j].ID() })
	return compositeModule{members: sorted}
}

type compositeModule struct{ members []t1spec.ConstraintModule }

func (c compositeModule) ID() corespec.ConstraintModuleID {
	ids := make([]string, len(c.members))
	for i, m := range c.members {
		ids[i] = string(m.ID())
	}
	return corespec.ConstraintModuleID(strings.Join(ids, "+"))
}

func (c compositeModule) Define(api frontend.API, own alpha.AlphaInputs, ctx t1spec.ConstraintContext) error {
	for _, m := range c.members {
		if err := m.Define(api, own, ctx); err != nil {
			return err
		}
	}
	return nil
}
