package service

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"learnos/internal/model"
	"learnos/internal/repository"
)

var ErrMediaSyncConflict = repository.ErrMediaSyncConflict
var mediaSourceID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,80}$`)
var mediaScraperID = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)
var mediaDrive = regexp.MustCompile(`^[A-Za-z]:/`)

// Windows paths are carried as data. The bridge performs its own mapping and file validation.
func validImportedMediaPath(value string) bool {
	if len(value) == 0 || len(value) > 2048 {
		return false
	}
	path := strings.ReplaceAll(value, "\\", "/")
	switch {
	case mediaDrive.MatchString(path):
		path = path[3:]
	case strings.HasPrefix(path, "//"):
		path = path[2:]
		if strings.Count(path, "/") < 2 {
			return false
		}
	default:
		return false
	}
	for _, part := range strings.Split(path, "/") {
		if part == "" || part == "." || part == ".." || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") ||
			strings.ContainsAny(part, "<>:\"|?*") || strings.ContainsFunc(part, func(r rune) bool { return r < 32 }) {
			return false
		}
	}
	return true
}

func (s *MediaService) UpsertMediaScraper(ctx context.Context, user uint, sourceID string, items []model.MediaItem) (repository.MediaSyncResult, error) {
	if !mediaSourceID.MatchString(sourceID) || len(items) == 0 || len(items) > 50 {
		return repository.MediaSyncResult{}, ErrMediaInput
	}
	seen := make(map[string]bool, len(items))
	order := map[string]int{"movie": 0, "series": 0, "season": 1, "episode": 2}
	for i := range items {
		item := &items[i]
		_, validType := order[item.Type]
		if !validType || !mediaScraperID.MatchString(item.ExternalID) || seen[item.ExternalID] || item.SourceRevision < 1 ||
			strings.TrimSpace(item.Title) == "" || len(item.Title) > 1024 || item.SeasonNumber < 0 || item.SeasonNumber > 999 ||
			item.EpisodeNumber < 0 || item.EpisodeNumber > 9999 || len(item.PremiereDate) > 32 || item.RuntimeSeconds < 0 ||
			len(item.ProviderIDs) > 32 || len(item.Subtitles) > 50 {
			return repository.MediaSyncResult{}, ErrMediaInput
		}
		seen[item.ExternalID] = true
		switch item.Type {
		case "movie", "series":
			validType = item.SeriesExternalID == "" && item.SeasonExternalID == "" && item.SeasonNumber == 0 && item.EpisodeNumber == 0
		case "season":
			validType = mediaScraperID.MatchString(item.SeriesExternalID) && item.SeasonExternalID == "" && item.EpisodeNumber == 0 && item.LegacyMediaID == nil
		case "episode":
			validType = mediaScraperID.MatchString(item.SeriesExternalID) && mediaScraperID.MatchString(item.SeasonExternalID)
		}
		playable := item.Type == "movie" || item.Type == "episode"
		if !validType || playable && !item.Unavailable && item.FilePath == "" ||
			!playable && (item.FilePath != "" || len(item.Subtitles) > 0) ||
			item.FilePath != "" && !validImportedMediaPath(item.FilePath) {
			return repository.MediaSyncResult{}, ErrMediaInput
		}
		for _, subtitle := range item.Subtitles {
			if !validImportedMediaPath(subtitle.Path) || len(subtitle.Language) > 32 || len(subtitle.Format) > 12 {
				return repository.MediaSyncResult{}, ErrMediaInput
			}
		}
		for key, value := range item.ProviderIDs {
			if !mediaSourceID.MatchString(key) || strings.TrimSpace(value) == "" || len(value) > 255 {
				return repository.MediaSyncResult{}, ErrMediaInput
			}
		}
		item.UserID, item.Source, item.SourceID = user, "mediascraper", sourceID
		item.Favorite, item.Notes, item.Rating = false, "", 0
	}
	slices.SortStableFunc(items, func(a, b model.MediaItem) int { return order[a.Type] - order[b.Type] })
	return s.repo.UpsertMediaScraper(ctx, items)
}
