// Package alphasidecar reads the model-neutral alpha input sidecar
// (alpha_manifest.csv + alpha_values.csv — core/snapshot/schema.
// StandardAlphaSchema) and projects a module's values into an
// alpha.AlphaInputs assignment for the prover witness (M8 S3b-2).
//
// It is the data half of axis ① generic-alpha: S3b wired AlphaInputs as a
// circuit witness field and sized it from the module's Shape(); this turns
// the on-disk EAV rows into the concrete values that populate it, in the
// canonical field order so the assignment matches the keygen template.
//
// Scope → AlphaInputs slot mapping:
//
//	snapshot → Public    (global scalars)
//	account  → PerUser   (one row per batch account, in batch order)
//	asset    → PerAsset  (one row per asset slot 0..nbAssets-1)
//	account_asset → (no AlphaInputs slot yet — reserved; Project errors if used)
//
// Within a scope, fields are ordered by field_name (the manifest SortKey),
// so Public[i]/PerUser[u][i]/PerAsset[a][i] is the i-th sorted field. The
// module's Shape() counts must match the manifest field counts per scope.
package alphasidecar

import (
	"encoding/csv"
	"fmt"
	"io"
	"math/big"
	"sort"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	"github.com/BetweenBits-org/zk-pos-ext/core/snapshot/schema"
)

const (
	scopeSnapshot     = schema.AlphaScopeSnapshot
	scopeAsset        = schema.AlphaScopeAsset
	scopeAccount      = schema.AlphaScopeAccount
	scopeAccountAsset = schema.AlphaScopeAccountAsset
)

// fieldDecl is one alpha_manifest.csv row (description dropped — not needed
// for projection).
type fieldDecl struct {
	scope     string
	fieldName string
	fieldType string
	required  bool
}

// Sidecar is the parsed alpha sidecar: per-module field declarations and
// EAV values, ready for Project.
type Sidecar struct {
	// manifest[moduleID] = declared fields (unsorted; Project sorts).
	manifest map[string][]fieldDecl
	// values[moduleID][scope][subject][fieldName] = raw value string.
	values map[string]map[string]map[string]map[string]string
}

var manifestHeader = []string{"module_id", "scope", "field_name", "field_type", "required", "description"}
var valuesHeader = []string{"module_id", "scope", "subject", "field_name", "value"}

func validScope(s string) bool {
	switch s {
	case scopeSnapshot, scopeAsset, scopeAccount, scopeAccountAsset:
		return true
	}
	return false
}

