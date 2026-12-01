package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"learnos/internal/model"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var ErrShelfDuplicate = errors.New("shelf book already exists")
var ErrShelfQuota = errors.New("shelf storage quota reached")
var ErrShelfConflict = errors.New("shelf book version conflict")

type ShelfRepository struct{ db *gorm.DB }

func NewShelfRepository(db *gorm.DB) *ShelfRepository {
	return &ShelfRepository{db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})}
}

func (r *ShelfRepository) books(ctx context.Context, user uint, trash bool) *gorm.DB {
	db := r.db.WithContext(ctx).Model(&model.ShelfBook{}).Where("user_id = ?", user)
	if trash {
		return db.Where("deleted_at IS NOT NULL")
	}
	return db.Where("deleted_at IS NULL")
}

func (r *ShelfRepository) Create(ctx context.Context, row *model.ShelfBook, quota int64) error {
	// The conditional INSERT checks the quota and writes the file in one SQLite
	// statement, so simultaneous uploads cannot both claim the same space.
	result := r.db.WithContext(ctx).Raw(`INSERT INTO shelf_books
		(user_id, sha256, title, authors, publisher, description, reading_status, format,
		 original_name, size, content, cover_mime, cover, version, created_at, updated_at)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
		WHERE (SELECT COALESCE(SUM(size + COALESCE(length(cover), 0)), 0) FROM shelf_books) <= ?
		ON CONFLICT(user_id, sha256) DO NOTHING
		RETURNING id`, row.UserID, row.SHA256, row.Title, row.Authors, row.Publisher, row.Description,
		row.ReadingStatus, row.Format, row.OriginalName, row.Size, row.Content, row.CoverMIME, row.Cover,
		row.Version, row.CreatedAt, row.UpdatedAt, quota-row.Size-int64(len(row.Cover))).Scan(&row.ID)
	if result.Error != nil || result.RowsAffected == 1 {
		return result.Error
	}
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.ShelfBook{}).Where("user_id = ? AND sha256 = ?", row.UserID, row.SHA256).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return ErrShelfDuplicate
	}
	return ErrShelfQuota
}

type ShelfListQuery struct {
	Trash                  bool
	Search, Status, Format string
	Order                  string
	Page, PageSize         int
}

func (r *ShelfRepository) List(ctx context.Context, user uint, opts ShelfListQuery) ([]model.ShelfBook, int64, error) {
	query := r.books(ctx, user, opts.Trash)
	if opts.Search != "" {
		needle := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(opts.Search) + "%"
		query = query.Where(`(title LIKE ? ESCAPE '\' OR authors LIKE ? ESCAPE '\')`, needle, needle)
	}
	if opts.Status != "" {
		query = query.Where("reading_status = ?", opts.Status)
	}
	if opts.Format != "" {
		query = query.Where("format = ?", opts.Format)
	}
	var total int64
	rows := []model.ShelfBook{}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	order := "updated_at DESC, id DESC"
	switch opts.Order {
	case "title":
		order = "title COLLATE NOCASE ASC, id ASC"
	case "recent":
		order = "created_at DESC, id DESC"
	}
	err := query.Omit("Content", "Cover").Order(order).Offset((opts.Page - 1) * opts.PageSize).Limit(opts.PageSize).Find(&rows).Error
	return rows, total, err
}

func (r *ShelfRepository) File(ctx context.Context, user, id uint) (model.ShelfBook, error) {
	var row model.ShelfBook
	err := r.books(ctx, user, false).Select("original_name", "format", "content", "created_at").First(&row, id).Error
	return row, err
}

func (r *ShelfRepository) Cover(ctx context.Context, user, id uint) (model.ShelfBook, error) {
	var row model.ShelfBook
	err := r.books(ctx, user, false).Select("cover_mime", "cover", "created_at").Where("cover_mime <> ''").First(&row, id).Error
	return row, err
}

func (r *ShelfRepository) Update(ctx context.Context, user, id, version uint, trash bool, changes map[string]any) error {
	return r.modify(ctx, user, id, version, trash, func(query *gorm.DB) *gorm.DB {
		changes["version"] = gorm.Expr("version + 1")
		changes["updated_at"] = time.Now().UTC()
		return query.Updates(changes)
	})
}

func (r *ShelfRepository) Purge(ctx context.Context, user, id, version uint) error {
	return r.modify(ctx, user, id, version, true, func(query *gorm.DB) *gorm.DB {
		return query.Delete(&model.ShelfBook{})
	})
}

func (r *ShelfRepository) modify(ctx context.Context, user, id, version uint, trash bool, change func(*gorm.DB) *gorm.DB) error {
	result := change(r.books(ctx, user, trash).Where("id = ? AND version = ?", id, version))
	if result.Error != nil || result.RowsAffected == 1 {
		return result.Error
	}
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.ShelfBook{}).Where("user_id = ? AND id = ?", user, id).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return gorm.ErrRecordNotFound
	}
	return ErrShelfConflict
}
