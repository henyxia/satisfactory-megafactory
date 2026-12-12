package web

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/planner"
)

// bandsThreshold is the side length above which the overview draws one band
// per side instead of the square map.
const bandsThreshold = 16

// highlight fades every port but issues, free ports or one item.
type highlight struct {
	Kind string // "", issues, free, item
	Item uint
}

func parseHighlight(s string) highlight {
	switch {
	case s == "issues" || s == "free":
		return highlight{Kind: s}
	case strings.HasPrefix(s, "item-"):
		if id, err := strconv.ParseUint(strings.TrimPrefix(s, "item-"), 10, 64); err == nil {
			return highlight{Kind: "item", Item: uint(id)}
		}
	}
	return highlight{}
}

func (h highlight) String() string {
	if h.Kind == "item" {
		return fmt.Sprintf("item-%d", h.Item)
	}
	return h.Kind
}

func (h highlight) dims(p models.Port, pp *planner.PortPlan, issues map[models.Port]bool) bool {
	switch h.Kind {
	case "issues":
		return !issues[p]
	case "free":
		return pp != nil && pp.HasSource()
	case "item":
		return pp == nil || pp.Item == nil || pp.Item.ID != h.Item
	}
	return false
}

// ovQuery is the state of the overview kept in its URL: the selected port,
// the layout (only when chosen) and the highlight.
type ovQuery struct {
	FID     uint
	Port    string
	Layout  string
	Outside string // sides drawn as seen from outside, e.g. "NE"
	hl      highlight
}

// parseSides keeps the valid side letters, in N E S W order.
func parseSides(s string) string {
	s = strings.ToUpper(s)
	out := ""
	for _, side := range models.Sides {
		if strings.Contains(s, string(side)) {
			out += string(side)
		}
	}
	return out
}

// IsOutside tells whether a band is drawn as seen from outside.
func (q ovQuery) IsOutside(s models.Side) bool { return strings.Contains(q.Outside, string(s)) }

// WithOutside is the URL drawing one band as seen from outside, or not.
func (q ovQuery) WithOutside(s models.Side, on bool) string {
	rest := strings.ReplaceAll(q.Outside, string(s), "")
	if on {
		rest += string(s)
	}
	q.Outside = parseSides(rest)
	return q.url()
}

// AllOutside is the URL drawing every band as seen from outside, or none.
func (q ovQuery) AllOutside(on bool) string {
	q.Outside = ""
	if on {
		q.Outside = "NESW"
	}
	return q.url()
}

func (q ovQuery) url() string {
	v := url.Values{}
	if q.Port != "" {
		v.Set("port", q.Port)
	}
	if q.Layout != "" {
		v.Set("layout", q.Layout)
	}
	if s := q.hl.String(); s != "" {
		v.Set("hl", s)
	}
	if q.Outside != "" {
		v.Set("outside", q.Outside)
	}
	u := fmt.Sprintf("/factories/%d", q.FID)
	if len(v) > 0 {
		u += "?" + v.Encode()
	}
	return u
}

// WithPort is the URL selecting another port.
func (q ovQuery) WithPort(p models.Port) string { q.Port = p.Key(); return q.url() }

// WithLayout is the URL switching layout.
func (q ovQuery) WithLayout(l string) string { q.Layout = l; return q.url() }

// Toggle is the URL turning a highlight on, or off when it is on already.
func (q ovQuery) Toggle(h string) string {
	if q.hl.String() == h {
		q.hl = highlight{}
	} else {
		q.hl = parseHighlight(h)
	}
	return q.url()
}

// NoHL is the URL without highlight.
func (q ovQuery) NoHL() string { q.hl = highlight{}; return q.url() }

// HL is the current highlight, as in the URL.
func (q ovQuery) HL() string { return q.hl.String() }

// band is one side of the factory drawn as a strip: 1 → n left to right,
// or as seen from outside (positions in wall order, slots mirrored).
type band struct {
	Side      models.Side
	Name      string
	Note      string
	Used      int
	Total     int
	Pct       int
	Positions []mapPos
	FocusURL  string
	Outside   bool
	NumURL    string
	OutURL    string
	EndL      models.Side
	EndR      models.Side
}

