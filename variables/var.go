package variables

import (
	"database"
	"database/models"
	"fmt"
	"time"

	"github.com/spf13/cobra"
)

func Prompt(message string) string {
	var input string
	fmt.Print(message)
	fmt.Scanln(&input)
	return input
}

var insertProjectCmd = &cobra.Command{
	Use:   "project",
	Short: "Insert a new project into the database",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		project := models.Project{
			Name:        Prompt("Enter project name"),
			Description: Prompt("Enter project description"),
			StartDate:   time.Now(),
			EndDate:     time.Now().AddDate(0, 0, 30), // 30 days from now
			Usage:       Prompt("Enter project usage"),
		}
		if err := database.Database.Create(&project).Error; err != nil {
			return fmt.Errorf("failed to create project: %w", err)
		}
		fmt.Printf("Project inserted: ID=%d\n", project.ID)
		return nil
	},
}

var insertSkillCmd = &cobra.Command{
	Use:   "skill",
	Short: "Insert a new skill into the database",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		skill := models.Skill{
			Name:        Prompt("Enter skill name"),
			Proficiency: Prompt("Enter proficiency level"),
			Category:    Prompt("Enter skill category"),
		}
		if err := database.Database.Create(&skill).Error; err != nil {
			return fmt.Errorf("failed to create skill: %w", err)
		}
		fmt.Printf("Skill inserted: ID=%d\n", skill.ID)
		return nil
	},
}
var insertProgressionCmd = &cobra.Command{
	Use:   "progression",
	Short: "Record progress for a project/skill",
	Args:  cobra.ExactArgs(3),
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return database.InitDB()
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		userID := args[0]
		projectID := args[1]
		skillID := args[2]
		progress := Prompt("Enter progress description")
		timestamp := time.Now().Format("2006-01-02 15:04:05")

		progression := models.Progression{
			UserID:    userID,
			ProjectID: projectID,
			SkillID:   skillID,
			Progress:  progress,
			Timestamp: timestamp,
		}
		if err := database.Database.Create(&progression).Error; err != nil {
			return fmt.Errorf("failed to record progression: %w", err)
		}
		fmt.Printf("Progress recorded: ID=%d\n", progression.ID)
		return nil
	},
}
