// Package setupmeta is the shared trusted-setup provenance record written
// alongside every key triplet, plus the small helper that hashes the .r1cs
// while streaming it. It lives in core so BOTH setup modes can use it without a
// same-layer pkg import: pkg/keygen (single-party) and pkg/ceremony (MPC).
//
// A verifying key is only as trustworthy as the setup that produced it. The
// provenance sidecar (<stem>.setup.json) records WHICH trust model produced a
// given .vk, so an auditor never mistakes, say, a single-machine rehearsal key
// for one carrying 1-of-N ceremony trust.
package setupmeta

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"

	"github.com/BetweenBits-org/zk-pos-ext/core/io/vfs"
)

// Setup-mode identifiers recorded in Provenance.Mode.
const (
	// ModeSingle: one groth16.Setup call (pkg/keygen). Trust = the operator
	// discarded the toxic waste.
	ModeSingle = "single"
	// ModeCeremonyRehearsal: in-process, single-machine simulation of an MPC
	// ceremony (pkg/ceremony). Validates tooling; NOT production trust.
	ModeCeremonyRehearsal = "ceremony-rehearsal"
	// ModeCeremony: a real distributed MPC ceremony with independent
	// participants and a public beacon. (Production; future distributed flow.)
	ModeCeremony = "ceremony"
)

// Provenance is the setup-provenance sidecar serialized to "<stem>.setup.json"
// next to each key triplet. R1CSSHA256 is the SHA-256 of the .r1cs (= the
// M5/M2R circuit-identity manifest hash), tying the keys to the audited circuit.
type Provenance struct {
	Mode       string `json:"mode"`        // one of Mode* above
	Model      string `json:"model"`       // solvency model ID
	Stem       string `json:"stem"`        // key stem (no extension)
	R1CSSHA256 string `json:"r1cs_sha256"` // circuit-identity anchor

	// Ceremony-only fields (omitted for ModeSingle).
	DomainSize uint64 `json:"domain_size,omitempty"`
	NbPhase1   int    `json:"nb_phase1,omitempty"`
	NbPhase2   int    `json:"nb_phase2,omitempty"`
	Beacon     string `json:"beacon,omitempty"`

	Note string `json:"note,omitempty"`
}

// WriteSidecar serializes p to "<stem>.setup.json" through the sink.
func WriteSidecar(keys vfs.KeySink, stem string, p Provenance) error {
	w, err := keys.Create(stem, ".setup.json")
	if err != nil {
		return fmt.Errorf("create %s.setup.json: %w", stem, err)
	}
	defer w.Close()
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(p); err != nil {
		return fmt.Errorf("write %s.setup.json: %w", stem, err)
	}
	fmt.Printf("%s.setup.json: mode=%s r1cs_sha256=%s\n", stem, p.Mode, p.R1CSSHA256)
	return nil
}

// WriteHashed streams an artifact (e.g. the .r1cs) through the sink while
// computing its SHA-256, returning the hex digest. The digest matches
// `shasum -a 256` of the resulting file, so it is the engine's circuit-identity
// anchor when used on the .r1cs.
func WriteHashed(keys vfs.KeySink, stem, ext string, serialize func(io.Writer) (int64, error)) (string, error) {
	w, err := keys.Create(stem, ext)
	if err != nil {
		return "", fmt.Errorf("create %s%s: %w", stem, ext, err)
	}
	defer w.Close()
	h := sha256.New()
	n, err := serialize(io.MultiWriter(w, h))
	if err != nil {
		return "", fmt.Errorf("write %s%s: %w", stem, ext, err)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	fmt.Printf("%s%s: %d bytes (sha256 %s)\n", stem, ext, n, sum)
	return sum, nil
}
