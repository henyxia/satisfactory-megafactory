package web

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/planner"
)

// facing is where someone stands to see a wall from outside.
var facing = map[models.Side]string{
	models.SideNorth: "standing north of the building, facing south",
	models.SideEast:  "standing east of the building, facing west",
	models.SideSouth: "standing south of the building, facing north",
	models.SideWest:  "standing west of the building, facing east",
}

// outsideNote is "As seen standing north…, facing south · reads 36 → 1".
func outsideNote(f *models.Factory, s models.Side) string {
	n := f.Positions(s)
	order := fmt.Sprintf("1 → %d", n)
	if models.OutsideReversed(s, f.Numbering(s)) {
		order = fmt.Sprintf("%d → 1", n)
	}
	return "As seen " + facing[s] + " · reads " + order
}

// outsidePositions lists a side's positions in the order seen from outside.
func outsidePositions(f *models.Factory, s models.Side) []int {
	n := f.Positions(s)
	out := make([]int, n)
	for i := range out {
		out[i] = i + 1
	}
	if models.OutsideReversed(s, f.Numbering(s)) {
		reverseInts(out)
	}
	return out
}

func reverseInts(xs []int) {
	for i, j := 0, len(xs)-1; i < j; i, j = i+1, j-1 {
		xs[i], xs[j] = xs[j], xs[i]
	}
}

// ioOption is one I/O level a side or a position can be wired on.
type ioOption struct {
	ID    uint
	Label string
	On    bool
}

func ioOptions(p *planner.Plan, cur *planner.LevelPlan) []ioOption {
	var out []ioOption
	for _, lp := range p.IO {
		out = append(out, ioOption{ID: lp.Level.ID, Label: lp.Label(), On: lp == cur})
	}
	return out
}

type wiringRow struct {
	Side      models.Side
	On        *planner.LevelPlan
	Options   []ioOption
	Here      int // ports wired on this level
	In, Out   int
	Overrides string // "N10, N11 → L39"
}

// ioCell is one port of the selected position, on the floor or on the wall.
type ioCell struct {
	Port     models.Port
	P        *planner.PortPlan
	Opening  planner.Opening
	Here     bool
	Href     string
	Selected bool
}

// ioConn is one wall opening of the level that something goes through.
type ioConn struct {
	Port    models.Port
	Wall    string
	Opening planner.Opening
	P       *planner.PortPlan
	Other   string
	Href    string
}

type ioView struct {
	base
	L       *planner.LevelPlan
	Form    levelForm
	URL     string
	Others  []*planner.LevelPlan
	Wiring  []wiringRow
	Side    models.Side
	Sides   []pickTab
	Facing  string
	EndL    models.Side
	EndR    models.Side
	Wall    []mapPos
	Pos     int
	PosOn   *planner.LevelPlan
	PosOpts []ioOption
	Floor   []ioCell
	WallPos []ioCell
	Sel     ioCell
	SelWall string
	Back    string
	Conns   []ioConn
	In, Out int
	Ports   int
	InRate  float64
}

