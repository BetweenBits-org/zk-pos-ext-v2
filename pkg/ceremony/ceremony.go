package ceremony

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"runtime"
	"time"

	"github.com/BetweenBits-org/zk-pos-ext/core/io/vfs"
	"github.com/BetweenBits-org/zk-pos-ext/core/setupmeta"
	corespec "github.com/BetweenBits-org/zk-pos-ext/core/spec"
	"github.com/BetweenBits-org/zk-pos-ext/profile/declarative"

	"github.com/consensys/gnark-crypto/ecc"
	"github.com/consensys/gnark/backend/groth16"
	mpcsetup "github.com/consensys/gnark/backend/groth16/bn254/mpcsetup"
	"github.com/consensys/gnark/constraint"
	csbn254 "github.com/consensys/gnark/constraint/bn254"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs/r1cs"
)

// CircuitBuilder builds the model circuit for a shape. It is injected by the
// cmd shim (which wires keygen.NewCircuit in) so this package stays
// model-agnostic and never imports a sibling pkg (engine layering rule).
type CircuitBuilder func(model corespec.SolvencyModelID, s corespec.BatchShape, assetCapacity int, moduleID string) (frontend.Circuit, error)

// Options bundles the inputs Run needs. The cmd/ceremony shim builds every
// injected value (parses the profile, wraps the output dir in a vfs.KeySink,
// supplies the CircuitBuilder); the engine never touches os/path itself.
type Options struct {
	// Profile is the parsed declarative profile.toml. Required.
	Profile *declarative.Profile

	// Keys writes the .pk / .vk / .r1cs / .setup.json artifacts. Required.
	Keys vfs.KeySink

	// BuildCircuit constructs the model circuit per shape. Required.
	BuildCircuit CircuitBuilder

	// NbPhase1, NbPhase2 are the number of simulated contributors per phase
	// (>= 1 each). In this in-process rehearsal they run on one machine.
	NbPhase1 int
	NbPhase2 int

	// Beacon is the public sealing challenge. In production this is an
	// unpredictable public value (e.g. a future block hash); in the rehearsal
	// any fixed string is fine. Required (a ceremony must be sealed).
	Beacon string

	// CapacityOverride supersedes profile.asset_capacity when > 0 (rehearsal
	// harness only).
	CapacityOverride int
}

// Run walks every BatchShape the profile declares and produces one
// .pk / .vk / .r1cs triple + a .setup.json provenance sidecar per shape via an
// in-process multi-party MPC rehearsal (gnark Groth16 Powers-of-Tau Phase 1 +
// circuit Phase 2). Returns the first failure; nil on success. A cancelled ctx
// stops the walk between shapes.
//
// The produced keys are byte-format-identical to pkg/keygen's, so pkg/prover and
// pkg/verifier consume them unchanged. They are RECORDED as mode
// "ceremony-rehearsal" — a single-machine simulation is not production trust.
func Run(ctx context.Context, opts Options) error {
	switch {
	case opts.Profile == nil:
		return fmt.Errorf("ceremony: Profile is required")
	case opts.Keys == nil:
		return fmt.Errorf("ceremony: Keys (vfs.KeySink) is required")
	case opts.BuildCircuit == nil:
		return fmt.Errorf("ceremony: BuildCircuit is required")
	case opts.NbPhase1 < 1 || opts.NbPhase2 < 1:
		return fmt.Errorf("ceremony: NbPhase1 and NbPhase2 must be >= 1 (got %d, %d)", opts.NbPhase1, opts.NbPhase2)
	case opts.Beacon == "":
		return fmt.Errorf("ceremony: Beacon is required (a ceremony must be sealed)")
	}
	prof := opts.Profile

	shapes, err := declarative.BuildBatchShape(prof.BatchShapes)
	if err != nil {
		return fmt.Errorf("ceremony: BuildBatchShape: %w", err)
	}
	model := corespec.SolvencyModelID(prof.Profile.Model)
	capacity := prof.Profile.AssetCapacity
	if opts.CapacityOverride > 0 {
		capacity = opts.CapacityOverride
		fmt.Printf("ceremony: asset-capacity override %d (profile.toml = %d)\n", capacity, prof.Profile.AssetCapacity)
	}
	fmt.Printf("ceremony (REHEARSAL, in-process %d+%d participants) for profile %q (model %s, capacity %d): %d shape(s)\n",
		opts.NbPhase1, opts.NbPhase2, prof.Profile.Name, model, capacity, len(shapes))

	for _, s := range shapes {
		if err := ctx.Err(); err != nil {
			return err
		}
		stem := s.StandardKeyName(model, prof.Constraint.Module)
		if err := rehearseShape(model, s, capacity, stem, prof.Constraint.Module, opts); err != nil {
			return err
		}
	}
	return nil
}

