package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"
)

var ErrSteamSearchInput = errors.New("invalid Steam title search")
var ErrSteamSearchUnavailable = errors.New("Steam store search unavailable")

type SteamSearchResult struct {
	AppID uint32 `json:"app_id"`
	Title string `json:"title"`
}

func (s *SteamGameService) Search(ctx context.Context, query string) ([]SteamSearchResult, error) {
	query = strings.TrimSpace(query)
	if query == "" || utf8.RuneCountInString(query) > 120 || strings.ContainsAny(query, "\r\n") {
		return nil, ErrSteamSearchInput
	}
	params := url.Values{"term": {query}, "l": {"schinese"}, "cc": {"CN"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://store.steampowered.com/api/storesearch/?"+params.Encode(), nil)
	if err != nil {
		return nil, ErrSteamSearchUnavailable
	}
	res, err := s.client.Do(req)
	if err != nil {
		return nil, ErrSteamSearchUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, ErrSteamSearchUnavailable
	}
	const maxSize = 1 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, maxSize+1))
	var store struct {
		Total *int `json:"total"`
		Items []struct {
			Type string `json:"type"`
			ID   uint32 `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	if err != nil || len(body) > maxSize || json.Unmarshal(body, &store) != nil || store.Total == nil || *store.Total < 0 || (*store.Total > 0 && len(store.Items) == 0) {
		return nil, ErrSteamSearchUnavailable
	}
	results := []SteamSearchResult{}
	seen := make(map[uint32]bool)
	for _, item := range store.Items {
		title := strings.TrimSpace(item.Name)
		if item.Type != "app" || item.ID == 0 || title == "" || seen[item.ID] {
			continue
		}
		seen[item.ID] = true
		results = append(results, SteamSearchResult{AppID: item.ID, Title: title})
		if len(results) == 10 {
			break
		}
	}
	return results, nil
}