func buildBands(f *models.Factory, plan *planner.Plan, style slotStyle, q ovQuery) []band {
	var out []band
	for _, s := range models.Sides {
		n := f.Positions(s)
		if n == 0 {
			continue
		}
		b := band{Side: s, Name: s.Name(), Total: 4 * n, Outside: q.IsOutside(s),
			Note:     fmt.Sprintf("position 1 at the %s end · slots HL HR / LL LR", strings.ToLower(models.StartCorner(s, f.Numbering(s)).Name())),
			FocusURL: fmt.Sprintf("/factories/%d/sides/%s", f.ID, s),
			NumURL:   q.WithOutside(s, false), OutURL: q.WithOutside(s, true),
			EndL: models.StartCorner(s, f.Numbering(s)), EndR: models.EndCorner(s, f.Numbering(s))}
		order, slots := make([]int, n), models.Slots
		for i := range order {
			order[i] = i + 1
		}
		if b.Outside {
			order, slots = outsidePositions(f, s), models.OutsideSlots
			b.Note = outsideNote(f, s) + " · slots mirrored: HR HL / LR LL"
			b.FocusURL += "?view=outside"
			b.EndL, b.EndR = models.OutsideLeft(s), models.OutsideRight(s)
		}
		for _, i := range order {
			mp := mapPos{Number: i}
			if i == 1 || i == n || i%5 == 0 {
				mp.Label = strconv.Itoa(i)
			}
			for _, sl := range slots {
				p := models.Port{Side: s, Position: i, Slot: sl}
				pp := plan.Port(p)
				if pp != nil && pp.HasSource() {
					b.Used++
				}
				ms := style(p, pp)
				ms.Port = p
				mp.Slots = append(mp.Slots, ms)
			}
			b.Positions = append(b.Positions, mp)
		}
		b.Pct = 100 * b.Used / b.Total
		out = append(out, b)
	}
	return out
}

// compassSide tells which way numbers grow on a side, seen from above.
type compassSide struct {
	Side  models.Side
	Arrow string
}

func compass(f *models.Factory) map[string]compassSide {
	out := map[string]compassSide{}
	for _, s := range models.Sides {
		rev := models.ScreenReversed(s, f.Numbering(s))
		arrow := "→"
		switch {
		case (s == models.SideNorth || s == models.SideSouth) && rev:
			arrow = "←"
		case s == models.SideEast || s == models.SideWest:
			arrow = "↓"
			if rev {
				arrow = "↑"
			}
		}
		out[string(s)] = compassSide{Side: s, Arrow: arrow}
	}
	return out
}

type legendItem struct {
	Item  *models.Item
	Count int
	Key   string
	On    bool
}

func buildLegend(p *planner.Plan, hl highlight) []legendItem {
	idx := map[uint]int{}
	var out []legendItem
	for _, pp := range p.UsedPorts() {
		if pp.Item == nil || !pp.HasSource() {
			continue
		}
		if i, ok := idx[pp.Item.ID]; ok {
			out[i].Count++
			continue
		}
		idx[pp.Item.ID] = len(out)
		out = append(out, legendItem{Item: pp.Item, Count: 1, Key: fmt.Sprintf("item-%d", pp.Item.ID), On: hl.Kind == "item" && hl.Item == pp.Item.ID})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Item.Name < out[j].Item.Name
	})
	return out
}

func issuePorts(p *planner.Plan) map[models.Port]bool {
	m := map[models.Port]bool{}
	for _, i := range p.Issues {
		if !i.Port.IsZero() {
			m[i.Port] = true
		}
	}
	return m
}

type overviewView struct {
	base
	S        summary
	Q        ovQuery
	Bands    []band
	Map      portMap
	Compass  map[string]compassSide
	Legend   []legendItem // top items, as chips
	Others   []legendItem // the rest, in a dropdown
	Selected models.Port
	Detail   *planner.PortPlan
	Exists   bool // the selected port is on the factory
	Issue    string
	Free     int
	Slot     int // px, bands
	Issues   int // ports with an issue
}

func (v overviewView) IsBands() bool { return v.Bands != nil }

