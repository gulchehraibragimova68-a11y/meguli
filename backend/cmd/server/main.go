package main

import (
	"log"
	"net/http"
	"net/http/fcgi"
	"os"
	"path/filepath"
	"strings"

	"smart-savdo/backend/internal/api"
	"smart-savdo/backend/internal/db"
)

func main() {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "smart_savdo.db"
	}

	database, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("Ma'lumotlar bazasini ishga tushirib bo'lmadi: %v", err)
	}
	defer database.Close()

	staticDir := os.Getenv("STATIC_DIR")
	if staticDir == "" {
		candidate := filepath.Join("..", "frontend", "dist")
		if _, err := os.Stat(candidate); err == nil {
			staticDir = candidate
		}
	}

	srv := api.NewServer(database, staticDir)

	if strings.EqualFold(os.Getenv("SMART_SAVDO_MODE"), "fcgi") {
		if err := fcgi.Serve(nil, srv.Routes()); err != nil {
			log.Fatalf("FastCGI server to'xtadi: %v", err)
		}
		return
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Smart Savdo serveri http://localhost:%s manzilida ishga tushdi (SQLite: %s)", port, dbPath)
	if err := http.ListenAndServe(":"+port, srv.Routes()); err != nil {
		log.Fatalf("Server to'xtadi: %v", err)
	}
}
