# Database connection URL (modify with your credentials)
DB_URL = "postgres://postgres:1234@localhost:5432/todo?sslmode=disable"
MIGRATIONS_DIR = "./db/migrations"

# Create a new migration file (e.g., make create name=init_schema)
create:
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

# Apply all pending migrations
up:
	migrate -path $(MIGRATIONS_DIR) -database $(DB_URL) up

# Roll back the last migration
down:
	migrate -path $(MIGRATIONS_DIR) -database $(DB_URL) down 1

# Force a specific migration version (e.g., make force version=2)
force:
	migrate -path $(MIGRATIONS_DIR) -database $(DB_URL) force $(version)

# Check current migration version
version:
	migrate -path $(MIGRATIONS_DIR) -database $(DB_URL) version

# Drop everything and start fresh (DANGER: destroys data!)
reset:
	migrate -path $(MIGRATIONS_DIR) -database $(DB_URL) drop
	migrate -path $(MIGRATIONS_DIR) -database $(DB_URL) up

# Fix dirty state by forcing the last good version (e.g., make fix version=2)
fix:
	migrate -path $(MIGRATIONS_DIR) -database $(DB_URL) force $(version)