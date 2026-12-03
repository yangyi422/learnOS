package repository

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type SteamCredentials struct {
	SteamID string `json:"steam_id64"`
	APIKey  string `json:"api_key"`
}

type SteamCredentialsRepository struct {
	path string
}

func NewSteamCredentialsRepository(dataDir string) *SteamCredentialsRepository {
	return &SteamCredentialsRepository{path: filepath.Join(dataDir, "steam-credentials.json")}
}

func (r *SteamCredentialsRepository) Load() (SteamCredentials, error) {
	var credentials SteamCredentials
	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return credentials, nil
	}
	if err != nil {
		return credentials, err
	}
	return credentials, json.Unmarshal(data, &credentials)
}

func (r *SteamCredentialsRepository) Save(credentials SteamCredentials) error {
	file, err := os.CreateTemp(filepath.Dir(r.path), ".steam-credentials-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := json.NewEncoder(file).Encode(credentials); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), r.path)
}

func (r *SteamCredentialsRepository) Clear() error {
	err := os.Remove(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
