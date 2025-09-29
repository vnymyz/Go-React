package database

import (
	"backend/models"
	"fmt"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	dsn := "root:@tcp(127.0.0.1:3306)/goreact_db?charset=utf8mb4&parseTime=True&loc=Local"
	
	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	DB = database
	fmt.Println("Database connected successfully!")
}

// function for reset DB like php artisan migrate:fresh
// ResetDB drops all tables and remigrates (like php artisan migrate:fresh)
func ResetDB() {
	// Drop all tables for your models
	err := DB.Migrator().DropTable(&models.User{})
	if err != nil {
		log.Fatal("Failed to drop tables:", err)
	}

	// Run migrations again
	err = DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatal("Failed to migrate tables:", err)
	}

	fmt.Println("Database reset and migrated successfully!")
}