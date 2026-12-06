package legacyschema

import (
	"crypto/sha256"
	"embed"
	"fmt"
	"testing"
)

// Frozen independently from the runtime. The retired models no longer define a product schema.
// Current-schema catalog/constraint/drift tests live in migrate, access and runtime.
//
//go:embed sql/*.sql contract_*.json
var source embed.FS

func TestHistoricalBaselineBytesRemainImmutable(t *testing.T) {
	for path, want := range map[string]string{
		"sql/0001_legacy_sqlite.sql":   "f39e97a3d4afeb7d860ba0ce6c4692382890d48ec2f0dee0a9aa2e42549cb68a",
		"sql/0001_legacy_postgres.sql": "be989c2156088538b12e27009e6b9ee4209a1df34709a05a81217e380873c1ea",
		"contract_sqlite.json":         "8173098abdb06bab3f869be2cd9e63e653d09db8154184a90cc6f30aa87f8a4a",
		"contract_postgres.json":       "552e69fe019d117ae09f756793d611cb1c018fafbbbc3fc1ad395d4fcfacba21",
	} {
		raw, err := source.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != want {
			t.Fatalf("historical baseline modified: %s", path)
		}
	}
}
