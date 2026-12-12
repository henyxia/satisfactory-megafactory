package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/henyxia/satisfactory-megafactory/internal/catalog"
	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/store"
)

type harness struct {
	t   *testing.T
	e   *gin.Engine
	app *App
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := store.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalog.Load(db)
	if err != nil {
		t.Fatal(err)
	}
	webFS := os.DirFS("../../web")
	app, err := New(db, cat, webFS)
	if err != nil {
		t.Fatal(err)
	}
	e := gin.New()
	app.Routes(e, webFS)
	return &harness{t: t, e: e, app: app}
}

func (h *harness) do(method, path string, form url.Values) *httptest.ResponseRecorder {
	h.t.Helper()
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	w := httptest.NewRecorder()
	h.e.ServeHTTP(w, req)
	return w
}

func (h *harness) get(path string, want int, contains ...string) string {
	h.t.Helper()
	w := h.do(http.MethodGet, path, nil)
	if w.Code != want {
		h.t.Fatalf("GET %s: status %d, want %d\n%s", path, w.Code, want, w.Body.String())
	}
	body := w.Body.String()
	for _, s := range contains {
		if !strings.Contains(body, s) {
			h.t.Errorf("GET %s: body lacks %q", path, s)
		}
	}
	return body
}

// post submits a form and returns the redirect target (or fails).
func (h *harness) post(path string, form url.Values) string {
	h.t.Helper()
	w := h.do(http.MethodPost, path, form)
	if w.Code != http.StatusSeeOther {
		h.t.Fatalf("POST %s: status %d, want 303\n%s", path, w.Code, w.Body.String())
	}
	return w.Header().Get("Location")
}

func (h *harness) postFail(path string, form url.Values, contains string) {
	h.t.Helper()
	w := h.do(http.MethodPost, path, form)
	if w.Code != http.StatusUnprocessableEntity || !strings.Contains(w.Body.String(), contains) {
		h.t.Fatalf("POST %s: status %d, want 422 with %q\n%s", path, w.Code, contains, w.Body.String())
	}
}

func (h *harness) level(fid, lid uint) *models.Level {
	h.t.Helper()
	f, err := store.LoadFactory(h.app.db, fid)
	if err != nil {
		h.t.Fatal(err)
	}
	for i := range f.Levels {
		if f.Levels[i].ID == lid {
			return &f.Levels[i]
		}
	}
	h.t.Fatalf("level %d not found", lid)
	return nil
}

func binding(t *testing.T, lv *models.Level, d models.Direction) models.LevelPort {
	t.Helper()
	for _, b := range lv.Ports {
		if b.Direction == d {
			return b
		}
	}
	t.Fatalf("no %s binding on level %d", d, lv.ID)
	return models.LevelPort{}
}

