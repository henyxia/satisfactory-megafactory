package web

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"math"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/planner"
)

// Renderer holds one template set per page: the layout, every partial and
// the page itself, so each page can define its own "content" block.
type Renderer struct {
	pages map[string]*template.Template
}

func NewRenderer(fsys fs.FS) (*Renderer, error) {
	partials, err := fs.Glob(fsys, "templates/partials/*.html")
	if err != nil {
		return nil, err
	}
	pages, err := fs.Glob(fsys, "templates/pages/*.html")
	if err != nil {
		return nil, err
	}
	r := &Renderer{pages: map[string]*template.Template{}}
	for _, p := range pages {
		files := append([]string{"templates/layout.html"}, partials...)
		files = append(files, p)
		t, err := template.New(path.Base(p)).Funcs(funcs).ParseFS(fsys, files...)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", p, err)
		}
		r.pages[strings.TrimSuffix(path.Base(p), ".html")] = t
	}
	return r, nil
}

// Page renders a whole page through the layout.
func (r *Renderer) Page(c *gin.Context, status int, page string, data any) {
	r.exec(c, status, page, "layout", data)
}

// Fragment renders one named block of a page, without the layout.
func (r *Renderer) Fragment(c *gin.Context, status int, page, block string, data any) {
	r.exec(c, status, page, block, data)
}

func (r *Renderer) exec(c *gin.Context, status int, page, name string, data any) {
	t := r.pages[page]
	if t == nil {
		c.String(http.StatusInternalServerError, "unknown page %s", page)
		return
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, data); err != nil {
		_ = c.Error(fmt.Errorf("render %s/%s: %w", page, name, err))
		c.String(http.StatusInternalServerError, "template error")
		return
	}
	c.Data(status, "text/html; charset=utf-8", buf.Bytes())
}

var funcs = template.FuncMap{
	"rate":    planner.FormatRate,
	"signed":  planner.FormatSigned,
	"percent": planner.FormatPercent,
	// load turns a 0-1+ fraction into a whole percentage, for bars and labels
	"load": func(v float64) int { return int(math.Round(v * 100)) },
	"bar":  func(v float64) int { return int(math.Min(100, math.Round(v*100))) },
	"add":  func(a, b int) int { return a + b },
	"sub":  func(a, b int) int { return a - b },
	"neg":  func(v float64) bool { return v < -0.005 },
	"pos":  func(v float64) bool { return v > 0.005 },
	"dict": func(kv ...any) (map[string]any, error) {
		if len(kv)%2 != 0 {
			return nil, fmt.Errorf("dict: odd number of arguments")
		}
		m := map[string]any{}
		for i := 0; i < len(kv); i += 2 {
			k, ok := kv[i].(string)
			if !ok {
				return nil, fmt.Errorf("dict: key %v is not a string", kv[i])
			}
			m[k] = kv[i+1]
		}
		return m, nil
	},
	"sides":     func() []models.Side { return models.Sides },
	"statuses":  func() []models.LevelStatus { return models.LevelStatuses },
	"purities":  func() []models.Purity { return models.Purities },
	"beltTiers": func() any { return models.BeltTiers },
	"beltLabel": func(tier int) string {
		return fmt.Sprintf("Mk%d · %s /min", tier, planner.FormatRate(models.BeltCapacity(tier)))
	},
	"levelCode":   func(n int) string { return levelCode(n) },
	"numberings":  func() []models.Numbering { return models.Numberings },
	"startCorner": models.StartCorner,
	"endCorner":   models.EndCorner,
	"wallSlot":    models.WallSlot,
}

// levelCode is L3 for floors, B1 for basements.
func levelCode(n int) string {
	if n < 0 {
		return fmt.Sprintf("B%d", -n)
	}
	return fmt.Sprintf("L%d", n)
}
