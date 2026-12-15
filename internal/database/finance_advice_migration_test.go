package database

import (
	"path/filepath"
	"testing"

	"learnos/internal/config"
	"learnos/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestFinanceAdviceMigration44(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Environment: "production", DatabasePath: filepath.Join(dir, "advice.db"), BackupDir: filepath.Join(dir, "backups"), BackupRetentionCount: 5}
	old, err := gorm.Open(sqlite.Open(cfg.DatabasePath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := old.AutoMigrate(&model.SystemMetadata{}); err != nil {
		t.Fatal(err)
	}
	if err := old.Create(&model.SystemMetadata{ID: 1, SchemaVersion: 43}).Error; err != nil {
		t.Fatal(err)
	}
	conn, err := old.DB()
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}

	for pass := range 2 {
		db, err := Open(cfg)
		if err != nil {
			t.Fatal(err)
		}
		conn, err := db.DB()
		if err != nil {
			t.Fatal(err)
		}
		var meta model.SystemMetadata
		if err := db.First(&meta, 1).Error; err != nil {
			t.Fatal(err)
		}
		if meta.SchemaVersion != model.CurrentSchemaVersion || meta.SchemaVersion < 44 {
			t.Fatal("unexpected schema", meta.SchemaVersion)
		}
		for _, row := range []any{
			&model.FinanceBudget{UserID: 1, LedgerID: 1, Currency: "CNY", TargetMinor: 50000},
			&model.FinanceMonthlyAdvice{UserID: 1, LedgerID: 1, Month: "2026-12", Currency: "CNY", AdviceJSON: "{}"},
		} {
			if !db.Migrator().HasTable(row) {
				t.Fatalf("missing table for %T", row)
			}
			if pass == 0 {
				if err := db.Create(row).Error; err != nil {
					t.Fatal(err)
				}
			} else {
				var count int64
				if err := db.Model(row).Where(row).Count(&count).Error; err != nil || count != 1 {
					t.Fatalf("after reopening %T: count=%d err=%v", row, count, err)
				}
			}
		}
		if err := conn.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
