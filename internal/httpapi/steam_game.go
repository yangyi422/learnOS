package httpapi

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"learnos/internal/repository"
	"learnos/internal/service"
)

func (h *Handler) SetSteamGames(games *service.SteamGameService) { h.steamGames = games }

func (h *Handler) listSteamGames(c *gin.Context) {
	user, ok := projectUserID(c)
	if !ok {
		return
	}
	games, err := h.steamGames.List(c.Request.Context(), user)
	if err != nil {
		steamGameError(c, err)
		return
	}
	config, err := h.steamGames.Configuration()
	if err != nil {
		steamGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{
		"configured": config.Configured, "configuration_source": config.Source, "games": games,
	}})
}

func (h *Handler) configureSteamGames(c *gin.Context) {
	if _, ok := projectUserID(c); !ok || !steamConfigurationRequest(c) {
		return
	}
	var input struct {
		SteamID string `json:"steam_id64"`
		APIKey  string `json:"api_key"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&input) != nil {
		steamGameError(c, service.ErrInvalidSteamCredentials)
		return
	}
	config, err := h.steamGames.Configure(input.SteamID, input.APIKey)
	if err != nil {
		steamGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": config})
}

func (h *Handler) clearSteamConfiguration(c *gin.Context) {
	if _, ok := projectUserID(c); !ok || !steamConfigurationRequest(c) {
		return
	}
	config, err := h.steamGames.ClearConfiguration()
	if err != nil {
		steamGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": config})
}

func steamConfigurationRequest(c *gin.Context) bool {
	c.Header("Cache-Control", "no-store")
	// Browsers include Origin on these state-changing requests. HTTPS is required
	// away from the loopback address, including when a reverse proxy terminates TLS.
	origin := c.GetHeader("Origin")
	u, err := url.Parse(origin)
	if c.GetHeader("Sec-Fetch-Site") == "cross-site" || (origin != "" &&
		(err != nil || !strings.EqualFold(u.Host, c.Request.Host) ||
			(u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1"))))) {
		c.JSON(http.StatusForbidden, gin.H{"error": gin.H{
			"code": "STEAM_CONFIGURATION_ORIGIN", "message": "请通过本机地址或 HTTPS 打开 LearnOS 后配置 Steam。", "retryable": false,
		}})
		return false
	}
	return true
}

func (h *Handler) searchSteamGames(c *gin.Context) {
	if _, ok := projectUserID(c); !ok {
		return
	}
	var input struct {
		Query string `json:"query"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&input) != nil {
		steamGameError(c, service.ErrSteamSearchInput)
		return
	}
	matches, err := h.steamGames.Search(c.Request.Context(), input.Query)
	if err != nil {
		steamGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": matches})
}

func (h *Handler) addSteamGame(c *gin.Context) {
	user, ok := projectUserID(c)
	if !ok {
		return
	}
	var input struct {
		Game string `json:"game"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&input) != nil {
		steamGameError(c, service.ErrSteamGameInput)
		return
	}
	game, err := h.steamGames.Add(c.Request.Context(), user, input.Game)
	writeSteamGame(c, game, err)
}

func (h *Handler) getSteamGame(c *gin.Context) {
	user, appID, ok := steamGameTarget(c)
	if !ok {
		return
	}
	game, err := h.steamGames.Detail(c.Request.Context(), user, appID)
	writeSteamGame(c, game, err)
}

func (h *Handler) syncSteamGame(c *gin.Context) {
	user, appID, ok := steamGameTarget(c)
	if !ok {
		return
	}
	game, err := h.steamGames.Sync(c.Request.Context(), user, appID)
	writeSteamGame(c, game, err)
}

func (h *Handler) pinSteamAchievement(c *gin.Context) {
	user, appID, ok := steamGameTarget(c)
	if !ok {
		return
	}
	var input struct {
		Key    string `json:"key"`
		Pinned *bool  `json:"pinned"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&input) != nil || input.Pinned == nil {
		steamGameError(c, service.ErrSteamGameInput)
		return
	}
	if err := h.steamGames.Pin(c.Request.Context(), user, appID, input.Key, *input.Pinned); err != nil {
		steamGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"pinned": *input.Pinned}})
}