func TestPlannerFlow(t *testing.T) {
	h := newHarness(t)
	h.get("/", http.StatusOK, "New megafactory")
	h.get("/items", http.StatusOK, "Iron Ingot")
	h.get("/recipes", http.StatusOK, "Modular Frame", "Assembler")

	h.postFail("/factories", url.Values{"name": {""}, "north": {"10"}, "belt": {"6"}}, "Give the megafactory a name.")
	loc := h.post("/factories", url.Values{
		"name": {"North Hub"}, "north": {"10"}, "east": {"10"}, "south": {"10"}, "west": {"10"}, "belt": {"6"},
		"numbering_s": {"ccw"},
	})
	if loc != "/factories/1" {
		t.Fatalf("redirect to %s", loc)
	}
	h.get(loc, http.StatusOK, "North Hub", "Port map", "160")
	h.get("/factories/1/settings", http.StatusOK, `value="ccw" selected`)

	// L1 smelts iron ore from a feed into N1·LL
	loc = h.post("/factories/1/levels", url.Values{"number": {"1"}, "recipe": {"iron_ingot"}, "machines": {"20"}, "clock": {"100"}, "status": {"planned"}})
	if loc != "/factories/1/levels/1" {
		t.Fatalf("redirect to %s", loc)
	}
	h.get(loc, http.StatusOK, "Iron Ingot", "Choose port…", "600 /min")
	lv := h.level(1, 1)
	if lv.Name != "Iron Ingot" || len(lv.Ports) != 2 {
		t.Fatalf("level = %+v", lv)
	}
	in, out := binding(t, lv, models.DirectionIn), binding(t, lv, models.DirectionOut)

	h.get("/factories/1/ports?port=S1-LL", http.StatusOK, "New feed")
	h.get("/factories/1/feeds/preview?port=S1-LL&item=2&tier=3&purity=pure&miners=1&clock=162.5", http.StatusOK, "780 /min")
	h.post("/factories/1/feeds", url.Values{"port": {"S1-LL"}, "item": {"2"}, "tier": {"3"}, "purity": {"pure"}, "miners": {"1"}, "clock": {"162.5"}})
	h.postFail("/factories/1/feeds", url.Values{"port": {"S1-LL"}, "item": {"2"}, "tier": {"1"}, "purity": {"pure"}, "miners": {"1"}, "clock": {"100"}}, "already has a source")
	h.get("/factories/1/ports", http.StatusOK, "S1·LL", "Miner Mk3")

	pick := "/factories/1/levels/1/bindings/"
	h.get(pick+itoa(in.ID), http.StatusOK, "Carries Iron Ore · 1", "S1·LL")
	h.post(pick+itoa(in.ID), url.Values{"port": {"S1-LL"}})
	h.get(pick+itoa(out.ID)+"?tab=free&side=N", http.StatusOK, "Free ports", "Position 1 at the West end")
	h.post(pick+itoa(out.ID), url.Values{"port": {"N1-LL"}})
	h.postFail(pick+itoa(out.ID), url.Values{"port": {"N11-LL"}}, "not a port of this factory")

	// the feed needs an I/O level to come in through the wall
	h.get("/factories/1", http.StatusOK, "No I/O level.")
	h.get("/factories/1/levels/new?kind=io", http.StatusOK, "An I/O level runs no recipe", `name="kind" value="io"`, `value="0"`)
	loc = h.post("/factories/1/levels", url.Values{"kind": {"io"}, "number": {"0"}, "status": {"done"}, "name": {"Ground I/O"}})
	h.get(loc, http.StatusOK, "Ground I/O", "How a port reaches the wall", "South wall · from outside", "Openings in use · 1", "↓ In")
	body := h.get("/factories/1?port=N1-LL", http.StatusOK, "N1·LL", "L1 · Iron Ingot", "End product", "seen lower right from outside", "L0 · Ground I/O")
	if strings.Contains(body, "Nothing to fix.") == false {
		t.Errorf("a balanced factory should have no issue")
	}

	// L2 reads N1·LL; a second writer to N1·LL is refused
	h.post("/factories/1/levels", url.Values{"number": {"2"}, "recipe": {"iron_plate"}, "machines": {"10"}, "clock": {"100"}, "status": {"planned"}})
	l2 := h.level(1, 3)
	h.post("/factories/1/levels/3/bindings/"+itoa(binding(t, l2, models.DirectionIn).ID), url.Values{"port": {"N1-LL"}})
	h.postFail("/factories/1/levels/3/bindings/"+itoa(binding(t, l2, models.DirectionOut).ID), url.Values{"port": {"N1-LL"}}, "already has a source")
	h.get("/factories/1/levels/3", http.StatusOK, "OK · 300 spare", "Unassigned")
	h.postFail("/factories/1/levels", url.Values{"number": {"2"}, "recipe": {"iron_rod"}, "machines": {"1"}, "clock": {"100"}, "status": {"planned"}}, "already a level L2")

	// changing L2's recipe keeps the Iron Ingot input on N1·LL and renames the level
	h.post("/factories/1/levels/3", url.Values{"name": {"Iron Plate"}, "number": {"2"}, "status": {"building"}, "recipe": {"iron_rod"}, "machines": {"4"}, "clock": {"100"}})
	l2 = h.level(1, 3)
	if l2.Name != "Iron Rod" || l2.Status != models.LevelBuilding || len(l2.Ports) != 2 || binding(t, l2, models.DirectionIn).Port.Key() != "N1-LL" {
		t.Fatalf("after recipe change: %+v", l2)
	}
	h.postFail("/factories/1/levels/3", url.Values{"machines": {"0"}}, "Machines go from 1 to 9999.")

	// numbering moves to settings
	h.post("/factories/1/settings", url.Values{"name": {"North Hub"}, "north": {"10"}, "east": {"10"}, "south": {"10"}, "west": {"4"}, "belt": {"5"}, "numbering_n": {"ccw"}})
	h.get(pick+itoa(out.ID)+"?tab=free&side=N", http.StatusOK, "Position 1 at the East end")

	h.post("/factories/1/levels/3/delete", nil)
	h.get("/factories/1/levels/3", http.StatusNotFound)
	h.post("/factories/1/delete", nil)
	h.get("/factories/1", http.StatusNotFound)
	h.get("/nope", http.StatusNotFound, "Not found")
}

