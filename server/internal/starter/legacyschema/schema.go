// Package legacyschema owns the offline legacy SQL baseline. It never seeds
// accounts/roles, infers tenant ownership, or changes an existing legacy table.
package legacyschema

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"
)

//go:embed sql/*.sql contract_*.json
var source embed.FS

const version = "0001_legacy"
const ledgerName = "starter_legacy_schema_migrations"

type Column struct {
	Name       string `json:"name"`
	Type       string `json:"type"`
	Nullable   bool   `json:"nullable"`
	Default    string `json:"default"`
	PrimaryKey bool   `json:"primaryKey"`
	Auto       bool   `json:"auto"`
	Hidden     bool   `json:"hidden,omitempty"`
}
type Index struct {
	Name       string `json:"name"`
	Unique     bool   `json:"unique"`
	Definition string `json:"definition"`
	Invalid    bool   `json:"invalid,omitempty"`
}
type Table struct {
	Name        string   `json:"name"`
	Kind        string   `json:"kind,omitempty"`
	Columns     []Column `json:"columns"`
	Indexes     []Index  `json:"indexes"`
	Constraints []string `json:"constraints,omitempty"`
	Definition  string   `json:"definition,omitempty"`
}
type contract struct {
	Version string  `json:"version"`
	Dialect string  `json:"dialect"`
	Tables  []Table `json:"tables"`
}
type baseline struct {
	contract
	sql, checksum string
}
type migration struct {
	Version        string `gorm:"primaryKey"`
	Checksum       string
	SnapshotSHA256 string
	Mode           string
	AppliedAt      time.Time
}

func (migration) TableName() string { return ledgerName }

type Report struct {
	Format         string   `json:"format"`
	Dialect        string   `json:"dialect"`
	Namespace      string   `json:"namespace"`
	Version        string   `json:"version"`
	BaselineSHA256 string   `json:"baselineSha256"`
	SnapshotSHA256 string   `json:"snapshotSha256"`
	Status         string   `json:"status"`
	Compatible     bool     `json:"compatible"`
	Tables         []Table  `json:"tables"`
	ExtraObjects   []string `json:"extraObjects"`
	Issues         []string `json:"issues"`
}

func digest(raw []byte) string { s := sha256.Sum256(raw); return hex.EncodeToString(s[:]) }
func load(db *gorm.DB) (baseline, error) {
	var b baseline
	if db == nil {
		return b, fmt.Errorf("legacy database is not configured")
	}
	dialect := db.Dialector.Name()
	if dialect != "sqlite" && dialect != "postgres" {
		return b, fmt.Errorf("legacy schema supports sqlite/postgres only")
	}
	raw, err := source.ReadFile("contract_" + dialect + ".json")
	if err != nil {
		return b, err
	}
	if err = json.Unmarshal(raw, &b.contract); err != nil {
		return b, err
	}
	sql, err := source.ReadFile("sql/" + version + "_" + dialect + ".sql")
	if err != nil {
		return b, err
	}
	b.sql = string(sql)
	b.checksum = digest(append(append(sql, 0), raw...))
	return b, nil
}

// normalType compares native type spellings, not SQLite's permissive affinity.
func normalType(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "character varying", "varchar")
	s = strings.ReplaceAll(s, "timestamp with time zone", "timestamptz")
	return s
}

var casts = regexp.MustCompile(`::(?:text|character varying(?:\(\d+\))?|boolean|bigint|integer|jsonb|json)$`)

