package handler

import (
	"log"

	"github.com/gin-gonic/gin"
	"github.com/ritoon/tp-api/pkg/jwt"
)

type Payload struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Login(c *gin.Context) {
	// Implémentation de la logique de connexion
	var payload Payload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request payload"})
		return
	}
	if payload.Email == "" || payload.Password == "" {
		c.JSON(400, gin.H{"error": "Email and password are required"})
		return
	}
	if payload.Email != "admin" || payload.Password != "admin" {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}

	token, err := jwt.New("AllYourBase", payload.Email)
	if err != nil {
		log.Println("Failed to generate token:", err)
		c.JSON(500, gin.H{"error": "Failed to generate token"})
		return
	}

	// Ici, vous pouvez ajouter la logique pour vérifier les informations d'identification de l'utilisateur
	// Par exemple, rechercher l'utilisateur dans la base de données et vérifier le mot de passe
	c.JSON(200, gin.H{"message": "Login successful", "jwt": token})
}
