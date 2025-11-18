package main

import (
	"RIP/internal/app/ds"
	"RIP/internal/app/dsn"
	"log"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	_ = godotenv.Load()

	db, err := gorm.Open(postgres.Open(dsn.FromEnv()), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// Мигрируем структуры
	err = db.AutoMigrate(
    	&ds.Users{},
    	&ds.ElectrOrder{},
    	&ds.Electrolysis{},
    	&ds.OrderToElectr{},
	)
	if err != nil {
		panic("cant migrate db: " + err.Error())
	}
	log.Println("MIGRATION SUCCESS")
}