// rehearseShape compiles the model circuit at the shape, runs the in-process MPC
// rehearsal, and writes the triplet + provenance sidecar.
func rehearseShape(model corespec.SolvencyModelID, s corespec.BatchShape, capacity int, stem, moduleID string, opts Options) error {
	circuit, err := opts.BuildCircuit(model, s, capacity, moduleID)
	if err != nil {
		return err
	}

	compileStart := time.Now()
	ccs, err := frontend.Compile(ecc.BN254.ScalarField(), r1cs.NewBuilder, circuit, frontend.IgnoreUnconstrainedInputs())
	if err != nil {
		return fmt.Errorf("compile %s: %w", stem, err)
	}
	domainSize := ecc.NextPowerOfTwo(uint64(ccs.GetNbConstraints()))
	fmt.Printf("%s: r1cs compiled in %s (%d constraints, domain 2^%d)\n",
		stem, time.Since(compileStart), ccs.GetNbConstraints(), log2(domainSize))

	setupStart := time.Now()
	pk, vk, err := RehearseCCS(ccs, opts.NbPhase1, opts.NbPhase2, []byte(opts.Beacon))
	if err != nil {
		return fmt.Errorf("ceremony %s: %w", stem, err)
	}
	runtime.GC()
	fmt.Printf("%s: MPC rehearsal done in %s\n", stem, time.Since(setupStart))

	if err := writeTo(opts.Keys, stem, ".pk", func(w io.Writer) (int64, error) { return pk.WriteTo(w) }); err != nil {
		return err
	}
	if err := writeTo(opts.Keys, stem, ".vk", func(w io.Writer) (int64, error) { return vk.WriteTo(w) }); err != nil {
		return err
	}
	r1csSHA, err := setupmeta.WriteHashed(opts.Keys, stem, ".r1cs", func(w io.Writer) (int64, error) { return ccs.WriteTo(w) })
	if err != nil {
		return err
	}

	return setupmeta.WriteSidecar(opts.Keys, stem, setupmeta.Provenance{
		Mode:       setupmeta.ModeCeremonyRehearsal,
		Model:      string(model),
		Stem:       stem,
		R1CSSHA256: r1csSHA,
		DomainSize: domainSize,
		NbPhase1:   opts.NbPhase1,
		NbPhase2:   opts.NbPhase2,
		Beacon:     opts.Beacon,
		Note: "in-process single-machine simulation — NOT a production ceremony; " +
			"participants are not independent parties and the beacon is not a public unpredictable value.",
	})
}