func (a *App) renderIO(c *gin.Context, status int, f *models.Factory, p *planner.Plan, lp *planner.LevelPlan, errMsg string) {
	lv := lp.Level
	v := ioView{
		base: base{Title: levelCode(lv.Number) + " " + lv.Name + " · " + f.Name, Nav: "levels", Factory: f, Plan: p, Error: errMsg},
		L:    lp,
		Form: levelForm{Kind: models.KindIO, Number: lv.Number, Name: lv.Name, Status: lv.Status, Notes: lv.Notes},
		URL:  levelURL(f.ID, lv.ID),
	}
	for _, o := range p.IO {
		if o != lp {
			v.Others = append(v.Others, o)
		}
	}

	// which ports reach the wall here, and what goes through
	counts := map[models.Side][3]int{}
	for _, pt := range p.WiredPorts(lp) {
		c := counts[pt.Side]
		c[0]++
		v.Ports++
		pp := p.Port(pt)
		switch pp.Opening() {
		case planner.OpeningIn:
			c[1]++
			v.In++
			v.InRate += pp.Supply
			v.Conns = append(v.Conns, ioConn{Port: pt, Opening: planner.OpeningIn, P: pp, Other: "→ " + readersText(pp)})
		case planner.OpeningOut:
			c[2]++
			v.Out++
			v.Conns = append(v.Conns, ioConn{Port: pt, Opening: planner.OpeningOut, P: pp, Other: shortSourceOr(pp) + " → outside"})
		}
		counts[pt.Side] = c
	}
	for _, s := range models.Sides {
		if f.Positions(s) == 0 {
			continue
		}
		on := p.SideWiredOn(s)
		row := wiringRow{Side: s, On: on, Options: ioOptions(p, on), Here: counts[s][0], In: counts[s][1], Out: counts[s][2]}
		if ov := p.Overrides(s); len(ov) > 0 {
			var codes []string
			for _, i := range ov {
				codes = append(codes, fmt.Sprintf("%s%d → %s", s, i, levelCode(p.WiredOn(s, i).Level.Number)))
			}
			row.Overrides = strings.Join(codes, ", ")
		}
		v.Wiring = append(v.Wiring, row)
	}

	// selected wall, position and slot
	v.Side = models.Side(strings.ToUpper(c.Query("side")))
	if f.Positions(v.Side) == 0 {
		// the first side with an opening in use, else the first side
		v.Side = ""
		for _, s := range models.Sides {
			if f.Positions(s) > 0 && v.Side == "" {
				v.Side = s
			}
		}
		for _, s := range models.Sides {
			if counts[s][1]+counts[s][2] > 0 {
				v.Side = s
				break
			}
		}
	}
	if v.Side == "" {
		a.r.Page(c, status, "io", v)
		return
	}
	s := v.Side
	v.Pos, _ = strconv.Atoi(c.Query("pos"))
	if v.Pos < 1 || v.Pos > f.Positions(s) {
		v.Pos = 1
	}
	slot := models.Slot(strings.ToUpper(c.Query("slot")))
	if !slot.Valid() {
		slot = models.SlotHigherLeft
	}
	link := func(side models.Side, pos int, sl models.Slot) string {
		q := url.Values{}
		q.Set("side", string(side))
		if pos > 0 {
			q.Set("pos", strconv.Itoa(pos))
		}
		if sl != "" {
			q.Set("slot", string(sl))
		}
		return v.URL + "?" + q.Encode() + "#wall"
	}
	v.Back = link(s, v.Pos, slot)
	for _, side := range models.Sides {
		if f.Positions(side) > 0 {
			v.Sides = append(v.Sides, pickTab{Key: string(side), Label: fmt.Sprintf("%s · %d", side.Name(), counts[side][1]+counts[side][2]), On: side == s, URL: link(side, 0, "")})
		}
	}
	v.Facing = outsideNote(f, s)
	v.EndL, v.EndR = models.OutsideLeft(s), models.OutsideRight(s)
	n := f.Positions(s)
	for _, i := range outsidePositions(f, s) {
		mp := mapPos{Number: i}
		if i == 1 || i == n || i%5 == 0 {
			mp.Label = strconv.Itoa(i)
		}
		here := p.WiredOn(s, i) == lp
		for _, sl := range models.OutsideSlots {
			pt := models.Port{Side: s, Position: i, Slot: sl}
			mp.Slots = append(mp.Slots, wallSlot(p, pt, here, link(s, i, sl), i == v.Pos && sl == slot))
		}
		v.Wall = append(v.Wall, mp)
	}

	v.PosOn = p.WiredOn(s, v.Pos)
	v.PosOpts = ioOptions(p, v.PosOn)
	cell := func(sl models.Slot) ioCell {
		pt := models.Port{Side: s, Position: v.Pos, Slot: sl}
		pp := p.Port(pt)
		return ioCell{Port: pt, P: pp, Opening: pp.Opening(), Here: v.PosOn == lp, Href: link(s, v.Pos, sl), Selected: sl == slot}
	}
	for _, sl := range models.Slots {
		v.Floor = append(v.Floor, cell(sl))
	}
	for _, sl := range models.OutsideSlots {
		v.WallPos = append(v.WallPos, cell(sl))
	}
	v.Sel = cell(slot)
	v.SelWall = fmt.Sprintf("%s%d · %s, seen from outside", s, v.Pos, models.WallSlot(slot).Name())

	for i := range v.Conns {
		cn := &v.Conns[i]
		cn.Wall = fmt.Sprintf("%s%d · %s", cn.Port.Side, cn.Port.Position, models.WallSlot(cn.Port.Slot).Name())
		cn.Href = link(cn.Port.Side, cn.Port.Position, cn.Port.Slot)
	}
	a.r.Page(c, status, "io", v)
}

