package model

import "time"

type PeriodCycle struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"-" gorm:"not null;uniqueIndex:idx_period_user_start;index:idx_period_user_date,priority:1"`
	StartDate string    `json:"start_date" gorm:"size:10;not null;uniqueIndex:idx_period_user_start;index:idx_period_user_date,priority:2"`
	EndDate   string    `json:"end_date" gorm:"size:10;not null;default:''"`
	FlowLevel string    `json:"flow_level" gorm:"size:16;not null;default:''"`
	PainLevel string    `json:"pain_level" gorm:"size:16;not null;default:''"`
	Note      string    `json:"note" gorm:"size:500;not null;default:''"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type PeriodSetting struct {
	ID                  uint      `json:"id" gorm:"primaryKey"`
	UserID              uint      `json:"-" gorm:"not null;uniqueIndex"`
	DefaultCycleDays    int       `json:"default_cycle_days" gorm:"not null;default:28"`
	DefaultDurationDays int       `json:"default_duration_days" gorm:"not null;default:5"`
	RemindAdvanceDays   int       `json:"remind_advance_days" gorm:"not null;default:3"`
	ShowBuiltInHolidays bool      `json:"show_built_in_holidays" gorm:"not null;default:true"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

type IntimacyLog struct {
	ID         uint      `json:"id" gorm:"primaryKey"`
	UserID     uint      `json:"-" gorm:"not null;uniqueIndex:idx_intimacy_user_date,priority:1"`
	OccurredOn string    `json:"occurred_on" gorm:"size:10;not null;uniqueIndex:idx_intimacy_user_date,priority:2"`
	Count      int       `json:"count" gorm:"not null;default:1"`
	Protection string    `json:"protection" gorm:"size:24;not null;default:''"`
	Note       string    `json:"note" gorm:"size:500;not null;default:''"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SpecialDate struct {
	ID                uint      `json:"id" gorm:"primaryKey"`
	UserID            uint      `json:"-" gorm:"not null;index"`
	Title             string    `json:"title" gorm:"size:120;not null"`
	Kind              string    `json:"kind" gorm:"size:24;not null;default:'birthday'"`
	CalendarType      string    `json:"calendar_type" gorm:"size:12;not null;default:'solar'"`
	Month             int       `json:"month" gorm:"not null"`
	Day               int       `json:"day" gorm:"not null"`
	StartYear         int       `json:"start_year" gorm:"not null;default:0"`
	RemindAdvanceDays int       `json:"remind_advance_days" gorm:"not null;default:3"`
	Note              string    `json:"note" gorm:"size:500;not null;default:''"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
