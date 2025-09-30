package db

import (
	"log"
	"os"

	"github.com/Vishal-2029/internal/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Connect() *gorm.DB {
	// example DSN: user:pass@tcp(127.0.0.1:3306)/dbname?parseTime=true
	dsn := os.Getenv("DSN")
	if dsn == "" {
		dsn = "root:root@(127.0.0.1:3306)/reportDB?parseTime=true"
	}
	gdb, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}

	// AutoMigrate for dev (optional for prod)
	if err := gdb.AutoMigrate(&models.Account{}, &models.Symbol{}, &models.Deal{}); err != nil {
		log.Fatalf("migrate error: %v", err)
	}

	return gdb
}
