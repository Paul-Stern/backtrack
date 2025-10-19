package domain

import "time"

type Category struct {
	ID        uint
	Name      string
	Children  []Category `gorm:"manytoone"`
	CreatedAt time.Time
	UpdatedAt time.Time
}
