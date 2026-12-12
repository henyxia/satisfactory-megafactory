package models

import "time"

type LevelStatus string

const (
	LevelPlanned  LevelStatus = "planned"
	LevelBuilding LevelStatus = "building"
	LevelDone     LevelStatus = "done"
)

var LevelStatuses = []LevelStatus{LevelPlanned, LevelBuilding, LevelDone}

func (s LevelStatus) Valid() bool {
	return s == LevelPlanned || s == LevelBuilding || s == LevelDone
}

func (s LevelStatus) Label() string {
	switch s {
	case LevelBuilding:
		return "Building"
	case LevelDone:
		return "Done"
	}
	return "Planned"
}

// LevelKind tells what a level is for.
type LevelKind string

const (
	// KindProduction runs one recipe. It is the default (also when empty).
	KindProduction LevelKind = "production"
	// KindIO runs no recipe: it links port shafts to openings in the outer
	// wall, where feeds come in and exports go out.
	KindIO LevelKind = "io"
)

var LevelKinds = []LevelKind{KindProduction, KindIO}

func (k LevelKind) Valid() bool { return k == KindProduction || k == KindIO }

func (k LevelKind) Label() string {
	if k == KindIO {
		return "I/O"
	}
	return "Production"
}

// Level is one floor of a megafactory. A production level runs one recipe
// on a number of machines, reads its inputs from ports and writes its
// outputs to ports. An I/O level connects ports to the outer wall.
type Level struct {
	ID         uint
	FactoryID  uint `gorm:"uniqueIndex:idx_level_factory_number"`
	Number     int  `gorm:"uniqueIndex:idx_level_factory_number"`
	Kind       LevelKind
	Name       string
	Status     LevelStatus
	RecipeSlug string
	Machines   int
	Clock      float64 // percent, 1-250
	Notes      string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	Ports      []LevelPort
}

// IsIO tells whether the level is an I/O level.
func (l *Level) IsIO() bool { return l.Kind == KindIO }

type Direction string

const (
	DirectionIn  Direction = "in"
	DirectionOut Direction = "out"
)

// LevelPort binds one recipe ingredient or product of a level to a port.
// An empty Port means not assigned yet.
type LevelPort struct {
	ID        uint
	LevelID   uint `gorm:"index"`
	Direction Direction
	ItemID    uint
	Port      Port `gorm:"embedded;embeddedPrefix:port_"`
}
