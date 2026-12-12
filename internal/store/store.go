// Package store opens the database and loads factories with everything
// the planner needs.
package store

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/henyxia/satisfactory-megafactory/internal/models"
	"github.com/henyxia/satisfactory-megafactory/internal/seed"
)

// legacyTables belong to the floor / IO / production line model that the
// level / port model replaced. There is no migration path: they are dropped.
var legacyTables = []string{"floors", "production_lines", "ports", "io_buildings", "ios", "factories"}

// Open opens (or creates) the database, migrates it and seeds game data.
func Open(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		DisableForeignKeyConstraintWhenMigrating: true,
		Logger:                                   logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := Migrate(db); err != nil {
		return nil, err
	}
	return db, nil
}

// Migrate drops the legacy schema if present, then creates the current one.
func Migrate(db *gorm.DB) error {
	m := db.Migrator()
	if m.HasTable("floors") || (m.HasTable("factories") && m.HasColumn(&models.Factory{}, "io_north")) {
		for _, t := range legacyTables {
			if m.HasTable(t) {
				if err := m.DropTable(t); err != nil {
					return fmt.Errorf("drop legacy table %s: %w", t, err)
				}
			}
		}
	}
	err := db.AutoMigrate(
		&models.Building{}, &models.Item{}, &models.Recipe{}, &models.RecipeInput{}, &models.RecipeOutput{},
		&models.Factory{}, &models.Level{}, &models.LevelPort{}, &models.Feed{}, &models.Export{}, &models.Wiring{},
	)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if err := seed.Run(db); err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	return nil
}

// LoadFactory loads a factory with its levels (and their ports), feeds,
// exports and wiring rules.
func LoadFactory(db *gorm.DB, id uint) (*models.Factory, error) {
	var f models.Factory
	err := db.
		Preload("Levels", func(tx *gorm.DB) *gorm.DB { return tx.Order("number desc") }).
		Preload("Levels.Ports", func(tx *gorm.DB) *gorm.DB { return tx.Order("direction, id") }).
		Preload("Feeds", func(tx *gorm.DB) *gorm.DB { return tx.Order("id") }).
		Preload("Exports", func(tx *gorm.DB) *gorm.DB { return tx.Order("id") }).
		Preload("Wirings", func(tx *gorm.DB) *gorm.DB { return tx.Order("id") }).
		First(&f, id).Error
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// LoadFactories loads every factory, fully.
func LoadFactories(db *gorm.DB) ([]*models.Factory, error) {
	var ids []uint
	if err := db.Model(&models.Factory{}).Order("name").Pluck("id", &ids).Error; err != nil {
		return nil, err
	}
	out := make([]*models.Factory, 0, len(ids))
	for _, id := range ids {
		f, err := LoadFactory(db, id)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// DeleteFactory removes a factory and everything in it.
func DeleteFactory(db *gorm.DB, id uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var levelIDs []uint
		if err := tx.Model(&models.Level{}).Where("factory_id = ?", id).Pluck("id", &levelIDs).Error; err != nil {
			return err
		}
		if len(levelIDs) > 0 {
			if err := tx.Where("level_id IN ?", levelIDs).Delete(&models.LevelPort{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("factory_id = ?", id).Delete(&models.Level{}).Error; err != nil {
			return err
		}
		for _, m := range []any{&models.Feed{}, &models.Export{}, &models.Wiring{}} {
			if err := tx.Where("factory_id = ?", id).Delete(m).Error; err != nil {
				return err
			}
		}
		return tx.Delete(&models.Factory{}, id).Error
	})
}

// DeleteLevel removes a level, its port bindings and the wiring rules that
// point at it.
func DeleteLevel(db *gorm.DB, id uint) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("level_id = ?", id).Delete(&models.LevelPort{}).Error; err != nil {
			return err
		}
		if err := tx.Where("level_id = ?", id).Delete(&models.Wiring{}).Error; err != nil {
			return err
		}
		return tx.Delete(&models.Level{}, id).Error
	})
}
