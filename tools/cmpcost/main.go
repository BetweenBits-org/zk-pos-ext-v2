// Command cmpcost measures the per-operation R1CS constraint cost of the
// current (bnb-chain gnark fork) comparison/rangecheck primitives used by
// the solvency circuits (M0 spike C: COGS lever of M1 comparator rework).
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
)

type opCircuit struct {
	A  []frontend.Variable
	B  []frontend.Variable
	op string
}

func (c *opCircuit) Define(api frontend.API) error {
	switch c.op {
	case "leq64": // AssertIsLessOrEqualNOp(a,b,64,omitRangeCheck) — T4's per-asset/per-user ≤ check
		for i := range c.A {
			api.AssertIsLessOrEqualNOp(c.A[i], c.B[i], 64, true)
		}
	case "cmp16": // CmpNOp(a,b,16,omitRangeCheck) — T4's strictly-increasing AssetIndex check
		for i := range c.A {
			_ = api.CmpNOp(c.A[i], c.B[i], 16, true)
		}
	case "rc64": // commit-based range check, 64-bit — baseline (expected unchanged upstream)
		r := rangecheck.New(api)
		for i := range c.A {
			r.Check(c.A[i], 64)
		}
	case "leq128": // current ≤ at 128-bit (T4's totalDebt ≤ totalCollateral)
		for i := range c.A {
			api.AssertIsLessOrEqualNOp(c.A[i], c.B[i], 128, true)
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