func (h *Handler) updateSteamGame(c *gin.Context) {
	user, appID, ok := steamGameTarget(c)
	if !ok {
		return
	}
	var input struct {
		CustomTitle    string `json:"custom_title"`
		CustomCoverURL string `json:"custom_cover_url"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 4096)
	if c.ShouldBindJSON(&input) != nil {
		steamGameError(c, service.ErrSteamMetadataInput)
		return
	}
	game, err := h.steamGames.UpdateMetadata(c.Request.Context(), user, appID, input.CustomTitle, input.CustomCoverURL)
	if err != nil {
		steamGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": game})
}

func (h *Handler) updateSteamGameReview(c *gin.Context) {
	user, appID, ok := steamGameTarget(c)
	if !ok {
		return
	}
	var input struct {
		Rating *int   `json:"rating"`
		Notes  string `json:"notes"`
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 65536)
	if c.ShouldBindJSON(&input) != nil {
		steamGameError(c, service.ErrSteamReviewInput)
		return
	}
	game, err := h.steamGames.UpdateReview(c.Request.Context(), user, appID, input.Rating, input.Notes)
	if err != nil {
		steamGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": game})
}

func (h *Handler) deleteSteamGame(c *gin.Context) {
	user, appID, ok := steamGameTarget(c)
	if !ok {
		return
	}
	if err := h.steamGames.Delete(c.Request.Context(), user, appID); err != nil {
		steamGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"deleted": true}})
}

func steamGameTarget(c *gin.Context) (uint, uint32, bool) {
	user, ok := projectUserID(c)
	if !ok {
		return 0, 0, false
	}
	id, err := strconv.ParseUint(c.Param("appID"), 10, 32)
	if err != nil || id == 0 {
		steamGameError(c, service.ErrSteamGameInput)
		return 0, 0, false
	}
	return user, uint32(id), true
}

func writeSteamGame(c *gin.Context, game service.SteamGameDetail, err error) {
	if err != nil {
		steamGameError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": game})
}

func steamGameError(c *gin.Context, err error) {
	status, code, message, retryable := http.StatusInternalServerError, "STEAM_STORAGE_ERROR", "游戏成就读取或保存失败，请重试。", true
	switch {
	case errors.Is(err, service.ErrSteamGameInput):
		status, code, message, retryable = http.StatusBadRequest, "STEAM_INVALID_INPUT", "请输入 Steam 商店游戏链接或数字 AppID。", false
	case errors.Is(err, service.ErrSteamMetadataInput):
		status, code, message, retryable = http.StatusBadRequest, "STEAM_INVALID_METADATA", "请输入 255 字以内的名称，以及有效的 http/https 封面链接（留空恢复默认）。", false
	case errors.Is(err, service.ErrSteamReviewInput):
		status, code, message, retryable = http.StatusBadRequest, "STEAM_INVALID_REVIEW", "个人评分需为 1–10 的整数（或留空），随笔不超过 10000 字。", false
	case errors.Is(err, repository.ErrSteamGameNotFound):
		status, code, message, retryable = http.StatusNotFound, "STEAM_NOT_FOUND", "找不到这款游戏或成就。", false
	case errors.Is(err, service.ErrSteamNotConfigured):
		status, code, message, retryable = http.StatusServiceUnavailable, "STEAM_NOT_CONFIGURED", "请先配置 Steam Web API Key 和 SteamID64。", false
	case errors.Is(err, service.ErrInvalidSteamCredentials):
		status, code, message, retryable = http.StatusBadRequest, "STEAM_INVALID_CREDENTIALS", "请输入 17 位 SteamID64 和有效格式的 Steam Web API Key。", false
	case errors.Is(err, service.ErrSteamEnvConfigured):
		status, code, message, retryable = http.StatusConflict, "STEAM_ENV_CONFIGURED", "Steam 当前由后端环境变量配置，请从服务端修改。", false
	case errors.Is(err, service.ErrSteamSearchInput):
		status, code, message, retryable = http.StatusBadRequest, "STEAM_INVALID_SEARCH", "请输入 120 个字符以内的游戏名称。", false
	case errors.Is(err, service.ErrSteamSearchUnavailable):
		status, code, message = http.StatusBadGateway, "STEAM_SEARCH_UNAVAILABLE", "Steam 商店搜索暂时不可用，可稍后重试或使用 AppID 添加。"
	case errors.Is(err, service.ErrSteamSyncBusy):
		status, code, message = http.StatusConflict, "STEAM_SYNC_BUSY", "Steam 正在同步或更新配置，请稍后重试。"
	case errors.Is(err, service.ErrSteamKey):
		status, code, message, retryable = http.StatusBadGateway, "STEAM_KEY_REJECTED", "Steam 拒绝了请求，请检查后端的 API Key。", false
	case errors.Is(err, service.ErrSteamSchema):
		status, code, message, retryable = http.StatusBadGateway, "STEAM_SCHEMA_UNAVAILABLE", "Steam 未返回游戏资料，请确认链接或 AppID。", false
	case errors.Is(err, service.ErrSteamProgress):
		status, code, message = http.StatusBadGateway, "STEAM_PROGRESS_UNAVAILABLE", "Steam 未返回解锁进度，请检查 SteamID64、游戏详情的隐私设置，以及游戏是否已在该账号上游玩。"
	case errors.Is(err, service.ErrSteamRateLimited):
		status, code, message = http.StatusTooManyRequests, "STEAM_RATE_LIMITED", "Steam 暂时限制了请求频率，请稍后再同步。"
	case errors.Is(err, service.ErrSteamTimeout):
		status, code, message = http.StatusGatewayTimeout, "STEAM_TIMEOUT", "连接 Steam 超时，请稍后再同步。"
	case errors.Is(err, service.ErrSteamRemote):
		status, code, message = http.StatusBadGateway, "STEAM_REMOTE_ERROR", "Steam 暂时无法读取，请稍后重试。"
	}
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "retryable": retryable}})
}
