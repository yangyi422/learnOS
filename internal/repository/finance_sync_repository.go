package repository

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"learnos/internal/model"
	"strings"
	"sync"
	"time"
)

func protectedFinanceTransaction(a model.FinanceTransaction) bool {
	return strings.HasPrefix(a.ExternalID, "manual_") || strings.HasPrefix(a.ExternalID, "sync_")
}

func (r *FinanceRepository) SyncConfig(ctx context.Context, user uint) (model.FinanceSyncConfig, error) {
	var c model.FinanceSyncConfig
	err := r.db.WithContext(ctx).Where("user_id = ?", user).Limit(1).Find(&c).Error
	return c, err
}

func (r *FinanceRepository) SaveSyncConfig(ctx context.Context, c model.FinanceSyncConfig) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "user_id"}}, DoUpdates: clause.AssignmentColumns([]string{"default_ledger_name", "rules_text", "updated_at"})}).Create(&c).Error
}

type FinanceCategoryPair struct {
	Category    string `json:"category"`
	Subcategory string `json:"subcategory"`
}

func (r *FinanceRepository) SyncTarget(ctx context.Context, user uint, name string) (model.FinanceLedger, []FinanceCategoryPair, error) {
	var l model.FinanceLedger
	categories := []FinanceCategoryPair{}
	q := r.db.WithContext(ctx).Where("user_id = ?", user)
	if name != "" {
		q = q.Where("name = ?", name)
	}
	if err := q.Order("updated_at DESC,id DESC").Limit(1).Find(&l).Error; err != nil || l.ID == 0 {
		return l, categories, err
	}
	err := r.db.WithContext(ctx).Model(&model.FinanceTransaction{}).Where("ledger_id = ? AND category <> ''", l.ID).Distinct("category", "subcategory").Order("category, subcategory").Find(&categories).Error
	return l, categories, err
}

func (r *FinanceRepository) SyncDuplicate(ctx context.Context, a model.FinanceSyncRecord) (model.FinanceSyncRecord, error) {
	q := r.db.WithContext(ctx).Where("user_id = ?", a.UserID)
	if a.IdempotencyKey != "" {
		q = q.Where("idempotency_key = ?", a.IdempotencyKey)
	} else {
		q = q.Where("source_hash = ? AND created_at >= ?", a.SourceHash, time.Now().Add(-5*time.Minute))
	}
	var prior model.FinanceSyncRecord
	err := q.Order("id DESC").Limit(1).Find(&prior).Error
	return prior, err
}

func (r *FinanceRepository) SyncRecords(ctx context.Context, user uint, status string, page, size int) (items []model.FinanceSyncRecord, total, pending int64, err error) {
	items = []model.FinanceSyncRecord{}
	q := r.db.WithContext(ctx).Model(&model.FinanceSyncRecord{}).Where("user_id = ?", user).Session(&gorm.Session{})
	if err = q.Where("status = ?", model.FinanceSyncNeedsReview).Count(&pending).Error; err != nil {
		return
	}
	if status != "all" {
		q = q.Where("status = ?", status)
	}
	if err = q.Count(&total).Error; err != nil {
		return
	}
	err = q.Order("id DESC").Offset((page - 1) * size).Limit(size).Find(&items).Error
	return
}

func writeSyncTransaction(tx *gorm.DB, a *model.FinanceSyncRecord, row *model.FinanceTransaction) error {
	l := model.FinanceLedger{UserID: a.UserID, Name: a.LedgerName}
	if err := tx.Where("user_id = ? AND name = ?", a.UserID, a.LedgerName).FirstOrCreate(&l).Error; err != nil {
		return err
	}
	row.LedgerID = l.ID
	if err := tx.Create(row).Error; err != nil {
		return err
	}
	a.LedgerID, a.TransactionID, a.ExternalID = l.ID, &row.ID, row.ExternalID
	return bump(tx, l)
}

// Serialize check-and-write on the single local SQLite instance, never AI calls.
var syncWriteMu sync.Mutex

func (r *FinanceRepository) SaveSync(ctx context.Context, a model.FinanceSyncRecord, row *model.FinanceTransaction) (model.FinanceSyncRecord, bool, error) {
	syncWriteMu.Lock()
	defer syncWriteMu.Unlock()
	duplicate := false
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		prior, err := (&FinanceRepository{db: tx}).SyncDuplicate(ctx, a)
		if err != nil {
			return err
		}
		if prior.ID != 0 {
			a = prior
			duplicate = true
			return nil
		}
		if row != nil {
			if err = writeSyncTransaction(tx, &a, row); err != nil {
				return err
			}
		}
		return tx.Create(&a).Error
	})
	return a, duplicate, err
}

func (r *FinanceRepository) SyncRecordByID(ctx context.Context, user, id uint) (model.FinanceSyncRecord, error) {
	var record model.FinanceSyncRecord
	err := r.db.WithContext(ctx).Where("user_id = ? AND id = ?", user, id).First(&record).Error
	return record, err
}

func (r *FinanceRepository) ReviewSync(ctx context.Context, user, id uint, name string, row *model.FinanceTransaction) (model.FinanceSyncRecord, error) {
	syncWriteMu.Lock()
	defer syncWriteMu.Unlock()
	var a model.FinanceSyncRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		a, err = (&FinanceRepository{db: tx}).SyncRecordByID(ctx, user, id)
		if err != nil {
			return err
		}
		if a.TransactionID != nil && row != nil {
			return nil
		}
		if a.Status != model.FinanceSyncNeedsReview || a.TransactionID != nil {
			return ErrFinanceConflict
		}
		if row == nil {
			a.Status = model.FinanceSyncIgnored
		} else {
			a.Status = model.FinanceSyncConfirmed
			if name != "" {
				a.LedgerName = name
			}
			if err := writeSyncTransaction(tx, &a, row); err != nil {
				return err
			}
		}
		return tx.Save(&a).Error
	})
	return a, err
}
