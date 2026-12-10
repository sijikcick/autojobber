package database

import (
	"database/models"
	"fmt"
	_ "time"

	"github.com/spf13/cobra"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var Database *gorm.DB

var RootCmd = &cobra.Command{
	Use: "ocr-db",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("OCR Database commands:")
		fmt.Println("  insert-project <name>")
		fmt.Println("  insert-skill <name>")
	},
}

func InitDB() error {
	// Connect to SQLite database (creates "projects.db" if it doesn't exist)
	var err error
	Database, err = gorm.Open(sqlite.Open("database/projects.database"), &gorm.Config{})
	if err != nil {
		return err
	}

	// Auto-migrate tables
	if err := Database.AutoMigrate(&models.Project{}, &models.Skill{}, &models.ProjectSkill{}); err != nil {
		return err
	}
	return nil
}

func InitializeDB() {
	// Example usage
	p := models.Project{Name: "My Project"}
	s := models.Skill{Name: "Go"}
	ps := models.ProjectSkill{ProjectID: p.ID, SkillID: s.ID}

	if err := Database.Create(&p).Error; err != nil {
		panic("Failed to create project: " + err.Error())
	}
	if err := Database.Create(&s).Error; err != nil {
		panic("Failed to create skill: " + err.Error())
	}
	if err := Database.Create(&ps).Error; err != nil {
		panic("Failed to create project-skill relationship: " + err.Error())
	}
}
