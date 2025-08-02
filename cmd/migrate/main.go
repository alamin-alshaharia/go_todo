package main

import (
	"fmt"
	"log"
	"os"

	"github.com/alamin-alshaharia/go_todo/config"
	"github.com/alamin-alshaharia/go_todo/internal/db"
)

func main() {
	cfg := config.Load()

	// Connect to database
	if err := db.Connect(cfg); err != nil {
		log.Fatal("❌ DB Connect Error:", err)
	}
	defer db.Close()

	// Read and execute migration
	migrationSQL, err := os.ReadFile("migrations/001_create_todos_table.sql")
	if err != nil {
		log.Fatal("❌ Could not read migration file:", err)
	}

	// Execute migration
	_, err = db.DB.Exec(string(migrationSQL))
	if err != nil {
		log.Fatal("❌ Migration failed:", err)
	}

	fmt.Println("✅ Database migration completed successfully!")
	fmt.Println("✅ Todos table created with sample data")
}