func normalDefault(s string) string {
	s = strings.TrimSpace(s)
	for len(s) > 1 && s[0] == '(' && s[len(s)-1] == ')' {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	s = casts.ReplaceAllString(s, "")
	if len(s) > 1 && s[0] == '"' && s[len(s)-1] == '"' {
		s = "'" + strings.ReplaceAll(s[1:len(s)-1], "'", "''") + "'"
	}
	if strings.EqualFold(s, "null") {
		return ""
	}
	return s
}
func normalIndex(s string) string {
	// Baseline indexes contain only plain columns. Preserve the complete suffix,
	// including a partial predicate/collation/order; those must not impersonate it.
	if i := strings.Index(s, "("); i >= 0 {
		s = s[i:]
	}
	var out strings.Builder
	for _, r := range s {
		if !unicode.IsSpace(r) && r != '`' && r != '"' {
			out.WriteRune(r)
		}
	}
	return out.String()
}
func compare(want, actual Table) []string {
	issues := []string{}
	if actual.Kind != "table" {
		return []string{want.Name + ": missing or not an ordinary table"}
	}
	cols := map[string]Column{}
	for _, c := range actual.Columns {
		cols[c.Name] = c
	}
	for _, w := range want.Columns {
		a, ok := cols[w.Name]
		if !ok {
			issues = append(issues, want.Name+"."+w.Name+": missing column")
			continue
		}
		prefix := want.Name + "." + w.Name + ": "
		if normalType(a.Type) != w.Type {
			issues = append(issues, prefix+"type/length differs")
		}
		if a.Nullable != w.Nullable {
			issues = append(issues, prefix+"nullability differs")
		}
		if a.PrimaryKey != w.PrimaryKey {
			issues = append(issues, prefix+"primary key differs")
		}
		if a.Hidden {
			issues = append(issues, prefix+"generated/hidden column cannot replace a stored column")
		}
		if a.Auto != w.Auto {
			issues = append(issues, prefix+"auto-generated key differs")
		}
		if !w.Auto && normalDefault(a.Default) != w.Default {
			issues = append(issues, prefix+"default differs")
		}
	}
	// Extra PK columns would change a required key's uniqueness semantics.
	for _, a := range actual.Columns {
		if _, ok := colsWanted(want)[a.Name]; !ok && a.PrimaryKey {
			issues = append(issues, want.Name+"."+a.Name+": extra primary key column")
		}
	}
	for _, w := range want.Indexes {
		found := false
		for _, a := range actual.Indexes {
			if a.Name == w.Name {
				found = true
				if a.Unique != w.Unique || a.Invalid || normalIndex(a.Definition) != w.Definition {
					issues = append(issues, want.Name+"."+w.Name+": index definition differs")
				}
				break
			}
		}
		if !found {
			issues = append(issues, want.Name+"."+w.Name+": missing index")
		}
	}
	return issues
}
func colsWanted(t Table) map[string]bool {
	m := map[string]bool{}
	for _, c := range t.Columns {
		m[c.Name] = true
	}
	return m
}

// Inspect is catalog-only: it works with read-only database credentials. The
// snapshot includes baseline-table extensions, constraints and extra-object names,
// but never row values, connection strings, passwords, or sequence current values.
func Inspect(ctx context.Context, db *gorm.DB) (Report, error) {
	b, err := load(db)
	if err != nil {
		return Report{}, err
	}
	return inspect(db.WithContext(ctx), b)
}
func inspect(db *gorm.DB, b baseline) (Report, error) {
	r := Report{Format: "starter-legacy-schema-report/v1", Dialect: b.Dialect, Version: version, BaselineSHA256: b.checksum, Tables: []Table{}, ExtraObjects: []string{}, Issues: []string{}}
	objects, namespace, err := catalog(db)
	if err != nil {
		return r, fmt.Errorf("legacy catalog inspection failed: %w", err)
	}
	r.Namespace = namespace
	known := map[string]bool{}
	present := 0
	for _, want := range b.Tables {
		known[want.Name] = true
		actual := Table{Name: want.Name, Kind: objects[want.Name], Columns: []Column{}, Indexes: []Index{}}
		if actual.Kind != "" {
			present++
		}
		if actual.Kind == "table" {
			if err = readTable(db, &actual); err != nil {
				return r, fmt.Errorf("inspect legacy table %s: %w", want.Name, err)
			}
		}
		r.Tables = append(r.Tables, actual)
		r.Issues = append(r.Issues, compare(want, actual)...)
	}
	for name, kind := range objects {
		if !known[name] && name != ledgerName {
			r.ExtraObjects = append(r.ExtraObjects, kind+":"+name)
		}
	}
	sort.Strings(r.ExtraObjects)
	// Hash schema state only. Ledger validation is independent, and replaying an
	// adoption using the same reviewed physical snapshot is idempotent.
	raw, _ := json.Marshal(struct {
		Dialect, Namespace, Baseline string
		Tables                       []Table
		Extras                       []string
	}{r.Dialect, r.Namespace, r.BaselineSHA256, r.Tables, r.ExtraObjects})
	r.SnapshotSHA256 = digest(raw)
	managed := false
	if kind, ok := objects[ledgerName]; ok {
		if kind != "table" {
			r.Issues = append(r.Issues, "legacy migration ledger is not an ordinary table")
		} else {
			var rows []migration
			if err = db.Find(&rows).Error; err != nil {
				return r, fmt.Errorf("legacy ledger unavailable: %w", err)
			}
			for _, row := range rows {
				if row.Version != version || row.Checksum != b.checksum || !regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(row.SnapshotSHA256) || (row.Mode != "create" && row.Mode != "adopt") || row.AppliedAt.IsZero() {
					r.Issues = append(r.Issues, "unknown or modified legacy migration ledger")
				} else {
					managed = true
				}
			}
			if len(rows) != 1 {
				r.Issues = append(r.Issues, "legacy migration ledger must contain the exact known baseline")
			}
		}
	}
	r.Compatible = len(r.Issues) == 0
	switch {
	case present == 0 && !managed && objects[ledgerName] == "":
		r.Status = "empty"
	case !r.Compatible:
		r.Status = "drift"
	case managed:
		r.Status = "managed"
	default:
		r.Status = "unmanaged"
	}
	return r, nil
}

// Check is the opt-in startup gate. It performs no DDL, seed, repair, or adoption.
func Check(ctx context.Context, db *gorm.DB) error {
	r, err := Inspect(ctx, db)
	if err != nil {
		return err
	}
	if r.Status != "managed" {
		return fmt.Errorf("legacy schema is %s (%d issues); run offline legacy-schema-check", r.Status, len(r.Issues))
	}
	return nil
}
func lock(tx *gorm.DB, b baseline) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	if err := tx.Exec("SELECT pg_advisory_xact_lock(71463022007)").Error; err != nil {
		return err
	}
	objects, _, err := catalog(tx)
	if err != nil {
		return err
	}
	for _, t := range b.Tables {
		if objects[t.Name] == "table" {
			if err = tx.Exec("LOCK TABLE " + quote(t.Name) + " IN SHARE ROW EXCLUSIVE MODE").Error; err != nil {
				return err
			}
		}
	}
	if objects[ledgerName] == "table" {
		return tx.Exec("LOCK TABLE " + quote(ledgerName) + " IN SHARE ROW EXCLUSIVE MODE").Error
	}
	return nil
}
func quote(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }
func createLedger(tx *gorm.DB, b baseline, sha, mode string) error {
	if err := tx.Exec(`CREATE TABLE IF NOT EXISTS starter_legacy_schema_migrations (version VARCHAR(100) PRIMARY KEY,checksum VARCHAR(64) NOT NULL,snapshot_sha256 VARCHAR(64) NOT NULL,mode VARCHAR(10) NOT NULL,applied_at TIMESTAMP NOT NULL)`).Error; err != nil {
		return err
	}
	return tx.Create(&migration{Version: version, Checksum: b.checksum, SnapshotSHA256: sha, Mode: mode, AppliedAt: time.Now().UTC()}).Error
}

