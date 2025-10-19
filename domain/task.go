package domain

import (
	"time"

	"gorm.io/gorm"
)

type Task struct {
	ID        uint `gorm:"primary_key"`
	Message   string
	Children  []Task `gorm:"manytoone"`
	Category  Category
	CreatedAt time.Time      `gorm:"default:now"`
	UpdatedAt time.Time      `gorm:"default:now"`
	DeletedAt gorm.DeletedAt `gorm:"index"`
	// Shall a foreign key be used like:
	// Category  Category       `gorm:"foreignKey:CategoryID"`
}