// wallSlot draws one opening of the wall strip.
func wallSlot(p *planner.Plan, pt models.Port, here bool, href string, selected bool) mapSlot {
	pp := p.Port(pt)
	ms := mapSlot{Port: pt, Href: href, Fill: colorFree, Border: colorLine, Selected: selected}
	wall := fmt.Sprintf("%s, seen %s from outside", pt, models.WallSlot(pt.Slot).Name())
	switch {
	case !here:
		ms.Class = "elsewhere"
		on := p.WiredOn(pt.Side, pt.Position)
		ms.Title = wall + " — wired on " + levelCode(on.Level.Number)
	case pp.Opening() != planner.OpeningIdle && pp.Item != nil:
		ms.Fill, ms.Border = pp.Item.Color(), pp.Item.Color()
		ms.Title = wall + " — " + pp.Opening().Label() + ": " + pp.Item.Name
	case pp.Opening() == planner.OpeningOut:
		ms.Border, ms.Dashed = colorAlert, true
		ms.Title = wall + " — exported, but nothing writes to it"
	case pp != nil && pp.Item != nil:
		ms.Class = "idle"
		ms.Border = pp.Item.Color()
		ms.Title = wall + " — idle, " + pp.Item.Name + " stays inside"
	default:
		ms.Title = wall + " — free"
	}
	return ms
}

func readersText(pp *planner.PortPlan) string {
	var out []string
	for _, r := range pp.Readers {
		out = append(out, levelCode(r.Level.Level.Number))
	}
	if len(out) == 0 {
		return "no reader yet"
	}
	return strings.Join(out, ", ")
}

func shortSourceOr(pp *planner.PortPlan) string {
	if s := shortSource(pp); s != "" {
		return s
	}
	return "nothing"
}

// safeBack keeps a redirect inside the factory.
func safeBack(c *gin.Context, f *models.Factory) string {
	back := c.PostForm("back")
	prefix := fmt.Sprintf("/factories/%d", f.ID)
	if back == prefix || strings.HasPrefix(back, prefix+"/") || strings.HasPrefix(back, prefix+"?") {
		return back
	}
	return prefix
}

// setWiring wires a side (position 0) or one position on an I/O level.
func (a *App) setWiring(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	side := models.Side(strings.ToUpper(c.PostForm("side")))
	pos, err := formInt(c, "position", 0)
	lid, err2 := strconv.ParseUint(c.PostForm("level"), 10, 64)
	lp := p.Level(uint(lid))
	if f.Positions(side) == 0 || err != nil || pos < 0 || pos > f.Positions(side) || err2 != nil || lp == nil || !lp.IsIO() {
		c.String(http.StatusUnprocessableEntity, "Pick a side, a position and an I/O level.")
		return
	}
	tx := a.db.Where("factory_id = ? AND side = ? AND position = ?", f.ID, side, pos).Delete(&models.Wiring{})
	if tx.Error != nil {
		a.fail(c, tx.Error)
		return
	}
	// a position wired like its side needs no rule of its own
	if pos == 0 || lp != p.SideWiredOn(side) {
		if err := a.db.Create(&models.Wiring{FactoryID: f.ID, Side: side, Position: pos, LevelID: lp.Level.ID}).Error; err != nil {
			a.fail(c, err)
			return
		}
	}
	redirect(c, safeBack(c, f))
}

func (a *App) createExport(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	pt, err := models.ParsePort(c.PostForm("port"))
	if err != nil || !f.HasPort(pt) {
		c.String(http.StatusUnprocessableEntity, "Pick a port of this factory.")
		return
	}
	if pp := p.Port(pt); pp == nil || pp.Export == nil {
		ex := models.Export{FactoryID: f.ID, Port: pt, Note: strings.TrimSpace(c.PostForm("note"))}
		if err := a.db.Create(&ex).Error; err != nil {
			a.fail(c, err)
			return
		}
	}
	redirect(c, safeBack(c, f))
}

func (a *App) deleteExport(c *gin.Context) {
	f, _, ok := a.factory(c)
	if !ok {
		return
	}
	id, ok := paramID(c, "eid")
	if !ok {
		a.notFound(c)
		return
	}
	if err := a.db.Where("factory_id = ?", f.ID).Delete(&models.Export{}, id).Error; err != nil {
		a.fail(c, err)
		return
	}
	redirect(c, safeBack(c, f))
}
