package database

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"time"

	"learnos/internal/config"
	"learnos/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func Open(cfg config.Config) (*gorm.DB, error) {
	existingDatabase := databaseFileExists(cfg.DatabasePath)
	values := url.Values{}
	values.Set("_busy_timeout", "5000")
	values.Set("_journal_mode", "WAL")
	values.Set("_foreign_keys", "on")

	dsn := fmt.Sprintf("file:%s?%s", cfg.DatabasePath, values.Encode())
	logLevel := logger.Info
	if cfg.Production() {
		logLevel = logger.Warn
	}

	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	var preMigrationBackup BackupInfo
	if existingDatabase && migrationNeedsBackup(db) {
		preMigrationBackup, err = CreateMediaBackup(context.Background(), db, cfg.DatabasePath, cfg.BackupDir, cfg.BackupRetentionCount)
		if err != nil {
			return nil, fmt.Errorf("pre-migration backup failed: %w", err)
		}
	}

	if err := db.AutoMigrate(
		&model.Course{},
		&model.CourseUnit{},
		&model.Lesson{},
		&model.LessonRelation{},
		&model.LearningTurn{},
		&model.MasteryRecord{},
		&model.Misconception{},
		&model.AIEvaluationRun{},
		&model.CognitiveState{},
		&model.CognitiveEvidence{},
		&model.CognitiveStateEvent{},
		&model.AssessmentChallenge{},
		&model.ChallengeAttempt{},
		&model.MisconceptionEvent{},
		&model.MisconceptionPatternLink{},
		&model.ExplorationDirection{},
		&model.ExplorationQuestion{},
		&model.CurriculumBlueprint{},
		&model.CurriculumBlueprintUnit{},
		&model.CurriculumBlueprintLesson{},
		&model.CurriculumBlueprintRelation{},
		&model.CurriculumDraft{},
		&model.SystemMetadata{},
		&model.AIConfiguration{},
		&model.DomainInitializationDraft{},
		&model.User{},
		&model.Session{},
		&model.Project{},
		&model.ProjectTask{},
		// Schema 31: DailyFocus only creates the table. Historical focus rows
		// are never generated and projects/project_tasks are not touched.
		&model.DailyFocus{},
		&model.InboxItem{},
		&model.LightweightRecord{},
		&model.LifeEvent{},
		&model.LifeGoal{},
		&model.LifeGoalEntry{},
		&model.AssetSnapshot{},
		&model.GoalAssetReference{},
		&model.MonthlyReview{}, &model.MonthlyReviewFacts{},
		&model.LibraryImage{}, &model.LibraryCollection{}, &model.LibrarySection{}, &model.LibraryPage{},
		&model.ValueItem{}, &model.ValueItemEvent{},
		&model.FinanceLedger{}, &model.FinanceTransaction{}, &model.FinanceBatch{}, &model.FinanceChange{}, &model.FinanceSyncRecord{}, &model.FinanceSyncConfig{},
		&model.FinanceBudget{}, &model.FinanceMonthlyAdvice{},
		// Schema 32: per-user state documents for standalone library tools.
		&model.ToolState{},
		// Schema 33: scoped capture credentials (hashed, revocable, expiring).
		&model.APIToken{}, &model.MediaItem{},
		&model.ShelfBook{},
		// Schema 40: private life calendar (periods, intimacy counts, special dates).
		&model.PeriodCycle{}, &model.PeriodSetting{}, &model.IntimacyLog{}, &model.SpecialDate{},
		&model.SteamGame{}, &model.SteamAchievement{},
	); err != nil {
		if preMigrationBackup.Path != "" {
			return nil, fmt.Errorf("migrate database: %w (pre-migration backup: %s)", err, preMigrationBackup.Path)
		}
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	if err := migrateProjectKanban(db); err != nil {
		return nil, fmt.Errorf("migrate project kanban: %w", err)
	}
	// Idempotent: reconstruct only the known purchase fact, never invent lifecycle
	// transitions for older paused/sold/retired rows. Basic edits leave it intact.
	if err := db.Exec(`INSERT INTO value_item_events (item_id, sequence, type, occurred_on, amount_minor, note, created_at)
		SELECT id, 0, 'purchase', purchase_date, purchase_price_minor, '', created_at FROM value_items v
		WHERE NOT EXISTS (SELECT 1 FROM value_item_events e WHERE e.item_id = v.id AND e.sequence = 0)`).Error; err != nil {
		return nil, fmt.Errorf("backfill value purchases: %w", err)
	}
	if err := db.Exec(`INSERT INTO value_item_events (item_id, sequence, type, occurred_on, note, created_at)
		SELECT id, version, CASE status WHEN 'paused' THEN 'pause' ELSE status END,
		MAX(purchase_date, substr(updated_at,1,10)), '旧状态冻结基准；升级前未记录实际暂停日期。', updated_at FROM value_items v
		WHERE status IN ('paused','sold','retired') AND NOT EXISTS
		(SELECT 1 FROM value_item_events e WHERE e.item_id=v.id AND e.type IN ('pause','resume','sold','retired'))`).Error; err != nil {
		return nil, fmt.Errorf("anchor legacy value statuses: %w", err)
	}
	// Schema 14 permits one blueprint area to span multiple course units.
	// AutoMigrate does not remove the old implicit unique index on SQLite.
	if err := db.Exec("DROP INDEX IF EXISTS uni_course_units_blueprint_unit_id").Error; err != nil {
		return nil, fmt.Errorf("remove legacy blueprint unit uniqueness: %w", err)
	}
	if err := backfillCourseUnitBlueprintIDs(db); err != nil {
		return nil, fmt.Errorf("backfill stable course unit links: %w", err)
	}
	now := time.Now().UTC()
	metadata := model.SystemMetadata{ID: 1, SchemaVersion: model.CurrentSchemaVersion, LastMigratedAt: now, AppVersion: cfg.AppVersion}
	if err := db.Where("id = ?", 1).First(&metadata).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("read schema metadata: %w", err)
		}
		if err := db.Create(&metadata).Error; err != nil {
			return nil, fmt.Errorf("write schema metadata: %w", err)
		}
	} else if err := db.Model(&model.SystemMetadata{}).Where("id = ?", 1).Updates(map[string]interface{}{"schema_version": model.CurrentSchemaVersion, "last_migrated_at": now, "app_version": cfg.AppVersion, "updated_at": now}).Error; err != nil {
		return nil, fmt.Errorf("update schema metadata: %w", err)
	}

	return db, nil
}

