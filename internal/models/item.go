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

// Color returns the item's color on port maps: how it looks in the game
// (see itemColors), else a stable generated color.
func (i *Item) Color() string {
	if c, ok := TrueColor(i.Name); ok {
		return c
	}
	// hues spread with the golden angle so neighbouring ids differ
	h := math.Mod(float64(i.ID)*137.508, 360)
	l := 0.40
	if i.ID%3 == 1 {
		l = 0.50
	}
	return hslHex(h, 0.62, l)
}

// TextColor is the ink that reads on the item's color: white on dark
// colors, near black on light ones.
func (i *Item) TextColor() string {
	if Luminance(i.Color()) > 0.45 {
		return "#1c1c1a"
	}
	return "#ffffff"
}

// Luminance returns the relative luminance (0-1) of a #rrggbb color.
func Luminance(hex string) float64 {
	var r, g, b int
	if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
		return 0
	}
	lin := func(c int) float64 {
		v := float64(c) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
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
