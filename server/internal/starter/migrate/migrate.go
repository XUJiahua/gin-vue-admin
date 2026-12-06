// Package migrate owns reviewed, append-only business migrations. Application startup
// only checks the ledger; schema changes are an explicit deployment step.
package migrate

import (
	"context"
	"crypto/sha256"
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"gorm.io/gorm"
)

//go:embed sql/*.sql sql/v2/*.sql
var source embed.FS

type entry struct {
	Version   string `gorm:"primaryKey"`
	Checksum  string
	AppliedAt time.Time
}

func (entry) TableName() string { return "starter_schema_migrations" }

func supported(db *gorm.DB) error {
	if db == nil {
		return fmt.Errorf("starter database is not configured")
	}
	if d := db.Dialector.Name(); d != "postgres" && d != "sqlite" {
		return fmt.Errorf("unsupported starter dialect: %s", d)
	}
	return nil
}

// Apply serializes PostgreSQL deploys with a transaction-scoped advisory lock.
// SQLite deployments must run one migrator; competing writers fail instead of skipping work.
func Apply(ctx context.Context, db *gorm.DB) error {
	if err := supported(db); err != nil {
		return err
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(71463022001)").Error; err != nil {
				return err
			}
		}
		if IsV2(tx) {
			return walkLineage(tx, true, true)
		}
		if err := tx.Exec(`CREATE TABLE IF NOT EXISTS starter_schema_migrations (version VARCHAR(100) PRIMARY KEY, checksum VARCHAR(64) NOT NULL, applied_at TIMESTAMP NOT NULL)`).Error; err != nil {
			return err
		}
		return walk(tx, true)
	})
}

func Check(ctx context.Context, db *gorm.DB) error {
	if err := supported(db); err != nil {
		return err
	}
	return walk(db.WithContext(ctx), false)
}

func walk(db *gorm.DB, apply bool) error {
	return walkLineage(db, apply, IsV2(db))
}
func walkLineage(db *gorm.DB, apply, v2 bool) error {
	names, err := fs.Glob(source, "sql/*.sql")
	if err != nil {
		return err
	}
	ledger := "starter_schema_migrations"
	if v2 {
		ledger = "starter_v2_schema_migrations"
		filtered := []string{"sql/v2/0001_accounts_" + db.Dialector.Name() + ".sql"}
		for _, name := range names {
			if name != "sql/0004_platform_admin.sql" {
				filtered = append(filtered, name)
			}
		}
		names = filtered
	}
	var applied []entry
	if err := db.Table(ledger).Find(&applied).Error; err != nil {
		return fmt.Errorf("read migration ledger (run starterctl migrate): %w", err)
	}
	known := make(map[string]string, len(names))
	for _, name := range names {
		content, err := source.ReadFile(name)
		if err != nil {
			return err
		}
		checksum := fmt.Sprintf("%x", sha256.Sum256(content))
		known[name] = checksum
	}
	for _, row := range applied {
		if known[row.Version] != row.Checksum {
			return fmt.Errorf("unknown or modified migration: %s", row.Version)
		}
	}
	existing := make(map[string]bool, len(applied))
	for _, row := range applied {
		existing[row.Version] = true
	}
	for _, name := range names {
		if existing[name] {
			continue
		}
		if !apply {
			return fmt.Errorf("pending migration: %s (run starterctl migrate)", name)
		}
		content, _ := source.ReadFile(name)
		// Migration files intentionally contain plain DDL only: no procedural SQL or semicolons in literals.
		for _, statement := range strings.Split(string(content), ";") {
			if strings.TrimSpace(statement) == "" {
				continue
			}
			if err := db.Exec(statement).Error; err != nil {
				return fmt.Errorf("apply %s: %w", name, err)
			}
		}
		if err := db.Table(ledger).Create(&entry{Version: name, Checksum: known[name], AppliedAt: time.Now().UTC()}).Error; err != nil {
			return err
		}
	}
	return nil
}

// IsV2 selects an explicitly installed independent lineage. Check validates every entry.
func IsV2(db *gorm.DB) bool { return db.Migrator().HasTable("starter_v2_schema_migrations") }

// Install creates only the independent Starter schema in an empty database/schema.
// Existing databases must use their original checksummed migration lineage.
func Install(ctx context.Context, db *gorm.DB) error {
	if err := supported(db); err != nil {
		return err
	}
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if tx.Dialector.Name() == "postgres" {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(71463022001)").Error; err != nil {
				return err
			}
		}
		if IsV2(tx) {
			return walkLineage(tx, true, true)
		}
		tables, err := tx.Migrator().GetTables()
		if err != nil {
			return err
		}
		for _, table := range tables {
			if table != "sqlite_sequence" {
				return fmt.Errorf("install requires an empty database/schema; use explicit legacy adoption and migrate for existing data")
			}
		}
		if err := tx.Exec("CREATE TABLE starter_v2_schema_migrations (version VARCHAR(100) PRIMARY KEY, checksum VARCHAR(64) NOT NULL, applied_at TIMESTAMP NOT NULL)").Error; err != nil {
			return err
		}
		return walkLineage(tx, true, true)
	})
}
