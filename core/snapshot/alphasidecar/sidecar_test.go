package alphasidecar_test

import (
	"math/big"
	"strings"
	"testing"

	"github.com/BetweenBits-org/zk-pos-ext/core/alpha"
	"github.com/BetweenBits-org/zk-pos-ext/core/snapshot/alphasidecar"
)

const manifestCSV = `module_id,scope,field_name,field_type,required,description
demo.v1,snapshot,limit,uint64,1,daily limit
demo.v1,account,cap,uint64,1,per-account cap
demo.v1,asset,floor,uint64,1,asset floor
demo.v1,asset,ceil,uint64,1,asset ceil
`

const valuesCSV = `module_id,scope,subject,field_name,value
demo.v1,snapshot,snapshot,limit,1000
demo.v1,account,acctA,cap,50
demo.v1,account,acctB,cap,60
demo.v1,asset,0,floor,1
demo.v1,asset,0,ceil,9
demo.v1,asset,1,floor,2
demo.v1,asset,1,ceil,8
`

func bigOf(t *testing.T, v any, want int64) {
	t.Helper()
	b, ok := v.(*big.Int)
	if !ok {
		t.Fatalf("value is %T, want *big.Int", v)
	}
	if b.Int64() != want {
		t.Errorf("got %v, want %d", b, want)
	}
}

// TestProject_OrdersAndResolves proves the S3b-2 core: parse the EAV sidecar
// and project a module's values into AlphaInputs in canonical order
// (field_name-sorted within scope; accounts in batch order; assets 0..n).
func TestProject_OrdersAndResolves(t *testing.T) {
	sc, err := alphasidecar.Parse(strings.NewReader(manifestCSV), strings.NewReader(valuesCSV))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	shape := alpha.AlphaShape{NbPublic: 1, PerUser: 1, PerAsset: 2}
	in, err := alphasidecar.Project(sc, "demo.v1", shape, []string{"acctA", "acctB"}, 2)
	if err != nil {
		t.Fatalf("Project: %v", err)
	}

	bigOf(t, in.Public[0], 1000) // snapshot:limit

	bigOf(t, in.PerUser[0][0], 50) // acctA:cap
	bigOf(t, in.PerUser[1][0], 60) // acctB:cap

	// asset fields sorted by name: ceil < floor
	bigOf(t, in.PerAsset[0][0], 9) // asset 0, ceil
	bigOf(t, in.PerAsset[0][1], 1) // asset 0, floor
	bigOf(t, in.PerAsset[1][0], 8) // asset 1, ceil
	bigOf(t, in.PerAsset[1][1], 2) // asset 1, floor
}

func TestProject_ShapeMismatchRejected(t *testing.T) {
	sc, _ := alphasidecar.Parse(strings.NewReader(manifestCSV), strings.NewReader(valuesCSV))
	// manifest has 1 snapshot field, but claim NbPublic=2
	_, err := alphasidecar.Project(sc, "demo.v1", alpha.AlphaShape{NbPublic: 2, PerUser: 1, PerAsset: 2}, []string{"acctA"}, 2)
	if err == nil {
		t.Error("Project must reject a Shape whose counts disagree with the manifest")
	}
}

func TestParse_ValueWithoutManifestRejected(t *testing.T) {
	bad := valuesCSV + "demo.v1,snapshot,snapshot,undeclared,5\n"
	_, err := alphasidecar.Parse(strings.NewReader(manifestCSV), strings.NewReader(bad))
	if err == nil {
		t.Error("Parse must reject a value row with no matching manifest field")
	}
}

func TestProject_AccountAssetRejected(t *testing.T) {
	m := manifestCSV + "demo.v1,account_asset,x,uint64,1,unsupported\n"
	sc, _ := alphasidecar.Parse(strings.NewReader(m), strings.NewReader(valuesCSV))
	_, err := alphasidecar.Project(sc, "demo.v1", alpha.AlphaShape{NbPublic: 1, PerUser: 1, PerAsset: 2}, []string{"acctA"}, 2)
	if err == nil {
		t.Error("Project must reject account_asset fields (no AlphaInputs slot yet)")
	}
}
