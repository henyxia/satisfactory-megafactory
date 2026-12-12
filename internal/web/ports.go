package web

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/henyxia/satisfactory-megafactory/internal/catalog"
	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/planner"
)

type portRow struct {
	P     *planner.PortPlan
	Feed  *planner.FeedPlan
	Issue bool
	Load  float64
}

// feedForm holds the editable fields of a feed and its computed rate.
type feedForm struct {
	ID      uint
	Port    string
	Item    uint
	Tier    int
	Purity  models.Purity
	Miners  int
	Clock   float64
	Note    string
	Rate    float64
	Capped  bool
	Message string
	Tone    string
	Action  string
	Preview string
}

func (ff *feedForm) compute(cat *catalog.Catalog, p *planner.Plan) {
	ff.Rate, ff.Capped, ff.Message, ff.Tone = 0, false, "", "ok"
	r := cat.Miner(ff.Item, ff.Tier, ff.Purity)
	if r == nil || len(r.Output) == 0 {
		ff.Message, ff.Tone = "No miner recipe for this resource, tier and purity.", "bad"
		return
	}
	raw := r.PerMinute(r.Output[0].Qt) * float64(ff.Miners) * ff.Clock / 100
	ff.Rate = raw
	if p.BeltCap > 0 && raw > p.BeltCap {
		ff.Capped, ff.Tone = true, "bad"
		ff.Message = fmt.Sprintf("Above the %s /min belt. Split it across two ports.", planner.FormatRate(p.BeltCap))
		return
	}
	pt, err := models.ParsePort(ff.Port)
	if err != nil {
		return
	}
	if pp := p.Port(pt); pp != nil && pp.Demand > 0 {
		names := []string{}
		for _, rd := range pp.Readers {
			names = append(names, levelCode(rd.Level.Level.Number))
		}
		if raw+0.005 < pp.Demand {
			ff.Tone = "bad"
			ff.Message = fmt.Sprintf("%s %s %s · short by %s", strings.Join(names, ", "), needs(len(names)), planner.FormatRate(pp.Demand), planner.FormatRate(pp.Demand-raw))
		} else {
			ff.Message = fmt.Sprintf("%s %s %s · %s spare", strings.Join(names, ", "), needs(len(names)), planner.FormatRate(pp.Demand), planner.FormatRate(raw-pp.Demand))
		}
	}
}

func readFeedForm(c *gin.Context, get func(string) string) (feedForm, string) {
	ff := feedForm{Port: get("port"), Purity: models.Purity(get("purity")), Note: strings.TrimSpace(get("note"))}
	item, err := strconv.ParseUint(get("item"), 10, 64)
	if err != nil {
		return ff, "Pick a resource."
	}
	ff.Item = uint(item)
	if ff.Tier, err = strconv.Atoi(get("tier")); err != nil || ff.Tier < 1 || ff.Tier > 3 {
		return ff, "Pick a miner tier."
	}
	if !ff.Purity.Valid() {
		return ff, "Pick a node purity."
	}
	if ff.Miners, err = strconv.Atoi(get("miners")); err != nil || ff.Miners < 1 || ff.Miners > 99 {
		return ff, "Miners go from 1 to 99."
	}
	if ff.Clock, err = strconv.ParseFloat(get("clock"), 64); err != nil || ff.Clock < 1 || ff.Clock > 250 {
		return ff, "Clock speed goes from 1% to 250%."
	}
	return ff, ""
}

type portsView struct {
	base
	Rows       []portRow
	Show       string
	CountAll   int
	CountFeeds int
	CountIssue int
	CountFree  int
	Form       feedForm
	FreePorts  []models.Port
	Ores       []*models.Item
}

func (a *App) ports(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	form := feedForm{Port: c.Query("port"), Tier: 3, Purity: models.PurityNormal, Miners: 1, Clock: 100}
	if len(a.cat.Ores) > 0 {
		form.Item = a.cat.Ores[0].ID
	}
	if pt, err := models.ParsePort(form.Port); err == nil {
		form.Port = pt.Key()
		if pp := p.Port(pt); pp != nil && len(pp.Readers) > 0 {
			form.Item = pp.Readers[0].Flow.Item.ID
		}
	}
	a.renderPorts(c, http.StatusOK, f, p, form, "")
}

