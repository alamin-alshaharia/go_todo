package main

import (
	"log"

	"github.com/alamin-alshaharia/go_todo/config"
	"github.com/alamin-alshaharia/go_todo/internal/db"
	"github.com/alamin-alshaharia/go_todo/internal/handlers"
	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger" // gin-swagger middleware
)

func main() {
	cfg := config.Load()

	if err := db.Connect(cfg); err != nil {
		log.Fatal("❌ DB Connect Error:", err)
	}
	defer db.Close()

	r := handlers.SetupRouter(cfg)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	log.Printf("🚀 Todo API running on port %s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("❌ Server failed:", err)
	}
}
