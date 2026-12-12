package planner

import (
	"fmt"
	"math"
	"sort"

	"github.com/henyxia/satisfactory-megafactory/internal/models"
)

type IssueKind string

const (
	IssueDuplicateSource IssueKind = "duplicate-source"
	IssueOutOfRange      IssueKind = "out-of-range"
	IssueNoRecipe        IssueKind = "no-recipe"
	IssueNoSource        IssueKind = "no-source"
	IssueItemMismatch    IssueKind = "item-mismatch"
	IssueShortSupply     IssueKind = "short-supply"
	IssueUnassigned      IssueKind = "unassigned"
	IssueOverCapacity    IssueKind = "over-capacity"
	IssueOpeningConflict IssueKind = "opening-conflict"
	IssueNoIOLevel       IssueKind = "no-io-level"
)

var issueOrder = map[IssueKind]int{
	IssueDuplicateSource: 0, IssueOutOfRange: 1, IssueNoRecipe: 2, IssueNoSource: 3,
	IssueItemMismatch: 4, IssueShortSupply: 5, IssueUnassigned: 6, IssueOverCapacity: 7,
	IssueOpeningConflict: 3, IssueNoIOLevel: 8,
}

// Issue is something that keeps the plan from working as drawn.
type Issue struct {
	Kind   IssueKind
	Port   models.Port // zero when about a level only
	Level  *LevelPlan  // the level to fix, if any
	Title  string
	Detail string
}

// Where is the short tag shown next to an issue: a port code or a level.
func (i Issue) Where() string {
	if !i.Port.IsZero() {
		return i.Port.String()
	}
	if i.Level != nil {
		return fmt.Sprintf("L%d", i.Level.Level.Number)
	}
	return ""
}

func (p *Plan) addIssue(i Issue) {
	p.Issues = append(p.Issues, i)
	if i.Level != nil {
		i.Level.Issues = append(i.Level.Issues, i)
	}
}