func TestIOLevels(t *testing.T) {
	h := newHarness(t)
	h.post("/factories", url.Values{"name": {"Tower"}, "north": {"4"}, "east": {"4"}, "south": {"4"}, "west": {"4"}, "belt": {"6"}})
	h.post("/factories/1/levels", url.Values{"number": {"1"}, "recipe": {"iron_ingot"}, "machines": {"2"}, "clock": {"100"}, "status": {"planned"}})
	ground := h.post("/factories/1/levels", url.Values{"kind": {"io"}, "number": {"0"}, "status": {"planned"}})
	roof := h.post("/factories/1/levels", url.Values{"kind": {"io"}, "number": {"9"}, "status": {"planned"}, "name": {"Roof"}})
	if lv := h.level(1, 2); lv.Kind != models.KindIO || lv.Name != "I/O" || len(lv.Ports) != 0 {
		t.Fatalf("ground I/O level = %+v", lv)
	}
	l1 := h.level(1, 1)
	h.post("/factories/1/feeds", url.Values{"port": {"S1-LL"}, "item": {"2"}, "tier": {"1"}, "purity": {"normal"}, "miners": {"1"}, "clock": {"100"}})
	h.post("/factories/1/levels/1/bindings/"+itoa(binding(t, l1, models.DirectionIn).ID), url.Values{"port": {"S1-LL"}})
	h.post("/factories/1/levels/1/bindings/"+itoa(binding(t, l1, models.DirectionOut).ID), url.Values{"port": {"N2-HL"}})

	// everything is wired on the lowest I/O level at first
	h.get(ground, http.StatusOK, "Ports wired here", ">64 <small>", "Openings in use · 1")
	h.get(roof+"?side=N", http.StatusOK, ">0 <small>", "wired on L0")

	// export N2·HL through the north wall, then move the north side to the roof
	back := ground + "?side=N&pos=2&slot=HL#wall"
	if got := h.post("/factories/1/exports", url.Values{"port": {"N2-HL"}, "back": {back}}); got != back {
		t.Errorf("export redirects to %s", got)
	}
	h.get(ground+"?side=N&pos=2&slot=HL", http.StatusOK, "↑ Out", "Stop exporting", "Openings in use · 2", "higher right, seen from outside")
	h.post("/factories/1/wiring", url.Values{"side": {"N"}, "level": {"3"}, "back": {"https://elsewhere.example"}})
	h.get(roof+"?side=N", http.StatusOK, ">16 <small>", "Openings in use · 1")
	// one position back on the ground
	h.post("/factories/1/wiring", url.Values{"side": {"N"}, "position": {"2"}, "level": {"2"}})
	h.get(ground, http.StatusOK, "N2 → L0", ">52 <small>")
	h.postFail("/factories/1/wiring", url.Values{"side": {"N"}, "level": {"1"}}, "I/O level")

	// rename an I/O level, delete the roof: its rules go with it
	h.post(roof, url.Values{"name": {"Roof I/O"}, "number": {"9"}, "status": {"done"}})
	if lv := h.level(1, 3); lv.Name != "Roof I/O" || lv.Status != models.LevelDone {
		t.Fatalf("roof = %+v", lv)
	}
	h.post(roof+"/delete", nil)
	f, err := store.LoadFactory(h.app.db, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Wirings) != 1 || len(f.Exports) != 1 {
		t.Errorf("after deleting the roof: wirings %+v, exports %+v", f.Wirings, f.Exports)
	}
	h.post("/factories/1/exports/1/delete", url.Values{"back": {ground}})
	h.get(ground, http.StatusOK, "Openings in use · 1")
}

