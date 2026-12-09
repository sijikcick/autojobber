package database

import (
	"time"

	"gorm.io/gorm"
)

type Project struct {
	gorm.Model
	Name        string
	Description string
	StartDate   time.Time
	EndDate     time.Time
	Usage       string
}
