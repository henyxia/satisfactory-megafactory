package store

import (
	"path/filepath"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"github.com/henyxia/satisfactory-megafactory/internal/models"
)

func TestMigrateDropsLegacySchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.db")
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		"CREATE TABLE factories (id integer primary key, name text, io_north integer)",
		"INSERT INTO factories (name, io_north) VALUES ('old', 36)",
		"CREATE TABLE floors (id integer primary key, factory_id integer)",
		"CREATE TABLE ios (id integer primary key)",
	} {
		if err := db.Exec(q).Error; err != nil {
			t.Fatal(err)
		}
	}
	sqlDB, _ := db.DB()
	sqlDB.Close()

	db, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	m := db.Migrator()
	if m.HasTable("floors") || m.HasTable("ios") || m.HasColumn(&models.Factory{}, "io_north") {
		t.Error("legacy tables should be gone")
	}
	var n int64
	db.Model(&models.Factory{}).Count(&n)
	if n != 0 {
		t.Errorf("factories = %d, want a fresh table", n)
	}
	db.Model(&models.Recipe{}).Count(&n)
	if n < 100 {
		t.Errorf("recipes = %d, seed data missing", n)
	}

	// a second open keeps current data
	if err := db.Create(&models.Factory{Name: "kept", PositionsNorth: 1, Belt: 1}).Error; err != nil {
		t.Fatal(err)
	}
	if err := Migrate(db); err != nil {
		t.Fatal(err)
	}
	db.Model(&models.Factory{}).Count(&n)
	if n != 1 {
		t.Errorf("factories after re-migrate = %d, want 1", n)
	}
}