// Parse reads the manifest and values CSV streams and enforces the cross
// invariants (header shape; scope closed; every value row matches a manifest
// field). Either reader may be nil for a deployment with no alpha fields;
// the result is an empty Sidecar that Project treats as "no values".
func Parse(manifest, values io.Reader) (*Sidecar, error) {
	s := &Sidecar{
		manifest: map[string][]fieldDecl{},
		values:   map[string]map[string]map[string]map[string]string{},
	}
	if manifest != nil {
		if err := s.readManifest(manifest); err != nil {
			return nil, err
		}
	}
	if values != nil {
		if err := s.readValues(values); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Sidecar) readManifest(r io.Reader) error {
	rows, err := readCSV(r, manifestHeader, schema.AlphaManifestFile)
	if err != nil {
		return err
	}
	for i, row := range rows {
		module, scope, name, ftype, req := row[0], row[1], row[2], row[3], row[4]
		if module == "" || name == "" {
			return fmt.Errorf("%s row %d: module_id and field_name are required", schema.AlphaManifestFile, i+2)
		}
		if !validScope(scope) {
			return fmt.Errorf("%s row %d: invalid scope %q", schema.AlphaManifestFile, i+2, scope)
		}
		if req != "0" && req != "1" {
			return fmt.Errorf("%s row %d: required must be 0 or 1, got %q", schema.AlphaManifestFile, i+2, req)
		}
		s.manifest[module] = append(s.manifest[module], fieldDecl{
			scope: scope, fieldName: name, fieldType: ftype, required: req == "1",
		})
	}
	return nil
}

func (s *Sidecar) readValues(r io.Reader) error {
	rows, err := readCSV(r, valuesHeader, schema.AlphaValuesFile)
	if err != nil {
		return err
	}
	for i, row := range rows {
		module, scope, subject, name, val := row[0], row[1], row[2], row[3], row[4]
		if !validScope(scope) {
			return fmt.Errorf("%s row %d: invalid scope %q", schema.AlphaValuesFile, i+2, scope)
		}
		if !s.declared(module, scope, name) {
			return fmt.Errorf("%s row %d: (%s,%s,%s) has no matching alpha_manifest.csv field",
				schema.AlphaValuesFile, i+2, module, scope, name)
		}
		m := s.values[module]
		if m == nil {
			m = map[string]map[string]map[string]string{}
			s.values[module] = m
		}
		sc := m[scope]
		if sc == nil {
			sc = map[string]map[string]string{}
			m[scope] = sc
		}
		sub := sc[subject]
		if sub == nil {
			sub = map[string]string{}
			sc[subject] = sub
		}
		sub[name] = val
	}
	return nil
}

func (s *Sidecar) declared(module, scope, name string) bool {
	for _, f := range s.manifest[module] {
		if f.scope == scope && f.fieldName == name {
			return true
		}
	}
	return false
}

// fieldsInScope returns the module's fields for a scope, sorted by
// field_name (manifest SortKey) — the canonical projection order.
func (s *Sidecar) fieldsInScope(module, scope string) []fieldDecl {
	var out []fieldDecl
	for _, f := range s.manifest[module] {
		if f.scope == scope {
			out = append(out, f)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].fieldName < out[j].fieldName })
	return out
}

// Project resolves moduleID's alpha values from the sidecar, ordered to
// match a keygen template built by alpha.MakeInputs(shape, len(accountIDs),
// nbAssets). accountIDs are the batch's account_ids in witness order (the
// subject for account-scope lookups); asset subjects are decimal indices
// 0..nbAssets-1. The returned alpha.Values holds concrete *big.Int — the
// host-side, gob-serializable carrier; the prover lifts it into a circuit
// AlphaInputs assignment via Values.Assign().
//
// Errors if the module's Shape() counts disagree with the manifest field
// counts per scope, if a required value is missing, if a value does not
// parse as a non-negative integer, or if the module declares account_asset
// fields (no AlphaInputs slot yet).
func Project(s *Sidecar, moduleID string, shape alpha.AlphaShape, accountIDs []string, nbAssets int) (alpha.Values, error) {
	var zero alpha.Values

	if len(s.fieldsInScope(moduleID, scopeAccountAsset)) > 0 {
		return zero, fmt.Errorf("alphasidecar: module %q declares account_asset fields — unsupported (no AlphaInputs slot yet)", moduleID)
	}

	snap := s.fieldsInScope(moduleID, scopeSnapshot)
	acct := s.fieldsInScope(moduleID, scopeAccount)
	asset := s.fieldsInScope(moduleID, scopeAsset)

	if len(snap) != shape.NbPublic {
		return zero, fmt.Errorf("alphasidecar: module %q: %d snapshot fields but Shape.NbPublic=%d", moduleID, len(snap), shape.NbPublic)
	}
	if len(acct) != shape.PerUser {
		return zero, fmt.Errorf("alphasidecar: module %q: %d account fields but Shape.PerUser=%d", moduleID, len(acct), shape.PerUser)
	}
	if len(asset) != shape.PerAsset {
		return zero, fmt.Errorf("alphasidecar: module %q: %d asset fields but Shape.PerAsset=%d", moduleID, len(asset), shape.PerAsset)
	}

	out := alpha.MakeValues(shape, len(accountIDs), nbAssets)

	for i, f := range snap {
		v, err := s.lookup(moduleID, scopeSnapshot, scopeSnapshot, f)
		if err != nil {
			return zero, err
		}
		out.Public[i] = v
	}
	for u, id := range accountIDs {
		for i, f := range acct {
			v, err := s.lookup(moduleID, scopeAccount, id, f)
			if err != nil {
				return zero, err
			}
			out.PerUser[u][i] = v
		}
	}
	for a := 0; a < nbAssets; a++ {
		subject := fmt.Sprintf("%d", a)
		for i, f := range asset {
			v, err := s.lookup(moduleID, scopeAsset, subject, f)
			if err != nil {
				return zero, err
			}
			out.PerAsset[a][i] = v
		}
	}
	return out, nil
}

