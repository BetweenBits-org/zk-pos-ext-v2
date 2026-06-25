package host

import (
	"fmt"
	"sort"
	"sync"

	t3spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t3_tiered_haircut_margin_1pool/spec"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
)

// ConstraintModuleFactory constructs a T3 ConstraintModule. Stateless
// factories registered at build time via init().
type ConstraintModuleFactory func() t3spec.ConstraintModule

// Constraint module registry (T3 — M8 S1, mirrors t1/t4 G17 shape).
//
// Added in M8 S1 to make the registry uniform across the 4-model
// catalog (t2/t3 previously had the circuit-side slot but no host-side
// registry/noop). The empty-id branch (corespec.NoExtensionID) returns
// the universal T3 noop without a lookup.
var (
	constraintRegistryMu sync.RWMutex
	constraintRegistry   = map[string]ConstraintModuleFactory{}
)

// RegisterConstraintModule adds (moduleID → factory). Panics on empty
// id, nil factory, or duplicate registration.
func RegisterConstraintModule(moduleID string, factory ConstraintModuleFactory) {
	if moduleID == "" {
		panic("t3_tiered_haircut_margin_1pool/host: RegisterConstraintModule called with empty module id")
	}
	if factory == nil {
		panic("t3_tiered_haircut_margin_1pool/host: RegisterConstraintModule(" + moduleID + ") called with nil factory")
	}
	constraintRegistryMu.Lock()
	defer constraintRegistryMu.Unlock()
	if _, dup := constraintRegistry[moduleID]; dup {
		panic("t3_tiered_haircut_margin_1pool/host: constraint module " + moduleID + " registered twice")
	}
	constraintRegistry[moduleID] = factory
}

// NewConstraintModule returns the T3 ConstraintModule for the given
// moduleID. Empty ID returns the engine-default noop without a lookup.
// Non-empty IDs MUST be registered or the call panics.
func NewConstraintModule(moduleID string) t3spec.ConstraintModule {
	if moduleID == corespec.NoExtensionID {
		return NewNoopConstraint()
	}
	constraintRegistryMu.RLock()
	factory, ok := constraintRegistry[moduleID]
	constraintRegistryMu.RUnlock()
	if !ok {
		panic(fmt.Sprintf("t3_tiered_haircut_margin_1pool/host: constraint module %q is not registered (known: %v)",
			moduleID, RegisteredConstraintModules()))
	}
	mod := factory()
	if got := string(mod.ID()); got != moduleID {
		panic(fmt.Sprintf(
			"t3_tiered_haircut_margin_1pool/host: module %q factory returned module whose ID()=%q",
			moduleID, got))
	}
	return mod
}

// RegisteredConstraintModules returns the sorted list of non-noop
// module IDs currently in the registry.
func RegisteredConstraintModules() []string {
	constraintRegistryMu.RLock()
	defer constraintRegistryMu.RUnlock()
	out := make([]string, 0, len(constraintRegistry))
	for k := range constraintRegistry {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
