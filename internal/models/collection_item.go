package models

import "time"

type CollectionItem struct {
	ID            string           `json:"id"`
	UserID        string           `json:"user_id"`
	GameID        string           `json:"game_id"`
	Status        CollectionStatus `json:"status"`
	Condition     ItemCondition    `json:"condition"`
	PurchasePrice *int             `json:"purchase_price,omitempty"`
	SoldPrice     *int             `json:"sold_price,omitempty"`
	Notes         string           `json:"notes"`
	PurchasedAt   *time.Time       `json:"purchased_at,omitempty"`
	CreatedAt     time.Time        `json:"created_at"`
	UpdatedAt     time.Time        `json:"updated_at"`
}
