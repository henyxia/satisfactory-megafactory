package web

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/henyxia/satisfactory-megafactory/internal/catalog"
	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/planner"
	"github.com/henyxia/satisfactory-megafactory/internal/store"
)

func levelURL(fid, lid uint) string { return fmt.Sprintf("/factories/%d/levels/%d", fid, lid) }

// levelForm holds the editable fields of a level.
type levelForm struct {
	Kind     models.LevelKind
	Number   int
	Name     string
	Status   models.LevelStatus
	Recipe   string
	Machines int
	Clock    float64
	Notes    string
}

func readLevelForm(c *gin.Context, cat *catalog.Catalog, def levelForm) (levelForm, string) {
	lf := def
	var err error
	if lf.Number, err = formInt(c, "number", def.Number); err != nil {
		return lf, "The level number must be a whole number."
	}
	if lf.Kind == KindUnset {
		lf.Kind = models.LevelKind(c.PostForm("kind"))
		if lf.Kind == "" {
			lf.Kind = models.KindProduction
		}
		if !lf.Kind.Valid() {
			return lf, "Pick production or I/O."
		}
	}
	if lf.Kind == models.KindIO {
		return readIOForm(c, lf)
	}
	if lf.Machines, err = formInt(c, "machines", def.Machines); err != nil || lf.Machines < 1 || lf.Machines > 9999 {
		return lf, "Machines go from 1 to 9999."
	}
	if lf.Clock, err = formFloat(c, "clock", def.Clock); err != nil || lf.Clock < 1 || lf.Clock > 250 {
		return lf, "Clock speed goes from 1% to 250%."
	}
	if v, ok := c.GetPostForm("name"); ok {
		lf.Name = strings.TrimSpace(v)
	}
	if v, ok := c.GetPostForm("notes"); ok {
		lf.Notes = strings.TrimSpace(v)
	}
	if v, ok := c.GetPostForm("status"); ok {
		lf.Status = models.LevelStatus(v)
	}
	if v, ok := c.GetPostForm("recipe"); ok {
		lf.Recipe = v
	}
	if !lf.Status.Valid() {
		return lf, "Pick a status."
	}
	r := cat.Recipe(lf.Recipe)
	if r == nil || r.IsMiner() {
		return lf, "Pick a recipe."
	}
	if lf.Name == "" {
		lf.Name = defaultLevelName(r, cat)
	}
	return lf, ""
}

// KindUnset asks readLevelForm to read the kind from the form (on creation;
// an existing level keeps its kind).
const KindUnset models.LevelKind = "?"

// readIOForm reads the fields of an I/O level: no recipe, no machines.
func readIOForm(c *gin.Context, lf levelForm) (levelForm, string) {
	if v, ok := c.GetPostForm("name"); ok {
		lf.Name = strings.TrimSpace(v)
	}
	if v, ok := c.GetPostForm("notes"); ok {
		lf.Notes = strings.TrimSpace(v)
	}
	if v, ok := c.GetPostForm("status"); ok {
		lf.Status = models.LevelStatus(v)
	}
	if !lf.Status.Valid() {
		return lf, "Pick a status."
	}
	lf.Recipe, lf.Machines, lf.Clock = "", 0, 0
	if lf.Name == "" {
		lf.Name = "I/O"
	}
	return lf, ""
}

// defaultLevelName is the main product of the recipe ("Modular Frame"), which
// reads better than the name of an alternate recipe.
func defaultLevelName(r *models.Recipe, cat *catalog.Catalog) string {
	if len(r.Output) > 0 {
		if it := cat.Item(r.Output[0].ItemID); it != nil {
			return it.Name
		}
	}
	return r.Name
}

func numberTaken(p *planner.Plan, n int, except uint) bool {
	for _, l := range p.Levels {
		if l.Level.Number == n && l.Level.ID != except {
			return true
		}
	}
	return false
}

type newLevelView struct {
	base
	Form      levelForm
	Buildings []catalog.BuildingRecipes
}

