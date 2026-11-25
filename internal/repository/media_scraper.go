package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"
	"learnos/internal/model"
)

var ErrMediaSyncConflict = errors.New("media source association conflicts or is missing")

type MediaSyncResult struct {
	Applied   int `json:"applied"`
	Unchanged int `json:"unchanged"`
}

func (r *MediaRepository) UpsertMediaScraper(ctx context.Context, items []model.MediaItem) (MediaSyncResult, error) {
	var result MediaSyncResult
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range items {
			var current model.MediaItem
			err := tx.Where("user_id = ? AND external_id = ? AND source IN ?", item.UserID, item.ExternalID, []string{"mediascraper", "jellyfin"}).First(&current).Error
			if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			if current.ID != 0 {
				if current.Source != item.Source || current.SourceID != item.SourceID || current.Type != item.Type ||
					current.SeriesExternalID != item.SeriesExternalID || current.SeasonExternalID != item.SeasonExternalID ||
					current.SeasonNumber != item.SeasonNumber || current.EpisodeNumber != item.EpisodeNumber {
					return ErrMediaSyncConflict
				}
				if current.SourceRevision >= item.SourceRevision {
					result.Unchanged++
					continue
				}
			}
			origin := func(id, kind string) *gorm.DB {
				return tx.Where("user_id = ? AND source = ? AND source_id = ? AND external_id = ? AND type = ?", item.UserID, item.Source, item.SourceID, id, kind)
			}
			if item.SeriesExternalID != "" {
				var series model.MediaItem
				if err := origin(item.SeriesExternalID, "series").First(&series).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return ErrMediaSyncConflict
					}
					return err
				}
			}
			if item.Type == "episode" {
				var season model.MediaItem
				if err := origin(item.SeasonExternalID, "season").First(&season).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return ErrMediaSyncConflict
					}
					return err
				}
				if season.SeriesExternalID != item.SeriesExternalID || season.SeasonNumber != item.SeasonNumber {
					return ErrMediaSyncConflict
				}
			}
			if item.Type == "season" || item.Type == "episode" {
				var same int64
				err := tx.Model(&model.MediaItem{}).Where("user_id = ? AND source = ? AND source_id = ? AND type = ? AND series_external_id = ? AND season_number = ? AND episode_number = ? AND id <> ?",
					item.UserID, item.Source, item.SourceID, item.Type, item.SeriesExternalID, item.SeasonNumber, item.EpisodeNumber, current.ID).Count(&same).Error
				if err != nil {
					return err
				}
				if same != 0 {
					return ErrMediaSyncConflict
				}
			}
			if item.LegacyMediaID != nil {
				if current.LegacyMediaID != nil && *current.LegacyMediaID != *item.LegacyMediaID {
					return ErrMediaSyncConflict
				}
				var legacy model.MediaItem
				err := tx.Where("user_id = ? AND id = ? AND source = ? AND type = ?", item.UserID, *item.LegacyMediaID, "jellyfin", item.Type).First(&legacy).Error
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrMediaSyncConflict
				}
				if err != nil {
					return err
				}
				if item.Type == "episode" && (item.SeasonNumber != legacy.SeasonNumber || item.EpisodeNumber != legacy.EpisodeNumber) {
					return ErrMediaSyncConflict
				}
				var linked int64
				if err := tx.Model(&model.MediaItem{}).Where("user_id = ? AND legacy_media_id = ? AND id <> ?", item.UserID, legacy.ID, current.ID).Count(&linked).Error; err != nil {
					return err
				}
				if linked != 0 {
					return ErrMediaSyncConflict
				}
			}
			if current.ID == 0 {
				if err := tx.Create(&item).Error; err != nil {
					return err
				}
			} else {
				if item.LegacyMediaID == nil {
					item.LegacyMediaID = current.LegacyMediaID
				}
				if err := tx.Model(&current).Select("title", "original_title", "description", "genres", "tags", "year", "cover_id", "backdrop_id", "premiere_date", "runtime_seconds", "provider_ids", "file_path", "subtitles", "source_revision", "unavailable", "legacy_media_id", "updated_at").Updates(&item).Error; err != nil {
					return err
				}
			}
			result.Applied++
		}
		return nil
	})
	return result, err
}
