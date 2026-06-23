# poseidon2xcheck — absolute-external Poseidon2 cross-check

Verification leg (i) for M2-revision (`docs/M2R_POSEIDON2_ARITY.md` §6): anchor the
engine's BN254 Poseidon2 **permutation algorithm** to the independent HorizenLabs
Rust reference (the implementation the Poseidon2 paper, ePrint 2023/323, points to).

## Why this shape (provenance finding)

A naive "match Horizen's published test vectors" is **impossible** here, for two
reasons discovered while doing this:

1. **HorizenLabs' BN256 reference defines only `t=3`.** Our engine widths — `t=2`
   (Merkle `Compress`) and `t=16` (SAFE sponge) — are not in their reference at all.
2. **gnark-crypto generates its own round constants** (t=2,3 via a documented
   seed→Keccak rule; t≥4 via an audited precomputed table). They differ from
   Horizen's published constants even for the shared `t=3`:
   - gnark t=3 RC[0][0] = `2ba117aea05b03e08d3e8cdc3441e489710b7eae2127240261f1161a4c375ec3`
   - Horizen RC3[0][0] = `1d066a255517b7fd8bddd3a93f7804ef7f8fcde48bb4c37a59a09a1a97052816`

So the meaningful external check is: **feed gnark's constants into Horizen's
independent Rust permutation and confirm it reproduces gnark's output** — i.e. the
*algorithm* (matrix layers, sBox, round schedule) is identical across two
independent implementations (Go vs Rust), while the *constants* are gnark-crypto's
deterministic, audited parameters.

## Result (2026-06-23) — PASS, all widths

| width | role | result |
|---|---|---|
| t=2  | Merkle `Compress` | Horizen-Rust == gnark-Go, all lanes ✅ |
| t=3  | methodology (Horizen-native) | all lanes ✅ |
| t=16 | SAFE sponge | all lanes ✅ |

This anchors the permutation algorithm. The MDS matrices are additionally checked
against the paper by gnark-crypto's own `TestExternalMatrix`. Engine modes
(Compress, sponge) on top are covered by the in-repo host==circuit + SAFE-trace
tests (`docs/M2R_POSEIDON2_ARITY.md` §6 legs 2–3).

## Reproduce

```bash
# 1. Dump gnark-crypto constants + reference outputs:
go run ./tools/poseidon2xcheck -out /tmp        # → /tmp/xcheck_t{2,3,16}.txt

# 2. Drive the HorizenLabs Rust reference with them:
git clone --depth 1 https://github.com/HorizenLabs/poseidon2.git
cp tools/poseidon2xcheck/xcheck.rs poseidon2/plain_implementations/examples/xcheck.rs
cd poseidon2/plain_implementations
cargo run --release --example xcheck -- /tmp/xcheck_t2.txt
cargo run --release --example xcheck -- /tmp/xcheck_t3.txt
cargo run --release --example xcheck -- /tmp/xcheck_t16.txt
# each prints: "MATCH t=<n>: Horizen-Rust permutation == gnark-Go, all <n> lanes"
```

`xcheck.rs` parses the dump, builds a `Poseidon2Params` from gnark's constants,
runs Horizen's `permutation()`, and compares every lane to gnark's output.
(HorizenLabs/poseidon2 is external; not vendored. `xcheck.rs` here is the harness
copy for reference.)
