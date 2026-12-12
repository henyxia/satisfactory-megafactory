package models

import "time"

// Export sends what a port carries out of the building, through the port's
// wall opening on its I/O level (to storage, a sink, a train…).
type Export struct {
	ID        uint
	FactoryID uint `gorm:"index"`
	Port      Port `gorm:"embedded;embeddedPrefix:port_"`
	Note      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Wiring says on which I/O level ports reach the wall. Position 0 sets the
// whole side; a position above 0 overrides that one position (its four
// slots). Without a rule, a side is wired on the lowest I/O level.
type Wiring struct {
	ID        uint
	FactoryID uint `gorm:"index"`
	Side      Side `gorm:"size:1"`
	Position  int
	LevelID   uint
}
