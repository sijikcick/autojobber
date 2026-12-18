package models

import (
	"database/sql"
	"fmt"
)

type Progression struct {
	ID        uint
	UserID    int
	ProjectID uint
	SkillID   uint
	Progress  string
	Timestamp string
}

func RecordProgress(db *sql.DB, progression *Progression) error {
	_, err := db.Exec("INSERT INTO progression (user_id, project_id, skill_id, progress, timestamp) VALUES (?, ?, ?, ?, ?)",
		progression.UserID, progression.ProjectID, progression.SkillID, progression.Progress, progression.Timestamp)
	if err != nil {
		return fmt.Errorf("failed to record progress: %v", err)
	}
	return nil
}

func GetProgression(db *sql.DB, userID int) ([]Progression, error) {
	var progressions []Progression
	rows, err := db.Query("SELECT id, user_id, project_id, skill_id, progress, timestamp FROM progression WHERE user_id = ?", userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get progression: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var p Progression
		if err := rows.Scan(&p.ID, &p.UserID, &p.ProjectID, &p.SkillID, &p.Progress, &p.Timestamp); err != nil {
			return nil, fmt.Errorf("failed to scan progression: %w", err)
		}
		progressions = append(progressions, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating progression rows: %w", err)
	}

	return progressions, nil
}
