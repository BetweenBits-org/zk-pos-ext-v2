package host_test

import (
	"testing"

	t1host "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/host"
	t1spec "github.com/BetweenBits-org/zk-pos-ext/core/solvency/t1_simple_margin/spec"
)

// TestComposeModules_IDSortedJoinAndIdentity locks the composite ID
// contract (M8 §4 / module-architecture §2.4): sorted constituent IDs
// joined with "+", order-independent (so {A,B} and {B,A} key to one
// ceremony artifact), N=1 = identity, N=0 = noop id. fakeModule is shared
// with constraint_registry_test.go in this package. Define's sorted emit
// uses the same sorted slice as ID, so ordering here implies emit order.
func TestComposeModules_IDSortedJoinAndIdentity(t *testing.T) {
	a := fakeModule{id: "business.spot_only_v1"}
	b := fakeModule{id: "regulator.kr.user_limit_v1"}
	const want = "business.spot_only_v1+regulator.kr.user_limit_v1"

	if got := string(t1host.ComposeModules([]t1spec.ConstraintModule{a, b}).ID()); got != want {
		t.Errorf("Compose(a,b).ID() = %q, want %q", got, want)
	}
	if got := string(t1host.ComposeModules([]t1spec.ConstraintModule{b, a}).ID()); got != want {
		t.Errorf("Compose(b,a).ID() = %q, want %q (must be order-independent)", got, want)
	}
	if got := string(t1host.ComposeModules([]t1spec.ConstraintModule{a}).ID()); got != string(a.ID()) {
		t.Errorf("Compose(a).ID() = %q, want identity %q", got, a.ID())
	}
	if got := string(t1host.ComposeModules(nil).ID()); got != "" {
		t.Errorf("Compose(nil).ID() = %q, want %q (empty composition = noop id)", got, "")
	}
}