func (a *App) newLevel(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	next := 1
	if len(p.Levels) > 0 {
		next = p.Levels[0].Level.Number + 1
	}
	lf := levelForm{Kind: models.KindProduction, Number: next, Status: models.LevelPlanned, Machines: 1, Clock: 100, Recipe: c.Query("recipe")}
	if c.Query("kind") == string(models.KindIO) {
		lf.Kind = models.KindIO
		// I/O levels usually sit at the bottom
		if len(p.Levels) > 0 {
			lf.Number = min(0, p.Levels[len(p.Levels)-1].Level.Number-1)
		} else {
			lf.Number = 0
		}
	}
	a.r.Page(c, http.StatusOK, "level_new", newLevelView{base: base{Title: "New level · " + f.Name, Nav: "levels", Factory: f, Plan: p}, Form: lf, Buildings: a.cat.Buildings})
}

func (a *App) createLevel(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	lf, msg := readLevelForm(c, a.cat, levelForm{Kind: KindUnset, Status: models.LevelPlanned, Machines: 1, Clock: 100})
	if msg == "" && numberTaken(p, lf.Number, 0) {
		msg = fmt.Sprintf("There is already a level %s.", levelCode(lf.Number))
	}
	if msg != "" {
		a.r.Page(c, http.StatusUnprocessableEntity, "level_new", newLevelView{base: base{Title: "New level · " + f.Name, Nav: "levels", Factory: f, Plan: p, Error: msg}, Form: lf, Buildings: a.cat.Buildings})
		return
	}
	var bindings []models.LevelPort
	if lf.Kind == models.KindProduction {
		bindings, _ = planner.SyncBindings(nil, a.cat.Recipe(lf.Recipe))
	}
	lv := models.Level{FactoryID: f.ID, Kind: lf.Kind, Number: lf.Number, Name: lf.Name, Status: lf.Status, RecipeSlug: lf.Recipe,
		Machines: lf.Machines, Clock: lf.Clock, Notes: lf.Notes, Ports: bindings}
	if err := a.db.Create(&lv).Error; err != nil {
		a.fail(c, err)
		return
	}
	redirect(c, levelURL(f.ID, lv.ID))
}

// flowRow is one line of the inputs or outputs table.
type flowRow struct {
	Flow    *planner.Flow
	PickURL string
	Tone    string // ok, warn, bad
	Status  string
	Supply  string // second column: port supply or readers
	Note    string
	Suggest *planner.Candidate
}

type levelView struct {
	base
	L          *planner.LevelPlan
	Form       levelForm
	Inputs     []flowRow
	Outputs    []flowRow
	Map        portMap
	Above      *planner.LevelPlan
	Below      *planner.LevelPlan
	PerMachine string
	Buildings  []catalog.BuildingRecipes
	URL        string
}

// loadLevel loads the factory and the level of the URL, or answers 404.
func (a *App) loadLevel(c *gin.Context) (*models.Factory, *planner.Plan, *planner.LevelPlan, bool) {
	f, p, ok := a.factory(c)
	if !ok {
		return nil, nil, nil, false
	}
	lid, ok := paramID(c, "lid")
	lp := p.Level(lid)
	if !ok || lp == nil {
		a.notFound(c)
		return nil, nil, nil, false
	}
	return f, p, lp, true
}

func (a *App) level(c *gin.Context) {
	f, p, lp, ok := a.loadLevel(c)
	if !ok {
		return
	}
	a.renderLevel(c, http.StatusOK, f, p, lp, "")
}

