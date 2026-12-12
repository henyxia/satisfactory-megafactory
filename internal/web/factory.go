package web

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/planner"
	"github.com/henyxia/satisfactory-megafactory/internal/store"
)

// factoryForm holds the editable fields of a factory.
type factoryForm struct {
	Name                     string
	North, East, South, West int
	Belt                     int
	Numbering                map[models.Side]models.Numbering
}

// NumberingOf returns the numbering chosen for a side (clockwise by default).
func (ff factoryForm) NumberingOf(s models.Side) models.Numbering {
	if n := ff.Numbering[s]; n.Valid() {
		return n
	}
	return models.Clockwise
}

func (ff factoryForm) Ports() int { return 4 * (ff.North + ff.East + ff.South + ff.West) }

func readFactoryForm(c *gin.Context) (factoryForm, string) {
	ff := factoryForm{Name: strings.TrimSpace(c.PostForm("name")), Numbering: map[models.Side]models.Numbering{}}
	for _, side := range models.Sides {
		n := models.Numbering(c.PostForm("numbering_" + strings.ToLower(string(side))))
		if n == "" {
			n = models.Clockwise
		}
		if !n.Valid() {
			return ff, "Pick a numbering for each side."
		}
		ff.Numbering[side] = n
	}
	var err error
	for _, f := range []struct {
		name string
		dst  *int
	}{{"north", &ff.North}, {"east", &ff.East}, {"south", &ff.South}, {"west", &ff.West}, {"belt", &ff.Belt}} {
		if *f.dst, err = formInt(c, f.name, 0); err != nil {
			return ff, fmt.Sprintf("%s must be a whole number.", f.name)
		}
	}
	switch {
	case ff.Name == "":
		return ff, "Give the megafactory a name."
	case ff.North < 0 || ff.East < 0 || ff.South < 0 || ff.West < 0 || ff.North > 99 || ff.East > 99 || ff.South > 99 || ff.West > 99:
		return ff, "Positions per side go from 0 to 99."
	case ff.Ports() == 0:
		return ff, "At least one side needs positions."
	case models.BeltCapacity(ff.Belt) == 0:
		return ff, "Pick a belt tier."
	}
	return ff, ""
}

func (ff factoryForm) apply(f *models.Factory) {
	f.Name, f.Belt = ff.Name, ff.Belt
	f.PositionsNorth, f.PositionsEast, f.PositionsSouth, f.PositionsWest = ff.North, ff.East, ff.South, ff.West
	for _, side := range models.Sides {
		f.SetNumbering(side, ff.NumberingOf(side))
	}
}

func formOf(f *models.Factory) factoryForm {
	ff := factoryForm{Name: f.Name, North: f.PositionsNorth, East: f.PositionsEast, South: f.PositionsSouth, West: f.PositionsWest, Belt: f.Belt,
		Numbering: map[models.Side]models.Numbering{}}
	for _, side := range models.Sides {
		ff.Numbering[side] = f.Numbering(side)
	}
	return ff
}

// statusCounts counts levels by status.
type statusCounts struct{ Done, Building, Planned, Total int }

func countStatuses(p *planner.Plan) statusCounts {
	var s statusCounts
	for _, l := range p.Levels {
		s.Total++
		switch l.Level.Status {
		case models.LevelDone:
			s.Done++
		case models.LevelBuilding:
			s.Building++
		default:
			s.Planned++
		}
	}
	return s
}

// summary holds the headline numbers of a factory.
type summary struct {
	Counts      statusCounts
	UsedPorts   int
	LevelPorts  int
	FeedPorts   int
	Raw         float64
	RawItems    []planner.ItemRate
	EndProducts []*planner.PortPlan
	Surplus     float64 // spare on ports that other levels read
}

func summarize(p *planner.Plan) summary {
	s := summary{Counts: countStatuses(p), EndProducts: p.EndProducts()}
	s.Raw, s.RawItems = p.RawInput()
	for _, pp := range p.UsedPorts() {
		if !pp.HasSource() {
			continue
		}
		s.UsedPorts++
		if pp.FeedSource() != nil {
			s.FeedPorts++
		} else {
			s.LevelPorts++
		}
		if !pp.IsEndProduct() {
			s.Surplus += pp.Spare()
		}
	}
	return s
}

func (s summary) EndProductNames() string {
	var names []string
	for _, pp := range s.EndProducts {
		names = append(names, pp.Item.Name)
	}
	return strings.Join(names, ", ")
}

type factoryCard struct {
	F *models.Factory
	P *planner.Plan
	S summary
}

type homeView struct {
	base
	Cards []factoryCard
	Form  factoryForm
}

func (a *App) home(c *gin.Context) {
	a.renderHome(c, http.StatusOK, factoryForm{North: 10, East: 10, South: 10, West: 10, Belt: 6}, "")
}

func (a *App) renderHome(c *gin.Context, status int, ff factoryForm, errMsg string) {
	fs, err := store.LoadFactories(a.db)
	if err != nil {
		a.fail(c, err)
		return
	}
	v := homeView{base: base{Title: "Megafactories", Nav: "factories", Error: errMsg}, Form: ff}
	for _, f := range fs {
		p := planner.Build(f, a.cat)
		v.Cards = append(v.Cards, factoryCard{F: f, P: p, S: summarize(p)})
	}
	a.r.Page(c, status, "home", v)
}

func (a *App) createFactory(c *gin.Context) {
	ff, msg := readFactoryForm(c)
	if msg != "" {
		a.renderHome(c, http.StatusUnprocessableEntity, ff, msg)
		return
	}
	var f models.Factory
	ff.apply(&f)
	if err := a.db.Create(&f).Error; err != nil {
		a.fail(c, err)
		return
	}
	redirect(c, fmt.Sprintf("/factories/%d", f.ID))
}

type settingsView struct {
	base
	Form factoryForm
}

func (a *App) settings(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	a.r.Page(c, http.StatusOK, "settings", settingsView{base: base{Title: "Settings · " + f.Name, Nav: "settings", Factory: f, Plan: p}, Form: formOf(f)})
}

func (a *App) updateFactory(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	ff, msg := readFactoryForm(c)
	if msg != "" {
		a.r.Page(c, http.StatusUnprocessableEntity, "settings", settingsView{base: base{Title: "Settings · " + f.Name, Nav: "settings", Factory: f, Plan: p, Error: msg}, Form: ff})
		return
	}
	ff.apply(f)
	if err := a.db.Select("Name", "PositionsNorth", "PositionsEast", "PositionsSouth", "PositionsWest", "Belt",
		"NumberingNorth", "NumberingEast", "NumberingSouth", "NumberingWest").Updates(f).Error; err != nil {
		a.fail(c, err)
		return
	}
	redirect(c, fmt.Sprintf("/factories/%d", f.ID))
}

func (a *App) deleteFactory(c *gin.Context) {
	f, _, ok := a.factory(c)
	if !ok {
		return
	}
	if err := store.DeleteFactory(a.db, f.ID); err != nil {
		a.fail(c, err)
		return
	}
	redirect(c, "/")
}

// levelsIndex opens the top floor, or the new level form.
func (a *App) levelsIndex(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	if len(p.Levels) == 0 {
		redirect(c, fmt.Sprintf("/factories/%d/levels/new", f.ID))
		return
	}
	redirect(c, fmt.Sprintf("/factories/%d/levels/%d", f.ID, p.Levels[0].Level.ID))
}
