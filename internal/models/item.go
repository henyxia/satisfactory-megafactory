package models

import (
	"fmt"
	"math"
	"strings"
)

type ItemType string

const (
	ItemTypeItem   = "item"
	ItemTypeLiquid = "liquid"
	ItemTypeGas    = "gas"
)

type Item struct {
	ID   uint
	Name string
	Type ItemType
}

func (i *Item) URLImage() string {
	name := i.Name
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ToLower(name)
	return fmt.Sprintf("/assets/img/item-%s.png", name)
}

// IsSolid tells whether the item travels on belts (fluids use pipes).
func (i *Item) IsSolid() bool { return i.Type == ItemTypeItem || i.Type == "" }

// Unit is the rate unit shown next to amounts.
func (i *Item) Unit() string {
	if i.IsSolid() {
		return "/min"
	}
	return "m³/min"
}

// Color returns a stable color for the item, used on port maps.
// Hues are spread with the golden angle so neighbouring ids differ.
func (i *Item) Color() string {
	h := math.Mod(float64(i.ID)*137.508, 360)
	l := 0.40
	if i.ID%3 == 1 {
		l = 0.50
	}
	return hslHex(h, 0.62, l)
}

func hslHex(h, s, l float64) string {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return fmt.Sprintf("#%02x%02x%02x", int(math.Round((r+m)*255)), int(math.Round((g+m)*255)), int(math.Round((b+m)*255)))
}
