package database

import (
	"database/models"
	"time"
	_ "time"

	"github.com/spf13/cobra"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var Database *gorm.DB

var RootCmd = &cobra.Command{
	Use:   "ocr-db",
	Short: "OCR Database CLI",
	Long:  "A command-line interface for interacting with the OCR database.",
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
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
	if err := Database.AutoMigrate(&models.Project{},
		&models.Skill{},
		&models.ProjectSkill{},
		&models.User{},
		&models.Progression{},
	); err != nil {
		return err
	}
	return nil
}

func InitializeDB() {
	// Example usage
	p := models.Project{Name: "My Project"}
	s := models.Skill{Name: "Go"}
	ps := models.ProjectSkill{ProjectID: p.ID, SkillID: s.ID}

	user := models.User{Name: "Sjikcick", Email: "jijirekt@gmail.com"}

	progression := models.Progression{
		UserID:    user.ID,
		ProjectID: p.ID,
		SkillID:   s.ID,
		Progress:  "Completed 50% of tasks",
		Timestamp: time.Now().Format("2006-01-02 15:04:05"),
	}

	if err := Database.Create(&p).Error; err != nil {
		panic("Failed to create project: " + err.Error())
	}
	if err := Database.Create(&s).Error; err != nil {
		panic("Failed to create skill: " + err.Error())
	}
	if err := Database.Create(&ps).Error; err != nil {
		panic("Failed to create project-skill relationship: " + err.Error())
	}
	if err := Database.Create(&user).Error; err != nil {
		panic("Failed to create user: " + err.Error())
	}
	if err := Database.Create(&progression).Error; err != nil {
		panic("Failed to record progress: " + err.Error())
	}
}
