package models

import (
	"gorm.io/gorm"
)


type Stock struct {
	gorm.Model
	Name     string  `json:"name"`
	Company  string  `json:"company"`
	Price    float64 `json:"price"`
}