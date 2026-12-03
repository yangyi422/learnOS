package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"learnos/internal/model"
	"learnos/internal/repository"
)

type steamTestTransport func(*http.Request) (*http.Response, error)

func (transport steamTestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return transport(req)
}

func TestSteamGameSyncPreservesPinsAndLastSuccessfulSnapshot(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	conn.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = conn.Close() })
	if err := db.AutoMigrate(&model.SteamGame{}, &model.SteamAchievement{}); err != nil {
		t.Fatal(err)
	}

	const steamID = "76561198000000000"
	const apiKey = "test-key-never-serialize"
	svc := NewSteamGameService(repository.NewSteamGameRepository(db), repository.NewSteamCredentialsRepository(t.TempDir()), apiKey, steamID)
	progress := `{"playerstats":{"success":true,"achievements":[{"apiname":"first","achieved":1}]}}`
	const schema = `{"game":{"gameName":"测试游戏","availableGameStats":{"achievements":[{"name":"first","displayName":"First"},{"name":"next","displayName":"Next","hidden":1}]}}}`
	requests := 0
	svc.client.Transport = steamTestTransport(func(req *http.Request) (*http.Response, error) {
		requests++
		if req.URL.Scheme != "https" || req.URL.Host != "api.steampowered.com" || req.Method != http.MethodGet ||
			req.Header.Get("x-webapi-key") != apiKey || strings.Contains(req.URL.String(), apiKey) || req.URL.Query().Get("appid") != "123" {
			t.Fatalf("unexpected Steam request: %s %s", req.Method, req.URL)
		}
		body := schema
		switch req.URL.Path {
		case "/ISteamUserStats/GetSchemaForGame/v2/":
			if req.URL.Query().Has("steamid") {
				t.Fatal("schema request does not need the account ID")
			}
		case "/ISteamUserStats/GetPlayerAchievements/v1/":
			if req.URL.Query().Get("steamid") != steamID {
				t.Fatal("missing SteamID64")
			}
			body = progress
		default:
			t.Fatalf("unexpected Steam path: %s", req.URL.Path)
		}
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	ctx := context.Background()
	game, err := svc.Add(ctx, 1, "https://store.steampowered.com/app/123/test/?l=schinese")
	if err != nil || game.UnlockedCount != 1 || len(game.Achievements) != 2 || game.Achievements[1].Unlocked || !game.Achievements[1].Hidden {
		t.Fatalf("invalid initial snapshot: %+v, %v", game, err)
	}
	if _, err := svc.Add(ctx, 1, "123"); err != nil || requests != 2 {
		t.Fatalf("adding the same app must reuse its snapshot: requests=%d, err=%v", requests, err)
	}
	if err := svc.Pin(ctx, 1, game.AppID, "next", true); err != nil {
		t.Fatal(err)
	}
	if err := svc.Pin(ctx, 2, game.AppID, "next", false); !errors.Is(err, repository.ErrSteamGameNotFound) {
		t.Fatalf("pin must be scoped to the authenticated owner: %v", err)
	}
	progress = `{"playerstats":{"success":true,"achievements":[{"apiname":"first","achieved":1},{"apiname":"next","achieved":1}]}}`
	game, err = svc.Sync(ctx, 1, game.AppID)
	if err != nil || game.UnlockedCount != 2 || len(game.Achievements) != 2 || !game.Achievements[1].Pinned {
		t.Fatalf("sync failed to update progress and retain pins: %+v, %v", game, err)
	}
	progress = `{"playerstats":{"success":true,"achievements":[{"apiname":"next"}]}}`
	if _, err := svc.Sync(ctx, 1, game.AppID); !errors.Is(err, ErrSteamProgress) {
		t.Fatalf("incomplete Steam response should fail: %v", err)
	}
	stored, err := svc.Detail(ctx, 1, game.AppID)
	if err != nil || !stored.SyncedAt.Equal(game.SyncedAt) || stored.UnlockedCount != 2 || !stored.Achievements[1].Pinned {
		t.Fatalf("failed sync replaced the successful snapshot: %+v, %v", stored, err)
	}
	encoded, err := json.Marshal(stored)
	if err != nil || strings.Contains(string(encoded), apiKey) || strings.Contains(string(encoded), steamID) {
		t.Fatalf("game details must not serialize credentials: %v", err)
	}
}

func TestSteamGameInputDoesNotAcceptOtherHosts(t *testing.T) {
	for _, input := range []string{
		"https://store.steampowered.com.evil.test/app/123/",
		"https://store.steampowered.com@evil.test/app/123/",
		"https://store.steampowered.com/sub/123/",
		"https://store.steampowered.com/app/4294967296/",
		"0",
	} {
		if _, err := steamAppID(input); !errors.Is(err, ErrSteamGameInput) {
			t.Errorf("expected invalid input: %s", input)
		}
	}
}

func TestSteamGamePageCredentialsReplacePersistAndClear(t *testing.T) {
	store := repository.NewSteamCredentialsRepository(t.TempDir())
	svc := NewSteamGameService(nil, store, "", "")
	const steamID = "76561198000000000"
	const key = "synthetic-steam-key"
	if _, err := svc.Configure("123", key); !errors.Is(err, ErrInvalidSteamCredentials) {
		t.Fatalf("accepted an invalid SteamID64: %v", err)
	}
	initial, err := svc.Configuration()
	if err != nil || initial.Configured || initial.Source != "none" {
		t.Fatalf("unexpected initial state: %+v, %v", initial, err)
	}
	if _, err := svc.Configure(steamID, key); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Configure(steamID, key+"-rotated"); err != nil {
		t.Fatalf("could not replace the configuration: %v", err)
	}
	restarted := NewSteamGameService(nil, store, "", "")
	saved, view, err := restarted.steamCredentials()
	if err != nil || !view.Configured || view.Source != "page" || saved.APIKey != key+"-rotated" {
		t.Fatalf("configuration did not survive restart: %+v, %v", view, err)
	}
	body, err := json.Marshal(view)
	if err != nil || strings.Contains(string(body), key) || strings.Contains(string(body), steamID) {
		t.Fatal("configuration status leaked credentials")
	}
	env := NewSteamGameService(nil, store, "environment-key", steamID)
	active, source, err := env.steamCredentials()
	if err != nil || active.APIKey != "environment-key" || source.Source != "environment" {
		t.Fatal("environment credentials did not take precedence")
	}
	if _, err := env.ClearConfiguration(); !errors.Is(err, ErrSteamEnvConfigured) {
		t.Fatalf("page clear should leave environment overrides alone: %v", err)
	}
	if cleared, err := restarted.ClearConfiguration(); err != nil || cleared.Configured {
		t.Fatalf("could not clear the configuration: %+v, %v", cleared, err)
	}
	if current, err := svc.Configuration(); err != nil || current.Configured {
		t.Fatalf("cleared configuration remains visible: %+v, %v", current, err)
	}
}

func TestSteamGameSearchDoesNotSendCredentials(t *testing.T) {
	svc := NewSteamGameService(nil, repository.NewSteamCredentialsRepository(t.TempDir()), "environment-key", "76561198000000000")
	svc.client.Transport = steamTestTransport(func(r *http.Request) (*http.Response, error) {
		query := r.URL.Query()
		if r.URL.Host != "store.steampowered.com" || r.URL.Path != "/api/storesearch/" || query.Get("term") != "传送门 & Portal" ||
			r.Header.Get("x-webapi-key") != "" || query.Has("key") || query.Has("steamid") {
			t.Fatal("unexpected Steam Store request")
		}
		const result = `{"total":3,"items":[{"id":620,"name":"Portal 2","type":"app"},{"id":620,"name":"duplicate","type":"app"},{"id":5,"name":"Package","type":"sub"}]}`
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(result))}, nil
	})
	matches, err := svc.Search(t.Context(), " 传送门 & Portal ")
	if err != nil || len(matches) != 1 || matches[0] != (SteamSearchResult{AppID: 620, Title: "Portal 2"}) {
		t.Fatalf("unexpected search results: %+v, %v", matches, err)
	}
}
