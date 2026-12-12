package web

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/planner"
)

type pickTab struct {
	Key, Label string
	On         bool
	URL        string
}

type pickSlot struct {
	Port   models.Port
	State  string // free, used, current
	Wanted bool   // read by a level that waits for this item
	Title  string
}

type pickPos struct {
	Number int
	Slots  []pickSlot
}

type pickerView struct {
	base
	L          *planner.LevelPlan
	Flow       *planner.Flow
	IsInput    bool
	Tab        string
	Tabs       []pickTab
	Sides      []pickTab
	Side       models.Side
	Numbering  string
	Candidates []planner.Candidate
	Waiting    []*planner.PortPlan
	Positions  []pickPos
	URL        string
	LevelURL   string
}

// loadBinding finds the flow of the binding in the URL.
func (a *App) loadBinding(c *gin.Context) (*models.Factory, *planner.Plan, *planner.LevelPlan, *planner.Flow, bool) {
	f, p, lp, ok := a.loadLevel(c)
	if !ok {
		return nil, nil, nil, nil, false
	}
	bid, ok := paramID(c, "bid")
	if ok {
		for _, fl := range append(append([]*planner.Flow{}, lp.Inputs...), lp.Outputs...) {
			if fl.Binding.ID == bid {
				return f, p, lp, fl, true
			}
		}
	}
	a.notFound(c)
	return nil, nil, nil, nil, false
}

func (a *App) picker(c *gin.Context) {
	f, p, lp, fl, ok := a.loadBinding(c)
	if !ok {
		return
	}
	a.renderPicker(c, http.StatusOK, f, p, lp, fl, c.Query("tab"), models.Side(c.Query("side")), "")
}

func (a *App) renderPicker(c *gin.Context, status int, f *models.Factory, p *planner.Plan, lp *planner.LevelPlan, fl *planner.Flow, tab string, side models.Side, errMsg string) {
	url := pickURL(f, lp.Level, fl)
	v := pickerView{
		base: base{Title: "Choose a port · " + fl.Item.Name, Nav: "levels", Factory: f, Plan: p, Error: errMsg},
		L:    lp, Flow: fl, IsInput: fl.Binding.Direction == models.DirectionIn,
		URL: url, LevelURL: levelURL(f.ID, lp.Level.ID),
	}
	if v.IsInput {
		v.Candidates = p.Suggest(fl)
	} else {
		for _, pp := range p.UsedPorts() {
			if pp.HasSource() || pp == fl.Port {
				continue
			}
			for _, r := range pp.Readers {
				if r.Flow.Item.ID == fl.Item.ID {
					v.Waiting = append(v.Waiting, pp)
					break
				}
			}
		}
	}
	listTab, listLabel, listCount := "carries", "Carries "+fl.Item.Name, len(v.Candidates)
	if !v.IsInput {
		listTab, listLabel, listCount = "waiting", "Waiting for "+fl.Item.Name, len(v.Waiting)
	}
	if tab != listTab && tab != "free" {
		tab = listTab
		if listCount == 0 {
			tab = "free"
		}
	}
	v.Tab = tab
	if !side.Valid() || f.Positions(side) == 0 {
		side = ""
		if fl.Port != nil && f.Positions(fl.Port.Port.Side) > 0 {
			side = fl.Port.Port.Side
		}
		for _, s := range models.Sides {
			if side == "" && f.Positions(s) > 0 {
				side = s
			}
		}
	}
	v.Side = side
	free := len(p.FreePorts())
	v.Tabs = []pickTab{
		{Key: listTab, Label: fmt.Sprintf("%s · %d", listLabel, listCount), On: tab == listTab, URL: fmt.Sprintf("%s?tab=%s", url, listTab)},
		{Key: "free", Label: fmt.Sprintf("Free ports · %d", free), On: tab == "free", URL: fmt.Sprintf("%s?tab=free&side=%s", url, side)},
	}
	for _, s := range models.Sides {
		if f.Positions(s) > 0 {
			v.Sides = append(v.Sides, pickTab{Key: string(s), Label: s.Name(), On: s == side, URL: fmt.Sprintf("%s?tab=free&side=%s", url, s)})
		}
	}
	if side != "" {
		n := f.Numbering(side)
		v.Numbering = fmt.Sprintf("Position 1 at the %s end", models.StartCorner(side, n).Name())
		for i := 1; i <= f.Positions(side); i++ {
			pos := pickPos{Number: i}
			for _, sl := range []models.Slot{models.SlotHigherLeft, models.SlotHigherRight, models.SlotLowerLeft, models.SlotLowerRight} {
				pt := models.Port{Side: side, Position: i, Slot: sl}
				ps := pickSlot{Port: pt, State: "free", Title: pt.String() + " — free"}
				pp := p.Port(pt)
				switch {
				case fl.Port != nil && fl.Port.Port == pt:
					ps.State, ps.Title = "current", pt.String()+" — current port"
				case pp != nil && pp.HasSource():
					ps.State, ps.Title = "used", pt.String()+" — "+pp.Item.Name
				case pp != nil:
					for _, r := range pp.Readers {
						if r.Flow.Item.ID == fl.Item.ID {
							ps.Wanted, ps.Title = true, pt.String()+" — "+r.Level.Label()+" waits for "+fl.Item.Name
						}
					}
				}
				pos.Slots = append(pos.Slots, ps)
			}
			v.Positions = append(v.Positions, pos)
		}
	}
	a.r.Page(c, status, "picker", v)
}

// assignPort binds a level input or output to a port ("" clears it).
// An output must be the only source of its port.
func (a *App) assignPort(c *gin.Context) {
	f, p, lp, fl, ok := a.loadBinding(c)
	if !ok {
		return
	}
	var pt models.Port
	if raw := c.PostForm("port"); raw != "" {
		var err error
		pt, err = models.ParsePort(raw)
		if err != nil || !f.HasPort(pt) {
			a.renderPicker(c, http.StatusUnprocessableEntity, f, p, lp, fl, c.PostForm("tab"), models.Side(c.PostForm("side")), fmt.Sprintf("%s is not a port of this factory.", raw))
			return
		}
	}
	if !pt.IsZero() && fl.Binding.Direction == models.DirectionOut {
		if pp := p.Port(pt); pp != nil {
			for _, s := range pp.Sources {
				if s.Level != nil && s.Level == lp {
					continue
				}
				msg := fmt.Sprintf("%s already has a source: %s. A port takes one source only.", pt, s.Label())
				a.renderPicker(c, http.StatusUnprocessableEntity, f, p, lp, fl, c.PostForm("tab"), models.Side(c.PostForm("side")), msg)
				return
			}
		}
	}
	err := a.db.Model(&models.LevelPort{}).Where("id = ?", fl.Binding.ID).
		Updates(map[string]any{"port_side": pt.Side, "port_position": pt.Position, "port_slot": pt.Slot}).Error
	if err != nil {
		a.fail(c, err)
		return
	}
	redirect(c, levelURL(f.ID, lp.Level.ID))
}
