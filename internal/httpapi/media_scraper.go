package httpapi

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"learnos/internal/model"
	"learnos/internal/service"
)

func (h *Handler) mediaScraperUpsert(c *gin.Context) {
	user, ok := projectUserID(c)
	if !ok {
		return
	}
	var input struct {
		SourceID string `json:"source_id"`
		Items    []struct {
			ID             string                    `json:"id"`
			Revision       int64                     `json:"revision"`
			Type           string                    `json:"type"`
			Title          string                    `json:"title"`
			OriginalTitle  string                    `json:"original_title"`
			Description    string                    `json:"description"`
			Year           int                       `json:"year"`
			Genres         []string                  `json:"genres"`
			Tags           []string                  `json:"tags"`
			CoverID        string                    `json:"poster_id"`
			BackdropID     string                    `json:"backdrop_id"`
			FilePath       string                    `json:"file_path"`
			Subtitles      []model.MediaFileSubtitle `json:"subtitles"`
			ProviderIDs    map[string]string         `json:"provider_ids"`
			SeriesID       string                    `json:"series_id"`
			SeasonID       string                    `json:"season_id"`
			SeasonNumber   int                       `json:"season_number"`
			EpisodeNumber  int                       `json:"episode_number"`
			PremiereDate   string                    `json:"premiere_date"`
			RuntimeSeconds int                       `json:"runtime_seconds"`
			Unavailable    bool                      `json:"unavailable"`
			LegacyMediaID  *uint                     `json:"legacy_media_id"`
		} `json:"items"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
	if c.ShouldBindJSON(&input) != nil || len(input.Items) < 1 || len(input.Items) > 50 {
		mediaError(c, 400, "媒体数据无效")
		return
	}
	ctx := c.Request.Context()
	checkedImages := map[string]bool{}
	items := make([]model.MediaItem, 0, len(input.Items))
	for _, item := range input.Items {
		for _, id := range []string{item.CoverID, item.BackdropID} {
			if id == "" || checkedImages[id] {
				continue
			}
			if h.images == nil {
				mediaError(c, 400, "图片不可用")
				return
			}
			if _, err := h.images.Metadata(ctx, user, id); err != nil {
				mediaError(c, 400, "图片不可用")
				return
			}
			checkedImages[id] = true
		}
		items = append(items, model.MediaItem{ExternalID: item.ID, SourceRevision: item.Revision, Type: item.Type, Title: item.Title,
			OriginalTitle: item.OriginalTitle, Description: item.Description, Year: item.Year, Genres: item.Genres, Tags: item.Tags,
			CoverID: item.CoverID, BackdropID: item.BackdropID, FilePath: item.FilePath, Subtitles: item.Subtitles, ProviderIDs: item.ProviderIDs,
			SeriesExternalID: item.SeriesID, SeasonExternalID: item.SeasonID, SeasonNumber: item.SeasonNumber, EpisodeNumber: item.EpisodeNumber,
			PremiereDate: item.PremiereDate, RuntimeSeconds: item.RuntimeSeconds, Unavailable: item.Unavailable, LegacyMediaID: item.LegacyMediaID})
	}
	result, err := h.media.UpsertMediaScraper(ctx, user, input.SourceID, items)
	switch {
	case errors.Is(err, service.ErrMediaInput):
		mediaError(c, 400, "媒体数据无效")
	case errors.Is(err, service.ErrMediaSyncConflict):
		mediaError(c, 409, "媒体 ID、父级关系或 Jellyfin 关联冲突")
	case err != nil:
		mediaError(c, 500, "媒体保存失败")
	default:
		c.JSON(200, gin.H{"data": result})
	}
}