func (a *App) overview(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	q := ovQuery{FID: f.ID, hl: parseHighlight(c.Query("hl")), Outside: parseSides(c.Query("outside"))}
	if l := c.Query("layout"); l == "bands" || l == "square" {
		q.Layout = l
	}
	v := overviewView{base: base{Title: f.Name, Nav: "overview", Factory: f, Plan: p}, S: summarize(p), Compass: compass(f), Free: len(p.FreePorts())}
	if sel, err := models.ParsePort(c.Query("port")); err == nil {
		v.Selected = sel
	} else if len(p.Issues) > 0 && !p.Issues[0].Port.IsZero() {
		v.Selected = p.Issues[0].Port
	} else if used := p.UsedPorts(); len(used) > 0 {
		v.Selected = used[0].Port
	}
	q.Port = v.Selected.Key()
	v.Q = q
	v.Detail = p.Port(v.Selected)
	v.Exists = f.HasPort(v.Selected)
	for _, i := range p.Issues {
		if i.Port == v.Selected {
			v.Issue = i.Title
			break
		}
	}
	issues := issuePorts(p)
	style := overviewStyle(q, issues)
	bands := q.Layout == "bands" || (q.Layout == "" && f.MaxPositions() > bandsThreshold)
	v.Issues = len(issues)
	if bands {
		v.Bands = buildBands(f, p, style, q)
		v.Slot = min(12, max(6, (960/max(1, f.MaxPositions())-6)/2))
	} else {
		v.Map = buildMap(f, p, 440, style)
	}
	legend := buildLegend(p, q.hl)
	if len(legend) > 7 {
		v.Legend, v.Others = legend[:7], legend[7:]
	} else {
		v.Legend = legend
	}
	a.r.Page(c, http.StatusOK, "overview", v)
}

// sideCell is one slot in the side focus table.
type sideCell struct {
	Port  models.Port
	P     *planner.PortPlan
	Flow  string // "L1 → L2, L3" or "Feed → L1"
	Issue string
	Dim   bool
}

type sideRow struct {
	Position int
	Cells    []sideCell
}

type sideBlock struct {
	Label     string
	URL       string
	On        bool
	Positions []mapPos
}

type sideView struct {
	base
	Side    models.Side
	Note    string
	Used    int
	Total   int
	Sides   []pickTab
	Blocks  []sideBlock
	Filters []pickTab
	Rows    []sideRow
	Show    string
	Outside bool
	NumURL  string
	OutURL  string
	EndL    models.Side
	EndR    models.Side
	View    string // how the view reads
	Heads   []string
}

const sideBlockSize = 12

