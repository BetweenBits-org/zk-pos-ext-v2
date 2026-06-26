# zkpor-alpha — reference alpha distribution (M8 S4)

This tree is the **in-repo reference** for the external alpha-module
distribution pattern (`docs/M8_ALPHA_EXTENSIBILITY.md` §5, gate **G22**). It
shows how an operator composes a customer/regulator constraint module
(*alpha*) onto the base solvency circuits **without modifying the engine
core** — using a single blank-import, no dynamic loading.

It lives under `examples/` (same Go module as the engine) so the seam is
exercised by the normal `go build ./...` / `go test ./...` sweep. In
production it is a **separate repository / Go module** — see *Production
shape* below.

## What it contains

| Path | Role |
|---|---|
| `alphamodules/regulatorcap.go` | Reference universal alpha module `acme.regulator_daily_cap_v1` (own public input = a per-user debt cap; reads `alpha.UniversalBase`; add-only). Its `init()` self-registers it onto all four models via each model's `host.Specialize`. |
| `cmd/zkpor-keygen/main.go` | Reference **distribution main** — a near-verbatim copy of the engine's `cmd/keygen` plus the ONE blank-import of `alphamodules`. |
| `profile/regulator_cap.toml` | Profile naming the module in `[constraint].module`. |
| `alphamodules/seam_test.go` | Proof that the import populates every model's registry and the engine's keygen path composes the module onto the real circuit. |

## How the seam works

1. The alpha module's `init()` calls `<model>host.RegisterConstraintModule`,
   so importing the package fills each per-model registry. The engine core
   never imports this package, so the core binaries carry only the noop.
2. Each circuit-compiling main blank-imports the module package. The
   blank-import is the only seam — it runs `init()`; nothing else changes.
3. The profile's `[constraint].module` id flows
   (`BatchShape.StandardKeyName` → `keygen.Run` → `NewCircuit` →
   `<model>host.NewConstraintModule`) into a registry lookup. The resolved
   module is `SetConstraintModule`-d onto the base circuit and its
   `Shape()` sizes the circuit's `AlphaInputs`.

Remove the blank-import and `keygen.Run` panics on the profile's module id —
i.e. the module reaches the circuit **only** through the import.

## Run it

```sh
go run ./examples/zkpor-alpha/cmd/zkpor-keygen \
    -profile ./examples/zkpor-alpha/profile/regulator_cap.toml \
    -out .artifacts/regulator_cap
```

The artifact stems encode the module id
(`zkpor.t1_simple_margin.5_10.acme.regulator_daily_cap_v1.{pk,vk,r1cs,setup.json}`),
so a `(model, module)` pair forks its own trusted setup.

## Every circuit-compiling binary needs the blank-import

`cmd/zkpor-keygen` is the worked example. A real distribution repo owns the
**same one-line blank-import** for *every* binary that compiles or applies
the circuit, because each resolves the module from the registry:

`keygen` · `prover` · `witness` · `verifier` · `userproof` · `ceremony`

Each is otherwise a verbatim copy of the engine's `cmd/<name>` (the engine's
`pkg/<name>.Run` is reused unmodified). A single aggregator package that
blank-imports all of a deployment's modules, blank-imported in turn by each
main, keeps it to one line per main.

## Production shape (separate repo) — caveats

In production this is a separate Go module:

```
go.mod: require github.com/BetweenBits-org/zk-pos-ext v0.x   // pinned
```

Two things this in-repo reference does NOT exercise, and that a real external
repo must handle (the **(b) governance step**, not part of S4):

- **Module path vs v2 repo.** The engine's module path is
  `github.com/BetweenBits-org/zk-pos-ext` while the sovereign v2 line lives
  in the private repo `…/zk-pos-ext-v2`. A `require` by that path resolves to
  the public v1 line, so v2 distribution needs a module-path / release
  decision (rename, `replace`, or a publish path that resolves to v2) before
  a real external repo can pin v2.
- **Private access.** v2 is private → the building repo needs `GOPRIVATE`
  (and credentials) to fetch it.

## Non-goal (locked)

No dynamic loading (`.so` / plugin / WASM / DSL eval) — permanently rejected
(`docs/M8_ALPHA_EXTENSIBILITY.md` §6.2). Constraints must be build-time
compiled-in for determinism and auditability. M8 changes only where a module
*lives* (in-repo → external repo), never *how* it is loaded.
