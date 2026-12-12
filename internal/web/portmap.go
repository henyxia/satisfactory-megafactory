package web

import (
	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/planner"
)

// portMap is a top view of every port: four strips of positions around the
// floor, each position a 2 × 2 block of slots (HL HR / LL LR). Each side is
// laid out according to the factory's numbering for that side.
type portMap struct {
	North, East, South, West []mapPos
	Slot                     int // px
	Gap                      int // px between positions
	Center                   string
}

type mapPos struct {
	Number int
	Label  string // ruler label on bands: 1, 5, 10, … and the last one
	Slots  []mapSlot
}

type mapSlot struct {
	Port     models.Port
	Href     string // empty: not a link
	Fill     string
	Border   string
	Dashed   bool
	Selected bool
	Dim      bool // faded by the highlight
	Class    string
	Title    string
}

// slotStyle decides how one slot is drawn.
type slotStyle func(p models.Port, pp *planner.PortPlan) mapSlot

func buildMap(f *models.Factory, plan *planner.Plan, target int, style slotStyle) portMap {
	n := max(1, f.MaxPositions())
	gap := 4
	if n > 16 {
		gap = 2
	}
	slot := (target/n - gap - 2) / 2
	slot = min(14, max(5, slot))
	strip := func(s models.Side) []mapPos {
		reverse := models.ScreenReversed(s, f.Numbering(s))
		count := f.Positions(s)
		out := make([]mapPos, 0, count)
		for i := 1; i <= count; i++ {
			mp := mapPos{Number: i}
			for _, sl := range models.Slots {
				p := models.Port{Side: s, Position: i, Slot: sl}
				ms := style(p, plan.Port(p))
				ms.Port = p
				mp.Slots = append(mp.Slots, ms)
			}
			out = append(out, mp)
		}
		if reverse {
			for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
				out[i], out[j] = out[j], out[i]
			}
		}
		return out
	}
	return portMap{
		North: strip(models.SideNorth), East: strip(models.SideEast),
		South: strip(models.SideSouth), West: strip(models.SideWest),
		Slot: slot, Gap: gap,
	}
}

const (
	colorFree  = "#ffffff"
	colorLine  = "#bdbdb7"
	colorOther = "#d9d9d4"
	colorIn    = "#1a4f8a"
	colorOut   = "#b23c0c"
	colorAlert = "#b23c0c"
)

// overviewStyle colors slots by the item they carry, links them to the
// port detail and fades those the highlight leaves out.
func overviewStyle(q ovQuery, issues map[models.Port]bool) slotStyle {
	return func(p models.Port, pp *planner.PortPlan) mapSlot {
		ms := mapSlot{
			Href:     q.WithPort(p),
			Fill:     colorFree,
			Border:   colorLine,
			Selected: p.Key() == q.Port,
			Title:    p.String() + " — free",
			Dim:      q.hl.dims(p, pp, issues),
		}
		switch {
		case pp != nil && pp.Item != nil:
			ms.Fill, ms.Border = pp.Item.Color(), pp.Item.Color()
			ms.Title = p.String() + " — " + pp.Item.Name
		case pp != nil && len(pp.Readers) > 0:
			ms.Border, ms.Dashed = colorAlert, true
			ms.Title = p.String() + " — read, but nothing writes to it"
		}
		if issues[p] {
			ms.Title += " (issue)"
		}
		return ms
	}
}

// levelStyle highlights the ports one level touches.
func levelStyle(lp *planner.LevelPlan) slotStyle {
	mine := map[models.Port]string{}
	for _, fl := range lp.Inputs {
		if fl.Port != nil {
			mine[fl.Port.Port] = "in"
		}
	}
	for _, fl := range lp.Outputs {
		if fl.Port != nil {
			mine[fl.Port.Port] = "out"
		}
	}
	return func(p models.Port, pp *planner.PortPlan) mapSlot {
		ms := mapSlot{Fill: colorFree, Border: colorLine, Title: p.String() + " — free"}
		switch mine[p] {
		case "in":
			ms.Fill, ms.Border, ms.Title = colorIn, colorIn, p.String()+" — input"
		case "out":
			ms.Fill, ms.Border, ms.Title = colorOut, colorOut, p.String()+" — output"
		default:
			if pp != nil {
				ms.Fill, ms.Border, ms.Title = colorOther, colorOther, p.String()+" — used by other levels"
			}
		}
		return ms
	}
}
