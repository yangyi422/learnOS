package repository

import (
	"errors"
	"testing"

	"learnos/internal/model"
)

func TestMediaScraperRevisionAndLegacyLink(t *testing.T) {
	r := newMediaRepo(t)
	ctx := t.Context()
	legacy := model.MediaItem{UserID: 1, Source: "jellyfin", SourceID: "host", ExternalID: "legacy", Type: "movie", Title: "旧电影", Favorite: true, Rating: 4}
	if err := r.db.Create(&legacy).Error; err != nil {
		t.Fatal(err)
	}
	item := model.MediaItem{UserID: 1, Source: "mediascraper", SourceID: "fixture", ExternalID: "60000000-0000-4000-9000-000000000001", Type: "movie", Title: "电影", LegacyMediaID: &legacy.ID, SourceRevision: 1, FilePath: "Z:/电影/原名.mkv"}
	if result, err := r.UpsertMediaScraper(ctx, []model.MediaItem{item}); err != nil || result.Applied != 1 {
		t.Fatal(result, err)
	}
	var saved model.MediaItem
	if err := r.db.Where("source = ?", item.Source).First(&saved).Error; err != nil {
		t.Fatal(err)
	}
	if err := r.db.Model(&saved).Updates(map[string]any{"favorite": true, "notes": "私有笔记", "rating": 5}).Error; err != nil {
		t.Fatal(err)
	}

	previous := item
	item.SourceRevision, item.FilePath, item.LegacyMediaID = 2, "Z:/电影/新名.mkv", nil
	if result, err := r.UpsertMediaScraper(ctx, []model.MediaItem{item}); err != nil || result.Applied != 1 {
		t.Fatal(result, err)
	}
	if result, err := r.UpsertMediaScraper(ctx, []model.MediaItem{previous}); err != nil || result.Unchanged != 1 {
		t.Fatal(result, err)
	}
	if err := r.db.First(&saved, saved.ID).Error; err != nil {
		t.Fatal(err)
	}
	if saved.FilePath != item.FilePath || saved.SourceRevision != 2 || !saved.Favorite || saved.Notes != "私有笔记" || saved.Rating != 5 ||
		saved.LegacyMediaID == nil || *saved.LegacyMediaID != legacy.ID {
		t.Fatal(saved)
	}
	if err := r.db.First(&legacy, legacy.ID).Error; err != nil || !legacy.Favorite || legacy.Title != "旧电影" || legacy.Rating != 4 {
		t.Fatal(legacy, err)
	}
	previous.ExternalID = "60000000-0000-4000-9000-000000000002"
	if _, err := r.UpsertMediaScraper(ctx, []model.MediaItem{previous}); !errors.Is(err, ErrMediaSyncConflict) {
		t.Fatal(err)
	}

	item.SourceRevision, item.Unavailable, item.FilePath = 3, true, ""
	if _, err := r.UpsertMediaScraper(ctx, []model.MediaItem{item}); err != nil {
		t.Fatal(err)
	}
	if err := r.db.First(&saved, saved.ID).Error; err != nil || !saved.Unavailable || saved.FilePath != "" {
		t.Fatal(saved, err)
	}
}

func TestMediaScraperSeriesHierarchy(t *testing.T) {
	r := newMediaRepo(t)
	ctx := t.Context()
	base := model.MediaItem{UserID: 1, Source: "mediascraper", SourceID: "fixture", SourceRevision: 1}
	series := base
	series.Type, series.ExternalID, series.Title = "series", "10000000-0000-4000-9000-000000000001", "样本剧"
	season := base
	season.Type, season.ExternalID, season.Title, season.SeriesExternalID = "season", "10000000-0000-4000-9000-000000000002", "特别篇", series.ExternalID
	episode := base
	episode.Type, episode.ExternalID, episode.Title, episode.SeriesExternalID, episode.SeasonExternalID = "episode", "10000000-0000-4000-9000-000000000003", "特别篇第一集", series.ExternalID, season.ExternalID
	episode.EpisodeNumber, episode.FilePath = 1, "Z:/剧/样本.mkv"
	if _, err := r.UpsertMediaScraper(ctx, []model.MediaItem{episode}); !errors.Is(err, ErrMediaSyncConflict) {
		t.Fatal(err)
	}
	if result, err := r.UpsertMediaScraper(ctx, []model.MediaItem{series, season, episode}); err != nil || result.Applied != 3 {
		t.Fatal(result, err)
	}
	got, err := r.Series(ctx, 1, series.ExternalID)
	if err != nil {
		t.Fatal(err)
	}
	seasons, err := r.Seasons(ctx, 1, got, false)
	if err != nil || len(seasons) != 1 || seasons[0].Episodes != 1 || seasons[0].Metadata.Title != season.Title {
		t.Fatal(seasons, err)
	}
	episodes, err := r.Episodes(ctx, 1, got, 0, false)
	if err != nil || len(episodes) != 1 || episodes[0].FilePath != episode.FilePath {
		t.Fatal(episodes, err)
	}
}
