package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"learnos/internal/model"
	"learnos/internal/repository"
)

var (
	ErrSteamGameInput     = errors.New("invalid Steam game input")
	ErrSteamNotConfigured = errors.New("Steam credentials not configured")
	ErrSteamSyncBusy      = errors.New("Steam sync already in progress")
	ErrSteamRemote        = errors.New("Steam service unavailable")
	ErrSteamKey           = errors.New("Steam rejected the API key")
	ErrSteamSchema        = errors.New("Steam game schema unavailable")
	ErrSteamProgress      = errors.New("Steam player progress unavailable")
)

type SteamGameDetail struct {
	model.SteamGame
	Achievements []model.SteamAchievement `json:"achievements"`
}

type SteamGameService struct {
	repo        *repository.SteamGameRepository
	credentials *repository.SteamCredentialsRepository
	client      *http.Client
	environment repository.SteamCredentials
	writing     chan struct{}
}

func NewSteamGameService(repo *repository.SteamGameRepository, credentials *repository.SteamCredentialsRepository, key, steamID string) *SteamGameService {
	return &SteamGameService{
		repo: repo, credentials: credentials,
		client: &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		environment: repository.SteamCredentials{APIKey: key, SteamID: steamID},
		writing:     make(chan struct{}, 1),
	}
}

func (s *SteamGameService) beginSteamWrite() bool {
	select {
	case s.writing <- struct{}{}:
		return true
	default:
		return false
	}
}

func (s *SteamGameService) endSteamWrite() { <-s.writing }

func (s *SteamGameService) List(ctx context.Context, user uint) ([]model.SteamGame, error) {
	return s.repo.List(ctx, user)
}

func (s *SteamGameService) Detail(ctx context.Context, user uint, appID uint32) (SteamGameDetail, error) {
	game, achievements, err := s.repo.Detail(ctx, user, appID)
	return SteamGameDetail{SteamGame: game, Achievements: achievements}, err
}

func (s *SteamGameService) Add(ctx context.Context, user uint, input string) (SteamGameDetail, error) {
	id, err := steamAppID(input)
	if err != nil {
		return SteamGameDetail{}, err
	}
	detail, err := s.Detail(ctx, user, id)
	if !errors.Is(err, repository.ErrSteamGameNotFound) {
		return detail, err
	}
	return s.sync(ctx, user, id)
}

func (s *SteamGameService) Sync(ctx context.Context, user uint, appID uint32) (SteamGameDetail, error) {
	if _, err := s.repo.Game(ctx, user, appID); err != nil {
		return SteamGameDetail{}, err
	}
	return s.sync(ctx, user, appID)
}

func (s *SteamGameService) Pin(ctx context.Context, user uint, appID uint32, key string, pinned bool) error {
	if strings.TrimSpace(key) == "" || len(key) > 255 {
		return ErrSteamGameInput
	}
	return s.repo.Pin(ctx, user, appID, key, pinned)
}

func steamAppID(input string) (uint32, error) {
	input = strings.TrimSpace(input)
	if u, err := url.Parse(input); err == nil && u.Scheme == "https" && u.Host == "store.steampowered.com" && u.User == nil {
		parts := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")
		if len(parts) >= 2 && parts[0] == "app" {
			input = parts[1]
		}
	}
	id, err := strconv.ParseUint(input, 10, 32)
	if err != nil || id == 0 {
		return 0, ErrSteamGameInput
	}
	return uint32(id), nil
}

