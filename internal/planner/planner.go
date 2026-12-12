// Package planner turns a factory's levels and feeds into flows: what each
// port carries, who writes and reads it, the balance, and what is wrong.
// It is pure: no database, no HTTP.
package planner

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/henyxia/satisfactory-megafactory/internal/catalog"
	"github.com/henyxia/satisfactory-megafactory/internal/models"
)

const epsilon = 1e-6

type Plan struct {
	Factory *models.Factory
	BeltCap float64
	Levels  []*LevelPlan // top floor first
	Feeds   []*FeedPlan
	Exports []*ExportPlan
	IO      []*LevelPlan // I/O levels, lowest first
	Ports   map[models.Port]*PortPlan
	Issues  []Issue
	wiring  map[wireKey]*LevelPlan
}

type LevelPlan struct {
	Level      *models.Level
	Recipe     *models.Recipe // nil when the recipe is unknown
	Inputs     []*Flow
	Outputs    []*Flow
	Efficiency float64 // 0-1, limited by short inputs
	Issues     []Issue
}

// Label is "L9 · Modular Frame".
func (l *LevelPlan) Label() string { return fmt.Sprintf("L%d · %s", l.Level.Number, l.Level.Name) }

// Flow is one recipe ingredient (input) or product (output) of a level.
type Flow struct {
	Binding *models.LevelPort
	Item    *models.Item
	Rate    float64
	Port    *PortPlan // nil when not assigned
}

type FeedPlan struct {
	Feed   *models.Feed
	Recipe *models.Recipe
	Item   *models.Item
	Tier   int
	Purity models.Purity
	Rate   float64
}

// Label is "Feed · 1× Miner Mk3, pure, 162.5%".
func (f *FeedPlan) Label() string {
	s := fmt.Sprintf("Feed · %d× Miner Mk%d, %s", f.Feed.Miners, f.Tier, f.Purity)
	if math.Abs(f.Feed.Clock-100) > epsilon {
		s += ", " + FormatPercent(f.Feed.Clock)
	}
	return s
}

// Source writes items into a port: a level output or a feed.
type Source struct {
	Level *LevelPlan
	Feed  *FeedPlan
	Rate  float64
}

func (s Source) Label() string {
	if s.Feed != nil {
		return s.Feed.Label()
	}
	return s.Level.Label()
}

// Reader is a level input reading from a port.
type Reader struct {
	Level *LevelPlan
	Flow  *Flow
}

type PortPlan struct {
	Port    models.Port
	Item    *models.Item // what the source writes; nil without source
	Sources []Source
	Supply  float64
	Readers []Reader
	Demand  float64
	Export  *ExportPlan // the port leaves the building through its wall opening
}

func (p *PortPlan) HasSource() bool  { return len(p.Sources) > 0 }
func (p *PortPlan) Balance() float64 { return p.Supply - p.Demand }

// Spare is what is left for one more reader.
func (p *PortPlan) Spare() float64 { return math.Max(0, p.Balance()) }

// Load is the belt usage, 0-1+, for the busiest of supply and demand.
func (p *PortPlan) Load(beltCap float64) float64 {
	if beltCap <= 0 {
		return 0
	}
	return math.Max(p.Supply, p.Demand) / beltCap
}

// SourceLabel describes the first source, or "" without one.
func (p *PortPlan) SourceLabel() string {
	if len(p.Sources) == 0 {
		return ""
	}
	return p.Sources[0].Label()
}

// FeedSource returns the feed writing to the port, if any.
func (p *PortPlan) FeedSource() *FeedPlan {
	for _, s := range p.Sources {
		if s.Feed != nil {
			return s.Feed
		}
	}
	return nil
}

// IsEndProduct tells whether a level output leaves the building unread.
func (p *PortPlan) IsEndProduct() bool {
	return len(p.Readers) == 0 && len(p.Sources) == 1 && p.Sources[0].Level != nil
}

