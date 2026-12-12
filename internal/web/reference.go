package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/henyxia/satisfactory-megafactory/internal/catalog"
	"github.com/henyxia/satisfactory-megafactory/internal/models"
)

type itemsView struct {
	base
	Items []*models.Item
}

func (a *App) items(c *gin.Context) {
	a.r.Page(c, http.StatusOK, "items", itemsView{base: base{Title: "Items", Nav: "items"}, Items: a.cat.ItemList})
}

type recipesView struct {
	base
	Buildings []catalog.BuildingRecipes
	Cat       *catalog.Catalog
}

func (a *App) recipes(c *gin.Context) {
	a.r.Page(c, http.StatusOK, "recipes", recipesView{base: base{Title: "Recipes", Nav: "recipes"}, Buildings: a.cat.Buildings, Cat: a.cat})
}
