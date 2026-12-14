package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"learnos/internal/config"
	"learnos/internal/model"
	"path/filepath"
	"testing"
)

func TestFinanceSyncMigration43(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Environment: "production", DatabasePath: filepath.Join(dir, "sync.db"), BackupDir: filepath.Join(dir, "backups"), BackupRetentionCount: 5}
	old, err := gorm.Open(sqlite.Open(cfg.DatabasePath), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err = old.AutoMigrate(&model.SystemMetadata{}, &model.FinanceLedger{}); err != nil {
		t.Fatal(err)
	}
	if err = old.Create(&model.SystemMetadata{ID: 1, SchemaVersion: 42}).Error; err != nil {
		t.Fatal(err)
	}
	ledger := model.FinanceLedger{UserID: 1, Name: "legacy", Revision: 7}
	if err = old.Create(&ledger).Error; err != nil {
		t.Fatal(err)
	}
	conn, _ := old.DB()
	if err = conn.Close(); err != nil {
		t.Fatal(err)
	}
	for pass := range 2 {
		db, err := Open(cfg)
		if err != nil {
			t.Fatal(err)
		}
		conn, _ := db.DB()
		var meta model.SystemMetadata
		if db.First(&meta, 1).Error != nil || meta.SchemaVersion != model.CurrentSchemaVersion || meta.SchemaVersion < 43 {
			t.Fatal("schema", meta.SchemaVersion)
		}
		for _, table := range []string{"finance_sync_configs", "finance_sync_records"} {
			if !db.Migrator().HasTable(table) {
				t.Fatal("missing", table)
			}
		}
		var l model.FinanceLedger
		if db.First(&l, ledger.ID).Error != nil || l.Name != ledger.Name || l.Revision != 7 {
			t.Fatal("lost ledger")
		}
		if pass == 0 {
			if err = db.Create(&model.FinanceSyncConfig{UserID: 1, RulesText: "rule"}).Error; err != nil {
				t.Fatal(err)
			}
			for _, src := range []string{"first", "second"} {
				if err = db.Create(&model.FinanceSyncRecord{UserID: 1, SourceText: src, Status: model.FinanceSyncNeedsReview}).Error; err != nil {
					t.Fatal(err)
				}
			}
		} else {
			var c model.FinanceSyncConfig
			var records []model.FinanceSyncRecord
			if db.First(&c).Error != nil || c.RulesText != "rule" || db.Order("id").Find(&records).Error != nil || len(records) != 2 || records[1].SourceText != "second" {
				t.Fatal("reopening changed sync data")
			}
		}
		if err = conn.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