func (s *SteamGameService) sync(ctx context.Context, user uint, appID uint32) (SteamGameDetail, error) {
	if !s.beginSteamWrite() {
		return SteamGameDetail{}, ErrSteamSyncBusy
	}
	defer s.endSteamWrite()
	credentials, config, err := s.steamCredentials()
	if err != nil {
		return SteamGameDetail{}, err
	}
	if !config.Configured {
		return SteamGameDetail{}, ErrSteamNotConfigured
	}

	params := url.Values{"appid": {strconv.FormatUint(uint64(appID), 10)}, "l": {"schinese"}}
	var schema struct {
		Game struct {
			Name  string `json:"gameName"`
			Stats struct {
				Achievements []struct {
					Key         string `json:"name"`
					Name        string `json:"displayName"`
					Description string `json:"description"`
					Hidden      int    `json:"hidden"`
				} `json:"achievements"`
			} `json:"availableGameStats"`
		} `json:"game"`
	}
	if err := s.get(ctx, "GetSchemaForGame/v2/", params, credentials.APIKey, &schema, ErrSteamSchema); err != nil {
		return SteamGameDetail{}, err
	}
	title := strings.TrimSpace(schema.Game.Name)
	definitions := schema.Game.Stats.Achievements
	if title == "" || len(title) > 1024 || len(definitions) > 10000 {
		return SteamGameDetail{}, ErrSteamSchema
	}
	indices := make(map[string]int, len(definitions))
	achievements := make([]model.SteamAchievement, 0, len(definitions))
	for i, def := range definitions {
		if _, exists := indices[def.Key]; exists || strings.TrimSpace(def.Key) == "" || len(def.Key) > 255 {
			return SteamGameDetail{}, ErrSteamSchema
		}
		name := strings.TrimSpace(def.Name)
		if name == "" {
			name = def.Key
		}
		indices[def.Key] = i
		achievements = append(achievements, model.SteamAchievement{
			Key: def.Key, Name: name, Description: def.Description, Hidden: def.Hidden == 1, Position: i,
		})
	}

	unlockedCount := 0
	if len(achievements) > 0 {
		params.Set("steamid", credentials.SteamID)
		var progress struct {
			Stats struct {
				Success      bool `json:"success"`
				Achievements []struct {
					Key      string `json:"apiname"`
					Achieved *int   `json:"achieved"`
				} `json:"achievements"`
			} `json:"playerstats"`
		}
		if err := s.get(ctx, "GetPlayerAchievements/v1/", params, credentials.APIKey, &progress, ErrSteamProgress); err != nil {
			return SteamGameDetail{}, err
		}
		if !progress.Stats.Success || progress.Stats.Achievements == nil {
			return SteamGameDetail{}, ErrSteamProgress
		}
		for _, item := range progress.Stats.Achievements {
			i, ok := indices[item.Key]
			if !ok || item.Achieved == nil || (*item.Achieved != 0 && *item.Achieved != 1) {
				return SteamGameDetail{}, ErrSteamProgress
			}
			delete(indices, item.Key)
			achievements[i].Unlocked = *item.Achieved == 1
			if achievements[i].Unlocked {
				unlockedCount++
			}
		}
	}

	game := model.SteamGame{
		UserID: user, AppID: appID, Title: title,
		AchievementCount: len(achievements), UnlockedCount: unlockedCount, SyncedAt: time.Now().UTC(),
	}
	if err := s.repo.Save(ctx, &game, achievements); err != nil {
		return SteamGameDetail{}, err
	}
	return SteamGameDetail{SteamGame: game, Achievements: achievements}, nil
}

func (s *SteamGameService) get(ctx context.Context, path string, params url.Values, apiKey string, result any, unavailable error) error {
	u := "https://api.steampowered.com/ISteamUserStats/" + path + "?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return ErrSteamRemote
	}
	req.Header.Set("x-webapi-key", apiKey)
	res, err := s.client.Do(req)
	if err != nil {
		return ErrSteamRemote
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		if unavailable == ErrSteamProgress {
			return ErrSteamProgress
		}
		return ErrSteamKey
	case res.StatusCode == http.StatusBadRequest || res.StatusCode == http.StatusNotFound:
		return unavailable
	case res.StatusCode != http.StatusOK:
		return ErrSteamRemote
	}
	const maxSize = 8 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, maxSize+1))
	if err != nil || len(body) > maxSize || json.Unmarshal(body, result) != nil {
		return ErrSteamRemote
	}
	return nil
}
