package service

import (
	"errors"
	"strconv"
	"strings"
	"unicode"

	"learnos/internal/repository"
)

var (
	ErrInvalidSteamCredentials = errors.New("invalid Steam credentials")
	ErrSteamEnvConfigured      = errors.New("Steam credentials are managed by environment")
)

type SteamConfiguration struct {
	Configured bool   `json:"configured"`
	Source     string `json:"configuration_source"`
}

func validSteamCredentials(credentials repository.SteamCredentials) bool {
	id, err := strconv.ParseUint(credentials.SteamID, 10, 64)
	return len(credentials.SteamID) == 17 && id > 0 && err == nil &&
		credentials.APIKey != "" && len(credentials.APIKey) <= 256 &&
		strings.IndexFunc(credentials.APIKey, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) < 0
}

func (s *SteamGameService) steamCredentials() (repository.SteamCredentials, SteamConfiguration, error) {
	if validSteamCredentials(s.environment) {
		return s.environment, SteamConfiguration{Configured: true, Source: "environment"}, nil
	}
	credentials, err := s.credentials.Load()
	if err != nil {
		return repository.SteamCredentials{}, SteamConfiguration{}, err
	}
	if validSteamCredentials(credentials) {
		return credentials, SteamConfiguration{Configured: true, Source: "page"}, nil
	}
	return repository.SteamCredentials{}, SteamConfiguration{Source: "none"}, nil
}

func (s *SteamGameService) Configuration() (SteamConfiguration, error) {
	_, view, err := s.steamCredentials()
	return view, err
}

func (s *SteamGameService) Configure(steamID, apiKey string) (SteamConfiguration, error) {
	if validSteamCredentials(s.environment) {
		return SteamConfiguration{}, ErrSteamEnvConfigured
	}
	credentials := repository.SteamCredentials{SteamID: strings.TrimSpace(steamID), APIKey: strings.TrimSpace(apiKey)}
	if !validSteamCredentials(credentials) {
		return SteamConfiguration{}, ErrInvalidSteamCredentials
	}
	if !s.beginSteamWrite() {
		return SteamConfiguration{}, ErrSteamSyncBusy
	}
	defer s.endSteamWrite()
	if err := s.credentials.Save(credentials); err != nil {
		return SteamConfiguration{}, err
	}
	return SteamConfiguration{Configured: true, Source: "page"}, nil
}

func (s *SteamGameService) ClearConfiguration() (SteamConfiguration, error) {
	if validSteamCredentials(s.environment) {
		return SteamConfiguration{}, ErrSteamEnvConfigured
	}
	if !s.beginSteamWrite() {
		return SteamConfiguration{}, ErrSteamSyncBusy
	}
	defer s.endSteamWrite()
	if err := s.credentials.Clear(); err != nil {
		return SteamConfiguration{}, err
	}
	return SteamConfiguration{Source: "none"}, nil
}
