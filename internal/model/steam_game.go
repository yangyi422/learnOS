package model

import "time"

type SteamGame struct {
	ID               uint      `json:"-" gorm:"primaryKey"`
	UserID           uint      `json:"-" gorm:"not null;uniqueIndex:idx_steam_game_owner_app"`
	AppID            uint32    `json:"app_id" gorm:"not null;uniqueIndex:idx_steam_game_owner_app"`
	Title            string    `json:"title" gorm:"not null"`
	CoverURL         string    `json:"cover_url"`
	HeaderURL        string    `json:"header_url"`
	CustomTitle      string     `json:"custom_title"`
	CustomCoverURL   string     `json:"custom_cover_url"`
	Rating           *int       `json:"rating,omitempty"`
	Notes            string     `json:"notes" gorm:"type:text"`
	NotesUpdatedAt   *time.Time `json:"notes_updated_at,omitempty"`
	AchievementCount int        `json:"achievement_count" gorm:"not null"`
	UnlockedCount    int        `json:"unlocked_count" gorm:"not null"`
	SyncedAt         time.Time  `json:"synced_at" gorm:"not null"`
}

type SteamAchievement struct {
	GameID        uint       `json:"-" gorm:"primaryKey;autoIncrement:false"`
	Key           string     `json:"key" gorm:"primaryKey"`
	Position      int        `json:"-" gorm:"not null"`
	Name          string     `json:"name" gorm:"not null"`
	Description   string     `json:"description"`
	IconURL       string     `json:"icon_url"`
	IconGrayURL   string     `json:"icon_gray_url"`
	Hidden        bool       `json:"hidden" gorm:"not null"`
	Unlocked      bool       `json:"unlocked" gorm:"not null"`
	UnlockedAt    *time.Time `json:"unlocked_at"`
	GlobalPercent *float64   `json:"global_percent"`
	Pinned        bool       `json:"pinned" gorm:"not null"`
}
