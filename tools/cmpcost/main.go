// Command cmpcost measures the per-operation R1CS constraint cost of the
// engine's sovereign comparison primitives (core/circuit.AssertLessOrEqual /
// Cmp) vs the rangecheck reformulation, on the upstream gnark v0.15 stack
// (M0 spike C: COGS lever of the M3 comparator rework).
//
// It compiles a circuit of N identical ops at two N values and reports the
// marginal per-op cost (slope), isolating it from fixed overhead.
//
//	go run ./tools/cmpcost -op leq64 -n 1000
//
// OPS/measurement tooling, not engine.
package main

import (
	"flag"
	"fmt"
	"log"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	"github.com/consensys/gnark/std/rangecheck"

	corecircuit "github.com/BetweenBits-org/zk-pos-ext/core/circuit"
)

type opCircuit struct {
	A  []frontend.Variable
	B  []frontend.Variable
	op string
}

func (c *opCircuit) Define(api frontend.API) error {
	switch c.op {
	case "leq64": // AssertLessOrEqual(a,b,64) — T4's per-asset/per-user ≤ check
		r := rangecheck.New(api)
		for i := range c.A {
			corecircuit.AssertLessOrEqual(api, r, c.A[i], c.B[i], 64)
		}
	case "cmp16": // AssertLess(a,b,16) — T4's strictly-increasing AssetIndex check
		r := rangecheck.New(api)
		for i := range c.A {
			corecircuit.AssertLess(api, r, c.A[i], c.B[i], 16)
		}
	case "rc64": // commit-based range check, 64-bit — baseline (expected unchanged upstream)
		r := rangecheck.New(api)
		for i := range c.A {
			r.Check(c.A[i], 64)
		}
	case "leq128": // current ≤ at 128-bit (T4's totalDebt ≤ totalCollateral)
		r := rangecheck.New(api)
		for i := range c.A {
			corecircuit.AssertLessOrEqual(api, r, c.A[i], c.B[i], 128)
		}
	case "subrc64": // reformulation: a≤b  ==  rangecheck(b-a, 64)
		r := rangecheck.New(api)
		for i := range c.A {
			r.Check(api.Sub(c.B[i], c.A[i]), 64)
		}
	case "subrc128": // reformulation at 128-bit
		r := rangecheck.New(api)
		for i := range c.A {
			r.Check(api.Sub(c.B[i], c.A[i]), 128)
		}
	default:
		return fmt.Errorf("unknown op %q", c.op)
	}
	return nil
}

func main() {
	op := flag.String("op", "leq64", "op: leq64 | cmp16 | rc64")
	n := flag.Int("n", 1000, "number of ops")
	flag.Parse()

	c := &opCircuit{A: make([]frontend.Variable, *n), B: make([]frontend.Variable, *n), op: *op}
	cs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, c, frontend.IgnoreUnconstrainedInputs())
	if err != nil {
		log.Fatalf("compile op=%s n=%d: %v", *op, *n, err)
	}
	fmt.Printf("op=%s n=%d constraints=%d\n", *op, *n, cs.GetNbConstraints())
}