// Build computes the plan of a factory.
func Build(f *models.Factory, cat *catalog.Catalog) *Plan {
	p := &Plan{Factory: f, BeltCap: f.BeltCapacity(), Ports: map[models.Port]*PortPlan{}}

	for i := range f.Feeds {
		fd := &f.Feeds[i]
		fp := &FeedPlan{Feed: fd, Recipe: cat.Recipe(fd.RecipeSlug)}
		if fp.Recipe != nil && len(fp.Recipe.Output) > 0 {
			out := fp.Recipe.Output[0]
			fp.Item = cat.Item(out.ItemID)
			fp.Tier = fp.Recipe.ProducedIn.MinerTier()
			fp.Purity = fp.Recipe.MinerPurity()
			fp.Rate = fp.Recipe.PerMinute(out.Qt) * float64(fd.Miners) * fd.Clock / 100
		}
		p.Feeds = append(p.Feeds, fp)
		if !fd.Port.IsZero() && fp.Item != nil {
			pp := p.port(fd.Port)
			pp.Sources = append(pp.Sources, Source{Feed: fp, Rate: fp.Rate})
			pp.Supply += fp.Rate
			if pp.Item == nil {
				pp.Item = fp.Item
			}
		}
	}

	levels := make([]*models.Level, len(f.Levels))
	for i := range f.Levels {
		levels[i] = &f.Levels[i]
	}
	sort.SliceStable(levels, func(i, j int) bool { return levels[i].Number > levels[j].Number })

	for _, lv := range levels {
		lp := &LevelPlan{Level: lv, Efficiency: 1}
		p.Levels = append(p.Levels, lp)
		if lv.IsIO() {
			p.IO = append([]*LevelPlan{lp}, p.IO...)
			continue
		}
		lp.Recipe = cat.Recipe(lv.RecipeSlug)
		scale := float64(lv.Machines) * lv.Clock / 100
		for i := range lv.Ports {
			b := &lv.Ports[i]
			fl := &Flow{Binding: b, Item: cat.Item(b.ItemID)}
			if fl.Item == nil {
				fl.Item = &models.Item{ID: b.ItemID, Name: fmt.Sprintf("Item #%d", b.ItemID)}
			}
			if lp.Recipe != nil {
				fl.Rate = lp.Recipe.PerMinute(recipeQt(lp.Recipe, b.Direction, b.ItemID)) * scale
			}
			if b.Direction == models.DirectionOut {
				lp.Outputs = append(lp.Outputs, fl)
				if !b.Port.IsZero() {
					pp := p.port(b.Port)
					fl.Port = pp
					pp.Sources = append(pp.Sources, Source{Level: lp, Rate: fl.Rate})
					pp.Supply += fl.Rate
					if pp.Item == nil {
						pp.Item = fl.Item
					}
				}
			} else {
				lp.Inputs = append(lp.Inputs, fl)
			}
		}
	}
	for _, lp := range p.Levels {
		for _, fl := range lp.Inputs {
			if fl.Binding.Port.IsZero() {
				continue
			}
			pp := p.port(fl.Binding.Port)
			fl.Port = pp
			pp.Readers = append(pp.Readers, Reader{Level: lp, Flow: fl})
			pp.Demand += fl.Rate
		}
	}
	p.buildIO()
	p.findIssues()
	return p
}

func recipeQt(r *models.Recipe, d models.Direction, item uint) uint {
	if d == models.DirectionOut {
		for _, o := range r.Output {
			if o.ItemID == item {
				return o.Qt
			}
		}
		return 0
	}
	for _, in := range r.Input {
		if in.ItemID == item {
			return in.Qt
		}
	}
	return 0
}

func (p *Plan) port(pt models.Port) *PortPlan {
	pp := p.Ports[pt]
	if pp == nil {
		pp = &PortPlan{Port: pt}
		p.Ports[pt] = pp
	}
	return pp
}

