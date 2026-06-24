// Package ceremony is the engine's multi-party trusted-setup (MPC ceremony)
// generator — the second of the engine's two setup modes:
//
//   - single-party (pkg/keygen): one groth16.Setup call. Fast; the toxic waste
//     is one process's local randomness. Acceptable for dev/staging, smoke, and
//     customers who accept vendor trust.
//   - MPC ceremony (this package): gnark's Groth16 MPC setup (Powers-of-Tau
//     Phase 1 + circuit-specific Phase 2), where each participant injects secret
//     randomness and discards it. The keys are secure as long as at least one
//     participant is honest (1-of-N). For production / trust-sensitive customers.
//
// Both modes produce the SAME .pk / .vk / .r1cs triplet (identical formats,
// consumed identically by pkg/prover and pkg/verifier). The .r1cs is
// mode-independent (circuit-only), so the circuit-identity manifest (M5/M2R) is
// shared. The only difference is HOW the keys were generated — recorded in a
// provenance sidecar (.setup.json) so an auditor can tell which trust model
// produced a given vk.
//
// SCOPE (M7 skeleton): Run drives an IN-PROCESS, single-machine simulation of N
// participants (Phase 1 own + Phase 2), exercising the real gnark mpcsetup flow
// end-to-end. This is the multi-party analogue of the M5 single-party rehearsal:
// it validates the tooling and produces keys, but it is NOT a production
// ceremony — the "participants" are not independent parties and the beacon is
// not a public unpredictable one. The provenance sidecar marks such keys
// "ceremony-rehearsal" precisely so they are never mistaken for production
// trust. The distributed production flow (separate init/contribute/verify/seal
// invocations across real parties, public beacon, published transcript) is the
// follow-on governance/infra work; the core wrapper here is reused by it.
//
// The model circuit is built through an injected CircuitBuilder port (cmd wires
// keygen.NewCircuit in), so this package stays model-agnostic and never imports
// a sibling pkg (engine layering rule, README §8).
package ceremony
