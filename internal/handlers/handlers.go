package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/alamin-alshaharia/go_todo/config"
	"github.com/alamin-alshaharia/go_todo/internal/db"
	"github.com/alamin-alshaharia/go_todo/internal/email"
	"github.com/alamin-alshaharia/go_todo/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"github.com/google/uuid"

	"golang.org/x/crypto/bcrypt"
)

func generateVerificationToken() string {
	return uuid.New().String()
}

// HashPassword hashes the password
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// CheckPasswordHash compares password with hash
func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateJWT generates a JWT token
func GenerateJWT(userID int, cfg *config.Config) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(), // 24h
	})

	tokenString, err := token.SignedString([]byte(cfg.Server.JWTSecret))
	return tokenString, err
}
func Signup(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var user models.User
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Hash password
		hashedPassword, err := HashPassword(user.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not hash password"})
			return
		}

		// Generate verification token
		verificationToken := generateVerificationToken()
		expiry := time.Now().Add(24 * time.Hour)

		// Insert user
		query := `INSERT INTO users (username, email, password, verification_token, verification_token_expiry) 
                  VALUES ($1, $2, $3, $4, $5) RETURNING id`
		var userID int
		err = db.DB.QueryRow(query, user.Username, user.Email, hashedPassword, verificationToken, expiry).Scan(&userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User creation failed"})
			return
		}

		err = email.SendVerificationEmail(user.Email, verificationToken, cfg)
		if err != nil {
			// Log error but don't fail signup
			log.Printf("❌ Failed to send email: %v", err)
			c.JSON(http.StatusCreated, gin.H{
				"user_id": userID,
				"message": "User created, but email failed to send. Please contact support.",
			})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"user_id": userID, "message": "Please check your email to verify"})
	}
}

func VerifyEmail(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.Query("token")
		if token == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Verification token required"})
			return
		}

		var userData struct {
			ID     int       `db:"id"`
			Expiry time.Time `db:"verification_token_expiry"`
		}
		query := `SELECT id, verification_token_expiry FROM users WHERE verification_token = $1`
		err := db.DB.Get(&userData, query, token)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Invalid verification token"})
			return
		}

		if time.Now().After(userData.Expiry) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Token expired"})
			return
		}

		// Mark as verified
		_, err = db.DB.Exec("UPDATE users SET email_verified = true, verification_token = NULL, verification_token_expiry = NULL WHERE id = $1", userData.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not verify email"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "✅ Email verified successfully! You can now log in.",
		})
	}
}
func Login(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input models.User
		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		var user models.User
		query := `SELECT id, password FROM users WHERE email = $1`
		err := db.DB.Get(&user, query, input.Email)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}

		if !CheckPasswordHash(input.Password, user.Password) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}

		// Generate JWT
		token, err := GenerateJWT(user.ID, cfg)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not generate token"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"token": token})
		db.DB.Exec("INSERT INTO user_logs (user_id, action, ip_address) VALUES ($1, 'login', $2)", user.ID, c.ClientIP())
	}

}
func ForgotPassword(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Email string `json:"email" binding:"required,email"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Check if user exists
		var email string
		err := db.DB.Get(&email, "SELECT email FROM users WHERE email = $1", req.Email)
		if err != nil {
			// Don't reveal if email exists
			c.JSON(http.StatusOK, gin.H{"message": "If email exists, a reset link has been sent"})
			return
		}

		// Generate reset token
		resetToken := generateVerificationToken()
		expiry := time.Now().Add(1 * time.Hour)

		// Save in DB
		_, err = db.DB.Exec("UPDATE users SET reset_token = $1, reset_token_expiry = $2 WHERE email = $3", resetToken, expiry, req.Email)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not process request"})
			return
		}

		// 🔥 Simulate email
		resetURL := fmt.Sprintf("http://localhost:8080/reset-password.html?token=%s", resetToken)
		log.Printf("🔐 Reset password link: %s", resetURL)

		c.JSON(http.StatusOK, gin.H{"message": "If email exists, a reset link has been sent"})
	}
}
func ResetPassword(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Token    string `json:"token" binding:"required"`
			Password string `json:"password" binding:"required,min=8"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// Validate token
		var userData struct {
			ID     int       `db:"id"`
			Expiry time.Time `db:"reset_token_expiry"`
		}
		err := db.DB.Get(&userData, "SELECT id, reset_token_expiry FROM users WHERE reset_token = $1", req.Token)

		if err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "Invalid or expired token"})
			return
		}

		if time.Now().After(userData.Expiry) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Token expired"})
			return
		}

		// Hash new password
		hashed, err := HashPassword(req.Password)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not hash password"})
			return
		}

		// Update password and clear token
		_, err = db.DB.Exec("UPDATE users SET password = $1, reset_token = NULL, reset_token_expiry = NULL WHERE reset_token = $2", hashed, req.Token)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not reset password"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
	}
}

func CreateTodo(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "User not found"})
			return
		}

		var todo models.Todo
		if err := c.ShouldBindJSON(&todo); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		query := `INSERT INTO todos (title, done, user_id) VALUES ($1, $2, $3) RETURNING id`
		err := db.DB.QueryRow(query, todo.Title, todo.Done, userID).Scan(&todo.ID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not save todo"})
			return
		}

		todo.UserID = userID.(int)
		c.JSON(http.StatusCreated, todo)
	}
}

func GetOneTodo(c *gin.Context) {
	id := c.Param("id")
	var todo models.Todo
	query := `SELECT id, title, done FROM todos WHERE id = $1`
	err := db.DB.Get(&todo, query, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}
	c.JSON(http.StatusOK, todo)
}

func DeleteTodo(c *gin.Context) {
	id := c.Param("id")
	query := `DELETE FROM todos WHERE id = $1`
	_, err := db.DB.Exec(query, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Delete failed"})
		return
	}
	c.Status(http.StatusNoContent)

}

func GetAllTodos(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, _ := c.Get("user_id")

		var todos []models.Todo
		query := `SELECT id, title, done, user_id FROM todos WHERE user_id = $1`
		err := db.DB.Select(&todos, query, userID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not fetch todos"})
			return
		}
		c.JSON(http.StatusOK, todos)
	}
}
func UpdateTodo(c *gin.Context) {
	id := c.Param("id")
	var todo models.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := `UPDATE todos SET title = $1, done = $2 WHERE id = $3`
	_, err := db.DB.Exec(query, todo.Title, todo.Done, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Update failed"})
		return
	}

	todo.ID, _ = strconv.Atoi(id)
	c.JSON(http.StatusOK, todo)
}
