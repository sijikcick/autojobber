package database

import "gorm.io/gorm"

type ProjectSkill struct {
	gorm.Model
	ProjectID uint
	SkillID   uint
	Project   Project
	Skill     Skill
}
