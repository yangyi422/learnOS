package database

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"learnos/internal/config"
	"learnos/internal/model"
)

func TestShelfSchema39AndBackup(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{
		Environment: "production", DatabasePath: filepath.Join(dir, "learnos.db"),
		BackupDir: filepath.Join(dir, "backups"), BackupRetentionCount: 5,
	}
	db, err := Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	// Recreate the previous schema boundary, including an existing Calibre row.
	if err := db.Migrator().DropTable(&model.ShelfBook{}); err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&model.SystemMetadata{}).Where("id = 1").Update("schema_version", 38).Error; err != nil {
		t.Fatal(err)
	}
	oldBook := model.MediaItem{UserID: 1, Source: "calibre", SourceID: "fixture", ExternalID: "42", Type: "book", Title: "旧目录"}
	if err := db.Create(&oldBook).Error; err != nil {
		t.Fatal(err)
	}
	conn, _ := db.DB()
	conn.Close()

	original := []byte("%PDF-1.7\n%%EOF\n")
	record := model.ShelfBook{UserID: 1, SHA256: "fixture", Title: "书库旧版迁移", ReadingStatus: "reading",
		Format: "pdf", OriginalName: "fixture.pdf", Version: 1, Size: int64(len(original)), Content: original}
	db, err = Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	conn, _ = db.DB()
	if err := db.Create(&record).Error; err != nil {
		conn.Close()
		t.Fatal(err)
	}
	conn.Close()
	db, err = Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	conn, _ = db.DB()
	defer conn.Close()
	var version model.SystemMetadata
	if err := db.First(&version, 1).Error; err != nil || version.SchemaVersion != model.CurrentSchemaVersion {
		t.Fatal(version, err)
	}
	if err := db.First(&oldBook, oldBook.ID).Error; err != nil || oldBook.Title != "旧目录" {
		t.Fatal(oldBook, err)
	}
	backups, err := ListBackups(cfg.BackupDir)
	if err != nil || len(backups) != 1 {
		t.Fatalf("expected exactly one migration backup: %v, %v", backups, err)
	}
	backup, err := CreateMediaBackup(context.Background(), db, cfg.DatabasePath, cfg.BackupDir, 5)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.OpenReader(backup.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	f, err := archive.Open("learnos.db")
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := io.ReadAll(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	restoredPath := filepath.Join(dir, "snapshot.db")
	if err := os.WriteFile(restoredPath, snapshot, 0600); err != nil {
		t.Fatal(err)
	}
	restored, err := gorm.Open(sqlite.Open(restoredPath), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		t.Fatal(err)
	}
	restoredConn, _ := restored.DB()
	defer restoredConn.Close()
	var got model.ShelfBook
	if err := restored.First(&got, record.ID).Error; err != nil ||
		!bytes.Equal(got.Content, original) || got.ReadingStatus != "reading" || got.UserID != 1 {
		t.Fatalf("book did not survive snapshot: %+v, %v", got, err)
	}
}
