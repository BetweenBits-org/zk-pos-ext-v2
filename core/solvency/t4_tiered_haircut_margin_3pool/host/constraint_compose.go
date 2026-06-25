package host

import (
	"sort"
	"strings"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	t4spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t4_tiered_haircut_margin_3pool/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// ComposeModules combines N T4 ConstraintModules into one (M8 S2 / G16).
// ID() = sorted constituent IDs joined with "+" (N=1 = identity); Define()
// emits members in the same sorted order, so the ceremony key is
// independent of argument order. Add-only; member invariant compatibility
// is a G16 review before ceremony. See t1's ComposeModules for the full
// contract (S3b per-member AlphaInputs note included).
func ComposeModules(members []t4spec.ConstraintModule) t4spec.ConstraintModule {
	sorted := make([]t4spec.ConstraintModule, len(members))
	copy(sorted, members)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].ID() < sorted[j].ID() })
	return compositeModule{members: sorted}
}

type compositeModule struct{ members []t4spec.ConstraintModule }

func (c compositeModule) ID() corespec.ConstraintModuleID {
	ids := make([]string, len(c.members))
	for i, m := range c.members {
		ids[i] = string(m.ID())
	}
	return corespec.ConstraintModuleID(strings.Join(ids, "+"))
}

func (c compositeModule) Define(api frontend.API, own alpha.AlphaInputs, ctx t4spec.ConstraintContext) error {
	for _, m := range c.members {
		if err := m.Define(api, own, ctx); err != nil {
			return err
		}
	}
	return nil
}
