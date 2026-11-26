package model

import "time"

// ValueItem is independent of ledgers. TransactionID is reserved for an optional
// future link; saving an item never writes a financial transaction.
type ValueItem struct {
	ID                 uint             `json:"id" gorm:"primaryKey"`
	UserID             uint             `json:"-" gorm:"not null;index:idx_value_owner_category,priority:1;index:idx_value_owner_status,priority:1;index:idx_value_owner_date,priority:1"`
	Name               string           `json:"name" gorm:"not null"`
	Category           string           `json:"category" gorm:"index:idx_value_owner_category,priority:2"`
	PurchasePriceMinor int64            `json:"purchase_price_minor,string" gorm:"not null"`
	PurchaseDate       string           `json:"purchase_date" gorm:"not null;index:idx_value_owner_date,priority:2"`
	Icon               string           `json:"icon"`
	Status             string           `json:"status" gorm:"not null;default:active;index:idx_value_owner_status,priority:2"`
	Note               string           `json:"note" gorm:"type:text"`
	ExpectedLifetime   *int             `json:"expected_lifetime"`
	Events             []ValueItemEvent `json:"events" gorm:"foreignKey:ItemID;constraint:OnDelete:CASCADE"`
	TransactionID      *uint            `json:"transaction_id,omitempty"`
	Version            uint             `json:"version" gorm:"not null;default:1"`
	CreatedAt          time.Time        `json:"created_at"`
	UpdatedAt          time.Time        `json:"updated_at"`
}

// Dates are local calendar labels. Sequence is the item version at the operation,
// with zero reserved for the initial purchase record (also for migrated items).
type ValueItemEvent struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	ItemID      uint      `json:"item_id" gorm:"not null;uniqueIndex:idx_value_event_sequence,priority:1;index:idx_value_event_date,priority:1"`
	Sequence    uint      `json:"sequence" gorm:"not null;uniqueIndex:idx_value_event_sequence,priority:2"`
	Type        string    `json:"type" gorm:"not null"`
	OccurredOn  string    `json:"occurred_on" gorm:"not null;index:idx_value_event_date,priority:2"`
	AmountMinor *int64    `json:"amount_minor,string,omitempty"`
	Note        string    `json:"note"`
	CreatedAt   time.Time `json:"created_at"`
}