func (a *App) renderLevel(c *gin.Context, status int, f *models.Factory, p *planner.Plan, lp *planner.LevelPlan, errMsg string) {
	if lp.IsIO() {
		a.renderIO(c, status, f, p, lp, errMsg)
		return
	}
	lv := lp.Level
	v := levelView{
		base:      base{Title: levelCode(lv.Number) + " " + lv.Name + " · " + f.Name, Nav: "levels", Factory: f, Plan: p, Error: errMsg},
		L:         lp,
		Form:      levelForm{Number: lv.Number, Name: lv.Name, Status: lv.Status, Recipe: lv.RecipeSlug, Machines: lv.Machines, Clock: lv.Clock, Notes: lv.Notes},
		Map:       buildMap(f, p, 260, levelStyle(lp)),
		Buildings: a.cat.Buildings,
		URL:       levelURL(f.ID, lv.ID),
	}
	for i, l := range p.Levels {
		if l == lp {
			if i > 0 {
				v.Above = p.Levels[i-1]
			}
			if i+1 < len(p.Levels) {
				v.Below = p.Levels[i+1]
			}
		}
	}
	if r := lp.Recipe; r != nil {
		v.PerMachine = perMachine(r, a.cat)
	}
	for _, fl := range lp.Inputs {
		v.Inputs = append(v.Inputs, inputRow(p, f, lv, fl))
	}
	for _, fl := range lp.Outputs {
		v.Outputs = append(v.Outputs, outputRow(f, lv, fl))
	}
	a.r.Page(c, status, "level", v)
}

func perMachine(r *models.Recipe, cat *catalog.Catalog) string {
	part := func(id, qt uint) string {
		name := fmt.Sprintf("item #%d", id)
		if it := cat.Item(id); it != nil {
			name = it.Name
		}
		return planner.FormatRate(r.PerMinute(qt)) + " " + name
	}
	var ins, outs []string
	for _, in := range r.Input {
		ins = append(ins, part(in.ItemID, in.Qt))
	}
	for _, o := range r.Output {
		outs = append(outs, part(o.ItemID, o.Qt))
	}
	s := "Per machine at 100%: "
	if len(ins) > 0 {
		s += strings.Join(ins, " + ") + " → "
	}
	return s + strings.Join(outs, " + ") + fmt.Sprintf(" per minute (cycle %s s, %s).", planner.FormatRate(r.CycleSeconds()), r.ProducedIn.Name)
}

func pickURL(f *models.Factory, lv *models.Level, fl *planner.Flow) string {
	return fmt.Sprintf("%s/bindings/%d", levelURL(f.ID, lv.ID), fl.Binding.ID)
}

func inputRow(p *planner.Plan, f *models.Factory, lv *models.Level, fl *planner.Flow) flowRow {
	row := flowRow{Flow: fl, PickURL: pickURL(f, lv, fl), Tone: "ok"}
	pp := fl.Port
	switch {
	case pp == nil:
		row.Tone, row.Status, row.Supply = "warn", "Unassigned", "—"
		if c := p.Suggest(fl); len(c) > 0 {
			row.Suggest = &c[0]
			row.Note = "Suggested: " + c[0].Port.Port.String()
		}
	case !pp.HasSource():
		row.Tone, row.Status, row.Supply, row.Note = "bad", "No source", "—", "Nothing writes to it"
	case pp.Item.ID != fl.Item.ID:
		row.Tone, row.Status, row.Supply, row.Note = "bad", "Wrong item", planner.FormatRate(pp.Supply)+" "+pp.Item.Unit(), "carries "+pp.Item.Name
	default:
		row.Supply, row.Note = planner.FormatRate(pp.Supply)+" "+pp.Item.Unit(), "from "+shortSource(pp)
		if b := pp.Balance(); b < -0.005 {
			row.Tone, row.Status = "warn", "Short "+planner.FormatRate(-b)
		} else {
			row.Status = "OK · " + planner.FormatRate(b) + " spare"
		}
		if !f.HasPort(pp.Port) {
			row.Tone, row.Status = "bad", "Port removed"
		}
	}
	return row
}

func outputRow(f *models.Factory, lv *models.Level, fl *planner.Flow) flowRow {
	row := flowRow{Flow: fl, PickURL: pickURL(f, lv, fl), Tone: "ok", Status: "OK"}
	pp := fl.Port
	switch {
	case pp == nil:
		row.Tone, row.Status, row.Supply = "warn", "Unassigned", "—"
	default:
		if len(pp.Readers) == 0 {
			row.Supply, row.Note = "None", "end product"
		} else {
			var names []string
			for _, r := range pp.Readers {
				names = append(names, levelCode(r.Level.Level.Number))
			}
			row.Supply = strings.Join(names, ", ") + " · " + planner.FormatRate(pp.Demand)
			if b := pp.Balance(); b < -0.005 {
				row.Tone, row.Status = "warn", "Short "+planner.FormatRate(-b)
			} else {
				row.Note = planner.FormatSigned(b) + " surplus"
			}
		}
		if len(pp.Sources) > 1 {
			row.Tone, row.Status = "bad", "Shared port"
		}
		if !f.HasPort(pp.Port) {
			row.Tone, row.Status = "bad", "Port removed"
		}
	}
	return row
}