// RehearseCCS runs the in-process MPC setup on an already-compiled BN254
// constraint system and returns a working (pk, vk) pair: gnark Powers-of-Tau
// Phase 1 (own, sized to the circuit) with nbPhase1 simulated contributors, then
// circuit-specific Phase 2 with nbPhase2 contributors, sealed with beacon. Each
// contribution is serialized and re-read between steps, faithfully simulating
// the file hand-off between participants. Model-agnostic; the de-risk test
// drives it directly on a tiny circuit.
func RehearseCCS(ccs constraint.ConstraintSystem, nbPhase1, nbPhase2 int, beacon []byte) (groth16.ProvingKey, groth16.VerifyingKey, error) {
	r1, ok := ccs.(*csbn254.R1CS)
	if !ok {
		return nil, nil, fmt.Errorf("ceremony: expected *constraint/bn254.R1CS, got %T (only BN254 is supported)", ccs)
	}
	if nbPhase1 < 1 || nbPhase2 < 1 {
		return nil, nil, fmt.Errorf("ceremony: need >= 1 contributor per phase (got %d, %d)", nbPhase1, nbPhase2)
	}
	domainSize := ecc.NextPowerOfTwo(uint64(ccs.GetNbConstraints()))

	commons, err := runPhase1(domainSize, nbPhase1, beacon)
	if err != nil {
		return nil, nil, fmt.Errorf("phase1: %w", err)
	}
	pk, vk, err := runPhase2(r1, &commons, nbPhase2, beacon)
	if err != nil {
		return nil, nil, fmt.Errorf("phase2: %w", err)
	}
	return pk, vk, nil
}

// runPhase1 drives the circuit-independent Powers-of-Tau phase: initialize to
// domainSize, then chain n contributions (each serialized/re-read to simulate
// hand-off), and verify+derive the SRS commons sealed by beacon.
func runPhase1(domainSize uint64, n int, beacon []byte) (mpcsetup.SrsCommons, error) {
	var p1 mpcsetup.Phase1
	p1.Initialize(domainSize)
	contribs := make([]*mpcsetup.Phase1, n)
	for i := 0; i < n; i++ {
		p1.Contribute()
		snap := new(mpcsetup.Phase1)
		if err := roundTrip(&p1, snap); err != nil {
			return mpcsetup.SrsCommons{}, fmt.Errorf("contribution %d serialize: %w", i, err)
		}
		contribs[i] = snap
	}
	return mpcsetup.VerifyPhase1(domainSize, beacon, contribs...)
}

// runPhase2 drives the circuit-specific phase: initialize from the SRS commons +
// r1cs, chain n contributions, and verify+seal into the final (pk, vk).
func runPhase2(r1 *csbn254.R1CS, commons *mpcsetup.SrsCommons, n int, beacon []byte) (groth16.ProvingKey, groth16.VerifyingKey, error) {
	var p2 mpcsetup.Phase2
	p2.Initialize(r1, commons)
	contribs := make([]*mpcsetup.Phase2, n)
	for i := 0; i < n; i++ {
		p2.Contribute()
		snap := new(mpcsetup.Phase2)
		if err := roundTrip(&p2, snap); err != nil {
			return nil, nil, fmt.Errorf("contribution %d serialize: %w", i, err)
		}
		contribs[i] = snap
	}
	return mpcsetup.VerifyPhase2(r1, commons, beacon, contribs...)
}

// roundTrip serializes src and reads it back into dst — the in-process stand-in
// for a participant uploading a file and the next one downloading it. It also
// de-risks the marshal path that a real distributed ceremony depends on.
func roundTrip(src io.WriterTo, dst io.ReaderFrom) error {
	var buf bytes.Buffer
	if _, err := src.WriteTo(&buf); err != nil {
		return err
	}
	_, err := dst.ReadFrom(&buf)
	return err
}

// writeTo creates stem+ext through the sink and streams the artifact into it.
func writeTo(keys vfs.KeySink, stem, ext string, serialize func(io.Writer) (int64, error)) error {
	w, err := keys.Create(stem, ext)
	if err != nil {
		return fmt.Errorf("create %s%s: %w", stem, ext, err)
	}
	defer w.Close()
	n, err := serialize(w)
	if err != nil {
		return fmt.Errorf("write %s%s: %w", stem, ext, err)
	}
	fmt.Printf("%s%s: %d bytes\n", stem, ext, n)
	return nil
}

// log2 returns the exponent of a power-of-two domain size (for logging).
func log2(n uint64) int {
	k := 0
	for n > 1 {
		n >>= 1
		k++
	}
	return k
}
