package main

import (
	"log"
	"os"

	"github.com/err0x01/go_final_project/pkg/api/task/server"
	"github.com/err0x01/go_final_project/pkg/db"
)

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return defaultValue
}

func main() {
	dbFIle := getEnv("TODO_DBFILE", "scheduler.db")
	port := getEnv("TODO_PORT", "7540")
	webDir := "./web"

	if err := db.Init(dbFIle); err != nil {
		log.Fatalf("Initilization error DB: %v", err)
	}

	defer db.DB.Close()

	app := server.New(port, webDir)

	if err := app.StarServer(); err != nil {
		log.Fatalf("Server startup error: %v", err)
	}
}
