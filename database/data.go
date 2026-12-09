package database

import (
	"database/models"
	_ "time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var database *gorm.DB

func InitDB() error {
	// Connect to SQLite database (creates "projects.db" if it doesn't exist)
	var err error
	database, err = gorm.Open(sqlite.Open("projects.database"), &gorm.Config{})
	if err != nil {
		return err
	}

	// Auto-migrate tables
	if err := database.AutoMigrate(&models.Project{}, &models.Skill{}, &models.ProjectSkill{}); err != nil {
		return err
	}
	return nil
}

func InitializeDB() {
	// Example usage
	p := models.Project{Name: "My Project"}
	s := models.Skill{Name: "Go"}
	ps := models.ProjectSkill{ProjectID: p.ID, SkillID: s.ID}
}
