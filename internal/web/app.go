// Package web serves the planner's pages. Pages are rendered on the server;
// htmx (hx-boost plus a few targeted swaps) makes them feel live, and every
// form also works without JavaScript.
package web

import (
	"errors"
	"io/fs"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/henyxia/satisfactory-megafactory/internal/catalog"
	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/planner"
	"github.com/henyxia/satisfactory-megafactory/internal/store"
)

type App struct {
	db  *gorm.DB
	cat *catalog.Catalog
	r   *Renderer
}

// New builds the app. webFS holds templates/ and assets/.
func New(db *gorm.DB, cat *catalog.Catalog, webFS fs.FS) (*App, error) {
	r, err := NewRenderer(webFS)
	if err != nil {
		return nil, err
	}
	return &App{db: db, cat: cat, r: r}, nil
}

// Routes registers every page and form handler.
func (a *App) Routes(e *gin.Engine, webFS fs.FS) {
	assets, _ := fs.Sub(webFS, "assets")
	e.StaticFS("/assets", http.FS(assets))

	e.GET("/", a.home)
	e.POST("/factories", a.createFactory)
	e.GET("/items", a.items)
	e.GET("/recipes", a.recipes)

	f := e.Group("/factories/:fid")
	f.GET("", a.overview)
	f.GET("/sides/:side", a.side)
	f.GET("/settings", a.settings)
	f.POST("/settings", a.updateFactory)
	f.POST("/delete", a.deleteFactory)

	f.GET("/levels", a.levelsIndex)
	f.GET("/levels/new", a.newLevel)
	f.POST("/levels", a.createLevel)
	f.GET("/levels/:lid", a.level)
	f.POST("/levels/:lid", a.updateLevel)
	f.POST("/levels/:lid/delete", a.deleteLevel)
	f.GET("/levels/:lid/bindings/:bid", a.picker)
	f.POST("/levels/:lid/bindings/:bid", a.assignPort)

	f.POST("/wiring", a.setWiring)
	f.POST("/exports", a.createExport)
	f.POST("/exports/:eid/delete", a.deleteExport)

	f.GET("/ports", a.ports)
	f.GET("/feeds/preview", a.feedPreview)
	f.GET("/feeds/:feed", a.editFeed)
	f.POST("/feeds", a.createFeed)
	f.POST("/feeds/:feed", a.updateFeed)
	f.POST("/feeds/:feed/delete", a.deleteFeed)

	e.NoRoute(func(c *gin.Context) { a.notFound(c) })
}

// base is what the layout needs on every page.
type base struct {
	Title   string
	Nav     string
	Factory *models.Factory
	Plan    *planner.Plan
	Error   string
}

func (a *App) notFound(c *gin.Context) {
	a.r.Page(c, http.StatusNotFound, "notfound", base{Title: "Not found"})
}

func (a *App) fail(c *gin.Context, err error) {
	_ = c.Error(err)
	c.String(http.StatusInternalServerError, "internal error: %v", err)
}

func paramID(c *gin.Context, name string) (uint, bool) {
	v, err := strconv.ParseUint(c.Param(name), 10, 64)
	return uint(v), err == nil && v > 0
}

// factory loads the factory of the URL and its plan, or answers 404.
func (a *App) factory(c *gin.Context) (*models.Factory, *planner.Plan, bool) {
	id, ok := paramID(c, "fid")
	if !ok {
		a.notFound(c)
		return nil, nil, false
	}
	f, err := store.LoadFactory(a.db, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		a.notFound(c)
		return nil, nil, false
	}
	if err != nil {
		a.fail(c, err)
		return nil, nil, false
	}
	return f, planner.Build(f, a.cat), true
}

// redirect answers a form post: 303 so the browser (or htmx) does a GET.
func redirect(c *gin.Context, url string) { c.Redirect(http.StatusSeeOther, url) }

func formInt(c *gin.Context, name string, def int) (int, error) {
	v := c.PostForm(name)
	if v == "" {
		return def, nil
	}
	return strconv.Atoi(v)
}

func formFloat(c *gin.Context, name string, def float64) (float64, error) {
	v := c.PostForm(name)
	if v == "" {
		return def, nil
	}
	return strconv.ParseFloat(v, 64)
}