// side shows one side of the factory in detail: every slot of a block of
// positions with its item, rate, source and readers.
func (a *App) side(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	side := models.Side(strings.ToUpper(c.Param("side")))
	n := f.Positions(side)
	if !side.Valid() || n == 0 {
		a.notFound(c)
		return
	}
	from, _ := strconv.Atoi(c.Query("from"))
	if from < 1 || from > n {
		from = 1
	}
	from = (from-1)/sideBlockSize*sideBlockSize + 1
	show := c.Query("show")
	if show != "used" && show != "free" && show != "issues" {
		show = ""
	}
	outside := c.Query("view") == "outside"
	sideURL := fmt.Sprintf("/factories/%d/sides/%s", f.ID, side)
	linkView := func(from int, show string, outside bool) string {
		v := url.Values{}
		if from > 1 {
			v.Set("from", strconv.Itoa(from))
		}
		if show != "" {
			v.Set("show", show)
		}
		if outside {
			v.Set("view", "outside")
		}
		if len(v) == 0 {
			return sideURL
		}
		return sideURL + "?" + v.Encode()
	}
	link := func(from int, show string) string { return linkView(from, show, outside) }

	issueOf := map[models.Port]string{}
	for _, i := range p.Issues {
		if !i.Port.IsZero() && issueOf[i.Port] == "" {
			issueOf[i.Port] = i.Title
		}
	}
	v := sideView{base: base{Title: side.Name() + " side · " + f.Name, Nav: "overview", Factory: f, Plan: p},
		Side: side, Total: 4 * n, Show: show,
		Note: fmt.Sprintf("position 1 at the %s end", strings.ToLower(models.StartCorner(side, f.Numbering(side)).Name()))}
	for _, s := range models.Sides {
		if f.Positions(s) > 0 {
			u := fmt.Sprintf("/factories/%d/sides/%s", f.ID, s)
			if outside {
				u += "?view=outside"
			}
			v.Sides = append(v.Sides, pickTab{Key: string(s), Label: s.Name(), On: s == side, URL: u})
		}
	}
	used, free, flagged := 0, 0, 0
	for i := 1; i <= n; i++ {
		for _, sl := range models.Slots {
			pt := models.Port{Side: side, Position: i, Slot: sl}
			if pp := p.Port(pt); pp != nil && pp.HasSource() {
				used++
			} else {
				free++
			}
			if issueOf[pt] != "" {
				flagged++
			}
		}
	}
	v.Used = used
	v.Filters = []pickTab{
		{Label: "All positions", On: show == "", URL: link(from, "")},
		{Label: fmt.Sprintf("Used · %d", used), On: show == "used", URL: link(from, "used")},
		{Label: fmt.Sprintf("Free · %d", free), On: show == "free", URL: link(from, "free")},
		{Label: fmt.Sprintf("Issues · %d", flagged), On: show == "issues", URL: link(from, "issues")},
	}
	mini := func(pt models.Port, pp *planner.PortPlan) mapSlot {
		ms := mapSlot{Fill: colorFree, Border: colorLine}
		if pp != nil && pp.Item != nil {
			ms.Fill, ms.Border = pp.Item.Color(), pp.Item.Color()
		}
		return ms
	}
	v.Outside, v.NumURL, v.OutURL = outside, linkView(from, show, false), linkView(from, show, true)
	slots := models.Slots
	reversed := false
	v.EndL, v.EndR = models.StartCorner(side, f.Numbering(side)), models.EndCorner(side, f.Numbering(side))
	v.View = "Numbers ascending · floor order: HL HR above, LL LR below"
	v.Heads = []string{"HL · higher left", "HR · higher right", "LL · lower left", "LR · lower right"}
	if outside {
		slots, reversed = models.OutsideSlots, models.OutsideReversed(side, f.Numbering(side))
		v.EndL, v.EndR = models.OutsideLeft(side), models.OutsideRight(side)
		v.View = outsideNote(f, side) + " · slots mirrored: HR HL above, LR LL below"
		v.Heads = []string{"HR · seen top left", "HL · seen top right", "LR · seen bottom left", "LL · seen bottom right"}
	}
	for start := 1; start <= n; start += sideBlockSize {
		end := min(n, start+sideBlockSize-1)
		label := fmt.Sprintf("%d–%d", start, end)
		if reversed {
			label = fmt.Sprintf("%d–%d", end, start)
		}
		blk := sideBlock{Label: label, URL: link(start, show), On: start == from}
		for k := start; k <= end; k++ {
			i := k
			if reversed {
				i = start + end - k
			}
			mp := mapPos{Number: i}
			for _, sl := range slots {
				pt := models.Port{Side: side, Position: i, Slot: sl}
				mp.Slots = append(mp.Slots, mini(pt, p.Port(pt)))
			}
			blk.Positions = append(blk.Positions, mp)
		}
		v.Blocks = append(v.Blocks, blk)
	}
	if reversed {
		for i, j := 0, len(v.Blocks)-1; i < j; i, j = i+1, j-1 {
			v.Blocks[i], v.Blocks[j] = v.Blocks[j], v.Blocks[i]
		}
	}
	last := min(n, from+sideBlockSize-1)
	for k := from; k <= last; k++ {
		i := k
		if reversed {
			i = from + last - k
		}
		row := sideRow{Position: i}
		for _, sl := range slots {
			pt := models.Port{Side: side, Position: i, Slot: sl}
			pp := p.Port(pt)
			cell := sideCell{Port: pt, P: pp, Issue: issueOf[pt]}
			if pp != nil {
				cell.Flow = flowText(pp)
			}
			has := pp != nil && pp.HasSource()
			switch show {
			case "used":
				cell.Dim = !has
			case "free":
				cell.Dim = has
			case "issues":
				cell.Dim = cell.Issue == ""
			}
			row.Cells = append(row.Cells, cell)
		}
		v.Rows = append(v.Rows, row)
	}
	a.r.Page(c, http.StatusOK, "side", v)
}

// flowText is "L1 → L2, L3", "Feed → L1" or "nothing → L4".
func flowText(pp *planner.PortPlan) string {
	src := "nothing"
	if len(pp.Sources) > 0 {
		src = shortSource(pp)
		if src == "feed" {
			src = "Feed"
		}
	}
	var readers []string
	for _, r := range pp.Readers {
		readers = append(readers, levelCode(r.Level.Level.Number))
	}
	if len(readers) == 0 {
		return src + " → end product"
	}
	return src + " → " + strings.Join(readers, ", ")
}
