package model

import "time"

// Amounts use signed integer minor units; no floating point enters persistence.
type FinanceLedger struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	UserID    uint      `json:"-" gorm:"not null;uniqueIndex:idx_finance_ledger,priority:1"`
	Name      string    `json:"name" gorm:"not null;uniqueIndex:idx_finance_ledger,priority:2"`
	Revision  uint      `json:"revision"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type FinanceTransaction struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	LedgerID    uint      `json:"ledger_id" gorm:"not null;uniqueIndex:idx_finance_transaction,priority:1;index"`
	ExternalID  string    `json:"external_id" gorm:"not null;uniqueIndex:idx_finance_transaction,priority:2"`
	OccurredAt  string    `json:"occurred_at" gorm:"index"`
	Kind        string    `json:"kind" gorm:"index"`
	AmountMinor int64     `json:"amount_minor,string"`
	Currency    string    `json:"currency" gorm:"index"`
	Category    string    `json:"category"`
	Subcategory string    `json:"subcategory"`
	Note        string    `json:"note" gorm:"type:text"`
	TagsJSON    string    `json:"-" gorm:"type:text"`
	RawJSON     string    `json:"-" gorm:"type:text"`
	ContentHash string    `json:"-"`
	BatchID     uint      `json:"batch_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
type FinanceBatch struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	LedgerID      uint       `json:"ledger_id" gorm:"not null;index"`
	Filename      string     `json:"filename"`
	FileHash      string     `json:"file_hash"`
	Status        string     `json:"status" gorm:"index"` // preview / imported / undone
	BaseRevision  uint       `json:"base_revision"`
	ScopeFrom     string     `json:"scope_from"`
	ScopeTo       string     `json:"scope_to"`
	CompleteScope bool       `json:"complete_scope"`
	RemoveMissing bool       `json:"remove_missing"`
	Added         int        `json:"added"`
	Updated       int        `json:"updated"`
	Unchanged     int        `json:"unchanged"`
	Missing       int        `json:"missing"`
	Removed       int        `json:"removed"`
	RowCount      int        `json:"row_count"`
	PayloadJSON   string     `json:"-" gorm:"type:text"`
	CreatedAt     time.Time  `json:"created_at"`
	ImportedAt    *time.Time `json:"imported_at"`
	UndoneAt      *time.Time `json:"undone_at"`
}
type FinanceChange struct {
	ID            uint   `json:"id" gorm:"primaryKey"`
	BatchID       uint   `json:"batch_id" gorm:"not null;index"`
	TransactionID uint   `json:"transaction_id"`
	BeforeJSON    string `json:"before_json" gorm:"type:text"`
	AfterJSON     string `json:"after_json" gorm:"type:text"`
}

type FinanceSyncConfig struct {
	ID                uint      `json:"id"`
	UserID            uint      `json:"-" gorm:"uniqueIndex"`
	DefaultLedgerName string    `json:"default_ledger_name"`
	RulesText         string    `json:"rules_text" gorm:"type:text"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

const (
	FinanceSyncAutoRecorded = "auto_recorded"
	FinanceSyncNeedsReview  = "needs_review"
	FinanceSyncConfirmed    = "confirmed"
	FinanceSyncIgnored      = "ignored"
)

type FinanceSyncRecord struct {
	ID             uint      `json:"id"`
	UserID         uint      `json:"-" gorm:"index;uniqueIndex:idx_sync_key,where:idempotency_key<>''"`
	LedgerID       uint      `json:"ledger_id"`
	LedgerName     string    `json:"ledger_name"`
	TransactionID  *uint     `json:"transaction_id"`
	ExternalID     string    `json:"external_id"`
	IdempotencyKey string    `json:"idempotency_key" gorm:"index;uniqueIndex:idx_sync_key,where:idempotency_key<>''"`
	SourceText     string    `json:"source_text" gorm:"type:text"`
	SourceHash     string    `json:"source_hash" gorm:"index"`
	Status         string    `json:"status" gorm:"index"`
	Confidence     string    `json:"confidence"`
	UnclearReason  string    `json:"unclear_reason" gorm:"type:text"`
	ParsedJSON     string    `json:"parsed_json" gorm:"type:text"`
	ErrorMessage   string    `json:"error_message" gorm:"type:text"`
	CapturedAt     string    `json:"captured_at"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type FinanceBudget struct {
	ID          uint      `gorm:"primaryKey"`
	UserID      uint      `gorm:"not null;uniqueIndex:idx_finance_budget,priority:1"`
	LedgerID    uint      `gorm:"not null;uniqueIndex:idx_finance_budget,priority:2;index"`
	Month       string    `gorm:"not null;uniqueIndex:idx_finance_budget,priority:3"` // Empty for the ledger default, YYYY-MM for an override.
	Currency    string    `gorm:"not null;uniqueIndex:idx_finance_budget,priority:4"`
	TargetMinor int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type FinanceMonthlyAdvice struct {
	ID                   uint      `gorm:"primaryKey"`
	UserID               uint      `gorm:"not null;uniqueIndex:idx_finance_monthly_advice,priority:1"`
	LedgerID             uint      `gorm:"not null;uniqueIndex:idx_finance_monthly_advice,priority:2;index"`
	Month                string    `gorm:"not null;uniqueIndex:idx_finance_monthly_advice,priority:3"`
	Currency             string    `gorm:"not null;uniqueIndex:idx_finance_monthly_advice,priority:4"`
	GeneratedDate        string
	TargetMinor          *int64
	SnapshotExpenseMinor int64
	SnapshotTxCount      int
	AdviceJSON           string    `gorm:"type:text"`
	Provider             string
	Model                string
	PromptVersion        string
	GeneratedAt          time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
