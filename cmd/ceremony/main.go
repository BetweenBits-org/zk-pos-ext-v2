// Command ceremony is the CLI shim around pkg/ceremony — the engine's
// multi-party (MPC) trusted-setup mode, the sibling of cmd/keygen
// (single-party). The engine logic lives in pkg/ceremony; this main only parses
// flags, wires ports, and dispatches into Run.
//
// It currently runs the in-process MPC REHEARSAL: a single-machine simulation
// of N participants exercising the real gnark Groth16 MPC setup (Powers-of-Tau
// Phase 1 + circuit Phase 2). It emits the same .pk/.vk/.r1cs triplet cmd/keygen
// does, plus a .setup.json provenance sidecar marking the keys
// "ceremony-rehearsal" (NOT production trust). See pkg/ceremony/doc.go.
//
// Run for a profile (multi-party rehearsal, 3 phase-1 + 2 phase-2 contributors):
//
//	go run ./cmd/ceremony -profile ./profile/t1_reference/t1_reference.toml \
//	    -out .artifacts/ceremony -nb-phase1 3 -nb-phase2 2
//
// The model circuit is built via keygen.NewCircuit, injected here as the
// pkg/ceremony.CircuitBuilder port so the engine package stays model-agnostic
// and free of sibling-pkg imports. This shim is the sole os/path wiring point.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/BetweenBits-org/zk-pos-ext/core/io/vfs/osvfs"
	"github.com/BetweenBits-org/zk-pos-ext/pkg/ceremony"
	"github.com/BetweenBits-org/zk-pos-ext/pkg/keygen"
	"github.com/BetweenBits-org/zk-pos-ext/profile/declarative"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	profilePath := flag.String("profile", "", "path to the declarative profile.toml (required)")
	out := flag.String("out", ".", "output directory for .pk/.vk/.r1cs/.setup.json files")
	nbPhase1 := flag.Int("nb-phase1", 2, "number of simulated Powers-of-Tau (phase 1) contributors")
	nbPhase2 := flag.Int("nb-phase2", 2, "number of simulated circuit (phase 2) contributors")
	beacon := flag.String("beacon", "zkpor-ceremony-rehearsal", "public sealing beacon (rehearsal: any fixed string)")
	capacityOverride := flag.Int("asset-capacity", 0,
		"override profile.asset_capacity (rehearsal harness only; 0 = use profile.toml value)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *profilePath == "" {
		return fmt.Errorf("ceremony: -profile is required (path to profile.toml)")
	}

	prof, err := declarative.Load(*profilePath)
	if err != nil {
		return fmt.Errorf("ceremony: load profile %q: %w", *profilePath, err)
	}

	outDir := *out
	if outDir == "" {
		outDir = "."
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("ceremony: create output dir %q: %w", outDir, err)
	}

	return ceremony.Run(ctx, ceremony.Options{
		Profile:          prof,
		Keys:             osvfs.KeyDirSink(outDir),
		BuildCircuit:     keygen.NewCircuit,
		NbPhase1:         *nbPhase1,
		NbPhase2:         *nbPhase2,
		Beacon:           *beacon,
		CapacityOverride: *capacityOverride,
	})
}
