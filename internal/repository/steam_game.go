package repository

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"learnos/internal/model"
)

var ErrSteamGameNotFound = errors.New("tracked game or achievement not found")

type SteamGameRepository struct{ db *gorm.DB }

func NewSteamGameRepository(db *gorm.DB) *SteamGameRepository {
	return &SteamGameRepository{db.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Silent)})}
}

func (r *SteamGameRepository) List(ctx context.Context, user uint) ([]model.SteamGame, error) {
	games := []model.SteamGame{}
	err := r.db.WithContext(ctx).Where("user_id = ?", user).Order("synced_at DESC, app_id").Find(&games).Error
	return games, err
}

func (r *SteamGameRepository) Game(ctx context.Context, user uint, appID uint32) (model.SteamGame, error) {
	return findSteamGame(r.db.WithContext(ctx), user, appID)
}

func findSteamGame(db *gorm.DB, user uint, appID uint32) (model.SteamGame, error) {
	var game model.SteamGame
	err := db.Where("user_id = ? AND app_id = ?", user, appID).Take(&game).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		err = ErrSteamGameNotFound
	}
	return game, err
}

func (r *SteamGameRepository) Detail(ctx context.Context, user uint, appID uint32) (model.SteamGame, []model.SteamAchievement, error) {
	var game model.SteamGame
	achievements := []model.SteamAchievement{}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		game, err = findSteamGame(tx, user, appID)
		if err != nil {
			return err
		}
		return tx.Where("game_id = ?", game.ID).Order("position").Find(&achievements).Error
	})
	return game, achievements, err
}

func (r *SteamGameRepository) Save(ctx context.Context, game *model.SteamGame, achievements []model.SteamAchievement) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Take the write lock before reading pins so a concurrent change cannot be lost.
		// Preserve user-supplied custom_title and custom_cover_url across syncs.
		err := tx.Clauses(
			clause.OnConflict{
				Columns: []clause.Column{{Name: "user_id"}, {Name: "app_id"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"title", "cover_url", "header_url", "achievement_count", "unlocked_count", "synced_at",
				}),
			},
			clause.Returning{Columns: []clause.Column{
				{Name: "id"}, {Name: "custom_title"}, {Name: "custom_cover_url"},
				{Name: "rating"}, {Name: "notes"}, {Name: "notes_updated_at"},
			}},
		).Create(game).Error
		if err != nil {
			return err
		}
		var pins []string
		if err := tx.Model(&model.SteamAchievement{}).Where("game_id = ? AND pinned = ?", game.ID, true).Pluck("key", &pins).Error; err != nil {
			return err
		}
		pinned := make(map[string]bool, len(pins))
		for _, key := range pins {
			pinned[key] = true
		}
		if err := tx.Where("game_id = ?", game.ID).Delete(&model.SteamAchievement{}).Error; err != nil {
			return err
		}
		if len(achievements) == 0 {
			return nil
		}
		for i := range achievements {
			achievements[i].GameID = game.ID
			achievements[i].Pinned = pinned[achievements[i].Key]
		}
		return tx.CreateInBatches(&achievements, 100).Error
	})
}

func (r *SteamGameRepository) UpdateMetadata(ctx context.Context, user uint, appID uint32, customTitle, customCoverURL string) (model.SteamGame, error) {
	var game model.SteamGame
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.SteamGame{}).
			Where("user_id = ? AND app_id = ?", user, appID).
			Updates(map[string]any{
				"custom_title":     customTitle,
				"custom_cover_url": customCoverURL,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrSteamGameNotFound
		}
		var err error
		game, err = findSteamGame(tx, user, appID)
		return err
	})
	return game, err
}

func (r *SteamGameRepository) UpdateReview(ctx context.Context, user uint, appID uint32, rating *int, notes string, updatedAt *time.Time) (model.SteamGame, error) {
	var game model.SteamGame
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&model.SteamGame{}).
			Where("user_id = ? AND app_id = ?", user, appID).
			Updates(map[string]any{
				"rating":           rating,
				"notes":            notes,
				"notes_updated_at": updatedAt,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrSteamGameNotFound
		}
		var err error
		game, err = findSteamGame(tx, user, appID)
		return err
	})
	return game, err
}

func (r *SteamGameRepository) Delete(ctx context.Context, user uint, appID uint32) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		game, err := findSteamGame(tx, user, appID)
		if err != nil {
			return err
		}
		if err := tx.Where("game_id = ?", game.ID).Delete(&model.SteamAchievement{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", game.ID).Delete(&model.SteamGame{}).Error
	})
}

func (r *SteamGameRepository) Pin(ctx context.Context, user uint, appID uint32, key string, pinned bool) error {
	game := r.db.Model(&model.SteamGame{}).Select("id").Where("user_id = ? AND app_id = ?", user, appID)
	result := r.db.WithContext(ctx).Model(&model.SteamAchievement{}).
		Where("game_id = (?) AND key = ?", game, key).Update("pinned", pinned)
	if result.Error == nil && result.RowsAffected == 0 {
		return ErrSteamGameNotFound
	}
	return result.Error
}
