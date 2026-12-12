package models

import "time"

type Purity string

const (
	PurityImpure Purity = "impure"
	PurityNormal Purity = "normal"
	PurityPure   Purity = "pure"
)

var Purities = []Purity{PurityImpure, PurityNormal, PurityPure}

func (p Purity) Valid() bool { return p == PurityImpure || p == PurityNormal || p == PurityPure }

func (p Purity) Label() string {
	switch p {
	case PurityImpure:
		return "Impure"
	case PurityNormal:
		return "Normal"
	case PurityPure:
		return "Pure"
	}
	return ""
}

// Feed brings raw resources from miners outside the building into one port.
// RecipeSlug points at a miner recipe (resource, miner tier and purity).
type Feed struct {
	ID         uint
	FactoryID  uint `gorm:"index"`
	Port       Port `gorm:"embedded;embeddedPrefix:port_"`
	RecipeSlug string
	Miners     int
	Clock      float64 // percent, 1-250
	Note       string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
