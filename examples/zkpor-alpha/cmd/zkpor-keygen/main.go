// Command zkpor-keygen is the REFERENCE distribution main for an external
// alpha repo (M8 S4 / docs/M8_ALPHA_EXTENSIBILITY.md §5). It is a
// near-verbatim copy of the engine's cmd/keygen — same flags, same
// keygen.Run — with exactly ONE addition: the blank-import of the alpha
// module package below. That import runs the module's init(), which
// self-registers it onto every model's host registry, so keygen.Run can
// resolve the profile's [constraint].module id and compose the module onto
// the base circuit. The engine's pkg/keygen and cmd/keygen are unmodified.
//
// In a real deployment this file lives in a separate Go module that pins the
// engine as a versioned dependency; every circuit-compiling binary
// (keygen, prover, witness, verifier, userproof, ceremony) needs the same
// one-line blank-import. See ../../README.md.
//
// Run for the reference profile + smoke-sized shapes:
//
//	go run ./examples/zkpor-alpha/cmd/zkpor-keygen \
//	    -profile ./examples/zkpor-alpha/profile/regulator_cap.toml \
//	    -out .artifacts/regulator_cap
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/BetweenBits-org/zk-pos-ext/core/io/vfs/osvfs"
	"github.com/BetweenBits-org/zk-pos-ext/pkg/keygen"
	"github.com/BetweenBits-org/zk-pos-ext/profile/declarative"

	// Distribution seam (M8 S4): this blank-import runs the alpha module's
	// init(), self-registering acme.regulator_daily_cap_v1 onto all four
	// models. Remove it and keygen.Run panics on the profile's module id —
	// proving the module reaches the circuit only through this import, with
	// no core change and no dynamic loading.
	_ "github.com/BetweenBits-org/zk-pos-ext/examples/zkpor-alpha/alphamodules"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	profilePath := flag.String("profile", "", "path to the declarative profile.toml (required)")
	out := flag.String("out", ".", "output directory for .pk/.vk/.r1cs files")
	capacityOverride := flag.Int("asset-capacity", 0,
		"override profile.asset_capacity (smoke harness only; 0 = use profile.toml value)")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if *profilePath == "" {
		return fmt.Errorf("zkpor-keygen: -profile is required (path to profile.toml)")
	}

	prof, err := declarative.Load(*profilePath)
	if err != nil {
		return fmt.Errorf("zkpor-keygen: load profile %q: %w", *profilePath, err)
	}

	outDir := *out
	if outDir == "" {
		outDir = "."
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("zkpor-keygen: create output dir %q: %w", outDir, err)
	}
	keysink := osvfs.KeyDirSink(outDir)

	return keygen.Run(ctx, keygen.Options{
		Profile:          prof,
		Keys:             keysink,
		CapacityOverride: *capacityOverride,
	})
}
