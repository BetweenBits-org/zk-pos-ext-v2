package alpha_test

import (
	"testing"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
)

// demoMod is a universal module that constrains its OWN public input
// (own.Public[0] == 42) and ignores the base view — the minimal proof that
// AlphaInputs flow as witness into a module's Define and become real
// constraints (M8 S3b, axis ① generic-alpha).
type demoMod struct{}

func (demoMod) ID() corespec.ConstraintModuleID { return "demo.public_eq_42_v1" }
func (demoMod) Shape() alpha.AlphaShape          { return alpha.AlphaShape{NbPublic: 1} }
func (demoMod) Define(api frontend.API, own alpha.AlphaInputs, _ alpha.UniversalBase) error {
	api.AssertIsEqual(own.Public[0], 42)
	return nil
}

// probeCircuit isolates the AlphaInputs witness mechanism: it carries an
// AlphaInputs field and hands it to the module as `own`.
type probeCircuit struct {
	Alpha alpha.AlphaInputs
}

func (c *probeCircuit) Define(api frontend.API) error {
	return demoMod{}.Define(api, c.Alpha, nil)
}

// TestAlphaInputs_OwnPublicConstrainsWitness proves the S3b chain: a
// module's declared Shape sizes the AlphaInputs witness, and a value
// assigned to own.Public flows into the constraint — a correct value
// satisfies the system, a wrong one does not.
func TestAlphaInputs_OwnPublicConstrainsWitness(t *testing.T) {
	field := ecc.BN254.ScalarField()
	circuit := &probeCircuit{Alpha: alpha.MakeInputs(demoMod{}.Shape(), 0, 0)}
	cs, err := frontend.Compile(field, r1cs.NewBuilder, circuit)
	if err != nil {
		t.Fatalf("compile: %v", err)
	}

	good := &probeCircuit{Alpha: alpha.AlphaInputs{Public: []frontend.Variable{42}}}
	gw, err := frontend.NewWitness(good, field)
	if err != nil {
		t.Fatalf("witness(good): %v", err)
	}
	if err := cs.IsSolved(gw); err != nil {
		t.Errorf("own.Public[0]=42 must satisfy the module constraint: %v", err)
	}

	bad := &probeCircuit{Alpha: alpha.AlphaInputs{Public: []frontend.Variable{43}}}
	bw, err := frontend.NewWitness(bad, field)
	if err != nil {
		t.Fatalf("witness(bad): %v", err)
	}
	if err := cs.IsSolved(bw); err == nil {
		t.Error("own.Public[0]=43 must violate the module constraint")
	}
}
