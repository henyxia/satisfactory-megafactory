package planner

import (
	"fmt"

	"github.com/henyxia/satisfactory-megafactory/internal/models"
)

// ExportPlan is a port whose items leave the building through the wall.
type ExportPlan struct {
	Export *models.Export
	Port   *PortPlan
}

// Opening is what a port's wall opening does on its I/O level.
type Opening string

const (
	OpeningIn   Opening = "in"   // a feed comes in
	OpeningOut  Opening = "out"  // an export goes out
	OpeningIdle Opening = "idle" // the item stays between levels, or the port is free
)

func (o Opening) Label() string {
	switch o {
	case OpeningIn:
		return "↓ In"
	case OpeningOut:
		return "↑ Out"
	}
	return "Idle"
}

// Opening tells what the port's wall opening does.
func (p *PortPlan) Opening() Opening {
	if p == nil {
		return OpeningIdle
	}
	if p.FeedSource() != nil {
		return OpeningIn
	}
	if p.Export != nil {
		return OpeningOut
	}
	return OpeningIdle
}

// IsIO tells whether this is an I/O level.
func (l *LevelPlan) IsIO() bool { return l.Level.IsIO() }

type wireKey struct {
	Side     models.Side
	Position int // 0: the whole side
}

func (p *Plan) buildIO() {
	f := p.Factory
	for i := range f.Exports {
		ex := &f.Exports[i]
		ep := &ExportPlan{Export: ex}
		p.Exports = append(p.Exports, ep)
		if !ex.Port.IsZero() {
			ep.Port = p.port(ex.Port)
			if ep.Port.Export == nil {
				ep.Port.Export = ep
			}
		}
	}
	p.wiring = map[wireKey]*LevelPlan{}
	for _, w := range f.Wirings {
		if lp := p.Level(w.LevelID); lp != nil && lp.IsIO() && w.Side.Valid() {
			p.wiring[wireKey{w.Side, w.Position}] = lp
		}
	}
}

// WiredOn returns the I/O level where a position reaches the wall: its own
// rule, else its side's, else the lowest I/O level. Nil without I/O level.
func (p *Plan) WiredOn(s models.Side, position int) *LevelPlan {
	if lp := p.wiring[wireKey{s, position}]; lp != nil && position > 0 {
		return lp
	}
	return p.SideWiredOn(s)
}

// SideWiredOn returns the I/O level a whole side is wired on by default.
func (p *Plan) SideWiredOn(s models.Side) *LevelPlan {
	if lp := p.wiring[wireKey{s, 0}]; lp != nil {
		return lp
	}
	if len(p.IO) > 0 {
		return p.IO[0]
	}
	return nil
}

// Overrides lists the positions of a side wired apart from the side's rule.
func (p *Plan) Overrides(s models.Side) []int {
	var out []int
	for i := 1; i <= p.Factory.Positions(s); i++ {
		if lp := p.wiring[wireKey{s, i}]; lp != nil && lp != p.SideWiredOn(s) {
			out = append(out, i)
		}
	}
	return out
}

// WiredPorts lists the ports that reach the wall on an I/O level.
func (p *Plan) WiredPorts(lp *LevelPlan) []models.Port {
	var out []models.Port
	for _, pt := range p.Factory.AllPorts() {
		if p.WiredOn(pt.Side, pt.Position) == lp {
			out = append(out, pt)
		}
	}
	return out
}

func (p *Plan) findIOIssues() {
	var feeds, exports int
	for _, fp := range p.Feeds {
		if !fp.Feed.Port.IsZero() {
			feeds++
		}
	}
	for _, ep := range p.Exports {
		if ep.Port == nil {
			continue
		}
		exports++
		pp := ep.Port
		if !p.Factory.HasPort(pp.Port) {
			p.addIssue(Issue{Kind: IssueOutOfRange, Port: pp.Port,
				Title:  fmt.Sprintf("%s no longer exists.", pp.Port),
				Detail: fmt.Sprintf("It is exported. The factory has %d positions on the %s side.", p.Factory.Positions(pp.Port.Side), pp.Port.Side.Name())})
		}
		if pp.Export != ep {
			p.addIssue(Issue{Kind: IssueOpeningConflict, Port: pp.Port,
				Title:  fmt.Sprintf("%s is exported twice.", pp.Port),
				Detail: "Remove one of the exports."})
			continue
		}
		switch {
		case pp.FeedSource() != nil:
			p.addIssue(Issue{Kind: IssueOpeningConflict, Port: pp.Port,
				Title:  fmt.Sprintf("%s both takes in a feed and exports.", pp.Port),
				Detail: "A wall opening goes one way. Remove the feed or the export."})
		case !pp.HasSource():
			p.addIssue(Issue{Kind: IssueNoSource, Port: pp.Port,
				Title:  fmt.Sprintf("Nothing writes to %s.", pp.Port),
				Detail: "It is exported, but no level writes to it."})
		}
	}
	if len(p.IO) == 0 && feeds+exports > 0 {
		p.addIssue(Issue{Kind: IssueNoIOLevel,
			Title:  "No I/O level.",
			Detail: fmt.Sprintf("Feeds and exports reach the wall on an I/O level: %d %s and %d %s have none. Add an I/O level.", feeds, plural(feeds, "feed", "feeds"), exports, plural(exports, "export", "exports"))})
	}
}
