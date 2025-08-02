package main

import (
	"log"

	"github.com/alamin-alshaharia/go_todo/config"
	"github.com/alamin-alshaharia/go_todo/internal/db"
	"github.com/alamin-alshaharia/go_todo/internal/handler"
)

func main() {
	cfg := config.Load()

	if err := db.Connect(cfg); err != nil {
		log.Fatal("❌ DB Connect Error:", err)
	}
	defer db.Close()

	r := handler.SetupRoute()
	log.Printf("🚀 Todo API running on port %s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("❌ Server failed:", err)
	}
}
