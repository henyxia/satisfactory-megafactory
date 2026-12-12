// Package catalog holds the static game data (items, buildings, recipes)
// in memory, so pages never have to preload it from the database.
package catalog

import (
	"sort"

	"gorm.io/gorm"

	"github.com/henyxia/satisfactory-megafactory/internal/models"
)

type minerKey struct {
	item   uint
	tier   int
	purity models.Purity
}

// BuildingRecipes groups the production recipes of one building.
type BuildingRecipes struct {
	Building models.Building
	Recipes  []*models.Recipe
}

type Catalog struct {
	Items      map[uint]*models.Item
	ItemList   []*models.Item // sorted by name
	Recipes    map[string]*models.Recipe
	Production []*models.Recipe // production recipes, sorted by name
	Buildings  []BuildingRecipes
	Ores       []*models.Item // items a miner can extract, sorted by name
	miners     map[minerKey]*models.Recipe
}

// Load reads every item and recipe once.
func Load(db *gorm.DB) (*Catalog, error) {
	var items []models.Item
	if err := db.Order("name").Find(&items).Error; err != nil {
		return nil, err
	}
	var recipes []models.Recipe
	err := db.Preload("Input.Item").Preload("Output.Item").Preload("ProducedIn").Order("name").Find(&recipes).Error
	if err != nil {
		return nil, err
	}
	return New(items, recipes), nil
}

// New builds a catalog from already loaded data.
func New(items []models.Item, recipes []models.Recipe) *Catalog {
	c := &Catalog{
		Items:   map[uint]*models.Item{},
		Recipes: map[string]*models.Recipe{},
		miners:  map[minerKey]*models.Recipe{},
	}
	for i := range items {
		c.Items[items[i].ID] = &items[i]
		c.ItemList = append(c.ItemList, &items[i])
	}
	sort.Slice(c.ItemList, func(i, j int) bool { return c.ItemList[i].Name < c.ItemList[j].Name })

	byBuilding := map[uint]*BuildingRecipes{}
	ores := map[uint]bool{}
	for i := range recipes {
		r := &recipes[i]
		c.Recipes[r.Slug] = r
		if tier := r.ProducedIn.MinerTier(); tier > 0 {
			if len(r.Output) > 0 {
				item := r.Output[0].ItemID
				c.miners[minerKey{item, tier, r.MinerPurity()}] = r
				if !ores[item] {
					ores[item] = true
					if it := c.Items[item]; it != nil {
						c.Ores = append(c.Ores, it)
					}
				}
			}
			continue
		}
		c.Production = append(c.Production, r)
		g := byBuilding[r.BuildingID]
		if g == nil {
			g = &BuildingRecipes{Building: r.ProducedIn}
			byBuilding[r.BuildingID] = g
		}
		g.Recipes = append(g.Recipes, r)
	}
	sort.Slice(c.Production, func(i, j int) bool { return c.Production[i].Name < c.Production[j].Name })
	sort.Slice(c.Ores, func(i, j int) bool { return c.Ores[i].Name < c.Ores[j].Name })
	for _, g := range byBuilding {
		sort.Slice(g.Recipes, func(i, j int) bool { return g.Recipes[i].Name < g.Recipes[j].Name })
		c.Buildings = append(c.Buildings, *g)
	}
	sort.Slice(c.Buildings, func(i, j int) bool { return c.Buildings[i].Building.Name < c.Buildings[j].Building.Name })
	return c
}

// Recipe returns a recipe by slug, or nil.
func (c *Catalog) Recipe(slug string) *models.Recipe { return c.Recipes[slug] }

// Item returns an item by id, or nil.
func (c *Catalog) Item(id uint) *models.Item { return c.Items[id] }

// Miner returns the miner recipe extracting an item, or nil.
func (c *Catalog) Miner(item uint, tier int, purity models.Purity) *models.Recipe {
	return c.miners[minerKey{item, tier, purity}]
}
