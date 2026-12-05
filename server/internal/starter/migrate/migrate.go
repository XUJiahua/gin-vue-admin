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

//go:embed sql/*.sql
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
	names, err := fs.Glob(source, "sql/*.sql")
	if err != nil {
		return err
	}
	var applied []entry
	if err := db.Find(&applied).Error; err != nil {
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
		if err := db.Create(&entry{Version: name, Checksum: known[name], AppliedAt: time.Now().UTC()}).Error; err != nil {
			return err
		}
	}
	return nil
}
