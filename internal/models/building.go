package models

import "strings"

type Building struct {
	ID      uint
	Name    string
	Recipes []Recipe
}

// MinerTier returns the miner tier (1-3) of a miner building, 0 otherwise.
func (b *Building) MinerTier() int {
	if !strings.HasPrefix(b.Name, "Miner Mk") {
		return 0
	}
	switch strings.TrimPrefix(b.Name, "Miner Mk") {
	case "1":
		return 1
	case "2":
		return 2
	case "3":
		return 3
	}
	return 0
}
