package planner

import "github.com/henyxia/satisfactory-megafactory/internal/models"

// SyncBindings returns the port bindings a level needs for a recipe: one per
// ingredient and product. Existing bindings for the same item and direction
// keep their id and port; the rest are new (id 0). Dropped holds the
// bindings to delete.
func SyncBindings(current []models.LevelPort, r *models.Recipe) (keep []models.LevelPort, dropped []models.LevelPort) {
	type key struct {
		d    models.Direction
		item uint
	}
	have := map[key]models.LevelPort{}
	for _, b := range current {
		k := key{b.Direction, b.ItemID}
		if _, dup := have[k]; dup {
			dropped = append(dropped, b)
			continue
		}
		have[k] = b
	}
	want := []key{}
	if r != nil {
		for _, in := range r.Input {
			want = append(want, key{models.DirectionIn, in.ItemID})
		}
		for _, out := range r.Output {
			want = append(want, key{models.DirectionOut, out.ItemID})
		}
	}
	for _, k := range want {
		if b, ok := have[k]; ok {
			keep = append(keep, b)
			delete(have, k)
			continue
		}
		keep = append(keep, models.LevelPort{Direction: k.d, ItemID: k.item})
	}
	for _, b := range current {
		if v, ok := have[key{b.Direction, b.ItemID}]; ok && v.ID == b.ID {
			dropped = append(dropped, b)
		}
	}
	return keep, dropped
}
