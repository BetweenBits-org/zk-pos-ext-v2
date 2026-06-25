package host

import (
	"sort"
	"strings"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	t2spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t2_static_haircut_margin/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark/frontend"
)

// ComposeModules combines N T2 ConstraintModules into one (M8 S2 / G16).
// ID() = sorted constituent IDs joined with "+" (N=1 = identity); Define()
// emits members in the same sorted order, so the ceremony key is
// independent of argument order. Add-only; member invariant compatibility
// is a G16 review before ceremony. See t1's ComposeModules for the full
// contract (S3b per-member AlphaInputs note included).
func ComposeModules(members []t2spec.ConstraintModule) t2spec.ConstraintModule {
	sorted := make([]t2spec.ConstraintModule, len(members))
	copy(sorted, members)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].ID() < sorted[j].ID() })
	return compositeModule{members: sorted}
}

type compositeModule struct{ members []t2spec.ConstraintModule }

func (c compositeModule) ID() corespec.ConstraintModuleID {
	ids := make([]string, len(c.members))
	for i, m := range c.members {
		ids[i] = string(m.ID())
	}
	return corespec.ConstraintModuleID(strings.Join(ids, "+"))
}

func (c compositeModule) Define(api frontend.API, own alpha.AlphaInputs, ctx t2spec.ConstraintContext) error {
	for _, m := range c.members {
		if err := m.Define(api, own, ctx); err != nil {
			return err
		}
	}
	return nil
}
