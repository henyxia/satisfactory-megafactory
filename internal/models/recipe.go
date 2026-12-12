package models

import "strings"

// Quantities are stored as tenths of an item, durations as tenths of a second.

type RecipeInput struct {
	RecipeID string `gorm:"primaryKey;uniqueIndex:idx_recipe_input_item"`
	Item     Item
	ItemID   uint `gorm:"primaryKey;uniqueIndex:idx_recipe_input_item"`
	Qt       uint
}

type RecipeOutput struct {
	RecipeID string `gorm:"primaryKey;uniqueIndex:idx_recipe_output_item"`
	Item     Item
	ItemID   uint `gorm:"primaryKey;uniqueIndex:idx_recipe_output_item"`
	Qt       uint
}

type Recipe struct {
	Slug       string `gorm:"primary_key"`
	Name       string
	Duration   uint     // duration as tenth of a second
	ProducedIn Building `gorm:"foreignKey:BuildingID"`
	BuildingID uint
	Input      []RecipeInput
	Output     []RecipeOutput
}

// PerMinute converts a recipe quantity into items per minute for one machine
// at 100% clock.
func (r *Recipe) PerMinute(qt uint) float64 {
	if r.Duration == 0 {
		return 0
	}
	return float64(qt) * 60 / float64(r.Duration)
}

// CycleSeconds is the duration of one craft.
func (r *Recipe) CycleSeconds() float64 { return float64(r.Duration) / 10 }

// IsMiner tells whether the recipe is a miner extracting a raw resource.
func (r *Recipe) IsMiner() bool { return r.ProducedIn.MinerTier() > 0 }

// MinerPurity returns the node purity of a miner recipe.
func (r *Recipe) MinerPurity() Purity {
	for _, p := range Purities {
		if strings.HasSuffix(r.Slug, "_"+string(p)) {
			return p
		}
	}
	return ""
}
