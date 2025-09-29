package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name    string `json:"name" binding:"required"`
	Email   string `json:"email" binding:"required" gorm:"unique"`
	Age     int    `json:"age"`
	Address string `json:"address"`
}