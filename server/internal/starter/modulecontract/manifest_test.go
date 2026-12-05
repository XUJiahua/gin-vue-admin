package modulecontract

import (
	"encoding/json"
	"strings"
	"testing"
)

func example(t *testing.T) Manifest {
	t.Helper()
	m, err := Read("../../../../contracts/modules/workorders.json")
	if err != nil {
		t.Fatal(err)
	}
	return m
}
func TestContractRejectsAmbiguousAndUnsafeInput(t *testing.T) {
	m := example(t)
	raw := string(m.Canonical())
	for name, data := range map[string]string{
		"unknown":          strings.Replace(raw, `"version": 1`, `"version": 1, "unexpected": true`, 1),
		"duplicate":        strings.Replace(raw, `"version": 1`, `"version": 1, "version": 1`, 1),
		"trailing":         raw + `{}`,
		"nested duplicate": strings.Replace(raw, `"title": "检查备份"`, `"title": "检查备份", "title": "other"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Decode([]byte(data)); err == nil {
				t.Fatal("ambiguous input accepted")
			}
		})
	}
	tests := map[string]func(*Manifest){
		"customer namespace":   func(m *Manifest) { m.Name = "customers"; m.Migration = "0009_customers" },
		"attachment namespace": func(m *Manifest) { m.Name = "attachments"; m.Migration = "0007_attachments" },
		"membership namespace": func(m *Manifest) { m.Name = "members"; m.Migration = "0006_members" },
		"path traversal":       func(m *Manifest) { m.Name = "../escape" },
		"signed migration":     func(m *Manifest) { m.Migration = "+003_workorders" },
		"reserved field":       func(m *Manifest) { m.Fields[0].Name = "owner_id" },
		"sql field":            func(m *Manifest) { m.Fields[0].Name = `title);DROP TABLE x` },
		"vue interpolation":    func(m *Manifest) { m.Label = "{{globalThis}}" },
		"invalid enum":         func(m *Manifest) { m.Fields[1].Enum = []string{"open' OR '1'='1"} },
		"empty range":          func(m *Manifest) { n := int64(100); m.Fields[2].Minimum = &n },
		"duplicate Go field":   func(m *Manifest) { m.Fields[0].Name = "a1"; m.Fields[1].Name = "a_1" },
		"duplicate field":      func(m *Manifest) { m.Fields[1].Name = m.Fields[0].Name },
		"missing value":        func(m *Manifest) { m.Acceptance.Create = json.RawMessage(`{}`) },
		"null bool": func(m *Manifest) {
			m.Acceptance.Create = json.RawMessage(strings.Replace(string(m.Acceptance.Create), "false", "null", 1))
		},
		"same samples": func(m *Manifest) { m.Acceptance.Update = m.Acceptance.Create },
	}
	for name, change := range tests {
		t.Run(name, func(t *testing.T) {
			m := example(t)
			change(&m)
			if err := m.Validate(); err == nil {
				t.Fatal("unsafe contract accepted")
			}
		})
	}
}
func TestZeroAndFalseAreValid(t *testing.T) {
	if _, err := Read("../../../../contracts/examples/inventory.json"); err != nil {
		t.Fatal(err)
	}
}
