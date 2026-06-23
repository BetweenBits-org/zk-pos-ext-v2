// Command poseidon2xcheck dumps the engine's BN254 Poseidon2 permutation
// parameters (round constants + internal-matrix diagonal) AND the permutation
// output on a fixed input [1,2,...,t], to a text file the HorizenLabs Rust
// reference can read (xcheck.rs). It supports the engine's two permutation
// widths: t=2 (Merkle Compress) and t=16 (SAFE sponge); t=3 is included as a
// methodology cross-check (the only width HorizenLabs ships natively for BN256).
//
// This is the verification-leg-(i) "absolute-external" anchor for M2-revision
// (docs/M2R_POSEIDON2_ARITY.md §6): feeding gnark-crypto's constants into
// HorizenLabs' INDEPENDENT Rust permutation must reproduce gnark-crypto's own
// output (same constants, two independent algorithm implementations). It does —
// see README.md. This is OPS/audit tooling, NOT engine.
//
//	go run ./tools/poseidon2xcheck -out /tmp        # writes xcheck_t{2,3,16}.txt
//	# then, in a HorizenLabs/poseidon2 checkout (see README.md):
//	cargo run --release --example xcheck -- /tmp/xcheck_t16.txt
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
	poseidon2 "github.com/consensys/gnark-crypto/ecc/bn254/fr/poseidon2"
)

func hexFE(e fr.Element) string { b := e.Bytes(); return fmt.Sprintf("0x%x", b[:]) }

// dump writes the parameters and the reference permutation output for one width.
func dump(path string, t, rf, rp int) error {
	params := poseidon2.NewParameters(t, rf, rp)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	fmt.Fprintf(f, "t %d\nd 5\nrf %d\nrp %d\n", t, rf, rp)
	// internal-matrix diagonal (mu_i - 1); empty for t=2,3 where both gnark and
	// Horizen hardcode the internal matrix.
	fmt.Fprintf(f, "diag")
	for _, d := range params.DiagM1 {
		fmt.Fprintf(f, " %s", hexFE(d))
	}
	fmt.Fprintf(f, "\n")
	// round constants: one line per round (full rounds t entries, partial 1).
	for _, rk := range params.RoundKeys {
		fmt.Fprintf(f, "rc")
		for _, k := range rk {
			fmt.Fprintf(f, " %s", hexFE(k))
		}
		fmt.Fprintf(f, "\n")
	}
	// fixed input [1..t] and gnark's permutation output on it.
	state := make([]fr.Element, t)
	fmt.Fprintf(f, "input")
	for i := 0; i < t; i++ {
		state[i].SetUint64(uint64(i + 1))
		fmt.Fprintf(f, " %s", hexFE(state[i]))
	}
	fmt.Fprintf(f, "\n")
	if err := poseidon2.NewPermutation(t, rf, rp).Permutation(state); err != nil {
		return err
	}
	fmt.Fprintf(f, "expect")
	for i := 0; i < t; i++ {
		fmt.Fprintf(f, " %s", hexFE(state[i]))
	}
	fmt.Fprintf(f, "\n")
	fmt.Printf("wrote %s (t=%d) gnark out[0]=%s\n", path, t, hexFE(state[0]))
	return nil
}

func main() {
	out := flag.String("out", ".", "output directory for xcheck_t{2,3,16}.txt")
	flag.Parse()

	if err := os.MkdirAll(*out, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "mkdir:", err)
		os.Exit(1)
	}

	cases := []struct{ name string; t, rf, rp int }{
		{"xcheck_t2.txt", 2, 6, 50},  // Merkle Compress width
		{"xcheck_t3.txt", 3, 8, 56},  // methodology (Horizen's native BN256 width)
		{"xcheck_t16.txt", 16, 8, 57}, // SAFE sponge width
	}
	for _, c := range cases {
		if err := dump(filepath.Join(*out, c.name), c.t, c.rf, c.rp); err != nil {
			fmt.Fprintln(os.Stderr, "dump:", err)
			os.Exit(1)
		}
	}
}
