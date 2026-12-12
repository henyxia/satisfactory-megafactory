package models

import (
	"fmt"
	"strconv"
	"strings"
)

// Side is one of the four faces of a megafactory.
type Side string

const (
	SideNorth Side = "N"
	SideEast  Side = "E"
	SideSouth Side = "S"
	SideWest  Side = "W"
)

// Sides lists the sides clockwise, starting from north.
var Sides = []Side{SideNorth, SideEast, SideSouth, SideWest}

var sideNames = map[Side]string{SideNorth: "North", SideEast: "East", SideSouth: "South", SideWest: "West"}

func (s Side) Name() string { return sideNames[s] }
func (s Side) Valid() bool  { _, ok := sideNames[s]; return ok }

func (s Side) index() int {
	for i, v := range Sides {
		if v == s {
			return i
		}
	}
	return len(Sides)
}

// Slot is one of the four belt slots of a position.
type Slot string

const (
	SlotLowerLeft   Slot = "LL"
	SlotLowerRight  Slot = "LR"
	SlotHigherLeft  Slot = "HL"
	SlotHigherRight Slot = "HR"
)

// Slots lists the slots in display order (higher row first).
var Slots = []Slot{SlotHigherLeft, SlotHigherRight, SlotLowerLeft, SlotLowerRight}

var slotNames = map[Slot]string{
	SlotLowerLeft:   "lower left",
	SlotLowerRight:  "lower right",
	SlotHigherLeft:  "higher left",
	SlotHigherRight: "higher right",
}

func (s Slot) Name() string { return slotNames[s] }
func (s Slot) Valid() bool  { _, ok := slotNames[s]; return ok }

func (s Slot) index() int {
	for i, v := range Slots {
		if v == s {
			return i
		}
	}
	return len(Slots)
}

// Port is one belt slot on the outside of a megafactory, such as N1·LL.
// Ports are shared by every level: a conveyor lift runs through all of them.
// The zero value means "no port".
type Port struct {
	Side     Side `gorm:"size:1"`
	Position int
	Slot     Slot `gorm:"size:2"`
}

func (p Port) IsZero() bool { return p == Port{} }

// String returns the display code, e.g. "N1·LL".
func (p Port) String() string {
	if p.IsZero() {
		return ""
	}
	return fmt.Sprintf("%s%d·%s", p.Side, p.Position, p.Slot)
}

// Key returns a URL-safe code, e.g. "N1-LL".
func (p Port) Key() string {
	if p.IsZero() {
		return ""
	}
	return fmt.Sprintf("%s%d-%s", p.Side, p.Position, p.Slot)
}

// Long returns a spelled-out name, e.g. "North · position 1 · lower left".
func (p Port) Long() string {
	if p.IsZero() {
		return ""
	}
	return fmt.Sprintf("%s · position %d · %s", p.Side.Name(), p.Position, p.Slot.Name())
}

// Less orders ports by side (clockwise from north), position, then slot.
func (p Port) Less(o Port) bool {
	if p.Side != o.Side {
		return p.Side.index() < o.Side.index()
	}
	if p.Position != o.Position {
		return p.Position < o.Position
	}
	return p.Slot.index() < o.Slot.index()
}

// ParsePort reads "N1-LL", "N1·LL", "n1 ll" or "N1LL".
func ParsePort(s string) (Port, error) {
	raw := s
	s = strings.ToUpper(strings.TrimSpace(s))
	for _, sep := range []string{"·", "-", " ", "."} {
		s = strings.ReplaceAll(s, sep, "")
	}
	if len(s) < 4 {
		return Port{}, fmt.Errorf("invalid port %q", raw)
	}
	side, slot := Side(s[:1]), Slot(s[len(s)-2:])
	pos, err := strconv.Atoi(s[1 : len(s)-2])
	if err != nil || !side.Valid() || !slot.Valid() || pos < 1 {
		return Port{}, fmt.Errorf("invalid port %q", raw)
	}
	return Port{Side: side, Position: pos, Slot: slot}, nil
}