func (p *Plan) findIssues() {
	for _, pp := range p.UsedPorts() {
		if !p.Factory.HasPort(pp.Port) {
			for _, r := range pp.Readers {
				p.addIssue(Issue{Kind: IssueOutOfRange, Port: pp.Port, Level: r.Level,
					Title:  fmt.Sprintf("%s no longer exists.", pp.Port),
					Detail: fmt.Sprintf("%s reads it. The factory has %d positions on the %s side.", r.Level.Label(), p.Factory.Positions(pp.Port.Side), pp.Port.Side.Name())})
			}
			for _, s := range pp.Sources {
				p.addIssue(Issue{Kind: IssueOutOfRange, Port: pp.Port, Level: s.Level,
					Title:  fmt.Sprintf("%s no longer exists.", pp.Port),
					Detail: fmt.Sprintf("%s writes to it. The factory has %d positions on the %s side.", s.Label(), p.Factory.Positions(pp.Port.Side), pp.Port.Side.Name())})
			}
		}
		if len(pp.Sources) > 1 {
			var lvl *LevelPlan
			for _, s := range pp.Sources[1:] {
				if s.Level != nil {
					lvl = s.Level
				}
			}
			p.addIssue(Issue{Kind: IssueDuplicateSource, Port: pp.Port, Level: lvl,
				Title:  fmt.Sprintf("%d sources write to %s.", len(pp.Sources), pp.Port),
				Detail: fmt.Sprintf("Only one level or feed may write to a port: %s and %s.", pp.Sources[0].Label(), pp.Sources[1].Label())})
		}
		if !pp.HasSource() {
			for _, r := range pp.Readers {
				p.addIssue(Issue{Kind: IssueNoSource, Port: pp.Port, Level: r.Level,
					Title:  fmt.Sprintf("Nothing writes to %s.", pp.Port),
					Detail: fmt.Sprintf("%s reads %s %s of %s from it. Add a feed or a level output there.", r.Level.Label(), FormatRate(r.Flow.Rate), r.Flow.Item.Unit(), r.Flow.Item.Name)})
			}
			continue
		}
		mismatch := false
		for _, r := range pp.Readers {
			if r.Flow.Item.ID != pp.Item.ID {
				mismatch = true
				p.addIssue(Issue{Kind: IssueItemMismatch, Port: pp.Port, Level: r.Level,
					Title:  fmt.Sprintf("%s carries %s, not %s.", pp.Port, pp.Item.Name, r.Flow.Item.Name),
					Detail: fmt.Sprintf("%s reads %s from it.", r.Level.Label(), r.Flow.Item.Name)})
			}
		}
		if !mismatch && pp.Demand > pp.Supply+epsilon {
			var lvl *LevelPlan
			names := ""
			for i, r := range pp.Readers {
				if i == 0 {
					lvl = r.Level
					names = r.Level.Label()
				} else {
					names += ", " + r.Level.Label()
				}
			}
			p.addIssue(Issue{Kind: IssueShortSupply, Port: pp.Port, Level: lvl,
				Title:  fmt.Sprintf("%s short by %s %s.", pp.Item.Name, FormatRate(pp.Demand-pp.Supply), pp.Item.Unit()),
				Detail: fmt.Sprintf("%s gives %s, %s %s %s.", pp.SourceLabel(), FormatRate(pp.Supply), names, plural(len(pp.Readers), "needs", "need"), FormatRate(pp.Demand))})
		}
		if pp.Item.IsSolid() && p.BeltCap > 0 && math.Max(pp.Supply, pp.Demand) > p.BeltCap+epsilon {
			p.addIssue(Issue{Kind: IssueOverCapacity, Port: pp.Port,
				Title:  fmt.Sprintf("%s is over belt capacity.", pp.Port),
				Detail: fmt.Sprintf("%s /min on a belt that carries %s /min. Split it across two ports.", FormatRate(math.Max(pp.Supply, pp.Demand)), FormatRate(p.BeltCap))})
		}
	}

	p.findIOIssues()
	for _, lp := range p.Levels {
		if lp.IsIO() {
			continue
		}
		if lp.Recipe == nil {
			p.addIssue(Issue{Kind: IssueNoRecipe, Level: lp,
				Title:  fmt.Sprintf("%s has no known recipe.", lp.Label()),
				Detail: fmt.Sprintf("Recipe %q is not in the game data. Pick another one.", lp.Level.RecipeSlug)})
		}
		for _, fl := range lp.Inputs {
			if fl.Port == nil {
				detail := fmt.Sprintf("Needs %s %s.", FormatRate(fl.Rate), fl.Item.Unit())
				if c := p.Suggest(fl); len(c) > 0 && c[0].Fits {
					detail += fmt.Sprintf(" %s has %s spare.", c[0].Port.Port, FormatRate(c[0].Port.Spare()))
				}
				p.addIssue(Issue{Kind: IssueUnassigned, Level: lp,
					Title: fmt.Sprintf("%s input has no port.", fl.Item.Name), Detail: detail})
			} else if fl.Port.HasSource() && fl.Port.Demand > fl.Port.Supply+epsilon && fl.Port.Demand > 0 {
				lp.Efficiency = math.Min(lp.Efficiency, fl.Port.Supply/fl.Port.Demand)
			} else if !fl.Port.HasSource() {
				lp.Efficiency = 0
			}
		}
		for _, fl := range lp.Outputs {
			if fl.Port == nil {
				p.addIssue(Issue{Kind: IssueUnassigned, Level: lp,
					Title:  fmt.Sprintf("%s output has no port.", fl.Item.Name),
					Detail: fmt.Sprintf("Makes %s %s.", FormatRate(fl.Rate), fl.Item.Unit())})
			}
		}
	}
	sort.SliceStable(p.Issues, func(i, j int) bool { return issueOrder[p.Issues[i].Kind] < issueOrder[p.Issues[j].Kind] })
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
