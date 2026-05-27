package main

import (
	"log"
	"os"

	"pacing-service/src/db"
	"pacing-service/src/seed"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./data/pacing.db"
	}

	if err := db.InitDB(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.CloseDB()

	database := db.GetDB()
	seeder := seed.NewSeeder(database)

	if len(os.Args) > 1 && os.Args[1] == "reset" {
		log.Println("Resetting database...")
		if err := seeder.ResetDatabase(); err != nil {
			log.Fatalf("Failed to reset database: %v", err)
		}
		log.Println("Database reset successfully")
	}

	log.Println("Seeding database...")
	if err := seeder.SeedAll(); err != nil {
		log.Fatalf("Failed to seed database: %v", err)
	}
	log.Println("Database seeded successfully")
}
