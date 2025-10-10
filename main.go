package main

import (
	"log"
	//"task/auth"
	"task/config"
	"task/db"
	"task/routers"
)

func main() {
	cfg := config.LoadConfig()

	// auth.Init(cfg)

	// if err := auth.InitializeDummyAuth(); err != nil {
	// 	log.Fatal("Failed to initialize dummy auth:", err)
	// }

	if err := db.InitDB(cfg); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	if err := db.InitMigrate(); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	router := routers.SetupRouter()

	log.Printf("Server starting on %s\n", cfg.ServerPort)
	if err := router.Run(cfg.ServerPort); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}