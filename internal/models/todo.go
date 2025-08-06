package models

type Todo struct {
	ID     int    `json:"id" db:"id"`
	Title  string `json:"title" db:"title" binding:"required,min=3"`
	Done   bool   `json:"done" db:"done"`
	UserID int    `json:"user_id" db:"user_id"` // Foreign key
}
