package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"learnos/internal/config"
	"learnos/internal/model"
	"path/filepath"
	"testing"
)

func TestValueItemRepeatMigrationPersists(t *testing.T) {
	cfg := config.Config{DatabasePath: filepath.Join(t.TempDir(), "value.db")}
	db, e := Open(cfg)
	if e != nil {
		t.Fatal(e)
	}
	row := model.ValueItem{UserID: 1, Name: "持久化物品", PurchasePriceMinor: 999999999999, PurchaseDate: "2024-02-29", Category: "自定义", Icon: "💻", Status: "active"}
	if e = db.Create(&row).Error; e != nil {
		t.Fatal(e)
	}
	conn, _ := db.DB()
	conn.Close()
	db, e = Open(cfg)
	if e != nil {
		t.Fatal(e)
	}
	conn, _ = db.DB()
	defer conn.Close()
	var got model.ValueItem
	if e = db.First(&got, row.ID).Error; e != nil || got.PurchasePriceMinor != row.PurchasePriceMinor || got.Category != row.Category {
		t.Fatal(got, e)
	}
	for _, index := range []string{"idx_value_owner_category", "idx_value_owner_status", "idx_value_owner_date"} {
		if !db.Migrator().HasIndex(&model.ValueItem{}, index) {
			t.Fatal(index)
		}
	}
	if db.Migrator().HasColumn(&model.ValueItem{}, "daily_cost_minor") {
		t.Fatal("derived cost persisted")
	}
}

func TestValueLifecycleUpgradeAndRepeat(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Environment: "production", DatabasePath: filepath.Join(dir, "legacy.db"), BackupDir: filepath.Join(dir, "backups"), BackupRetentionCount: 5}
	old, e := gorm.Open(sqlite.Open(cfg.DatabasePath), &gorm.Config{Logger: logger.Discard})
	if e != nil {
		t.Fatal(e)
	}
	if e = old.AutoMigrate(&model.SystemMetadata{}); e != nil {
		t.Fatal(e)
	}
	old.Create(&model.SystemMetadata{ID: 1, SchemaVersion: 36})
	if e = old.Exec(`CREATE TABLE value_items (id integer PRIMARY KEY, user_id integer NOT NULL, name text NOT NULL, category text, purchase_price_minor integer NOT NULL, purchase_date text NOT NULL, icon text, status text NOT NULL DEFAULT 'active', note text, transaction_id integer, version integer NOT NULL DEFAULT 1, created_at datetime, updated_at datetime)`).Error; e != nil {
		t.Fatal(e)
	}
	old.Exec(`INSERT INTO value_items VALUES (1,1,'原始名称','自定义',999999999999,'2024-02-29','📦','active','原始备注',NULL,3,'2024-02-29 00:00:00','2024-03-01 00:00:00'),(2,1,'暂停物品','其他',100,'2024-01-01','📦','paused','保留',NULL,2,'2024-01-01 00:00:00','2024-02-01 00:00:00')`)
	conn, _ := old.DB()
	conn.Close()
	for i := 0; i < 2; i++ {
		db, e := Open(cfg)
		if e != nil {
			t.Fatal(e)
		}
		conn, _ = db.DB()
		var row model.ValueItem
		db.Preload("Events").First(&row, 1)
		if row.Name != "原始名称" || row.Note != "原始备注" || row.Version != 3 || row.ExpectedLifetime != nil || row.PurchasePriceMinor != 999999999999 || len(row.Events) != 1 || row.Events[0].OccurredOn != "2024-02-29" {
			t.Fatal("facts changed", row)
		}
		var count int64
		db.Model(&model.ValueItemEvent{}).Count(&count)
		if count != 3 {
			t.Fatal("duplicate history", count)
		}
		var paused model.ValueItem
		db.Preload("Events").First(&paused, 2)
		if len(paused.Events) != 2 || paused.Status != "paused" {
			t.Fatal(paused)
		}
		for _, idx := range []string{"idx_value_event_sequence", "idx_value_event_date"} {
			if !db.Migrator().HasIndex(&model.ValueItemEvent{}, idx) {
				t.Fatal(idx)
			}
		}
		conn.Close()
	}
	backups, e := ListBackups(cfg.BackupDir)
	if e != nil || len(backups) != 1 {
		t.Fatal("migration backup", backups, e)
	}
}