// Port returns the plan of a port, or nil when nothing uses it.
func (p *Plan) Port(pt models.Port) *PortPlan { return p.Ports[pt] }

// UsedPorts lists the ports with a source or a reader, in display order.
func (p *Plan) UsedPorts() []*PortPlan {
	out := make([]*PortPlan, 0, len(p.Ports))
	for _, pp := range p.Ports {
		out = append(out, pp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Port.Less(out[j].Port) })
	return out
}

// FreePorts lists the factory ports nothing writes to, in display order.
func (p *Plan) FreePorts() []models.Port {
	var out []models.Port
	for _, pt := range p.Factory.AllPorts() {
		if pp := p.Ports[pt]; pp == nil || !pp.HasSource() {
			out = append(out, pt)
		}
	}
	return out
}

// EndProducts lists level outputs that no level reads.
func (p *Plan) EndProducts() []*PortPlan {
	var out []*PortPlan
	for _, pp := range p.UsedPorts() {
		if pp.IsEndProduct() {
			out = append(out, pp)
		}
	}
	return out
}

// Level returns the plan of a level by id, or nil.
func (p *Plan) Level(id uint) *LevelPlan {
	for _, l := range p.Levels {
		if l.Level.ID == id {
			return l
		}
	}
	return nil
}

// RawInput sums the feeds, per item.
func (p *Plan) RawInput() (total float64, byItem []ItemRate) {
	idx := map[uint]int{}
	for _, f := range p.Feeds {
		if f.Item == nil || f.Feed.Port.IsZero() {
			continue
		}
		total += f.Rate
		if i, ok := idx[f.Item.ID]; ok {
			byItem[i].Rate += f.Rate
			continue
		}
		idx[f.Item.ID] = len(byItem)
		byItem = append(byItem, ItemRate{Item: f.Item, Rate: f.Rate})
	}
	return total, byItem
}

type ItemRate struct {
	Item *models.Item
	Rate float64
}

// Candidate is a port a level input could read from.
type Candidate struct {
	Port *PortPlan
	Fits bool    // spare covers the need
	Left float64 // spare after this reader
}

// Suggest lists the ports carrying an item, best fit first. A port the
// flow already reads is counted as if the flow did not read it.
func (p *Plan) Suggest(fl *Flow) []Candidate {
	var out []Candidate
	for _, pp := range p.UsedPorts() {
		if pp.Item == nil || pp.Item.ID != fl.Item.ID || len(pp.Sources) != 1 {
			continue
		}
		spare := pp.Balance()
		if fl.Port == pp {
			spare += fl.Rate
		}
		out = append(out, Candidate{Port: pp, Fits: spare+epsilon >= fl.Rate, Left: spare - fl.Rate})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Fits != out[j].Fits {
			return out[i].Fits
		}
		if out[i].Fits {
			return out[i].Left < out[j].Left
		}
		return out[i].Left > out[j].Left
	})
	return out
}

// FormatRate prints a rate without needless decimals and with thousands
// separators: 1,200, 7.5, 0.25.
func FormatRate(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	var s string
	if math.Abs(v-math.Round(v)) < 0.005 {
		s = fmt.Sprintf("%.0f", math.Round(v))
	} else {
		s = strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", v), "0"), ".")
	}
	whole, frac, _ := strings.Cut(s, ".")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "," + whole[i:]
	}
	if frac != "" {
		whole += "." + frac
	}
	if neg {
		return "-" + whole
	}
	return whole
}

// FormatSigned prints a balance: +150, −120, 0.
func FormatSigned(v float64) string {
	switch {
	case v > 0.005:
		return "+" + FormatRate(v)
	case v < -0.005:
		return "−" + FormatRate(-v)
	}
	return "0"
}

// FormatPercent prints 162.5%.
func FormatPercent(v float64) string { return FormatRate(v) + "%" }
