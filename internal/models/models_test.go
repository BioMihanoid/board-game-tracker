package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCollectionStatus_IsValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status CollectionStatus
		valid  bool
	}{
		{name: "owned", status: StatusOwned, valid: true},
		{name: "wishlist", status: StatusWishlist, valid: true},
		{name: "preorder", status: StatusPreorder, valid: true},
		{name: "sold", status: StatusSold, valid: true},
		{name: "empty", status: "", valid: false},
		{name: "unknown", status: "unknown", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			valid := tt.status.IsValid()

			assert.Equal(t, tt.valid, valid)
		})
	}
}

func TestItemCondition(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		condition ItemCondition
		valid     bool
		isNew     bool
		isUsed    bool
	}{
		{name: "new", condition: ConditionNew, valid: true, isNew: true, isUsed: false},
		{name: "used", condition: ConditionUsed, valid: true, isNew: false, isUsed: true},
		{name: "empty", condition: "", valid: false, isNew: false, isUsed: false},
		{name: "broken", condition: "broken", valid: false, isNew: false, isUsed: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			valid := tt.condition.IsValid()
			isNew := tt.condition.IsNew()
			isUsed := tt.condition.IsUsed()

			assert.Equal(t, tt.valid, valid)
			assert.Equal(t, tt.isNew, isNew)
			assert.Equal(t, tt.isUsed, isUsed)
		})
	}
}

func TestGameType_IsValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		gameType GameType
		valid    bool
	}{
		{name: "main", gameType: GameTypeMain, valid: true},
		{name: "additional", gameType: ContentGameTypeAdditional, valid: true},
		{name: "promo", gameType: GameTypePromo, valid: true},
		{name: "empty", gameType: "", valid: false},
		{name: "unknown", gameType: "unknown", valid: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			valid := tt.gameType.IsValid()

			assert.Equal(t, tt.valid, valid)
		})
	}
}
