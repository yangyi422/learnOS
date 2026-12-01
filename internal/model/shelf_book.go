package model

import "time"

// ShelfBook is an uploaded edition. The original and its optional cover are
// part of the SQLite snapshot, and are loaded separately from catalog rows.
type ShelfBook struct {
	ID            uint       `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID        uint       `json:"-" gorm:"not null;index:shelf_book_owner;uniqueIndex:shelf_book_digest"`
	SHA256        string     `json:"-" gorm:"not null;uniqueIndex:shelf_book_digest"`
	Title         string     `json:"title" gorm:"not null"`
	Authors       string     `json:"authors"`
	Publisher     string     `json:"publisher"`
	Description   string     `json:"description"`
	ReadingStatus string     `json:"reading_status" gorm:"not null"`
	Format        string     `json:"format" gorm:"not null"`
	OriginalName  string     `json:"original_name" gorm:"not null"`
	Size          int64      `json:"size" gorm:"not null"`
	Content       []byte     `json:"-" gorm:"not null"`
	CoverMIME     string     `json:"cover_mime,omitempty"`
	Cover         []byte     `json:"-"`
	Version       uint       `json:"version" gorm:"not null"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty" gorm:"index:shelf_book_owner"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}
