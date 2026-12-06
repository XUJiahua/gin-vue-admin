package dbopen

import (
	"gorm.io/gorm"
	"path/filepath"
	"testing"
	"time"
)

func TestForeignKeysSurviveReplacementAndTransactions(t *testing.T) {
	db, err := gorm.Open(SQLite(filepath.Join(t.TempDir(), "actual-entry.sqlite")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	pool, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	pool.SetMaxOpenConns(1)
	for _, q := range []string{"CREATE TABLE parent(id INTEGER PRIMARY KEY)", "CREATE TABLE child(id INTEGER PRIMARY KEY,parent_id INTEGER REFERENCES parent(id))"} {
		if err = db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	pool.SetConnMaxLifetime(time.Nanosecond)
	for i := 0; i < 3; i++ {
		var enabled int
		if err = db.Raw("PRAGMA foreign_keys").Scan(&enabled).Error; err != nil || enabled != 1 {
			t.Fatal("replacement connection disabled foreign keys", enabled, err)
		}
		err = db.Transaction(func(tx *gorm.DB) error { return tx.Exec("INSERT INTO child(id,parent_id) VALUES(?,999)", i).Error })
		if err == nil {
			t.Fatal("transaction accepted orphan on a new connection")
		}
	}
}