func itoa(v uint) string { return strconv.FormatUint(uint64(v), 10) }

func TestLargeFactoryOverview(t *testing.T) {
	h := newHarness(t)
	h.post("/factories", url.Values{"name": {"Grand Stack"}, "north": {"36"}, "east": {"36"}, "south": {"36"}, "west": {"0"}, "belt": {"6"}, "numbering_s": {"ccw"}})
	recipes := []string{"iron_ingot", "iron_plate", "iron_rod", "screws", "reinforced_iron_plate", "copper_ingot", "wire", "cable", "copper_sheet", "concrete", "steel_ingot", "steel_beam", "steel_pipe", "modular_frame"}
	for i, r := range recipes {
		h.post("/factories/1/levels", url.Values{"number": {itoa(uint(i + 1))}, "recipe": {r}, "machines": {"4"}, "clock": {"100"}, "status": {"planned"}})
	}
	h.post("/factories/1/feeds", url.Values{"port": {"S1-LL"}, "item": {"2"}, "tier": {"3"}, "purity": {"normal"}, "miners": {"1"}, "clock": {"100"}})
	l1 := h.level(1, 1)
	h.post("/factories/1/levels/1/bindings/"+itoa(binding(t, l1, models.DirectionIn).ID), url.Values{"port": {"S1-LL"}})
	h.post("/factories/1/levels/1/bindings/"+itoa(binding(t, l1, models.DirectionOut).ID), url.Values{"port": {"N36-HR"}})

	// bands by default past 16 positions, numbered 1 → 36 with the real direction noted
	body := h.get("/factories/1", http.StatusOK, "All bands:", "Focus →", `class="band"`, "position 1 at the west end",
		"/factories/1/sides/N", "data-level-filter", "levels compact", "S 1→")
	if strings.Contains(body, "map-center") {
		t.Error("a 36-position factory should not draw the square map by default")
	}
	if strings.Count(body, `class="bpos"`) != 108 {
		t.Errorf("bands should draw 3 × 36 positions, got %d", strings.Count(body, `class="bpos"`))
	}
	h.get("/factories/1?layout=square", http.StatusOK, "map-center", "Square")
	// highlight one item: everything else fades, the chip links back to no highlight
	body = h.get("/factories/1?port=N36-HR&hl=item-11", http.StatusOK, "N36·HR", "Iron Ingot")
	if strings.Count(body, "slot dim") < 400 {
		t.Errorf("highlighting Iron Ingot should fade almost every slot, got %d", strings.Count(body, "slot dim"))
	}
	h.get("/factories/1?hl=issues", http.StatusOK, `aria-current="true" title="Ports with at least one issue">With issues`)

	// outside view: north (clockwise) reads 36 → 1 from the east end, slots mirrored
	body = h.get("/factories/1?outside=n", http.StatusOK, "As seen standing north of the building, facing south · reads 36 → 1", "slots mirrored", "sides/N?view=outside", "outside=N")
	north := body[strings.Index(body, "As seen standing north"):]
	if i36, i1 := strings.Index(north, `title="N36·HR`), strings.Index(north, `title="N1·HR`); i36 < 0 || i1 < 0 || i36 > i1 {
		t.Errorf("outside view of north should start with N36")
	}
	if hr, hl := strings.Index(north, `title="N36·HR`), strings.Index(north, `title="N36·HL`); hr > hl {
		t.Errorf("outside view should show HR before HL")
	}
	h.get("/factories/1?outside=NESW", http.StatusOK, "reads 1 → 36") // south is counter-clockwise
	h.get("/factories/1/sides/N?view=outside", http.StatusOK, "HR · seen top left", "36–25", "reads 36 → 1")

	// side focus: blocks of 12 positions, issues and filters
	h.get("/factories/1/sides/N", http.StatusOK, "North side", "1–12", "25–36", ">N1<", "Free")
	h.get("/factories/1/sides/N?from=25", http.StatusOK, ">N36<", "Iron Ingot", "L1 → end product")
	h.get("/factories/1/sides/S?show=used", http.StatusOK, "South side", "position 1 at the west end", "Feed → L1")
	h.get("/factories/1/sides/W", http.StatusNotFound)
	h.get("/factories/1/sides/X", http.StatusNotFound)
}
