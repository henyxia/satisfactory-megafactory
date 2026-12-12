package models

import "time"

// Factory is a megafactory: a stack of levels fed by lifts on its four sides.
type Factory struct {
	ID             uint
	Name           string `gorm:"not null"`
	PositionsNorth int
	PositionsEast  int
	PositionsSouth int
	PositionsWest  int
	Belt           int // default belt tier, 1-6
	// Numbering of each side: where position 1 sits (see Numbering).
	NumberingNorth Numbering
	NumberingEast  Numbering
	NumberingSouth Numbering
	NumberingWest  Numbering
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Levels         []Level
	Feeds          []Feed
	Exports        []Export
	Wirings        []Wiring
}

// Positions returns the number of positions configured on a side.
func (f *Factory) Positions(s Side) int {
	switch s {
	case SideNorth:
		return f.PositionsNorth
	case SideEast:
		return f.PositionsEast
	case SideSouth:
		return f.PositionsSouth
	case SideWest:
		return f.PositionsWest
	}
	return 0
}

// Numbering returns how positions are numbered on a side (clockwise by default).
func (f *Factory) Numbering(s Side) Numbering {
	var n Numbering
	switch s {
	case SideNorth:
		n = f.NumberingNorth
	case SideEast:
		n = f.NumberingEast
	case SideSouth:
		n = f.NumberingSouth
	case SideWest:
		n = f.NumberingWest
	}
	if !n.Valid() {
		return Clockwise
	}
	return n
}

// SetNumbering changes how positions are numbered on a side.
func (f *Factory) SetNumbering(s Side, n Numbering) {
	switch s {
	case SideNorth:
		f.NumberingNorth = n
	case SideEast:
		f.NumberingEast = n
	case SideSouth:
		f.NumberingSouth = n
	case SideWest:
		f.NumberingWest = n
	}
}

// MaxPositions returns the longest side.
func (f *Factory) MaxPositions() int {
	m := 0
	for _, s := range Sides {
		m = max(m, f.Positions(s))
	}
	return m
}

// PortCount returns the number of ports: 4 slots per position.
func (f *Factory) PortCount() int {
	return 4 * (f.PositionsNorth + f.PositionsEast + f.PositionsSouth + f.PositionsWest)
}

// HasPort tells whether a port exists on this factory.
func (f *Factory) HasPort(p Port) bool {
	return p.Side.Valid() && p.Slot.Valid() && p.Position >= 1 && p.Position <= f.Positions(p.Side)
}

// AllPorts lists every port, in display order.
func (f *Factory) AllPorts() []Port {
	ports := make([]Port, 0, f.PortCount())
	for _, s := range Sides {
		for i := 1; i <= f.Positions(s); i++ {
			for _, sl := range Slots {
				ports = append(ports, Port{Side: s, Position: i, Slot: sl})
			}
		}
	}
	return ports
}

// BeltCapacity returns the throughput of the factory's default belt.
func (f *Factory) BeltCapacity() float64 { return BeltCapacity(f.Belt) }

// BeltTiers lists the conveyor belt tiers and their items per minute.
var BeltTiers = []struct {
	Tier     int
	Capacity float64
}{{1, 60}, {2, 120}, {3, 270}, {4, 480}, {5, 780}, {6, 1200}}

func BeltCapacity(tier int) float64 {
	for _, b := range BeltTiers {
		if b.Tier == tier {
			return b.Capacity
		}
	}
	return 0
}

// Numbering tells in which direction the positions of a side are counted,
// walking around the building seen from above with north up.
type Numbering string

const (
	Clockwise        Numbering = "cw"  // N: west→east, E: north→south, S: east→west, W: south→north
	CounterClockwise Numbering = "ccw" // the other way round
)

var Numberings = []Numbering{Clockwise, CounterClockwise}

func (n Numbering) Valid() bool { return n == Clockwise || n == CounterClockwise }

// corners holds, per side, the corner where position 1 sits when clockwise
// and when counter-clockwise.
var corners = map[Side][2]Side{
	SideNorth: {SideWest, SideEast},
	SideEast:  {SideNorth, SideSouth},
	SideSouth: {SideEast, SideWest},
	SideWest:  {SideSouth, SideNorth},
}

// StartCorner is the end of a side where position 1 sits, e.g. west for
// north numbered clockwise.
func StartCorner(s Side, n Numbering) Side {
	c := corners[s]
	if n == CounterClockwise {
		return c[1]
	}
	return c[0]
}

// EndCorner is the end of a side where the last position sits.
func EndCorner(s Side, n Numbering) Side {
	c := corners[s]
	if n == CounterClockwise {
		return c[0]
	}
	return c[1]
}

// ScreenReversed tells whether, on a map drawn north up (north and south
// strips left to right, east and west strips top to bottom), position 1 is
// at the right or bottom end.
func ScreenReversed(s Side, n Numbering) bool {
	start := StartCorner(s, n)
	return start == SideEast || start == SideSouth
}

// outsideLeft holds, per side, the corner on the left of someone standing
// outside the building and facing that wall.
var outsideLeft = map[Side]Side{
	SideNorth: SideEast,
	SideEast:  SideSouth,
	SideSouth: SideWest,
	SideWest:  SideNorth,
}

// OutsideLeft is the end of a side on the left when facing it from outside.
func OutsideLeft(s Side) Side { return outsideLeft[s] }

// OutsideRight is the end of a side on the right when facing it from outside.
func OutsideRight(s Side) Side { return outsideLeft[outsideLeft[outsideLeft[s]]] }

// OutsideReversed tells whether, seen from outside, position 1 is on the
// right, so positions read from the highest down to 1.
func OutsideReversed(s Side, n Numbering) bool { return StartCorner(s, n) != OutsideLeft(s) }

// WallSlot is where a port's opening sits on the wall, seen from outside.
// Slot names are read on the floor from inside, so left and right swap:
// HL is seen higher right, HR higher left, LL lower right, LR lower left.
func WallSlot(s Slot) Slot { return wallMirror[s] }

var wallMirror = map[Slot]Slot{
	SlotHigherLeft: SlotHigherRight, SlotHigherRight: SlotHigherLeft,
	SlotLowerLeft: SlotLowerRight, SlotLowerRight: SlotLowerLeft,
}

// OutsideSlots lists a position's ports in the order seen from outside:
// HR HL above, LR LL below.
var OutsideSlots = []Slot{SlotHigherRight, SlotHigherLeft, SlotLowerRight, SlotLowerLeft}
