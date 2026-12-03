package model

import "time"

type SteamGame struct {
	ID               uint      `json:"-" gorm:"primaryKey"`
	UserID           uint      `json:"-" gorm:"not null;uniqueIndex:idx_steam_game_owner_app"`
	AppID            uint32    `json:"app_id" gorm:"not null;uniqueIndex:idx_steam_game_owner_app"`
	Title            string    `json:"title" gorm:"not null"`
	AchievementCount int       `json:"achievement_count" gorm:"not null"`
	UnlockedCount    int       `json:"unlocked_count" gorm:"not null"`
	SyncedAt         time.Time `json:"synced_at" gorm:"not null"`
}

type SteamAchievement struct {
	GameID      uint   `json:"-" gorm:"primaryKey;autoIncrement:false"`
	Key         string `json:"key" gorm:"primaryKey"`
	Position    int    `json:"-" gorm:"not null"`
	Name        string `json:"name" gorm:"not null"`
	Description string `json:"description"`
	Hidden      bool   `json:"hidden" gorm:"not null"`
	Unlocked    bool   `json:"unlocked" gorm:"not null"`
	Pinned      bool   `json:"pinned" gorm:"not null"`
}