// Apply creates only an absent baseline. A partial/pre-existing legacy schema is
// rejected, even if its shape happens to match; adopt is an explicit other step.
func Apply(ctx context.Context, db *gorm.DB) (Report, error) {
	b, err := load(db)
	if err != nil {
		return Report{}, err
	}
	var report Report
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lock(tx, b); err != nil {
			return err
		}
		before, err := inspect(tx, b)
		if err != nil {
			return err
		}
		if before.Status == "managed" {
			report = before
			return nil
		}
		if before.Status != "empty" {
			return fmt.Errorf("legacy schema is %s; apply requires no baseline objects; inspect and explicitly adopt existing databases", before.Status)
		}
		// Reviewed v1 statements have no semicolons in literals or procedural bodies.
		for _, s := range strings.Split(b.sql, ";") {
			if strings.TrimSpace(s) != "" {
				if err = tx.Exec(s).Error; err != nil {
					return fmt.Errorf("apply legacy baseline: %w", err)
				}
			}
		}
		after, err := inspect(tx, b)
		if err != nil {
			return err
		}
		if !after.Compatible {
			return fmt.Errorf("created legacy schema does not match its reviewed contract: %v", after.Issues)
		}
		if err = createLedger(tx, b, after.SnapshotSHA256, "create"); err != nil {
			return err
		}
		report, err = inspect(tx, b)
		if err != nil {
			return err
		}
		if report.Status != "managed" || report.SnapshotSHA256 != after.SnapshotSHA256 {
			return fmt.Errorf("legacy schema changed during apply")
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	return report, nil
}

// Adopt records a compatible pre-existing schema, bound to the exact inspected
// physical snapshot. It never runs baseline SQL or rewrites any legacy record.
func Adopt(ctx context.Context, db *gorm.DB, expectedSHA string) (Report, error) {
	if !regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(expectedSHA) {
		return Report{}, fmt.Errorf("adopt requires the reviewed snapshot SHA-256")
	}
	b, err := load(db)
	if err != nil {
		return Report{}, err
	}
	var report Report
	err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := lock(tx, b); err != nil {
			return err
		}
		r, err := inspect(tx, b)
		if err != nil {
			return err
		}
		if !r.Compatible {
			return fmt.Errorf("legacy schema is not compatible; inspect and review differences before adoption")
		}
		if r.SnapshotSHA256 != expectedSHA {
			return fmt.Errorf("legacy snapshot changed; review a new legacy-schema-check report")
		}
		if r.Status == "managed" {
			report = r
			return nil
		}
		if err = createLedger(tx, b, r.SnapshotSHA256, "adopt"); err != nil {
			return err
		}
		report, err = inspect(tx, b)
		if err != nil {
			return err
		}
		if report.Status != "managed" || report.SnapshotSHA256 != expectedSHA {
			return fmt.Errorf("legacy schema changed during adoption")
		}
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	return report, nil
}
