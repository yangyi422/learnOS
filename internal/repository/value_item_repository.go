package repository

import (
	"context"
	"errors"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"learnos/internal/model"
)

var ErrValueItemConflict = errors.New("value item changed")

type ValueItemRepository struct{ db *gorm.DB }

func NewValueItemRepository(db *gorm.DB) *ValueItemRepository {
	return &ValueItemRepository{db.Session(&gorm.Session{Logger: logger.Discard})}
}
func (r *ValueItemRepository) List(ctx context.Context, user uint) ([]model.ValueItem, error) {
	rows := []model.ValueItem{}
	err := r.db.WithContext(ctx).Preload("Events", func(db *gorm.DB) *gorm.DB { return db.Order("occurred_on, id") }).Where("user_id = ?", user).Order("id DESC").Find(&rows).Error
	return rows, err
}
func (r *ValueItemRepository) Get(ctx context.Context, user, id uint) (model.ValueItem, error) {
	var row model.ValueItem
	err := r.db.WithContext(ctx).Preload("Events", func(db *gorm.DB) *gorm.DB { return db.Order("occurred_on, id") }).Where("user_id = ? AND id = ?", user, id).First(&row).Error
	return row, err
}
func (r *ValueItemRepository) Save(ctx context.Context, row model.ValueItem) (model.ValueItem, error) {
	if row.ID == 0 {
		row.Version = 1
		err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			if e := tx.Create(&row).Error; e != nil {
				return e
			}
			return tx.Create(&model.ValueItemEvent{ItemID: row.ID, Type: "purchase", OccurredOn: row.PurchaseDate, AmountMinor: &row.PurchasePriceMinor}).Error
		})
		if err != nil {
			return row, err
		}
		return r.Get(ctx, row.UserID, row.ID)
	}
	result := r.db.WithContext(ctx).Model(&model.ValueItem{}).Where("user_id = ? AND id = ? AND version = ?", row.UserID, row.ID, row.Version).Updates(map[string]interface{}{
		"name": row.Name, "category": row.Category, "purchase_price_minor": row.PurchasePriceMinor, "purchase_date": row.PurchaseDate, "icon": row.Icon, "note": row.Note, "expected_lifetime": row.ExpectedLifetime, "version": row.Version + 1,
	})
	if result.Error != nil {
		return row, result.Error
	}
	if result.RowsAffected != 1 {
		return row, ErrValueItemConflict
	}
	return r.Get(ctx, row.UserID, row.ID)
}
func (r *ValueItemRepository) Delete(ctx context.Context, user, id, version uint) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("user_id = ? AND id = ? AND version = ?", user, id, version).Delete(&model.ValueItem{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrValueItemConflict
		}
		return tx.Where("item_id = ?", id).Delete(&model.ValueItemEvent{}).Error
	})
}

func (r *ValueItemRepository) Transition(ctx context.Context, row model.ValueItem, status string, event model.ValueItemEvent) (model.ValueItem, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.ValueItem{}).Where("id = ? AND user_id = ? AND version = ? AND status = ?", row.ID, row.UserID, row.Version, row.Status).Updates(map[string]interface{}{"status": status, "version": row.Version + 1})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrValueItemConflict
		}
		for _, boundary := range row.Events {
			if boundary.ID == 0 && boundary.Type == "pause" {
				boundary.ItemID = row.ID
				boundary.Sequence = row.Version
				boundary.Note = "旧状态冻结基准；升级前未记录实际暂停日期。"
				if e := tx.Create(&boundary).Error; e != nil {
					return e
				}
			}
		}
		event.ItemID = row.ID
		event.Sequence = row.Version + 1
		return tx.Create(&event).Error
	})
	if err != nil {
		return row, err
	}
	return r.Get(ctx, row.UserID, row.ID)
}
