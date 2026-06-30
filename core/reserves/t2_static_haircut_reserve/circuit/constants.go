// Package circuit field-encoded constants used by t2-specific
// per-position haircut arithmetic. Mirrors the PoL
// t2_static_haircut_margin constants.go HaircutDenominator pattern.
package circuit

import (
	"math/big"

	"github.com/consensys/gnark-crypto/ecc/bn254/fr"
)

// Field-encoded constants used by t2-specific haircut arithmetic.
var (
	// haircutDenominator == 10000. Divisor for basis-points math
	// (amount * haircutBp / 10000). 10000 bp = 100% = no haircut.
	haircutDenominator   = new(big.Int).SetUint64(10000)
	HaircutDenominatorFr = new(fr.Element).SetBigInt(haircutDenominator)
)
