// Command hashshare measures the Poseidon-hash constraint share of a
// solvency-model circuit (M0 spike A: GKR ROI ceiling). It compiles the
// real circuit under gnark's profiler and reports total constraints plus
// the per-function breakdown, from which the hashing fraction is read.
//
// This is OPS/measurement tooling (env-coupled, de-risk), NOT engine.
//
//	go run ./tools/hashshare -model t4_tiered_haircut_margin_3pool \
//	    -tier 50 -users 8 -capacity 50 -top 30
package main

import (
	"flag"
	"fmt"
	"log"

	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/BetweenBits-org/zk-pos-ext/pkg/keygen"
	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
	"github.com/consensys/gnark/profile"
)

func main() {
	model := flag.String("model", "t4_tiered_haircut_margin_3pool", "solvency model ID")
	tier := flag.Int("tier", 50, "asset count tier")
	users := flag.Int("users", 8, "users per batch")
	capacity := flag.Int("capacity", 50, "asset capacity (CEX asset count)")
	top := flag.Int("top", 0, "how many Top() lines (0 = skip)")
	out := flag.String("out", "", "write pprof profile to this path (for go tool pprof -focus=poseidon)")
	flag.Parse()

	id := corespec.SolvencyModelID(*model)
	if !corespec.IsCataloged(id) {
		log.Fatalf("unknown model %q; cataloged: %v", *model, corespec.CatalogedModels)
	}
	shape := corespec.BatchShape{AssetCountTier: *tier, UsersPerBatch: *users}

	circuit, err := keygen.NewCircuit(id, shape, *capacity, "")
	if err != nil {
		log.Fatalf("NewCircuit: %v", err)
	}

	fmt.Printf("=== hashshare model=%s tier=%d users=%d capacity=%d ===\n",
		*model, *tier, *users, *capacity)

	var popts []profile.Option
	if *out != "" {
		popts = append(popts, profile.WithPath(*out))
	} else {
		popts = append(popts, profile.WithNoOutput())
	}
	p := profile.Start(popts...)
	cs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, circuit,
		frontend.IgnoreUnconstrainedInputs())
	p.Stop()
	if err != nil {
		log.Fatalf("compile: %v", err)
	}

	fmt.Printf("total constraints (r1cs): %d\n", cs.GetNbConstraints())
	fmt.Printf("profiled constraints     : %d\n", p.NbConstraints())
	if *top > 0 {
		fmt.Printf("--- profile Top(%d) ---\n%s\n", *top, p.Top())
	}
}
