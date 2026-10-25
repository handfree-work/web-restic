package db_

import (
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type migrateNotNullModel struct {
	ID       uint   `gorm:"primaryKey"`
	Name     string `gorm:"not null"`
	Required string `gorm:"not null"`
}

func (migrateNotNullModel) TableName() string { return "migrate_not_null" }

func TestMigrateErrorIncludesTableName(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Exec("CREATE TABLE migrate_not_null (id integer primary key, name text not null)").Error; err != nil {
		t.Fatal(err)
	}

	err = Migrate(database, &migrateNotNullModel{})
	if err == nil || !strings.Contains(err.Error(), "migrate_not_null") {
		t.Fatalf("Migrate() error = %v, want table name migrate_not_null", err)
	}
}
