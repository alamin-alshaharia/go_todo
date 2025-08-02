package model

type Todo struct {
	ID    int    `json:"id" db:"id"`
	Title string `json:"title" db:"title" binding:"required,min=3"`
	// Content string
	Done bool `json:"done" db:"done"`
}