// backfillCourseUnitBlueprintIDs derives only unambiguous legacy links from
// BlueprintLesson.AppliedLessonID -> Lesson.UnitID. Titles are deliberately
// not used: renamed or duplicate regions must never be merged by display text.
func backfillCourseUnitBlueprintIDs(db *gorm.DB) error {
	type association struct {
		CourseUnitID    uint
		BlueprintUnitID uint
	}
	var rows []association
	if err := db.Raw(`
		SELECT DISTINCT l.unit_id AS course_unit_id, cbl.blueprint_unit_id AS blueprint_unit_id
		FROM curriculum_blueprint_lessons cbl
		JOIN lessons l ON l.id = cbl.applied_lesson_id
		WHERE cbl.applied_lesson_id IS NOT NULL
	`).Scan(&rows).Error; err != nil {
		return err
	}
	byCourseUnit := map[uint]map[uint]struct{}{}
	byBlueprintUnit := map[uint]map[uint]struct{}{}
	for _, row := range rows {
		if byCourseUnit[row.CourseUnitID] == nil {
			byCourseUnit[row.CourseUnitID] = map[uint]struct{}{}
		}
		if byBlueprintUnit[row.BlueprintUnitID] == nil {
			byBlueprintUnit[row.BlueprintUnitID] = map[uint]struct{}{}
		}
		byCourseUnit[row.CourseUnitID][row.BlueprintUnitID] = struct{}{}
		byBlueprintUnit[row.BlueprintUnitID][row.CourseUnitID] = struct{}{}
	}
	for courseUnitID, blueprintIDs := range byCourseUnit {
		if len(blueprintIDs) != 1 {
			continue
		}
		for blueprintUnitID := range blueprintIDs {
			if len(byBlueprintUnit[blueprintUnitID]) != 1 {
				continue
			}
			if err := db.Model(&model.CourseUnit{}).
				Where("id = ? AND blueprint_unit_id IS NULL", courseUnitID).
				Update("blueprint_unit_id", blueprintUnitID).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func databaseFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}

func migrationNeedsBackup(db *gorm.DB) bool {
	var tableName string
	if err := db.Raw("SELECT name FROM sqlite_master WHERE type = 'table' AND name = ?", "system_metadata").Scan(&tableName).Error; err != nil || tableName == "" {
		return true
	}
	var metadata model.SystemMetadata
	if err := db.First(&metadata, 1).Error; err != nil {
		return true
	}
	return metadata.SchemaVersion < model.CurrentSchemaVersion
}