// shortSource is "L1" or "feed".
func shortSource(pp *planner.PortPlan) string {
	if len(pp.Sources) == 0 {
		return ""
	}
	if s := pp.Sources[0]; s.Level != nil {
		return levelCode(s.Level.Level.Number)
	}
	return "feed"
}

func (a *App) updateLevel(c *gin.Context) {
	f, p, lp, ok := a.loadLevel(c)
	if !ok {
		return
	}
	lv := lp.Level
	def := levelForm{Kind: lv.Kind, Number: lv.Number, Name: lv.Name, Status: lv.Status, Recipe: lv.RecipeSlug, Machines: lv.Machines, Clock: lv.Clock, Notes: lv.Notes}
	lf, msg := readLevelForm(c, a.cat, def)
	if msg == "" && numberTaken(p, lf.Number, lv.ID) {
		msg = fmt.Sprintf("There is already a level %s.", levelCode(lf.Number))
	}
	if msg != "" {
		a.renderLevel(c, http.StatusUnprocessableEntity, f, p, lp, msg)
		return
	}
	if lv.IsIO() {
		lv.Number, lv.Name, lv.Status, lv.Notes = lf.Number, lf.Name, lf.Status, lf.Notes
		if err := a.db.Model(lv).Select("Number", "Name", "Status", "Notes").Updates(lv).Error; err != nil {
			a.fail(c, err)
			return
		}
		redirect(c, levelURL(f.ID, lv.ID))
		return
	}
	recipeChanged := lf.Recipe != lv.RecipeSlug
	// a level keeps its custom name across recipe changes, but one still
	// named after the old product follows the new one
	if recipeChanged && lv.Name == defaultLevelNameOf(lv.RecipeSlug, a.cat) && c.PostForm("name") == lv.Name {
		lf.Name = defaultLevelName(a.cat.Recipe(lf.Recipe), a.cat)
	}
	err := a.db.Transaction(func(tx *gorm.DB) error {
		lv.Number, lv.Name, lv.Status, lv.RecipeSlug = lf.Number, lf.Name, lf.Status, lf.Recipe
		lv.Machines, lv.Clock, lv.Notes = lf.Machines, lf.Clock, lf.Notes
		if err := tx.Model(lv).Select("Number", "Name", "Status", "RecipeSlug", "Machines", "Clock", "Notes").Updates(lv).Error; err != nil {
			return err
		}
		if !recipeChanged {
			return nil
		}
		keep, dropped := planner.SyncBindings(lv.Ports, a.cat.Recipe(lf.Recipe))
		for _, b := range dropped {
			if err := tx.Delete(&models.LevelPort{}, b.ID).Error; err != nil {
				return err
			}
		}
		for _, b := range keep {
			if b.ID == 0 {
				b.LevelID = lv.ID
				if err := tx.Create(&b).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		a.fail(c, err)
		return
	}
	redirect(c, levelURL(f.ID, lv.ID))
}

func defaultLevelNameOf(slug string, cat *catalog.Catalog) string {
	if r := cat.Recipe(slug); r != nil {
		return defaultLevelName(r, cat)
	}
	return ""
}

func (a *App) deleteLevel(c *gin.Context) {
	f, _, lp, ok := a.loadLevel(c)
	if !ok {
		return
	}
	if err := store.DeleteLevel(a.db, lp.Level.ID); err != nil {
		a.fail(c, err)
		return
	}
	redirect(c, fmt.Sprintf("/factories/%d", f.ID))
}
