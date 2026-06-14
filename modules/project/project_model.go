package project

import "gorm.io/gorm"

type Project struct {
	gorm.Model
	Name        string `gorm:"not null" json:"name" binding:"required"`
	Description string `json:"description"`
}