func (a *App) renderPorts(c *gin.Context, status int, f *models.Factory, p *planner.Plan, form feedForm, errMsg string) {
	v := portsView{base: base{Title: "Ports & feeds · " + f.Name, Nav: "ports", Factory: f, Plan: p, Error: errMsg}, Show: c.Query("show"), Ores: a.cat.Ores}
	issuePorts := map[models.Port]bool{}
	for _, i := range p.Issues {
		if !i.Port.IsZero() {
			issuePorts[i.Port] = true
		}
	}
	for _, pp := range p.UsedPorts() {
		row := portRow{P: pp, Feed: pp.FeedSource(), Issue: issuePorts[pp.Port], Load: pp.Load(p.BeltCap)}
		v.CountAll++
		if row.Feed != nil {
			v.CountFeeds++
		}
		if row.Issue {
			v.CountIssue++
		}
		if v.Show == "feeds" && row.Feed == nil || v.Show == "issues" && !row.Issue {
			continue
		}
		v.Rows = append(v.Rows, row)
	}
	v.FreePorts = p.FreePorts()
	v.CountFree = len(v.FreePorts)
	if form.ID != 0 {
		form.Action = fmt.Sprintf("/factories/%d/feeds/%d", f.ID, form.ID)
		if pt, err := models.ParsePort(form.Port); err == nil {
			v.FreePorts = append([]models.Port{pt}, v.FreePorts...)
		}
	} else {
		form.Action = fmt.Sprintf("/factories/%d/feeds", f.ID)
	}
	form.Preview = fmt.Sprintf("/factories/%d/feeds/preview", f.ID)
	form.compute(a.cat, p)
	v.Form = form
	a.r.Page(c, status, "ports", v)
}

// feedPreview recomputes the rate box while the feed form is edited.
func (a *App) feedPreview(c *gin.Context) {
	_, p, ok := a.factory(c)
	if !ok {
		return
	}
	ff, msg := readFeedForm(c, c.Query)
	if msg != "" {
		ff.Message, ff.Tone = msg, "bad"
	} else {
		ff.compute(a.cat, p)
	}
	a.r.Fragment(c, http.StatusOK, "ports", "feed-rate", ff)
}

func (a *App) loadFeed(c *gin.Context, p *planner.Plan) *planner.FeedPlan {
	id, ok := paramID(c, "feed")
	if !ok {
		return nil
	}
	for _, fp := range p.Feeds {
		if fp.Feed.ID == id {
			return fp
		}
	}
	return nil
}

func (a *App) editFeed(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	fp := a.loadFeed(c, p)
	if fp == nil {
		a.notFound(c)
		return
	}
	form := feedForm{ID: fp.Feed.ID, Port: fp.Feed.Port.Key(), Tier: fp.Tier, Purity: fp.Purity, Miners: fp.Feed.Miners, Clock: fp.Feed.Clock, Note: fp.Feed.Note}
	if fp.Item != nil {
		form.Item = fp.Item.ID
	}
	a.renderPorts(c, http.StatusOK, f, p, form, "")
}

func (a *App) createFeed(c *gin.Context) { a.saveFeed(c, nil) }

func (a *App) updateFeed(c *gin.Context) {
	_, p, ok := a.factory(c)
	if !ok {
		return
	}
	fp := a.loadFeed(c, p)
	if fp == nil {
		a.notFound(c)
		return
	}
	a.saveFeed(c, fp.Feed)
}

func (a *App) saveFeed(c *gin.Context, existing *models.Feed) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	ff, msg := readFeedForm(c, c.PostForm)
	if existing != nil {
		ff.ID = existing.ID
	}
	pt, err := models.ParsePort(ff.Port)
	if msg == "" && (err != nil || !f.HasPort(pt)) {
		msg = "Pick a port of this factory."
	}
	if msg == "" {
		if pp := p.Port(pt); pp != nil {
			for _, s := range pp.Sources {
				if s.Feed != nil && existing != nil && s.Feed.Feed.ID == existing.ID {
					continue
				}
				msg = fmt.Sprintf("%s already has a source: %s. A port takes one source only.", pt, s.Label())
				break
			}
		}
	}
	r := a.cat.Miner(ff.Item, ff.Tier, ff.Purity)
	if msg == "" && r == nil {
		msg = "No miner recipe for this resource, tier and purity."
	}
	if msg != "" {
		a.renderPorts(c, http.StatusUnprocessableEntity, f, p, ff, msg)
		return
	}
	feed := models.Feed{FactoryID: f.ID}
	if existing != nil {
		feed = *existing
	}
	feed.Port, feed.RecipeSlug, feed.Miners, feed.Clock, feed.Note = pt, r.Slug, ff.Miners, ff.Clock, ff.Note
	if err := a.db.Save(&feed).Error; err != nil {
		a.fail(c, err)
		return
	}
	redirect(c, fmt.Sprintf("/factories/%d/ports", f.ID))
}

func (a *App) deleteFeed(c *gin.Context) {
	f, p, ok := a.factory(c)
	if !ok {
		return
	}
	fp := a.loadFeed(c, p)
	if fp == nil {
		a.notFound(c)
		return
	}
	if err := a.db.Delete(&models.Feed{}, fp.Feed.ID).Error; err != nil {
		a.fail(c, err)
		return
	}
	redirect(c, fmt.Sprintf("/factories/%d/ports", f.ID))
}

func needs(n int) string {
	if n == 1 {
		return "needs"
	}
	return "need"
}
