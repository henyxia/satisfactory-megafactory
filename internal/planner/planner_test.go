package planner

import (
	"testing"

	"github.com/henyxia/satisfactory-megafactory/internal/catalog"
	"github.com/henyxia/satisfactory-megafactory/internal/models"
)

func port(t *testing.T, s string) models.Port {
	t.Helper()
	p, err := models.ParsePort(s)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// testCatalog mirrors the seed data units: quantities in tenths of an item,
// durations in tenths of a second.
func testCatalog() *catalog.Catalog {
	items := []models.Item{
		{ID: 2, Name: "Iron Ore", Type: models.ItemTypeItem},
		{ID: 3, Name: "Copper Ore", Type: models.ItemTypeItem},
		{ID: 11, Name: "Iron Ingot", Type: models.ItemTypeItem},
		{ID: 12, Name: "Copper Ingot", Type: models.ItemTypeItem},
		{ID: 40, Name: "Iron Plate", Type: models.ItemTypeItem},
		{ID: 41, Name: "Iron Rod", Type: models.ItemTypeItem},
	}
	smelter := models.Building{ID: 12, Name: "Smelter"}
	constructor := models.Building{ID: 3, Name: "Constructor"}
	mk2 := models.Building{ID: 14, Name: "Miner Mk2"}
	mk3 := models.Building{ID: 15, Name: "Miner Mk3"}
	out := func(id, qt uint) []models.RecipeOutput { return []models.RecipeOutput{{ItemID: id, Qt: qt}} }
	in := func(id, qt uint) []models.RecipeInput { return []models.RecipeInput{{ItemID: id, Qt: qt}} }
	recipes := []models.Recipe{
		{Slug: "iron_mk3_pure", Name: "Iron Pure", Duration: 60, ProducedIn: mk3, BuildingID: 15, Output: out(2, 480)},
		{Slug: "copper_mk2_pure", Name: "Copper Pure", Duration: 60, ProducedIn: mk2, BuildingID: 14, Output: out(3, 240)},
		{Slug: "iron_ingot", Name: "Iron Ingot", Duration: 20, ProducedIn: smelter, BuildingID: 12, Input: in(2, 10), Output: out(11, 10)},
		{Slug: "copper_ingot", Name: "Copper Ingot", Duration: 20, ProducedIn: smelter, BuildingID: 12, Input: in(3, 10), Output: out(12, 10)},
		{Slug: "iron_plate", Name: "Iron Plate", Duration: 60, ProducedIn: constructor, BuildingID: 3, Input: in(11, 30), Output: out(40, 20)},
		{Slug: "iron_rod", Name: "Iron Rod", Duration: 40, ProducedIn: constructor, BuildingID: 3, Input: in(11, 10), Output: out(41, 10)},
	}
	return catalog.New(items, recipes)
}

func level(id uint, n int, recipe string, machines int, ports ...models.LevelPort) models.Level {
	return models.Level{ID: id, Number: n, Name: recipe, RecipeSlug: recipe, Machines: machines, Clock: 100, Ports: ports}
}

func bind(d models.Direction, item uint, p models.Port) models.LevelPort {
	return models.LevelPort{Direction: d, ItemID: item, Port: p}
}

func northHub(t *testing.T) *models.Factory {
	in, out := models.DirectionIn, models.DirectionOut
	return &models.Factory{
		ID: 1, Name: "North Hub", PositionsNorth: 10, PositionsEast: 10, PositionsSouth: 10, PositionsWest: 10, Belt: 6,
		Feeds: []models.Feed{
			{ID: 1, Port: port(t, "S1-LL"), RecipeSlug: "iron_mk3_pure", Miners: 1, Clock: 162.5},
			{ID: 2, Port: port(t, "S3-LL"), RecipeSlug: "copper_mk2_pure", Miners: 1, Clock: 100},
		},
		Levels: []models.Level{
			level(1, 1, "iron_ingot", 20, bind(in, 2, port(t, "S1-LL")), bind(out, 11, port(t, "N1-LL"))),
			level(2, 2, "iron_plate", 10, bind(in, 11, port(t, "N1-LL")), bind(out, 40, port(t, "E1-HL"))),
			level(3, 3, "iron_rod", 10, bind(in, 11, port(t, "N1-LL")), bind(out, 41, models.Port{})),
			level(6, 6, "copper_ingot", 12, bind(in, 3, port(t, "S3-LL")), bind(out, 12, port(t, "N2-LL"))),
			{ID: 10, Number: 0, Kind: models.KindIO, Name: "Ground I/O"},
		},
	}
}

func TestBuildRatesAndBalances(t *testing.T) {
	p := Build(northHub(t), testCatalog())

	cases := []struct {
		port           string
		supply, demand float64
		item           string
	}{
		{"S1-LL", 780, 600, "Iron Ore"}, // 480 × 162.5%
		{"N1-LL", 600, 300 + 150, "Iron Ingot"},
		{"E1-HL", 200, 0, "Iron Plate"},
		{"S3-LL", 240, 360, "Copper Ore"},
	}
	for _, c := range cases {
		pp := p.Port(port(t, c.port))
		if pp == nil {
			t.Fatalf("%s: no plan", c.port)
		}
		if pp.Supply != c.supply || pp.Demand != c.demand || pp.Item.Name != c.item {
			t.Errorf("%s: got %v/%v %s, want %v/%v %s", c.port, pp.Supply, pp.Demand, pp.Item.Name, c.supply, c.demand, c.item)
		}
	}
	if got := p.Levels[0].Level.Number; got != 6 {
		t.Errorf("levels should be top floor first, got L%d first", got)
	}
	if eff := p.Level(6).Efficiency; eff < 0.66 || eff > 0.67 {
		t.Errorf("L6 efficiency = %v, want 2/3", eff)
	}
	if got := len(p.EndProducts()); got != 2 { // E1-HL plates, N2-LL copper ingots
		t.Errorf("end products = %d, want 2", got)
	}
	total, _ := p.RawInput()
	if total != 1020 {
		t.Errorf("raw input = %v, want 1020", total)
	}
}

func TestIssues(t *testing.T) {
	p := Build(northHub(t), testCatalog())
	kinds := map[IssueKind]int{}
	for _, i := range p.Issues {
		kinds[i.Kind]++
	}
	if kinds[IssueShortSupply] != 1 || kinds[IssueUnassigned] != 1 || len(p.Issues) != 2 {
		t.Fatalf("issues = %+v", p.Issues)
	}
	if p.Issues[0].Kind != IssueShortSupply || p.Issues[0].Title != "Copper Ore short by 120 /min." {
		t.Errorf("first issue = %q", p.Issues[0].Title)
	}
	if len(p.Level(3).Issues) != 1 {
		t.Errorf("L3 should carry its unassigned output issue")
	}
}

func TestIssueKinds(t *testing.T) {
	f := northHub(t)
	// a second source on N1-LL, an over-capacity belt, a reader of an empty port,
	// a mismatched item and a port beyond the configured positions
	f.Belt = 5 // 780: the 780 ore feed fits, nothing above it
	f.Levels = append(f.Levels,
		level(7, 7, "iron_ingot", 30, bind(models.DirectionIn, 2, port(t, "W9-HR")), bind(models.DirectionOut, 11, port(t, "N1-LL"))),
		level(8, 8, "iron_plate", 1, bind(models.DirectionIn, 11, port(t, "E1-HL")), bind(models.DirectionOut, 40, port(t, "N12-LL"))),
	)
	p := Build(f, testCatalog())
	kinds := map[IssueKind]int{}
	for _, i := range p.Issues {
		kinds[i.Kind]++
	}
	for _, k := range []IssueKind{IssueDuplicateSource, IssueOverCapacity, IssueNoSource, IssueItemMismatch, IssueOutOfRange} {
		if kinds[k] == 0 {
			t.Errorf("missing %s issue in %+v", k, kinds)
		}
	}
	if p.Level(7).Efficiency != 0 {
		t.Errorf("a level reading an empty port should not run")
	}
}

func TestIO(t *testing.T) {
	f := northHub(t)
	f.Levels = append(f.Levels, models.Level{ID: 11, Number: 20, Kind: models.KindIO, Name: "Roof I/O"})
	f.Wirings = []models.Wiring{
		{Side: models.SideEast, LevelID: 11},               // east on the roof
		{Side: models.SideNorth, Position: 2, LevelID: 11}, // N2 too
		{Side: models.SideWest, LevelID: 1},                // not an I/O level: ignored
		{Side: models.SideSouth, Position: 4, LevelID: 10}, // same as its side: no override
	}
	f.Exports = []models.Export{{ID: 1, Port: port(t, "E1-HL")}, {ID: 2, Port: port(t, "S1-LL")}, {ID: 3, Port: port(t, "W5-LL")}}
	p := Build(f, testCatalog())

	if len(p.IO) != 2 || p.IO[0].Level.ID != 10 {
		t.Fatalf("I/O levels = %+v, want ground first", p.IO)
	}
	ground, roof := p.IO[0], p.IO[1]
	for _, c := range []struct {
		side models.Side
		pos  int
		want *LevelPlan
	}{{models.SideNorth, 1, ground}, {models.SideNorth, 2, roof}, {models.SideEast, 7, roof}, {models.SideWest, 3, ground}, {models.SideSouth, 4, ground}} {
		if got := p.WiredOn(c.side, c.pos); got != c.want {
			t.Errorf("%s%d wired on %s, want %s", c.side, c.pos, got.Label(), c.want.Label())
		}
	}
	if got := p.Overrides(models.SideNorth); len(got) != 1 || got[0] != 2 {
		t.Errorf("north overrides = %v", got)
	}
	if got := len(p.WiredPorts(roof)); got != 4*10+4 {
		t.Errorf("roof wires %d ports, want 44", got)
	}
	if o := p.Port(port(t, "E1-HL")).Opening(); o != OpeningOut {
		t.Errorf("E1-HL opening = %s", o)
	}
	if o := p.Port(port(t, "S3-LL")).Opening(); o != OpeningIn {
		t.Errorf("S3-LL opening = %s", o)
	}
	if o := p.Port(port(t, "N1-LL")).Opening(); o != OpeningIdle {
		t.Errorf("N1-LL opening = %s", o)
	}
	kinds := map[IssueKind]int{}
	for _, i := range p.Issues {
		kinds[i.Kind]++
	}
	// S1-LL takes in a feed and exports; W5-LL exports nothing
	if kinds[IssueOpeningConflict] != 1 || kinds[IssueNoSource] != 1 || kinds[IssueNoRecipe] != 0 {
		t.Errorf("issues = %+v", p.Issues)
	}

	f = northHub(t)
	f.Levels = f.Levels[:4]
	if p := Build(f, testCatalog()); p.Issues[len(p.Issues)-1].Kind != IssueNoIOLevel {
		t.Errorf("feeds without an I/O level should be flagged last: %+v", p.Issues)
	}
}

func TestSuggest(t *testing.T) {
	f := northHub(t)
	f.Levels = append(f.Levels, level(9, 9, "iron_rod", 2, bind(models.DirectionIn, 11, models.Port{})))
	p := Build(f, testCatalog())
	fl := p.Level(9).Inputs[0]
	c := p.Suggest(fl)
	if len(c) != 1 || c[0].Port.Port.Key() != "N1-LL" || !c[0].Fits || c[0].Left != 120 {
		t.Fatalf("suggest = %+v", c)
	}
	if issue := p.Level(9).Issues[0]; issue.Detail != "Needs 30 /min. N1·LL has 150 spare." {
		t.Errorf("unassigned detail = %q", issue.Detail)
	}
}

func TestSyncBindings(t *testing.T) {
	cat := testCatalog()
	current := []models.LevelPort{
		{ID: 1, Direction: models.DirectionIn, ItemID: 11, Port: port(t, "N1-LL")},
		{ID: 2, Direction: models.DirectionOut, ItemID: 40, Port: port(t, "E1-HL")},
	}
	keep, dropped := SyncBindings(current, cat.Recipe("iron_rod"))
	if len(keep) != 2 || keep[0].ID != 1 || keep[0].Port.Key() != "N1-LL" || keep[1].ID != 0 || keep[1].ItemID != 41 {
		t.Errorf("keep = %+v", keep)
	}
	if len(dropped) != 1 || dropped[0].ID != 2 {
		t.Errorf("dropped = %+v", dropped)
	}
}

func TestFormat(t *testing.T) {
	for in, want := range map[float64]string{600: "600", 7.5: "7.5", 0.25: "0.25", 2.0 / 3: "0.67", 1200: "1,200", 1234567.5: "1,234,567.5", -1020: "-1,020"} {
		if got := FormatRate(in); got != want {
			t.Errorf("FormatRate(%v) = %q, want %q", in, got, want)
		}
	}
	if FormatSigned(-120) != "−120" || FormatSigned(150) != "+150" || FormatSigned(0) != "0" {
		t.Error("FormatSigned")
	}
}