// Plan is a resolved alpha projection target for the witness builder: the
// parsed sidecar plus the module's identity and its circuit-authoritative
// Shape (the same Shape keygen sized the circuit's AlphaInputs from). The
// witness engine builds one Plan per run and threads it into each model's
// runner, which calls Project per batch with that batch's account ids.
//
// A nil Plan is the no-extension case (no module configured); a Plan with
// an empty Shape is a module that reads only base witness (no own inputs).
// Both project to empty alpha.Values, so the witness carries no alpha and
// the prover assigns a zero AlphaInputs (circuit identity unchanged). A
// Plan with own inputs but no Sidecar is a misconfiguration — Project errors
// rather than silently emitting an empty (and unsatisfiable) assignment.
type Plan struct {
	Sidecar  *Sidecar
	ModuleID string
	Shape    alpha.AlphaShape
}

// Project resolves one batch's alpha values from the plan. accountIDs are
// the batch's account_ids in witness order (the account-scope subjects);
// nbAssets is the deployment asset capacity (the asset-scope subject range
// 0..nbAssets-1).
//
//   - nil Plan          → empty Values (no module).
//   - empty Shape       → empty Values (module reads only base witness).
//   - own inputs, no Sidecar → error (the module needs values none were given).
//   - own inputs + Sidecar   → delegates to Project.
func (p *Plan) Project(accountIDs []string, nbAssets int) (alpha.Values, error) {
	if p == nil || p.Shape == (alpha.AlphaShape{}) {
		return alpha.Values{}, nil
	}
	if p.Sidecar == nil {
		return alpha.Values{}, fmt.Errorf("alphasidecar: module %q needs own inputs (shape %+v) but no alpha sidecar was provided", p.ModuleID, p.Shape)
	}
	return Project(p.Sidecar, p.ModuleID, p.Shape, accountIDs, nbAssets)
}

// lookup resolves one (module, scope, subject, field) value as a
// non-negative *big.Int. Missing + required → error; missing + optional → 0.
func (s *Sidecar) lookup(module, scope, subject string, f fieldDecl) (*big.Int, error) {
	raw, ok := s.values[module][scope][subject][f.fieldName]
	if !ok {
		if f.required {
			return nil, fmt.Errorf("alphasidecar: module %q: required %s field %q missing for subject %q",
				module, scope, f.fieldName, subject)
		}
		return big.NewInt(0), nil
	}
	n, ok := new(big.Int).SetString(raw, 10)
	if !ok || n.Sign() < 0 {
		return nil, fmt.Errorf("alphasidecar: module %q field %q subject %q: value %q is not a non-negative integer",
			module, f.fieldName, subject, raw)
	}
	return n, nil
}

// readCSV reads all data rows, validating the header matches want exactly.
func readCSV(r io.Reader, want []string, name string) ([][]string, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(want)
	records, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("%s: empty (header required)", name)
	}
	for i, h := range want {
		if records[0][i] != h {
			return nil, fmt.Errorf("%s: header[%d]=%q, want %q", name, i, records[0][i], h)
		}
	}
	return records[1:], nil
}
