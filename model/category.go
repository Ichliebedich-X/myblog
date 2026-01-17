package model

import "gorm.io/gorm"

type Category struct {
	gorm.Model
	ID   int    `gorm:"primary_key;AUTO_INCREMENT"json:"id"`
	Name string `gorm:"type:varchar(20);not null " json:"name"`
}
